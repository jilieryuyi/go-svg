package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMaskContentBackgroundFilterFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "background-masked",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "content-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#content-mask)",
		},
	}
	ids := map[string]*svgNode{
		"content-mask": mask,
		"mask-filter":  maskFilter,
	}
	budget := &temporarySurfaceBudget{
		background:  background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Mask-content BackgroundAlpha Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed Mask-content Filter changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("recursion state after Mask-content Filter failure: mask=%v filter=%v",
			budget.maskStack, budget.filterStack)
	}
	if len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("reference state after Mask-content Filter failure: use=%v clip=%v",
			useStack, clipStack)
	}

	// Remove only the injected unsupported primitive and retry the same
	// target, Mask, Filter, recursion maps, and temporary-surface budget.
	maskFilter.children = maskFilter.children[:1]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content BackgroundAlpha Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content Filter retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("reference state after retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful Mask-content Filter retry produced no visible output")
	}
}
