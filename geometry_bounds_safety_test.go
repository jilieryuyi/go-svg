package svg2image

import (
	"math"
	"testing"
)

func TestAddBoundsCheckedRejectsTransformedCoordinateOverflow(t *testing.T) {
	var bounds floatBounds
	source := floatBounds{minX: math.MaxFloat64, maxX: math.MaxFloat64, minY: 0, maxY: 1, valid: true}
	err := bounds.addBoundsChecked(source, matrix{a: 2, d: 1})
	if err == nil {
		t.Fatal("addBoundsChecked accepted overflowing transformed coordinates")
	}
}

func TestNodeGeometryBoundsRejectsUseTransformOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "8e307", "y": "0", "width": "1e307", "height": "1",
			"transform": "scale(2)",
		},
	}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#target"}}
	if _, err := nodeGeometryBounds(use, map[string]*svgNode{"target": target}, make(map[string]bool)); err == nil {
		t.Fatal("nodeGeometryBounds accepted overflowing use geometry")
	}
}

func TestNodeGeometryBoundsRejectsGroupTransformOverflow(t *testing.T) {
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "1e308", "y": "0", "width": "1", "height": "1",
			"transform": "scale(2)",
		},
	}
	group := &svgNode{name: "g", children: []*svgNode{child}}
	if _, err := nodeGeometryBounds(group, nil, make(map[string]bool)); err == nil {
		t.Fatal("nodeGeometryBounds accepted overflowing group geometry")
	}
}
