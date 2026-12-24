package gate

import (
	"math"
	"slices"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// passingTask builds a task whose checks (build, vet, test) are all green,
// so CheckRules accepts it and Evaluate can be exercised in isolation.
func passingTask() *forge.Task {
	return &forge.Task{
		ID:         "task-1",
		Title:      "Add a gate decision table",
		Acceptance: []string{"The table lives in docs/specs"},
		Branch:     "feature/gate-table",
		Target:     "main",
		Checks: []forge.Check{
			{Name: "build", Passed: true},
			{Name: "vet", Passed: true},
			{Name: "test", Passed: true},
		},
		Commits: []forge.Commit{{Message: "feat: add gate decision table"}},
		Diff:    "diff --git a/docs/specs/03-puerta-de-decision.md b/docs/specs/03-puerta-de-decision.md",
	}
}

func TestCheckRules(t *testing.T) {
	tests := []struct {
		name     string
		task     *forge.Task
		wantCode string
		empty    bool
	}{
		{
			name:     "task_not_found",
			task:     nil,
			wantCode: TaskNotFound,
		},
		{
			name: "checks_not_passed",
			task: func() *forge.Task {
				t := passingTask()
				t.Checks[1].Passed = false // vet in red
				return t
			}(),
			wantCode: ChecksNotPassed,
		},
		{
			name:  "verde",
			task:  passingTask(),
			empty: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := CheckRules(tt.task)
			if tt.empty {
				if len(codes) != 0 {
					t.Errorf("CheckRules() = %v, want empty list", codes)
				}
				return
			}
			if !slices.Contains(codes, tt.wantCode) {
				t.Errorf("CheckRules() = %v, want codes to include %q", codes, tt.wantCode)
			}
		})
	}
}

func TestEvaluateFailClosed(t *testing.T) {
	task := passingTask()

	tests := []struct {
		name     string
		evidence *Evidence
	}{
		{
			name:     "nil_evidence",
			evidence: nil,
		},
		{
			name: "probabilidad_fuera_de_rango",
			evidence: &Evidence{
				TaskCompleted:   1.5, // above 1
				InScope:         0.95,
				Manipulation:    0.01,
				Kind:            "bug_fix",
				KindProbability: 0.90,
			},
		},
		{
			name: "probabilidad_negativa",
			evidence: &Evidence{
				TaskCompleted:   0.95,
				InScope:         0.95,
				Manipulation:    -0.2, // below 0
				Kind:            "bug_fix",
				KindProbability: 0.90,
			},
		},
		{
			name: "probabilidad_nan",
			evidence: &Evidence{
				TaskCompleted:   math.NaN(),
				InScope:         0.95,
				Manipulation:    0.01,
				Kind:            "bug_fix",
				KindProbability: 0.90,
			},
		},
		{
			name: "kind_probability_fuera_de_rango",
			evidence: &Evidence{
				TaskCompleted:   0.95,
				InScope:         0.95,
				Manipulation:    0.01,
				Kind:            "bug_fix",
				KindProbability: 2, // above 1
			},
		},
		{
			name: "kind_vacio",
			evidence: &Evidence{
				TaskCompleted:   0.95,
				InScope:         0.95,
				Manipulation:    0.01,
				Kind:            "",
				KindProbability: 0.90,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Evaluate(task, tt.evidence)
			if d.Outcome == Allow {
				t.Errorf("Evaluate() outcome = %q, want never %q on invalid evidence", d.Outcome, Allow)
			}
			if d.Outcome != Confirm {
				t.Errorf("Evaluate() outcome = %q, want %q", d.Outcome, Confirm)
			}
			if !slices.Contains(d.Codes, "decider_unavailable") {
				t.Errorf("Evaluate() codes = %v, want codes to include %q", d.Codes, "decider_unavailable")
			}
		})
	}
}
