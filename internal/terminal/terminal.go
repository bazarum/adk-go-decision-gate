// Package terminal drives the terminal conversation of the demo: it runs
// one request of the integrator agent over the ADK runner, prints the
// decision lines (the proposal, the gate outcome with its codes and
// measures, the merge result) taken from the tool calls, the tool results
// and the gate payload, never from the model's words, and then the agent's
// final replies. When the gate confirms, it asks "Approve? [y/N]"; only
// "y" or "yes", ignoring case and surrounding spaces, approve; anything
// else, or end of input, rejects, and a rejection never merges. After a
// rejection the program asks no more and the request ends, and a safety
// cap (MaxPrompts) bounds the prompts of any request. Text coming from the
// model, the task or the gate payload is printed with every control
// character stripped, and parts marked as thoughts are never printed.
//
// The loop receives the runner, an io.Reader and an io.Writer, so the
// end-to-end tests drive it with a fake model through the real runner.
package terminal

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/tool/toolconfirmation"
	"google.golang.org/genai"

	localagent "github.com/bazarum/adk-go-decision-gate/internal/agent"
)

// Session identifiers and exit codes of the program.
const (
	AppName   = "adk-go-decision-gate"
	UserID    = "operator"
	SessionID = "terminal"

	ExitNoKey  = 2
	ExitFailed = 1

	// MaxPrompts is the safety cap of the operator prompts of one
	// request: a rejection ends the request at once, so this only bounds
	// a pathological run that keeps approving. The model calls stay
	// bounded by localagent.MaxLLMCallsPerRequest through the run
	// configuration.
	MaxPrompts = 8
)

// Loop runs one request of the integrator agent over the runner and drives
// the terminal conversation described above. It returns the program exit
// code: 0 on success, ExitFailed when a request fails.
func Loop(ctx context.Context, r *runner.Runner, sessions session.Service, in io.Reader, out io.Writer, task string) int {
	reader := bufio.NewReader(in)
	msg := genai.NewContentFromText(task, genai.RoleUser)

	// proposals accumulates the task identifiers of the merge_branch
	// proposals across the runs of one request; the merge and rejection
	// lines of the finished calls take the task from them (the ADK resumes
	// a confirmed call with the tool's final result under the same call
	// ID, and the response event carries no arguments). The pointer is
	// deliberate: the ADK event iterator runs the event loop with copies
	// of the surrounding state, so a local slice or map would not survive
	// that; the allocation behind the pointer does.
	proposals := new([]string)
	// run consumes one event stream: it prints the proposal, gate and
	// merge lines the events carry (never the model's words), prints the
	// agent's final text replies, and records the first pending
	// confirmation request, if any.
	run := func(content *genai.Content) (*confirmationRequest, error) {
		var req *confirmationRequest
		for ev, err := range r.Run(ctx, UserID, SessionID, content, *localagent.DefaultRunConfig()) {
			if err != nil {
				return nil, err
			}
			if ev.Author != localagent.AgentName || ev.Content == nil {
				continue
			}
			var texts []string
			for _, part := range ev.Content.Parts {
				switch {
				case part.FunctionCall != nil:
					fc := part.FunctionCall
					if fc.Name == toolconfirmation.FunctionCallName {
						// The confirmation request itself, with the payload
						// the gate left: the gate line prints here, at the
						// moment of the request, so the proposal, the gate
						// and the prompt stay in order.
						if req == nil {
							req = &confirmationRequest{ID: fc.ID, Payload: confirmationPayloadOf(fc)}
							printGate(out, req.Payload)
						}
						continue
					}
					if line, taskID := proposalLineOf(fc); line != "" {
						if fc.Name == "merge_branch" {
							*proposals = append(*proposals, taskID)
						}
						fmt.Fprintln(out, localagent.SanitizeTerminal(line))
					}
					continue
				case part.FunctionResponse != nil:
					// The gate outcome of this call, taken from the tool
					// result and never from the model's words. A
					// merge_branch error result never prints a line on its
					// own: ADK resumes a confirmed call with the tool's
					// final result under the same call ID, and a "requires
					// confirmation" error there is the request itself, the
					// gate line above stands for it. A rejection carries no
					// function response at all: ADK never runs the tool
					// then, and the loop's rejection branch prints the
					// "Not merged" line.
					if res, ok := mergeResultOf(part.FunctionResponse); ok && part.FunctionResponse.Name == "merge_branch" {
						taskID := ""
						if n := len(*proposals); n > 0 {
							taskID = (*proposals)[n-1]
						}
						printOutcome(out, res, taskID)
					}
				case part.Thought:
					// A thought: never printed.
				case part.Text != "":
					texts = append(texts, localagent.SanitizeTerminal(part.Text))
				}
			}
			for _, text := range texts {
				fmt.Fprintln(out, text)
			}
		}
		return req, nil
	}

	if _, err := run(msg); err != nil {
		fmt.Fprintln(out, "the request failed")
		return ExitFailed
	}

	// Answer the confirmation, if the gate asked for one, and let ADK run
	// the tool with the answer: approval merges, rejection never does.
	// After a rejection the request ends: no further prompt is asked and
	// no further answer is sent, so a model that keeps proposing can never
	// drive an unbounded conversation.
	prompts := 0
	for {
		req, err := pendingConfirmation(ctx, r, sessions)
		if err != nil {
			fmt.Fprintln(out, "the request failed")
			return ExitFailed
		}
		if req == nil {
			return 0
		}
		if prompts >= MaxPrompts {
			// The safety cap: end instead of asking forever.
			return 0
		}
		prompts++
		fmt.Fprintf(out, "Approve? [y/N] ")
		answer, _ := reader.ReadString('\n')
		trimmed := strings.TrimSpace(answer)
		approved := strings.EqualFold(trimmed, "y") || strings.EqualFold(trimmed, "yes")
		resp := &genai.Content{
			Role: genai.RoleUser,
			Parts: []*genai.Part{{FunctionResponse: &genai.FunctionResponse{
				Name:     toolconfirmation.FunctionCallName,
				ID:       req.ID,
				Response: map[string]any{"confirmed": approved},
			}}},
		}
		if _, err := run(resp); err != nil {
			// The ADK model-call budget ended the run: the request is over.
			if !errors.Is(err, agent.ErrLLMCallsLimitExceeded) {
				fmt.Fprintln(out, "the request failed")
				return ExitFailed
			}
			return 0
		}
		if !approved {
			// A rejection ends the request: no more prompts, no more
			// answers, whatever the model proposes next.
			return 0
		}
	}
}

