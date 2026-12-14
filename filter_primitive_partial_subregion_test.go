package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveDefaultBoundsMapsAxisAlignedInput(t *testing.T) {
	got, err := filterPrimitiveDefaultBounds(image.Rect(20, 30, 60, 70), matrix{a: 2, d: 4, e: 10, f: 10})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: 5, minY: 5, maxX: 25, maxY: 15, valid: true}
	if got != want { t.Fatalf("default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsMapsRotatedInputCorners(t *testing.T) {
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 0}
	got, err := filterPrimitiveDefaultBounds(image.Rect(70, 10, 90, 30), transform)
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: -30, minY: -30, maxX: -10, maxY: -10, valid: true}
	if got != want { t.Fatalf("rotated default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsMapsSkewedInputCorners(t *testing.T) {
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	got, err := filterPrimitiveDefaultBounds(image.Rect(10, 10, 30, 30), transform)
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: -20, minY: 10, maxX: 20, maxY: 30, valid: true}
	if got != want { t.Fatalf("skewed default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsRejectsNonInvertibleTransform(t *testing.T) {
	_, err := filterPrimitiveDefaultBounds(image.Rect(1, 2, 3, 4), matrix{a: 1, d: 0})
	if err == nil { t.Fatal("expected non-invertible transform error") }
}

func TestSVGFilterPrimitivePartialAttributesDefaultFromInputSubregion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x":"0", "y":"0", "width":"100", "height":"100"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits":"userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x":"50"}}
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0,0,120,120), image.Rect(0,0,120,120), image.Rect(20,30,60,70),
		target, filter, primitive, identity(), nil, 120, 120,
	)
	if err != nil { t.Fatal(err) }
	// Explicit x replaces only x. y/width/height are inherited from the
	// input region (30, 40, 40), then clipped by the filter region.
	want := image.Rect(50,30,90,70)
	if got != want { t.Fatalf("partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsUseNormalizedInputBounds(t *testing.T) {
	target := &svgNode{name:"rect", attrs:map[string]string{"x":"10","y":"20","width":"40","height":"20"}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"primitiveUnits":"objectBoundingBox"}}
	primitive := &svgNode{name:"feOffset", attrs:map[string]string{"x":"25%"}}
	// The object-box transform maps normalized coordinates into this target.
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0,0,100,100), image.Rect(0,0,100,100), image.Rect(20,25,40,35),
		target, filter, primitive, identity(), nil, 100, 100,
	)
	if err != nil { t.Fatal(err) }
	want := image.Rect(20,25,40,35)
	if got != want { t.Fatalf("objectBoundingBox partial region = %v, want %v", got, want) }
}
