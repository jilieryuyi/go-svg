package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterUserSpacePercentagesUseViewportExtentsWithoutOrigin(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "1", "y": "1", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "50%", "y": "25%", "width": "20", "height": "20",
		},
	}

	// A non-zero viewBox minimum is represented by the viewport
	// transform. The percentage result itself must not add that minimum.
	viewBoxTransform := matrix{a: 1, d: 1, e: -10, f: -20}
	got, err := svgFilterRegion(
		image.Rect(0, 0, 100, 80), target, filter, viewBoxTransform,
		nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterRegion() failed: %v", err)
	}
	want := image.Rect(40, 0, 60, 20)
	if got != want {
		t.Fatalf("filter region = %v, want %v", got, want)
	}
}

func TestSVGFilterUserSpaceDefaultRegionUsesViewportExtents(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "10", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse"},
	}

	got, err := svgFilterRegion(
		image.Rect(0, 0, 100, 80), target, filter, identity(),
		nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterRegion() failed: %v", err)
	}
	// The default region is (-10%,-10%,120%,120%) in the user-space
	// viewport coordinate system, so it covers the full 100x80 viewport.
	want := image.Rect(0, 0, 100, 80)
	if got != want {
		t.Fatalf("default filter region = %v, want %v", got, want)
	}
}

func TestSVGFilterObjectBoundingBoxPercentagesRemainTargetRelative(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "20", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "objectBoundingBox",
			"x": "10%", "y": "20%", "width": "80%", "height": "60%",
		},
	}

	got, err := svgFilterRegion(
		image.Rect(0, 0, 100, 80), target, filter, identity(),
		nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterRegion() failed: %v", err)
	}
	want := image.Rect(12, 22, 28, 28)
	if got != want {
		t.Fatalf("objectBoundingBox filter region = %v, want %v", got, want)
	}
}