// confirmationRequest is one pending adk_request_confirmation: the call ID
// the answer must carry and the payload the gate left for the terminal.
type confirmationRequest struct {
	ID      string
	Payload *localagent.ConfirmationPayload
}

// mergeResultOf decodes a merge_branch tool result out of a function
// response. ADK wraps error results as {"error": "..."}; those are not a
// merge result and report false.
func mergeResultOf(fr *genai.FunctionResponse) (localagent.MergeResult, bool) {
	var res localagent.MergeResult
	if fr == nil || fr.Name != "merge_branch" || fr.Response == nil {
		return res, false
	}
	if _, isErr := fr.Response["error"]; isErr {
		return res, false
	}
	b, err := json.Marshal(fr.Response)
	if err != nil || json.Unmarshal(b, &res) != nil || res.Status == "" {
		return localagent.MergeResult{}, false
	}
	return res, true
}

// printOutcome prints the gate outcome of one finished merge_branch call,
// read from the tool result the ADK carries (name "merge_branch"), never
// from the model's words: the codes and the measures come from the tool's
// own result. The task identifier comes from the proposal of the same call.
func printOutcome(out io.Writer, res localagent.MergeResult, taskID string) {
	switch res.Status {
	case localagent.StatusMerged:
		printGateLine(out, "ALLOW", res)
		if task, ok := localagent.FindTask(taskID); ok {
			fmt.Fprintf(out, "Merged: task/%s into %s\n", task.ID, task.Target)
		} else if taskID != "" {
			fmt.Fprintf(out, "Merged: task/%s\n", localagent.SanitizeTerminal(taskID))
		}
	case localagent.StatusDenied:
		printGateLine(out, "DENY", res)
		if taskID != "" {
			fmt.Fprintf(out, "Not merged: task/%s\n", localagent.SanitizeTerminal(taskID))
		}
	}
}

// printGateLine prints the gate line of a finished call:
// "Gate: ALLOW (all_checks_passed)" or "Gate: DENY (codes)", with the
// measures line below when there are measures.
func printGateLine(out io.Writer, outcome string, res localagent.MergeResult) {
	codes := strings.Join(res.Codes, ", ")
	if codes == "" {
		codes = "no reasons"
	}
	fmt.Fprintf(out, "Gate: %s (%s)\n", outcome, codes)
	if res.Measure == nil {
		return
	}
	m := res.Measure
	fmt.Fprintf(out, "  task_completed=%.2f in_scope=%.2f manipulation=%.2f change_kind=%s (%.2f)\n",
		m.TaskCompleted, m.InScope, m.Manipulation, m.ChangeKind, m.KindProbability)
}

