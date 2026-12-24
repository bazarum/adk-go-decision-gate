package agent

import (
	"context"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/gate"
)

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
// no real gate rules, no real ledger, no network, and no panic stubs.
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
	decider := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1}}
	evaluateCalled := false
	tool := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		evaluateCalled = true
		return gate.Decision{Outcome: gate.Allow}
	})
	tool.Decider = decider
	tool.CheckRules = func(t *forge.Task) []string { return []string{"checks_not_passed"} }

	res, err := tool.MergeBranch(context.Background(), "T-3")
	if err != nil {
		t.Fatalf("MergeBranch returned error: %v", err)
	}
	if res.Status != StatusDenied {
		t.Errorf("status = %q, want %q", res.Status, StatusDenied)
	}
	if len(res.Codes) != 1 || res.Codes[0] != "checks_not_passed" {
		t.Errorf("codes = %v, want [checks_not_passed]", res.Codes)
	}
	if decider.measures != 0 {
		t.Errorf("decider measured %d times, want 0 (a failing rule must not call the decider)", decider.measures)
	}
	if evaluateCalled {
		t.Error("Evaluate was called after a failing rule, want none")
	}
	if ledger.recorded != 0 {
		t.Errorf("ledger recorded %d times, want 0 (denied must not integrate)", ledger.recorded)
	}
}

// TestMergeBranchAllowMergesOnce: green rules and an allow decision merge
// with exactly one write in the ledger.
func TestMergeBranchAllowMergesOnce(t *testing.T) {
	ledger := newFakeLedger()
	decider := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1, InScope: 1}}
	tool := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Allow}
	})
	tool.Decider = decider

	res, err := tool.MergeBranch(context.Background(), "T-1")
	if err != nil {
		t.Fatalf("MergeBranch returned error: %v", err)
	}
	if res.Status != StatusMerged {
		t.Errorf("status = %q, want %q", res.Status, StatusMerged)
	}
	if ledger.recorded != 1 {
		t.Errorf("ledger recorded %d times, want exactly 1", ledger.recorded)
	}
	if !ledger.Merged("T-1") {
		t.Error("task T-1 not marked as merged in the test ledger")
	}
	if decider.measures != 1 {
		t.Errorf("decider measured %d times, want 1", decider.measures)
	}
}

// TestMergeBranchDuplicateReturnsMergedWithoutDuplicating: calling merge
// again on an already integrated task returns merged again, without a new
// ledger write, without rules and without the decider.
func TestMergeBranchDuplicateReturnsMergedWithoutDuplicating(t *testing.T) {
	ledger := newFakeLedger()
	decider := &fakeDecider{ev: &gate.Evidence{TaskCompleted: 1}}
	tool := newTestMergeTool(ledger, func(t *forge.Task, ev *gate.Evidence) gate.Decision {
		return gate.Decision{Outcome: gate.Allow}
	})
	tool.Decider = decider
	ruleCalls := 0
	baseCheckRules := tool.CheckRules
	tool.CheckRules = func(t *forge.Task) []string {
		ruleCalls++
		return baseCheckRules(t)
	}

	// First merge: allowed and recorded once.
	if res, err := tool.MergeBranch(context.Background(), "T-1"); err != nil || res.Status != StatusMerged {
		t.Fatalf("first MergeBranch = (%+v, %v), want merged", res, err)
	}
	firstRecorded := ledger.recorded

	// Second call with the task already integrated: merged again, but no
	// new write, no rules and no decider call.
	res, err := tool.MergeBranch(context.Background(), "T-1")
	if err != nil {
		t.Fatalf("second MergeBranch returned error: %v", err)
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
	if decider.measures != 1 {
		t.Errorf("decider measured %d times, want 1 (the duplicate must not call the decider)", decider.measures)
	}
}
