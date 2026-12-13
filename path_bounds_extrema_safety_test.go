package svg2image

import "testing"

func TestExactPathBoundsRejectsOverflowingBezierExtremaArithmetic(t *testing.T) {
	for _, data := range []string{
		"M0 0 C1.7e308 1.7e308 1.7e308 1.7e308 0 0",
		"M0 0 Q1.7e308 1.7e308 0 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := exactPathBounds(data); err == nil {
				t.Fatal("exactPathBounds unexpectedly accepted unstable extrema arithmetic")
			}
		})
	}
}

func TestExactPathBoundsStillComputesOrdinaryBezierExtrema(t *testing.T) {
	for _, data := range []string{
		"M0 0 C0 100 100 100 100 0",
		"M0 0 Q50 100 100 0",
		"M10 10 c0 40 40 40 40 0 s40 -40 40 0",
	} {
		if _, err := exactPathBounds(data); err != nil {
			t.Fatalf("exactPathBounds(%q) returned error: %v", data, err)
		}
	}
}
