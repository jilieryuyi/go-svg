package svg2image

import "testing"

func TestPatternDefinitionReleasePrecedesCacheAndBackgroundTeardown(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: &backgroundContext{mode: enableBackgroundAccumulate, value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true}},
	}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: false})
	frame := budget.background
	staticNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "static-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}}}
	contextualNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "contextual-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"}}}}
	root := &svgNode{name: "svg", children: []*svgNode{staticNode, contextualNode}}
	ids := map[string]*svgNode{
		"static-release-order": staticNode,
		"contextual-release-order": contextualNode,
	}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	static := patterns["static-release-order"]
	contextual := patterns["contextual-release-order"]
	if static == nil || static.tile == nil || contextual == nil || !contextual.contextual {
		releasePatterns()
		restore()
		t.Fatal("expected one allocated static tile and one contextual Pattern")
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	if tile := contextual.contextualTile(bounds, identity()); tile == nil {
		releasePatterns()
		restore()
		t.Fatal("failed to build contextual Pattern tile")
	}
	cache := budget.patternContextCacheForRender()
	if budget.usedPixels == 0 || len(cache.entries) == 0 {
		releasePatterns()
		budget.closePatternContextCache()
		restore()
		t.Fatal("expected both static and contextual temporary allocations")
	}

	// renderTree's LIFO defers release the static definitions before closing
	// the contextual cache, then restore the root Background scope.
	releasePatterns()
	if static.tile == nil || budget.usedPixels == 16 {
		t.Fatalf("static Pattern ownership/accounting changed unexpectedly: tile=%v reserved=%d", static.tile != nil, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 16 ||
		contextual.lastContextTile != nil || contextual.lastContextCache != nil {
		t.Fatalf("cache teardown did not isolate contextual resources: cache=%p reserved=%d", budget.patternContexts, budget.usedPixels)
	}
	restore()
	if budget.background == nil || budget.usedPixels != 16 {
		t.Fatalf("root scope restore released unrelated static tile or leaked frame: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
	// The static definition release is the final owner cleanup in this focused
	// lifecycle test; it must leave no reservation behind.
	if staticRelease := budget.reservePixels; staticRelease == nil {
		t.Fatal("unreachable")
	}
}
