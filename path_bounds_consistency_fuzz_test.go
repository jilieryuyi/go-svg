package svg2image

import (
	"math"
	"testing"
)

// FuzzExactPathBoundsContainsFlattenedPoints checks the key contract shared
// by the analytic bounds walker and renderer: every point emitted by path
// flattening must lie inside the exact geometry bounds.
func FuzzExactPathBoundsContainsFlattenedPoints(f *testing.F) {
	for _, seed := range []string{
		"M0 0 L10 10 Z",
		"M0 0 C10 30 20 -30 40 0",
		"M0 0 Q20 40 40 0 T80 0",
		"M-10 -20 h40 v30 a5 8 15 0 1 10 12z",
		"M0 0 A30 10 45 1 1 60 20",
		"M10 10 c0 40 40 40 40 0 s40 -40 40 0",
		"M0 0 A100 0.25 -23 1 0 40 24",
		"M0 0 C1e200 1e200 -1e200 1e200 0 0",
		"M0 0 Q5e-200 1e-199 1e-199 0",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 1<<16 {
			return
		}
		paths, parseErr := parsePathWithTolerance(data, 0.5)
		bounds, boundsErr := exactPathBounds(data)
		if parseErr != nil || boundsErr != nil {
			return
		}
		if bounds.valid && (!finitePathPoint(pathPoint{x: bounds.minX, y: bounds.minY}) ||
			!finitePathPoint(pathPoint{x: bounds.maxX, y: bounds.maxY})) {
			t.Fatalf("exact bounds contain non-finite coordinates: %#v", bounds)
		}
		if !bounds.valid {
			for _, path := range paths {
				if len(path.points) != 0 {
					t.Fatalf("renderer produced points but exact bounds are invalid")
				}
			}
			return
		}

		scale := math.Max(math.Max(math.Abs(bounds.minX), math.Abs(bounds.minY)),
			math.Max(math.Abs(bounds.maxX), math.Abs(bounds.maxY)))
		margin := math.Max(scale*1e-12, math.SmallestNonzeroFloat64)
		for pathIndex, path := range paths {
			for pointIndex, point := range path.points {
				if !finitePathPoint(point) {
					t.Fatalf("flattened point %d:%d is non-finite: %#v", pathIndex, pointIndex, point)
				}
				if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
					point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
					t.Fatalf("flattened point %d:%d %#v escaped exact bounds %#v (margin %g)",
						pathIndex, pointIndex, point, bounds, margin)
				}
			}
		}
	})
}
