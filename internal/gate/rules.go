package gate

import "github.com/bazarum/adk-go-decision-gate/internal/forge"

// Rule codes.
const (
	TaskNotFound     = "task_not_found"
	ChecksNotPassed  = "checks_not_passed"
)

// CheckRules needs no model. A non-empty result means deny.
func CheckRules(t *forge.Task) []string {
	panic("not implemented")
}

// Evaluate is pure: same input, same decision. A nil Evidence never becomes
// permission; it leads to confirm.
func Evaluate(t *forge.Task, ev *Evidence) Decision {
	panic("not implemented")
}