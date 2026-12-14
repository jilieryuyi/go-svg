package svg2image

import (
	"image"
	"testing"
)

func TestAccumulateBackgroundScopeSharesAncestorSurfaceWithoutOwningIt(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	root := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		surface: surface,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	defer restore()
	if budget.background.surface != surface {
		t.Fatal("accumulate scope did not expose the active ancestor's background surface")
	}
	if budget.background.parent != root {
		t.Fatal("accumulate scope lost its ancestor link")
	}
}

func TestNewBackgroundScopeStartsWithoutAliasingAncestorSurface(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	root := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		surface: surface,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if budget.background.surface != nil {
		t.Fatal("new scope unexpectedly aliases ancestor background surface")
	}
	if budget.background.parent != root {
		t.Fatal("new scope lost its ancestor link")
	}
}
