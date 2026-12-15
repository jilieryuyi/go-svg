package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope(t *testing.T) {
	outerSurface := image.NewRGBA(image.Rect(0, 0, 1, 1))
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 40, G: 80, B: 120, A: 255})
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	middle := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	innerAccumulate := &backgroundContext{
		parent: middle,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	initialUsedPixels := budget.usedPixels

	restore, err := budget.pushBackgroundSnapshot(image.Rect(0, 0, 1, 1))
	if err != nil {
		t.Fatalf("pushBackgroundSnapshot() error = %v", err)
	}
	if restore == nil {
		t.Fatal("pushBackgroundSnapshot() returned a nil restore function")
	}
	defer restore()

	if budget.background != innerAccumulate {
		t.Fatalf("active background scope = %p, want unchanged accumulate scope %p", budget.background, innerAccumulate)
	}
	if budget.usedPixels != initialUsedPixels {
		t.Fatalf("temporary-surface pixel budget = %d, want unchanged %d when nearest new scope is unavailable", budget.usedPixels, initialUsedPixels)
	}
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{R: 40, G: 80, B: 120, A: 255}) {
		t.Fatalf("outer backdrop pixel changed to %#v; unavailable middle scope must prevent ancestor snapshot access", got)
	}

	// The no-op restore returned for an unavailable backdrop must remain safe
	// even if a later traversal has installed a different active scope.
	restore()
	restoreNewScope := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	newScope := budget.background
	restore()
	if budget.background != newScope {
		t.Fatalf("stale unavailable-snapshot restore selected %p, want newer scope %p", budget.background, newScope)
	}
	if budget.usedPixels != initialUsedPixels {
		t.Fatalf("stale unavailable-snapshot restore changed pixel accounting: got %d, want %d", budget.usedPixels, initialUsedPixels)
	}
	restoreNewScope()
	if budget.background != innerAccumulate {
		t.Fatalf("new scope restore selected %p, want original accumulate scope %p", budget.background, innerAccumulate)
	}
}

