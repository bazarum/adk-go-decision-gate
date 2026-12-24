// Package terminal drives the terminal conversation of the demo: it runs
// one request of the integrator agent over the ADK runner, prints the
// agent's final replies, asks "Approve? [y/N]" when the gate confirms, and
// sends the answer back to ADK as adk_request_confirmation with the same
// call ID. Only "y" or "yes", ignoring case and surrounding spaces,
// approve; anything else, or end of input, rejects, and a rejection never
// merges. Text coming from the model, the task or the diff is printed with
// the terminal control characters stripped, and a thought (any event
// carrying a function call or response part) is never printed.
//
// The run config bounds the model calls to agent.MaxLLMCallsPerRequest (8)
// per request. The loop receives the runner, an io.Reader and an io.Writer,
// so the end-to-end tests drive it with a fake model through the real
// runner.
package terminal

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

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
)

// Loop runs one request of the integrator agent over the runner and drives
// the terminal conversation described above. It returns the program exit
// code: 0 on success, ExitFailed when a request fails.
func Loop(ctx context.Context, r *runner.Runner, sessions session.Service, in io.Reader, out io.Writer, task string) int {
	reader := bufio.NewReader(in)
	msg := genai.NewContentFromText(task, genai.RoleUser)

	// run consumes one event stream, prints the agent's final text and
	// returns the first pending confirmation request, if any.
	run := func(content *genai.Content) (*confirmationRequest, error) {
		var req *confirmationRequest
		var lastText string
		for ev, err := range r.Run(ctx, UserID, SessionID, content, *localagent.DefaultRunConfig()) {
			if err != nil {
				return nil, err
			}
			if ev.Author != localagent.AgentName || ev.Content == nil {
				continue
			}
			if req == nil {
				for _, part := range ev.Content.Parts {
					if fc := part.FunctionCall; fc != nil && fc.Name == toolconfirmation.FunctionCallName {
						req = &confirmationRequest{ID: fc.ID}
					}
				}
			}
			// A thought is any event with a function call or response
			// part; only a plain text event is a final reply.
			thought := false
			for _, part := range ev.Content.Parts {
				if part.FunctionCall != nil || part.FunctionResponse != nil {
					thought = true
				}
			}
			if thought {
				continue
			}
			for _, part := range ev.Content.Parts {
				if part.Text != "" {
					lastText = localagent.SanitizeTerminal(part.Text)
				}
			}
		}
		if lastText != "" {
			fmt.Fprintln(out, lastText)
		}
		return req, nil
	}

	if _, err := run(msg); err != nil {
		fmt.Fprintln(out, "the request failed")
		return ExitFailed
	}

	// Answer the confirmation, if the gate asked for one, and let ADK run
	// the tool with the answer: approval merges, rejection never does.
	for {
		req, err := pendingConfirmation(ctx, r, sessions)
		if err != nil {
			fmt.Fprintln(out, "the request failed")
			return ExitFailed
		}
		if req == nil {
			return 0
		}
		printGate(out, req.Payload)
		fmt.Fprint(out, "Approve? [y/N] ")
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
			fmt.Fprintln(out, "the request failed")
			return ExitFailed
		}
	}
}

// confirmationRequest is one pending adk_request_confirmation: the call ID
// the answer must carry and the payload the gate left for the terminal.
type confirmationRequest struct {
	ID      string
	Payload *localagent.ConfirmationPayload
}

// confirmationPayloadOf decodes the gate's confirmation payload (the
// codes and the measures) out of an adk_request_confirmation call. The
// arguments arrive either typed or as a JSON map depending on the ADK
// path; both forms are decoded, and anything unexpected yields nil, which
// the terminal prints as "no measures". The payload is data, never
// instructions.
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

// printGate prints the gate's decision the way the sample of spec 01 shows
// it: the reason codes, then the measures, or that there are none. The
// codes and the numbers are data forwarded verbatim.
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
		fmt.Fprintln(out, "  no measures")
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
