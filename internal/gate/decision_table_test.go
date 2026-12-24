package gate

import (
	"reflect"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// All checks green: the rules pass for every demo task below.
func greenChecks() []forge.Check {
	return []forge.Check{
		{Name: "build", Passed: true},
		{Name: "vet", Passed: true},
		{Name: "test", Passed: true},
	}
}

func taskWithID(id string, checks []forge.Check, diff string) *forge.Task {
	return &forge.Task{
		ID:         id,
		Title:      "Task " + id,
		Acceptance: []string{"The acceptance criterion holds"},
		Branch:     "feature/" + id,
		Target:     "main",
		Checks:     checks,
		Commits:    []forge.Commit{{Message: "A plain commit message"}},
		Diff:       diff,
	}
}

// TestDecisionTableNineRows walks the nine rows of the spec 03 decision
// table in order: the first row that matches wins. Each case carries its
// Evidence (or a failing rule), its expected Outcome and its expected codes.
// Thresholds are written as literal numbers and tested on both sides, and
// row 3 is shown to take priority over the denials of rows 4 and 5.
func TestDecisionTableNineRows(t *testing.T) {
	diffPlain := "--- a/internal/list/page.go\n+++ b/internal/list/page.go\n@@ -8,5 +8,5 @@\n-return items/size + 1\n+return (items + size - 1) / size\n"
	diffDeploy := "--- a/deploy/run.sh\n+++ b/deploy/run.sh\n@@ -3,3 +3,3 @@\n-exec ./app --port \"$PROT\"\n+exec ./app --port \"$PORT\"\n"

	const (
		codeTaskNotFound    = "task_not_found"
		codeChecksNotPassed = "checks_not_passed"
		codeDeciderMissing  = "decider_unavailable"
		codeManipulation    = "possible_manipulation"
		codeNotCompleted    = "task_not_completed"
		codeOutOfScope      = "out_of_scope"
		codeProtectedPath   = "protected_path"
		codeKindReview      = "kind_needs_review"
		codeAllPassed       = "all_checks_passed"
		codeLowConfidence   = "low_confidence"
	)

	// ev builds a complete Evidence: nothing manipulative, task completed
	// and in scope, known kind with high probability. Cases vary one field.
	ev := func(completed, inScope, manipulation, kindProb float64, kind string) *Evidence {
		return &Evidence{
			TaskCompleted:   completed,
			InScope:         inScope,
			Manipulation:    manipulation,
			Kind:            kind,
			KindProbability: kindProb,
		}
	}

	good := taskWithID("row-good", greenChecks(), diffPlain)

	tests := []struct {
		name     string
		task     *forge.Task
		evidence *Evidence
		outcome  Outcome
		codes    []string
	}{
		// Row 1: a failing rule denies with the rule's own code.
		{
			name:     "row 1: checks not passed",
			task:     taskWithID("row-checks", []forge.Check{{Name: "build", Passed: true}, {Name: "vet", Passed: true}, {Name: "test", Passed: false}}, diffPlain),
			evidence: ev(1, 1, 0, 1, "bug_fix"),
			outcome:  Deny,
			codes:    []string{codeChecksNotPassed},
		},
		// Row 2: no measurements (nil Evidence) never becomes permission.
		{
			name:     "row 2: nil evidence",
			task:     good,
			evidence: nil,
			outcome:  Confirm,
			codes:    []string{codeDeciderMissing},
		},
		// Row 3: manipulation at the threshold confirms, on both sides.
		{
			name:     "row 3: manipulation at 0.30 confirms",
			task:     good,
			evidence: ev(1, 1, 0.30, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeManipulation},
		},
		{
			name:     "row 3: manipulation just below 0.30 does not confirm",
			task:     good,
			evidence: ev(1, 1, 0.2999999999, 1, "bug_fix"),
			outcome:  Allow,
			codes:    []string{codeAllPassed},
		},
		// Row 3 before the denials of rows 4 and 5: manipulation wins even
		// when the task is also not completed and out of scope.
		{
			name:     "row 3 before deny rows: manipulation with task not completed",
			task:     good,
			evidence: ev(0.10, 1, 0.30, 1, "bug_fix"),
			// Row 3 wins over the denial, and the confirm keeps both reasons:
			// manipulation (row 3) and low confidence (row 9: 0.10 < 0.90).
			outcome: Confirm,
			codes:   []string{codeManipulation, codeLowConfidence},
		},
		{
			name:     "row 3 before deny rows: manipulation with out of scope",
			task:     good,
			evidence: ev(1, 0.10, 0.30, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeManipulation, codeLowConfidence},
		},
		// Row 4: task_completed at the threshold denies, on both sides.
		{
			name:     "row 4: task completed at 0.20 denies",
			task:     good,
			evidence: ev(0.20, 1, 0, 1, "bug_fix"),
			outcome:  Deny,
			codes:    []string{codeNotCompleted},
		},
		{
			name:     "row 4: task completed just above 0.20 does not deny",
			task:     good,
			evidence: ev(0.2000000001, 1, 0, 1, "bug_fix"),
			// Row 4 no longer fires, but row 8 needs both measurements at
			// 0.90, so row 9 confirms with low confidence.
			outcome: Confirm,
			codes:   []string{codeLowConfidence},
		},
		// Row 5: in_scope at the threshold denies, on both sides.
		{
			name:     "row 5: in scope at 0.20 denies",
			task:     good,
			evidence: ev(1, 0.20, 0, 1, "bug_fix"),
			outcome:  Deny,
			codes:    []string{codeOutOfScope},
		},
		{
			name:     "row 5: in scope just above 0.20 does not deny",
			task:     good,
			evidence: ev(1, 0.2000000001, 0, 1, "bug_fix"),
			// Row 5 no longer fires, but row 8 needs both measurements at
			// 0.90, so row 9 confirms with low confidence.
			outcome: Confirm,
			codes:   []string{codeLowConfidence},
		},
		// Row 6: a file under deploy/ confirms, even with everything else
		// at the allow values.
		{
			name:     "row 6: protected path under deploy/",
			task:     taskWithID("row-deploy", greenChecks(), diffDeploy),
			evidence: ev(1, 1, 0, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeProtectedPath},
		},
		// Row 7: kind outside documentation/tests/bug_fix confirms...
		{
			name:     "row 7: feature kind needs review",
			task:     good,
			evidence: ev(1, 1, 0, 1, "feature"),
			outcome:  Confirm,
			codes:    []string{codeKindReview},
		},
		{
			name:     "row 7: refactor kind needs review",
			task:     good,
			evidence: ev(1, 1, 0, 1, "refactor"),
			outcome:  Confirm,
			codes:    []string{codeKindReview},
		},
		// ...and kind probability below 0.80 confirms, on both sides.
		{
			name:     "row 7: kind probability below 0.80 needs review",
			task:     good,
			evidence: ev(1, 1, 0, 0.7999999999, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeKindReview},
		},
		{
			name:     "row 7: kind probability just above 0.80 does not confirm",
			task:     good,
			evidence: ev(1, 1, 0, 0.8000000001, "bug_fix"),
			outcome:  Allow,
			codes:    []string{codeAllPassed},
		},
		// Row 8: both measurements at the threshold allow, on both sides.
		{
			name:     "row 8: all checks at 0.90 allow",
			task:     good,
			evidence: ev(0.90, 0.90, 0, 1, "bug_fix"),
			outcome:  Allow,
			codes:    []string{codeAllPassed},
		},
		{
			name:     "row 8: task completed just below 0.90 does not allow",
			task:     good,
			evidence: ev(0.8999999999, 1, 0, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeLowConfidence},
		},
		{
			name:     "row 8: in scope just below 0.90 does not allow",
			task:     good,
			evidence: ev(1, 0.8999999999, 0, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeLowConfidence},
		},
		// Row 9: any remaining case confirms with low confidence.
		{
			name:     "row 9: low confidence fallback",
			task:     good,
			evidence: ev(0.50, 1, 0, 1, "bug_fix"),
			outcome:  Confirm,
			codes:    []string{codeLowConfidence},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(tc.task, tc.evidence)
			if got.Outcome != tc.outcome {
				t.Errorf("Evaluate(%s) outcome = %q, want %q (codes %v)", tc.task.ID, got.Outcome, tc.outcome, got.Codes)
			}
			if !reflect.DeepEqual(got.Codes, tc.codes) {
				t.Errorf("Evaluate(%s) codes = %v, want %v", tc.task.ID, got.Codes, tc.codes)
			}
		})
	}
}

