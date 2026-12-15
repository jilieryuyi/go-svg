package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotCopiesOnlyPixelsInsideExplicitRegion(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 3}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 1, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	if err := configureBackgroundRegion(owner, identity(), bounds); err != nil {
		t.Fatalf("configure explicit Background region: %v", err)
	}
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface, owner.release = surface, release

	// Deliberately poison pixels outside the declared region. The owner
	// surface normally receives region-clipped contributions, but snapshots
	// must enforce the region boundary themselves rather than relying on
	// every producer having maintained that invariant.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			surface.SetRGBA(x, y, color.RGBA{R: 255, G: 32, B: 16, A: 255})
		}
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push explicit-region Background snapshot: %v", err)
	}
	snapshot := budget.background
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := snapshot.surface.RGBAAt(x, y)
			inside := x >= 1 && x < 3 && y == 1
			if inside {
				if got != (color.RGBA{R: 255, G: 32, B: 16, A: 255}) {
					t.Errorf("snapshot pixel inside explicit region (%d,%d) = %#v, want copied owner pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("snapshot leaked owner pixel outside explicit region (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatal("snapshot restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
