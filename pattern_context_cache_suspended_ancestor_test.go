package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheRejectsSuspendedAncestorKeyWithoutEviction(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	ownerKey := patternContextKey{
		definitionID: "suspended-ancestor-frame",
		background: owner, backgroundGeneration: owner.generation,
	}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: ownerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	restoreNested := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	nested := budget.background
	if nested == owner || activeBackgroundFrame(budget) != nested {
		t.Fatal("nested Background scope did not become the active frame")
	}

	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("suspended ancestor lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 1 || cache.entries[ownerKey].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatal("rejecting a suspended ancestor key evicted its still-live cache entry")
	}
	if pattern.lastContextTile != ownerTile || !pattern.lastContextValid ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner ||
		pattern.lastContextBackgroundGeneration != owner.generation ||
		len(cache.fastPatterns) != 1 {
		t.Fatal("rejecting a suspended ancestor key cleared its reusable fast path")
	}

	restoreNested()
	if budget.background != owner || activeBackgroundFrame(budget) != owner {
		t.Fatal("nested Background scope did not restore the owner frame")
	}
	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); !ok || tile != ownerTile {
		t.Fatal("owner Pattern tile was not reusable after nested scope exit")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d fast=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
