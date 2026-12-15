package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestContextualPatternReleasesStaleBackgroundGeneration(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8,
		viewportHeight: 8,
		background: frame,
	}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "background-generation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.5", "height": "0.5", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 ||
		budget.usedPixels != 16 || !pattern.lastContextValid {
		t.Fatalf("initial cache state: cache=%v reserved=%d fast=%v",
			cache, budget.usedPixels, pattern.lastContextValid)
	}

	// Updating the active Background snapshot advances its generation while
	// preserving the frame identity. The next lookup must retire the old tile.
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)

	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("updated Background generation reused the stale contextual tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("stale generation retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != second ||
		pattern.lastContextBackground != frame ||
		pattern.lastContextBackgroundGeneration != frame.generation {
		t.Fatal("Pattern fast path does not reference the current Background generation")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owners = %d, want exactly one current owner", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextGenerationEvictionIsScopedToFrameAndPreservesCurrentGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true}
	bounds := image.Rect(0, 0, 2, 2)

	keys := []patternContextKey{
		{definitionID: "a-old", background: frameA, backgroundGeneration: 1},
		{definitionID: "a-current", background: frameA, backgroundGeneration: 2},
		{definitionID: "b-old", background: frameB, backgroundGeneration: 1},
		{definitionID: "no-background"},
	}
	cache.entries = make(map[patternContextKey]patternContextEntry, len(keys))
	for _, key := range keys {
		tile, release, err := budget.allocate(bounds)
		if err != nil {
			t.Fatalf("failed to allocate cache entry %q: %v", key.definitionID, err)
		}
		cache.entries[key] = patternContextEntry{tile: tile, bounds: bounds, pixels: 4, release: release}
		cache.pixels += 4
	}

	staleA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	currentA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 2, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	staleB := &svgPattern{lastContextCache: cache, lastContextBackground: frameB, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, staleB: {},
	}

	cache.invalidateBackgroundGeneration(frameA, 2)

	if len(cache.entries) != 3 || cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("frame-scoped eviction state: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if staleA.lastContextValid || staleA.lastContextTile != nil ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil {
		t.Fatal("stale Pattern fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile == nil ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current-generation Pattern fast path was unexpectedly cleared")
	}
	if !staleB.lastContextValid || staleB.lastContextTile == nil ||
		staleB.lastContextCache != cache || staleB.lastContextBackground != frameB {
		t.Fatal("another Background frame's Pattern fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("remaining fast-path owners = %d, want 2", len(cache.fastPatterns))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextFailedBuildStillRetiresStaleBackgroundGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	bounds := image.Rect(0, 0, 3, 2)
	oldKey := patternContextKey{definitionID: "generation-failure", background: frame, backgroundGeneration: 1}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok { t.Fatal("could not allocate old-generation tile") }
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: 1,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	frame.generation = 2
	newKey := oldKey
	newKey.backgroundGeneration = 2
	if tile, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return errors.New("injected new-generation Pattern build failure")
	}); ok || tile != nil {
		t.Fatalf("failed generation build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed replacement retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed replacement left the stale Pattern fast path reachable")
	}
	if len(cache.fastPatterns) != 0 {
		t.Fatalf("stale fast-path owners = %d, want 0", len(cache.fastPatterns))
	}

	retried, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil { t.Fatal("same-generation retry failed after stale-generation eviction") }
	if len(cache.entries) != 1 || cache.pixels != 6 || budget.usedPixels != 6 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d reserved=%d, want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 { t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels) }
}
