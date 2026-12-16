package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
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

// Source: filter_blend_filter_region_intersection_test.go
func TestSVGBlendPrimitiveSubregionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="blend-filter-intersection" filterUnits="userSpaceOnUse" x="2" y="1" width="4" height="2" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#blend-filter-intersection)"/>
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
					t.Errorf("pixel inside filter/primitive intersection at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside filter/primitive intersection at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_blend_merge_named_input_region_render_test.go
func TestSVGFilterBlendUsesUnionOfNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feBlend in="left" in2="right" mode="normal"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left blend input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside blend input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right blend input = %#v, want opaque blue", right) }
}

func TestSVGFilterMergeUsesUnionOfNamedMergeNodeSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feMerge><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left merge node = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside merge-node union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right merge node = %#v, want opaque blue", right) }
}

// Source: filter_blend_modes_matrix_test.go
func TestBlendFilterSurfacesAllModesAlphaMatrix(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	samples := [][2][4]uint8{
		{{0, 0, 0, 0}, {32, 64, 96, 128}},
		{{128, 32, 16, 128}, {0, 0, 0, 0}},
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{255, 0, 0, 255}, {0, 255, 0, 255}},
		{{0, 0, 0, 255}, {255, 255, 255, 255}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for sampleIndex, sample := range samples {
				source := image.NewRGBA(image.Rect(0, 0, 1, 1))
				backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
				regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
				noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(source.Pix, sample[0][:])
				copy(backdrop.Pix, sample[1][:])

				blendFilterSurfaces(regular, source, backdrop, mode)
				blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)

				wantRegularAlpha := filterByte((float64(sample[0][3])/255+
					float64(sample[1][3])/255-
					float64(sample[0][3])/255*float64(sample[1][3])/255)*255)
				if regular.Pix[3] != wantRegularAlpha {
					t.Errorf("sample %d regular alpha=%d, want %d", sampleIndex, regular.Pix[3], wantRegularAlpha)
				}
				if noComposite.Pix[3] != sample[0][3] {
					t.Errorf("sample %d no-composite alpha=%d, want source alpha %d", sampleIndex, noComposite.Pix[3], sample[0][3])
				}
				for channel := 0; channel < 3; channel++ {
					if regular.Pix[channel] > regular.Pix[3] {
						t.Errorf("sample %d regular channel %d=%d exceeds alpha %d", sampleIndex, channel, regular.Pix[channel], regular.Pix[3])
					}
					if noComposite.Pix[channel] > noComposite.Pix[3] {
						t.Errorf("sample %d no-composite channel %d=%d exceeds alpha %d", sampleIndex, channel, noComposite.Pix[channel], noComposite.Pix[3])
					}
				}
			}
		})
	}
}

