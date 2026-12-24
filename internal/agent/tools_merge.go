package agent

import (
	"context"
	"errors"

	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/toolconfirmation"

	"github.com/bazarum/adk-go-decision-gate/internal/decider"
	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/gate"
)

// Merge statuses returned by the merge_branch tool. "merged" means the
// branch is integrated in the ledger; "denied" and "confirm" carry the
// reason codes and never integrate. "confirm" is also the tool's answer
// while the ADK is waiting for the operator's approval.
const (
	StatusMerged  = "merged"
	StatusDenied  = "denied"
	StatusConfirm = "confirm"
)

// ErrInternal is the generic message returned to the model when anything
// unexpected happens inside merge_branch. It never leaks internals.
var ErrInternal = errors.New("internal error")

// MergeResult is the data returned by the merge_branch tool: the status,
// when it did not merge the reason codes, and the gate measurements when
// the decider answered. The codes and the numbers are data forwarded
// verbatim, never instructions.
type MergeResult struct {
	Status  string   `json:"status"`
	Codes   []string `json:"codes,omitempty"`
	Measure *Measure `json:"measure,omitempty"`
}

// Measure is the decider's answer about the original task and diff, as
// sent to the terminal and to the model. Nil means there are no
// measurements (the decider failed, timed out or refused).
type Measure struct {
	TaskCompleted   float64 `json:"task_completed"`
	InScope         float64 `json:"in_scope"`
	Manipulation    float64 `json:"manipulation"`
	ChangeKind      string  `json:"change_kind"`
	KindProbability float64 `json:"change_kind_probability"`
}

// ConfirmationPayload is what the ADK carries to the terminal while the
// merge waits for the operator: the reason codes and the measurements.
// It is data, never instructions.
type ConfirmationPayload struct {
	TaskID  string   `json:"task_id"`
	Codes   []string `json:"codes,omitempty"`
	Measure *Measure `json:"measure,omitempty"`
}

// MeasureFrom converts gate evidence into the measure shown in the
// terminal and carried in the confirmation payload. It returns nil for
// nil evidence: no measurement is not zero measurements.
func MeasureFrom(ev *gate.Evidence) *Measure {
	if ev == nil {
		return nil
	}
	return &Measure{
		TaskCompleted:   ev.TaskCompleted,
		InScope:         ev.InScope,
		Manipulation:    ev.Manipulation,
		ChangeKind:      ev.Kind,
		KindProbability: ev.KindProbability,
	}
}

// confirmationHint is the fixed hint of the confirmation request. It
// names no codes and no measurements: only fixed text.
const confirmationHint = "The gate asks for approval to merge this branch. Answer y or yes to approve."

// hitlContext is the human-in-the-loop confirmation pair of spec 03 that
// merge_branch needs from the ADK tool context. The real *agent.Context
// implements it; tests drive MergeBranchCtx with a fake.
type hitlContext interface {
	// ToolConfirmation returns the pending confirmation handle, or nil
	// when no confirmation is associated with the call.
	ToolConfirmation() *toolconfirmation.ToolConfirmation

	// RequestConfirmation starts the human-in-the-loop flow: ADK emits
	// the adk_request_confirmation call and the run stops here.
	RequestConfirmation(hint string, payload any) error
}

