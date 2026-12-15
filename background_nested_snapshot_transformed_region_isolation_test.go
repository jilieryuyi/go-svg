package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedBackgroundSnapshotsReapplyTransformedExplicitRegion(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ownerSurface.SetRGBA(x, y, color.RGBA{R: 12, G: 34, B: 56, A: 255})
		}
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	if outer.regionTransform != transform || outer.regionInverse != owner.regionInverse ||
		outer.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("outer snapshot did not retain transformed region metadata")
	}

	// Simulate an internal producer accidentally writing outside the region
	// after the first snapshot. A second snapshot must independently enforce
	// the inherited region instead of trusting its parent's pixel contents.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(outer, x, y) {
				outer.surface.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			}
		}
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if inner.regionTransform != transform || inner.regionInverse != owner.regionInverse ||
		inner.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("inner snapshot did not retain transformed region metadata")
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := inner.surface.RGBAAt(x, y)
			inside := x == 2 && (y == 0 || y == 1)
			if inside {
				if got != (color.RGBA{R: 12, G: 34, B: 56, A: 255}) {
					t.Errorf("inner snapshot pixel inside transformed region (%d,%d) = %#v, want owner pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("nested snapshot leaked pixel outside transformed region (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner restore did not reinstate outer snapshot")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
