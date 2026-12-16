package svg2image

import (
	"bytes"
	"image"
	"testing"
)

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