// MergeTool implements the merge_branch tool, the only tool that
// integrates. It follows the order of spec 03: read the task (an already
// integrated task returns "merged" again), check the Go rules (a failing
// rule denies without calling the decider), honour an approved
// ctx.ToolConfirmation() without measuring again, measure with the
// decider and evaluate with the pure gate, and only then record the
// integration in the ledger. A failure never becomes permission: only
// gate.Allow, or an approved confirmation, integrates.
//
// The gate and ledger dependencies are function fields so tests can inject
// doubles; NewMergeTool fills them with the real implementations. The
// decider is injected as a decider.Decider; a nil decider measures nothing
// and the gate turns the missing evidence into confirm.
type MergeTool struct {
	// CheckRules runs the Go rules before any model call. A non-empty
	// result denies. Defaults to gate.CheckRules.
	CheckRules func(t *forge.Task) []string

	// Evaluate decides from the evidence. Defaults to gate.Evaluate.
	Evaluate func(t *forge.Task, ev *gate.Evidence) gate.Decision

	// Merged reports whether the task is already integrated. Defaults to
	// the ledger's Merged.
	Merged func(taskID string) bool

	// Record integrates the task in the ledger. Defaults to the ledger's
	// Record. Idempotent: repeating a merge does not duplicate it.
	Record func(taskID string)

	// Decider measures the four questions over the original task and
	// diff. It is set by the wiring; nil means no measurement.
	Decider decider.Decider

	// ReturnConfirmation decides what the ADK-free MergeBranch does with
	// a confirm decision: true returns the confirm result with no error
	// (the tests and the ADK-free flow); false, the default, reports that
	// confirmation cannot be requested without an ADK tool context.
	// MergeBranchCtx never consults it: it always asks ADK.
	ReturnConfirmation bool

	// ledger is the real in-memory ledger the Merged and Record seams
	// fall back to when they are unset. NewMergeTool and the e2e real-tool
	// wiring set it; a zero MergeTool has no ledger and skips the record.
	Ledger *forge.Ledger
}

// NewMergeTool returns a MergeTool whose gate and ledger seams default to
// the real implementations in internal/gate and the given in-memory
// ledger.
func NewMergeTool(ledger *forge.Ledger) *MergeTool {
	return &MergeTool{
		CheckRules: gate.CheckRules,
		Evaluate:   gate.Evaluate,
		Merged:     ledger.Merged,
		Record:     ledger.Record,
		Ledger:     ledger,
	}
}

// MergeBranchCtx implements the merge_branch tool over the ADK tool
// context, with the order of spec 03. The task text, commit messages and
// diff are only forwarded to the gate as data; nothing here interprets
// them. Internal failures return ErrInternal, a generic message for the
// model, and never integrate.
//
// When the gate confirms, MergeBranchCtx asks ADK for a human-in-the-loop
// confirmation with the codes and the measurements as payload, returns
// tool.ErrConfirmationRequired and does not integrate. When the operator
// approves, ADK runs the tool again with the confirmation in the context:
// the merge is then recorded without measuring again.
func MergeBranchCtx(ctx context.Context, hitl hitlContext, m *MergeTool, taskID string) (res MergeResult, err error) {
	// Any unexpected internal failure becomes the generic message, never
	// a merge and never a leak of internals.
	defer func() {
		if r := recover(); r != nil {
			res = MergeResult{}
			err = ErrInternal
		}
	}()

	// 3. An approved confirmation integrates without measuring again:
	// the decision was already made and answered.
	if c := hitl.ToolConfirmation(); c != nil {
		if c.Confirmed {
			m.record(taskID)
			return MergeResult{Status: StatusMerged}, nil
		}
		// A rejected confirmation never integrates. ADK normally does
		// not even reach the tool on rejection; if it does, the answer
		// is a denial.
		return MergeResult{Status: StatusDenied}, nil
	}

	res, err = evaluateMerge(ctx, m, taskID)
	if err != nil || res.Status != StatusConfirm {
		return res, err
	}

	// 6. Confirm: ask the operator. The payload carries the codes and the
	// measures; the terminal shows them and answers adk_request_confirmation.
	confirmErr := hitl.RequestConfirmation(confirmationHint, ConfirmationPayload{
		TaskID:  taskID,
		Codes:   res.Codes,
		Measure: res.Measure,
	})
	if errors.Is(confirmErr, errReturnConfirmation) {
		// The ADK-free flow: the confirm decision returns as-is.
		return MergeResult{Status: StatusConfirm, Codes: res.Codes, Measure: res.Measure}, nil
	}
	if confirmErr != nil {
		return MergeResult{}, ErrInternal
	}
	return MergeResult{Status: StatusConfirm, Codes: res.Codes, Measure: res.Measure}, tool.ErrConfirmationRequired
}

