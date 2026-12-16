package svg2image

import (
	"image"
	"testing"
)

// L267: the dependency planner receives the complete target-to-device linear
// transform. This fixture represents a rotated target nested under a
// translated parent; translation is deliberately present to document that
// filter displacement vectors use only the affine linear part.
func TestFilterInputBoundsUseComposedRotatedTargetTransform(t *testing.T) {
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"dx": "2",
		"dy": "1",
	}}
	// parent translate(20,5) composed with target rotate(90deg).
	composed := matrix{a: 0, b: 1, c: -1, d: 0, e: 20, f: 5}
	output := image.Rect(30, 40, 35, 45)
	got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, composed)
	if err != nil {
		t.Fatalf("filterPrimitiveRequiredInputBounds() error = %v", err)
	}
	if !ok {
		t.Fatal("rotated finite offset should have a bounded dependency")
	}
	// (dx,dy)=(2,1) maps to (-1,2); invert that displacement to
	// determine the source rectangle required for the requested output.
	want := image.Rect(31, 38, 36, 43)
	if got != want {
		t.Fatalf("required input bounds = %v, want %v", got, want)
	}
}

func TestFilterInputBoundsUseShearedNonUniformTargetTransform(t *testing.T) {
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{
		"stdDeviation": "1 2",
	}}
	// Non-uniform scale plus shear. The blur support is ceil(3*sigma)
	// on each user-space axis, then projected into device-space axes.
	composed := matrix{a: 2, b: 1, c: 3, d: 4, e: 7, f: -9}
	output := image.Rect(40, 50, 45, 55)
	got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, composed)
	if err != nil {
		t.Fatalf("filterPrimitiveRequiredInputBounds() error = %v", err)
	}
	if !ok {
		t.Fatal("finite sheared blur should have a bounded dependency")
	}
	want := image.Rect(16, 23, 69, 82)
	if got != want {
		t.Fatalf("required input bounds = %v, want %v", got, want)
	}
}

func TestFilterInputBoundsKeepUnsupportedPrimitiveConservative(t *testing.T) {
	primitive := &svgNode{name: "feTile", attrs: map[string]string{"in": "SourceGraphic"}}
	got, ok, err := filterPrimitiveRequiredInputBounds(primitive, image.Rect(2, 3, 8, 9), identity())
	if err != nil {
		t.Fatalf("filterPrimitiveRequiredInputBounds() error = %v", err)
	}
	if ok {
		t.Fatalf("unsupported non-local dependency was marked bounded: %v", got)
	}
}
