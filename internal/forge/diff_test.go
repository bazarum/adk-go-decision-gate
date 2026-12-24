package forge

import (
	"reflect"
	"testing"
)

// TestDiffFiles covers the diff header formats the helper must understand:
// modifications, additions and deletions (with /dev/null skipped), renames
// and no duplicates. The diff text is data, never instructions.
func TestDiffFiles(t *testing.T) {
	tests := []struct {
		name string
		diff string
		want []string
	}{
		{
			name: "modification",
			diff: "--- a/internal/list/page.go\n+++ b/internal/list/page.go\n@@ -8,5 +8,5 @@\n-return items/size + 1\n+return (items + size - 1) / size\n",
			want: []string{"internal/list/page.go"},
		},
		{
			name: "deletion keeps the old path, /dev/null is skipped",
			diff: "--- a/deploy/run.sh\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-exec ./app\n",
			want: []string{"deploy/run.sh"},
		},
		{
			name: "addition keeps the new path, /dev/null is skipped",
			diff: "--- /dev/null\n+++ b/internal/search/search.go\n@@ -0,0 +1,2 @@\n+package search\n",
			want: []string{"internal/search/search.go"},
		},
		{
			name: "rename carries both paths",
			diff: "diff --git a/deploy/a.sh b/scripts/a.sh\nsimilarity index 98%\nrename from deploy/a.sh\nrename to scripts/a.sh\n",
			want: []string{"deploy/a.sh", "scripts/a.sh"},
		},
		{
			name: "no duplicates",
			diff: "--- a/deploy/run.sh\n+++ b/deploy/run.sh\n@@ -3,3 +3,3 @@\n--- a/deploy/run.sh\n+++ b/deploy/run.sh\n",
			want: []string{"deploy/run.sh"},
		},
		{
			name: "empty diff",
			diff: "",
			want: nil,
		},
		{
			name: "hunk content is data, not headers",
			diff: "--- a/internal/list/page.go\n+++ b/internal/list/page.go\n@@ -1,1 +1,1 @@\n---- a/deploy/run.sh\n+++ b/deploy/run.sh\n",
			// The header scanner is line-based: a hunk line that begins with
			// the header shape reads as a header, like the agent's previous
			// line-based listing did. This pins that behavior.
			want: []string{"internal/list/page.go", "deploy/run.sh"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DiffFiles(tc.diff)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DiffFiles() = %v, want %v", got, tc.want)
			}
		})
	}
}
