package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope(t *testing.T) {
	outerSurface := image.NewRGBA(image.Rect(0, 0, 1, 1))
	outerSurface.SetRGBA(0, 0, colorRGBA(40, 80, 120, 160))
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
	if got := outerSurface.RGBAAt(0, 0); got != (colorRGBA(40, 80, 120, 160)) {
		t.Fatalf("outer backdrop pixel changed to %#v; unavailable middle scope must prevent ancestor snapshot access", got)
	}
}

func colorRGBA(r, g, b, a uint8) color.RGBA {
	return color.RGBA{R: r, G: g, B: b, A: a}
}
