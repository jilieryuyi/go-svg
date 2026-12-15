package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActive(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 4,
	}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-changes-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 90, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build ancestor-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	child := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
		parent: ancestor,
	}
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 180, A: 255})
		// A nested scope becomes active while an ancestor accumulate
		// publication advances the ancestor's snapshot generation.
		ancestor.generation++
		budget.background = child
		return nil
	}); ok || tile != nil {
		t.Fatalf("build under nested frame published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache survived nested generation change: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("ancestor Pattern fast path survived nested generation change")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 220, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("ancestor Pattern retry failed after nested frame unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 220, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if budget.usedPixels != 0 || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d entries=%d fast=%d",
			budget.usedPixels, len(cache.entries), len(cache.fastPatterns))
	}
}
