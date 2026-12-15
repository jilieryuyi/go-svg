package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheReclaimsStaleGenerationWhenBuildFailsAfterAdvance(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "failed-build-generation-transition-owner",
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

	failedKey := patternContextKey{
		definitionID: "builder-fails-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		// Model an accumulate publication followed by a later rendering error.
		frame.generation++
		return errors.New("nested Filter failed after publishing Background")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	// The failed build must reclaim both its own unpublished reservation and
	// every cache/fast-path reference tied to the now-obsolete generation.
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed generation transition retained stale resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed generation transition retained stale Pattern fast-path owner")
	}

	currentKey := failedKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry did not recover")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque green", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}
