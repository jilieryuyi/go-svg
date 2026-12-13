package svg2image

import (
	"math"
	"testing"
)

func TestArcToPointsPreservesExactEndpointForAllArcFlags(t *testing.T) {
	start := pathPoint{x: 3, y: -4}
	end := pathPoint{x: 27, y: 13}

	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			points, err := arcToPoints(start, end, 18, 9, 37, largeArc, sweep, 0.25, maxSVGPathPoints)
			if err != nil {
				t.Fatalf("arcToPoints(largeArc=%v, sweep=%v): %v", largeArc, sweep, err)
			}
			if len(points) == 0 {
				t.Fatalf("arcToPoints(largeArc=%v, sweep=%v) returned no points", largeArc, sweep)
			}
			if got := points[len(points)-1]; got != end {
				t.Fatalf("arc endpoint = %#v, want exact endpoint %#v (largeArc=%v, sweep=%v)", got, end, largeArc, sweep)
			}
			for i, point := range points {
				if !finitePathPoint(point) {
					t.Fatalf("arc point %d is not finite: %#v", i, point)
				}
			}
		}
	}
}

func TestArcToPointsNormalizesEquivalentRotations(t *testing.T) {
	start := pathPoint{x: 0, y: 0}
	end := pathPoint{x: 24, y: 7}
	base, err := arcToPoints(start, end, 16, 8, 23, false, true, 0.25, maxSVGPathPoints)
	if err != nil {
		t.Fatalf("arcToPoints(base rotation): %v", err)
	}

	for _, rotation := range []float64{383, -337, 743} {
		got, err := arcToPoints(start, end, 16, 8, rotation, false, true, 0.25, maxSVGPathPoints)
		if err != nil {
			t.Fatalf("arcToPoints(rotation=%v): %v", rotation, err)
		}
		if len(got) != len(base) {
			t.Fatalf("rotation %v produced %d points, want %d", rotation, len(got), len(base))
		}
		for i := range base {
			if math.Abs(got[i].x-base[i].x) > 1e-10 || math.Abs(got[i].y-base[i].y) > 1e-10 {
				t.Fatalf("rotation %v point %d = %#v, want approximately %#v", rotation, i, got[i], base[i])
			}
		}
	}
}