func TestSVGFeBlendAllModesColorSpacesAndAlphaCombinations(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	alphaPairs := [][2]string{{"0.25", "0.75"}, {"0.5", "0.5"}, {"1", "1"}}
	for _, mode := range modes {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			for _, alphaPair := range alphaPairs {
				for _, noComposite := range []bool{false, true} {
					name := fmt.Sprintf("%s/%s/source-alpha-%s/backdrop-alpha-%s/no-composite-%t",
						mode, colorSpace, alphaPair[0], alphaPair[1], noComposite)
					t.Run(name, func(t *testing.T) {
						attribute := ""
						if noComposite {
							attribute = ` no-composite="no-composite"`
						}
						svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
						<defs><filter id="f" color-interpolation-filters="%s">
						<feFlood flood-color="#cc4d1a" flood-opacity="%s" result="source"/>
						<feFlood flood-color="#336699" flood-opacity="%s" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="%s"%s/>
						</filter></defs><rect width="2" height="2" fill="white" filter="url(#f)"/>
						</svg>`, colorSpace, alphaPair[0], alphaPair[1], mode, attribute)
						if _, err := Render([]byte(svg), Options{Width: 2, Height: 2}); err != nil {
							t.Fatalf("Render rejected valid feBlend case: %v", err)
						}
					})
				}
			}
		}
	}
}


func TestBlendFilterSurfacesNoCompositeMixingFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	got := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Premultiplied source: straight RGB ~= (0.8, 0.4, 0.2), alpha ~= 0.5.
	copy(source.Pix, []byte{102, 51, 26, 128})
	// Premultiplied backdrop: straight RGB ~= (0.2, 0.6, 0.8), alpha ~= 0.25.
	copy(backdrop.Pix, []byte{13, 38, 51, 64})

	blendFilterSurfacesNoComposite(got, source, backdrop, "normal")
	for channel := 0; channel < 4; channel++ {
		if got.Pix[channel] != source.Pix[channel] {
			t.Errorf("normal no-composite channel %d = %d, want source value %d", channel, got.Pix[channel], source.Pix[channel])
		}
	}

	blendFilterSurfacesNoComposite(got, source, backdrop, "multiply")
	sourceAlpha := float64(source.Pix[3]) / 255
	backdropAlpha := float64(backdrop.Pix[3]) / 255
	for channel := 0; channel < 3; channel++ {
		sourcePremultiplied := float64(source.Pix[channel]) / 255
		backdropStraight := float64(backdrop.Pix[channel]) / 255 / backdropAlpha
		sourceStraight := sourcePremultiplied / sourceAlpha
		blend := sourceStraight * backdropStraight
		mixed := (1-backdropAlpha)*sourceStraight + backdropAlpha*blend
		want := filterByte(mixed * sourceAlpha * 255)
		if got.Pix[channel] != want {
			t.Errorf("multiply no-composite channel %d = %d, want %d", channel, got.Pix[channel], want)
		}
	}
	if got.Pix[3] != source.Pix[3] {
		t.Errorf("multiply no-composite alpha = %d, want source alpha %d", got.Pix[3], source.Pix[3])
	}
}

func TestBlendFilterSurfacesNonOverlappingInputBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(1, 0, 2, 1))
	regular := image.NewRGBA(image.Rect(0, 0, 2, 1))
	noComposite := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(source.Pix, []byte{80, 40, 20, 128})
	copy(backdrop.Pix, []byte{10, 20, 30, 64})

	blendFilterSurfaces(regular, source, backdrop, "multiply")
	blendFilterSurfacesNoComposite(noComposite, source, backdrop, "multiply")

	sourcePixel := regular.PixOffset(0, 0)
	backdropPixel := regular.PixOffset(1, 0)
	if got := regular.Pix[sourcePixel : sourcePixel+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("regular source-only pixel = %v, want source pixel", got)
	}
	if got := regular.Pix[backdropPixel : backdropPixel+4]; got[0] != 10 || got[1] != 20 || got[2] != 30 || got[3] != 64 {
		t.Errorf("regular backdrop-only pixel = %v, want backdrop pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(0, 0) : noComposite.PixOffset(0, 0)+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("no-composite source-only pixel = %v, want source pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(1, 0) : noComposite.PixOffset(1, 0)+4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Errorf("no-composite backdrop-only pixel = %v, want transparent pixel", got)
	}
}

func TestFilterColorInterpolationDefaultsToLinearRGB(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		want string
	}{
		{name: "omitted", attrs: map[string]string{}, want: "linearRGB"},
		{name: "initial", attrs: map[string]string{"color-interpolation-filters": "initial"}, want: "linearRGB"},
		{name: "auto", attrs: map[string]string{"color-interpolation-filters": "auto"}, want: "linearRGB"},
		{name: "explicit sRGB", attrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "explicit linearRGB", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}, want: "linearRGB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := filterColorInterpolation(&svgNode{attrs: tc.attrs}, nil)
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("filterColorInterpolation() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Source: filter_blend_named_input_union_subregion_render_test.go
// feBlend's implicit primitive region must cover both named input subregions.
func TestSVGFilterBlendDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="blend-two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feBlend in="left" in2="right" mode="normal"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#blend-two-input-union)"/>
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
					t.Errorf("pixel outside union of blend input subregions (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_no_composite_alpha_edge_test.go
func TestBlendFilterSurfacesNoCompositeTransparentInputs(t *testing.T) {
	tests := []struct {
		name string
		source [4]uint8
		backdrop [4]uint8
		want [4]uint8
	}{
		{
			name: "transparent source stays transparent",
			source: [4]uint8{0, 0, 0, 0},
			backdrop: [4]uint8{0, 0, 255, 255},
			want: [4]uint8{0, 0, 0, 0},
		},
		{
			name: "transparent backdrop leaves source unchanged",
			source: [4]uint8{128, 32, 0, 128},
			backdrop: [4]uint8{0, 0, 0, 0},
			want: [4]uint8{128, 32, 0, 128},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tc.source[:])
			copy(b.Pix, tc.backdrop[:])

			blendFilterSurfacesNoComposite(dst, a, b, "screen")
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendInvalidNoCompositeValueUsesSourceOver(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="blend-invalid-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="invalid"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#blend-invalid-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	want := [4]uint8{64, 0, 64, 191}
	values := [4]uint8{got.R, got.G, got.B, got.A}
	for channel := range values {
		delta := int(values[channel]) - int(want[channel])
		if delta < 0 {
			delta = -delta
		}
		if delta > 4 {
			t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
		}
	}
}

// Source: filter_blend_no_composite_alpha_matrix_test.go
func TestBlendFilterSurfacesNoCompositeAlphaMatrix(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	sourceAlphas := []uint8{64, 128, 255}
	backdropAlphas := []uint8{0, 64, 128, 255}

	for _, mode := range modes {
		for _, sourceAlpha := range sourceAlphas {
			for _, backdropAlpha := range backdropAlphas {
				name := mode + "/source-" + string(rune('0'+sourceAlpha/64)) + "/backdrop-" + string(rune('0'+backdropAlpha/64))
				t.Run(name, func(t *testing.T) {
					a := image.NewRGBA(image.Rect(0, 0, 1, 1))
					b := image.NewRGBA(image.Rect(0, 0, 1, 1))
					dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
					a.Pix = []uint8{filterByte(0.8 * float64(sourceAlpha)), filterByte(0.4 * float64(sourceAlpha)), filterByte(0.2 * float64(sourceAlpha)), sourceAlpha}
					b.Pix = []uint8{filterByte(0.2 * float64(backdropAlpha)), filterByte(0.6 * float64(backdropAlpha)), filterByte(0.9 * float64(backdropAlpha)), backdropAlpha}

					blendFilterSurfacesNoComposite(dst, a, b, mode)

					if got := dst.Pix[3]; got != sourceAlpha {
						t.Fatalf("output alpha = %d, want source alpha %d", got, sourceAlpha)
					}
					for channel := 0; channel < 3; channel++ {
						if got := dst.Pix[channel]; got > sourceAlpha {
							t.Errorf("premultiplied channel %d = %d exceeds retained alpha %d (pixel %v)", channel, got, sourceAlpha, dst.Pix)
						}
					}
					if backdropAlpha == 0 {
						for channel := 0; channel < 4; channel++ {
							if got, want := dst.Pix[channel], a.Pix[channel]; got != want {
								t.Errorf("transparent-backdrop channel %d = %d, want unchanged source %d", channel, got, want)
							}
						}
					}
				})
			}
		}
	}
}

// Source: filter_blend_no_composite_chain_render_test.go
func TestSVGBlendNoCompositeNamedResultChainingAndRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite" result="first-pass"/>
				<feBlend in="first-pass" in2="backdrop" mode="screen" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="6" height="3" fill="white" filter="url(#chain)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 6, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The first no-composite blend is named and consumed by the next
	// primitive. The final primitive must retain the first input's alpha
	// and must not expand into the backdrop-only part of the region.
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.A < 124 || got.A > 132 || got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 {
					t.Errorf("source-only pixel (%d,%d) = %#v, want half-alpha red", x, y, got)
				}
			case y == 1 && x == 2:
				if got.A < 124 || got.A > 132 {
					t.Errorf("overlap pixel (%d,%d) alpha = %d, want retained half source alpha", x, y, got.A)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside chained source region (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_no_composite_default_test.go
func TestSVGBlendNoCompositeOmittedAndEmptyUseSourceOver(t *testing.T) {
	render := func(attribute string) [4]uint8 {
		t.Helper()
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
			<defs>
				<filter id="blend" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
					<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="multiply" ` + attribute + `/>
				</filter>
			</defs>
			<rect width="3" height="3" fill="white" filter="url(#blend)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 3, Height: 3})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		got := img.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	want := [4]uint8{64, 0, 64, 191}
	for _, tc := range []struct {
		name      string
		attribute string
	}{
		{name: "omitted"},
		{name: "empty", attribute: `no-composite=""`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.attribute)
			for channel := range want {
				delta := int(got[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %v)", channel, got[channel], want[channel], got)
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_keyword_test.go
func TestSVGBlendNoCompositeRequiresExactKeyword(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "leading whitespace", value: " no-composite"},
		{name: "trailing whitespace", value: "no-composite "},
		{name: "different casing", value: "No-Composite"},
		{name: "different casing mixed", value: "NO-COMPOSITE"},
		{name: "unknown keyword", value: "composite"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="exact-keyword" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="multiply" no-composite="%s"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#exact-keyword)"/>
			</svg>`, tc.value)

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			got := img.RGBAAt(1, 1)
			want := [4]uint8{64, 0, 64, 191}
			values := [4]uint8{got.R, got.G, got.B, got.A}
			for channel := range values {
				delta := int(values[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_modes_render_test.go
func TestSVGBlendNoCompositeRenderModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{128, 0, 0, 128}},
		{"multiply", [4]uint8{64, 0, 0, 128}},
		{"screen", [4]uint8{128, 0, 64, 128}},
		{"darken", [4]uint8{64, 0, 0, 128}},
		{"lighten", [4]uint8{128, 0, 64, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"5\" height=\"3\"><defs><filter id=\"f\" filterUnits=\"userSpaceOnUse\" x=\"0\" y=\"0\" width=\"5\" height=\"3\" primitiveUnits=\"userSpaceOnUse\" color-interpolation-filters=\"sRGB\"><feFlood flood-color=\"red\" flood-opacity=\"0.5\" x=\"1\" y=\"1\" width=\"3\" height=\"1\" result=\"source\"/><feFlood flood-color=\"blue\" flood-opacity=\"0.5\" x=\"2\" y=\"1\" width=\"3\" height=\"1\" result=\"backdrop\"/><feBlend in=\"source\" in2=\"backdrop\" mode=\"%s\" no-composite=\"no-composite\"/></filter></defs><rect width=\"5\" height=\"3\" fill=\"white\" filter=\"url(#f)\"/></svg>", tc.mode)
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					if y == 1 && x >= 1 && x < 4 {
						want := [4]uint8{128, 0, 0, 128}
						if x >= 2 {
							want = tc.want
						}
						values := [4]uint8{got.R, got.G, got.B, got.A}
						for channel := range values {
							delta := int(values[channel]) - int(want[channel])
							if delta < 0 {
								delta = -delta
							}
							if delta > 4 {
								t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± 4 (pixel %#v)", x, y, channel, values[channel], want[channel], got)
							}
						}
						continue
					}
					if got.A != 0 {
						t.Errorf("pixel outside source region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_region_edge_render_test.go
func TestSVGBlendNoCompositeDisjointAndTransparentSourceRegions(t *testing.T) {
	tests := []struct {
		name         string
		sourceX      string
		sourceWidth  string
		sourceAlpha  string
		backdropX    string
		backdropWidth string
		check        func(t *testing.T, got [4]uint8)
	}{
		{
			name: "disjoint inputs retain source-only pixels",
			sourceX: "1", sourceWidth: "1", sourceAlpha: "0.5",
			backdropX: "3", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got[0] < 124 || got[0] > 132 || got[1] > 3 || got[2] > 3 || got[3] < 124 || got[3] > 132 {
					t.Errorf("source-only pixel = %v, want half-alpha red", got)
				}
			},
		},
		{
			name: "transparent source suppresses opaque backdrop",
			sourceX: "2", sourceWidth: "1", sourceAlpha: "0",
			backdropX: "2", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got != [4]uint8{} {
					t.Errorf("transparent-source overlap = %v, want transparent", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="regions" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="` + tc.sourceAlpha + `" x="` + tc.sourceX + `" y="1" width="` + tc.sourceWidth + `" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="1" x="` + tc.backdropX + `" y="1" width="` + tc.backdropWidth + `" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#regions)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					values := [4]uint8{got.R, got.G, got.B, got.A}
					if y == 1 && x == 1 && tc.name == "disjoint inputs retain source-only pixels" {
						tc.check(t, values)
						continue
					}
					if y == 1 && x == 2 && tc.name == "transparent source suppresses opaque backdrop" {
						tc.check(t, values)
						continue
					}
					if got.A != 0 {
						t.Errorf("unexpected non-transparent pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_test.go
func TestBlendFilterSurfacesNoCompositeModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{64, 32, 16, 128}},
		{"multiply", [4]uint8{40, 24, 14, 128}},
		{"screen", [4]uint8{72, 56, 58, 128}},
		{"darken", [4]uint8{48, 32, 16, 128}},
		{"lighten", [4]uint8{64, 48, 56, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfacesNoComposite(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendNoCompositePreservesSourceAlphaAndRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 5 {
				if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
					t.Errorf("source region at (%d,%d) = %#v, want premultiplied half-alpha red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside no-composite source region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_blend_no_composite_transparent_opaque_boundary_test.go
func TestSVGBlendNoCompositeTransparentAndOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name          string
		sourceOpacity string
		backOpacity   string
		wantOverlapA  uint8
		wantSourceA   uint8
	}{
		{name: "transparent source over opaque backdrop", sourceOpacity: "0", backOpacity: "1", wantOverlapA: 0, wantSourceA: 0},
		{name: "opaque source over transparent backdrop", sourceOpacity: "1", backOpacity: "0", wantOverlapA: 255, wantSourceA: 255},
	}
	for _, tc := range tests {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			t.Run(tc.name+"/"+colorSpace, func(t *testing.T) {
				source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
						<feFlood flood-color="#40A0E0" flood-opacity="%s" x="1" y="1" width="3" height="1" result="source"/>
						<feFlood flood-color="#E08020" flood-opacity="%s" x="2" y="1" width="3" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="screen" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="6" height="3" fill="white" filter="url(#f)"/>
			</svg>`, colorSpace, tc.sourceOpacity, tc.backOpacity)
				img, err := Render([]byte(source), Options{Width: 6, Height: 3})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}
				sourceOnly := img.RGBAAt(1, 1)
				overlap := img.RGBAAt(2, 1)
				backdropOnly := img.RGBAAt(4, 1)
				if sourceOnly.A != tc.wantSourceA {
					t.Errorf("source-only alpha = %d, want %d (pixel %#v)", sourceOnly.A, tc.wantSourceA, sourceOnly)
				}
				if overlap.A != tc.wantOverlapA {
					t.Errorf("overlap alpha = %d, want %d (pixel %#v)", overlap.A, tc.wantOverlapA, overlap)
				}
				if backdropOnly.A != 0 {
					t.Errorf("backdrop-only alpha = %d, want 0 (pixel %#v)", backdropOnly.A, backdropOnly)
				}
				if tc.wantOverlapA == 255 && (overlap.R > overlap.A || overlap.G > overlap.A || overlap.B > overlap.A) {
					t.Errorf("opaque overlap is not a valid premultiplied pixel: %#v", overlap)
				}
			})
		}
	}
}

// Source: filter_blend_no_composite_unequal_alpha_colorspace_test.go
func TestSVGBlendNoCompositeUnequalAlphaAcrossFilterColorSpaces(t *testing.T) {
	render := func(colorSpace string) [3][4]uint8 {
		t.Helper()
		source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
				<feFlood flood-color="#80C040" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="#C080E0" flood-opacity="0.75" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#f)"/>
	</svg>`, colorSpace)
		img, err := Render([]byte(source), Options{Width: 5, Height: 3})
		if err != nil {
			t.Fatalf("Render(%s) error = %v", colorSpace, err)
		}
		pixels := [3][4]uint8{}
		for i, x := range []int{1, 2, 3} {
			got := img.RGBAAt(x, 1)
			pixels[i] = [4]uint8{got.R, got.G, got.B, got.A}
		}
		return pixels
	}

	srgb := render("sRGB")
	linear := render("linearRGB")
	for name, pixels := range map[string][3][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got := pixels[0][3]; got < 63 || got > 65 {
			t.Errorf("%s source-only alpha = %d, want approximately 64", name, got)
		}
		if got := pixels[1][3]; got < 63 || got > 65 {
			t.Errorf("%s overlap alpha = %d, want source alpha approximately 64 (no-composite)", name, got)
		}
		if pixels[2][3] != 0 {
			t.Errorf("%s backdrop-only pixel = %v, want transparent output", name, pixels[2])
		}
		for _, index := range []int{0, 1} {
			pixel := pixels[index]
			if pixel[0] > pixel[3] || pixel[1] > pixel[3] || pixel[2] > pixel[3] {
				t.Errorf("%s pixel %d is not premultiplied: %v", name, index, pixel)
			}
		}
	}
	if srgb[1] == linear[1] {
		t.Errorf("overlap pixel is identical in sRGB and linearRGB: %v", srgb[1])
	}
}

// Source: filter_blend_nonpositive_subregion_test.go
func TestSVGBlendNonPositivePrimitiveSubregionDisablesEffect(t *testing.T) {
	tests := []struct {
		name, width, height string
	}{
		{name: "zero-width", width: "0", height: "4"},
		{name: "zero-height", width: "4", height: "0"},
		{name: "negative-width", width: "-1", height: "4"},
		{name: "negative-height", width: "4", height: "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<filter id="disabled-blend" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" result="source"/>
						<feFlood flood-color="blue" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" x="1" y="0" width="` + tc.width + `" height="` + tc.height + `"/>
					</filter>
				</defs>
				<rect width="8" height="4" fill="white" filter="url(#disabled-blend)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 8; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel at (%d,%d) = %#v, want transparent because feBlend subregion is disabled", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_nonseparable_modes_test.go
func TestBlendNonSeparableColorW3CFormulas(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	tests := []struct {
		mode string
		want [3]float64
	}{
		{"hue", [3]float64{0.5745714285714286, 0.2888571428571429, 0.1745714285714286}},
		{"saturation", [3]float64{0.0785, 0.4285, 0.7785}},
		{"color", [3]float64{0.734, 0.234, 0.034}},
		{"luminosity", [3]float64{0.266, 0.466, 0.666}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := blendNonSeparableColor(backdrop, source, tc.mode)
			for channel := range got {
				if math.Abs(got[channel]-tc.want[channel]) > 1e-9 {
					t.Errorf("channel %d = %.12f, want %.12f (color %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestBlendNonSeparableColorPreservesSelectedComponents(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		got := blendNonSeparableColor(backdrop, source, mode)
		if math.Abs(lumBlendColor(got)-lumBlendColor(backdrop)) > 1e-9 && mode != "luminosity" {
			t.Errorf("%s luminosity = %.12f, want backdrop luminosity %.12f", mode, lumBlendColor(got), lumBlendColor(backdrop))
		}
		if mode == "luminosity" && math.Abs(lumBlendColor(got)-lumBlendColor(source)) > 1e-9 {
			t.Errorf("luminosity mode luminosity = %.12f, want source luminosity %.12f", lumBlendColor(got), lumBlendColor(source))
		}
	}
	gray := [3]float64{0.4, 0.4, 0.4}
	if got := blendNonSeparableColor(gray, source, "saturation"); got != gray {
		t.Errorf("saturation blend over gray backdrop = %v, want unchanged %v", got, gray)
	}
}

func TestBlendNonSeparableColorHandlesAchromaticAndBoundaryInputs(t *testing.T) {
	samples := [][2][3]float64{
		{{0, 0, 0}, {1, 1, 1}},
		{{1, 1, 1}, {0, 0, 0}},
		{{0.5, 0.5, 0.5}, {0.2, 0.8, 0.4}},
		{{0.1, 0.1, 0.1}, {0.9, 0.2, 0.7}},
	}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				got := blendNonSeparableColor(sample[0], sample[1], mode)
				for channel, value := range got {
					if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
						t.Errorf("sample %d channel %d = %v outside [0,1] (color %v)", i, channel, value, got)
					}
				}
			}
		})
	}
}

func TestBlendNonSeparableModesPixelAndNoCompositePaths(t *testing.T) {
	modes := []string{"hue", "saturation", "color", "luminosity"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
			noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{204, 77, 26, 255})
			copy(backdrop.Pix, []byte{51, 102, 153, 255})
			blendFilterSurfaces(regular, source, backdrop, mode)
			blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)
			for channel := 0; channel < 4; channel++ {
				delta := int(regular.Pix[channel]) - int(noComposite.Pix[channel])
				if delta < -1 || delta > 1 {
					t.Errorf("channel %d regular=%d no-composite=%d", channel, regular.Pix[channel], noComposite.Pix[channel])
				}
			}
			if regular.Pix[0] > regular.Pix[3] || regular.Pix[1] > regular.Pix[3] || regular.Pix[2] > regular.Pix[3] {
				t.Errorf("regular blend produced invalid premultiplied pixel %v", regular.Pix)
			}
		})
	}
}

func TestSVGFeBlendAcceptsNonSeparableModes(t *testing.T) {
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="#cc4d1a" result="source"/>
			<feFlood flood-color="#336699" result="backdrop"/>
			<feBlend in="source" in2="backdrop" mode="%s"/>
			</filter></defs><rect width="4" height="4" fill="white" filter="url(#f)"/>
			</svg>`, mode)
			if _, err := Render([]byte(source), Options{Width: 4, Height: 4}); err != nil {
				t.Fatalf("Render() rejected feBlend mode %q: %v", mode, err)
			}
		})
	}
}

func TestSVGFeBlendAcceptsOverlayMode(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f"><feFlood flood-color="#cc4d1a" result="source"/>
		<feFlood flood-color="#336699" result="backdrop"/>
		<feBlend in="source" in2="backdrop" mode="overlay"/></filter></defs>
		<rect width="4" height="4" fill="white" filter="url(#f)"/></svg>`)
	if _, err := Render(source, Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() rejected overlay feBlend mode: %v", err)
	}
}

// Source: filter_blend_omitted_in2_previous_result_render_test.go
func TestSVGBlendOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	render := func(in2 string) []byte {
		secondInput := ""
		if in2 != "" { secondInput = ` in2="` + in2 + `"` }
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs><filter id="blend-default" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="SourceGraphic"` + secondInput + ` mode="multiply"/>
			</filter></defs>
			<rect width="4" height="3" fill="red" filter="url(#blend-default)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 4, Height: 3})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	implicit := render("")
	explicit := render("backdrop")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feBlend with omitted in2 must match explicit reference to previous feFlood result")
	}
}

func TestSVGBlendFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="blend-first" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" color-interpolation-filters="sRGB">
			<feBlend in="BackgroundImage" mode="normal"/>
		</filter></defs>
		<rect width="2" height="2" fill="red" filter="url(#blend-first)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 2, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic from default in2", x, y, got)
			}
		}
	}
}

// Source: filter_blend_partial_allocation_cleanup_test.go
func TestSVGFilterBlendReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{"in": "SourceGraphic", "in2": "SourceGraphic"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 8,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after partial feBlend allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed feBlend = %v, want empty", budget.filterStack)
	}

	// sRGB needs no pair of converted input surfaces, so the same budget can
	// render the same primitive after the failed linearRGB allocation path.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend"); err != nil {
		t.Fatalf("sRGB feBlend retry after partial allocation failure = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after feBlend retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feBlend retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("feBlend retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_blend_partial_input_overlap_render_test.go
func TestSVGBlendPartiallyOverlappingInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-partial-input-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="4" height="1" result="left"/>
				<feFlood flood-color="blue" x="3" y="1" width="4" height="1" result="right"/>
				<feBlend in="left" in2="right" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-partial-input-overlap)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 5:
				// feBlend's normal mode composites the first input over
				// the second input; the opaque first input wins in overlap.
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first-input region at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 5 && x < 7:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("second-only region at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside input-region union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_pixel_test.go
func TestBlendFilterSurfacesPixelModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{80, 64, 64, 192}},
		{"multiply", [4]uint8{56, 56, 62, 192}},
		{"screen", [4]uint8{88, 88, 106, 192}},
		{"darken", [4]uint8{64, 64, 64, 192}},
		{"lighten", [4]uint8{80, 80, 104, 192}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs are valid premultiplied RGBA samples.
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfaces(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Fatalf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestBlendFilterSurfacesNormalMatchesCompositeOver(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 2, 1))
	blend := image.NewRGBA(image.Rect(0, 0, 2, 1))
	over := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{
		64, 32, 16, 128,
		0, 0, 0, 0,
	}
	b.Pix = []uint8{
		32, 64, 96, 128,
		20, 40, 60, 96,
	}

	blendFilterSurfaces(blend, a, b, "normal")
	compositeFilterSurfaces(over, a, b, "over", [4]float64{})
	for i, want := range over.Pix {
		if got := blend.Pix[i]; got != want {
			t.Fatalf("normal feBlend differs from feComposite over at byte %d: got %d, want %d (blend %v, over %v)", i, got, want, blend.Pix, over.Pix)
		}
	}
}

func TestBlendFilterSurfacesPreservesPremultipliedOutputBounds(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	samples := []struct {
		a, b [4]uint8
	}{
		{[4]uint8{0, 0, 0, 0}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{255, 0, 0, 255}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{0, 128, 0, 128}, [4]uint8{32, 16, 64, 128}},
		{[4]uint8{64, 32, 16, 128}, [4]uint8{32, 64, 96, 128}},
		{[4]uint8{0, 0, 0, 0}, [4]uint8{20, 40, 60, 96}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				a.Pix = append([]uint8(nil), sample.a[:]...)
				b.Pix = append([]uint8(nil), sample.b[:]...)

				blendFilterSurfaces(dst, a, b, mode)
				alpha := dst.Pix[3]
				for channel := 0; channel < 3; channel++ {
					if got := dst.Pix[channel]; got > alpha {
						t.Errorf("sample %d channel %d = %d exceeds alpha %d (pixel %v)", i, channel, got, alpha, dst.Pix)
					}
				}
			}
		})
	}
}

// Source: filter_blend_public_render_pixel_matrix_test.go
// These expected pixels are computed from the W3C blend-mode equations for
// opaque source #cc4d1a and backdrop #336699 in sRGB. Keeping this as a
// public-Render test exercises SVG input resolution, primitive dispatch,
// compositing, and final surface encoding together.
func TestSVGFeBlendAllModesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{204, 77, 26, 255}},
		{"multiply", [4]uint8{41, 31, 16, 255}},
		{"screen", [4]uint8{214, 148, 163, 255}},
		{"overlay", [4]uint8{82, 62, 72, 255}},
		{"darken", [4]uint8{51, 77, 26, 255}},
		{"lighten", [4]uint8{204, 102, 153, 255}},
		{"color-dodge", [4]uint8{255, 146, 170, 255}},
		{"color-burn", [4]uint8{0, 0, 0, 255}},
		{"hard-light", [4]uint8{173, 62, 31, 255}},
		{"soft-light", [4]uint8{89, 78, 104, 255}},
		{"difference", [4]uint8{153, 25, 127, 255}},
		{"exclusion", [4]uint8{173, 117, 148, 255}},
		{"hue", [4]uint8{146, 74, 44, 255}},
		{"saturation", [4]uint8{20, 109, 198, 255}},
		{"color", [4]uint8{187, 60, 9, 255}},
		{"luminosity", [4]uint8{68, 119, 170, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#cc4d1a" result="source"/>
					<feFlood flood-color="#336699" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="%s"/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.mode)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid mode %q: %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.mode, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

// Source: filter_blend_second_input_allocation_failure_test.go
func TestSVGFilterBlendReleasesFirstLinearInputWhenSecondAllocationFailsFromfilterblendsecondinputallocationfailuretestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feBlend",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "mode": "multiply",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 89, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB input conversion fit; the
	// second converted input must fail without leaking the first allocation.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second blend input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed blend = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB blend input allocation failure")
	}

	// sRGB requires no input conversion surfaces and must succeed with the
	// same remaining budget, proving that failed scratch was fully released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-second-input"); err != nil {
		t.Fatalf("sRGB feBlend retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blend retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blend retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB blend retry produced a transparent output pixel")
	}
}

func TestSVGFilterBlendReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feBlend",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "mode": "screen",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{R: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit. The blend
	// output allocation must fail, releasing both converted inputs.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed blend output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed blend output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB blend output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-output"); err != nil {
		t.Fatalf("sRGB feBlend retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blend output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blend output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB blend output retry produced a transparent output pixel")
	}
}

// Source: filter_blend_separable_modes_test.go
func TestBlendSeparableChannelW3CFormulas(t *testing.T) {
	tests := []struct {
		mode          string
		backdrop      float64
		source        float64
		want          float64
	}{
		{"color-dodge", 0.25, 0.75, 1},
		{"color-dodge", 0, 0.4, 0},
		{"color-dodge", 0.4, 1, 1},
		{"color-burn", 0.75, 0.25, 0},
		{"color-burn", 1, 0.4, 1},
		{"color-burn", 0.4, 0, 0},
		{"hard-light", 0.4, 0.25, 0.2},
		{"overlay", 0.4, 0.25, 0.2},
		{"overlay", 0.75, 0.25, 0.625},
		{"hard-light", 0.4, 0.75, 0.7},
		{"overlay", 0.4, 0.75, 0.6},
		{"soft-light", 0.25, 0.75, 0.375},
		{"soft-light", 0.5, 0.25, 0.375},
		{"difference", 0.7, 0.2, 0.5},
		{"exclusion", 0.2, 0.3, 0.38},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s/backdrop=%g/source=%g", tc.mode, tc.backdrop, tc.source), func(t *testing.T) {
			if got := blendSeparableChannel(tc.backdrop, tc.source, tc.mode); got < tc.want-1e-12 || got > tc.want+1e-12 {
				t.Fatalf("blendSeparableChannel(%g, %g, %q) = %.12f, want %.12f", tc.backdrop, tc.source, tc.mode, got, tc.want)
			}
		})
	}
}

func TestBlendSeparableChannelReturnsNormalizedResults(t *testing.T) {
	for _, tc := range []struct {
		mode string
		cb   float64
		cs   float64
		want float64
	}{
		{"color-dodge", 0.5, 0.75, 1},
		{"color-burn", 0.5, 0.25, 0},
		{"difference", 0.25, 0.75, 0.5},
		{"exclusion", 1, 1, 0},
	} {
		if got := blendSeparableChannel(tc.cb, tc.cs, tc.mode); got != tc.want {
			t.Errorf("%s(%g,%g) = %g, want %g", tc.mode, tc.cb, tc.cs, got, tc.want)
		}
	}
}

func TestBlendFilterSurfacesNewModesPreservePremultipliedBounds(t *testing.T) {
	modes := []string{"color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay"}
	samples := [][2][4]uint8{
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{0, 0, 0, 0}, {20, 40, 60, 96}},
		{{255, 0, 0, 255}, {0, 0, 0, 0}},
		{{0, 128, 0, 128}, {32, 16, 64, 128}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(a.Pix, sample[0][:])
				copy(b.Pix, sample[1][:])
				blendFilterSurfaces(dst, a, b, mode)
				if dst.Pix[0] > dst.Pix[3] || dst.Pix[1] > dst.Pix[3] || dst.Pix[2] > dst.Pix[3] {
					t.Errorf("sample %d produced invalid premultiplied pixel %v", i, dst.Pix)
				}
			}
		})
	}
}

