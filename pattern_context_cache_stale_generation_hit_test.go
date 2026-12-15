package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheRejectsCacheHitAfterBackgroundGenerationChanges(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-changes-before-cache-hit",
		background: frame, backgroundGeneration: frame.generation,
	}

	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// The key can become stale after it is created but before the cache is
	// queried. A cache hit must not bypass the generation check performed
	// after a newly built tile.
	frame.generation++
	if tile, ok := cache.getOrBuild(oldKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("stale cache lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale generation survived lookup: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale generation fast path survived cache lookup")
	}

	currentKey := oldKey
	currentKey.backgroundGeneration = frame.generation
	currentTile, ok := cache.getOrAllocate(currentKey, bounds, budget)
	if !ok || currentTile == nil || currentTile == oldTile {
		t.Fatal("current-generation cache allocation did not recover")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("current-generation accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}
