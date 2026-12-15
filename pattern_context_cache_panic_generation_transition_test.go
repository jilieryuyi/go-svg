package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheReclaimsStaleGenerationWhenBuildPanicsAfterAdvance(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 5,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	oldKey := patternContextKey{
		definitionID: "panic-generation-owner",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(oldKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 120, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build original-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	panicKey := patternContextKey{
		definitionID: "panic-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	func() {
		defer func() {
			if recovered := recover(); recovered != "injected nested render panic" {
				t.Fatalf("recovered panic = %v, want injected nested render panic", recovered)
			}
		}()
		cache.getOrBuild(panicKey, bounds, budget, func(dst *image.RGBA) error {
			dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
			frame.generation++
			panic("injected nested render panic")
		})
	}()

	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("panic unwind retained stale cache resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("panic unwind retained the obsolete Pattern fast path")
	}

	currentKey := panicKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry failed after panic unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}