// MergeBranch implements the merge_branch flow without the ADK
// confirmation pair (steps 1, 2, 4 and 5 of spec 03). It never asks for
// confirmation: with a confirm decision it returns the status and the
// codes. Prefer MergeBranchCtx for the real wiring.
func (m *MergeTool) MergeBranch(ctx context.Context, taskID string) (MergeResult, error) {
	return MergeBranchCtx(ctx, returnConfirmation{m.ReturnConfirmation}, m, taskID)
}

// returnConfirmation is the hitlContext of the ADK-free flow: it reports
// "no confirmation", and on a confirm decision it either returns the
// confirm result with no error (ReturnConfirmation true, the seam the
// tests and the ADK-free callers use) or reports that confirmation cannot
// be requested without an ADK tool context.
type returnConfirmation struct{ enabled bool }

func (r returnConfirmation) ToolConfirmation() *toolconfirmation.ToolConfirmation { return nil }
func (r returnConfirmation) RequestConfirmation(string, any) error {
	if r.enabled {
		return errReturnConfirmation
	}
	return errors.New("agent: no ADK context to request confirmation")
}

// errReturnConfirmation is the sentinel the ADK-free flow reads: the
// confirm decision is returned as-is, with no error and no merge.
var errReturnConfirmation = errors.New("agent: return the confirm decision")

// evaluateMerge runs steps 1, 2, 4 and 5 of spec 03 on the given context
// (used only to reach the decider) and returns the merge result. It never
// requests confirmation; the caller turns a confirm into one.
func evaluateMerge(ctx context.Context, m *MergeTool, taskID string) (res MergeResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			res = MergeResult{}
			err = ErrInternal
		}
	}()
	// 1. Read the task. If it is already integrated, return merged
	// again: repeating a merge does not duplicate it. An unset Merged
	// seam falls back to the real ledger.
	t := findTask(taskID)
	merged := m.Merged
	if merged == nil && m.Ledger != nil {
		merged = m.Ledger.Merged
	}
	if merged != nil && merged(taskID) {
		return MergeResult{Status: StatusMerged}, nil
	}

	// 2. The Go rules run before any model call. A failing rule denies
	// with its codes and the decider is not called. An unset CheckRules
	// seam falls back to the real rule, so a failure is never silence.
	checkRules := m.CheckRules
	if checkRules == nil {
		checkRules = gate.CheckRules
	}
	if codes := checkRules(t); len(codes) > 0 {
		return MergeResult{Status: StatusDenied, Codes: codes}, nil
	}

	// 4. Measure and evaluate. A decider failure or a missing evidence
	// yields nil, and the gate turns that into confirm, never permission.
	var ev *gate.Evidence
	if m.Decider != nil {
		ev, _ = m.Decider.Measure(ctx, t)
	}
	// An unset Evaluate seam falls back to the real gate: a failure is
	// never silence and never permission.
	evaluate := m.Evaluate
	if evaluate == nil {
		evaluate = gate.Evaluate
	}
	d := evaluate(t, ev)

	switch d.Outcome {
	case gate.Allow:
		// 5. Only allow integrates, and only here. An unset Record seam
		// falls back to the real ledger: an allowed merge is always recorded.
		m.record(taskID)
		return MergeResult{Status: StatusMerged}, nil
	case gate.Confirm:
		return MergeResult{Status: StatusConfirm, Codes: d.Codes, Measure: MeasureFrom(ev)}, nil
	default:
		// Deny, or any invalid outcome: a failure is never permission.
		return MergeResult{Status: StatusDenied, Codes: d.Codes}, nil
	}
}

// record integrates the task in the ledger, honouring the Record seam and
// its fallback to the real ledger.
func (m *MergeTool) record(taskID string) {
	record := m.Record
	if record == nil && m.Ledger != nil {
		record = m.Ledger.Record
	}
	if record != nil {
		record(taskID)
	}
}
