package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedMaskDualBackgroundFilterFailurePreservesContextualPatternCacheForRetry(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="contextual-backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="nested-dual-input-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-input"/>
				<feBlend in="alpha-input" in2="BackgroundImage" mode="multiply"
					result="combined-inputs"/>
				<feUnsupported/>
			</filter>
			<mask id="inner-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					filter="url(#nested-dual-input-filter)"/>
			</mask>
			<mask id="outer-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					mask="url(#inner-context-mask)"/>
			</mask>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#contextual-backdrop)"/>
		<rect id="nested-mask-target" x="0" y="0" width="4" height="4"
			fill="lime" mask="url(#outer-context-mask)"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Mask contextual Pattern fixture: %v", err)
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
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	cacheTile := cache.entries[func() patternContextKey {
		for key := range cache.entries {
			return key
		}
		return patternContextKey{}
	}()].tile
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background

	dst := image.NewRGBA(bounds)
	err = renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested Mask dual-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination after nested Filter failure at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("nested Filter failure changed caller Background context or Pattern backdrop")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cacheTile != cache.entries[func() patternContextKey {
			for key := range cache.entries {
				return key
			}
			return patternContextKey{}
		}()].tile {
		t.Fatal("nested Mask failure discarded or replaced the completed contextual Pattern cache entry")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if budget.usedPixels != cache.pixels {
		t.Fatalf("temporary pixels after nested Filter failure = %d, cache owns %d",
			budget.usedPixels, cache.pixels)
	}

	// Remove only the injected Filter failure. The nested Mask graph must
	// retry against the same render-scoped Pattern tile and original backdrop.
	filter := ids["nested-dual-input-filter"]
	filter.children = filter.children[:2]
	if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask dual-background Filter retry = %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		budget.usedPixels != cache.pixels {
		t.Fatalf("successful retry changed render-scoped Pattern cache ownership: cache=%p entries=%d pixels=%d budget=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful nested Filter retry changed caller Background context or Pattern backdrop")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask dual-background Filter retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Repeatedly reintroduce the same late Filter failure after a successful
	// render. Each failed pass must preserve the completed contextual tile,
	// leave the destination atomic, and permit another byte-identical retry.
	for attempt := 2; attempt <= 4; attempt++ {
		filter.children = append(filter.children, &svgNode{name: "feUnsupported", attrs: map[string]string{}})
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrUnsupportedElement) {
			t.Fatalf("nested Mask failure cycle %d error = %v, want ErrUnsupportedElement", attempt, err)
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("destination after failure cycle %d at (%d,%d) = %#v, want transparent", attempt, x, y, got)
				}
			}
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != cache.pixels || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("failure cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failure cycle %d leaked background or scope state", attempt)
		}

		filter.children = filter.children[:len(filter.children)-1]
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful retry cycle %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("successful retry cycle %d differs from first output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != cache.pixels || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("successful retry cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("successful retry cycle %d leaked background or scope state", attempt)
		}
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("render cache close retained resources: cache=%v budget=%d cachePixels=%d entries=%d releases=%d",
			budget.patternContexts, budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}
}