// Source: filter_blend_translucent_partial_overlap_render_test.go
func TestSVGBlendTranslucentPartiallyOverlappingInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-translucent-partial-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-translucent-partial-overlap)"/>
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
				assertPixel(x, y, [4]uint8{128, 0, 0, 128}, 3)
			case y == 1 && x >= 3 && x < 5:
				// Half-alpha red over half-alpha blue: premultiplied
				// output is red=.5, blue=.25, alpha=.75.
				assertPixel(x, y, [4]uint8{128, 0, 64, 191}, 4)
			case y == 1 && x >= 5 && x < 7:
				assertPixel(x, y, [4]uint8{0, 0, 128, 128}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside translucent input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_unequal_alpha_overlap_render_test.go
func TestSVGBlendPartiallyOverlappingInputsWithUnequalAlpha(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-unequal-alpha-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.25" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.75" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-unequal-alpha-overlap)"/>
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
				assertPixel(x, y, [4]uint8{64, 0, 0, 64}, 3)
			case y == 1 && x >= 3 && x < 5:
				// 25%-alpha red over 75%-alpha blue:
				// R=.25, B=.75*(1-.25)=.5625, A=.25+.75*.75=.8125.
				assertPixel(x, y, [4]uint8{64, 0, 143, 207}, 4)
			case y == 1 && x >= 5 && x < 7:
				assertPixel(x, y, [4]uint8{0, 0, 191, 191}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside unequal-alpha input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Consolidated background-input coverage for the same SVG filter primitive.
// --- Consolidated from background_blend_default_linear_rgb_modes_test.go ---
func TestFeBlendBackdropInputsDefaultToLinearRGBForEveryMode(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	render := func(t *testing.T, mode, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="backdrop-mode" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="` + mode + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#backdrop-mode)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend mode %q with filter attributes %q: %v", mode, filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			defaultOutput := render(t, mode, "")
			explicitLinear := render(t, mode, `color-interpolation-filters="linearRGB"`)
			explicitSRGB := render(t, mode, `color-interpolation-filters="sRGB"`)
			if defaultOutput != explicitLinear {
				t.Fatalf("default %s backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", mode, defaultOutput, explicitLinear)
			}
			if defaultOutput == explicitSRGB {
				t.Fatalf("default %s backdrop feBlend output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", mode, defaultOutput)
			}
		})
	}
}

