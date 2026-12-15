package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActiveAfterBuildFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 8}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-fails-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || oldTile == nil {
		t.Fatal("build initial ancestor Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}

	if tile, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		ancestor.generation++
		budget.background = child
		return errors.New("nested renderer failed after ancestor publication")
	}); ok || tile != nil {
		t.Fatalf("failed build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor entries survived failed nested build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path survived failed nested build")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	if tile, ok := cache.getOrBuild(currentKey, bounds, budget, nil); !ok || tile == nil {
		t.Fatal("ancestor cache retry failed after failed nested build")
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}
