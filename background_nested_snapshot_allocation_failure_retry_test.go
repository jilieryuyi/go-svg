package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedBackgroundSnapshotAllocationFailureCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, G: 40, B: 20, A: 192})

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	if outer == nil || outer == owner || outer.parent != owner {
		t.Fatal("outer snapshot did not become a child of the owner frame")
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("outer snapshot pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})

	// Consume every remaining temporary pixel so the nested snapshot fails
	// before it can publish a child frame. The already-published outer
	// snapshot must remain active and unchanged.
	remaining := maxTemporarySurfacePixels - budget.usedPixels
	releasePressure, err := budget.reservePixels(remaining)
	if err != nil {
		t.Fatalf("reserve remaining temporary-pixel budget: %v", err)
	}
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded with an exhausted pixel budget")
	}
	if budget.background != outer {
		t.Fatal("failed nested snapshot changed the active Background frame")
	}
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("failed nested snapshot modified outer pixels: %#v", got)
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("reservation after failed nested snapshot = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels)
	}

	releasePressure()
	if budget.usedPixels != 8 {
		t.Fatalf("reservation after releasing pressure = %d, want owner+outer 8", budget.usedPixels)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested Background snapshot: %v", err)
	}
	inner := budget.background
	if inner == nil || inner == outer || inner.parent != outer {
		t.Fatal("retried nested snapshot did not become a child of the outer snapshot")
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("inner snapshot did not preserve inherited owner pixel: %#v", got)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("inner snapshot did not copy current outer snapshot pixel: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner snapshot restore did not reinstate outer frame")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
}
