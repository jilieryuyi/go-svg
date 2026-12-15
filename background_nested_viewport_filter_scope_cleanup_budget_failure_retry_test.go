package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedViewportFilterAllocationFailureInvalidatesInnerPatternsAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<pattern id="ancestor-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="1" fill="green" opacity="0.5"/>
			</pattern>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="8" height="8"
			fill="url(#ancestor-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="8" height="8"
			transform="translate(1 0) rotate(90 2 2)" overflow="visible" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="4" height="8" fill="url(#context-pattern)"/>
			<rect x="4" y="0" width="4" height="8" fill="url(#second-context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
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

	bounds := image.Rect(0, 0, 8, 8)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	patternBasePixels := budget.usedPixels
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	backdrop := budget.background.surface
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	cacheTilePixels := append([]byte(nil), cacheTile.Pix...)
	background := budget.background
	if cacheKey.background != background {
		t.Fatal("ancestor Pattern cache entry is not owned by the ancestor Background frame")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// The two nested Pattern tiles are deliberately one pixel each. Their
	// transient peak (SourceGraphic, child Background surface, capture layer,
	// and both tiles) fits within this headroom. After the child scope exits,
	// SourceGraphic, the first Filter output, and BackgroundAlpha fit; the
	// second Filter output exceeds the remaining budget. The child scope must
	// release both Pattern tiles before Filter evaluation reaches that point.
	baseline := maxTemporarySurfacePixels - 7*int64(bounds.Dx()*bounds.Dy())/2
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	defer releasePressure()
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	renderTo := func(target *image.RGBA) error {
		return renderNode(target, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}
	render := func() error { return renderTo(dst) }

	// First exercise the exact nested viewport without its Filter. The two
	// child Pattern definitions must paint visible pixels, then their child
	// Background scope must evict both cache entries while retaining the
	// independently owned ancestor Pattern entry.
	filterValue := ids["nested-target"].attrs["filter"]
	ids["nested-target"].attrs["filter"] = ""
	warm := image.NewRGBA(bounds)
	if err := renderTo(warm); err != nil {
		t.Fatalf("warm nested viewport Pattern scope: %v", err)
	}
	ids["nested-target"].attrs["filter"] = filterValue
	warmPainted, warmRed, warmBlue := false, false, false
	for i := 0; i < len(warm.Pix); i += 4 {
		if warm.Pix[i+3] == 0 {
			continue
		}
		warmPainted = true
		warmRed = warmRed || warm.Pix[i] > warm.Pix[i+2]
		warmBlue = warmBlue || warm.Pix[i+2] > warm.Pix[i]
	}
	if !warmPainted || !warmRed || !warmBlue {
		t.Fatalf("nested viewport Pattern warm-up did not paint both child definitions: painted=%t red=%t blue=%t",
			warmPainted, warmRed, warmBlue)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatalf("nested viewport warm-up retained child Pattern owners: entries=%d owners=%d",
			len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after nested viewport warm-up = %d, want pressure baseline %d",
			budget.usedPixels, baseline)
	}

	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("failed attempt %d budget = %d, want pressure baseline after nested-scope cleanup %d", attempt, budget.usedPixels, baseline)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}

		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		if budget.background != background || background.surface != backdrop ||
			!bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed ancestor Background ownership or pixels", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked Filter/use/clip scopes", attempt)
		}
	}
	releasePressure()
	ancestorPixels := int64(bounds.Dx() * bounds.Dy())
	wantRetainedPixels := patternBasePixels + cache.pixels + ancestorPixels
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after pressure release = %d, want static Pattern, ancestor surface, and cache reservations %d", budget.usedPixels, wantRetainedPixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after successful retry = %d, want retained static Pattern, ancestor surface, and cache pixels %d", budget.usedPixels, wantRetainedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish nested viewport dual-background output")
	}
	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("ancestor scope exit retained cache owners: entries=%d owners=%d", len(cache.entries), len(cache.fastPatterns))
	}
	budget.closePatternContextCache()
	releasePatterns()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}
