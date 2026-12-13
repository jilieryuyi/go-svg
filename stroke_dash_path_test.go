package svg2image

import (
	"testing"
)

func TestSplitDashRunsCarriesPatternAcrossVertices(t *testing.T) {
	points := []pathPoint{{0, 0}, {5, 0}, {10, 0}}
	runs := splitDashRuns(points, false, []float64{7, 3}, 0)
	if len(runs) != 1 {
		t.Fatalf("got %d dash runs, want 1", len(runs))
	}
	want := []pathPoint{{0, 0}, {5, 0}, {7, 0}}
	if len(runs[0]) != len(want) {
		t.Fatalf("run has %d points, want %d: %#v", len(runs[0]), len(want), runs[0])
	}
	for i := range want {
		if runs[0][i] != want[i] {
			t.Fatalf("run point %d = %#v, want %#v", i, runs[0][i], want[i])
		}
	}
}

func TestSplitDashRunsMergesClosedSubpathAcrossSeam(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}
	runs := splitDashRuns(points, true, []float64{15, 5}, 5)
	if len(runs) != 2 {
		t.Fatalf("got %d dash runs, want 2 (including one merged across the seam): %#v", len(runs), runs)
	}
	seamRun := runs[0]
	if len(seamRun) != 3 {
		t.Fatalf("merged seam run has %d points, want 3: %#v", len(seamRun), seamRun)
	}
	want := []pathPoint{{0, 5}, {0, 0}, {10, 0}}
	for i := range want {
		if seamRun[i] != want[i] {
			t.Fatalf("seam run point %d = %#v, want %#v", i, seamRun[i], want[i])
		}
	}
}
