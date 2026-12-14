package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextKeyFollowsPushedNestedBackgroundScopes(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		generation: 11,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
		background: outer,
	}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("scope-lifecycle", bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid Background scope did not produce a Pattern context key")
		}
		return got
	}

	outerKey := key()

	// An accumulate frame is transparent to BackgroundImage/BackgroundAlpha
	// lookup and therefore must preserve the nearest ancestor new-frame key.
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulateFrame := budget.background
	if got := key(); got != outerKey {
		t.Fatal("accumulate frame unexpectedly shadowed its ancestor Background cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: true,
	})
	innerFrame := budget.background
	if innerFrame == accumulateFrame || innerFrame.parent != accumulateFrame {
		t.Fatal("nested new frame was not linked to the active accumulate frame")
	}
	if !innerFrame.available {
		t.Fatal("valid nested new frame unexpectedly disabled Background access")
	}
	innerKey := key()
	if innerKey == outerKey {
		t.Fatal("nested new frame reused its ancestor Pattern cache identity")
	}

	// Restore in stack order, as renderNodeContent does with deferred closures.
	restoreInner()
	if budget.background != accumulateFrame {
		t.Fatal("leaving nested new scope did not restore the exact accumulate frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("leaving nested new scope did not restore the ancestor cache identity")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("leaving accumulate scope did not restore the exact outer frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("outer cache identity changed after all nested scopes were popped")
	}
}
