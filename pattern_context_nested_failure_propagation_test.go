package svg2image

import (
	"testing"
)

func TestContextualPatternParentDoesNotPublishAfterNestedCycleFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	child := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "recoverable-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		budget: budget,
	}
	child.patterns = map[string]*svgPattern{"recoverable-child": child}
	parent := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "parent-with-failing-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		patterns: map[string]*svgPattern{"recoverable-child": child},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent published a tile after its nested Pattern hit a cycle")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || len(cache.releases) != 0 {
		t.Fatalf("nested cycle left partial cache state: entries=%d cachePixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	// Repair the nested definition and retry without replacing the render cache.
	child.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("parent did not recover after the nested Pattern definition was repaired")
	}
	if got := retried.RGBAAt(1, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("recovered parent pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 32 ||
		budget.usedPixels != 32 || len(cache.releases) != 2 {
		t.Fatalf("recovered cache accounting: entries=%d cachePixels=%d budget=%d releases=%d; want 2/32/32/2",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing recovered cache retained %d pixels", budget.usedPixels)
	}
}
