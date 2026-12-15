package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundSnapshotRestoreWaitsForNestedNewScope(t *testing.T) {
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

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface
	if snapshot == owner || snapshotSurface == nil || snapshotSurface == ownerSurface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	child := budget.background
	if child == snapshot {
		t.Fatal("nested new scope did not create an independent frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new-scope surface: %v", err)
	}
	childSurface := child.surface
	usedWithChild := budget.usedPixels
	if childSurface == nil || childSurface == snapshotSurface || usedWithChild != 12 {
		t.Fatalf("nested state: childSurface=%p snapshotSurface=%p reserved=%d, want distinct surfaces and 12 pixels",
			childSurface, snapshotSurface, usedWithChild)
	}

	// The snapshot restore must defer while a normal nested new scope is
	// active, preserving both surfaces and allowing the same closure to retry.
	restoreSnapshot()
	if budget.background != child {
		t.Fatalf("out-of-order snapshot restore selected %p, want active child %p", budget.background, child)
	}
	if budget.usedPixels != usedWithChild ||
		owner.surface != ownerSurface || snapshot.surface != snapshotSurface ||
		child.surface != childSurface {
		t.Fatal("out-of-order snapshot restore changed active surface ownership or budget accounting")
	}

	restoreChild()
	if budget.background != snapshot {
		t.Fatalf("child restore selected %p, want snapshot %p", budget.background, snapshot)
	}
	if child.surface != nil || child.release != nil || budget.usedPixels != 8 {
		t.Fatalf("child restore retained resources: surface=%p release=%v reserved=%d",
			child.surface, child.release != nil, budget.usedPixels)
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatalf("snapshot retry selected %p, want original owner %p", budget.background, owner)
	}
	if snapshot.surface != nil || snapshot.release != nil || budget.usedPixels != 4 {
		t.Fatalf("snapshot retry retained resources: surface=%p release=%v reserved=%d",
			snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	if owner.surface != ownerSurface {
		t.Fatal("snapshot cleanup changed the original owner surface")
	}

	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil || budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked state: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}
