package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundSnapshotPreservesTransformedRegionAndPublishedPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background

	// Rotate the user-space region clockwise and translate it into the
	// destination. Its device-space footprint is [2,3) x [0,2).
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner backdrop: %v", err)
	}

	layer, releaseLayer, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate foreground layer: %v", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := layer.PixOffset(x, y)
			layer.Pix[i] = 0
			layer.Pix[i+1] = 255
			layer.Pix[i+2] = 0
			layer.Pix[i+3] = 255
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)
	releaseLayer()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			want := x == 2 && (y == 0 || y == 1)
			got := owner.surface.RGBAAt(x, y).A == 255
			if got != want {
				t.Errorf("owner backdrop alpha at (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push transformed-region snapshot: %v", err)
	}
	snapshot := budget.background
	if !snapshot.regionMapped || snapshot.regionEmpty ||
		snapshot.regionDeviceBounds != owner.regionDeviceBounds ||
		snapshot.regionTransform != owner.regionTransform ||
		snapshot.regionInverse != owner.regionInverse {
		t.Fatal("snapshot did not preserve the owner's transformed region mapping")
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			want := x == 2 && (y == 0 || y == 1)
			got := snapshot.surface.RGBAAt(x, y).A == 255
			if got != want {
				t.Errorf("snapshot alpha at (%d,%d) = %v, want %v", x, y, got, want)
			}
			if gotRegion := backgroundPixelInRegion(snapshot, x, y); gotRegion != want {
				t.Errorf("snapshot region membership at (%d,%d) = %v, want %v", x, y, gotRegion, want)
			}
		}
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatal("snapshot restore did not reinstate the owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
