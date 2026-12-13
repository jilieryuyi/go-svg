package svg2image

import (
	"math"
	"testing"
)

// FuzzExactPathBoundsContainFlattenedPoints checks that the analytical
// geometry bounds never exclude points produced by the renderer's path
// flattener. This cross-checks the two independent path-processing paths.
func FuzzExactPathBoundsContainFlattenedPoints(f *testing.F) {
	for _, seed := range []string{
		"M0 0L10 10",
		"M0 0Q50 100 100 0",
		"M0 0C0 100 100 100 100 0",
		"M10 10c0 40 40 40 40 0s40 -40 40 0",
		"M0 0A10 20 30 0 1 40 50",
		"M0 0A10 20 30 1 0 40 50",
		"M0 0L10 0Z m2 3",
		"M0 0Q1e100 2e100 3e100 0",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		paths, parseErr := parsePath(data)
		if parseErr != nil {
			return
		}
		bounds, boundsErr := exactPathBounds(data)
		if boundsErr != nil {
			t.Fatalf("exactPathBounds(%q) rejected data accepted by parsePath: %v", data, boundsErr)
		}

		for pathIndex, subpath := range paths {
			for pointIndex, point := range subpath.points {
				if !bounds.valid {
					t.Fatalf("non-empty geometry has invalid bounds for %q", data)
				}
				// Allow a small relative margin for floating-point evaluation
				// differences between curve flattening and extrema solving.
				scale := math.Max(1, math.Max(math.Abs(point.x), math.Abs(point.y)))
				margin := scale * 1e-12
				if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
					point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
					t.Fatalf("bounds %#v exclude flattened point [%d][%d] %#v for %q",
						bounds, pathIndex, pointIndex, point, data)
				}
			}
		}
	})
}
