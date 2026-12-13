package svg2image

import (
	"testing"
)

func TestSplitDashRunsBoundsFragmentationWork(t *testing.T) {
	points := []pathPoint{{0, 0}, {1, 0}}
	// This would otherwise create tens of millions of alternating dash runs.
	if runs := splitDashRuns(points, false, []float64{1e-8, 1e-8}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for over-budget dash pattern, want rejection", len(runs))
	}
}

func TestSplitDashRunsRejectsNonAdvancingFloatingPointStep(t *testing.T) {
	points := []pathPoint{{0, 0}, {1e300, 0}}
	if runs := splitDashRuns(points, false, []float64{1e-300, 1e-300}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for non-advancing dash steps, want rejection", len(runs))
	}
}
