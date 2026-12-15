package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedSnapshotFromAccumulateChildCapturesPublishedRegionContribution(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulate := budget.background
	generationBeforePublish := outer.generation
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(2, 0, color.RGBA{R: 210, G: 30, B: 40, A: 255})
	layer.SetRGBA(0, 0, color.RGBA{B: 255, A: 255}) // outside the transformed region
	budget.accumulateBackgroundSurface(layer, 1)
	if outer.generation != generationBeforePublish+1 {
		t.Fatalf("owning snapshot generation after accumulate publication = %d, want %d", outer.generation, generationBeforePublish+1)
	}
	publishedGeneration := outer.generation
	if got := outer.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("published in-region contribution = %#v", got)
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("out-of-region contribution was published into outer snapshot: %#v", got)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested snapshot after accumulate publication: %v", err)
	}
	inner := budget.background
	if inner == outer || inner.parent != accumulate || inner.generation != publishedGeneration {
		t.Fatalf("nested snapshot ancestry/generation = frame %p parent %p generation %d, want parent %p generation %d",
			inner, inner.parent, inner.generation, accumulate, publishedGeneration)
	}
	if got := inner.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("nested snapshot missed completed accumulate contribution: %#v", got)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("nested snapshot copied outside-region contribution: %#v", got)
	}

	restoreInner()
	if budget.background != accumulate {
		t.Fatal("inner snapshot restore did not reinstate accumulate child")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("accumulate restore did not reinstate outer snapshot")
	}
	if got := outer.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("restored outer snapshot lost published contribution: %#v", got)
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate original owner")
	}
	if got := owner.surface.RGBAAt(2, 0); got != (color.RGBA{}) {
		t.Fatalf("nested accumulate publication escaped into original owner: %#v", got)
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
