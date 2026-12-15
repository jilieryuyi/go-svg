package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedSnapshotFromAccumulateChildRetainsTransformedRegionIsolation(t *testing.T) {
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
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			owner.surface.SetRGBA(x, y, color.RGBA{R: 20, G: 40, B: 60, A: 255})
		}
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulate := budget.background
	if accumulate == outer || accumulate.surface != outer.surface {
		t.Fatal("accumulate child must share the outer snapshot surface")
	}

	// The accumulate frame shares its ancestor's storage. Inject an invalid
	// pixel through that alias to ensure the next snapshot enforces the
	// inherited transformed region instead of trusting the shared surface.
	accumulate.surface.SetRGBA(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push snapshot from accumulate child: %v", err)
	}
	inner := budget.background
	if inner == outer || inner == accumulate || inner.regionTransform != transform ||
		inner.regionInverse != owner.regionInverse ||
		inner.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("snapshot created from accumulate child did not inherit the nearest new frame's transformed region")
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := inner.surface.RGBAAt(x, y)
			inside := x == 2 && (y == 0 || y == 1)
			if inside {
				if got != (color.RGBA{R: 20, G: 40, B: 60, A: 255}) {
					t.Errorf("inner snapshot pixel inside transformed region (%d,%d) = %#v, want original in-region pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("inner snapshot copied shared out-of-region pixel (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreInner()
	if budget.background != accumulate {
		t.Fatal("inner snapshot restore did not reinstate accumulate child")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("accumulate restore did not reinstate outer snapshot")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate owner")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
