package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotOuterRestoreWaitsForNestedSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, A: 255})
	owner := &backgroundContext{
		mode:      enableBackgroundNew,
		value:     enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface:   ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if outer == owner || inner == outer {
		t.Fatal("each nested snapshot must own a distinct context")
	}
	usedWithBoth := budget.usedPixels

	// An outer restore attempted before its child is restored must not
	// detach the active child or release either snapshot's surface.
	restoreOuter()
	if budget.background != inner {
		t.Fatalf("out-of-order outer restore selected %p, want active inner snapshot %p", budget.background, inner)
	}
	if budget.usedPixels != usedWithBoth {
		t.Fatalf("out-of-order outer restore changed pixel accounting: got %d, want %d", budget.usedPixels, usedWithBoth)
	}
	if inner.surface == nil || outer.surface == nil {
		t.Fatal("out-of-order outer restore released a still-active snapshot surface")
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("inner restore selected %p, want outer snapshot %p", budget.background, outer)
	}
	if outer.surface == nil {
		t.Fatal("inner restore released the parent snapshot surface")
	}

	// The first restore attempt was deferred; retrying it after the child
	// exits must release the outer snapshot and restore the original owner.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer restore selected %p, want original owner %p", budget.background, owner)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("pixel accounting after nested snapshot cleanup = %d, want 0", budget.usedPixels)
	}
	if outer.surface != nil || inner.surface != nil {
		t.Fatal("completed snapshot restores must release both owned surfaces")
	}
}
