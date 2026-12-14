package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterPartialPrimitiveDefaultsMapThroughRotation(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0"}}
	rotation := matrix{a: 0, b: 1, c: -1, d: 0}
	got, err := svgFilterPrimitiveRegion(image.Rect(-100, -100, 100, 100), image.Rect(-100, -100, 100, 100), image.Rect(-30, 10, -10, 30), target, filter, primitive, rotation, nil, 100, 100)
	if err != nil { t.Fatal(err) }
	want := image.Rect(-30, 0, -10, 20)
	if got != want { t.Fatalf("rotated partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterPartialPrimitiveDefaultsMapThroughSkew(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0"}}
	skew := matrix{a: 1, b: 0, c: 1, d: 1}
	got, err := svgFilterPrimitiveRegion(image.Rect(-100, -100, 100, 100), image.Rect(-100, -100, 100, 100), image.Rect(20, 10, 60, 30), target, filter, primitive, skew, nil, 100, 100)
	if err != nil { t.Fatal(err) }
	want := image.Rect(10, 10, 50, 30)
	if got != want { t.Fatalf("skewed partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterObjectBoundingBoxPartialDefaultsMapThroughNonUniformTargetTransform(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "40", "height": "20"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "50%"}}
	nonUniformScale := matrix{a: 2, d: 3}
	got, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 120, 140), image.Rect(0, 0, 120, 140), image.Rect(40, 75, 80, 105), target, filter, primitive, nonUniformScale, nil, 120, 140)
	if err != nil { t.Fatal(err) }
	want := image.Rect(60, 75, 100, 105)
	if got != want { t.Fatalf("objectBoundingBox partial primitive region = %v, want %v", got, want) }
}
