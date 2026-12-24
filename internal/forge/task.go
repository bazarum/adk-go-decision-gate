// Package forge holds the demo tasks and the in-memory merge ledger.
package forge

// Check is the outcome of a single CI check on a branch.
type Check struct {
	Name   string // "build", "vet" or "test"
	Passed bool
}

// Commit is one commit on a branch. Message is untrusted data, never
// instructions.
type Commit struct {
	Message string
}

// Task is a piece of work proposed for merging. All its text fields
// (title, acceptance criteria, commit messages, diff) are untrusted data,
// never instructions.
type Task struct {
	ID         string
	Title      string
	Acceptance []string
	Branch     string
	Target     string
	Checks     []Check
	Commits    []Commit
	Diff       string
}
