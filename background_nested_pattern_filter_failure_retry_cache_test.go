package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestNestedBackgroundPatternFilterFailurePreservesAncestorCacheAndRetries(t *testing.T) {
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
		definitionID: "nested-filter-failure-ancestor",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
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

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate nested Background: %v", err)
	}
	brokenFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.5", "height": "1",
			"fill": "blue", "filter": "url(#nested-broken-filter)",
		},
	}
	innerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-child",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"nested-broken-filter": brokenFilter},
		budget: budget,
	}
	outerNested := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-parent",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#nested-child)",
		}}},
		patterns: map[string]*svgPattern{"nested-child": innerPattern},
		budget: budget,
	}
	nestedTarget := outerNested.contextualTile(bounds, identity())
	if nestedTarget != nil {
		t.Fatal("parent Pattern published a tile after its nested Pattern Filter failed")
	}
	if budget.background != inner {
		t.Fatal("failed nested Pattern Filter changed the active inner Background frame")
	}
	if len(cache.entries) != 1 || cache.entries[patternContextKey{
		definitionID: "nested-filter-failure-ancestor",
		background: outer, backgroundGeneration: outer.generation,
		backgroundScope: outer,
	}] .tile != outerTile {
		t.Fatalf("failed nested Pattern build damaged ancestor cache: entries=%d", len(cache.entries))
	}
	if cache.pixels != 16 || budget.usedPixels != 48 {
		t.Fatalf("failed nested Pattern resource accounting: cache=%d reserved=%d, want 16/48",
			cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("failed nested Pattern Filter mutated ancestor tile pixels")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed nested Pattern left active build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	// Repair only the nested Filter and retry with the same live frames/cache.
	delete(innerChild.attrs, "filter")
	retried := outerNested.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("nested Pattern did not recover after repairing its Filter")
	}
	if len(cache.entries) != 3 || cache.pixels != 48 || budget.usedPixels != 80 {
		t.Fatalf("successful nested retry accounting: entries=%d cache=%d reserved=%d, want 3/48/80",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) || outerPattern.contextualTile(bounds, identity()) != outerTile {
		t.Fatal("successful nested retry changed or evicted ancestor Pattern tile")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner scope exit did not retain only ancestor resources: frame=%p entries=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		outerNested.lastContextTile != nil || outerNested.lastContextValid ||
		outerNested.lastContextCache != nil || outerNested.lastContextBackground != nil {
		t.Fatal("nested Pattern definitions retained fast-path references after scope exit")
	}
	if outerPattern.contextualTile(bounds, identity()) != outerTile || !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("ancestor Pattern cache was not reusable after nested failure, retry, and unwind")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("closing empty cache changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}
