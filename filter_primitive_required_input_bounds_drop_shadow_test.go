package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterPrimitiveRequiredInputBoundsDropShadow(t *testing.T) {
	output := image.Rect(10, 10, 11, 11)
	tests := []struct {
		name string
		attrs map[string]string
		transform matrix
		want image.Rectangle
	}{
		{
			name: "default offset and isotropic blur",
			attrs: map[string]string{"stdDeviation": "1"},
			transform: identity(),
			want: image.Rect(5, 5, 12, 12),
		},
		{
			name: "negative offset without blur",
			attrs: map[string]string{"dx": "-4", "dy": "1", "stdDeviation": "0"},
			transform: identity(),
			want: image.Rect(10, 9, 15, 11),
		},
		{
			name: "rotated offset and anisotropic blur",
			attrs: map[string]string{"dx": "2", "dy": "0", "stdDeviation": "1 0"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0},
			want: image.Rect(10, 5, 11, 12),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feDropShadow", attrs: tt.attrs}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDropShadowRejectsInvalidGeometry(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"dx": "NaN"},
		{"dy": "Inf"},
		{"stdDeviation": "-1"},
		{"stdDeviation": "65"},
	} {
		primitive := &svgNode{name: "feDropShadow", attrs: attrs}
		_, ok, err := filterPrimitiveRequiredInputBounds(primitive, image.Rect(0, 0, 2, 2), identity())
		if err == nil || ok {
			t.Fatalf("invalid drop shadow geometry should fail analysis: attrs=%v supported=%v err=%v", attrs, ok, err)
		}
	}
}
