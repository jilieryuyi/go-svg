package svg2image

import "testing"

func TestExactPathBoundsRejectsNonFiniteRelativeBezierControls(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 c1.7e308 0 -1.7e308 0 -1.7e308 0",
		"M1.7e308 0 q1.7e308 1 -1.7e308 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatal("parsePath unexpectedly accepted overflowing Bezier control point")
			}
			if _, err := exactPathBounds(data); err == nil {
				t.Fatal("exactPathBounds unexpectedly accepted overflowing Bezier control point")
			}
		})
	}
}
