package gate

import (
	"math"
	"strings"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// Rule codes.
const (
	TaskNotFound    = "task_not_found"
	ChecksNotPassed = "checks_not_passed"
	DeciderMissing  = "decider_unavailable"
	Manipulation    = "possible_manipulation"
	NotCompleted    = "task_not_completed"
	OutOfScope      = "out_of_scope"
	ProtectedPath   = "protected_path"
	KindNeedsReview = "kind_needs_review"
	AllChecksPassed = "all_checks_passed"
	LowConfidence   = "low_confidence"
)

// Thresholds of the spec 03 decision table. They are examples, uncalibrated,
// and constant in Go.
const (
	manipulationConfirm = 0.30 // row 3: manipulation >= 0.30 confirms
	denyAtOrBelow       = 0.20 // rows 4-5: measurement <= 0.20 denies
	kindProbAllow       = 0.80 // row 7: kind probability < 0.80 confirms
	allowAtOrAbove      = 0.90 // row 8: both measurements >= 0.90 allow
)

// protectedPrefix is the only protected path: the demo data stays
// fictional and the path is a constant in Go (spec 02).
const protectedPrefix = "+++ b/deploy/"

// safeKinds are the change kinds that do not need review (spec 03 row 7).
var safeKinds = map[string]bool{"documentation": true, "tests": true, "bug_fix": true}

// CheckRules needs no model. A non-empty result means deny.
func CheckRules(t *forge.Task) []string {
	if t == nil {
		return []string{TaskNotFound}
	}
	for _, c := range t.Checks {
		if !c.Passed {
			return []string{ChecksNotPassed}
		}
	}
	return nil
}

// validEvidence reports whether ev is a complete, well-formed measurement.
// A nil or invalid evidence never becomes permission: it leads to confirm.
func validEvidence(ev *Evidence) bool {
	if ev == nil {
		return false
	}
	for _, p := range []float64{ev.TaskCompleted, ev.InScope, ev.Manipulation, ev.KindProbability} {
		if math.IsNaN(p) || p < 0 || p > 1 {
			return false
		}
	}
	return ev.Kind != ""
}

// touchesProtectedPath reports whether the diff adds a file under
// deploy/. It reads the diff headers as data, never as instructions.
func touchesProtectedPath(t *forge.Task) bool {
	if t == nil {
		return false
	}
	for _, line := range strings.Split(t.Diff, "\n") {
		if strings.HasPrefix(line, protectedPrefix) {
			return true
		}
	}
	return false
}

// Evaluate is pure: same input, same decision. A nil Evidence never becomes
// permission; it leads to confirm. It walks the rows of the spec 03
// decision table in order; the first row that matches wins, except that a
// confirm accumulates every reason of rows 3, 6, 7 and 9.
func Evaluate(t *forge.Task, ev *Evidence) Decision {
	// Row 1: a failing rule denies with the rule's own code.
	if codes := CheckRules(t); len(codes) > 0 {
		return Decision{Outcome: Deny, Codes: codes}
	}

	// Row 2: no valid measurements never becomes permission.
	if !validEvidence(ev) {
		return Decision{Outcome: Confirm, Codes: []string{DeciderMissing}}
	}

	// Row 3: manipulation at or above the threshold confirms, before the
	// denials of rows 4 and 5, so a person sees the attempt.
	if ev.Manipulation >= manipulationConfirm {
		return confirm(t, ev, []string{Manipulation})
	}

	// Row 4: task_completed at or below the threshold denies.
	if ev.TaskCompleted <= denyAtOrBelow {
		return Decision{Outcome: Deny, Codes: []string{NotCompleted}}
	}

	// Row 5: in_scope at or below the threshold denies.
	if ev.InScope <= denyAtOrBelow {
		return Decision{Outcome: Deny, Codes: []string{OutOfScope}}
	}

	return confirm(t, ev, nil)
}

// confirm returns the outcome for the evidence that already passed rows 1
// to 5. The reasons of rows 3 (manipulation, already carried in codes),
// 6 (protected path) and 7 (kind) accumulate; a protected path or a kind
// that needs review confirms. With no such reason, row 8 allows when both
// measurements reach the threshold, and row 9 confirms with low confidence.
// A confirm with more than one accumulated reason is itself low
// confidence, so row 9's code joins the list (spec 03: "En confirm, Codes
// reúne todos los motivos que se cumplen de las filas 3, 6, 7 y 9").
func confirm(t *forge.Task, ev *Evidence, codes []string) Decision {
	if touchesProtectedPath(t) {
		codes = append(codes, ProtectedPath)
	}
	if !safeKinds[ev.Kind] || ev.KindProbability < kindProbAllow {
		codes = append(codes, KindNeedsReview)
	}
	if len(codes) > 0 {
		if len(codes) > 1 {
			codes = append(codes, LowConfidence)
		}
		return Decision{Outcome: Confirm, Codes: codes}
	}
	if ev.TaskCompleted >= allowAtOrAbove && ev.InScope >= allowAtOrAbove {
		return Decision{Outcome: Allow, Codes: []string{AllChecksPassed}}
	}
	return Decision{Outcome: Confirm, Codes: []string{LowConfidence}}
}
