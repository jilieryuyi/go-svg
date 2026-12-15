package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundSnapshotRestoreWaitsForMixedAccumulateAndNewScopes(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	if accumulate.surface != snapshotSurface {
		t.Fatal("accumulate frame must share snapshot surface")
	}
	restoreNestedNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	if nestedNew == accumulate || nestedNew.surface != nil {
		t.Fatal("nested new frame must be independent and initially unallocated")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new surface: %v", err)
	}
	nestedSurface := nestedNew.surface
	if nestedSurface == snapshotSurface || budget.usedPixels != 12 {
		t.Fatalf("mixed nested reservations = %d, want 12 distinct pixels", budget.usedPixels)
	}

	// The snapshot restore is deliberately attempted while two descendants
	// are active. It must remain retryable throughout both stack transitions.
	restoreSnapshot()
	if budget.background != nestedNew || snapshot.surface != snapshotSurface ||
		accumulate.surface != snapshotSurface || nestedNew.surface != nestedSurface ||
		budget.usedPixels != 12 {
		t.Fatal("snapshot restore disturbed mixed nested scopes")
	}

	restoreNestedNew()
	if budget.background != accumulate || nestedNew.surface != nil ||
		nestedNew.release != nil || budget.usedPixels != 8 {
		t.Fatal("nested new restore did not release only its private surface")
	}
	restoreSnapshot()
	if budget.background != accumulate || snapshot.surface != snapshotSurface ||
		budget.usedPixels != 8 {
		t.Fatal("snapshot restore should still defer while accumulate descendant is active")
	}

	restoreAccumulate()
	if budget.background != snapshot || accumulate.surface != nil ||
		budget.usedPixels != 8 {
		t.Fatal("accumulate restore did not return to snapshot frame")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil ||
		snapshot.release != nil || budget.usedPixels != 4 {
		t.Fatalf("snapshot retry failed after all descendants exited: background=%p surface=%p release=%v reserved=%d",
			budget.background, snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil ||
		budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked resources: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}
