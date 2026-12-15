package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedViewportDualBackgroundFilterBudgetFailurePreservesContextualPatternCache(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#context-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="4" height="4"
			transform="translate(1 0) rotate(90 2 2)" overflow="hidden" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="2" height="4" fill="url(#context-pattern)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#second-context-pattern)"/>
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

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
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
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep the completed Pattern tile reserved, allow SourceGraphic, the
	// nested enable-background:new backdrop surface, and the materialized
	// BackgroundAlpha view, then reject the Filter primitive output.
	// BackgroundImage borrows the immutable scope surface without allocation.
	// The nested SourceGraphic now samples two distinct contextual Pattern
	// definitions. Both completed tiles remain cached when the later Filter
	// primitive allocation is rejected.
	patternTilePixels := int64(2 * 8 * 8)
	baseline := maxTemporarySurfacePixels - 3*int64(bounds.Dx()*bounds.Dy()) - patternTilePixels
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	render := func() error {
		return renderNode(dst, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}

	nestedCacheTiles := make(map[patternContextKey]*image.RGBA)
	nestedCachePixels := make(map[patternContextKey][]byte)
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline+patternTilePixels {
			t.Fatalf("failed attempt %d budget = %d, want baseline plus retained nested Pattern tile %d", attempt, budget.usedPixels, baseline+patternTilePixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 3 ||
			cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}
		for key, entry := range cache.entries {
			if key == cacheKey {
				continue
			}
			if entry.tile == nil {
				t.Fatalf("failed attempt %d retained a nil nested Pattern tile", attempt)
			}
			if previous := nestedCacheTiles[key]; previous != nil && previous != entry.tile {
				t.Fatalf("failed attempt %d rebuilt nested Pattern cache entry %q", attempt, key.definitionID)
			}
			nestedCacheTiles[key] = entry.tile
			if nestedCachePixels[key] == nil {
				nestedCachePixels[key] = append([]byte(nil), entry.tile.Pix...)
			}
		}
		if len(nestedCacheTiles) != 2 {
			t.Fatalf("failed attempt %d cached %d nested Pattern tiles, want two", attempt, len(nestedCacheTiles))
		}
		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		for key, tile := range nestedCacheTiles {
			if !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
				t.Fatalf("failed attempt %d mutated nested contextual Pattern tile %q", attempt, key.definitionID)
			}
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked scopes: filter=%v mask=%v use=%v clip=%v",
				attempt, budget.filterStack, budget.maskStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != cache.pixels {
		t.Fatalf("budget after pressure release = %d, want cache reservation %d", budget.usedPixels, cache.pixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 3 ||
		cache.entries[cacheKey].tile != cacheTile || len(nestedCacheTiles) != 2 {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	for key, tile := range nestedCacheTiles {
		if cache.entries[key].tile != tile || !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
			t.Fatalf("successful retry replaced or mutated nested contextual Pattern tile %q", key.definitionID)
		}
	}
	if budget.usedPixels != cache.pixels {
		t.Fatalf("budget after successful retry = %d, want retained cache pixels %d", budget.usedPixels, cache.pixels)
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
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d releases=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries), len(cache.releases))
	}
}
