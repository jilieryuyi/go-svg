package svg2image

import "testing"

func TestDrawingCommandAfterClosePathStartsNewSubpath(t *testing.T) {
	for _, tc := range []struct {
		name string
		command string
		end pathPoint
	}{
		{name: "lineto", command: "L4 5", end: pathPoint{x: 4, y: 5}},
		{name: "horizontal lineto", command: "H4", end: pathPoint{x: 4, y: 1}},
		{name: "vertical lineto", command: "V5", end: pathPoint{x: 1, y: 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := "M1 1 L2 1 Z " + tc.command
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2: %#v", len(paths), paths)
			}
			if !paths[0].closed || paths[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", paths[0].closed, paths[1].closed)
			}
			if len(paths[1].points) != 2 {
				t.Fatalf("second subpath points = %#v, want start and endpoint", paths[1].points)
			}
			if got, want := paths[1].points[0], (pathPoint{x: 1, y: 1}); got != want {
				t.Fatalf("new subpath start = %#v, want %#v", got, want)
			}
			if got := paths[1].points[1]; got != tc.end {
				t.Fatalf("new subpath endpoint = %#v, want %#v", got, tc.end)
			}
		})
	}
}
