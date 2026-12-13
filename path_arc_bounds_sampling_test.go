package svg2image

import (
	"fmt"
	"math"
	"testing"
)

// TestExactPathBoundsArcContainsFlattenedSamples checks that analytic arc
// extrema enclose the independently generated polyline used by the renderer.
// It covers all large-arc/sweep combinations, rotated ellipses, corrected
// radii, eccentric ellipses, and coordinate scales that stress normalization.
func TestExactPathBoundsArcContainsFlattenedSamples(t *testing.T) {
	cases := []struct {
		name                 string
		start, end           pathPoint
		rx, ry, rotation     float64
	}{
		{
			name: "rotated ellipse",
			start: pathPoint{x: -17, y: 8}, end: pathPoint{x: 29, y: -13},
			rx: 31, ry: 7, rotation: 37,
		},
		{
			name: "radius correction",
			start: pathPoint{x: 0, y: 0}, end: pathPoint{x: 80, y: 12},
			rx: 9, ry: 4, rotation: 71,
		},
		{
			name: "high eccentricity",
			start: pathPoint{x: 4, y: -3}, end: pathPoint{x: 44, y: 21},
			rx: 100, ry: 0.25, rotation: -23,
		},
		{
			name: "large coordinates",
			start: pathPoint{x: -8e199, y: 3e199}, end: pathPoint{x: 7e199, y: -6e199},
			rx: 9e199, ry: 4e199, rotation: 113,
		},
		{
			name: "small coordinates",
			start: pathPoint{x: -8e-200, y: 3e-200}, end: pathPoint{x: 7e-200, y: -6e-200},
			rx: 9e-200, ry: 4e-200, rotation: 113,
		},
	}

	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				name := fmt.Sprintf("%s/large=%v/sweep=%v", tc.name, largeArc, sweep)
				t.Run(name, func(t *testing.T) {
					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry, tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(math.Max(math.Abs(tc.start.x), math.Abs(tc.start.y)),
						math.Max(math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)), math.Max(tc.rx, tc.ry)))
					if scale == 0 {
						scale = 1
					}
					tolerance := scale * 1e-8
					if tc.name == "small coordinates" {
						tolerance = 1e-208
					}
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation,
						largeArc, sweep, math.Max(tolerance/8, math.SmallestNonzeroFloat64), maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					for i, point := range points {
						if point.x < bounds.minX-tolerance || point.x > bounds.maxX+tolerance ||
							point.y < bounds.minY-tolerance || point.y > bounds.maxY+tolerance {
							t.Fatalf("sample %d %#v escaped analytic bounds %#v (margin %g)", i, point, bounds, tolerance)
						}
					}
				})
			}
		}
	}
}