// --- Consolidated from background_blend_default_linear_rgb_test.go ---
func TestFeBlendBackgroundInputsDefaultToLinearRGB(t *testing.T) {
	render := func(t *testing.T, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="default-backdrop" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#default-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend with filter attributes %q: %v", filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	defaultOutput := render(t, "")
	explicitLinear := render(t, `color-interpolation-filters="linearRGB"`)
	explicitSRGB := render(t, `color-interpolation-filters="sRGB"`)
	if defaultOutput != explicitLinear {
		t.Fatalf("default backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", defaultOutput, explicitLinear)
	}
	if defaultOutput == explicitSRGB {
		t.Fatalf("default backdrop feBlend output unexpectedly matches sRGB: %v", defaultOutput)
	}
}

// --- Consolidated from background_blend_dual_input_order_test.go ---
func TestFeBlendPreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) (uint8, uint8, uint8, uint8) {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend-backdrop">
					<feBlend in="` + first + `" in2="` + second + `" mode="normal"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feBlend inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got.R, got.G, got.B, got.A
	}

	imageOverAlpha := render(t, "BackgroundImage", "BackgroundAlpha")
	alphaOverImage := render(t, "BackgroundAlpha", "BackgroundImage")

	if imageOverAlpha == alphaOverImage {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha feBlend inputs produced identical pixels: %#v", imageOverAlpha)
	}
	if imageOverAlpha[0] <= alphaOverImage[0] {
		t.Fatalf("input order did not preserve BackgroundImage contribution: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
	if imageOverAlpha[3] == 0 || alphaOverImage[3] == 0 {
		t.Fatalf("feBlend produced transparent output for backdrop inputs: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
}

// --- Consolidated from background_blend_linear_rgb_named_result_chain_test.go ---
func TestFeBlendLinearRGBNamedBackdropResultCanFeedAnotherBlend(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="linear-backdrop-chain" color-interpolation-filters="` + colorSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="screen" result="first-backdrop"/>
					<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#linear-backdrop-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render chained backdrop feBlend with %s: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	if srgb[3] == 0 || linear[3] == 0 {
		t.Fatalf("chained backdrop output unexpectedly transparent: sRGB=%v linearRGB=%v", srgb, linear)
	}
	if srgb == linear {
		t.Fatalf("linearRGB was not applied across named-result feBlend chain: both outputs=%v", srgb)
	}
	if linear[0] == 0 && linear[1] == 0 && linear[2] == 0 {
		t.Fatalf("linearRGB named-result chain produced black output: %v", linear)
	}
}

// --- Consolidated from background_blend_linear_rgb_output_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBOutputAllocationFailureReleasesAllSurfaces(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 90, B: 30, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after final feBlend allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after final linearRGB feBlend allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("failed linearRGB feBlend mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed linearRGB feBlend = %v, want empty", budget.filterStack)
	}

	// Retry with sufficient capacity and verify that the same backdrop remains usable.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB feBlend retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB feBlend retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful linearRGB feBlend retry did not publish output")
	}
}

