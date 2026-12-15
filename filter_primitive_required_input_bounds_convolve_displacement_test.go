package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterPrimitiveRequiredInputBoundsConvolveMatrix(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		attrs map[string]string
		transform matrix
		want image.Rectangle
		supported bool
	}{
		{
			name: "3 by 3 kernel with no edge extension",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "edgeMode": "none"},
			transform: identity(), want: image.Rect(18, 12, 23, 17), supported: true,
		},
		{
			name: "fractional kernel unit length and rotation",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "kernelUnitLength": "1.5 2", "edgeMode": "none"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(17, 11, 24, 18), supported: true,
		},
		{
			name: "duplicate edge mode requires global input",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "duplicate"},
			transform: identity(), supported: false,
		},
		{
			name: "wrap edge mode requires global input",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "wrap"},
			transform: identity(), supported: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feConvolveMatrix", attrs: tt.attrs}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || ok != tt.supported || (ok && got != tt.want) {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v supported=%v", got, ok, err, tt.want, tt.supported)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementMap(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	for _, scale := range []string{"4", "-4", "0.5"} {
		t.Run("scale_"+scale, func(t *testing.T) {
			primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": scale}}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, identity())
			if err != nil || !ok {
				t.Fatalf("displacement bounds unsupported: bounds=%v err=%v", got, err)
			}
			value, err := parseFilterNumber(scale, 0)
			if err != nil { t.Fatal(err) }
			radius := int(math.Ceil(math.Abs(value)/2)) + 1
			want := image.Rect(20-radius, 14-radius, 21+radius, 15+radius)
			if got != want {
				t.Fatalf("required bounds = %v; want %v", got, want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementRejectsInvalidScale(t *testing.T) {
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "NaN"}}
	_, ok, err := filterPrimitiveRequiredInputBounds(primitive, image.Rect(0, 0, 2, 2), identity())
	if err == nil || ok {
		t.Fatalf("invalid displacement scale should fail analysis, supported=%v err=%v", ok, err)
	}
}

func TestSVGFilterPrimitiveSecondaryInputBoundsDisplacementMap(t *testing.T) {
	output := image.Rect(20, 14, 28, 19)
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "8"}}
	got, ok, err := filterPrimitiveSecondaryInputBounds(primitive, output)
	if err != nil || !ok || got != output {
		t.Fatalf("secondary displacement input bounds = %v, supported=%v, err=%v; want %v", got, ok, err, output)
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementUsesScaleNotOutputSize(t *testing.T) {
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "20"}}
	output := image.Rect(4, 4, 5, 5)
	got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, identity())
	want := image.Rect(-7, -7, 16, 16)
	if err != nil || !ok || got != want {
		t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, want)
	}
}
