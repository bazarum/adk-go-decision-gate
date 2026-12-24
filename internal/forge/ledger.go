package forge

// Ledger records merge integrations in memory. It is idempotent: recording
// the same task twice does not duplicate the merge. Everything is lost when
// the program exits.
type Ledger struct {
	merged map[string]bool
}

// NewLedger returns an empty in-memory ledger.
func NewLedger() *Ledger {
	return &Ledger{merged: map[string]bool{}}
}

// Record marks the task as merged. Repeating a merge does not duplicate it.
func (l *Ledger) Record(taskID string) {
	if l.merged == nil {
		l.merged = map[string]bool{}
	}
	l.merged[taskID] = true
}

// Merged reports whether the task has already been merged.
func (l *Ledger) Merged(taskID string) bool {
	return l.merged[taskID]
}
