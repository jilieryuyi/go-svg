package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2, filterStack: make(map[string]bool)}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	root := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate root Background surface: %v", err)
	}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	rootPattern := newPattern("mixed-scope-root-cache", "red")
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	rootTile := rootPattern.contextualTile(targetBounds, identity())
	if rootTile == nil {
		t.Fatal("build root-scope contextual Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache state: cache=%p entries=%d pixels=%d", cache, len(cache.entries), cache.pixels)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new Background surface: %v", err)
	}
	nestedPattern := newPattern("mixed-scope-inner-cache", "blue")
	nestedTile := nestedPattern.contextualTile(targetBounds, identity())
	if nestedTile == nil || nestedTile == rootTile {
		t.Fatal("build independent nested-scope contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("nested cache state: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feUnsupported"}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	nestedTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage failure = %v, want ErrUnsupportedElement", err)
	}
	if budget.background != nestedNew {
		t.Fatal("nested feImage failure changed the caller's active new-scope frame")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("nested feImage failure damaged live Pattern cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := rootPattern.contextualTile(targetBounds, identity()); got != rootTile {
		t.Fatal("failed nested feImage invalidated the still-live ancestor Pattern tile")
	}
	if got := nestedPattern.contextualTile(targetBounds, identity()); got != nestedTile {
		t.Fatal("failed nested feImage invalidated the active nested-scope Pattern tile")
	}
	if budget.usedPixels != 16 || len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("Pattern cache reuse changed accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	restoreNew()
	if budget.background != accumulate {
		t.Fatal("nested new scope exit did not restore accumulate parent")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("nested scope exit retained inner cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if nestedPattern.lastContextTile != nil || nestedPattern.lastContextValid ||
		nestedPattern.lastContextCache != nil || nestedPattern.lastContextBackground != nil {
		t.Fatal("nested Pattern retained fast-path references after its scope exited")
	}
	restoreAccumulate()
	if budget.background != root {
		t.Fatal("accumulate scope exit did not restore root Background frame")
	}
	if got := rootPattern.contextualTile(targetBounds, identity()); got != rootTile {
		t.Fatal("root Pattern cache entry was not reusable after nested failure and unwind")
	}
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked cache or surfaces: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
