// Package gate holds the decision rules, thresholds and Evaluate. It is
// pure: no network, no clock, no global state.
package gate

// Outcome is the result of the decision gate.
type Outcome string

// Decision outcomes.
const (
	Allow   Outcome = "allow"
	Confirm Outcome = "confirm"
	Deny    Outcome = "deny"
)

// Evidence is what the decision model measured. Nil means it did not answer.
type Evidence struct {
	TaskCompleted, InScope, Manipulation float64 // P(yes)
	Kind                                 string
	KindProbability                      float64
}

// Decision is what the gate returns.
type Decision struct {
	Outcome Outcome
	Codes   []string
}
