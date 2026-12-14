package svg2image

import (
	"image"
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
	_ = image.Rect(0, 0, 1, 1)
}
