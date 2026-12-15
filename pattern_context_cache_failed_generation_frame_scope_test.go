package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheFailedGenerationReplacementEvictsOnlyStaleEntriesForItsFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 7}
	bounds := image.Rect(0, 0, 2, 2)

	staleAKey := patternContextKey{
		definitionID: "frame-a-stale", background: frameA, backgroundGeneration: 1,
	}
	currentAKey := patternContextKey{
		definitionID: "frame-a-current", background: frameA, backgroundGeneration: 2,
	}
	frameBKey := patternContextKey{
		definitionID: "frame-b-current", background: frameB, backgroundGeneration: 7,
	}
	plainKey := patternContextKey{definitionID: "without-background"}
	keys := []patternContextKey{staleAKey, currentAKey, frameBKey, plainKey}
	tiles := make(map[patternContextKey]*image.RGBA, len(keys))
	for _, key := range keys {
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok {
			t.Fatalf("allocate cache entry %q", key.definitionID)
		}
		tiles[key] = tile
	}

	staleA := &svgPattern{
		lastContextTile: tiles[staleAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 1,
	}
	currentA := &svgPattern{
		lastContextTile: tiles[currentAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 2,
	}
	currentB := &svgPattern{
		lastContextTile: tiles[frameBKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameB,
		lastContextBackgroundGeneration: 7,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, currentB: {},
	}

	// Four existing 2x2 entries consume 16 pixels. Leave room for the
	// retained 12 pixels but not for the requested 3x3 replacement after
	// the stale frame-A entry has been evicted.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 20)
	if err != nil {
		t.Fatalf("reserve synthetic pressure: %v", err)
	}
	frameA.generation = 3
	newKey := patternContextKey{
		definitionID: "frame-a-new", background: frameA, backgroundGeneration: 3,
	}
	if tile, ok := cache.getOrAllocate(newKey, image.Rect(0, 0, 3, 3), budget); ok || tile != nil {
		t.Fatalf("replacement returned tile=%p ok=%t, want allocation failure", tile, ok)
	}

	if _, exists := cache.entries[staleAKey]; exists {
		t.Fatal("stale frame-A entry survived generation invalidation")
	}
	for _, key := range []patternContextKey{currentAKey, frameBKey, plainKey} {
		entry, exists := cache.entries[key]
		if !exists || entry.tile != tiles[key] {
			t.Fatalf("unrelated/current cache entry %q was evicted or replaced", key.definitionID)
		}
	}
	if len(cache.entries) != 3 || cache.pixels != 12 {
		t.Fatalf("cache after failed replacement: entries=%d pixels=%d, want 3/12", len(cache.entries), cache.pixels)
	}
	if staleA.lastContextTile != nil || staleA.lastContextValid ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil ||
		staleA.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale frame-A fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile != tiles[currentAKey] ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current frame-A generation fast path was unexpectedly cleared")
	}
	if !currentB.lastContextValid || currentB.lastContextTile != tiles[frameBKey] ||
		currentB.lastContextCache != cache || currentB.lastContextBackground != frameB {
		t.Fatal("frame-B fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("fast-path owners after failed replacement = %d, want 2", len(cache.fastPatterns))
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reserved pixels after failed replacement = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels after pressure release = %d, want retained 12", budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}
