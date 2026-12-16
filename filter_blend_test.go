package svg2image

import (
	"bytes"
	"image"
	"testing"
)

// Source: filter_blend_color_interpolation_test.go
func TestSVGFilterBlendHonorsColorInterpolation(t *testing.T) {
	render := func(filterAttrs, primitiveAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" ` + filterAttrs + `>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
				<feBlend in="SourceGraphic" in2="blue" mode="normal" ` + primitiveAttrs + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(filterAttrs=%q, primitiveAttrs=%q): %v", filterAttrs, primitiveAttrs, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	defaultResult := render("", "")
	explicitLinear := render(`color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := render(`color-interpolation-filters="sRGB"`, "")
	primitiveOverride := render(`color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatal("feBlend default color-interpolation-filters must be equivalent to explicit linearRGB")
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatal("feBlend primitive-level linearRGB must override filter-level sRGB")
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatal("feBlend sRGB output must differ from the default linearRGB output for translucent red/blue inputs")
	}
}

// Source: filter_blend_contract_test.go
func TestSVGFilterBlendDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("SourceGraphic"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feBlend in must default to SourceGraphic")
	}
}

func TestSVGFilterBlendDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("backdrop"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feBlend in after a primitive must default to its previous result")
	}
}

func TestSVGFilterBlendRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feBlend mode="normal"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feBlend without required in2 must be rejected")
	}
}

func TestSVGFilterBlendDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(2, 2, 4, 4), filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterBlendDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want clipped union %v", got, want)
	}
}

// Source: filter_blend_default_input_region_render_test.go
func TestSVGBlendOmittedInputUsesCurrentAndUnionsNamedInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="blend-default-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feBlend in2="left"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#blend-default-input-union)"/>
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
					t.Errorf("left blend input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("current blend input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside blend input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_disjoint_translucent_inputs_render_test.go
func TestSVGBlendDisjointTranslucentInputsPreserveEachAlpha(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-disjoint-translucent-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.75" x="5" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-disjoint-translucent-inputs)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPixel := func(x, y int, want [4]uint8, tolerance uint8) {
		t.Helper()
		got := img.RGBAAt(x, y)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for channel := range values {
			delta := int(values[channel]) - int(want[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance) {
				t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± %d (pixel %#v)", x, y, channel, values[channel], want[channel], tolerance, got)
			}
		}
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			switch {
			case y == 1 && x >= 1 && x < 3:
				// With no backdrop sample, the source retains its own alpha.
				assertPixel(x, y, [4]uint8{64, 0, 0, 64}, 3)
			case y == 1 && x >= 5 && x < 7:
				// With no source sample, the backdrop remains unchanged.
				assertPixel(x, y, [4]uint8{0, 0, 191, 191}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_explicit_subregion_render_test.go
func TestSVGBlendExplicitPrimitiveSubregionClipsResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="blend-explicit-subregion" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" x="2" y="1" width="4" height="2"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#blend-explicit-subregion)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 && x < 6 && y >= 1 && y < 3 {
				if got.R > 15 || got.G > 15 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside feBlend subregion at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside feBlend subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
