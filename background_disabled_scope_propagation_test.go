package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestEnsureBackgroundSurfaceDoesNotAllocateOuterPastDisabledNearest(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: disabled}

	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 1, 1)); err != nil {
		t.Fatalf("ensure background surface: %v", err)
	}
	if outer.surface != nil {
		t.Fatal("allocated an outer background surface past the disabled nearest scope")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels = %d, want 0", budget.usedPixels)
	}
}

func TestAccumulateBackgroundSurfaceDoesNotPublishPastDisabledNearest(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: disabled}
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})

	budget.accumulateBackgroundSurface(layer, 1)
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("outer background pixel = %#v, want transparent; contribution crossed disabled nearest scope", got)
	}
}
