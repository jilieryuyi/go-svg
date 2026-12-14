package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestApplySVGFilterSourceCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	target := &svgNode{
		name: "g",
			attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "3", "height": "3"},
		}},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feOffset", attrs: map[string]string{"dx": "2", "dy": "1"}}},
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := applySVGFilter(dst, target, base, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("applySVGFilter() error = %v", err)
	}
	if budget.background != root {
		t.Fatal("filter source clone leaked its background scope")
	}
	if got := dst.RGBAAt(4, 3); got != (color.RGBA{A: 255}) {
		t.Fatalf("filtered group pixel = %#v, want opaque black", got)
	}
}
