package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheRejectsStaleAncestorKeyAndReclaimsItWhileChildIsActive(t *testing.T) {
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 3}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "stale-ancestor-key-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	tile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || tile == nil {
		t.Fatal("build initial ancestor cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	ancestor.generation++
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}
	budget.background = child
	if got, ok := cache.getOrBuild(key, bounds, budget, nil); ok || got != nil {
		t.Fatalf("stale ancestor key under child returned tile=%p ok=%t", got, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache was retained: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path was retained")
	}
	cache.close()
}
