package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextKeyChangesWhenAccumulateScopePublishesBackdrop(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		generation: 9, surface: backdrop,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2, background: frame,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("accumulate-background-update", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid Background frame did not produce a Pattern cache key")
		}
		return got
	}

	before := key()
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulateFrame := budget.background
	if activeBackgroundFrame(budget) != frame {
		t.Fatal("accumulate scope did not resolve the nearest ancestor new Background frame")
	}

	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 0, color.RGBA{R: 180, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	if frame.generation != 10 {
		t.Fatalf("Background generation after accumulate contribution = %d, want 10", frame.generation)
	}
	if got := backdrop.RGBAAt(1, 0); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("published Background pixel = %#v, want opaque red contribution", got)
	}
	after := key()
	if after == before {
		t.Fatal("accumulated Background contribution reused the pre-update Pattern cache key")
	}

	restore()
	if budget.background != frame {
		t.Fatal("leaving accumulate scope did not restore the exact ancestor Background frame")
	}
	if got := key(); got != after {
		t.Fatal("popping accumulate scope changed the still-active ancestor Background cache identity")
	}
	if accumulateFrame == frame || accumulateFrame.parent != frame {
		t.Fatal("accumulate scope did not retain its own stack frame linked to the ancestor")
	}
}
