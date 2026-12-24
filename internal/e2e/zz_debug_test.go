package e2e

import (
	"context"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/agent"
)

func TestZZDebug3(t *testing.T) {
	mt := &agent.MergeTool{}
	// no recover: let the panic show
	res, err := mt.MergeBranch(context.Background(), "T-1")
	t.Logf("res=%+v err=%v", res, err)
}
