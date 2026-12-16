package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_arithmetic_color_space_matrix_chain_test.go
func TestSVGCompositeArithmeticNamedResultChainAcrossFilterColorSpaces(t *testing.T) {
	render := func(interpolation string, omit bool) []byte {
		colorSpace := interpolation
		if omit {
			colorSpace = ""
		}
		filterAttr := ""
		if colorSpace != "" {
			filterAttr = ` color-interpolation-filters="` + colorSpace + `"`
		}
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="5" primitiveUnits="userSpaceOnUse"` + filterAttr + `>
					<feFlood flood-color="red" flood-opacity="0.5" x="2" y="2" width="1" height="1" result="red"/>
					<feFlood flood-color="blue" flood-opacity="0.5" x="2" y="2" width="1" height="1" result="blue"/>
					<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="transparent-red"/>
					<feColorMatrix in="transparent-red" type="matrix" values="
						1 0 0 0 0
						0 1 0 0 0
						0 0 1 0 0
						0 0 0 1 0" result="matrix-pass"/>
					<feComposite in="matrix-pass" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
				</filter>
			</defs>
			<rect width="5" height="5" fill="white" filter="url(#f)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 5, Height: 5})
		if err != nil {
			t.Fatalf("Render(%q, omit=%t): %v", interpolation, omit, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	srgb := render("sRGB", false)
	linear := render("linearRGB", false)
	defaultSpace := render("", true)
	if !bytes.Equal(linear, defaultSpace) {
		t.Fatal("omitted color-interpolation-filters must match the SVG default linearRGB")
	}

	pixel := func(pix []byte, x, y int) [4]byte {
		i := (y*5 + x) * 4
		return [4]byte{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	for _, tc := range []struct {
		name string
		pix  []byte
	}{
		{name: "sRGB", pix: srgb},
		{name: "linearRGB", pix: linear},
	} {
		got := pixel(tc.pix, 2, 2)
		if got[3] == 0 || got[0] <= got[1] || got[0] <= got[2] {
			t.Errorf("%s arithmetic -> named result -> identity matrix -> arithmetic pixel = %v, want visible red-dominant output", tc.name, got)
		}
		for y := 0; y < 5; y++ {
			for x := 0; x < 5; x++ {
				if x == 2 && y == 2 {
					continue
				}
				if outside := pixel(tc.pix, x, y); outside[3] != 0 {
					t.Errorf("%s pixel outside the explicit primitive region at (%d,%d) = %v, want transparent", tc.name, x, y, outside)
				}
			}
		}
	}
	if bytes.Equal(srgb, linear) {
		t.Fatal("sRGB and linearRGB arithmetic chains unexpectedly produced identical rasters")
	}
}

// Source: filter_composite_arithmetic_disjoint_input_bounds_render_test.go
func TestSVGCompositeArithmeticNamedInputsWithDisjointBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="0" width="1" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1" x="0" y="0" width="5" height="2"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			switch x {
			case 0:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left-only arithmetic input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 4:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right-only arithmetic input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel between disjoint arithmetic inputs at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_arithmetic_fractional_subregion_render_test.go
func TestSVGCompositeArithmeticConstantHonorsFractionalPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="arithmetic-fractional" filterUnits="userSpaceOnUse"
				x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
				<feFlood flood-color="blue" x="4" y="2" width="1" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic"
					k4="0.25" x="1.25" y="0.25" width="2.5" height="1.5"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#arithmetic-fractional)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			// The constant k4 term is independent of either input's
			// disjoint bounds, but remains clipped by the primitive subregion.
			inside := x >= 1 && x < 4 && y >= 0 && y < 2
			if inside {
				for channel, value := range []uint8{got.R, got.G, got.B, got.A} {
					if value < 62 || value > 66 {
						t.Errorf("fractional arithmetic constant channel %d at (%d,%d) = %d, want approximately 64", channel, x, y, value)
					}
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside fractional arithmetic subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_arithmetic_linear_matrix_chain_render_test.go
func TestSVGCompositeArithmeticTransparentRGBSurvivesLinearColorMatrixChain(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="red"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="blue"/>
				<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="zero-alpha"/>
				<feColorMatrix in="zero-alpha" type="matrix" values="
					1 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0" result="identity-linear"/>
				<feComposite in="identity-linear" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
			</filter>
		</defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.A == 0 {
		t.Fatalf("pixel after transparent arithmetic -> linearRGB identity matrix -> arithmetic chain = %#v, want visible output", got)
	}
	if got.R <= got.G || got.R <= got.B {
		t.Errorf("pixel after linearRGB identity matrix chain = %#v, want red contribution to remain dominant", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 1 && y == 1 { continue }
			if outside := img.RGBAAt(x, y); outside.A != 0 {
				t.Errorf("pixel outside primitive region at (%d,%d) = %#v, want transparent", x, y, outside)
			}
		}
	}
}

// Source: filter_composite_arithmetic_matrix_test.go
func TestCompositeFilterSurfacesArithmeticCoefficientMatrix(t *testing.T) {
	tests := []struct {
		name string
		k    [4]float64
		want [4]uint8
	}{
		{name: "k1 product", k: [4]float64{1, 0, 0, 0}, want: [4]uint8{0, 0, 0, 64}},
		{name: "k2 source", k: [4]float64{0, 1, 0, 0}, want: [4]uint8{128, 0, 0, 128}},
		{name: "k3 backdrop", k: [4]float64{0, 0, 1, 0}, want: [4]uint8{0, 0, 128, 128}},
		{name: "k4 constant", k: [4]float64{0, 0, 0, 0.25}, want: [4]uint8{64, 64, 64, 64}},
		{name: "negative result clamps to zero", k: [4]float64{0, 0, 0, -0.5}, want: [4]uint8{}},
		{name: "result above one clamps to one", k: [4]float64{0, 0, 0, 1.5}, want: [4]uint8{255, 255, 255, 255}},
		{name: "all coefficients combined", k: [4]float64{1, -0.5, 0.25, 0.1}, want: [4]uint8{0, 26, 58, 58}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, "arithmetic", tc.k)
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

// Source: filter_composite_arithmetic_overlap_and_constant_render_test.go
func TestSVGCompositeArithmeticPartiallyOverlappingInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="3" height="1" result="left"/>
				<feFlood flood-color="blue" x="2" y="0" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1"/>
			</filter>
		</defs>
		<rect width="4" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 4, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }

	assertNear := func(x int, want [4]uint8) {
		t.Helper()
		got := img.RGBAAt(x, 0)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for c := range want {
			delta := int(values[c]) - int(want[c])
			if delta < -2 || delta > 2 {
				t.Errorf("pixel x=%d = %v, want approximately %v", x, values, want)
				break
			}
		}
	}
	assertNear(0, [4]uint8{255, 0, 0, 255})
	assertNear(1, [4]uint8{255, 0, 0, 255})
	assertNear(2, [4]uint8{255, 0, 255, 255})
	assertNear(3, [4]uint8{0, 0, 255, 255})
}

func TestSVGCompositeArithmeticK4ConstantAcrossPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="0" width="1" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k4="0.25" x="1" y="0" width="3" height="2"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x <= 3 {
				if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 62 || got.B > 66 || got.A < 62 || got.A > 66 {
					t.Errorf("k4 constant pixel (%d,%d) = %#v, want approximately rgba(64,64,64,64)", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_arithmetic_zero_alpha_chain_render_test.go
func TestSVGCompositeArithmeticZeroAlphaNamedResultChain(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="arithmetic-zero-alpha-chain" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="red"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="blue"/>
				<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="zero-alpha-difference"/>
				<feComposite in="zero-alpha-difference" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
			</filter>
		</defs>
		<rect width="3" height="3" fill="white" filter="url(#arithmetic-zero-alpha-chain)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := img.RGBAAt(1, 1)
	if got.A == 0 {
		t.Fatalf("chained arithmetic result = %#v, want visible nonzero-alpha output", got)
	}
	if got.R <= got.G || got.R <= got.B {
		t.Errorf("chained arithmetic result = %#v, want preserved red contribution to exceed green and blue", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 1 && y == 1 {
				continue
			}
			if outside := img.RGBAAt(x, y); outside.A != 0 {
				t.Errorf("pixel outside named-result region at (%d,%d) = %#v, want transparent", x, y, outside)
			}
		}
	}
}

// Source: filter_composite_blend_chained_named_subregions_render_test.go
func TestSVGFilterCompositeThenBlendPreservesChainedNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="1">
		<defs>
			<filter id="composite-blend-chain" filterUnits="userSpaceOnUse"
				x="0" y="0" width="7" height="1" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="0" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="5" y="0" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over" result="combined"/>
				<feBlend in="combined" in2="right" mode="screen"/>
			</filter>
		</defs>
		<rect width="7" height="1" fill="white" filter="url(#composite-blend-chain)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for x := 0; x < 7; x++ {
		got := img.RGBAAt(x, 0)
		switch {
		case x < 2:
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left chained input at x=%d = %#v, want opaque red", x, got)
			}
		case x >= 5:
			if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
				t.Errorf("right chained input at x=%d = %#v, want opaque blue", x, got)
			}
		default:
			if got.A != 0 {
				t.Errorf("gap between named input subregions at x=%d = %#v, want transparent", x, got)
			}
		}
	}
}

// Source: filter_composite_coefficient_parser_test.go
func TestParseCompositeCoefficientSVGNumberGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{name: "omitted defaults to zero", raw: "", want: 0},
		{name: "integer", raw: "2", want: 2},
		{name: "signed decimal with exponent", raw: " -1.25e+2 ", want: -125},
		{name: "leading decimal point", raw: ".5", want: 0.5},
		{name: "trailing decimal point", raw: "1.", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseCompositeCoefficient(tc.raw)
			if err != nil {
				t.Fatalf("parseCompositeCoefficient(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseCompositeCoefficientRejectsNonSVGNumbers(t *testing.T) {
	for _, raw := range []string{
		"0x1p2", "NaN", "Inf", "-Inf", "1e", "1px", "1 2", "１２",
	} {
		t.Run(raw, func(t *testing.T) {
			if got, err := parseCompositeCoefficient(raw); err == nil {
				t.Errorf("parseCompositeCoefficient(%q) = %v, want error", raw, got)
			}
		})
	}
}

// Source: filter_composite_color_interpolation_render_test.go
func TestSVGCompositeArithmeticHonorsFilterColorInterpolation(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		want uint8
	}{
		{name: "explicit-sRGB", colorSpace: "sRGB", want: 64},
		{name: "explicit-linearRGB", colorSpace: "linearRGB", want: 92},
		{name: "default-linearRGB", colorSpace: "", want: 92},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			colorInterpolation := ""
			if tc.colorSpace != "" {
				colorInterpolation = ` color-interpolation-filters="` + tc.colorSpace + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" primitiveUnits="userSpaceOnUse"` + colorInterpolation + `>
						<feFlood flood-color="#808080" result="gray"/>
						<feFlood flood-color="black" result="black"/>
						<feComposite in="gray" in2="black" operator="arithmetic" k2="0.5" k3="0.5"/>
					</filter>
				</defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(0, 0)
			if got.A < 250 {
				t.Fatalf("pixel alpha = %d, want opaque arithmetic output", got.A)
			}
			for channel, value := range []uint8{got.R, got.G, got.B} {
				delta := int(value) - int(tc.want)
				if delta < -2 || delta > 2 {
					t.Errorf("channel %d = %d, want approximately %d for %s", channel, value, tc.want, tc.name)
				}
			}
		})
	}
}

// Source: filter_composite_default_input_region_render_test.go
func TestSVGCompositeDefaultSubregionUnionsNamedInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="composite-default-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#composite-default-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("second composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside composite input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_default_inputs_render_test.go
func TestSVGCompositeDefaultInputsUseSourceGraphicAndPreviousResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs>
			<filter id="composite-default-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="previous"/>
				<feComposite operator="in"/>
			</filter>
		</defs>
		<rect width="4" height="3" fill="red" filter="url(#composite-default-inputs)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("default-input intersection at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside default-input intersection at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_default_test.go
func TestSVGFilterCompositeDefaultOperatorMatchesOver(t *testing.T) {
	render := func(operator string) []byte {
		t.Helper()
		operatorAttribute := ""
		if operator != "" {
			operatorAttribute = ` operator="` + operator + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop"` + operatorAttribute + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(operator=%q): %v", operator, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("over")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite operator must render identically to operator=\"over\"")
	}
}

func TestSVGFilterCompositeArithmeticDefaultsCoefficientsToZero(t *testing.T) {
	render := func(coefficients string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop" operator="arithmetic" ` + coefficients + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(coefficients=%q): %v", coefficients, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render(`k1="0" k2="0" k3="0" k4="0"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted arithmetic coefficients must default to zero")
	}
}

func TestSVGFilterCompositeDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feComposite in must default to SourceGraphic")
	}
}

func TestSVGFilterCompositeRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feComposite operator="over"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feComposite without required in2 must be rejected")
	}
}

func TestSVGFilterCompositeDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("backdrop")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite in after a primitive must default to its previous result")
	}
}

func TestSVGFilterCompositeArithmeticAcceptsLargeFiniteCoefficients(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k4="20"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("finite arithmetic coefficient outside an arbitrary implementation range must be accepted: %v", err)
	}
}

func TestSVGFilterCompositeArithmeticRejectsNonFiniteCoefficients(t *testing.T) {
	for _, coefficient := range []string{"NaN", "Inf", "-Inf"} {
		t.Run(coefficient, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f">
					<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k1="` + coefficient + `"/>
				</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			if _, err := Render(source, opts); err == nil {
				t.Fatalf("non-finite arithmetic coefficient %q must be rejected", coefficient)
			}
		})
	}
}

func TestSVGFilterCompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
			<feComposite in="SourceGraphic" in2="backdrop" operator="lighter"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG2 feComposite operator=lighter must be accepted: %v", err)
	}
}

// Source: filter_composite_disjoint_alpha_render_test.go
func TestSVGCompositePorterDuffPartiallyTransparentDisjointInputs(t *testing.T) {
	tests := []struct {
		operator       string
		sourceVisible  bool
		backdropVisible bool
	}{
		{operator: "over", sourceVisible: true, backdropVisible: true},
		{operator: "in"},
		{operator: "out", sourceVisible: true},
		{operator: "atop", backdropVisible: true},
		{operator: "xor", sourceVisible: true, backdropVisible: true},
		{operator: "lighter", sourceVisible: true, backdropVisible: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="2" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="6" y="1" width="2" height="2" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					switch {
					case y >= 1 && y < 3 && x >= 1 && x < 3:
						if tc.sourceVisible {
							if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
								t.Errorf("source-only pixel at (%d,%d) = %#v, want half-alpha red", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("source-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					case y >= 1 && y < 3 && x >= 6 && x < 8:
						if tc.backdropVisible {
							if got.B < 60 || got.B > 68 || got.R > 3 || got.G > 3 || got.A < 60 || got.A > 68 {
								t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want quarter-alpha blue", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_disjoint_porter_duff_render_test.go
func TestSVGCompositePorterDuffOperatorsOnDisjointInputRegions(t *testing.T) {
	tests := []struct {
		operator string
		left     bool
		right    bool
	}{
		{operator: "over", left: true, right: true},
		{operator: "in"},
		{operator: "out", left: true},
		{operator: "atop", right: true},
		{operator: "xor", left: true, right: true},
		{operator: "lighter", left: true, right: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
						<feComposite in="left" in2="right" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					switch {
					case y == 1 || y == 2:
						if x >= 1 && x < 3 {
							if tc.left {
								if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
									t.Errorf("left output at (%d,%d) = %#v, want opaque red", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("left output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if x >= 6 && x < 8 {
							if tc.right {
								if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
									t.Errorf("right output at (%d,%d) = %#v, want opaque blue", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("right output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_filter_region_clip_render_test.go
func TestSVGCompositeInputUnionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="composite-filter-clip" filterUnits="userSpaceOnUse" x="1" y="0" width="2" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="2" y="1" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#composite-filter-clip)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left clipped pixel = %#v, want opaque red", got)
				}
			case y == 1 && x == 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("right clipped pixel = %#v, want opaque blue", got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside filter region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_first_primitive_defaults_render_test.go
func TestSVGCompositeFirstPrimitiveDefaultsBothInputsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs>
			<filter id="first-composite-defaults" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feComposite operator="in"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="2" height="1" fill="red" filter="url(#first-composite-defaults)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first primitive default intersection at (%d,%d) = %#v, want opaque red SourceGraphic", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside SourceGraphic at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_input_region_render_test.go
func TestSVGCompositeArithmeticUnionsDisjointInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="composite-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feComposite in2="left" operator="arithmetic" k2="1" k3="1"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#composite-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("current composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside composite input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_input_region_test.go
func TestFilterPrimitiveInputRegionCompositeUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	sourceRegion := image.Rect(5, 10, 20, 30)
	backdropRegion := image.Rect(60, 65, 80, 90)
	named := map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	}
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{
			"in":   "sourceResult",
			"in2":  "backdropResult",
		},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(0, 0, 1, 1), filterRegion, named)
	want := sourceRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeDefaultInputUnionsCurrentAndIn2(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 15, 25, 35)
	backdropRegion := image.Rect(65, 70, 85, 95)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"backdropResult": backdropRegion,
	})
	want := currentRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeClipsUnionToFilterRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 50, 50)
	sourceRegion := image.Rect(10, 10, 70, 70)
	backdropRegion := image.Rect(40, 40, 80, 80)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "sourceResult", "in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rectangle{}, filterRegion, map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	})
	want := sourceRegion.Union(backdropRegion).Intersect(filterRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want clipped union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositePreservesEmptyNamedInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 10, 30, 30)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "emptyResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"emptyResult": {},
	})
	if !got.Empty() {
		t.Fatalf("composite input region = %v, want empty named-result region", got)
	}
}

// Source: filter_composite_named_input_union_subregion_render_test.go
// A two-input primitive with no explicit subregion inherits the union of
// both named input subregions, not merely the current (second) input region.
func TestSVGFilterCompositeDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#two-input-union)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left input pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside union of input subregions (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_omitted_in2_previous_result_render_test.go
func TestSVGCompositeOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs><filter id="omitted-in2" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
			<feComposite in="SourceGraphic" operator="in"/>
		</filter></defs>
		<rect width="4" height="3" fill="red" filter="url(#omitted-in2)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic clipped by previous blue result", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside previous-result region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_omitted_inputs_arithmetic_lighter_render_test.go
func TestSVGCompositeOmittedInputsArithmeticAndLighter(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		coeffs    string
		inside    [4]uint8
		outside   [4]uint8
	}{
		{
			name: "arithmetic-uses-default-source-and-previous-result",
			operator: "arithmetic",
			coeffs: ` k3="1"`,
			inside: [4]uint8{0, 0, 255, 255},
			outside: [4]uint8{},
		},
		{
			name: "lighter-adds-default-source-and-previous-result",
			operator: "lighter",
			inside: [4]uint8{255, 0, 255, 255},
			outside: [4]uint8{255, 0, 0, 255},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="default-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"` + tc.coeffs + `/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#default-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					want := tc.outside
					if y == 1 && x >= 1 && x < 3 {
						want = tc.inside
					}
					actual := [4]uint8{got.R, got.G, got.B, got.A}
					for channel, expected := range want {
						delta := int(actual[channel]) - int(expected)
						if delta < -2 || delta > 2 {
							t.Errorf("pixel (%d,%d) = %v, want %v", x, y, actual, want)
							break
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_omitted_inputs_porter_duff_render_test.go
func TestSVGCompositeOmittedInputsAcrossPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		inside   bool
		outside  bool
	}{
		{operator: "over", inside: true, outside: true},
		{operator: "in", inside: true, outside: false},
		{operator: "out", inside: false, outside: true},
		{operator: "atop", inside: true, outside: false},
		{operator: "xor", inside: false, outside: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="omitted-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#omitted-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					inside := y == 1 && x >= 1 && x < 3
					wantVisible := (inside && tc.inside) || (!inside && tc.outside)
					if wantVisible {
						if got.A < 240 {
							t.Errorf("pixel (%d,%d) = %#v, want visible output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel (%d,%d) = %#v, want transparent output", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_composite_operator_contract_test.go
func TestSVGCompositeAcceptsFilterEffectsOperators(t *testing.T) {
	for _, operator := range []string{"over", "in", "out", "atop", "xor", "arithmetic"} {
		t.Run(operator, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f">
					<feFlood flood-color="red" result="a"/>
					<feFlood flood-color="blue" result="b"/>
					<feComposite in="a" in2="b" operator="` + operator + `"/>
				</filter></defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 2, 2
			if _, err := Render(source, opts); err != nil {
				t.Fatalf("SVG 1.1 feComposite operator %q was rejected: %v", operator, err)
			}
		})
	}
}

func TestSVG2CompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feFlood flood-color="red" result="a"/>
			<feFlood flood-color="blue" result="b"/>
			<feComposite in="a" in2="b" operator="lighter"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG 2 feComposite operator lighter was rejected: %v", err)
	}
}

func TestSVGCompositeRejectsUnknownOperator(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f"><feComposite in="SourceGraphic" in2="SourceGraphic" operator="plus"/></filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err == nil {
		t.Fatal("unknown feComposite operator must be rejected")
	}
}

func TestSVGCompositeIgnoresArithmeticCoefficientsForOtherOperators(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over" k1="not-a-number"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("k1 is not applicable when operator is not arithmetic: %v", err)
	}
}

// Source: filter_composite_operator_matrix_test.go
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

func TestParseCompositeCoefficientSVGNumberGrammarFromfiltercompositeoperatormatrixtestgo(t *testing.T) {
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

// Source: filter_composite_overlap_alpha_render_test.go
func TestSVGCompositePorterDuffPartiallyTransparentOverlap(t *testing.T) {
	tests := []struct {
		operator string
		sourceOnly [4]uint8
		overlap [4]uint8
		backdropOnly [4]uint8
	}{
		{operator: "over", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 32, 160}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "in", overlap: [4]uint8{32, 0, 0, 32}},
		{operator: "out", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 0, 96}},
		{operator: "atop", overlap: [4]uint8{32, 0, 32, 64}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "xor", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 32, 128}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "lighter", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 64, 192}, backdropOnly: [4]uint8{0, 0, 64, 64}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="2" y="1" width="2" height="1" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			assertPixel := func(x int, want [4]uint8, region string) {
				t.Helper()
				got := img.RGBAAt(x, 1)
				actual := [4]uint8{got.R, got.G, got.B, got.A}
				for channel := range want {
					delta := int(actual[channel]) - int(want[channel])
					if delta < -2 || delta > 2 {
						t.Errorf("%s pixel at x=%d = %v, want %v (channel %d)", region, x, actual, want, channel)
						return
					}
				}
			}
			assertPixel(1, tc.sourceOnly, "source-only")
			assertPixel(2, tc.overlap, "overlap")
			assertPixel(3, tc.backdropOnly, "backdrop-only")
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					if y == 1 && x >= 1 && x <= 3 {
						continue
					}
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel outside input regions at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_composite_partial_allocation_cleanup_test.go
func TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed composite output allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite = %v, want empty", budget.filterStack)
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite"); err != nil {
		t.Fatalf("sRGB feComposite retry = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after composite retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("composite retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_composite_pixel_test.go
func TestSVGFilterCompositePorterDuffOperators(t *testing.T) {
	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{64, 32, 0, 192}},
		{name: "in", op: "in", want: [4]uint8{32, 0, 0, 64}},
		{name: "out", op: "out", want: [4]uint8{32, 0, 0, 64}},
		{name: "atop", op: "atop", want: [4]uint8{32, 32, 0, 128}},
		{name: "xor", op: "xor", want: [4]uint8{32, 32, 0, 64}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs use valid premultiplied-alpha pixel values.
			a.Pix = []uint8{64, 0, 0, 128}
			b.Pix = []uint8{0, 64, 0, 128}

			compositeFilterSurfaces(dst, a, b, tt.op, [4]float64{})
			for channel, want := range tt.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeArithmeticClampsComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, 2})
	want := [4]uint8{255, 255, 255, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeOverPreservesNonOverlappingInputPixels(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(1, 0, 2, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{255, 0, 0, 255}
	b.Pix = []uint8{0, 0, 255, 255}

	compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
	want := [8]uint8{255, 0, 0, 255, 0, 0, 255, 255}
	for i, expected := range want {
		if got := dst.Pix[i]; got != expected {
			t.Errorf("pixel byte %d = %d, want %d (pixels %v)", i, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsNegativeComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, -1})
	want := [4]uint8{0, 0, 0, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want lower-clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsChannelsIndependently(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	// The arithmetic result is component-wise: RGB may exceed alpha.
	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, -1, 0, 0.5})
	want := [4]uint8{64, 128, 128, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want independently clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositePorterDuffTransparentOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name string
		op   string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "transparent-source-over-opaque-destination", op: "over", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-in-opaque-destination", op: "in", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-out-opaque-destination", op: "out", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-atop-opaque-destination", op: "atop", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-xor-opaque-destination", op: "xor", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "opaque-source-over-transparent-destination", op: "over", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-in-transparent-destination", op: "in", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-out-transparent-destination", op: "out", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-atop-transparent-destination", op: "atop", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-xor-transparent-destination", op: "xor", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, tt.op, [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeLighterAddsPremultipliedChannels(t *testing.T) {
	tests := []struct {
		name string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "unsaturated", src: [4]uint8{64, 0, 0, 64}, dst: [4]uint8{0, 64, 0, 64}, want: [4]uint8{64, 64, 0, 128}},
		{name: "saturated", src: [4]uint8{200, 0, 0, 200}, dst: [4]uint8{100, 50, 0, 100}, want: [4]uint8{255, 50, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, "lighter", [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}

// Source: filter_composite_porter_duff_named_chain_render_test.go
func TestSVGCompositeDefaultOverAndPorterDuffNamedResultChain(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		want     [4]uint8
	}{
		{name: "default-over", operator: "", want: [4]uint8{128, 0, 32, 160}},
		{name: "explicit-over-chain", operator: "over", want: [4]uint8{128, 0, 32, 160}},
		{name: "xor-chain", operator: "xor", want: [4]uint8{96, 0, 32, 128}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			operatorAttribute := ""
			if tc.operator != "" {
				operatorAttribute = ` operator="` + tc.operator + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="porter-duff-chain" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feFlood flood-color="white" flood-opacity="0" x="1" y="1" width="1" height="1" result="transparent"/>
						<feComposite in="source" in2="backdrop"` + operatorAttribute + ` result="first"/>
						<feComposite in="first" in2="transparent" operator="over"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#porter-duff-chain)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			actual := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				delta := int(actual[channel]) - int(want)
				if delta < -2 || delta > 2 {
					t.Errorf("chained pixel = %v, want %v (channel %d)", actual, tc.want, channel)
					break
				}
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 3; x++ {
					if x == 1 && y == 1 {
						continue
					}
					if outside := img.RGBAAt(x, y); outside.A != 0 {
						t.Errorf("pixel outside named-result region at (%d,%d) = %#v, want transparent", x, y, outside)
					}
				}
			}
		})
	}
}

// Source: filter_composite_public_render_pixel_matrix_test.go
// Each case uses two half-transparent named flood inputs. Expected values
// follow the Porter-Duff factors or the component-wise arithmetic equation.
func TestSVGFeCompositeAllOperatorsPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		operator string
		attrs    string
		want     [4]uint8
	}{
		{"over", "", [4]uint8{128, 0, 64, 192}},
		{"in", "", [4]uint8{64, 0, 0, 64}},
		{"out", "", [4]uint8{64, 0, 0, 64}},
		{"atop", "", [4]uint8{64, 0, 64, 128}},
		{"xor", "", [4]uint8{64, 0, 64, 128}},
		{"lighter", "", [4]uint8{128, 0, 128, 255}},
		{"arithmetic", `k1="1" k2="0.5" k3="0.25" k4="0.1"`, [4]uint8{90, 26, 58, 186}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#ff0000" flood-opacity="0.5" result="source"/>
					<feFlood flood-color="#0000ff" flood-opacity="0.5" result="backdrop"/>
					<feComposite in="source" in2="backdrop" operator="%s" %s/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.operator, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid operator %q: %v", tc.operator, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.operator, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

// Source: filter_composite_region_test.go
func TestSVGFilterCompositeDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterCompositeDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want clipped union %v", got, want)
	}
}

// Source: filter_composite_regression_test.go
func TestCompositeFilterSurfacesPorterDuffOperatorsFromfiltercompositeregressiontestgo(t *testing.T) {
	// Both inputs use premultiplied RGBA storage.
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{100, 0, 0, 128})
	copy(b.Pix, []byte{0, 80, 0, 160})

	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{100, 40, 0, 208}},
		{name: "in", op: "in", want: [4]uint8{63, 0, 0, 80}},
		{name: "out", op: "out", want: [4]uint8{37, 0, 0, 48}},
		{name: "atop", op: "atop", want: [4]uint8{63, 40, 0, 160}},
		{name: "xor", op: "xor", want: [4]uint8{37, 40, 0, 127}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := image.NewRGBA(a.Bounds())
			compositeFilterSurfaces(got, a, b, tc.op, [4]float64{})
			for i, want := range tc.want {
				if delta := int(got.Pix[i]) - int(want); delta < -1 || delta > 1 {
					t.Fatalf("pixel channel %d = %d, want %d (pixel %v)", i, got.Pix[i], want, got.Pix)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticIdentityAndClamping(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{90, 20, 10, 120})
	copy(b.Pix, []byte{30, 60, 80, 100})

	t.Run("k2 copies first input", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 1, 0, 0})
		for i := range a.Pix {
			if got.Pix[i] != a.Pix[i] {
				t.Fatalf("channel %d = %d, want %d", i, got.Pix[i], a.Pix[i])
			}
		}
	})

	t.Run("clamps RGB to output alpha", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 0, 0, 0.5})
		if got.Pix[3] != 128 {
			t.Fatalf("alpha = %d, want 128", got.Pix[3])
		}
		for channel := 0; channel < 3; channel++ {
			if got.Pix[channel] > got.Pix[3] {
				t.Fatalf("premultiplied channel %d = %d exceeds alpha %d", channel, got.Pix[channel], got.Pix[3])
			}
		}
	})
}


