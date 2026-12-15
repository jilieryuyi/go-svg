package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestContextualPatternReleasesStaleBackgroundGeneration(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8,
		viewportHeight: 8,
		background: frame,
	}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "background-generation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.5", "height": "0.5", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 ||
		budget.usedPixels != 16 || !pattern.lastContextValid {
		t.Fatalf("initial cache state: cache=%v reserved=%d fast=%v",
			cache, budget.usedPixels, pattern.lastContextValid)
	}

	// Updating the active Background snapshot advances its generation while
	// preserving the frame identity. The next lookup must retire the old tile.
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)

	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("updated Background generation reused the stale contextual tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("stale generation retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != second ||
		pattern.lastContextBackground != frame ||
		pattern.lastContextBackgroundGeneration != frame.generation {
		t.Fatal("Pattern fast path does not reference the current Background generation")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owners = %d, want exactly one current owner", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}
