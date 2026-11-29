package teakit

import (
	"slices"
	"testing"
)

// Aliasing the plan to the caller's slices can overwrite the read-only
// baseline before it is checked. Delete this test with CloseChecks.
func TestCloseChecksKeepsCallerStateOnRefusal(t *testing.T) {
	options := []Option{
		{Label: "Runtime", ReadOnly: "not installed"},
		{Label: "Editor", Requires: []int{0}},
		{Label: "Workbench", Requires: []int{1}},
	}
	checked := []bool{false, false, false}
	wantOrigins := []CheckOrigin{{}, {}, {Direct: true}}
	origins := slices.Clone(wantOrigins)
	if err := CloseChecks(options, checked, origins); err == nil {
		t.Fatal("closed a selection through an unchecked read-only prerequisite")
	}
	if slices.Contains(checked, true) || !slices.Equal(origins, wantOrigins) {
		t.Fatalf("refused closure changed checked to %v and origins to %v", checked, origins)
	}
}
