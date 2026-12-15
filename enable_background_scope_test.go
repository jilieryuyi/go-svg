package svg2image

import (
	"image"
	"testing"
)

func TestPushBackgroundScopeRestoresParent(t *testing.T) {
	root := &backgroundContext{mode: enableBackgroundAccumulate}
	budget := &temporarySurfaceBudget{background: root}

	restoreNew := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 30, height: 40},
		hasRegion: true,
		regionValid: true,
	})
	newScope := budget.background
	if newScope == root || newScope.parent != root {
		t.Fatalf("new scope = %#v, want child of root %#v", newScope, root)
	}
	if !newScope.available || newScope.region != (enableBackgroundRegion{x: 1, y: 2, width: 30, height: 40}) {
		t.Fatalf("new scope lost availability or region: %#v", newScope)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulateScope := budget.background
	if accumulateScope.parent != newScope || !accumulateScope.available {
		t.Fatalf("accumulate scope did not retain active ancestor availability: %#v", accumulateScope)
	}
	restoreAccumulate()
	if budget.background != newScope {
		t.Fatal("restoring nested scope did not restore exact parent pointer")
	}
	restoreNew()
	if budget.background != root {
		t.Fatal("restoring new scope did not restore root pointer")
	}
}

func TestPushBackgroundScopeDoesNotEnableInvalidNewRegion(t *testing.T) {
	root := &backgroundContext{mode: enableBackgroundAccumulate}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{width: 0, height: 10},
		hasRegion: true,
		regionValid: true,
	})
	defer restore()
	if budget.background.available {
		t.Fatal("zero-area new region unexpectedly enabled background access")
	}
	if budget.background.surface != nil {
		t.Fatal("structural scope unexpectedly allocated a background surface")
	}
}

func TestPushBackgroundScopeRestoreIsOneShot(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	if budget.usedPixels == 0 {
		t.Fatal("outer Background surface did not reserve pixels")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 || outer.surface != nil || outer.release != nil {
		t.Fatal("first restore did not fully release the outer scope")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	restoreOuter() // Simulate an explicit restore followed by a deferred restore.
	if budget.background != inner {
		t.Fatal("repeated outer restore popped a newer active scope")
	}
	restoreInner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("inner restore left scope state: background=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

func TestPushBackgroundScopeRestoreWaitsForChildScope(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerSurface := outer.surface
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	inner := budget.background
	if inner.surface != outerSurface {
		t.Fatal("inner accumulate scope did not share the outer Background surface")
	}

	// An out-of-order restore must not release the shared surface or pop
	// the active child. The same closure remains usable after the child exits.
	restoreOuter()
	if budget.background != inner || outer.surface != outerSurface ||
		budget.usedPixels != 4 || outer.release == nil {
		t.Fatal("outer restore disturbed resources while its child was active")
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("child restore did not return to the outer frame")
	}
	restoreOuter()
	if budget.background != nil || outer.surface != nil ||
		outer.release != nil || budget.usedPixels != 0 {
		t.Fatalf("outer restore after child exit failed: background=%p surface=%p release=%v reserved=%d",
			budget.background, outer.surface, outer.release != nil, budget.usedPixels)
	}
}
