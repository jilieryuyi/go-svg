package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestNestedMaskCombinedBackgroundFilterFailureUnwindsEveryMaskScopeForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeFilter := func(injectFailure bool) *svgNode {
		children := []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
		}
		if injectFailure {
			children = append(children, &svgNode{name: "feUnsupported"})
		}
		return &svgNode{
			name: "filter",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0", "y": "0", "width": "2", "height": "2",
			},
			children: children,
		}
	}

	innerFilter := makeFilter(true)
	outerFilter := makeFilter(false)
	innerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "inner-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#inner-filter)",
			},
		}},
	}
	outerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "outer-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"mask": "url(#inner-mask)",
				"filter": "url(#outer-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
		"inner-filter": innerFilter, "outer-filter": outerFilter,
	}
	budget := &temporarySurfaceBudget{
		background: background,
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
		t.Fatalf("inner Mask-content combined-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested Mask failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("nested Mask failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested Mask failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same nested effect graph
	// with the same destination, background, budget, and recursion maps.
	innerFilter.children = innerFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
}
