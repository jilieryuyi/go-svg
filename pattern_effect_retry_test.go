package svg2image

import (
	"testing"
)

func TestContextualPatternCacheRetriesAfterNestedFilterValidationError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	filter := &svgNode{
		name: "filter",
		children: []*svgNode{{
			name: "feUnsupported",
		}},
	}
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width":  "0.25",
			"height": "1",
			"fill":   "red",
			"filter": "url(#broken-filter)",
		},
	}
	pattern := &svgPattern{
		width:        4,
		height:       4,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		contextual:   true,
		definitionID: "pattern-with-filter",
		content:      []*svgNode{child},
		ids:          map[string]*svgNode{"broken-filter": filter},
		budget:       budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("invalid nested filter unexpectedly produced a Pattern tile")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack was not restored after validation error: %v", budget.filterStack)
	}
	if cache := budget.patternContexts; cache != nil &&
		(len(cache.entries) != 0 || cache.pixels != 0 || len(cache.releases) != 0) {
		t.Fatalf("failed nested filter build polluted Pattern cache: entries=%d pixels=%d releases=%d",
			len(cache.entries), cache.pixels, len(cache.releases))
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed nested filter build retained %d temporary pixels", budget.usedPixels)
	}

	// Repair the child without replacing the Pattern or render budget. A
	// successful retry proves both the filter recursion guard and Pattern
	// definition guard were unwound on the failed nested render.
	delete(child.attrs, "filter")
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("Pattern tile did not recover after nested filter error")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack retained entries after retry: %v", budget.filterStack)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful retry did not publish exactly one tile: cache=%v", cache)
	}
	if budget.usedPixels != 16 {
		t.Fatalf("successful retry reserved %d pixels, want 16", budget.usedPixels)
	}
	if got := tile.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("recovered Pattern tile contains no painted pixels")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("closing recovered cache retained resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
}

func TestContextualPatternCacheRetriesAfterNestedMaskClipError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	mask := &svgNode{
		name: "mask",
		children: []*svgNode{{
			name: "foreignObject",
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2",
			"fill": "red",
			"mask": "url(#broken-mask)",
			"clip-path": "url(#clip)",
		},
	}
	pattern := &svgPattern{
		width: 2, height: 2,
		scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		contextual: true,
		definitionID: "pattern-with-mask-clip",
		content: []*svgNode{child},
		ids: map[string]*svgNode{
			"broken-mask": mask,
			"clip": clip,
		},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual Pattern tile was published after nested Mask render error")
	}
	if cache := budget.patternContexts; cache != nil &&
		(len(cache.entries) != 0 || cache.pixels != 0 || len(cache.releases) != 0) {
		t.Fatalf("failed Mask/ClipPath build polluted Pattern cache: entries=%d pixels=%d releases=%d",
			len(cache.entries), cache.pixels, len(cache.releases))
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed Mask/ClipPath build retained %d temporary pixels", budget.usedPixels)
	}

	// Repair only the Mask definition and retry with the same Pattern,
	// resource map, and budget. This catches stale Pattern/Mask recursion
	// state and cache entries left behind by the failed nested composition.
	mask.children = []*svgNode{{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "white"},
	}}
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("Pattern tile did not recover after nested Mask/ClipPath error")
	}
	if got := tile.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("recovered Pattern tile sample = %#v, want opaque red", got)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("successful retry did not publish exactly one tile: cache=%v", cache)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("successful retry reserved %d pixels, want 4", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("closing recovered cache retained resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
}
