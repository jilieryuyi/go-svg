package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeClipPathCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	target := &svgNode{
		name: "g",
		attrs: map[string]string{
			"clip-path": "url(#clip)",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "clip"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "8", "height": "8"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, target, base, identity(), nil, nil, map[string]*svgNode{"clip": clip}, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() with clip-path error = %v", err)
	}
	if budget.background != root {
		t.Fatal("clip-path target clone leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("clipped target pixel = %#v, want opaque black", got)
	}
}
