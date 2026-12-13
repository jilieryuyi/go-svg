package svg2image

import (
	"math"
	"testing"
)

func TestArcSamplesStayInsideExactBounds(t *testing.T) {
	tests := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
		largeArc, sweep bool
	}{
		{
			name: "ordinary rotated ellipse",
			start: pathPoint{3, -4}, end: pathPoint{27, 13},
			rx: 18, ry: 9, rotation: 37, sweep: true,
		},
		{
			name: "highly eccentric ellipse",
			start: pathPoint{0, 0}, end: pathPoint{1e100, 0},
			rx: 1e100, ry: 1e-100, rotation: 0, sweep: true,
		},
		{
			name: "radius correction just above threshold",
			start: pathPoint{0, 0}, end: pathPoint{20.0000000001, 0},
			rx: 10, ry: 10, rotation: 0, sweep: true,
		},
		{
			name: "near semicircle with rotation",
			start: pathPoint{-7, 2}, end: pathPoint{7, 2.0000001},
			rx: 7.000001, ry: 3.5, rotation: 89.999, sweep: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation,
				tc.largeArc, tc.sweep, 0.01, maxSVGPathPoints)
			if err != nil {
				t.Fatalf("arcToPoints: %v", err)
			}
			var bounds floatBounds
			if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
				tc.rotation, tc.largeArc, tc.sweep); err != nil {
				t.Fatalf("exactArcBounds: %v", err)
			}
			if !bounds.valid {
				t.Fatal("exactArcBounds returned invalid bounds")
			}

			scale := math.Max(1, math.Max(math.Abs(tc.start.x), math.Max(math.Abs(tc.start.y),
				math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
			margin := scale * 2e-12
			for i, p := range points {
				if p.x < bounds.minX-margin || p.x > bounds.maxX+margin ||
					p.y < bounds.minY-margin || p.y > bounds.maxY+margin {
					t.Fatalf("sample %d (%g,%g) escaped bounds [%g,%g]x[%g,%g]",
						i, p.x, p.y, bounds.minX, bounds.maxX, bounds.minY, bounds.maxY)
				}
			}
		})
	}
}
