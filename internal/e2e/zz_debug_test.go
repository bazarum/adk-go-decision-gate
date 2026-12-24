package e2e

import (
	"context"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/agent"
	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

func TestZZDebug6(t *testing.T) {
	mt := &agent.MergeTool{
		CheckRules: func(t2 *forge.Task) []string { t.Logf("CheckRules task=%v", t2); return nil },
		Evaluate:   nil,
	}
	res, err := mt.MergeBranch(context.Background(), "T-1")
	t.Logf("res=%+v err=%v", res, err)
}
