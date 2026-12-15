package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheInvalidatesOnlyExitedBackgroundScope(t *testing.T) {
	parentFrame := &backgroundContext{generation: 3}
	exitedFrame := &backgroundContext{generation: 7}
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 9,
	}

	released := map[string]int{}
	addEntry := func(name string, key patternContextKey) {
		tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
		cache.entries[key] = patternContextEntry{
			tile: tile,
			bounds: tile.Bounds(),
			pixels: 3,
			release: func() { released[name]++ },
		}
	}
	addEntry("exited-background", patternContextKey{
		definitionID: "exited-background",
		background: exitedFrame,
		backgroundGeneration: exitedFrame.generation,
	})
	addEntry("exited-scope-only", patternContextKey{
		definitionID: "exited-scope-only",
		backgroundScope: exitedFrame,
	})
	addEntry("parent", patternContextKey{
		definitionID: "parent",
		background: parentFrame,
		backgroundGeneration: parentFrame.generation,
		backgroundScope: parentFrame,
	})

	newPattern := func(frame, scope *backgroundContext) *svgPattern {
		var generation uint64
		if frame != nil {
			generation = frame.generation
		}
		p := &svgPattern{
			lastContextTile: image.NewRGBA(image.Rect(0, 0, 1, 1)),
			lastContextValid: true,
			lastContextCache: cache,
			lastContextBackground: frame,
			lastContextBackgroundGeneration: generation,
			lastContextBackgroundScope: scope,
		}
		cache.fastPatterns[p] = struct{}{}
		return p
	}
	backgroundFastPath := newPattern(exitedFrame, exitedFrame)
	scopeOnlyFastPath := newPattern(nil, exitedFrame)
	parentFastPath := newPattern(parentFrame, parentFrame)

	cache.invalidateBackgroundFrame(exitedFrame)

	if len(cache.entries) != 1 || cache.pixels != 3 {
		t.Fatalf("scope invalidation retained %d entries and %d pixels, want parent entry and 3 pixels",
			len(cache.entries), cache.pixels)
	}
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 {
		t.Fatalf("scope release counts = %v, want exited entries once and parent untouched", released)
	}
	if backgroundFastPath.lastContextTile != nil || backgroundFastPath.lastContextValid ||
		backgroundFastPath.lastContextCache != nil || backgroundFastPath.lastContextBackground != nil ||
		backgroundFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending on exited Background frame was retained")
	}
	if scopeOnlyFastPath.lastContextTile != nil || scopeOnlyFastPath.lastContextValid ||
		scopeOnlyFastPath.lastContextCache != nil || scopeOnlyFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending only on exited new-scope identity was retained")
	}
	if parentFastPath.lastContextTile == nil || !parentFastPath.lastContextValid ||
		parentFastPath.lastContextCache != cache || parentFastPath.lastContextBackground != parentFrame ||
		parentFastPath.lastContextBackgroundScope != parentFrame {
		t.Fatal("parent-scope fast path was invalidated with its nested child")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("remaining fast-path count = %d, want 1", len(cache.fastPatterns))
	}

	cache.invalidateBackgroundFrame(exitedFrame)
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 || cache.pixels != 3 {
		t.Fatalf("repeated scope invalidation changed surviving ownership: releases=%v pixels=%d",
			released, cache.pixels)
	}
}
