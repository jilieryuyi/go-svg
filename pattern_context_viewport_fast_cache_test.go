package svg2image

import (
	"testing"
)

func TestContextualPatternFastCacheSeparatesViewportContexts(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth:  8,
		viewportHeight: 4,
	}
	pattern := &svgPattern{
		width:        2,
		height:       2,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "viewport-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "50%",
				"height": "100%",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("first viewport failed to build contextual Pattern tile")
	}

	budget.viewportWidth = 16
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("second viewport failed to build contextual Pattern tile")
	}
	if first == second {
		t.Fatal("fast contextual cache reused a tile across different viewport dimensions")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 2 {
		t.Fatalf("contextual cache entries=%d, want 2 for distinct viewport contexts", len(cache.entries))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}
