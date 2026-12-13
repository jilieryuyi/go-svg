package svg2image

import "testing"

func TestRelativeDrawingCommandsAfterCloseUseSubpathStart(t *testing.T) {
	for _, command := range []string{
		"l3 4",
		"h3",
		"v4",
		"c1 2 3 4 5 6",
		"s3 4 5 6",
		"q1 2 3 4",
		"t3 4",
		"a5 5 0 0 1 10 10",
	} {
		t.Run(command, func(t *testing.T) {
			implicit := "M1 1 L2 1 Z " + command
			explicit := "M1 1 L2 1 Z M1 1 " + command

			got, err := parsePath(implicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", implicit, err)
			}
			want, err := parsePath(explicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", explicit, err)
			}
			if len(got) != 2 || len(want) != 2 {
				t.Fatalf("subpath counts = (%d, %d), want (2, 2)", len(got), len(want))
			}
			if !got[0].closed || got[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", got[0].closed, got[1].closed)
			}
			if got[1].points[0] != (pathPoint{x: 1, y: 1}) {
				t.Fatalf("implicit post-close start = %#v, want (1, 1)", got[1].points[0])
			}
			if len(got[1].points) != len(want[1].points) {
				t.Fatalf("post-close point counts = (%d, %d)", len(got[1].points), len(want[1].points))
			}
			for i := range got[1].points {
				if got[1].points[i] != want[1].points[i] {
					t.Fatalf("post-close point %d = %#v, want %#v", i, got[1].points[i], want[1].points[i])
				}
			}

			gotBounds, err := exactPathBounds(implicit)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", implicit, err)
			}
			wantBounds, err := exactPathBounds(explicit)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", explicit, err)
			}
			if gotBounds != wantBounds {
				t.Fatalf("implicit bounds = %#v, explicit bounds = %#v", gotBounds, wantBounds)
			}
		})
	}
}
