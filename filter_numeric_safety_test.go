package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterRegionRejectsTransformCompositionOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "10", "height": "10",
			"transform": "scale(2)",
		},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"filterUnits": "userSpaceOnUse"}}
	_, err := svgFilterRegion(image.Rect(0, 0, 100, 100), target, filter,
		matrix{a: math.MaxFloat64, d: 1}, nil)
	if err == nil {
		t.Fatal("svgFilterRegion accepted an overflowing transform composition")
	}
}

func TestSVGFilterPrimitiveRegionRejectsTransformCompositionOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "10", "height": "10",
			"transform": "scale(2)",
		},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100),
		target, filter, primitive, matrix{a: math.MaxFloat64, d: 1}, nil)
	if err == nil {
		t.Fatal("svgFilterPrimitiveRegion accepted an overflowing transform composition")
	}
}

func TestSVGFilterRegionRejectsOverflowedCornerCoordinates(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "1e308", "y": "0", "width": "1e308", "height": "1",
	}}
	if _, err := svgFilterRegion(image.Rect(0, 0, 100, 100), target, filter, identity(), nil); err == nil {
		t.Fatal("svgFilterRegion accepted overflowing x + width")
	}
}

func TestSVGFilterPrimitiveRegionRejectsOverflowedCornerCoordinates(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": "1e308", "y": "0", "width": "1e308", "height": "1",
	}}
	if _, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100),
		target, filter, primitive, identity(), nil); err == nil {
		t.Fatal("svgFilterPrimitiveRegion accepted overflowing x + width")
	}
}


func TestSVGFilterPrimitiveRegionTreatsWhitespaceAttributesAsUnspecified(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": " ", "y": "\t", "width": "\n", "height": " ",
	}}
	filterRegion := image.Rect(20, 30, 40, 50)
	got, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), filterRegion,
		target, filter, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != filterRegion {
		t.Fatalf("whitespace-only primitive region = %v, want unchanged filter region %v", got, filterRegion)
	}
}


func TestSVGFilterPrimitiveRegionClipsDefaultRegionToViewport(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	filterRegion := image.Rect(-1<<30, -1<<30, 1<<30, 1<<30)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": " ", "y": "\t", "width": "\n", "height": " ",
	}}
	got, err := svgFilterPrimitiveRegion(viewport, filterRegion, target, filter, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != viewport {
		t.Fatalf("default primitive region = %v, want viewport-clipped region %v", got, viewport)
	}
}

func TestSVGFilterPrimitiveRegionReturnsEmptyForDisjointFilterRegion(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	filterRegion := image.Rect(200, 200, 300, 300)
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{}}
	got, err := svgFilterPrimitiveRegion(viewport, filterRegion, nil, nil, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Empty() {
		t.Fatalf("disjoint filter region = %v, want empty", got)
	}
}


func TestSVGFilterPrimitiveRegionRejectsNilNodes(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{}}
	tests := []struct {
		name string
		target, filter, primitive *svgNode
	}{
		{name: "target", target: nil, filter: filter, primitive: primitive},
		{name: "filter", target: target, filter: nil, primitive: primitive},
		{name: "primitive", target: target, filter: filter, primitive: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svgFilterPrimitiveRegion(viewport, viewport, tt.target, tt.filter, tt.primitive, identity(), nil); err == nil {
				t.Fatalf("nil %s node was accepted", tt.name)
			}
		})
	}
}
