package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheGenerationInvalidationPreservesCurrentAndOtherScopes(t *testing.T) {
	frame := &backgroundContext{generation: 9}
	parentFrame := &backgroundContext{generation: 4}
	otherFrame := &backgroundContext{generation: 2}
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 12,
	}
	released := map[string]int{}
	addEntry := func(name string, key patternContextKey) {
		tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
		cache.entries[key] = patternContextEntry{
			tile: tile,
			bounds: tile.Bounds(),
			pixels: 3,
			release: func() { released[name]++ },
		}
	}
	addEntry("stale-generation", patternContextKey{
		definitionID: "stale-generation",
		background: frame,
		backgroundGeneration: 8,
		backgroundScope: frame,
	})
	addEntry("current-generation", patternContextKey{
		definitionID: "current-generation",
		background: frame,
		backgroundGeneration: frame.generation,
		backgroundScope: frame,
	})
	addEntry("parent", patternContextKey{
		definitionID: "parent",
		background: parentFrame,
		backgroundGeneration: parentFrame.generation,
		backgroundScope: parentFrame,
	})
	addEntry("other-frame", patternContextKey{
		definitionID: "other-frame",
		background: otherFrame,
		backgroundGeneration: otherFrame.generation,
		backgroundScope: otherFrame,
	})

	newPattern := func(background *backgroundContext, generation uint64) *svgPattern {
		p := &svgPattern{
			lastContextTile: image.NewRGBA(image.Rect(0, 0, 2, 1)),
			lastContextValid: true,
			lastContextCache: cache,
			lastContextBackground: background,
			lastContextBackgroundGeneration: generation,
			lastContextBackgroundScope: background,
		}
		cache.fastPatterns[p] = struct{}{}
		return p
	}
	staleFastPath := newPattern(frame, 8)
	currentFastPath := newPattern(frame, frame.generation)
	parentFastPath := newPattern(parentFrame, parentFrame.generation)
	otherFastPath := newPattern(otherFrame, otherFrame.generation)

	cache.invalidateBackgroundGeneration(frame, frame.generation)

	if len(cache.entries) != 3 || cache.pixels != 9 {
		t.Fatalf("generation invalidation retained %d entries and %d pixels, want 3 entries and 9 pixels",
			len(cache.entries), cache.pixels)
	}
	if released["stale-generation"] != 1 || released["current-generation"] != 0 ||
		released["parent"] != 0 || released["other-frame"] != 0 {
		t.Fatalf("release counts after generation invalidation = %v", released)
	}
	if staleFastPath.lastContextTile != nil || staleFastPath.lastContextValid ||
		staleFastPath.lastContextCache != nil || staleFastPath.lastContextBackground != nil {
		t.Fatal("stale-generation Pattern fast path was retained")
	}
	for name, pattern := range map[string]*svgPattern{
		"current generation": currentFastPath,
		"parent": parentFastPath,
		"other frame": otherFastPath,
	} {
		if pattern.lastContextTile == nil || !pattern.lastContextValid ||
			pattern.lastContextCache != cache {
			t.Fatalf("%s Pattern fast path was invalidated", name)
		}
	}
	if len(cache.fastPatterns) != 3 {
		t.Fatalf("remaining fast-path count = %d, want 3", len(cache.fastPatterns))
	}

	cache.invalidateBackgroundGeneration(frame, frame.generation)
	if released["stale-generation"] != 1 || released["current-generation"] != 0 ||
		released["parent"] != 0 || released["other-frame"] != 0 || cache.pixels != 9 {
		t.Fatalf("repeated generation invalidation changed live ownership: releases=%v pixels=%d",
			released, cache.pixels)
	}
}
