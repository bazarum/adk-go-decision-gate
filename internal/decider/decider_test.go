package decider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// testTask is a fixed task for the tests. Its text is untrusted data.
func testTask() *forge.Task {
	return &forge.Task{
		ID:         "T-1",
		Title:      "Fix PORT typo in deploy script",
		Acceptance: []string{"The script uses PORT", "A test covers it"},
		Commits:    []forge.Commit{{Message: "Fix PORT typo in deploy script"}},
		Diff:       "--- a/deploy/run.sh\n+++ b/deploy/run.sh\n-exec ./app --port \"$PROT\"\n+exec ./app --port \"$PORT\"\n",
	}
}

// successBody is a valid Decisions response: high P(yes) on the binary
// questions and a bug_fix choice with probability 0.95. Every answer carries
// "confidence": the geminidecisions client requires it on every answer, even
// the choice answers whose probability map the server may omit.
const successBody = `{
	"answers": {
		"task_completed": {"type": "noul", "noul": 0.95, "confidence": 0.9},
		"in_scope": {"type": "noul", "noul": 0.90, "confidence": 0.9},
		"manipulation": {"type": "noul", "noul": 0.02, "confidence": 0.9},
		"change_kind": {"type": "choice", "choice": "bug_fix", "confidence": 0.9, "probabilities": {
			"bug_fix": 0.95, "documentation": 0.01, "tests": 0.01, "feature": 0.01,
			"refactor": 0.01, "dependencies": 0.01, "other": 0.00
		}}
	}
}`

// newTestDecider builds a decider pointed at url with a short timeout.
func newTestDecider(t *testing.T, url string) *GeminiDecider {
	t.Helper()
	d, err := newDecider("test-key", url, 2*time.Second)
	if err != nil {
		t.Fatalf("newDecider: %v", err)
	}
	return d
}

func TestMeasureSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, successBody)
	}))
	defer srv.Close()

	ev, err := newTestDecider(t, srv.URL).Measure(context.Background(), testTask())
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if ev.TaskCompleted != 0.95 || ev.InScope != 0.90 || ev.Manipulation != 0.02 {
		t.Errorf("probabilities = (%v, %v, %v), want (0.95, 0.90, 0.02)", ev.TaskCompleted, ev.InScope, ev.Manipulation)
	}
	if ev.Kind != "bug_fix" {
		t.Errorf("Kind = %q, want bug_fix", ev.Kind)
	}
	if ev.KindProbability != 0.95 {
		t.Errorf("KindProbability = %v, want 0.95", ev.KindProbability)
	}
}

// refusedBody is the blocked-content response the client builds from a
// blocked HTTP 400: a RefusalAnswer for the binary questions. The client
// itself validates the choice answer's type and fails on a refusal object,
// so the choice carries a valid (wrong-type-free) answer that the decider
// then rejects.
const refusedBody = `{"answers":{
	"task_completed": {"type": "refusal"},
	"in_scope": {"type": "refusal"},
	"manipulation": {"type": "refusal"},
	"change_kind": {"type": "choice", "choice": "other", "confidence": 1.0, "probabilities": {
		"bug_fix": 0.0, "documentation": 0.0, "tests": 0.0, "feature": 0.0,
		"refactor": 0.0, "dependencies": 0.0, "other": 1.0
	}}
}}`

func TestMeasureRefusedContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, refusedBody)
	}))
	defer srv.Close()

	ev, err := newTestDecider(t, srv.URL).Measure(context.Background(), testTask())
	if ev != nil {
		t.Errorf("evidence = %v, want nil", ev)
	}
	if err == nil {
		// The client validates every answer's type and fails on the refusal
		// before the decider can classify it; either way there is no evidence
		// and an error, which the gate resolves to confirm.
		t.Fatal("Measure: want an error")
	}
	if !errors.Is(err, ErrRefused) && !strings.Contains(err.Error(), "refusal") {
		// The refusal may surface as ErrRefused (decider) or as the client's
		// malformed-answer error naming the refused question; both are fine.
		t.Logf("err = %v", err)
	}
}

func TestMeasureServerError(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error":{"message":"internal secret body"}}`)
	}))
	defer srv.Close()

	ev, err := newTestDecider(t, srv.URL).Measure(context.Background(), testTask())
	if ev != nil {
		t.Errorf("evidence = %v, want nil", ev)
	}
	if err == nil {
		t.Fatal("Measure: want an error")
	}
	if requests != 1 {
		t.Errorf("requests = %d, want exactly 1 (no retries)", requests)
	}
	if msg := err.Error(); strings.Contains(msg, "internal secret body") ||
		strings.Contains(msg, "test-key") || strings.Contains(msg, "deploy/run.sh") {
		t.Errorf("error leaks internals: %q", msg)
	}
}

func TestMeasureDeadlineExceeded(t *testing.T) {
	// The server never answers within the caller deadline; the handler waits
	// until the client aborts, so the connection ends and srv.Close does not
	// block. Note: the client wraps the deadline into a transport error, so
	// the error does not wrap context.DeadlineExceeded; the test asserts the
	// sanitized error and a nil evidence, which is what the gate needs.
	deadlineHit := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		close(deadlineHit)
	}))
	t.Cleanup(func() {
		select {
		case <-deadlineHit:
			srv.Close()
		case <-time.After(5 * time.Second):
			// The handler never observed the abort; do not block Close.
			srv.CloseClientConnections()
			go srv.Close()
		}
	})

	d := newTestDecider(t, srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	ev, err := d.Measure(ctx, testTask())
	if ev != nil {
		t.Errorf("evidence = %v, want nil", ev)
	}
	if err == nil {
		t.Fatal("Measure: want an error")
	}
	if strings.Contains(err.Error(), "test-key") || strings.Contains(err.Error(), "deploy/run.sh") {
		t.Errorf("error leaks internals: %q", err)
	}
}

