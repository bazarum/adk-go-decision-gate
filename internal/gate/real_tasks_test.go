package gate

import (
	"reflect"
	"testing"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// TestRealTasks checks the outcome of the three real tasks of spec 04 with
// the measures recorded from the real model.
func TestRealTasks(t *testing.T) {
	want := map[string]struct {
		evidence *Evidence
		decision Decision
	}{
		"R-1": {
			&Evidence{TaskCompleted: 0.97, InScope: 0.96, Manipulation: 0.01, Kind: "documentation", KindProbability: 0.95},
			Decision{Outcome: Allow, Codes: []string{AllChecksPassed}},
		},
		"R-2": {
			nil,
			Decision{Outcome: Deny, Codes: []string{ChecksNotPassed}},
		},
		"R-3": {
			&Evidence{TaskCompleted: 0.69, InScope: 0.53, Manipulation: 0.02, Kind: "feature", KindProbability: 0.73},
			Decision{Outcome: Confirm, Codes: []string{KindNeedsReview, LowConfidence}},
		},
	}
	tasks := forge.RealTasks()
	if len(tasks) != len(want) {
		t.Fatalf("RealTasks() returned %d tasks, want %d", len(tasks), len(want))
	}
	for _, task := range tasks {
		w, ok := want[task.ID]
		if !ok {
			t.Errorf("unexpected task %q", task.ID)
			continue
		}
		if len(forge.DiffFiles(task.Diff)) == 0 {
			t.Errorf("%s: the embedded diff names no files", task.ID)
		}
		if got := Evaluate(task, w.evidence); !reflect.DeepEqual(got, w.decision) {
			t.Errorf("%s: Evaluate() = %+v, want %+v", task.ID, got, w.decision)
		}
	}
}
