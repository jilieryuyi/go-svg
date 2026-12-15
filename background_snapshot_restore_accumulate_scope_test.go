package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotRestoreWaitsForNestedAccumulateScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	ownerSurface := owner.surface
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 100, A: 255})

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface
	if snapshot == owner || snapshotSurface == nil || snapshotSurface == ownerSurface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}
	if got := snapshotSurface.RGBAAt(0, 0); got != (color.RGBA{R: 100, A: 255}) {
		t.Fatalf("snapshot initial pixel = %#v, want copied owner pixel", got)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	if accumulate == snapshot || accumulate.surface != snapshotSurface {
		t.Fatal("accumulate child must be a distinct frame sharing the snapshot surface")
	}
	if budget.usedPixels != 8 {
		t.Fatalf("owner and snapshot reservation = %d, want 8", budget.usedPixels)
	}

	// A snapshot restore attempted inside a sharing accumulate frame must
	// defer: the child still relies on the snapshot-owned surface.
	restoreSnapshot()
	if budget.background != accumulate || snapshot.surface != snapshotSurface ||
		accumulate.surface != snapshotSurface || budget.usedPixels != 8 {
		t.Fatal("out-of-order restore released or detached the active accumulate backdrop")
	}
	accumulate.surface.SetRGBA(1, 1, color.RGBA{G: 140, A: 255})
	if got := snapshot.surface.RGBAAt(1, 1); got != (color.RGBA{G: 140, A: 255}) {
		t.Fatalf("accumulate frame did not share snapshot pixels: got %#v", got)
	}
	if got := owner.surface.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("accumulate write escaped into original owner: got %#v", got)
	}

	restoreAccumulate()
	if budget.background != snapshot || snapshot.surface != snapshotSurface ||
		budget.usedPixels != 8 {
		t.Fatal("accumulate restore did not reinstate the still-live snapshot")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil ||
		budget.usedPixels != 4 {
		t.Fatalf("snapshot retry did not release only its surface: background=%p surface=%p release=%v reserved=%d",
			budget.background, snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	if got := owner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 100, A: 255}) {
		t.Fatalf("snapshot cleanup changed owner pixels: got %#v", got)
	}

	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil ||
		budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked state: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}
