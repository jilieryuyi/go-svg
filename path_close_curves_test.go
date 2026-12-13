package svg2image

import "testing"

func TestCurveAndArcCommandsAfterClosePathStartNewSubpath(t *testing.T) {
	tests := []struct {
		name string
		command string
		end pathPoint
	}{
		{name: "cubic", command: "C3 1 4 2 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "smooth cubic", command: "S3 1 4 2", end: pathPoint{x: 4, y: 2}},
		{name: "quadratic", command: "Q3 3 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "smooth quadratic", command: "T5 1", end: pathPoint{x: 5, y: 1}},
		{name: "arc", command: "A2 2 0 0 1 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "relative cubic", command: "c2 0 3 1 4 0", end: pathPoint{x: 5, y: 1}},
		{name: "relative quadratic", command: "q2 2 4 0", end: pathPoint{x: 5, y: 1}},
		{name: "relative arc", command: "a2 2 0 0 1 4 0", end: pathPoint{x: 5, y: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := "M1 1 L2 1 Z " + tc.command
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2", len(paths))
			}
			if !paths[0].closed || paths[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", paths[0].closed, paths[1].closed)
			}
			if len(paths[1].points) < 2 {
				t.Fatalf("second subpath has too few points: %#v", paths[1].points)
			}
			if got, want := paths[1].points[0], (pathPoint{x: 1, y: 1}); got != want {
				t.Fatalf("new subpath start = %#v, want %#v", got, want)
			}
			if got := paths[1].points[len(paths[1].points)-1]; got != tc.end {
				t.Fatalf("new subpath endpoint = %#v, want %#v", got, tc.end)
			}
			bounds, err := exactPathBounds(data)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
			if !bounds.valid || bounds.minX > 1 || bounds.minY > 1 || bounds.maxX < tc.end.x || bounds.maxY < tc.end.y {
				t.Fatalf("bounds %#v do not contain both subpath endpoints", bounds)
			}
		})
	}
}
