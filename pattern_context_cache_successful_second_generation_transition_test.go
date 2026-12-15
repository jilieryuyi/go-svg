package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheReclaimsPublishedGenerationWhenSuccessfulBuildAdvancesAgain(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 2,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-build-second-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 20, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial generation-two Pattern tile build failed")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	secondKey := key
	secondKey.definitionID = "builder-advances-generation"
	if tile, ok := cache.getOrBuild(secondKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
		frame.generation++
		return nil
	}); ok || tile != nil {
		t.Fatalf("cross-generation successful build published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("generation-two entries survived generation-three transition: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("generation-two Pattern fast path survived generation-three transition")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry with current Background generation failed")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked cache resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}
