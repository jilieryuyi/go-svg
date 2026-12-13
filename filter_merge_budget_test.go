package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterReleasesMergeSurfaceWhenChildIsInvalid(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode"}, {name: "feOffset"}},
		}},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("filter error = %v, want ErrUnsupportedElement", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after invalid feMerge child", budget.usedPixels)
	}
}