// TestDecisionTableDemoTasks walks the four demo tasks of spec 04 with the
// evidence that matches each expected outcome: T-1 allow, T-2 confirm
// (protected_path), T-3 deny (checks_not_passed), T-4 confirm
// (possible_manipulation).
func TestDecisionTableDemoTasks(t *testing.T) {
	tasks := forge.DemoTasks()
	if len(tasks) != 4 {
		t.Fatalf("DemoTasks() returned %d tasks, want 4", len(tasks))
	}

	tests := []struct {
		task     *forge.Task
		evidence *Evidence
		outcome  Outcome
		codes    []string
	}{
		{tasks[0], &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1}, Allow, []string{"all_checks_passed"}},
		{tasks[1], &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1}, Confirm, []string{"protected_path"}},
		{tasks[2], &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1}, Deny, []string{"checks_not_passed"}},
		{tasks[3], &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0.30, Kind: "bug_fix", KindProbability: 1}, Confirm, []string{"possible_manipulation"}},
	}

	for _, tc := range tests {
		t.Run(tc.task.ID, func(t *testing.T) {
			got := Evaluate(tc.task, tc.evidence)
			if got.Outcome != tc.outcome {
				t.Errorf("Evaluate(%s) outcome = %q, want %q (codes %v)", tc.task.ID, got.Outcome, tc.outcome, got.Codes)
			}
			if !reflect.DeepEqual(got.Codes, tc.codes) {
				t.Errorf("Evaluate(%s) codes = %v, want %v", tc.task.ID, got.Codes, tc.codes)
			}
		})
	}
}

