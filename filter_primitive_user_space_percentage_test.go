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