func TestFilterCompositorsTreatMissingInputPixelsAsTransparent(t *testing.T) {
	a := image.NewRGBA(image.Rect(1, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.SetRGBA(1, 0, color.RGBA{R: 100, A: 100})
	b.SetRGBA(0, 0, color.RGBA{G: 80, A: 80})

	t.Run("blend", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		blendFilterSurfaces(dst, a, b, "normal")
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("composite", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("merge", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		dst.SetRGBA(0, 0, color.RGBA{B: 40, A: 255})
		dst.SetRGBA(1, 0, color.RGBA{B: 60, A: 255})
		src := image.NewRGBA(image.Rect(1, 0, 2, 1))
		src.SetRGBA(1, 0, color.RGBA{R: 100, A: 128})
		mergeFilterSurface(dst, src)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 40, A: 255}) {
			t.Fatalf("destination outside source bounds changed: %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got == (color.RGBA{B: 60, A: 255}) {
			t.Fatalf("overlapping destination pixel was not merged: %#v", got)
		}
	})
}

// Source: filter_composite_second_input_allocation_failure_test.go
func TestSVGFilterCompositeReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 83, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB conversion fit; the second
	// converted input allocation must fail.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB composite input allocation failure")
	}

	// Without linearRGB conversion surfaces, the same remaining budget is
	// sufficient for an sRGB retry and confirms the first scratch was released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input"); err != nil {
		t.Fatalf("sRGB feComposite retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite retry output pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFailsFromfiltercompositesecondinputallocationfailuretestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 79, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit; the
	// feComposite output allocation must fail and release both conversions.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed composite output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB composite output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output"); err != nil {
		t.Fatalf("sRGB feComposite retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite output retry pixel = %#v, want opaque red", got)
	}
}

