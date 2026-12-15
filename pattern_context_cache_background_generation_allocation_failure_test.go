package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheInvalidatesStaleBackgroundGenerationWhenReplacementAllocationFails(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	oldBounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-replacement-failure",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, oldBounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate initial generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// Keep enough synthetic budget pressure that invalidating the old 2x2
	// tile frees four pixels, but a replacement 3x3 tile still cannot fit.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 8)
	if err != nil {
		t.Fatalf("reserve replacement pressure: %v", err)
	}
	frame.generation++
	newKey := oldKey
	newKey.backgroundGeneration = frame.generation
	newBounds := image.Rect(0, 0, 3, 3)

	if tile, ok := cache.getOrAllocate(newKey, newBounds, budget); ok || tile != nil {
		t.Fatalf("replacement allocation returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if _, exists := cache.entries[oldKey]; exists {
		t.Fatal("stale generation entry survived failed replacement allocation")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("cache retained stale entry after failed replacement: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || len(cache.fastPatterns) != 0 {
		t.Fatal("Pattern fast path retained the invalidated Background generation")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reservation after failed replacement = %d, want pressure baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reservation after releasing synthetic pressure = %d, want 0", budget.usedPixels)
	}
	newTile, ok := cache.getOrAllocate(newKey, newBounds, budget)
	if !ok || newTile == nil {
		t.Fatal("replacement allocation did not recover after pressure was removed")
	}
	if len(cache.entries) != 1 || cache.entries[newKey].tile != newTile ||
		cache.pixels != 9 || budget.usedPixels != 9 {
		t.Fatalf("replacement cache accounting: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}
