package svg2image

import "testing"

func TestActiveBackgroundFrameUsesNearestNewScope(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	innerAccumulate := &backgroundContext{
		parent: outer,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	if got := activeBackgroundFrame(budget); got != outer {
		t.Fatalf("activeBackgroundFrame() with accumulate child = %p, want outer new scope %p", got, outer)
	}

	innerNew := &backgroundContext{
		parent: innerAccumulate,
		mode: enableBackgroundNew,
		available: true,
	}
	budget.background = innerNew
	if got := activeBackgroundFrame(budget); got != innerNew {
		t.Fatalf("activeBackgroundFrame() with available inner new scope = %p, want inner scope %p", got, innerNew)
	}
}

func TestUnavailableNearestBackgroundScopeDoesNotFallThrough(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	inner := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	budget := &temporarySurfaceBudget{background: inner}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("activeBackgroundFrame() with unavailable nearest new scope = %p, want nil (transparent background)", got)
	}
	if got := nearestAvailableBackgroundFrame(budget); got != outer {
		t.Fatalf("nearestAvailableBackgroundFrame() with unavailable nearest scope = %p, want outer paint accumulator %p", got, outer)
	}
}