// --- Consolidated from background_blend_linear_rgb_refresh_after_failure_test.go ---
func TestFeBlendLinearRGBRefreshesChangedBackdropAfterOutputAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha plus both linearRGB conversion surfaces consume twelve
	// pixels. The final feBlend output allocation must fail at this baseline.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("initial linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed blend = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed blend = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha before retrying in the same scope.
	// The retry must derive both BackgroundImage and BackgroundAlpha afresh.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh"); err != nil {
		t.Fatalf("linearRGB feBlend retry after backdrop mutation: %v", err)
	}
	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.G <= got.R || got.G <= got.B {
		t.Fatalf("linearRGB feBlend retry output = %#v, want visible green from refreshed backdrop", got)
	}
	if budget.usedPixels != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("state after successful retry: pixels=%d filter=%v, want zero/empty",
			budget.usedPixels, budget.filterStack)
	}
	if budget.background != background {
		t.Fatal("linearRGB feBlend retry replaced caller Background context")
	}
}

// --- Consolidated from background_blend_linear_rgb_second_input_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBSecondInputAllocationFailureReleasesFirst(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 150, G: 80, B: 25, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 170, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 35, G: 65, B: 95, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 210, G: 40, B: 75, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha materialization and the first linearRGB conversion each
	// need four pixels. Leave room for exactly those two allocations.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 5, G: 9, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after second input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after second linearRGB input allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("second-input allocation failure mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after second input allocation failure = %v, want empty", budget.filterStack)
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB feBlend retry after second input allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish feBlend output")
	}
}

