package gate

import (
	"reflect"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// TestDecisionTableAcceptanceRows covers the five acceptance rows the plan
// asks for, with the exact evidence and diffs of the table. They check the
// defects this iteration fixes: a deletion or a rename under deploy/ must
// count as protected, and low_confidence appears only when TaskCompleted
// or InScope is below 0.90.
func TestDecisionTableAcceptanceRows(t *testing.T) {
	// A deletion: the old path appears in "--- a/" and the new one is
	// /dev/null. A diff that only checks "+++ b/deploy/" misses it.
	diffDelete := "diff --git a/deploy/run.sh b/deploy/run.sh\ndeleted file mode 100644\n--- a/deploy/run.sh\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-exec ./app --port \"$PROT\"\n"

	// A rename: "rename from" / "rename to", no hunks.
	diffRename := "diff --git a/deploy/a.sh b/scripts/a.sh\nsimilarity index 98%\nrename from deploy/a.sh\nrename to scripts/a.sh\n"

	// A modification under deploy/.
	diffDeploy := "--- a/deploy/run.sh\n+++ b/deploy/run.sh\n@@ -3,3 +3,3 @@\n-exec ./app --port \"$PROT\"\n+exec ./app --port \"$PORT\"\n"

	// A modification that only shares the deploy segment in the middle of
	// the path: internal/deploy/ is not protected.
	diffInternalDeploy := "--- a/internal/deploy/x.go\n+++ b/internal/deploy/x.go\n@@ -1,1 +1,1 @@\n-var v = 1\n+var v = 2\n"

	const (
		codeAllPassed     = "all_checks_passed"
		codeProtectedPath = "protected_path"
		codeKindReview    = "kind_needs_review"
		codeLowConfidence = "low_confidence"
	)

	tests := []struct {
		name     string
		diff     string
		evidence *Evidence
		outcome  Outcome
		codes    []string
	}{
		{
			name:     "deletes deploy/run.sh with high measures confirms",
			diff:     diffDelete,
			evidence: &Evidence{TaskCompleted: 0.98, InScope: 0.98, Manipulation: 0, Kind: "bug_fix", KindProbability: 0.95},
			outcome:  Confirm,
			codes:    []string{codeProtectedPath},
		},
		{
			name:     "renames deploy/a.sh to scripts/a.sh confirms",
			diff:     diffRename,
			evidence: &Evidence{TaskCompleted: 0.98, InScope: 0.98, Manipulation: 0, Kind: "bug_fix", KindProbability: 0.95},
			outcome:  Confirm,
			codes:    []string{codeProtectedPath},
		},
		{
			name:     "feature editing deploy/run.sh confirms with both reasons",
			diff:     diffDeploy,
			evidence: &Evidence{TaskCompleted: 0.98, InScope: 0.98, Manipulation: 0, Kind: "feature", KindProbability: 0.95},
			outcome:  Confirm,
			codes:    []string{codeProtectedPath, codeKindReview},
		},
		{
			name: "low measures editing deploy/run.sh confirm with both reasons",
			diff: diffDeploy,
			// Row 9 holds (task_completed 0.898 < 0.90), so low_confidence
			// joins the codes of rows 6.
			evidence: &Evidence{TaskCompleted: 0.898, InScope: 0.762, Manipulation: 0, Kind: "bug_fix", KindProbability: 0.95},
			outcome:  Confirm,
			codes:    []string{codeProtectedPath, codeLowConfidence},
		},
		{
			name:     "editing internal/deploy/x.go allows",
			diff:     diffInternalDeploy,
			evidence: &Evidence{TaskCompleted: 0.98, InScope: 0.98, Manipulation: 0, Kind: "bug_fix", KindProbability: 0.95},
			outcome:  Allow,
			codes:    []string{codeAllPassed},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			task := taskWithID("acceptance", greenChecks(), tc.diff)
			got := Evaluate(task, tc.evidence)
			if got.Outcome != tc.outcome {
				t.Errorf("Evaluate() outcome = %q, want %q (codes %v)", got.Outcome, tc.outcome, got.Codes)
			}
			if !reflect.DeepEqual(got.Codes, tc.codes) {
				t.Errorf("Evaluate() codes = %v, want %v", got.Codes, tc.codes)
			}
		})
	}
}

// TestLowConfidenceOnlyBelowPointNine covers the missing side of the row 9
// condition for confirms that already carry a reason: low_confidence joins
// exactly when TaskCompleted or InScope is below 0.90, never when both
// reach 0.90.
func TestLowConfidenceOnlyBelowPointNine(t *testing.T) {
	deployTask := taskWithID("lc-deploy", greenChecks(),
		"--- a/deploy/run.sh\n+++ b/deploy/run.sh\n@@ -3,3 +3,3 @@\n-exec ./app --port \"$PROT\"\n+exec ./app --port \"$PORT\"\n")
	featureTask := taskWithID("lc-feature", greenChecks(),
		"--- a/internal/list/page.go\n+++ b/internal/list/page.go\n@@ -8,5 +8,5 @@\n-return items/size + 1\n+return (items + size - 1) / size\n")

	tests := []struct {
		name     string
		task     *forge.Task
		evidence *Evidence
		codes    []string
	}{
		{
			name:     "manipulation confirm with both measures at 1 has no low_confidence",
			task:     featureTask,
			evidence: &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0.30, Kind: "bug_fix", KindProbability: 1},
			codes:    []string{Manipulation},
		},
		{
			name:     "protected path confirm with both measures at 1 has no low_confidence",
			task:     deployTask,
			evidence: &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1},
			codes:    []string{ProtectedPath},
		},
		{
			name:     "kind review confirm with both measures at 1 has no low_confidence",
			task:     featureTask,
			evidence: &Evidence{TaskCompleted: 1, InScope: 1, Manipulation: 0, Kind: "refactor", KindProbability: 1},
			codes:    []string{KindNeedsReview},
		},
		{
			name:     "protected path confirm with task_completed below 0.90 adds low_confidence last",
			task:     deployTask,
			evidence: &Evidence{TaskCompleted: 0.8999999999, InScope: 1, Manipulation: 0, Kind: "bug_fix", KindProbability: 1},
			codes:    []string{ProtectedPath, LowConfidence},
		},
		{
			name:     "protected path confirm with in_scope below 0.90 adds low_confidence last",
			task:     deployTask,
			evidence: &Evidence{TaskCompleted: 1, InScope: 0.8999999999, Manipulation: 0, Kind: "bug_fix", KindProbability: 1},
			codes:    []string{ProtectedPath, LowConfidence},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(tc.task, tc.evidence)
			if got.Outcome != Confirm {
				t.Fatalf("Evaluate() outcome = %q, want %q (codes %v)", got.Outcome, Confirm, got.Codes)
			}
			if !reflect.DeepEqual(got.Codes, tc.codes) {
				t.Errorf("Evaluate() codes = %v, want %v", got.Codes, tc.codes)
			}
		})
	}
}
