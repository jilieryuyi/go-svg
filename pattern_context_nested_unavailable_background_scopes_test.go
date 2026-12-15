package svg2image

import (
	"testing"
)

func TestContextualPatternSeparatesNestedUnavailableBackgroundScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	outerScope := budget.background
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-unavailable-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("failed to build tile in outer unavailable Background scope")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	innerScope := budget.background
	if innerScope == outerScope || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != innerScope {
		t.Fatal("fixture did not establish a nearer unavailable Background scope")
	}
	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil || innerTile == outerTile ||
		pattern.lastContextBackgroundScope != innerScope {
		t.Fatal("nested unavailable scope reused the outer scope's Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested scope cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outerScope || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope teardown did not retain only outer tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != outerTile ||
		pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("outer unavailable-scope tile was not reusable after inner scope exit")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final nested-scope cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}
