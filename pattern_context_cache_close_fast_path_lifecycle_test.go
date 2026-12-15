package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheCloseReleasesEntriesAndFastPathsOnce(t *testing.T) {
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		buildingDefinitions: map[string]bool{"in-progress": true},
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 6,
	}
	pattern := &svgPattern{
		lastContextTile: image.NewRGBA(image.Rect(0, 0, 2, 3)),
		lastContextValid: true,
		lastContextCache: cache,
		lastContextBackground: &backgroundContext{generation: 4},
		lastContextBackgroundGeneration: 4,
		lastContextBackgroundScope: &backgroundContext{},
	}
	cache.fastPatterns[pattern] = struct{}{}
	releases := 0
	cache.entries[patternContextKey{definitionID: "contextual"}] = patternContextEntry{
		tile: pattern.lastContextTile,
		bounds: image.Rect(0, 0, 2, 3),
		pixels: 6,
		release: func() { releases++ },
	}

	cache.close()
	if releases != 1 {
		t.Fatalf("cache close released entry %d times, want 1", releases)
	}
	if cache.entries != nil || cache.buildingDefinitions != nil ||
		cache.fastPatterns != nil || cache.pixels != 0 {
		t.Fatalf("cache close retained cache state: entries=%v building=%v fast=%v pixels=%d",
			cache.entries, cache.buildingDefinitions, cache.fastPatterns, cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || pattern.lastContextBackgroundScope != nil {
		t.Fatalf("cache close retained a Pattern fast-path reference: %+v", pattern)
	}

	// Render teardown can be reached through more than one cleanup path.
	// Closing an already closed cache must not release the same tile twice.
	cache.close()
	if releases != 1 {
		t.Fatalf("repeated cache close released entry %d times, want exactly 1", releases)
	}
}
