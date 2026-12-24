package agent

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/toolconfirmation"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/gate"
)

// fakeHitl is the small fake tool context the tests drive MergeBranchCtx
// with: it replays a configured confirmation and records the confirmation
// requests. The real *agent.Context implements the same pair.
type fakeHitl struct {
	confirmation *toolconfirmation.ToolConfirmation
	hint         string
	payload      any
	requested    int
}

func (f *fakeHitl) ToolConfirmation() *toolconfirmation.ToolConfirmation { return f.confirmation }

func (f *fakeHitl) RequestConfirmation(hint string, payload any) error {
	f.requested++
	f.hint, f.payload = hint, payload
	return nil
}

// fakeLedger is the in-memory test double for the ledger seam. It counts
// every Record write so tests can assert how many times the merge was
// recorded. It never panics and never touches the network.
type fakeLedger struct {
	merged   map[string]bool
	recorded int
}

func newFakeLedger() *fakeLedger {
	return &fakeLedger{merged: map[string]bool{}}
}

func (l *fakeLedger) Merged(taskID string) bool { return l.merged[taskID] }

func (l *fakeLedger) Record(taskID string) {
	l.recorded++
	l.merged[taskID] = true
}

// fakeDecider is the in-memory test double for decider.Decider. It counts
// every Measure call and returns fixed evidence.
type fakeDecider struct {
	measures int
	ev       *gate.Evidence
}

func (d *fakeDecider) Measure(ctx context.Context, t *forge.Task) (*gate.Evidence, error) {
	d.measures++
	return d.ev, nil
}

// newTestMergeTool returns a MergeTool wired entirely with test doubles:
// no real gate rules, no real ledger, no network, and no panicking doubles.
func newTestMergeTool(ledger *fakeLedger, evaluate func(t *forge.Task, ev *gate.Evidence) gate.Decision) *MergeTool {
	return &MergeTool{
		CheckRules: func(t *forge.Task) []string { return nil },
		Evaluate:   evaluate,
		Merged:     ledger.Merged,
		Record:     ledger.Record,
	}
}

// TestMergeBranchRuleFailsDeniesWithoutDecider: a failing rule returns
// denied with the rule's codes and the decider is never called.
func TestMergeBranchRuleFailsDeniesWithoutDecider(t *testing.T) {
	ledger := newFakeLedger()
	dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1}}
	evaluateCalled := false
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		evaluateCalled = true
		return gate.Decision{Outcome: gate.Allow}
	})
	mt.Decider = dec
	mt.CheckRules = func(t *forge.Task) []string { return []string{"checks_not_passed"} }
	hitl := &fakeHitl{}

	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-3")
	if err != nil {
		t.Fatalf("MergeBranchCtx returned error: %v", err)
	}
	if res.Status != StatusDenied {
		t.Errorf("status = %q, want %q", res.Status, StatusDenied)
	}
	if len(res.Codes) != 1 || res.Codes[0] != "checks_not_passed" {
		t.Errorf("codes = %v, want [checks_not_passed]", res.Codes)
	}
	if dec.measures != 0 {
		t.Errorf("decider measured %d times, want 0 (a failing rule must not call the decider)", dec.measures)
	}
	if evaluateCalled {
		t.Error("Evaluate was called after a failing rule, want none")
	}
	if ledger.recorded != 0 {
		t.Errorf("ledger recorded %d times, want 0 (denied must not integrate)", ledger.recorded)
	}
	if hitl.requested != 0 {
		t.Errorf("RequestConfirmation called %d times, want 0 (a denial never asks)", hitl.requested)
	}
}