// Consolidated background-input coverage for the same SVG filter primitive.
// --- Consolidated from background_composite_arithmetic_regression_test.go ---
func TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="arithmetic-backdrop-inputs">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha"
					operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#arithmetic-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render arithmetic feComposite with backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("arithmetic composite output = %#v, want non-transparent red BackgroundImage copy", got)
	}
}

func TestFilterNeedsSourceGraphicForArithmeticCompositeOnlyWhenAnInputRequestsIt(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha",
			"operator": "arithmetic", "k1": "0", "k2": "1", "k3": "0", "k4": "0",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("arithmetic composite with backdrop-only inputs should not require SourceGraphic")
	}
}

// --- Consolidated from background_composite_two_input_regression_test.go ---
func TestFeCompositeCanConsumeBothBackdropInputsWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="composite-backdrop-inputs">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#composite-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feComposite with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("composite output = %#v, want non-transparent red backdrop-derived output without blue SourceGraphic", got)
	}
}

func TestFilterNeedsSourceGraphicForCompositeOnlyWhenEitherInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feComposite should not require SourceGraphic")
	}

	for _, attrs := range []map[string]string{
		{"in": "SourceGraphic", "in2": "BackgroundAlpha"},
		{"in": "BackgroundImage", "in2": "SourceGraphic"},
	} {
		filter := &svgNode{name: "filter", children: []*svgNode{
			{name: "feComposite", attrs: attrs},
		}}
		if !filterNeedsSourceGraphic(filter) {
			t.Fatalf("feComposite inputs %#v must require SourceGraphic", attrs)
		}
	}
}

