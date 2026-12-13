package svg2image

import "testing"

func TestClosePathOnMoveOnlySubpathAndRepeatedClose(t *testing.T) {
	data := "M1 1 Z Z L2 2"
	paths, err := parsePath(data)
	if err != nil { t.Fatal(err) }
	if len(paths) != 2 { t.Fatalf("got %d subpaths, want 2", len(paths)) }
	if !paths[0].closed || len(paths[0].points) != 1 { t.Fatalf("move-only subpath = %#v, want one-point closed subpath", paths[0]) }
	if paths[1].closed || len(paths[1].points) != 2 { t.Fatalf("post-close subpath = %#v", paths[1]) }
	if got, want := paths[1].points[0], (pathPoint{x:1,y:1}); got != want { t.Fatalf("post-close start = %#v, want %#v", got, want) }
	if got, want := paths[1].points[1], (pathPoint{x:2,y:2}); got != want { t.Fatalf("post-close end = %#v, want %#v", got, want) }
	bounds, err := exactPathBounds(data)
	if err != nil { t.Fatal(err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 2 || bounds.maxY != 2 { t.Fatalf("bounds = %#v", bounds) }
}

func TestConsecutiveMoveCommandsKeepIndependentSubpaths(t *testing.T) {
	data := "M1 1 M3 4 L5 6"
	paths, err := parsePath(data)
	if err != nil { t.Fatal(err) }
	if len(paths) != 2 { t.Fatalf("got %d subpaths, want 2", len(paths)) }
	if len(paths[0].points) != 1 || paths[0].points[0] != (pathPoint{x:1,y:1}) { t.Fatalf("first move-only subpath = %#v", paths[0]) }
	if len(paths[1].points) != 2 || paths[1].points[0] != (pathPoint{x:3,y:4}) || paths[1].points[1] != (pathPoint{x:5,y:6}) { t.Fatalf("second subpath = %#v", paths[1]) }
	bounds, err := exactPathBounds(data)
	if err != nil { t.Fatal(err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 5 || bounds.maxY != 6 { t.Fatalf("bounds = %#v", bounds) }
}