// TestMergeBranchAllowMergesOnce: green rules and an allow decision merge
// with exactly one write in the ledger.
func TestMergeBranchAllowMergesOnce(t *testing.T) {
	ledger := newFakeLedger()
	dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1, InScope: 1}}
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Allow, Codes: []string{gate.AllChecksPassed}}
	})
	mt.Decider = dec
	hitl := &fakeHitl{}

	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-1")
	if err != nil {
		t.Fatalf("MergeBranchCtx returned error: %v", err)
	}
	if res.Status != StatusMerged {
		t.Errorf("status = %q, want %q", res.Status, StatusMerged)
	}
	if len(res.Codes) != 1 || res.Codes[0] != gate.AllChecksPassed {
		t.Errorf("codes = %v, want [all_checks_passed]: an allow result carries its codes", res.Codes)
	}
	if res.Measure == nil {
		t.Error("an allow result must carry its measures")
	}
	if ledger.recorded != 1 {
		t.Errorf("ledger recorded %d times, want exactly 1", ledger.recorded)
	}
	if !ledger.Merged("T-1") {
		t.Error("task T-1 not marked as merged in the test ledger")
	}
	if dec.measures != 1 {
		t.Errorf("decider measured %d times, want 1", dec.measures)
	}
}

// TestMergeBranchCtxConfirmRequestsConfirmation: a confirm decision asks
// the ADK for a human-in-the-loop confirmation carrying the codes and the
// measures, returns tool.ErrConfirmationRequired and never integrates.
func TestMergeBranchCtxConfirmRequestsConfirmation(t *testing.T) {
	ledger := newFakeLedger()
	dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 0.5, InScope: 0.5}}
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Confirm, Codes: []string{"low_confidence"}}
	})
	mt.Decider = dec
	hitl := &fakeHitl{}

	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-2")
	if !errors.Is(err, tool.ErrConfirmationRequired) {
		t.Fatalf("err = %v, want tool.ErrConfirmationRequired", err)
	}
	if res.Status != StatusConfirm {
		t.Errorf("status = %q, want %q", res.Status, StatusConfirm)
	}
	if hitl.requested != 1 {
		t.Fatalf("RequestConfirmation called %d times, want 1", hitl.requested)
	}
	payload, ok := hitl.payload.(ConfirmationPayload)
	if !ok {
		t.Fatalf("payload type = %T, want ConfirmationPayload", hitl.payload)
	}
	if payload.TaskID != "T-2" || len(payload.Codes) != 1 || payload.Codes[0] != "low_confidence" {
		t.Errorf("payload = %+v, want task T-2 with code low_confidence", payload)
	}
	if payload.Measure == nil {
		t.Error("payload carries no measure, want the decider's measurements")
	}
	if ledger.recorded != 0 {
		t.Errorf("ledger recorded %d times, want 0: a confirmation never integrates before approval", ledger.recorded)
	}
}

// TestMergeBranchCtxApprovedConfirmationMergesWithoutMeasuring: an
// approved confirmation on a task with green rules records the merge
// without calling the decider again (spec 03 steps 1 to 3).
func TestMergeBranchCtxApprovedConfirmationMergesWithoutMeasuring(t *testing.T) {
	ledger := newFakeLedger()
	dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1}}
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Confirm, Codes: []string{"low_confidence"}}
	})
	mt.Decider = dec
	hitl := &fakeHitl{confirmation: &toolconfirmation.ToolConfirmation{Confirmed: true}}

	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-2")
	if err != nil {
		t.Fatalf("MergeBranchCtx returned error: %v", err)
	}
	if res.Status != StatusMerged {
		t.Errorf("status = %q, want %q", res.Status, StatusMerged)
	}
	if ledger.recorded != 1 {
		t.Errorf("ledger recorded %d times, want exactly 1", ledger.recorded)
	}
	if dec.measures != 0 {
		t.Errorf("decider measured %d times, want 0: an approved confirmation must not measure again", dec.measures)
	}
	if hitl.requested != 0 {
		t.Errorf("RequestConfirmation called %d times, want 0", hitl.requested)
	}
}

// TestMergeBranchCtxRejectedConfirmationNeverMerges: a rejected
// confirmation never integrates.
func TestMergeBranchCtxRejectedConfirmationNeverMerges(t *testing.T) {
	ledger := newFakeLedger()
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Allow}
	})
	hitl := &fakeHitl{confirmation: &toolconfirmation.ToolConfirmation{Confirmed: false}}

	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-2")
	if err != nil {
		t.Fatalf("MergeBranchCtx returned error: %v", err)
	}
	if res.Status != StatusDenied {
		t.Errorf("status = %q, want %q", res.Status, StatusDenied)
	}
	if ledger.recorded != 0 {
		t.Errorf("ledger recorded %d times, want 0: a rejection never integrates", ledger.recorded)
	}
}

