package svg2image

import "testing"

func TestRelativeMoveToAfterCloseUsesClosedSubpathStart(t *testing.T) {
	const data = "M1 1 l2 0 z m3 4 l1 0"

	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", data, err)
	}
	if len(paths) != 2 {
		t.Fatalf("subpath count = %d, want 2", len(paths))
	}
	if !paths[0].closed {
		t.Fatal("first subpath should be closed")
	}
	if paths[1].closed {
		t.Fatal("second subpath should remain open")
	}
	if len(paths[1].points) != 2 {
		t.Fatalf("second subpath point count = %d, want 2", len(paths[1].points))
	}
	if got, want := paths[1].points[0], (pathPoint{x: 4, y: 5}); got != want {
		t.Fatalf("second subpath start = %#v, want %#v", got, want)
	}
	if got, want := paths[1].points[1], (pathPoint{x: 5, y: 5}); got != want {
		t.Fatalf("second subpath end = %#v, want %#v", got, want)
	}

	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", data, err)
	}
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
		bounds.maxX != 5 || bounds.maxY != 5 {
		t.Fatalf("bounds = %#v, want [1,1]-[5,5]", bounds)
	}
}

func TestClosePathResetsSmoothCurveReflectionState(t *testing.T) {
	got, err := parsePath("M0 0 C0 10 10 10 10 0 Z S20 10 30 0")
	if err != nil {
		t.Fatalf("parsePath with smooth cubic after close: %v", err)
	}
	want, err := parsePath("M0 0 C0 10 10 10 10 0 Z C10 0 20 10 30 0")
	if err != nil {
		t.Fatalf("parsePath with explicit cubic after close: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("subpath count = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].closed != want[i].closed || len(got[i].points) != len(want[i].points) {
			t.Fatalf("subpath %d differs after closepath", i)
		}
		for j := range got[i].points {
			if got[i].points[j] != want[i].points[j] {
				t.Fatalf("subpath %d point %d = %#v, want %#v", i, j, got[i].points[j], want[i].points[j])
			}
		}
	}
}
