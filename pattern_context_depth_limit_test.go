package svg2image

import (
	"fmt"
	"testing"
)

func TestContextualPatternBuildDepthIsBounded(t *testing.T) {
	newPattern := func(budget *temporarySurfaceBudget) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			contextual: true, definitionID: "depth-limit-pattern",
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "0.25", "height": "1", "fill": "blue",
			}}},
			budget: budget,
		}
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	t.Run("last permitted level", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		for i := 0; i < maxSVGReferenceDepth-1; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		tile := newPattern(budget).contextualTile(bounds, identity())
		if tile == nil {
			t.Fatal("Pattern at the final permitted nested level was rejected")
		}
		if cache.buildingDefinitions["depth-limit-pattern"] {
			t.Fatal("completed Pattern retained its active-build marker")
		}
		if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
			t.Fatalf("permitted-level accounting: entries=%d cachePixels=%d budget=%d",
				len(cache.entries), cache.pixels, budget.usedPixels)
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})

	t.Run("one beyond limit", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		for i := 0; i < maxSVGReferenceDepth; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		if tile := newPattern(budget).contextualTile(bounds, identity()); tile != nil {
			t.Fatal("Pattern beyond the nested build-depth limit was accepted")
		}
		if len(cache.buildingDefinitions) != maxSVGReferenceDepth {
			t.Fatalf("rejected build changed active ancestors: got %d, want %d",
				len(cache.buildingDefinitions), maxSVGReferenceDepth)
		}
		if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 || len(cache.releases) != 0 {
			t.Fatalf("depth rejection allocated or published resources: entries=%d cachePixels=%d budget=%d releases=%d",
				len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})
}
