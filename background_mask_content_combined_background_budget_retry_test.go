package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMaskContentCombinedBackgroundFilterPixelBudgetFailureRestoresScopesForRetry(t *testing.T) {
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

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "budget-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#budget-mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#budget-mask)",
		},
	}
	ids := map[string]*svgNode{
		"budget-mask":        mask,
		"budget-mask-filter": maskFilter,
	}
	// Mask evaluation reserves two full destination-sized surfaces before
	// rendering its content. Leave room for exactly those two 2x2 surfaces;
	// the Mask child's Filter must then fail when it requests its first
	// temporary surface.
	baseline := maxTemporarySurfacePixels - 2*int64(bounds.Dx()*bounds.Dy())
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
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
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("Mask-content combined-background Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after Mask-content Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("Mask-content Filter budget failure changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("Mask-content Filter budget failure mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after Mask-content Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Restore capacity and retry the exact same node graph and state.
	budget.usedPixels = 0
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content combined-background Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content Filter retry changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Mask-content Filter retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after budget recovery retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful Mask-content combined-background Filter retry produced no visible output")
	}
}
