package agent

import (
	"context"
	"errors"

	"github.com/bazarum/adk-go-decision-gate/internal/decider"
	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/gate"
)

// Merge statuses returned by the merge_branch tool. "merged" means the
// branch is integrated in the ledger; "denied" and "confirm" carry the
// reason codes and never integrate.
const (
	StatusMerged  = "merged"
	StatusDenied  = "denied"
	StatusConfirm = "confirm"
)

// ErrInternal is the generic message returned to the model when anything
// unexpected happens inside merge_branch. It never leaks internals.
var ErrInternal = errors.New("internal error")

// MergeResult is the data returned by the merge_branch tool: the status
// and, when the merge did not go through, the reason codes. The codes are
// data forwarded verbatim, never instructions.
type MergeResult struct {
	Status string   `json:"status"`
	Codes  []string `json:"codes,omitempty"`
}

// MergeTool implements the merge_branch tool, the only tool that
// integrates. It follows the order of spec 03: read the task (an already
// integrated task returns "merged" again), check the Go rules (a failing
// rule denies without calling the decider), measure with the decider and
// evaluate with the pure gate, and only then record the integration in
// the ledger. A failure never becomes permission: only gate.Allow
// integrates.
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

// MergeBranch implements the merge_branch tool. The task text, commit
// messages and diff are only forwarded to the gate as data; nothing here
// interprets them. Internal failures return ErrInternal, a generic
// message for the model, and never integrate.
func (m *MergeTool) MergeBranch(ctx context.Context, taskID string) (res MergeResult, err error) {
	// Any unexpected internal failure becomes the generic message, never
	// a merge and never a leak of internals.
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

	// 3. Prior confirmation is handled by the ADK tool context in the
	// wiring, outside this function.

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

	// 5-6. Only allow integrates, and only here. An unset Record seam
	// falls back to the real ledger: an allowed merge is always recorded.
	switch d.Outcome {
	case gate.Allow:
		record := m.Record
		if record == nil && m.Ledger != nil {
			record = m.Ledger.Record
		}
		if record != nil {
			record(taskID)
		}
		return MergeResult{Status: StatusMerged}, nil
	case gate.Confirm:
		return MergeResult{Status: StatusConfirm, Codes: d.Codes}, nil
	default:
		// Deny, or any invalid outcome: a failure is never permission.
		return MergeResult{Status: StatusDenied, Codes: d.Codes}, nil
	}
}
