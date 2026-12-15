package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheRefreshesAccumulatedBackdropAfterFailedBuildRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "accumulate-failure-retry",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build initial-generation contextual Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 180, B: 0, A: 255})
	failedKey := key
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		// Model a nested accumulate contribution published while the
		// contextual tile is being built, followed by a later build failure.
		budget.accumulateBackgroundSurface(contribution, 1)
		return errors.New("injected failure after Background accumulate publication")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation after accumulate = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("published Background pixel = %#v, want accumulated green", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed stale-generation build retained resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed stale-generation build left the old Pattern fast path reachable")
	}
	if !equalBytes(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the accumulated Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("retry tile pixel = %#v, want current accumulated Background pixel", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry cache state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
