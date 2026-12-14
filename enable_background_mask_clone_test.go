package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeMaskCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	target := &svgNode{
		name: "g",
		attrs: map[string]string{
			"mask": "url(#mask)",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{"id": "mask", "mask-type": "alpha"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10", "fill": "white"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, target, base, identity(), nil, nil, map[string]*svgNode{"mask": mask}, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() with mask error = %v", err)
	}
	if budget.background != root {
		t.Fatal("mask target clone leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("masked target pixel = %#v, want opaque black", got)
	}
}
