package svg2image

import "testing"

func TestPatternContextFailureGenerationDoesNotPoisonLaterBuilds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	broken := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-broken",
		content: []*svgNode{{name: "foreignObject"}},
		budget: budget,
	}
	if tile := broken.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("unsupported child unexpectedly produced a Pattern tile")
	}
	failedGeneration := budget.patternContextFailureGeneration
	if failedGeneration == 0 {
		t.Fatal("failed Pattern build did not advance the failure generation")
	}

	// The counter is a snapshot token, not a sticky error flag. An unrelated
	// successful Pattern build must compare against its own starting value.
	healthy := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-healthy",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	if tile := healthy.contextualTile(bounds, identity()); tile == nil {
		t.Fatal("an earlier unrelated failure poisoned a healthy Pattern build")
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("healthy build changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	// Repair the original definition and retry it in the same render budget.
	// The non-zero historical counter must not make this retry fail either.
	broken.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	if tile := broken.contextualTile(bounds, identity()); tile == nil {
		t.Fatal("Pattern did not recover after repairing its failed content")
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("successful retry changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("post-retry cache accounting: entries=%d cache=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}
