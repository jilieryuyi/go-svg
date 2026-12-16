package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterOnTranslatedGroupUsesTargetTransformForRegion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<g transform="translate(4 2)" filter="url(#f)">
			<rect x="0" y="0" width="6" height="6" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(5, 3); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel inside translated group filter region = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{3, 3},  // before target translation
		{10, 3}, // right edge of translated filter region
		{5, 8},  // bottom edge of translated filter region
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside translated group filter region at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}

// Consolidated related SVG filter tests.
func TestSVGFilterOnTransformedUseTracksInstancePlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<rect id="shape" width="4" height="4" fill="blue"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<use href="#shape" x="3" y="2" transform="translate(2 1)" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(6, 4); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel inside transformed use Filter region = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{3, 4},  // before use x plus transform
		{10, 4}, // beyond the translated four-unit region
		{6, 9},  // below the translated four-unit region
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside transformed use Filter region at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}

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
