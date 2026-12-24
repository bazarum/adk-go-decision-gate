// Package decider wraps Gemini Decision 2 and a fake. It is the only
// importer of exp/classifier.
package decider

import (
	"context"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
	"github.com/bazarum/adk-go-decision-gate/internal/gate"
)

// Decider measures the four questions over the original task and diff.
type Decider interface {
	Measure(ctx context.Context, t *forge.Task) (*gate.Evidence, error)
}

// NoEvidence is the placeholder decider used until the Gemini Decision 2
// implementation lands (stream-2). It reports no evidence and no error, so
// the gate resolves every merge to confirm, never to permission. It exists
// only so main.go can wire a fully built Decider into the agent.
type NoEvidence struct{}

// Measure always returns nil evidence, so the gate resolves every merge to
// confirm, never to permission. The real Measure (stream-2) makes exactly
// one call on the client built by NewClassifier, bounded by
// context.WithTimeout with decider.MeasureTimeout (5 s) and with no second
// attempt; the 5 s budget and the single attempt live here, at construction.
func (NoEvidence) Measure(ctx context.Context, t *forge.Task) (*gate.Evidence, error) {
	return nil, nil
}