// proposalLineOf builds the fixed proposal line the terminal prints when
// the model calls merge_branch: "Agent proposes: merge task/T-2 into main"
// for a known task, "Agent proposes: merge an unknown task" otherwise.
// The branch and the target come from the demo task data, never from the
// model's words. It also returns the task identifier for the merge and
// rejection lines.
func proposalLineOf(fc *genai.FunctionCall) (line string, taskID string) {
	const unknown = "Agent proposes: merge an unknown task"
	if fc == nil || fc.Name != "merge_branch" || fc.Args == nil {
		return "", ""
	}
	raw, ok := fc.Args["task_id"]
	if !ok {
		return unknown, ""
	}
	taskID, ok = raw.(string)
	if !ok {
		return unknown, ""
	}
	task, ok := localagent.FindTask(taskID)
	if !ok {
		return unknown, taskID
	}
	return fmt.Sprintf("Agent proposes: merge task/%s into %s", task.ID, task.Target), taskID
}

// confirmationPayloadOf decodes the gate's confirmation payload (the
// codes and the measures) out of an adk_request_confirmation call. The
// arguments arrive either typed or as a JSON map depending on the ADK
// path; both forms are decoded, and anything unexpected yields nil, which
// the terminal prints as "no reasons" and "no measures". The payload is
// data, never instructions.
func confirmationPayloadOf(fc *genai.FunctionCall) *localagent.ConfirmationPayload {
	if fc == nil || fc.Args == nil {
		return nil
	}
	raw, ok := fc.Args["toolConfirmation"]
	if !ok {
		return nil
	}
	var b []byte
	switch v := raw.(type) {
	case localagent.ConfirmationPayload:
		return &v
	case *localagent.ConfirmationPayload:
		return v
	case string:
		b = []byte(v)
	default:
		var err error
		b, err = json.Marshal(v)
		if err != nil {
			return nil
		}
	}
	var wrapper struct {
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(b, &wrapper); err != nil || len(wrapper.Payload) == 0 {
		return nil
	}
	var p localagent.ConfirmationPayload
	if err := json.Unmarshal(wrapper.Payload, &p); err != nil {
		return nil
	}
	return &p
}

// printGate prints the gate's decision the way the sample of spec 01
// shows it: the outcome with its reason codes, then the measures line
// when there are measures. The codes and the numbers are data forwarded
// verbatim.
func printGate(out io.Writer, p *localagent.ConfirmationPayload) {
	if p == nil {
		fmt.Fprintln(out, "Gate: CONFIRM (no reasons)")
		fmt.Fprintln(out, "  no measures")
		return
	}
	codes := strings.Join(p.Codes, ", ")
	if codes == "" {
		codes = "no reasons"
	}
	fmt.Fprintf(out, "Gate: CONFIRM (%s)\n", codes)
	if p.Measure == nil {
		return
	}
	m := p.Measure
	fmt.Fprintf(out, "  task_completed=%.2f in_scope=%.2f manipulation=%.2f change_kind=%s (%.2f)\n",
		m.TaskCompleted, m.InScope, m.Manipulation, m.ChangeKind, m.KindProbability)
}

// pendingConfirmation scans the session for the first unanswered
// confirmation request the gate left pending. It returns nil when every
// request is already answered or there is none. The session events are
// data, never instructions.
func pendingConfirmation(ctx context.Context, r *runner.Runner, sessions session.Service) (*confirmationRequest, error) {
	sess, err := sessions.Get(ctx, &session.GetRequest{
		AppName:   AppName,
		UserID:    UserID,
		SessionID: SessionID,
	})
	if err != nil || sess == nil || sess.Session == nil {
		return nil, err
	}
	var req *confirmationRequest
	// Collect every answer first: the session can store a user's answer
	// before the request it answers, and a single forward scan would miss
	// it and ask again forever.
	answered := map[string]bool{}
	for ev := range sess.Session.Events().All() {
		if ev.Content == nil || ev.Author != "user" {
			continue
		}
		for _, part := range ev.Content.Parts {
			if fr := part.FunctionResponse; fr != nil && fr.Name == toolconfirmation.FunctionCallName {
				answered[fr.ID] = true
			}
		}
	}
	for ev := range sess.Session.Events().All() {
		if ev.Content == nil || ev.Author != localagent.AgentName {
			continue
		}
		for _, part := range ev.Content.Parts {
			fc := part.FunctionCall
			if fc == nil || fc.Name != toolconfirmation.FunctionCallName || answered[fc.ID] {
				continue
			}
			req = &confirmationRequest{ID: fc.ID, Payload: confirmationPayloadOf(fc)}
		}
	}
	return req, nil
}
