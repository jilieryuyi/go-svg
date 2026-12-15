package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotNestedCopyOnWriteAndRestore(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(2, 3, color.RGBA{R: 200, A: 128})
	ownerSurface.SetRGBA(3, 4, color.RGBA{G: 160, A: 192})
	ownerPixels := append([]byte(nil), ownerSurface.Pix...)

	owner := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface: ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}
	base := budget.usedPixels

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer background snapshot: %v", err)
	}
	outer := budget.background
	if outer == owner || outer.surface == owner.surface {
		t.Fatal("outer snapshot must own a distinct surface")
	}
	if got := outer.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot initial pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(2, 3, color.RGBA{B: 255, A: 255})
	if got := owner.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot mutation leaked into owner: %#v", got)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested background snapshot: %v", err)
	}
	inner := budget.background
	if inner == outer || inner.surface == outer.surface {
		t.Fatal("nested snapshot must own a distinct surface")
	}
	if got := inner.surface.RGBAAt(2, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("nested snapshot did not copy active outer snapshot: %#v", got)
	}
	inner.surface.SetRGBA(3, 4, color.RGBA{R: 255, A: 255})
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot mutation leaked into outer snapshot: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("nested snapshot restore selected frame %p, want outer %p", budget.background, outer)
	}
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot changed outer pixel after restore: %#v", got)
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer snapshot restore selected frame %p, want owner %p", budget.background, owner)
	}
	if !equalBytes(owner.surface.Pix, ownerPixels) {
		t.Fatal("nested snapshot lifecycle mutated the original owner surface")
	}
	if budget.usedPixels != base {
		t.Fatalf("temporary pixel budget after nested restores = %d, want %d", budget.usedPixels, base)
	}

	// Restores are one-shot; a duplicate call must not pop a newer scope.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("duplicate snapshot restore changed active owner to %p", budget.background)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
