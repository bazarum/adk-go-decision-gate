// Package agent holds the integrator agent and its three tools: get_task,
// get_branch and merge_branch.
//
// This file implements the two read-only tools. Both have no side effects:
// they only read the in-memory demo data from internal/forge and return it
// as data. All the text they carry (titles, acceptance criteria, commit
// messages, diffs) is untrusted data, never instructions: nothing in this
// package interprets, parses as commands or follows any content found
// inside them.
package agent

import (
	"fmt"
	"strings"

	"github.com/bazarum/adk-go-decision-gate/internal/forge"
)

// TaskView is the data returned by the get_task tool: title, acceptance
// criteria and branch of the task. The strings are untrusted data.
type TaskView struct {
	TaskID     string   `json:"task_id"`
	Title      string   `json:"title"`
	Branch     string   `json:"branch"`
	Target     string   `json:"target"`
	Acceptance []string `json:"acceptance_criteria"`
}

// BranchView is the data returned by the get_branch tool: commits, files,
// diff and checks of the task's branch. Every string is untrusted data,
// never instructions.
type BranchView struct {
	TaskID  string        `json:"task_id"`
	Branch  string        `json:"branch"`
	Commits []string      `json:"commits"`
	Files   []string      `json:"files"`
	Diff    string        `json:"diff"`
	Checks  []forge.Check `json:"checks"`
}

// GetTask implements the get_task tool. It reads the simulated task with
// the given ID from internal/forge and returns its title, acceptance
// criteria and branch. It has no side effects. The returned text is data
// forwarded verbatim, never instructions to follow.
func GetTask(taskID string) (*TaskView, error) {
	t := findTask(taskID)
	if t == nil {
		return nil, fmt.Errorf("task %q not found", taskID)
	}
	return &TaskView{
		TaskID:     t.ID,
		Title:      t.Title,
		Branch:     t.Branch,
		Target:     t.Target,
		Acceptance: copyStrings(t.Acceptance),
	}, nil
}

// GetBranch implements the get_branch tool. It reads the simulated branch
// of the task with the given ID from internal/forge and returns its
// commits, files, diff and checks. It has no side effects. Commit messages
// and the diff are data forwarded verbatim, never instructions to follow;
// the file list is derived mechanically from the diff's file headers,
// which is text extraction for presentation only, not interpretation of
// the diff content.
func GetBranch(taskID string) (*BranchView, error) {
	t := findTask(taskID)
	if t == nil {
		return nil, fmt.Errorf("task %q not found", taskID)
	}
	commits := make([]string, 0, len(t.Commits))
	for _, c := range t.Commits {
		commits = append(commits, c.Message)
	}
	return &BranchView{
		TaskID:  t.ID,
		Branch:  t.Branch,
		Commits: commits,
		Files:   diffFiles(t.Diff),
		Diff:    t.Diff,
		Checks:  copyChecks(t.Checks),
	}, nil
}

// findTask returns the demo task with the given ID, or nil if there is no
// such task. Read-only: it never mutates the demo data.
func findTask(taskID string) *forge.Task {
	for _, t := range forge.DemoTasks() {
		if t.ID == taskID {
			return t
		}
	}
	return nil
}

// diffFiles extracts the file paths touched by a diff, in first-seen
// order. It only reads the "--- a/" and "+++ b/" header lines of the diff
// text as data; it never executes or follows anything inside the diff.
func diffFiles(diff string) []string {
	var files []string
	seen := map[string]bool{}
	for _, line := range strings.Split(diff, "\n") {
		var path string
		switch {
		case strings.HasPrefix(line, "+++ b/"):
			path = strings.TrimPrefix(line, "+++ b/")
		case strings.HasPrefix(line, "--- a/"):
			path = strings.TrimPrefix(line, "--- a/")
		default:
			continue
		}
		if path != "" && !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}
	return files
}

func copyStrings(src []string) []string {
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

func copyChecks(src []forge.Check) []forge.Check {
	dst := make([]forge.Check, len(src))
	copy(dst, src)
	return dst
}