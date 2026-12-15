package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheInvalidatesAllEntriesForExitedBackgroundFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
	}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
	}
	inner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 7,
		parent: outer,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	keyFor := func(definition string, frame *backgroundContext) patternContextKey {
		t.Helper()
		budget.background = frame
		key, ok := newPatternContextKey(definition, bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatalf("could not build contextual key %q", definition)
		}
		return key
	}

	outerKey := keyFor("outer-pattern", outer)
	innerKeyA := keyFor("inner-pattern-a", inner)
	innerKeyB := keyFor("inner-pattern-b", inner)

	outerTile, ok := cache.getOrAllocate(outerKey, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	innerTileA, ok := cache.getOrAllocate(innerKeyA, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate first inner-scope Pattern tile")
	}
	innerTileB, ok := cache.getOrAllocate(innerKeyB, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate second inner-scope Pattern tile")
	}

	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	innerPatternA := &svgPattern{
		lastContextTile: innerTileA, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	innerPatternB := &svgPattern{
		lastContextTile: innerTileB, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		outerPattern: {}, innerPatternA: {}, innerPatternB: {},
	}

	if got, want := budget.usedPixels, int64(12); got != want {
		t.Fatalf("reserved pixels before inner exit = %d, want %d", got, want)
	}
	cache.invalidateBackgroundFrame(inner)

	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile {
		t.Fatalf("inner-scope invalidation did not preserve the outer cache entry: entries=%d", len(cache.entries))
	}
	if cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner-scope invalidation retained incorrect pixel reservations: cache=%d budget=%d, want 4",
			cache.pixels, budget.usedPixels)
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner-scope invalidation cleared or changed the outer Pattern fast path")
	}
	for name, pattern := range map[string]*svgPattern{
		"first inner": innerPatternA,
		"second inner": innerPatternB,
	} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Fatalf("%s Pattern retained an exited Background scope or tile", name)
		}
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner exit = %d, want 1", len(cache.fastPatterns))
	}
	if _, ok := cache.fastPatterns[outerPattern]; !ok {
		t.Fatal("outer Pattern fast-path owner was removed with the inner owners")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("render close leaked Pattern cache state: budget=%d cache=%p entries=%d owners=%d pixels=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || outerPattern.lastContextBackground != nil {
		t.Fatal("render close left the outer Pattern fast path retaining a released tile")
	}
}
