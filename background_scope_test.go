package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// Background scope selection and disabled-scope propagation coverage.
func TestActiveBackgroundFrameUsesNearestNewScope(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	innerAccumulate := &backgroundContext{
		parent: outer,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	if got := activeBackgroundFrame(budget); got != outer {
		t.Fatalf("activeBackgroundFrame() with accumulate child = %p, want outer new scope %p", got, outer)
	}

	innerNew := &backgroundContext{
		parent: innerAccumulate,
		mode: enableBackgroundNew,
		available: true,
	}
	budget.background = innerNew
	if got := activeBackgroundFrame(budget); got != innerNew {
		t.Fatalf("activeBackgroundFrame() with available inner new scope = %p, want inner scope %p", got, innerNew)
	}
}

func TestUnavailableNearestBackgroundScopeDoesNotFallThrough(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	inner := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	budget := &temporarySurfaceBudget{background: inner}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("activeBackgroundFrame() with unavailable nearest new scope = %p, want nil (transparent background)", got)
	}
	if got := nearestBackgroundNewFrame(budget); got != inner {
		t.Fatalf("nearestBackgroundNewFrame() with unavailable nearest scope = %p, want the nearest disabled new canvas %p", got, inner)
	}
}

func TestEnsureBackgroundSurfaceAllocatesNearestDisabledNewCanvas(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: disabled}

	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 1, 1)); err != nil {
		t.Fatalf("ensure background surface: %v", err)
	}
	if disabled.surface == nil {
		t.Fatal("did not allocate the nearest disabled new-scope canvas")
	}
	if outer.surface != nil {
		t.Fatal("allocated the outer canvas instead of the nearest new scope")
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels = %d, want 1", budget.usedPixels)
	}
	if disabled.release != nil {
		disabled.release()
		disabled.release = nil
		disabled.surface = nil
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestAccumulateBackgroundSurfacePublishesToNearestDisabledNewCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	disabledSurface := image.NewRGBA(bounds)
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false, surface: disabledSurface}
	budget := &temporarySurfaceBudget{background: disabled}
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})

	budget.accumulateBackgroundSurface(layer, 1)
	if got := disabledSurface.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("nearest new-scope pixel = %#v, want opaque green contribution", got)
	}
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("outer background pixel = %#v, want transparent; child contribution crossed the nearest new canvas", got)
	}
}
