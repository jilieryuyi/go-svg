package svg2image

import "testing"

func TestContextualPatternCycleDoesNotBlockIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#a)"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("cyclic and independent contextual patterns should render safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("mutually recursive pattern unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern was blocked after recursive build: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent Pattern gap unexpectedly painted: %#v", got)
	}
}


func TestContextualPatternCycleGuardRejectsDifferentTargetBoundsAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "recursive-definition",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render-scoped Pattern cache was not initialized")
	}
	if cache.buildingDefinitions == nil {
		cache.buildingDefinitions = make(map[string]bool)
	}
	// A recursive paint-server traversal can arrive with different object
	// bounds, so the guard must be keyed by definition rather than exact tile
	// context. Simulate the outer invocation already building this definition.
	cache.buildingDefinitions[pattern.definitionID] = true
	outerBounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	nestedBounds := floatBounds{minX: 10, minY: 0, maxX: 14, maxY: 4, valid: true}
	if tile := pattern.contextualTile(nestedBounds, identity()); tile != nil {
		t.Fatal("same recursive definition with different target bounds bypassed the cycle guard")
	}
	if !cache.buildingDefinitions[pattern.definitionID] {
		t.Fatal("rejected nested lookup cleared the outer invocation's cycle marker")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cycle rejection allocated or published a tile: entries=%d cachePixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Once the outer invocation unwinds, the same definition must be usable
	// again. Remove the simulated outer marker and retry a valid target.
	delete(cache.buildingDefinitions, pattern.definitionID)
	tile := pattern.contextualTile(outerBounds, identity())
	if tile == nil {
		t.Fatal("valid Pattern build remained blocked after recursive invocation unwound")
	}
	if got := tile.RGBAAt(0, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("retried Pattern tile content = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d budget=%d, want 1/16/16",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
	}
}
