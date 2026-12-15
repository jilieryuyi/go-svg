package svg2image

import (
	"image"
	"testing"
)

func TestCompositeFilterSurfacesPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		want     [4]uint8
	}{
		{operator: "over", want: [4]uint8{128, 0, 64, 192}},
		{operator: "in", want: [4]uint8{64, 0, 0, 64}},
		{operator: "out", want: [4]uint8{64, 0, 0, 64}},
		{operator: "atop", want: [4]uint8{64, 0, 64, 128}},
		{operator: "xor", want: [4]uint8{64, 0, 64, 128}},
		{operator: "lighter", want: [4]uint8{128, 0, 128, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, tc.operator, [4]float64{})
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticComponentFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{128, 0, 0, 128})
	copy(backdrop.Pix, []byte{0, 0, 128, 128})

	// k2=1 and k3=1 produce the component-wise sum A+B; alpha is
	// independently clamped to the valid channel range.
	compositeFilterSurfaces(dst, source, backdrop, "arithmetic", [4]float64{0, 1, 1, 0})
	want := [4]uint8{128, 0, 128, 255}
	got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], want[channel], got)
		}
	}
}


func TestCompositeFilterSurfacesPorterDuffUnequalAlphaMatrix(t *testing.T) {
	operators := []struct {
		name string
		fa float64
		fb float64
	}{
		{name: "over", fa: 1, fb: 1 - 64.0/255},
		{name: "in", fa: 128.0/255, fb: 0},
		{name: "out", fa: 1 - 128.0/255, fb: 0},
		{name: "atop", fa: 128.0/255, fb: 1 - 64.0/255},
		{name: "xor", fa: 1 - 128.0/255, fb: 1 - 64.0/255},
		{name: "lighter", fa: 1, fb: 1},
	}
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{51, 26, 13, 64}) // premultiplied source, alpha ~= 0.25
	copy(backdrop.Pix, []byte{26, 51, 77, 128}) // premultiplied backdrop, alpha ~= 0.5

	for _, operator := range operators {
		t.Run(operator.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			compositeFilterSurfaces(dst, source, backdrop, operator.name, [4]float64{})
			for channel := 0; channel < 4; channel++ {
				want := filterByte(operator.fa*float64(source.Pix[channel]) + operator.fb*float64(backdrop.Pix[channel]))
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d", channel, got, want)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticClampsEachChannel(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{64, 32, 16, 128})
	copy(backdrop.Pix, []byte{16, 48, 64, 128})

	cases := []struct {
		name string
		k [4]float64
	}{
		{name: "product", k: [4]float64{1, 0, 0, 0}},
		{name: "weighted", k: [4]float64{0, 0.5, 0.25, 0.1}},
		{name: "negative-clamp", k: [4]float64{0, -2, 0, 0}},
		{name: "upper-clamp", k: [4]float64{0, 0, 0, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			compositeFilterSurfaces(dst, source, backdrop, "arithmetic", tc.k)
			for channel := 0; channel < 4; channel++ {
				i1 := float64(source.Pix[channel]) / 255
				i2 := float64(backdrop.Pix[channel]) / 255
				value := tc.k[0]*i1*i2 + tc.k[1]*i1 + tc.k[2]*i2 + tc.k[3]
				want := filterByte(value * 255)
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (formula result %g)", channel, got, want, value)
				}
			}
		})
	}
}

func TestParseCompositeCoefficientSVGNumberGrammar(t *testing.T) {
	valid := []struct { raw string; want float64 }{
		{"", 0}, {"  +1.25  ", 1.25}, {"-.5", -0.5}, {"2e-2", 0.02}, {"+3E1", 30},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.raw, func(t *testing.T) {
			got, err := parseCompositeCoefficient(tc.raw)
			if err != nil { t.Fatalf("parseCompositeCoefficient(%q) error = %v", tc.raw, err) }
			if got != tc.want { t.Errorf("got %g, want %g", got, tc.want) }
		})
	}
	for _, raw := range []string{"NaN", "Inf", "0x1p2", "1e", "1,2", "1px", "1 2"} {
		t.Run("invalid/"+raw, func(t *testing.T) {
			if _, err := parseCompositeCoefficient(raw); err == nil {
				t.Errorf("parseCompositeCoefficient(%q) unexpectedly succeeded", raw)
			}
		})
	}
}
