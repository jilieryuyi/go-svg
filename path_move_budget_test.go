package svg2image

import (
	"errors"
	"testing"
)

func TestAppendMovePathCountsInitialSubpathPoint(t *testing.T) {
	paths := make([]pathSubpath, 0, 1)
	pointCount := 0

	got, err := appendMovePath(&paths, pathPoint{3, 4}, &pointCount)
	if err != nil {
		t.Fatalf("appendMovePath: %v", err)
	}
	if pointCount != 1 {
		t.Fatalf("point count = %d, want 1", pointCount)
	}
	if len(paths) != 1 || got != &paths[0] || len(got.points) != 1 || got.points[0] != (pathPoint{3, 4}) {
		t.Fatalf("unexpected subpath after move: %#v", paths)
	}
}

func TestAppendMovePathEnforcesAggregatePointBudget(t *testing.T) {
	paths := make([]pathSubpath, 0, 1)
	pointCount := maxSVGPathPoints

	_, err := appendMovePath(&paths, pathPoint{1, 2}, &pointCount)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("appendMovePath error = %v, want ErrDocumentTooComplex", err)
	}
	if len(paths) != 0 {
		t.Fatalf("created %d subpaths after budget was exhausted", len(paths))
	}
	if pointCount != maxSVGPathPoints {
		t.Fatalf("point count changed to %d after rejection", pointCount)
	}
}
