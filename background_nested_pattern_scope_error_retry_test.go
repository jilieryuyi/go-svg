package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedBackgroundPatternFilterSourceErrorReleasesInnerOwnersAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="inner-red" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="inner-blue" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
		</defs>
		<g id="nested-source" enable-background="new">
			<rect x="0" y="0" width="2" height="4" fill="url(#inner-red)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#inner-blue)"/>
			<rect x="0" y="0" width="-1" height="1" fill="white"/>
		</g>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Pattern source error fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	gradients := parseGradients(root)
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	outerPattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "ancestor-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := outerPattern.contextualTile(target, identity())
	if outerTile == nil {
		t.Fatal("ancestor contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache was not initialized: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	outerSurface := outer.surface

	render := func() error {
		return renderNodeWithBackgroundCapture(dst, ids["nested-source"], base,
			identity(), gradients, patterns, ids, make(map[string]bool),
			make(map[string]bool), budget)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		err = render()
		if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
			t.Fatalf("nested source attempt %d error = %v, want negative rectangle dimensions", attempt, err)
		}
		if budget.background != outer {
			t.Fatalf("failed nested source attempt %d did not restore ancestor Background frame", attempt)
		}
		if outer.surface != outerSurface || outer.surface == nil {
			t.Fatalf("failed nested source attempt %d released or replaced ancestor surface", attempt)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.pixels != 4 ||
			budget.usedPixels != 20 {
			t.Fatalf("failed nested source attempt %d leaked child resources or damaged ancestor cache: entries=%d owners=%d cachePixels=%d reserved=%d",
				attempt, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}
		ancestorTileFound := false
		for _, entry := range cache.entries {
			if entry.tile == outerTile {
				ancestorTileFound = true
				break
			}
		}
		if !ancestorTileFound {
			t.Fatalf("failed nested source attempt %d removed ancestor Pattern tile", attempt)
		}
		if outerPattern.contextualTile(target, identity()) != outerTile {
			t.Fatalf("failed nested source attempt %d failed to reuse ancestor Pattern tile", attempt)
		}
		if !bytes.Equal(outerTile.Pix, outerPixels) {
			t.Fatalf("failed nested source attempt %d mutated ancestor Pattern pixels", attempt)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("failed nested source attempt %d leaked Filter stack: %v", attempt, budget.filterStack)
		}
	}

	// Repair the deliberately malformed child and retry through the same real
	// nested Background capture path. The successful child scope must also
	// invalidate its two Pattern owners on exit, leaving only the ancestor.
	ids["nested-source"].children[2].attrs["width"] = "1"
	if err := render(); err != nil {
		t.Fatalf("nested source retry after repairing child: %v", err)
	}
	if budget.background != outer || outer.surface != outerSurface {
		t.Fatal("successful nested source retry changed ancestor Background ownership")
	}
	ancestorTileFound := false
	for _, entry := range cache.entries {
		if entry.tile == outerTile {
			ancestorTileFound = true
			break
		}
	}
	if len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		!ancestorTileFound || cache.pixels != 4 || budget.usedPixels != 20 {
		t.Fatalf("successful nested source retry retained child cache resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if outerPattern.contextualTile(target, identity()) != outerTile ||
		!bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("successful nested source retry did not preserve ancestor Pattern tile")
	}

	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 ||
		len(cache.fastPatterns) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("ancestor scope exit leaked resources: background=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}
