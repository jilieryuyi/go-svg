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

func TestSVGFilterReleasesMergeSurfaceWhenNodeLimitIsExceeded(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	nodes := make([]*svgNode, 33)
	for i := range nodes {
		nodes[i] = &svgNode{name: "feMergeNode"}
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feMerge", children: nodes}},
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
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("filter error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after merge node limit", budget.usedPixels)
	}
}

func TestSVGFilterReleasesMergeSurfaceWhenInputCannotBeResolved(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "MissingResult"}}},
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
	if err == nil {
		t.Fatal("expected unresolved feMerge input error")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after unresolved merge input", budget.usedPixels)
	}
}

func TestSVGFilterReleasesMergeSurfaceWhenThereAreNoNodes(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feMerge"}},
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
	if err == nil {
		t.Fatal("expected empty feMerge error")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after empty feMerge", budget.usedPixels)
	}
}

func TestSVGFilterReleasesEarlierSurfacesWhenLaterPrimitiveFails(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{
			{name: "feColorMatrix", attrs: map[string]string{
				"in": "SourceAlpha", "type": "saturate", "values": "0", "result": "alpha",
			}},
			{name: "feUnsupportedPrimitive"},
		},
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
		t.Fatalf("temporary budget leaked %d pixels after later primitive failed", budget.usedPixels)
	}
}
