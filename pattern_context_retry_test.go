package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestContextualPatternCacheCanRetryAfterContentRenderError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		x:             0,
		y:             0,
		width:         2,
		height:        2,
		scaleX:        1,
		scaleY:        1,
		units:         "userSpaceOnUse",
		contentUnits:  "objectBoundingBox",
		transform:     identity(),
		opacity:       1,
		contextual:    true,
		definitionID:  "retry-pattern",
		content:       []*svgNode{{name: "foreignObject"}},
		budget:        budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile was published after an unsupported child failed to render")
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("failed contextual build did not initialize its render cache")
	}
	if cache.buildingDefinitions["retry-pattern"] {
		t.Fatal("failed contextual build left its definition marked as building")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed contextual build leaked cache resources: entries=%d cachePixels=%d reservedPixels=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	pattern.content = []*svgNode{{
		name: "rect",
		attrs: map[string]string{
			"width":  "2",
			"height": "2",
			"fill":   "red",
		},
	}}
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("contextual tile could not be retried after the failed build")
	}
	got := color.RGBAModel.Convert(tile.At(0, 0)).(color.RGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("retried contextual tile sample = %#v, want opaque red", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d reservedPixels=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestPatternContextCacheReleasesReservationWhenBuilderPanics(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 4, 4)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated Pattern content panic")
		})
	}()
	if recovered == nil {
		t.Fatal("builder panic was not propagated")
	}
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("builder panic leaked cache resources: reserved=%d cachePixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.Set(1, 1, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("cache could not retry after a builder panic")
	}
	if budget.usedPixels != 16 || cache.pixels != 16 || len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting: reserved=%d cachePixels=%d entries=%d, want 16/16/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d pixels after retry", budget.usedPixels)
	}
}
