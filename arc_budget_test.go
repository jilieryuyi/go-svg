package svg2image

import (
	"errors"
	"testing"
)

func TestArcToPointsRejectsExceedingRemainingPointBudget(t *testing.T) {
	_, err := arcToPoints(pathPoint{0, 0}, pathPoint{20, 0}, 10, 10, 0, false, true, 0.25, 1)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arcToPoints error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestArcToPointsChecksBudgetForDegenerateArc(t *testing.T) {
	_, err := arcToPoints(pathPoint{0, 0}, pathPoint{10, 0}, 0, 10, 0, false, true, 0.25, 0)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arcToPoints error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestArcToPointsSameEndpointNeedsNoAdditionalPoints(t *testing.T) {
	points, err := arcToPoints(pathPoint{2, 3}, pathPoint{2, 3}, 10, 10, 0, false, true, 0.25, 0)
	if err != nil {
		t.Fatalf("arcToPoints returned error: %v", err)
	}
	if len(points) != 0 {
		t.Fatalf("arc point count = %d, want 0", len(points))
	}
}