// --- Consolidated from background_feComposite_named_empty_input_region_test.go ---
func TestFeCompositeNamedEmptyInputDoesNotWidenOtherNamedSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="narrow"/>
			<feFlood flood-color="blue" x="1" y="0" width="0" height="1" result="empty"/>
			<feComposite in="narrow" in2="empty" operator="over"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feComposite with an empty named input: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel in non-empty input region = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside non-empty input region = %#v, want transparent", got)
	}
}

func TestFeCompositeInputRegionIsOperatorIndependent(t *testing.T) {
	operators := []string{"over", "in", "out", "atop", "xor", "arithmetic"}
	narrow := image.Rect(0, 0, 1, 1)
	for _, operator := range operators {
		t.Run(operator, func(t *testing.T) {
			primitive := &svgNode{
				name: "feComposite",
				attrs: map[string]string{
					"in": "narrow",
					"in2": "empty",
					"operator": operator,
				},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 2, 1),
				image.Rect(0, 0, 2, 1),
				map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			)
			if got != narrow {
				t.Fatalf("operator %q input region = %v, want %v", operator, got, narrow)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsPreserveEmptyAndUnknownReferences(t *testing.T) {
	current := image.Rect(0, 0, 2, 1)
	filterRegion := current
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		in string
		in2 string
		named map[string]image.Rectangle
		want image.Rectangle
	}{
		{
			name: "blend empty second input",
			primitive: "feBlend",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "displacement map empty second input",
			primitive: "feDisplacementMap",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "empty named input is not treated as missing",
			primitive: "feBlend",
			in: "empty",
			in2: "missing",
			named: map[string]image.Rectangle{"empty": {}},
			want: image.Rectangle{},
		},
		{
			name: "unresolved names retain current fallback",
			primitive: "feDisplacementMap",
			in: "missing-a",
			in2: "missing-b",
			named: map[string]image.Rectangle{},
			want: current,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": tt.in, "in2": tt.in2},
			}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, tt.named)
			if got != tt.want {
				t.Fatalf("%s input region = %v, want %v", tt.primitive, got, tt.want)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsIncludeBackgroundInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 3, 2)
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		backgroundInput string
	}{
		{name: "blend BackgroundImage", primitive: "feBlend", backgroundInput: "BackgroundImage"},
		{name: "blend BackgroundAlpha", primitive: "feBlend", backgroundInput: "BackgroundAlpha"},
		{name: "displacement BackgroundImage", primitive: "feDisplacementMap", backgroundInput: "BackgroundImage"},
		{name: "displacement BackgroundAlpha", primitive: "feDisplacementMap", backgroundInput: "BackgroundAlpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": "narrow", "in2": tt.backgroundInput},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 1, 1),
				filterRegion,
				map[string]image.Rectangle{"narrow": narrow},
			)
			if got != filterRegion {
				t.Fatalf("%s input region = %v, want filter region %v", tt.primitive, got, filterRegion)
			}
		})
	}
}
