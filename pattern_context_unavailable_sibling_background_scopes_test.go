package svg2image

import "testing"

func TestContextualPatternDoesNotReuseTilesAcrossUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-sibling-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	rootTile := pattern.contextualTile(target, identity())
	if rootTile == nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("failed to build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreFirst := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	firstScope := budget.background
	firstTile := pattern.contextualTile(target, identity())
	if firstTile == nil || firstTile == rootTile ||
		pattern.lastContextBackgroundScope != firstScope {
		t.Fatal("first unavailable sibling reused the root Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("first sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreFirst()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("root Pattern tile was not reusable after first sibling exit")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	secondScope := budget.background
	secondTile := pattern.contextualTile(target, identity())
	if secondTile == nil || secondTile == rootTile || secondTile == firstTile ||
		pattern.lastContextBackgroundScope != secondScope {
		t.Fatal("second unavailable sibling reused a tile from another scope")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("second sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreSecond()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("second sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile {
		t.Fatal("root Pattern tile was not reusable after second sibling exit")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}
