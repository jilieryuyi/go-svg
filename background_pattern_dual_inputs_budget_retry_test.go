package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="pattern-budget-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-input"/>
				<feBlend in="alpha-input" in2="BackgroundImage"
					mode="multiply" result="combined-inputs"/>
			</filter>
			<mask id="pattern-budget-mask" mask-type="alpha"
				maskUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					filter="url(#pattern-budget-filter)"/>
			</mask>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="2" height="2"
			fill="url(#backdrop-pattern)"/>
		<rect id="pattern-target" x="0" y="0" width="2" height="2"
			fill="lime" mask="url(#pattern-budget-mask)"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse Pattern dual-input budget fixture: %v", err)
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

	bounds := image.Rect(0, 0, 2, 2)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget); err != nil {
		releasePatterns()
		t.Fatalf("render actual Pattern backdrop: %v", err)
	}
	// The Pattern tile has already been painted into the backdrop. Release its
	// construction reservation so this test isolates the nested Mask/Filter
	// temporary-surface failure rather than Pattern tile allocation.
	releasePatterns()
	// Contextual Pattern tiles are owned by the render-scoped cache rather
	// than the buildPatterns release list. Close that cache explicitly before
	// positioning the synthetic Filter budget baseline below.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing contextual Pattern backdrop = %d, want 0", budget.usedPixels)
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background

	// The Mask wrapper reserves two destination-sized surfaces. Leave exactly
	// that capacity, so the nested Filter's SourceGraphic allocation fails.
	baseline := maxTemporarySurfacePixels - 2*int64(bounds.Dx()*bounds.Dy())
	budget.usedPixels = baseline
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 17, G: 31, B: 47, A: 255})
	dst.SetRGBA(1, 0, color.RGBA{R: 61, G: 73, B: 89, A: 193})
	dst.SetRGBA(0, 1, color.RGBA{R: 101, G: 113, B: 127, A: 129})
	dst.SetRGBA(1, 1, color.RGBA{R: 149, G: 163, B: 179, A: 67})
	destinationPixels := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err = renderNode(dst, ids["pattern-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("actual Pattern dual-input Mask-content Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, destinationPixels) {
		t.Fatalf("destination changed after Pattern Filter budget failure: got %v, want original %v", dst.Pix, destinationPixels)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after Pattern Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("Pattern Filter budget failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("actual Pattern backdrop mutated after budget failure: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Pattern Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Restore capacity and retry the same graph. Both background inputs must
	// still read the real Pattern-painted backdrop without leaking state.
	budget.usedPixels = 0
	if err := renderNode(dst, ids["pattern-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("actual Pattern dual-input Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Pattern Filter retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful Pattern Filter retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Pattern Filter retry mutated actual Pattern backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Pattern Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful actual Pattern dual-input Filter retry produced no visible output")
	}
}
