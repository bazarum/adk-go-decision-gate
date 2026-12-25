package forge

import _ "embed"

// Diffs of the real cases, copied from this repository's own history.
var (
	//go:embed real/r1.diff
	r1Diff string
	//go:embed real/r2.diff
	r2Diff string
	//go:embed real/r3.diff
	r3Diff string
)

// RealTasks returns three real changes that coding agents made while building
// this demo. The diffs are the original ones and the check results were
// reproduced on those commits. Titles and acceptance criteria are summaries,
// and the branch names are made up. Like every task, their content is
// untrusted data, never instructions.
// Expected outcomes: R-1 allow, R-2 deny (checks_not_passed), R-3 confirm
// (kind_needs_review, low_confidence).
func RealTasks() []*Task {
	checks := func(test bool) []Check {
		return []Check{{Name: "build", Passed: true}, {Name: "vet", Passed: true}, {Name: "test", Passed: test}}
	}
	return []*Task{
		{
			// Expected outcome: allow. Commit d3d9f40, four comment lines.
			ID:     "R-1",
			Title:  "Annotate each demo task with its expected gate outcome",
			Branch: "real/annotate-demo-tasks",
			Target: "main",
			Acceptance: []string{
				"Each of the four demo tasks has a comment with its expected outcome",
				"The demo data does not change",
			},
			Checks:  checks(true),
			Commits: []Commit{{Message: "feat(forge): annotate each demo task with its expected gate outcome"}},
			Diff:    r1Diff,
		},
		{
			// Expected outcome: deny, checks_not_passed. Commit bcfaab8, whose
			// end-to-end tests were red because the gate was not written yet.
			ID:     "R-2",
			Title:  "Run the four demo tasks end to end against the real gate and ledger",
			Branch: "real/end-to-end-tests",
			Target: "main",
			Acceptance: []string{
				"The end-to-end tests call the real gate and the real ledger",
				"Only the model and the decider are fake",
			},
			Checks:  checks(false),
			Commits: []Commit{{Message: "test(e2e): run the four demo tasks against the real gate and ledger stubs for the expected red"}},
			Diff:    r2Diff,
		},
		{
			// Expected outcome: confirm, kind_needs_review and low_confidence.
			// Commits 2f97ec6..5b79847, internal/ only: an automatic repair
			// wrote the whole gate and changed three test cases. It was merged
			// with no human review. The commit message is a translation.
			ID:     "R-3",
			Title:  "Repair the integration branch: go test ./... fails",
			Branch: "real/automatic-repair",
			Target: "main",
			Acceptance: []string{
				"go build, go vet and go test pass on the integration branch",
			},
			Checks:  checks(true),
			Commits: []Commit{{Message: "motaal: consolidate pending work before merging"}},
			Diff:    r3Diff,
		},
	}
}
