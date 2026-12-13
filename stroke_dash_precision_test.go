package svg2image

import "testing"

func TestSplitDashRunsPreservesTinyPathIntervals(t *testing.T) {
	points := []pathPoint{{0, 0}, {5e-11, 0}}
	runs := splitDashRuns(points, false, []float64{2.5e-11, 2.5e-11}, 0)
	if len(runs) != 1 || len(runs[0]) != 2 {
		t.Fatalf("got tiny dash runs %#v, want one two-point run", runs)
	}
	if runs[0][0] != (pathPoint{0, 0}) || runs[0][1] != (pathPoint{2.5e-11, 0}) {
		t.Fatalf("tiny dash endpoints = %#v, want (0,0) and (2.5e-11,0)", runs[0])
	}
}
