package svg2image

import (
	"image"
	"testing"
)

func TestMultipleContextualPatternsRecoverAfterNestedScopeBudgetFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	first := newPattern("nested-budget-first", "red")
	second := newPattern("nested-budget-second", "blue")
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	firstTile := first.contextualTile(target, identity())
	if firstTile == nil {
		t.Fatal("first contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first Pattern cache state: cache=%p entries=%d owners=%d pixels=%d reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	// Exhaust the shared temporary-surface budget without releasing the
	// completed first tile. The second Pattern must fail transactionally.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic nested Pattern pressure: %v", err)
	}
	if got := second.contextualTile(target, identity()); got != nil {
		t.Fatal("second Pattern unexpectedly built while the temporary-surface budget was exhausted")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("failed second build changed completed cache: cache=%p entries=%d pixels=%d reserved=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if first.lastContextTile != firstTile || !first.lastContextValid ||
		first.lastContextCache != cache || first.lastContextBackground != frame {
		t.Fatal("failed second build invalidated the first Pattern's completed fast path")
	}
	if second.lastContextTile != nil || second.lastContextValid ||
		second.lastContextCache != nil || second.lastContextBackground != nil {
		t.Fatal("failed second build published a partial fast-path reference")
	}
	if _, ok := cache.fastPatterns[first]; !ok {
		t.Fatal("failed second build removed the first Pattern owner")
	}
	if _, ok := cache.fastPatterns[second]; ok {
		t.Fatal("failed second build registered the second Pattern owner")
	}

	releasePressure()
	if budget.usedPixels != cache.pixels || budget.usedPixels != 4 {
		t.Fatalf("released pressure left incorrect reservations: budget=%d cache=%d",
			budget.usedPixels, cache.pixels)
	}
	secondTile := second.contextualTile(target, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second Pattern did not recover with an independent tile after budget release")
	}
	if len(cache.entries) != 2 || len(cache.fastPatterns) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 8 {
		t.Fatalf("recovered cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if first.contextualTile(target, identity()) != firstTile {
		t.Fatal("first Pattern did not retain its original tile after second Pattern recovery")
	}

	restore()
	if budget.background != nil || frame.surface != nil || frame.release != nil {
		t.Fatal("nested Background scope did not restore and release its frame")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("nested scope exit leaked Pattern cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("%s Pattern retained references after scope exit", name)
		}
	}
	// The render cache remains open after scope invalidation; its final close
	// must remain safe and must not release either tile a second time.
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
	_ = image.Rect(0, 0, 2, 2) // keep the raster dimensions explicit in this regression.
}