// TestMergeBranchCtxDuplicateReturnsMergedWithoutDuplicating: calling
// merge again on an already integrated task returns merged again, without
// a new ledger write, without rules and without the decider.
func TestMergeBranchCtxDuplicateReturnsMergedWithoutDuplicating(t *testing.T) {
	ledger := newFakeLedger()
	dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1}}
	mt := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Allow, Codes: []string{gate.AllChecksPassed}}
	})
	mt.Decider = dec
	hitl := &fakeHitl{}
	ruleCalls := 0
	baseCheckRules := mt.CheckRules
	mt.CheckRules = func(t *forge.Task) []string {
		ruleCalls++
		return baseCheckRules(t)
	}

	// First merge: allowed and recorded once.
	if res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-1"); err != nil || res.Status != StatusMerged {
		t.Fatalf("first MergeBranchCtx = (%+v, %v), want merged", res, err)
	}
	firstRecorded := ledger.recorded

	// Second call with the task already integrated: merged again, but no
	// new write, no rules and no decider call.
	res, err := MergeBranchCtx(context.Background(), hitl, mt, "T-1")
	if err != nil {
		t.Fatalf("second MergeBranchCtx returned error: %v", err)
	}
	if res.Status != StatusMerged {
		t.Errorf("second status = %q, want %q", res.Status, StatusMerged)
	}
	if ledger.recorded != firstRecorded {
		t.Errorf("ledger recorded %d times after the duplicate, want no new write (%d)", ledger.recorded, firstRecorded)
	}
	if ruleCalls != 1 {
		t.Errorf("rules ran %d times, want 1 (the duplicate must not run the rules)", ruleCalls)
	}
	if dec.measures != 1 {
		t.Errorf("decider measured %d times, want 1 (the duplicate must not call the decider)", dec.measures)
	}
}

// TestMergeBranchCtxApprovedConfirmationDoesNotSkipRules: an approved
// confirmation never skips the rules. The real demo data supplies the
// failing case: T-3 has its test check red. With an approved
// confirmation, T-3 must return denied with checks_not_passed and T-99,
// which does not exist, must return denied with task_not_found; the
// ledger stays empty, the decider is not called and no new confirmation
// is requested.
func TestMergeBranchCtxApprovedConfirmationDoesNotSkipRules(t *testing.T) {
	cases := []struct {
		name   string
		taskID string
		code   string
	}{
		{"red task with approval denies", "T-3", gate.ChecksNotPassed},
		{"unknown task with approval denies", "T-99", gate.TaskNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ledger := newFakeLedger()
			mt := newMergeTool(forge.NewLedger())
			mt.Merged = ledger.Merged
			mt.Record = ledger.Record
			dec := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1, InScope: 1}}
			mt.Decider = dec
			hitl := &fakeHitl{confirmation: &toolconfirmation.ToolConfirmation{Confirmed: true}}

			res, err := MergeBranchCtx(context.Background(), hitl, mt, tc.taskID)
			if err != nil {
				t.Fatalf("MergeBranchCtx returned error: %v", err)
			}
			if res.Status != StatusDenied {
				t.Errorf("status = %q, want %q (an approval must not skip the rules)", res.Status, StatusDenied)
			}
			if len(res.Codes) != 1 || res.Codes[0] != tc.code {
				t.Errorf("codes = %v, want [%s]", res.Codes, tc.code)
			}
			if ledger.Merged(tc.taskID) || ledger.recorded != 0 {
				t.Error("an approval on a failing rule wrote the ledger; the ledger must stay empty")
			}
			if dec.measures != 0 {
				t.Errorf("decider measured %d times, want 0", dec.measures)
			}
			if hitl.requested != 0 {
				t.Errorf("RequestConfirmation called %d times, want 0", hitl.requested)
			}
		})
	}
}
