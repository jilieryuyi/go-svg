package svg2image

import (
	"image"
	"testing"
)

// Out-of-range objectBoundingBox primitive coordinates must be transformed
// together with the target element. The matrix cases use exact quarter-turn
// and skew coefficients so the expected outward-rounded bounds are stable.
func TestSVGFilterPrimitiveObjectBoundingBoxOutOfRangeUnderTargetTransforms(t *testing.T) {
	tests := []struct {
		name      string
		transform string
		want      image.Rectangle
	}{
		{
			name:      "quarter turn",
			transform: "matrix(0 1 -1 0 100 0)",
			want:      image.Rect(50, 0, 90, 60),
		},
		{
			name:      "skew",
			transform: "matrix(1 0 0.5 1 0 0)",
			want:      image.Rect(5, 10, 85, 50),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := &svgNode{
				name: "rect",
				attrs: map[string]string{
					"x": "10", "y": "20", "width": "40", "height": "20",
					"transform": tt.transform,
				},
			}
			filter := &svgNode{
				name:  "filter",
				attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
			}
			primitive := &svgNode{
				name: "feImage",
				attrs: map[string]string{
					"x": "-25%", "y": "-50%", "width": "150%", "height": "200%",
				},
			}
			viewport := image.Rect(0, 0, 120, 100)
			got, err := svgFilterPrimitiveRegion(
				viewport, viewport, viewport,
				target, filter, primitive, identity(), nil, 120, 100,
			)
			if err != nil {
				t.Fatalf("svgFilterPrimitiveRegion() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("primitive region = %v, want %v", got, tt.want)
			}
		})
	}
}


// When only x is explicit, y/width/height inherit the input subregion after
// mapping its device-space corners back through the target and object-box
// transforms. The inherited rectangle may extend beyond the target box.
func TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsUnderRotation(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "10", "y": "20", "width": "40", "height": "20",
			"transform": "matrix(0 1 -1 0 100 0)",
		},
	}
	filter := &svgNode{
		name:  "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name:  "feOffset",
		attrs: map[string]string{"x": "25%"},
	}
	viewport := image.Rect(0, 0, 120, 100)
	// This device-space input region inverse-maps to normalized object-box
	// bounds [0,0.5] x [0.5,2.5], extending beyond the target's bottom edge.
	inputRegion := image.Rect(30, 10, 70, 30)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, inputRegion,
		target, filter, primitive, identity(), nil, 120, 100,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() error = %v", err)
	}
	want := image.Rect(30, 20, 70, 40)
	if got != want {
		t.Fatalf("partial primitive region = %v, want %v", got, want)
	}
}
