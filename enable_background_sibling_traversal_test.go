package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeContentSiblingContainersRestoreScopeDuringTraversal(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	first := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 0 0 2 2"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"},
		}},
	}
	second := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 4 4 2 2"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "4", "y": "4", "width": "2", "height": "2", "fill": "blue"},
		}},
	}
	parent := &svgNode{name: "g", children: []*svgNode{first, second}}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if err := renderNodeContent(dst, parent, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() sibling traversal error = %v", err)
	}
	if budget.background != root {
		t.Fatal("parent or sibling container scope leaked after renderer traversal")
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first sibling pixel = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(4, 4); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("second sibling pixel = %#v, want opaque blue", got)
	}
}
