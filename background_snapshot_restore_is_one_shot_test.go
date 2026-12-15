package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotRestoreIsOneShotAcrossNewerScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 120, A: 255})
	owner := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface: ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push Background snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.surface == owner.surface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatalf("snapshot restore selected %p, want original owner %p", budget.background, owner)
	}
	if snapshot.surface != nil || budget.usedPixels != 0 {
		t.Fatalf("snapshot cleanup incomplete: surface=%p usedPixels=%d", snapshot.surface, budget.usedPixels)
	}

	// A newer scope may be installed after the snapshot has been restored.
	restoreNewScope := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	newScope := budget.background
	if newScope == owner {
		t.Fatal("new Background scope did not create a frame")
	}

	// A duplicate invocation of the old snapshot restore must not pop the
	// newer frame or release resources that belong to that frame.
	restoreSnapshot()
	if budget.background != newScope {
		t.Fatalf("duplicate snapshot restore selected %p, want newer scope %p", budget.background, newScope)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("duplicate snapshot restore changed pixel accounting: got %d, want 0", budget.usedPixels)
	}

	restoreNewScope()
	if budget.background != owner {
		t.Fatalf("new scope restore selected %p, want original owner %p", budget.background, owner)
	}
}
