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