// --- Consolidated from background_blend_named_result_backdrop_chain_test.go ---
func TestFeBlendNamedResultCanFeedAnotherBackdropBlend(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-chain">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal" result="first-backdrop"/>
				<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-chain)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render chained feBlend backdrop graph: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("chained feBlend output = %#v, want non-transparent red backdrop-derived output without SourceGraphic blue", got)
	}
}

func TestFilterNeedsSourceGraphicForNamedResultBackdropBlendChain(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "result": "first-backdrop",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "first-backdrop", "in2": "BackgroundAlpha",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("named-result/backdrop-only feBlend chain should not require SourceGraphic")
	}
}

// --- Consolidated from background_blend_primitive_color_interpolation_override_test.go ---
func TestFeBlendPrimitiveColorInterpolationOverridesFilter(t *testing.T) {
	render := func(t *testing.T, filterSpace, primitiveSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend" color-interpolation-filters="` + filterSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply" color-interpolation-filters="` + primitiveSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render filter space %q with primitive space %q: %v", filterSpace, primitiveSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	primitiveSRGB := render(t, "linearRGB", "sRGB")
	filterSRGB := render(t, "sRGB", "sRGB")
	if primitiveSRGB != filterSRGB {
		t.Fatalf("primitive sRGB override = %v, filter sRGB baseline = %v", primitiveSRGB, filterSRGB)
	}

	primitiveLinear := render(t, "sRGB", "linearRGB")
	filterLinear := render(t, "linearRGB", "linearRGB")
	if primitiveLinear != filterLinear {
		t.Fatalf("primitive linearRGB override = %v, filter linearRGB baseline = %v", primitiveLinear, filterLinear)
	}

	if primitiveSRGB == primitiveLinear {
		t.Fatalf("fixture does not distinguish primitive sRGB %v from linearRGB %v", primitiveSRGB, primitiveLinear)
	}
}

// --- Consolidated from background_blend_two_input_regression_test.go ---
func TestFeBlendCanConsumeBackgroundImageAndBackgroundAlphaWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feBlend with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 {
		t.Fatalf("feBlend output = %#v, want non-transparent backdrop-derived output", got)
	}
	if got.R <= got.B {
		t.Fatalf("feBlend output = %#v, want red-dominant result from BackgroundImage", got)
	}
}

