package svg2image

import (
	"image"
	"image/color"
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

	budget.viewportOriginX = 3
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("changed viewport origin failed to build contextual Pattern tile")
	}
	if first == second {
		t.Fatal("fast contextual cache reused a tile across different viewport origins")
	}

	budget.viewportOriginX = 0
	budget.viewportWidth = 16
	third := pattern.contextualTile(bounds, identity())
	if third == nil {
		t.Fatal("changed viewport dimensions failed to build contextual Pattern tile")
	}
	if first == third || second == third {
		t.Fatal("fast contextual cache reused a tile across distinct viewport contexts")
	}

	// Returning to the first context must find its original full-cache entry.
	budget.viewportWidth = 8
	restored := pattern.contextualTile(bounds, identity())
	if restored != first {
		t.Fatal("returning to the original viewport did not reuse its cached tile")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 for distinct viewport contexts", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestContextualPatternFastCacheSeparatesBackgroundSnapshots(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		background: frame,
	}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "background-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "50%", "height": "100%", "fill": "red"},
		}},
		budget: budget,
	}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial Background snapshot failed to build Pattern tile")
	}

	contribution := image.NewRGBA(image.Rect(0, 0, 4, 4))
	contribution.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("fast cache reused Pattern tile after Background pixels changed")
	}

	nextFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = nextFrame
	third := pattern.contextualTile(bounds, identity())
	if third == nil || third == second || third == first {
		t.Fatal("fast cache reused Pattern tile across distinct Background scope identities")
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 distinct Background snapshots", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing Background-aware cache retained %d pixels", budget.usedPixels)
	}
}
