package svg2image

import "testing"

func TestPatternDefinitionReleasePrecedesCacheAndBackgroundTeardown(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: &backgroundContext{mode: enableBackgroundAccumulate, value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true}},
	}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: false})
	parent := budget.background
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
	staticPixels := int64(static.tile.Bounds().Dx() * static.tile.Bounds().Dy())
	contextualPixels := int64(contextual.lastContextTile.Bounds().Dx() * contextual.lastContextTile.Bounds().Dy())
	if static.tile == nil || budget.usedPixels != staticPixels+contextualPixels {
		t.Fatalf("static Pattern ownership/accounting changed unexpectedly: tile=%v reserved=%d want=%d", static.tile != nil, budget.usedPixels, staticPixels+contextualPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != staticPixels ||
		contextual.lastContextTile != nil || contextual.lastContextCache != nil {
		t.Fatalf("cache teardown did not isolate contextual resources: cache=%p reserved=%d want=%d", budget.patternContexts, budget.usedPixels, staticPixels)
	}
	restore()
	if budget.background != parent || budget.usedPixels != staticPixels {
		t.Fatalf("root scope restore released unrelated static tile or leaked frame: frame=%p reserved=%d wantFrame=%p reserved=%d", budget.background, budget.usedPixels, parent, staticPixels)
	}
	// buildPatterns owns static tile reservations; its release closure is safe
	// to invoke again because each allocation release is one-shot.
	releasePatterns()
	if budget.usedPixels != 0 {
		t.Fatalf("releasing static definitions retained %d temporary pixels", budget.usedPixels)
	}
}