func TestFilterNeedsSourceGraphicForBlendOnlyWhenOneInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feBlend should not require SourceGraphic")
	}

	sourceInput := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "SourceGraphic"}},
	}}
	if !filterNeedsSourceGraphic(sourceInput) {
		t.Fatal("feBlend with SourceGraphic as its second input must require SourceGraphic")
	}
}

// --- Consolidated from background_alpha_repeated_feBlend_named_result_chain_test.go ---
func TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot(t *testing.T) {
	tests := []struct {
		name       string
		alpha      uint8
		modes      []string
		wantOpaque bool
	}{
		{
			name:       "semi-transparent backdrop",
			alpha:      128,
			modes:      []string{"screen", "multiply", "lighten"},
			wantOpaque: true,
		},
		{
			name:       "fully transparent backdrop",
			alpha:      0,
			modes:      []string{"normal", "darken", "screen"},
			wantOpaque: true,
		},
	}

	buildFilter := func(modes []string, useNamedAlpha bool) *svgNode {
		filter := &svgNode{name: "filter", attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "1", "height": "1",
		}}
		alphaInput := "BackgroundAlpha"
		if useNamedAlpha {
			filter.children = append(filter.children, &svgNode{name: "feOffset", attrs: map[string]string{
				"in": "BackgroundAlpha", "dx": "0", "dy": "0", "result": "alpha-snapshot",
			}})
			alphaInput = "alpha-snapshot"
		}
		previous := "SourceGraphic"
		for i, mode := range modes {
			result := ""
			if i != len(modes)-1 {
				result = []string{"blend-one", "blend-two"}[i]
			}
			attrs := map[string]string{"in": previous, "in2": alphaInput, "mode": mode}
			if result != "" {
				attrs["result"] = result
			}
			filter.children = append(filter.children, &svgNode{name: "feBlend", attrs: attrs})
			if result != "" {
				previous = result
			}
		}
		return filter
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 1, 1)
			backdrop := image.NewRGBA(bounds)
			backdrop.SetRGBA(0, 0, color.RGBA{R: 220, G: 40, B: 10, A: tt.alpha})
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "blue",
			}}

			render := func(filter *svgNode) *image.RGBA {
				t.Helper()
				budget := &temporarySurfaceBudget{
					background: &backgroundContext{
						mode: enableBackgroundNew, available: true, surface: backdrop,
					},
					usedPixels: maxTemporarySurfacePixels - 16,
					filterStack: make(map[string]bool),
				}
				dst := image.NewRGBA(bounds)
				err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
					map[string]*svgNode{"f": filter}, make(map[string]bool),
					make(map[string]bool), budget, "f")
				if err != nil {
					t.Fatalf("apply filter: %v", err)
				}
				if got := budget.usedPixels; got != maxTemporarySurfacePixels-16 {
					t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d",
						got, maxTemporarySurfacePixels-16)
				}
				if len(budget.filterStack) != 0 {
					t.Fatalf("filter recursion stack after filter = %v, want empty", budget.filterStack)
				}
				return dst
			}

			repeated := render(buildFilter(tt.modes, false))
			snapshotted := render(buildFilter(tt.modes, true))
			if !bytes.Equal(repeated.Pix, snapshotted.Pix) {
				t.Fatalf("repeated BackgroundAlpha chain = %v, named snapshot chain = %v",
					repeated.Pix, snapshotted.Pix)
			}
			if tt.wantOpaque && repeated.RGBAAt(0, 0).A == 0 {
				t.Fatal("feBlend named-result chain produced no visible output")
			}
		})
	}
}
