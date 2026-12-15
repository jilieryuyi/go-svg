package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedNewAccumulateNewPatternCacheOwnershipAndUnwind(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background: %v", err)
	}
	makePattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "white",
			}}},
			budget: budget,
		}
	}
	pattern := makePattern("new-accumulate-new")
	outerTile := pattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("build outer Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 {
		t.Fatal("outer Pattern cache was not initialized")
	}

	restoreOuterAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	outerAccumulate := budget.background
	if outerAccumulate.parent != outer {
		t.Fatal("outer accumulate frame is not linked to outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer accumulate frame changed nearest-new Pattern cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if inner.parent != outerAccumulate || inner == outer {
		t.Fatal("inner new frame is not nested below outer accumulate")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background: %v", err)
	}
	innerTile := pattern.contextualTile(bounds, identity())
	if innerTile == nil || innerTile == outerTile {
		t.Fatal("inner new frame reused the outer Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested cache before publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	if budget.background.parent != inner {
		t.Fatal("inner accumulate frame is not linked to inner new frame")
	}
	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 30, G: 210, B: 70, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	if inner.generation != 1 {
		t.Fatalf("inner generation after accumulate publication = %d, want 1", inner.generation)
	}
	refreshedInnerTile := pattern.contextualTile(bounds, identity())
	if refreshedInnerTile == nil || refreshedInnerTile == innerTile {
		t.Fatal("inner Pattern cache was not refreshed after accumulate publication")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("cache after inner publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate()
	if budget.background != inner || inner.generation != 1 {
		t.Fatal("restoring inner accumulate did not preserve the published inner generation")
	}
	if got := pattern.contextualTile(bounds, identity()); got != refreshedInnerTile {
		t.Fatal("inner Pattern tile was not reusable after accumulate unwind")
	}
	restoreInner()
	if budget.background != outerAccumulate {
		t.Fatal("inner new unwind did not restore outer accumulate frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("inner scope retained Pattern cache resources: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("shared Pattern retained an inner fast-path reference after inner scope exit")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer Pattern tile was not restored after nested new/accumulate/new unwind")
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("outer accumulate unwind did not restore outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer Pattern tile changed after outer accumulate unwind")
	}
	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final unwind leaked resources: frame=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
