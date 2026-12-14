package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestEnsureBackgroundSurfaceOwnsBudgetedTransparentPixels(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	bounds := image.Rect(2, 3, 6, 8)
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("ensureBackgroundSurface() error = %v", err)
	}
	frame := budget.background
	if frame.surface == nil || frame.surface.Bounds() != bounds {
		t.Fatalf("owned surface = %#v, want bounds %v", frame.surface, bounds)
	}
	if frame.release == nil || budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("surface budget = %d, release present = %v", budget.usedPixels, frame.release != nil)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := frame.surface.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("new background pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	restore()
	if budget.usedPixels != 0 || frame.surface != nil || frame.release != nil {
		t.Fatalf("scope restore did not release owned surface: used=%d surface=%v release=%v", budget.usedPixels, frame.surface, frame.release != nil)
	}
}

func TestAccumulateBackgroundSurfaceSharesNearestNewOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatal(err)
	}
	owned := budget.background.surface
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	if budget.background.surface != owned {
		t.Fatal("accumulate scope did not share its nearest new ancestor surface")
	}
	foreground := image.NewRGBA(image.Rect(0, 0, 2, 2))
	foreground.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(foreground, 1)
	if got := owned.RGBAAt(1, 1); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("accumulated pixel = %#v, want opaque red", got)
	}
	restoreAccumulate()
	if budget.background.surface != owned {
		t.Fatal("restoring accumulate scope lost ancestor surface")
	}
	restoreNew()
	if budget.usedPixels != 0 {
		t.Fatalf("new scope surface leaked %d budgeted pixels", budget.usedPixels)
	}
}

func TestInvalidNewBackgroundDoesNotAllocateSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{width: 0, height: 5},
		hasRegion: true, regionValid: true,
	})
	defer restore()
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatal(err)
	}
	if budget.background.surface != nil || budget.usedPixels != 0 {
		t.Fatalf("invalid new region allocated surface: surface=%v used=%d", budget.background.surface, budget.usedPixels)
	}
}

func TestNestedNewBackgroundSurfacesHaveIndependentOwners(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatal(err)
	}
	outer := budget.background.surface
	restoreInner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 3, 2)); err != nil {
		t.Fatal(err)
	}
	inner := budget.background.surface
	if inner == nil || inner == outer {
		t.Fatal("nested new scope did not receive an independent surface")
	}
	if budget.usedPixels != 10 {
		t.Fatalf("nested surface budget = %d, want 10", budget.usedPixels)
	}
	restoreInner()
	if budget.background.surface != outer || budget.usedPixels != 4 {
		t.Fatalf("inner unwind did not restore outer owner: surface=%p want=%p used=%d", budget.background.surface, outer, budget.usedPixels)
	}
	restoreOuter()
	if budget.usedPixels != 0 {
		t.Fatalf("outer surface leaked %d budgeted pixels", budget.usedPixels)
	}
}

func TestEnsureBackgroundSurfaceAllocationFailureDoesNotAttachSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 1, 1)); err != ErrTemporaryPixelLimit {
		t.Fatalf("ensureBackgroundSurface() error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if budget.background.surface != nil || budget.background.release != nil {
		t.Fatal("failed allocation left a partially initialized background owner")
	}
}
