package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheIsRenderScopedAndCloseIsIdempotent(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	if first == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}
	if reused := budget.patternContextCacheForRender(); reused != first {
		t.Fatal("same render operation did not reuse its Pattern context cache")
	}

	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "render-one"}, image.Rect(0, 0, 4, 3), budget); !ok {
		t.Fatal("failed to allocate render-scoped Pattern tile")
	}
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels = %d, want 12", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("render close retained cache or pixel reservation: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}

	// Cleanup is deliberately safe to call more than once, including when a
	// render exits through multiple deferred cleanup paths.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated render close changed pixel accounting: %d", budget.usedPixels)
	}

	second := budget.patternContextCacheForRender()
	if second == nil || second == first {
		t.Fatal("a subsequent render reused the closed render's Pattern cache")
	}
	if _, ok := second.getOrAllocate(patternContextKey{definitionID: "render-two"}, image.Rect(0, 0, 2, 2), budget); !ok {
		t.Fatal("new render could not allocate a Pattern tile")
	}
	if budget.usedPixels != 4 {
		t.Fatalf("new render reserved pixels = %d, want 4", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestBackgroundScopeRestoreInvalidatesOnlyItsPatternCacheEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := image.Rect(0, 0, 2, 2)
	outerKey := patternContextKey{
		definitionID: "outer-scope-lifecycle",
		background: outer,
		backgroundGeneration: outer.generation,
	}
	outerTile, ok := cache.getOrAllocate(outerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{outerPattern: {}}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	innerSurface, releaseSurface, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	inner.surface = innerSurface
	inner.release = releaseSurface

	innerKey := patternContextKey{
		definitionID: "inner-scope-lifecycle",
		background: inner,
		backgroundGeneration: inner.generation,
	}
	innerTile, ok := cache.getOrAllocate(innerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate inner-scope Pattern tile")
	}
	innerPattern := &svgPattern{
		lastContextTile: innerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns[innerPattern] = struct{}{}

	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels before inner scope exit = %d, want 12", budget.usedPixels)
	}
	restoreInner()

	if budget.background != outer {
		t.Fatal("inner scope restore did not reinstate the exact outer Background frame")
	}
	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope restore did not release only inner resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if inner.surface != nil || inner.release != nil {
		t.Fatal("inner Background surface remained owned after scope restore")
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		innerPattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("inner Pattern retained a fast-path reference after its Background scope exited")
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner scope restore disturbed the outer Pattern fast path")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner scope exit = %d, want 1", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	restoreOuter()
	if budget.usedPixels != 0 || budget.background != nil {
		t.Fatalf("final scope cleanup leaked resources or frame: reserved=%d background=%p",
			budget.usedPixels, budget.background)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("final render cleanup retained the outer Pattern fast path")
	}
}