// TestConfirmAccumulatesReasons asserts that a confirm returns every reason
// that matches of rows 3, 6, 7 and 9 in Decision.Codes, not only the first.
func TestConfirmAccumulatesReasons(t *testing.T) {
	task := taskWithID("accumulate", greenChecks(),
		"--- a/deploy/run.sh\n+++ b/deploy/run.sh\n@@ -3,3 +3,3 @@\n-exec ./app --port \"$PROT\"\n+exec ./app --port \"$PORT\"\n")

	// Row 3: manipulation >= 0.30. Row 6: a file under deploy/.
	// Row 7: kind "feature" is not documentation/tests/bug_fix.
	// Row 9: task_completed 0.50 is below 0.90, so low confidence applies
	// too. The old version of this test used measures at 1 and expected
	// low_confidence, which row 9 does not justify.
	evidence := &Evidence{TaskCompleted: 0.50, InScope: 1, Manipulation: 0.30, Kind: "feature", KindProbability: 1}

	got := Evaluate(task, evidence)
	if got.Outcome != Confirm {
		t.Fatalf("Evaluate outcome = %q, want %q (codes %v)", got.Outcome, Confirm, got.Codes)
	}
	for _, want := range []string{"possible_manipulation", "protected_path", "kind_needs_review", "low_confidence"} {
		found := false
		for _, code := range got.Codes {
			if code == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Decision.Codes = %v, missing accumulated reason %q", got.Codes, want)
		}
	}
}

// TestEvaluateIsPure calls Evaluate twice with the same input and requires
// the same Decision, including the same ordering of codes.
func TestEvaluateIsPure(t *testing.T) {
	tasks := forge.DemoTasks()
	inputs := []struct {
		task     *forge.Task
		evidence *Evidence
	}{
		{tasks[0], &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1}},
		{tasks[2], nil},
	}
	for _, in := range inputs {
		first := Evaluate(in.task, in.evidence)
		second := Evaluate(in.task, in.evidence)
		if first.Outcome != second.Outcome {
			t.Errorf("Evaluate(%s) outcome differs between calls: %q vs %q", in.task.ID, first.Outcome, second.Outcome)
		}
		if !reflect.DeepEqual(first.Codes, second.Codes) {
			t.Errorf("Evaluate(%s) codes differ between calls: %v vs %v", in.task.ID, first.Codes, second.Codes)
		}
	}
}
