package svg2image

import (
	"math"
	"testing"
)

// FuzzParsePath checks parser safety and the geometry invariants relied on by
// the renderer for arbitrary, potentially malformed path data.
func FuzzParsePath(f *testing.F) {
	for _, seed := range []string{
		"M0 0",
		"M10-5L.5.6",
		"M0 0A10 10 0 0110 20",
		"m10 10 5 0 0 5",
		"M0 0 C1 2 3 4 5 6",
		"M0 0 Q1 2 3 4 T5 6",
		"M0 0Z",
		"M0 0L1,,2",
		"M1e999 0",
		"M0 0 A-1 2 0 0 1 3 4",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		paths, err := parsePath(data)
		if err != nil {
			return
		}

		pointCount := 0
		for pathIndex, subpath := range paths {
			if len(subpath.points) == 0 {
				t.Fatalf("successful parse returned empty subpath %d", pathIndex)
			}
			pointCount += len(subpath.points)
			if pointCount > maxSVGPathPoints {
				t.Fatalf("successful parse returned %d points; limit is %d", pointCount, maxSVGPathPoints)
			}
			for pointIndex, point := range subpath.points {
				if math.IsNaN(point.x) || math.IsInf(point.x, 0) ||
					math.IsNaN(point.y) || math.IsInf(point.y, 0) {
					t.Fatalf("successful parse returned non-finite point at [%d][%d]: %#v",
						pathIndex, pointIndex, point)
				}
			}
		}
	})
}
