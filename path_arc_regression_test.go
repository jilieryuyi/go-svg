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


func TestParsePathDegenerateArcs(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []pathPoint
	}{
		{name: "zero x radius", data: "M2 3 A0 8 0 0 1 12 13", want: []pathPoint{{2, 3}, {12, 13}}},
		{name: "zero y radius", data: "M2 3 A8 0 45 1 0 12 13", want: []pathPoint{{2, 3}, {12, 13}}},
		{name: "coincident endpoints", data: "M2 3 A8 8 45 1 0 2 3", want: []pathPoint{{2, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.data, err)
			}
			if len(paths) != 1 || len(paths[0].points) != len(tt.want) {
				t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, tt.want)
			}
			for i := range tt.want {
				if paths[0].points[i] != tt.want[i] {
					t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], tt.want[i])
				}
			}
		})
	}
}

func TestParsePathRepeatedMovetoPairsBecomeLineSegments(t *testing.T) {
	paths, err := parsePath("M1 2 3 4 5 6")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	want := []pathPoint{{1, 2}, {3, 4}, {5, 6}}
	if len(paths) != 1 || len(paths[0].points) != len(want) {
		t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, want)
	}
	for i := range want {
		if paths[0].points[i] != want[i] {
			t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], want[i])
		}
	}
}
