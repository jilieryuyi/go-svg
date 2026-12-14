package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedBackgroundSeedUsesNearestDisabledNewCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})

	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	disabledAncestor := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	inner := &backgroundContext{
		parent: disabledAncestor,
		mode: enableBackgroundNew,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: inner}
	dst := image.NewRGBA(bounds)

	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed nested background scope: %v", err)
	}
	if inner.surface == nil {
		t.Fatal("nested background surface was not initialized")
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("nested surface pixel = %#v, want nearest ancestor new canvas, even when its filter input is unavailable", got)
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels = %d, want 1", budget.usedPixels)
	}
	if inner.release != nil {
		inner.release()
		inner.release = nil
		inner.surface = nil
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}
