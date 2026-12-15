package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterPrimitiveUserSpacePercentagesUseViewportExtentsWithoutTargetOrigin(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "1", "y": "1", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"x": "50%", "y": "25%", "width": "20%", "height": "25%",
		},
	}

	// A non-zero viewBox minimum is represented by the current transform.
	// Percentage-derived coordinates must not add the target's (1,1) bounds.
	viewBoxTransform := matrix{a: 1, d: 1, e: -10, f: -20}
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 80), image.Rect(0, 0, 100, 80),
		image.Rect(0, 0, 100, 80), target, filter, primitive, viewBoxTransform, nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(40, 0, 60, 20)
	if got != want {
		t.Fatalf("primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxPercentagesRemainTargetRelative(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "20", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"x": "10%", "y": "20%", "width": "80%", "height": "60%",
		},
	}

	got, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 80), image.Rect(0, 0, 100, 80),
		image.Rect(0, 0, 100, 80), target, filter, primitive, identity(), nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(12, 22, 28, 28)
	if got != want {
		t.Fatalf("objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceNegativeFractionalSubregionClipsToFilterRegion(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "-1.25", "y": "2.5", "width": "4.5", "height": "3.25",
		},
	}

	got, err := svgFilterPrimitiveRegion(
		image.Rect(-20, -20, 100, 80),
		image.Rect(0, 0, 50, 50),
		image.Rect(0, 0, 100, 80),
		target, filter, primitive, identity(), nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// The fractional bounds are rounded outward, then clipped to the
	// filter region. The negative fractional x edge therefore clips to 0.
	want := image.Rect(0, 2, 4, 6)
	if got != want {
		t.Fatalf("negative fractional primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceNegativeOffsetPreservesNegativeViewportCoordinates(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{"x": "-8", "y": "-6", "width": "12", "height": "10"},
	}
	viewport := image.Rect(-20, -20, 20, 20)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, image.Rect(-10, -10, 10, 10),
		target, filter, primitive, identity(), nil, 40, 40,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(-8, -6, 4, 4)
	if got != want {
		t.Fatalf("negative-coordinate primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceFractionalPercentagesRoundOutward(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "3", "y": "4", "width": "12", "height": "9"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "12.5%", "y": "7.5%", "width": "33.3%", "height": "25.5%",
		},
	}
	viewport := image.Rect(0, 0, 101, 83)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, identity(), nil, 101, 83,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// 12.5%*101=12.625, 7.5%*83=6.225,
	// 33.3%*101=33.633, and 25.5%*83=21.165.
	// The floating rectangle is rounded outward to integer pixel bounds.
	want := image.Rect(12, 6, 47, 28)
	if got != want {
		t.Fatalf("fractional percentage primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxUsesNonUniformScaleAndSkew(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "25%", "y": "20%", "width": "50%", "height": "40%",
		},
	}
	// Apply a non-uniform scale combined with x/y skew and translation.
	// The objectBoundingBox mapping is composed before this device transform.
	transform := matrix{a: 2, b: 0.5, c: 0.75, d: 3, e: 4, f: -2}
	viewport := image.Rect(0, 0, 200, 200)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, transform, nil, 200, 200,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// Object-relative region: (17.5,23) through (32.5,29).
	// Transforming all four corners yields device bounds [56.25,90.75] x
	// [75.75,101.25], which must be rounded outward.
	want := image.Rect(56, 75, 91, 102)
	if got != want {
		t.Fatalf("transformed objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxUsesRotation(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "25%", "y": "20%", "width": "50%", "height": "40%",
		},
	}
	// A quarter-turn rotation around the device origin, followed by x translation.
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 0}
	viewport := image.Rect(0, 0, 200, 200)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, transform, nil, 200, 200,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// The object-relative rectangle is (17.5,23)-(32.5,29).
	// After rotation, its bounds are x=[71,77], y=[17.5,32.5].
	want := image.Rect(71, 17, 77, 33)
	if got != want {
		t.Fatalf("rotated objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

