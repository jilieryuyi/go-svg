package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheReleasesUnavailableBackgroundScopeOnExit(t *testing.T) {
	frame := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	floatBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-lifecycle", floatBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != frame {
		t.Fatal("key did not retain unavailable Background scope identity")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("cache unavailable-scope Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("initial cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.invalidateBackgroundFrame(frame)
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("unavailable-scope exit retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable-scope exit retained a Pattern fast-path reference")
	}
	cache.close()
}
