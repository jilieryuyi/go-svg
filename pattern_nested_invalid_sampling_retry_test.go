package svg2image

import "testing"

func TestInvalidNestedContextualPatternSamplingAbortsOuterCache(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	inner := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "unsupportedUnits", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "invalid-inner-units",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"},
		}},
		budget: budget,
	}
	outer := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "outer-around-invalid-inner",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1", "fill": "url(#inner)"},
		}},
		patterns: map[string]*svgPattern{"inner": inner},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := outer.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("outer tile was published after invalid nested Pattern sampling")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || budget.usedPixels != 0 {
		t.Fatalf("invalid nested sampling published cache state: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	// Correct the nested Pattern's coordinate mode and retry the exact same
	// outer context. The earlier transparent sample must not poison its cache.
	inner.units = "userSpaceOnUse"
	tile := outer.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("outer tile did not recover after nested Pattern units were corrected")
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
		t.Fatal("recovered outer tile remained transparent")
	}
	if len(cache.entries) != 2 {
		t.Fatalf("successful nested recovery cached %d entries, want 2", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
	}
}
