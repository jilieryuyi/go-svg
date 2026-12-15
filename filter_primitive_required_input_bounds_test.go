package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterPrimitiveRequiredInputBoundsOffset(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		transform matrix
		want image.Rectangle
	}{
		{name: "positive offset", transform: identity(), want: image.Rect(19, 14, 20, 15)},
		{name: "negative offset", transform: identity(), want: image.Rect(21, 14, 22, 15)},
		{name: "fractional offset rounds outward", transform: identity(), want: image.Rect(19, 14, 21, 15)},
		{name: "rotated vector", transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(20, 13, 21, 14)},
	}
	values := []string{"1", "-1", "0.5", "1"}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feOffset", attrs: map[string]string{"dx": values[i], "dy": "0"}}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsBlurAndMorphology(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "gaussian blur uses three sigma kernel support",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "1 2"}},
			want: image.Rect(17, 8, 24, 21),
		},
		{
			name: "fractional morphology radius rounds upward",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"radius": "1.1 2.1", "operator": "dilate"}},
			want: image.Rect(18, 11, 23, 18),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := filterPrimitiveRequiredInputBounds(tt.primitive, output, identity())
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsRejectsUnanalyzedDependencies(t *testing.T) {
	for _, name := range []string{"feDisplacementMap", "feConvolveMatrix", "feMerge", "feTile", "feImage", "feTurbulence"} {
		t.Run(name, func(t *testing.T) {
			got, ok, err := filterPrimitiveRequiredInputBounds(&svgNode{name: name, attrs: map[string]string{}}, image.Rect(0, 0, 4, 4), identity())
			if err != nil || ok || !got.Empty() {
				t.Fatalf("unsupported primitive bounds = %v, supported=%v, err=%v; want unsupported without error", got, ok, err)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsRejectsInvalidGeometry(t *testing.T) {
	_, ok, err := filterPrimitiveRequiredInputBounds(&svgNode{name: "feOffset", attrs: map[string]string{"dx": "NaN"}}, image.Rect(0, 0, 1, 1), identity())
	if err == nil || ok {
		t.Fatalf("invalid offset should fail analysis, supported=%v err=%v", ok, err)
	}
}
