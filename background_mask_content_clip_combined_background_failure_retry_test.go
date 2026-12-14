package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMaskContentClipPathCombinedBackgroundFilterFailureRestoresScopesForRetry(t *testing.T) {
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
			{name: "feUnsupported"},
		},
	}
	maskContentClip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{
			"id": "mask-content-clip", "clipPathUnits": "userSpaceOnUse",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "0", "width": "1", "height": "2"},
		}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "combined-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"clip-path": "url(#mask-content-clip)",
				"filter": "url(#combined-mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#combined-mask)",
		},
	}
	ids := map[string]*svgNode{
		"combined-mask": mask,
		"combined-mask-filter": maskFilter,
		"mask-content-clip": maskContentClip,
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
		t.Fatalf("Mask-content ClipPath combined-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed Mask-content ClipPath Filter changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("failed Mask-content ClipPath Filter mutated backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content ClipPath Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Mask-content ClipPath Filter failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same graph and state.
	maskFilter.children = maskFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content ClipPath combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content ClipPath Filter retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Mask-content ClipPath Filter retry mutated backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content ClipPath Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Mask-content ClipPath Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(1, 0).A; got == 0 {
		t.Fatal("successful Mask-content ClipPath Filter retry produced no visible clipped output")
	}
	if got := dst.RGBAAt(0, 0).A; got != 0 {
		t.Fatalf("successful Mask-content ClipPath Filter retry escaped clipped mask-content area: alpha=%d, want 0", got)
	}
}
