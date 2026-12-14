package svg2image

import (
	"testing"
)

func TestOuterContextualPatternDoesNotCacheFailedNestedPatternAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	brokenFilter := &svgNode{
		name: "filter",
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.25", "height": "1",
			"fill": "blue", "filter": "url(#broken-filter)",
		},
	}
	inner := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "inner-failing-pattern",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"broken-filter": brokenFilter},
		budget: budget,
	}
	outer := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "outer-pattern",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"fill": "url(#inner)",
			},
		}},
		patterns: map[string]*svgPattern{"inner": inner},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := outer.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("outer Pattern published a tile after its nested Pattern failed")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 || len(cache.releases) != 0 {
		t.Fatalf("failed nested build left published resources: entries=%d cachePixels=%d reserved=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}
	if len(cache.buildingDefinitions) != 0 {
		t.Fatalf("failed nested build left active definitions: %v", cache.buildingDefinitions)
	}

	// Repair only the nested definition and retry with the same outer Pattern,
	// budget, and target context. A cached transparent outer tile would make
	// this retry remain blank.
	delete(innerChild.attrs, "filter")
	tile := outer.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("outer Pattern did not recover after nested Pattern was repaired")
	}
	painted := false
	for y := 0; y < tile.Bounds().Dy(); y++ {
		for x := 0; x < tile.Bounds().Dx(); x++ {
			if tile.RGBAAt(x, y).A != 0 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatal("retried outer Pattern tile remained transparent")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("successful nested retry accounting: entries=%d cachePixels=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}
