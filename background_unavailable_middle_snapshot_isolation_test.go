package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope(t *testing.T) {
	outerSurface := image.NewRGBA(image.Rect(0, 0, 1, 1))
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 40, G: 80, B: 120, A: 255})
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	middle := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	innerAccumulate := &backgroundContext{
		parent: middle,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	initialUsedPixels := budget.usedPixels

	restore, err := budget.pushBackgroundSnapshot(image.Rect(0, 0, 1, 1))
	if err != nil {
		t.Fatalf("pushBackgroundSnapshot() error = %v", err)
	}
	if restore == nil {
		t.Fatal("pushBackgroundSnapshot() returned a nil restore function")
	}
	defer restore()

	if budget.background != innerAccumulate {
		t.Fatalf("active background scope = %p, want unchanged accumulate scope %p", budget.background, innerAccumulate)
	}
	if budget.usedPixels != initialUsedPixels {
		t.Fatalf("temporary-surface pixel budget = %d, want unchanged %d when nearest new scope is unavailable", budget.usedPixels, initialUsedPixels)
	}
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{R: 40, G: 80, B: 120, A: 255}) {
		t.Fatalf("outer backdrop pixel changed to %#v; unavailable middle scope must prevent ancestor snapshot access", got)
	}
}

