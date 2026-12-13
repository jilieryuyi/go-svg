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
