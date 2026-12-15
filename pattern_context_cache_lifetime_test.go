package svg2image

import (
	"bytes"
	"testing"
)

func TestContextualPatternFastCacheDoesNotReuseTileAfterRenderCacheClose(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width:        4,
		height:       4,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "render-lifetime",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "0.25",
				"height": "1",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || len(firstCache.entries) != 1 {
		t.Fatal("initial render cache was not populated")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("initial reserved pixels=%d, want 16", budget.usedPixels)
	}
	firstPixels := append([]byte(nil), first.Pix...)

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("render cache close did not release resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || len(firstCache.fastPatterns) != 0 {
		t.Fatal("render cache close retained the Pattern fast-path tile reference")
	}

	// Reuse the same Pattern definition identity with changed content in the
	// next render. A stale fast-cache entry or aliased tile would either return
	// the old pixels or mutate the completed tile retained by the prior render.
	pattern.content[0].attrs["fill"] = "blue"
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("contextual tile was not rebuilt after render cache close")
	}
	if second == first {
		t.Fatal("fast cache reused a tile from the closed render cache")
	}
	if bytes.Equal(second.Pix, firstPixels) {
		t.Fatal("new render reused stale pixels after the Pattern content changed")
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("new render mutated the completed tile from the closed render")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || len(secondCache.entries) != 1 {
		t.Fatal("subsequent render did not create an independent cache entry")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("rebuilt tile reserved pixels=%d, want 16", budget.usedPixels)
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("second render changed the prior render's tile before cache cleanup")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render cache close retained %d reserved pixels", budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		secondCache != nil && len(secondCache.fastPatterns) != 0 {
		t.Fatal("second render cache close retained the Pattern fast-path tile reference")
	}
}


func TestPatternContextCacheCloseClearsEveryFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{
				name: "rect",
				attrs: map[string]string{
					"width": "1", "height": "1", "fill": fill,
				},
			}},
			budget: budget,
		}
	}
	first := newPattern("shared-cache-first", "red")
	second := newPattern("shared-cache-second", "blue")
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if first.contextualTile(bounds, identity()) == nil {
		t.Fatal("first Pattern tile build failed")
	}
	if second.contextualTile(bounds, identity()) == nil {
		t.Fatal("second Pattern tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || len(cache.fastPatterns) != 2 {
		t.Fatalf("shared render cache state: cache=%p entries=%d fast owners=%d, want 2/2",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != 32 {
		t.Fatalf("shared cache reserved pixels=%d, want 32", budget.usedPixels)
	}

	budget.closePatternContextCache()
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Errorf("%s Pattern retained a fast-path reference after shared cache close", name)
		}
	}
	if len(cache.fastPatterns) != 0 || len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("shared cache was not fully cleared: owners=%d entries=%d cachePixels=%d reserved=%d",
			len(cache.fastPatterns), len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Cache close is also used by deferred cleanup paths. Repeating it must
	// not release the same temporary surfaces twice or resurrect references.
	cache.close()
	if budget.usedPixels != 0 || first.lastContextTile != nil ||
		second.lastContextTile != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("repeated cache close changed the fully released state")
	}
}


func TestOlderPatternContextCacheCloseDoesNotClearNewerFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "cache-owner-switch",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	firstTile := pattern.contextualTile(bounds, identity())
	if firstTile == nil {
		t.Fatal("first render tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || pattern.lastContextCache != firstCache {
		t.Fatal("Pattern did not register the first cache as its fast-path owner")
	}

	// Simulate the same long-lived Pattern being sampled by a subsequent
	// render operation before the previous cache's deferred close runs.
	budget.patternContexts = nil
	secondTile := pattern.contextualTile(bounds, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second render did not build an independent tile")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || pattern.lastContextCache != secondCache {
		t.Fatal("Pattern fast path did not transfer to the newer render cache")
	}
	if budget.usedPixels != 32 {
		t.Fatalf("two live render caches reserved %d pixels, want 32", budget.usedPixels)
	}

	firstCache.close()
	if pattern.lastContextTile != secondTile || !pattern.lastContextValid ||
		pattern.lastContextCache != secondCache {
		t.Fatal("closing the older cache cleared or replaced the newer fast-path owner")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("closing older cache left %d reserved pixels, want 16", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || budget.usedPixels != 0 {
		t.Fatal("closing the current cache did not clear its fast path and release all pixels")
	}
}
