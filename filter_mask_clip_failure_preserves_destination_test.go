package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFilterMaskClipFailurePreservesExistingDestinationPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	dst := image.NewRGBA(bounds)
	original := color.RGBA{R: 17, G: 83, B: 149, A: 211}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.SetRGBA(x, y, original)
		}
	}

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "3",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"mask-type": "alpha", "maskUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "3",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "3", "height": "3", "fill": "white"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "3", "height": "3"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "3", "height": "3", "fill": "red",
			"filter": "url(#filter)", "mask": "url(#mask)",
			"clip-path": "url(#clip)",
		},
	}
	ids := map[string]*svgNode{"filter": filter, "mask": mask, "clip": clip}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 3,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want ErrUnsupportedElement", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != original {
				t.Errorf("destination pixel (%d,%d) after failed Filter+Mask+ClipPath = %#v, want original %#v",
					x, y, got, original)
			}
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v mask=%v, want empty",
			budget.filterStack, budget.maskStack)
	}
}
