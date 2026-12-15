package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestUnavailableBackgroundScopePatternFilterFailurePreservesAncestorAndRetries(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate ancestor Background: %v", err)
	}
	outerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-ancestor",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	outerTile := outerPattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("build ancestor Pattern tile")
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache initialization: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}

	// The nearest new scope is deliberately unavailable. Pattern content must
	// use a transparent Background input, but its cache still belongs to this
	// scope and must be reclaimed when the scope exits.
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	inner := budget.background
	if inner == nil || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("expected an unavailable nearest Background scope")
	}
	brokenFilter := &svgNode{
		name: "filter",
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.5", "height": "1",
			"fill": "blue", "filter": "url(#unavailable-broken-filter)",
		},
	}
	innerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-child",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"unavailable-broken-filter": brokenFilter},
		budget: budget,
	}
	parent := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-parent",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#unavailable-child)",
		}}},
		patterns: map[string]*svgPattern{"unavailable-child": innerPattern},
		budget: budget,
	}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent Pattern published a tile after nested Filter failure")
	}
	if budget.background != inner || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("failed nested Filter changed the unavailable Background scope")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("failed build changed ancestor/cache accounting: entries=%d cache=%d reserved=%d, want 1/16/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	ancestorKey := patternContextKey{
		definitionID: outerPattern.definitionID,
		background: outer,
		backgroundGeneration: outer.generation,
		backgroundScope: outer,
	}
	if entry, ok := cache.entries[ancestorKey]; !ok || entry.tile != outerTile {
		t.Fatal("failed unavailable-scope build evicted the ancestor Pattern tile")
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) ||
		outerPattern.contextualTile(bounds, identity()) != outerTile {
		t.Fatal("failed unavailable-scope build changed or prevented ancestor cache reuse")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed build leaked Pattern/Filter stack state: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	// Repair only the nested Filter and retry using the same unavailable scope,
	// Pattern definitions, cache, and ancestor snapshot.
	delete(innerChild.attrs, "filter")
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("nested Pattern did not recover after repairing its Filter")
	}
	if len(cache.entries) != 3 || cache.pixels != 48 || budget.usedPixels != 64 {
		t.Fatalf("successful retry accounting: entries=%d cache=%d reserved=%d, want 3/48/64",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	for _, pattern := range []*svgPattern{innerPattern, parent} {
		key := patternContextKey{
			definitionID: pattern.definitionID,
			backgroundScope: inner,
		}
		if entry, ok := cache.entries[key]; !ok || entry.tile == nil {
			t.Fatalf("successful retry did not publish %q under unavailable scope identity", pattern.definitionID)
		}
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) ||
		outerPattern.contextualTile(bounds, identity()) != outerTile {
		t.Fatal("successful retry damaged or evicted the ancestor Pattern tile")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked Pattern/Filter stack state: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("unavailable scope exit did not reclaim only its Pattern resources: frame=%p entries=%d owners=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for _, pattern := range []*svgPattern{innerPattern, parent} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackgroundScope != nil {
			t.Fatalf("Pattern %q retained fast-path ownership after unavailable scope exit", pattern.definitionID)
		}
	}
	if outerPattern.contextualTile(bounds, identity()) != outerTile ||
		!bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("ancestor Pattern cache was not reusable after unavailable-scope retry and unwind")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("closing empty cache changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}
