package svg2image

import (
	"math"
	"testing"
)

func TestNearlyCollinearArcVectorsRemainFiniteAndBounded(t *testing.T) {
	cases := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
	}{
		{
			name: "tiny vertical separation",
			start: pathPoint{0, 0}, end: pathPoint{20, 1e-12},
			rx: 10.0000001, ry: 10, rotation: 0,
		},
		{
			name: "large coordinates with shallow chord",
			start: pathPoint{-1e8, 3}, end: pathPoint{1e8, 3.000001},
			rx: 1e8, ry: 1e8, rotation: 17,
		},
		{
			name: "almost tangent eccentric ellipse",
			start: pathPoint{0, 0}, end: pathPoint{2e6, 1e-5},
			rx: 1e6, ry: 1e-2, rotation: 0.0001,
		},
	}

	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(tc.name, func(t *testing.T) {
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep, 0.1, maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					if len(points) == 0 || points[len(points)-1] != tc.end {
						t.Fatalf("arc endpoint missing or changed: %#v", points)
					}
					for i, p := range points {
						if !finitePathPoint(p) {
							t.Fatalf("point %d is not finite: %#v", i, p)
						}
					}

					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(1, math.Max(math.Abs(tc.start.x), math.Max(math.Abs(tc.start.y),
						math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
					margin := scale * 1e-11
					for i, p := range points {
						if p.x < bounds.minX-margin || p.x > bounds.maxX+margin ||
							p.y < bounds.minY-margin || p.y > bounds.maxY+margin {
							t.Fatalf("point %d escaped analytic bounds: %#v vs %#v", i, p, bounds)
						}
					}
				})
			}
		}
	}
}

func TestNearCollinearArcBoundsMatchCompensatedSamplingAngle(t *testing.T) {
	cases := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
	}{
		{
			name: "shallow chord",
			start: pathPoint{-1e8, 3},
			end: pathPoint{1e8, 3.000001},
			rx: 1e8, ry: 1e8, rotation: 17,
		},
		{
			name: "tiny vertical separation",
			start: pathPoint{0, 0},
			end: pathPoint{20, 1e-12},
			rx: 10.0000001, ry: 10, rotation: 0,
		},
	}
	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(tc.name, func(t *testing.T) {
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep, 0.1, maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(1, math.Max(math.Abs(tc.start.x),
						math.Max(math.Abs(tc.start.y), math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
					margin := scale * 2e-12
					for i, point := range points {
						if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
							point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
							t.Fatalf("sample %d escaped exact bounds: point=%#v bounds=%#v", i, point, bounds)
						}
					}
				})
			}
		}
	}
}
