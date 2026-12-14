package svg2image

import (
	"testing"
)

func TestInvalidNestedContextualPatternSamplingAbortsOuterCache(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*svgPattern)
		repair  func(*svgPattern)
	}{
		{
			name: "unsupported tile units",
			breakIt: func(p *svgPattern) { p.units = "unsupportedUnits" },
			repair:  func(p *svgPattern) { p.units = "userSpaceOnUse" },
		},
		{
			name: "non-positive tile dimensions",
			breakIt: func(p *svgPattern) { p.width = 0 },
			repair:  func(p *svgPattern) { p.width = 2 },
		},
		{
			name: "invalid viewport percentage",
			breakIt: func(p *svgPattern) {
				p.dynamicViewportCoordinates = true
				p.rawWidth = "invalid%"
				p.rawHeight = "50%"
			},
			repair: func(p *svgPattern) { p.rawWidth = "50%"; p.rawHeight = "50%" },
		},
		{
			name: "unsupported content units",
			breakIt: func(p *svgPattern) { p.contentUnits = "unsupportedContentUnits" },
			repair:  func(p *svgPattern) { p.contentUnits = "objectBoundingBox" },
		},
		{
			name: "non-invertible pattern transform",
			breakIt: func(p *svgPattern) { p.transform = matrix{} },
			repair:  func(p *svgPattern) { p.transform = identity() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{
				viewportWidth:  4,
				viewportHeight: 4,
			}
			inner := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "invalid-inner-" + tt.name,
				content: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"},
				}},
				budget: budget,
			}
			tt.breakIt(inner)
			outer := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "outer-around-" + tt.name,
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
			if len(cache.entries) != 0 || budget.usedPixels != 0 || len(cache.buildingDefinitions) != 0 {
				t.Fatalf("invalid nested sampling leaked cache state: entries=%d reserved=%d building=%d", len(cache.entries), budget.usedPixels, len(cache.buildingDefinitions))
			}

			// Repair the nested definition and retry the exact same outer context.
			tt.repair(inner)
			tile := outer.contextualTile(bounds, identity())
			if tile == nil {
				t.Fatal("outer tile did not recover after nested Pattern was repaired")
			}
			painted := false
			for y := 0; y < tile.Bounds().Dy(); y++ {
				for x := 0; x < tile.Bounds().Dx(); x++ {
					if _, _, _, a := tile.At(x, y).RGBA(); a != 0 {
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
			if len(cache.buildingDefinitions) != 0 {
				t.Fatalf("successful nested recovery retained %d active build markers", len(cache.buildingDefinitions))
			}
			budget.closePatternContextCache()
			if budget.usedPixels != 0 {
				t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
			}
		})
	}
}