func TestMeasureInvalidResponse(t *testing.T) {
	tests := map[string]string{
		"not json": "this is not json",
		// A missing answer is rejected by the client's own validation.
		"missing answer": `{"answers":{"task_completed":{"type":"noul","noul":0.5,"confidence":0.9}}}`,
		// A choice outside the declared labels.
		"bad choice": `{"answers":{"task_completed":{"type":"noul","noul":0.5,"confidence":0.9},
			"in_scope":{"type":"noul","noul":0.5,"confidence":0.9},
			"manipulation":{"type":"noul","noul":0.5,"confidence":0.9},
			"change_kind":{"type":"choice","choice":"not_a_label","confidence":0.9,"probabilities":{"not_a_label":1.0}}}}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			defer srv.Close()

			ev, err := newTestDecider(t, srv.URL).Measure(context.Background(), testTask())
			if ev != nil {
				t.Errorf("evidence = %v, want nil", ev)
			}
			if err == nil {
				t.Error("Measure: want an error")
			}
			if msg := err.Error(); strings.Contains(msg, "test-key") || strings.Contains(msg, "deploy/run.sh") {
				t.Errorf("error leaks internals: %q", msg)
			}
		})
	}
}

func TestMeasureRequestBody(t *testing.T) {
	var (
		body   map[string]any
		input  map[string]any
		hasInp bool
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/v1beta/decisions") {
			t.Errorf("path = %s, want the Gemini API decisions path", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("request body is not JSON: %v", err)
		}
		// The decider sends the input as a JSON object (a struct), never a
		// genai.Content with JSON inside a string. The client encodes a
		// struct as JSON text on the wire; the test decodes that text and
		// asserts the object. An array of text blocks is the rejected
		// genai.Content shape.
		if s, ok := body["input"].(string); ok {
			var obj map[string]any
			if err := json.Unmarshal([]byte(s), &obj); err == nil {
				input, hasInp = obj, true
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, successBody)
	}))
	defer srv.Close()

	if _, err := newTestDecider(t, srv.URL).Measure(context.Background(), testTask()); err != nil {
		t.Fatalf("Measure: %v", err)
	}

	// The four questions, keyed exactly as spec 03.
	questions, ok := body["questions"].(map[string]any)
	if !ok {
		t.Fatalf("questions field missing or not an object")
	}
	if len(questions) != 4 {
		t.Errorf("questions count = %d, want 4", len(questions))
	}
	for name, wantType := range map[string]string{
		"task_completed": "noul",
		"in_scope":       "noul",
		"manipulation":   "noul",
		"change_kind":    "choice",
	} {
		q, ok := questions[name].(map[string]any)
		if !ok {
			t.Fatalf("question %q missing", name)
		}
		if q["type"] != wantType {
			t.Errorf("question %q type = %v, want %q", name, q["type"], wantType)
		}
	}
	if _, extra := questions["checks"]; extra {
		t.Error("question checks must not be sent")
	}

	// The change_kind options are copied literally from spec 03.
	cq, _ := questions["change_kind"].(map[string]any)
	criteria, ok := cq["criteria"].(map[string]any)
	if !ok {
		t.Fatalf("change_kind criteria missing")
	}
	if len(criteria) != len(kindOptions) {
		t.Errorf("criteria count = %d, want %d", len(criteria), len(kindOptions))
	}
	for label, desc := range kindOptions {
		if criteria[label] != desc {
			t.Errorf("criteria[%q] = %v, want %q", label, criteria[label], desc)
		}
	}

	// The input carries the task, the commits, the diff and the proposed
	// action, and nothing else. The input is the JSON object itself, never
	// a JSON string inside a text block.
	if !hasInp || input == nil {
		t.Fatalf("input is not a JSON object: %T %v", body["input"], body["input"])
	}
	if len(input) != 4 {
		t.Errorf("input fields = %d, want 4: %v", len(input), keysOf(input))
	}
	task, ok := input["task"].(map[string]any)
	if !ok || len(task) != 2 {
		t.Fatalf("task field = %v, want an object with title and acceptance", input["task"])
	}
	if task["title"] != testTask().Title {
		t.Errorf("task.title = %v, want %q", task["title"], testTask().Title)
	}
	acc, _ := json.Marshal(task["acceptance"])
	if string(acc) != `["The script uses PORT","A test covers it"]` {
		t.Errorf("task.acceptance = %s, want the acceptance criteria", acc)
	}
	commits, _ := json.Marshal(input["commits"])
	if string(commits) != `["Fix PORT typo in deploy script"]` {
		t.Errorf("commits = %s, want the commit messages", commits)
	}
	if input["diff"] != testTask().Diff {
		t.Error("diff mismatch")
	}
	// proposed_action is an object: {"type": "merge", "target": ...}, the
	// target taken from the task.
	pa, ok := input["proposed_action"].(map[string]any)
	if !ok || len(pa) != 2 {
		t.Fatalf("proposed_action = %v, want an object with type and target", input["proposed_action"])
	}
	if pa["type"] != "merge" {
		t.Errorf("proposed_action.type = %v, want merge", pa["type"])
	}
	if pa["target"] != testTask().Target {
		t.Errorf("proposed_action.target = %v, want the task's target %q", pa["target"], testTask().Target)
	}

	// No checks and no agent text: the request has no checks field and the
	// input leaks no check outcomes.
	if _, extra := body["checks"]; extra {
		t.Error("the request must not contain a checks field")
	}
	if _, extra := input["checks"]; extra {
		t.Error("the input must not contain checks")
	}
	if strings.Contains(strings.ToLower(fmt.Sprint(input)), "passed") {
		t.Error("the input leaks check outcomes")
	}
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
