package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedBackgroundGenerationAndPatternIdentityAcrossScopeTransitions(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2,
		background: &backgroundContext{
			mode: enableBackgroundAccumulate,
			value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true},
		},
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("nested-background-transitions", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("active Background context did not produce a Pattern key")
		}
		return got
	}
	push := func(mode enableBackgroundMode) func() {
		return budget.pushBackgroundScope(enableBackground{
			mode: mode, regionValid: true,
		})
	}

	restoreOuter := push(enableBackgroundNew)
	outer := budget.background
	outerDst := image.NewRGBA(bounds)
	outerDst.SetRGBA(0, 0, color.RGBA{R: 40, A: 255})
	if err := budget.seedCurrentBackgroundScope(outerDst); err != nil {
		t.Fatalf("seed outer new scope: %v", err)
	}
	if outer.generation != 1 || outer.surface == nil {
		t.Fatalf("outer seed state = generation %d, surface %p; want generation 1 and a surface", outer.generation, outer.surface)
	}
	outerSeedKey := key()

	restoreOuterAccumulate := push(enableBackgroundAccumulate)
	outerLayer := image.NewRGBA(bounds)
	outerLayer.SetRGBA(1, 0, color.RGBA{G: 90, A: 255})
	budget.accumulateBackgroundSurface(outerLayer, 1)
	if outer.generation != 2 {
		t.Fatalf("outer generation after outer accumulate = %d, want 2", outer.generation)
	}
	outerUpdatedKey := key()
	if outerUpdatedKey == outerSeedKey {
		t.Fatal("outer accumulate contribution did not invalidate the outer Pattern key")
	}

	restoreInner := push(enableBackgroundNew)
	inner := budget.background
	innerDst := image.NewRGBA(bounds)
	innerDst.SetRGBA(2, 0, color.RGBA{B: 120, A: 255})
	if err := budget.seedCurrentBackgroundScope(innerDst); err != nil {
		t.Fatalf("seed inner new scope: %v", err)
	}
	if inner.generation != 1 || inner.surface == nil {
		t.Fatalf("inner seed state = generation %d, surface %p; want generation 1 and a surface", inner.generation, inner.surface)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 40, A: 255}) {
		t.Fatalf("inner inherited outer backdrop pixel = %#v, want outer red pixel", got)
	}
	if got := inner.surface.RGBAAt(1, 0); got != (color.RGBA{G: 90, A: 255}) {
		t.Fatalf("inner inherited accumulated outer pixel = %#v, want outer green pixel", got)
	}
	if got := inner.surface.RGBAAt(2, 0); got != (color.RGBA{B: 120, A: 255}) {
		t.Fatalf("inner destination pixel = %#v, want inner blue pixel", got)
	}
	innerSeedKey := key()
	if innerSeedKey == outerUpdatedKey {
		t.Fatal("inner new scope reused its ancestor Pattern cache identity")
	}

	restoreInnerAccumulate := push(enableBackgroundAccumulate)
	innerLayer := image.NewRGBA(bounds)
	innerLayer.SetRGBA(0, 1, color.RGBA{R: 200, A: 255})
	budget.accumulateBackgroundSurface(innerLayer, 1)
	if inner.generation != 2 || outer.generation != 2 {
		t.Fatalf("inner accumulate generations = inner %d, outer %d; want 2 and 2", inner.generation, outer.generation)
	}
	innerUpdatedKey := key()
	if innerUpdatedKey == innerSeedKey {
		t.Fatal("inner accumulate contribution did not invalidate the inner Pattern key")
	}
	restoreInnerAccumulate()

	restoreInner()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate || budget.background.parent != outer {
		t.Fatal("popping inner new scope did not restore the outer accumulate frame")
	}
	if got := key(); got != outerUpdatedKey {
		t.Fatal("popping inner new scope did not restore the updated outer Pattern identity")
	}
	if got := outer.surface.RGBAAt(0, 1); got.A != 0 {
		t.Fatalf("inner contribution leaked into outer Background surface: %#v", got)
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("popping outer accumulate scope did not restore the outer new frame")
	}
	outerFinalLayer := image.NewRGBA(bounds)
	outerFinalLayer.SetRGBA(2, 1, color.RGBA{G: 210, A: 255})
	budget.accumulateBackgroundSurface(outerFinalLayer, 1)
	if outer.generation != 3 {
		t.Fatalf("outer generation after resumed accumulation = %d, want 3", outer.generation)
	}
	if got := key(); got == outerUpdatedKey {
		t.Fatal("resumed outer accumulation did not invalidate the restored Pattern key")
	}

	restoreOuter()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate {
		t.Fatal("popping outer new scope did not restore the root Background frame")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("nested Background scope cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}
