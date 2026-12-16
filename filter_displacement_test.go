package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"testing"
)

// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_map_axis_test.go
func TestDisplacementMapUsesIndependentSelectedChannelsForAxes(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x + 10*y), A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// R=0 selects a -1 horizontal displacement; G=255 selects +1 vertically.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 0, G: 255, B: 128, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 20, A: 255}) {
		t.Fatalf("center pixel = %#v, want source pixel at (0,2)", got)
	}
}

func TestDisplacementMapNegativeScaleReversesDisplacement(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	for x := 0; x < 3; x++ {
		source.SetRGBA(x, 0, color.RGBA{R: uint8(x * 80), A: 255})
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, -2, 0, 3)

	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 0, A: 255}) {
		t.Fatalf("center pixel with negative scale = %#v, want source pixel at (0,0)", got)
	}
}

// Source: filter_displacement_map_boundary_test.go
func TestDisplacementMapOutsideSourceSurfaceProducesTransparentSamples(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	displacement := image.NewRGBA(source.Bounds())
	for x := 0; x < 3; x++ {
		displacement.SetRGBA(x, 0, color.RGBA{R: 255, G: 128, A: 255})
	}
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(0, 0); got.G < 240 || got.A < 240 {
		t.Fatalf("left output = %#v, want source green displaced into the first pixel", got)
	}
	if got := dst.RGBAAt(1, 0); got.B < 240 || got.A < 240 {
		t.Fatalf("middle output = %#v, want source blue displaced into the middle pixel", got)
	}
	if got := dst.RGBAAt(2, 0); got.A != 0 {
		t.Fatalf("right output = %#v, want transparent when displaced source coordinate is outside", got)
	}
}

func TestDisplacementMapMissingMapPixelsUseTransparentBlackChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	// Only the first destination pixel has a displacement-map sample.
	displacement := image.NewRGBA(image.Rect(0, 0, 1, 1))
	displacement.SetRGBA(0, 0, color.RGBA{R: 128, G: 128, A: 255})
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(1, 0); got.A != 0 {
		t.Fatalf("pixel without map input = %#v, want transparent source sample after transparent-black map displacement", got)
	}
}

// Source: filter_displacement_map_channel_matrix_test.go
func TestDisplacementMapSupportsEveryChannelSelector(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	tests := []struct {
		name    string
		channel int
		mapping color.RGBA
		yChannel int
		want    color.RGBA
	}{
		{name: "red", channel: 0, yChannel: 1, mapping: color.RGBA{R: 255, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "green", channel: 1, yChannel: 2, mapping: color.RGBA{R: 128, G: 255, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "blue", channel: 2, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 255, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "alpha", channel: 3, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for x := 0; x < 3; x++ {
				mapImage.SetRGBA(x, 0, tt.mapping)
			}
			got := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(got, source, mapImage, 2, tt.channel, tt.yChannel)
			if pixel := got.RGBAAt(0, 0); pixel != tt.want {
				t.Fatalf("selected channel %d produced %#v, want %#v", tt.channel, pixel, tt.want)
			}
		})
	}
}

func TestDisplacementMapUnpremultipliesPartiallyTransparentMapChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		// Store a straight-red value of 255 at alpha 128. image.RGBA
		// premultiplies it internally; the selector must recover 255.
		mapImage.Set(x, 0, color.NRGBA{R: 255, G: 128, A: 128})
	}

	got := image.NewRGBA(image.Rect(0, 0, 3, 1))
	displacementMapRGBA(got, source, mapImage, 2, 0, 1)
	if pixel := got.RGBAAt(0, 0); pixel != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("partially transparent map sample = %#v, want +1px green source sample", pixel)
	}
}

// Source: filter_displacement_map_channel_precision_test.go
func TestDisplacementMapUnpremultipliesLowAlphaChannelsBeforeSelection(t *testing.T) {
	tests := []struct {
		name       string
		premulR    uint8
		alpha      uint8
		wantSource int
	}{
		{name: "low alpha half-step remains fractional", premulR: 1, alpha: 2, wantSource: 1},
		{name: "fully saturated at low alpha", premulR: 2, alpha: 2, wantSource: 2},
		{name: "zero premultiplied channel remains zero", premulR: 0, alpha: 2, wantSource: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
				source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
				source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
			}

			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					i := mapImage.PixOffset(x, y)
					// Write a valid premultiplied RGBA tuple directly so the
					// low-alpha quantization boundary is explicit and repeatable.
					mapImage.Pix[i] = tt.premulR
					mapImage.Pix[i+1] = 1
					mapImage.Pix[i+2] = 0
					mapImage.Pix[i+3] = tt.alpha
				}
			}

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

			var want color.RGBA
			switch tt.wantSource {
			case 2:
				want = color.RGBA{B: 255, A: 255}
			case 0:
				want = color.RGBA{R: 255, A: 255}
			default:
				want = color.RGBA{G: 255, A: 255}
			}
			if got := dst.RGBAAt(1, 0); got != want {
				t.Errorf("center pixel = %#v, want %#v", got, want)
			}
		})
	}
}

func TestDisplacementMapAlphaSelectorKeepsPremultipliedAlphaValue(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, -1, 3, 1))
	for y := -1; y < 1; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		i := mapImage.PixOffset(x, 0)
		mapImage.Pix[i] = 1
		mapImage.Pix[i+1] = 1
		mapImage.Pix[i+3] = 128
	}

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	displacementMapRGBA(dst, source, mapImage, 2, 3, 1)
	// The A selector reads 128 directly; it is not unpremultiplied.
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 254, B: 1, A: 255}) {
		t.Fatalf("alpha channel selection = %#v, want green sample from near-neutral G and A selector", got)
	}
}


func TestDisplacementMapLinearRGBConvertsMapChannelsBeforeSelection(t *testing.T) {
	newSource := func() *image.RGBA {
		source := image.NewRGBA(image.Rect(0, 0, 3, 2))
		for y := 0; y < 2; y++ {
			source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
			source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
			source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
		}
		return source
	}

	t.Run("sRGB map channel", func(t *testing.T) {
		mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
		for y := 0; y < 2; y++ {
			for x := 0; x < 3; x++ {
				mapImage.SetRGBA(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
			}
		}
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		displacementMapRGBA(dst, newSource(), mapImage, 2, 0, 3)
		got := dst.RGBAAt(1, 0)
		if got.G < 250 || got.R > 2 || got.B > 2 || got.A < 250 {
			t.Fatalf("sRGB map sample = %#v, want the near-neutral green source pixel", got)
		}
	})

	for _, alpha := range []uint8{255, 128} {
		t.Run(fmt.Sprintf("linearRGB map channel alpha=%d", alpha), func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					mapImage.SetNRGBA(x, y, color.NRGBA{R: 128, G: 128, B: 128, A: alpha})
				}
			}
			linearMap := image.NewRGBA(mapImage.Bounds())
			convertFilterSurfaceColorSpace(linearMap, mapImage, true)

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, newSource(), linearMap, 2, 0, 3)
			got := dst.RGBAAt(1, 0)
			// 128/255 sRGB converts to about 0.216 linear light. With
			// scale=2 this samples about 0.568px to the left of x=1,
			// blending the red and green source pixels in premultiplied space.
			if got.R < 140 || got.R > 150 || got.G < 105 || got.G > 115 ||
				got.B > 2 || got.A < 250 {
				t.Fatalf("linearRGB map sample = %#v, want an opaque red/green blend near (145,110)", got)
			}
		})
	}
}

// Source: filter_displacement_map_color_space_test.go
func TestSVGDisplacementMapColorInterpolationAppliesToIn2(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"
				color-interpolation-filters="` + colorSpace + `">
				<feFlood flood-color="#808080" x="0" y="0" width="8" height="4" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="4"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" y="0" width="2" height="4" fill="#ff0000"/>
				<rect x="2" y="0" width="2" height="4" fill="#00ff00"/>
				<rect x="4" y="0" width="2" height="4" fill="#0000ff"/>
				<rect x="6" y="0" width="2" height="4" fill="#ffffff"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render(%s): %v", colorSpace, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	sRGB := render("sRGB")
	linearRGB := render("linearRGB")
	if len(sRGB) != len(linearRGB) {
		t.Fatalf("rendered buffers differ in length: sRGB=%d linearRGB=%d", len(sRGB), len(linearRGB))
	}
	different := false
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("mid-gray displacement map should produce different sampling under sRGB and linearRGB because only in2 is converted")
	}
}

// Source: filter_displacement_map_diagonal_sampling_test.go
func TestDisplacementMapFractionalDiagonalBlendsFourNeighbors(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 3))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	source.SetRGBA(2, 1, color.RGBA{G: 255, A: 255})
	source.SetRGBA(1, 2, color.RGBA{B: 255, A: 255})
	source.SetRGBA(2, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 128, G: 128, B: 128, A: 255}
	if got != want {
		t.Fatalf("diagonal half-pixel sample = %#v, want %#v (equal four-neighbor blend)", got, want)
	}
}

func TestDisplacementMapFractionalDiagonalBlendsTransparentCorner(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(1, 1, 2, 2))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 64, A: 64}
	if got != want {
		t.Fatalf("diagonal transparent-corner sample = %#v, want %#v (one quarter opaque red)", got, want)
	}
}

// Source: filter_displacement_map_first_primitive_omitted_in2_render_test.go
func TestSVGDisplacementMapFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
 render := func(in2 string) []byte {
  second := ""
  if in2 != "" { second = ` in2="` + in2 + `"` }
  source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
   <defs><filter id="displacement-first" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" color-interpolation-filters="sRGB">
    <feDisplacementMap in="SourceGraphic"` + second + ` scale="4" xChannelSelector="R" yChannelSelector="G"/>
   </filter></defs>
   <g filter="url(#displacement-first)">
    <rect width="2" height="4" fill="red"/>
    <rect x="2" width="2" height="4" fill="lime"/>
    <rect x="4" width="2" height="4" fill="blue"/>
    <rect x="6" width="2" height="4" fill="white"/>
   </g>
  </svg>`
  img, err := Render([]byte(source), Options{Width: 8, Height: 4})
  if err != nil { t.Fatalf("Render() error = %v", err) }
  return append([]byte(nil), img.Pix...)
 }
 implicit, explicit := render(""), render("SourceGraphic")
 if !bytes.Equal(implicit, explicit) {
  t.Fatal("first feDisplacementMap with omitted in2 must match explicit SourceGraphic input")
 }
}

// Source: filter_displacement_map_fractional_render_test.go
func TestSVGDisplacementMapHalfPixelUsesBilinearInterpolation(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="half-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#half-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 0)
	if got.R > 10 || got.G < 115 || got.G > 140 || got.B < 115 || got.B > 140 || got.A < 245 {
		t.Fatalf("half-pixel sample = %#v, want opaque ~50%% green + ~50%% blue", got)
	}
}

func TestSVGDisplacementMapFractionalSampleBlendsTransparentEdge(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="fractional-edge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#fractional-edge)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(2, 0)
	// Sampling at x=2.5 combines the last opaque blue pixel with transparent
	// space outside the source bounds; premultiplied blue and alpha are halved.
	if got.R > 10 || got.G > 10 || got.B < 115 || got.B > 140 || got.A < 115 || got.A > 140 {
		t.Fatalf("fractional edge sample = %#v, want half-alpha blue", got)
	}
}

// Source: filter_displacement_map_input_region_render_test.go
func TestSVGDisplacementMapOmittedInputWithDisjointMapRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="displacement-map-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="6" y="1" width="2" height="2" result="map"/>
				<feFlood flood-color="blue" x="1" y="1" width="2" height="2"/>
				<feDisplacementMap in2="map" scale="0"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#displacement-map-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("displacement source at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside displacement source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_map_input_union_subregion_test.go
func TestSVGFilterDisplacementMapDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{
		"source": image.Rect(1, 1, 3, 3),
		"map":    image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "source",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want union %v", got, want)
	}
}

func TestSVGFilterDisplacementMapEmptyNamedInputKeepsOtherInputRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(4, 1, 6, 3)
	named := map[string]image.Rectangle{
		"empty": image.Rectangle{},
		"map":   image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "empty",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(8, 2, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want non-empty input region %v", got, want)
	}
}

// Source: filter_displacement_map_interpolation_test.go
func TestDisplacementMapFractionalOffsetUsesBilinearSampling(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{B: 255, A: 255})
		for x := 0; x < 2; x++ {
			displacement.SetRGBA(x, y, color.RGBA{R: 191, G: 128, A: 255})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	got := dst.RGBAAt(0, 0)
	if got.R < 110 || got.R > 145 || got.B < 110 || got.B > 145 || got.A < 245 {
		t.Fatalf("fractional displacement output = %#v, want opaque bilinear red/blue blend", got)
	}
}

func TestDisplacementMapUnpremultipliesLowAlphaMapChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 32, G: 64, B: 96, A: 128})
			// Stored premultiplied channel values 64/128 represent an
			// unpremultiplied channel value of 127.5, i.e. neutral 0.5.
			displacement.SetRGBA(x, y, color.RGBA{R: 64, G: 64, A: 128})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 4, 0, 1)

	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			got := dst.RGBAAt(x, y)
			want := source.RGBAAt(x, y)
			if displacementTestAbsInt(int(got.R)-int(want.R)) > 1 ||
				displacementTestAbsInt(int(got.G)-int(want.G)) > 1 ||
				displacementTestAbsInt(int(got.B)-int(want.B)) > 1 ||
				displacementTestAbsInt(int(got.A)-int(want.A)) > 1 {
				t.Fatalf("low-alpha neutral map output (%d,%d) = %#v, want approximately %#v", x, y, got, want)
			}
		}
	}
}

func displacementTestAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Source: filter_displacement_map_linear_rgb_allocation_failure_test.go
func TestSVGFilterDisplacementMapReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDisplacementMap",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 71, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB conversion fit; the second
	// converted displacement-map input allocation must fail.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"displacement-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second displacement input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement map = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB displacement input allocation failure")
	}

	// sRGB needs no conversion scratch surfaces, so the same remaining budget
	// is sufficient and proves the first failed allocation was fully rolled back.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-second-input"); err != nil {
		t.Fatalf("sRGB feDisplacementMap retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB displacement retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB displacement retry output pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterDisplacementMapReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDisplacementMap",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit; the output
	// allocation must fail and release both conversion surfaces.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"displacement-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed displacement output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB displacement output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-output"); err != nil {
		t.Fatalf("sRGB displacement retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB displacement output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB displacement output retry pixel = %#v, want opaque red", got)
	}
}

// Source: filter_displacement_map_map_subregion_render_test.go
func TestSVGDisplacementMapUsesTransparentSamplesOutsideMapSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="map-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#ff8080" x="1" y="0" width="1" height="3" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="0" y="0" width="3" height="3"/>
			</filter>
		</defs>
		<g filter="url(#map-subregion)">
			<rect x="0" y="0" width="1" height="3" fill="red"/>
			<rect x="1" y="0" width="1" height="3" fill="lime"/>
			<rect x="2" y="0" width="1" height="3" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Outside the map subregion the map is transparent black: R=0 gives
	// -1px X displacement. Inside it, R=255 gives +1px X displacement.
	// The in-region G=128 keeps Y neutral; outside, transparent black also
	// shifts Y by -1px, but each source column is constant across all rows.
	cases := []struct {
		x    int
		want [3]uint8
	}{
		{x: 1, want: [3]uint8{0, 0, 255}},
		{x: 2, want: [3]uint8{0, 255, 0}},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 1)
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] || got.A < 245 {
			t.Errorf("pixel at (%d,1) = %#v, want opaque RGB(%d,%d,%d)", tc.x, got, tc.want[0], tc.want[1], tc.want[2])
		}
	}
	if got := img.RGBAAt(0, 1); got.A != 0 {
		t.Errorf("pixel at (0,1) = %#v, want transparent after sampling outside SourceGraphic", got)
	}
}

// Source: filter_displacement_map_named_inputs_render_test.go
func TestSVGDisplacementMapSignedOffsetsWithNamedInputs(t *testing.T) {
	tests := []struct {
		name      string
		mapColor  string
		want      [3]uint8
	}{
		{name: "positive offset samples right", mapColor: "red", want: [3]uint8{0, 0, 255}},
		{name: "negative offset samples left", mapColor: "black", want: [3]uint8{255, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="named-displacement" filterUnits="userSpaceOnUse"
						x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
						<feOffset in="SourceGraphic" dx="0" dy="0" result="source"/>
						<feFlood flood-color="` + tt.mapColor + `" result="map"/>
						<feDisplacementMap in="source" in2="map" scale="2"
							xChannelSelector="R" yChannelSelector="A"/>
					</filter>
				</defs>
				<g filter="url(#named-displacement)">
					<rect x="0" y="0" width="1" height="3" fill="red"/>
					<rect x="1" y="0" width="1" height="3" fill="lime"/>
					<rect x="2" y="0" width="1" height="3" fill="blue"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			if got.R != tt.want[0] || got.G != tt.want[1] || got.B != tt.want[2] || got.A < 250 {
				t.Fatalf("center pixel = %#v, want opaque RGB(%d,%d,%d)", got, tt.want[0], tt.want[1], tt.want[2])
			}
		})
	}
}

// Source: filter_displacement_map_nonzero_sampling_test.go
func TestDisplacementMapRGBChannelProducesPositiveAndNegativeOffsets(t *testing.T) {
	tests := []struct {
		name       string
		mapColor   color.RGBA
		wantSource int
	}{
		{name: "positive red channel offset", mapColor: color.RGBA{R: 255, G: 128, B: 128, A: 255}, wantSource: 2},
		{name: "negative red channel offset", mapColor: color.RGBA{R: 0, G: 128, B: 128, A: 255}, wantSource: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
				source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
				source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
			}

			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for y := 0; y < 1; y++ {
				for x := 0; x < 3; x++ {
					mapImage.SetRGBA(x, y, tt.mapColor)
				}
			}

			got := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(got, source, mapImage, 2, 0, 1)

			want := [3]color.RGBA{
				{},
				{},
				{},
			}
			wantColor := []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			}
			for y := 0; y < 1; y++ {
				for x := 0; x < 3; x++ {
					sourceX := x + 1
					if tt.wantSource == 0 {
						sourceX = x - 1
					}
					if sourceX >= 0 && sourceX < 3 {
						want[x] = wantColor[sourceX]
					} else {
						want[x] = color.RGBA{}
					}
					if pixel := got.RGBAAt(x, y); pixel != want[x] {
						t.Errorf("pixel (%d,%d) = %#v, want source sample at x=%d: %#v", x, y, pixel, sourceX, want[x])
					}
				}
			}
		})
	}
}

func TestDisplacementMapAlphaSelectorUsesMapAlpha(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})
	for y := 1; y < 2; y++ { for x := 0; x < 3; x++ { source.SetRGBA(x, y, source.RGBAAt(x, 0)) } }

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	}
	got := image.NewRGBA(image.Rect(0, 0, 3, 1))
	// A=255 yields +1px with scale=2; G=128 is effectively zero.
	displacementMapRGBA(got, source, mapImage, 2, 3, 1)

	if pixel := got.RGBAAt(0, 0); pixel != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("alpha-selected displacement pixel = %#v, want green source pixel", pixel)
	}
	if pixel := got.RGBAAt(2, 0); pixel != (color.RGBA{}) {
		t.Fatalf("alpha-selected edge pixel = %#v, want transparent", pixel)
	}
}

// Source: filter_displacement_map_omitted_in2_previous_result_render_test.go
func TestSVGDisplacementMapOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	render := func(in2 string) []byte {
		secondInput := ""
		if in2 != "" { secondInput = ` in2="` + in2 + `"` }
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
			<defs><filter id="displacement-default" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" color-interpolation-filters="sRGB">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic"` + secondInput + ` scale="2" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g filter="url(#displacement-default)">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="lime"/>
				<rect x="4" width="2" height="4" fill="blue"/>
			</g>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 6, Height: 4})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	implicit := render("")
	explicit := render("map")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feDisplacementMap with omitted in2 must match explicit reference to previous feFlood result")
	}
}

// Source: filter_displacement_map_partial_alpha_render_test.go
func TestSVGDisplacementMapUnpremultipliesPartialAlphaMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="partial-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" flood-opacity="0.5" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#partial-alpha-displacement)">
			<rect x="0" y="0" width="1" height="2" fill="red"/>
			<rect x="1" y="0" width="1" height="2" fill="lime"/>
			<rect x="2" y="0" width="1" height="2" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The map's stored premultiplied red is about 128 at alpha 128.
	// SVG channel selection uses the unpremultiplied red value (255),
	// yielding +1px; alpha remains 128 and therefore gives zero Y offset.
	got := img.RGBAAt(0, 0)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("displaced pixel = %#v, want opaque green source pixel at x=1", got)
	}
}

// Source: filter_displacement_map_primitive_region_render_test.go
func TestSVGDisplacementMapClipsOutputToPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="displacement-output-region" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="1" y="1" width="1" height="1"/>
			</filter>
		</defs>
		<g filter="url(#displacement-output-region)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got := img.RGBAAt(x, y)
			if x == 1 && y == 1 {
				if got.R < 245 || got.G < 155 || got.G > 175 || got.B > 10 || got.A < 245 {
					t.Errorf("primitive-region pixel = %#v, want opaque orange sampled from (2,2)", got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGDisplacementMapTransparentMapPixelUsesZeroChannels(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="transparent-map-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="opaque-map"/>
				<feFlood flood-color="red" flood-opacity="0" x="1" y="1" width="1" height="1" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#transparent-map-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At (1,1), alpha is zero, so both selected channels are zero.
	// scale=2 therefore samples one pixel up and left: the red source pixel.
	got := img.RGBAAt(1, 1)
	if got.R < 245 || got.G > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque red sampled from (0,0)", got)
	}
}

// Source: filter_displacement_map_primitive_subregion_render_test.go
func TestSVGDisplacementMapOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feDisplacementMap in="SourceGraphic" in2="SourceGraphic" scale="2"
				xChannelSelector="R" yChannelSelector="G" x="3" y="1" width="2" height="3"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	inside := false
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 3 && x < 5 && y >= 1 && y < 4 {
				if got.A > 0 {
					inside = true
				}
				continue
			}
			if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
	if !inside {
		t.Fatal("displacement map produced no output inside primitive subregion")
	}
}

// Source: filter_displacement_map_render_test.go
func TestSVGDisplacementMapUsesSelectedChannelsForIndependentAxes(t *testing.T) {
	const artwork = `<g>
		<rect x="0" y="0" width="1" height="1" fill="#ff0000"/>
		<rect x="1" y="0" width="1" height="1" fill="#00ff00"/>
		<rect x="2" y="0" width="1" height="1" fill="#0000ff"/>
		<rect x="0" y="1" width="1" height="1" fill="#ffff00"/>
		<rect x="1" y="1" width="1" height="1" fill="#00ffff"/>
		<rect x="2" y="1" width="1" height="1" fill="#ff00ff"/>
		<rect x="0" y="2" width="1" height="1" fill="#808080"/>
		<rect x="1" y="2" width="1" height="1" fill="#c0c0c0"/>
		<rect x="2" y="2" width="1" height="1" fill="#404040"/>
	</g>`

	render := func(withFilter bool) *image.RGBA {
		filter := ""
		if withFilter {
			filter = `<defs><filter id="shift" x="0" y="0" width="3" height="3" filterUnits="userSpaceOnUse">
				<feFlood flood-color="#ff0000" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2" xChannelSelector="R" yChannelSelector="A"/>
			</filter></defs>`
		}
		target := artwork
		if withFilter {
			target = `<g filter="url(#shift)">` + artwork + `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">` + filter + target + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 3
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(withFilter=%t): %v", withFilter, err)
		}
		return img
	}

	plain := render(false)
	displaced := render(true)
	if got, want := displaced.RGBAAt(1, 1), plain.RGBAAt(2, 2); got != want {
		t.Fatalf("displaced center pixel = %#v, want source pixel at (2,2): %#v", got, want)
	}
}


func TestSVGDisplacementMapTurbulenceUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" style="` + rootStyle + `">
			<defs><filter id="combined" style="` + filterStyle + `">
				<feTurbulence type="fractalNoise" baseFrequency="0.19 0.13" numOctaves="2" seed="41" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#combined)"><rect x="0" width="4" height="16" fill="#d02020"/><rect x="4" width="4" height="16" fill="#20d040"/><rect x="8" width="4" height="16" fill="#2040d0"/><rect x="12" width="4" height="16" fill="#e0c020"/></g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition sRGB despite conflicting target style")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition linearRGB despite conflicting target style")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("sRGB and linearRGB displacement chains should produce different pixels for non-uniform source content")
	}
}


func TestSVGColorMatrixDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="matrix-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.2  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#matrix-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("matrix-generated displacement map should produce different pixels in sRGB and linearRGB")
	}
}


func TestSVGComponentTransferDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="transfer-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.15  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="matrix-map"/>
				<feComponentTransfer in="matrix-map" result="map">
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="identity"/>
					<feFuncB type="identity"/>
					<feFuncA type="identity"/>
				</feComponentTransfer>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="6" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#transfer-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("component-transfer-generated displacement map should differ between sRGB and linearRGB")
	}
}

// Source: filter_displacement_map_scale_render_test.go
func TestDisplacementMapNegativeScaleReversesSelectedOffset(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 5, 3))
	for x, c := range []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
		{R: 255, G: 255, A: 255},
		{R: 255, B: 255, A: 255},
	} {
		for y := 0; y < 3; y++ { source.SetRGBA(x, y, c) }
	}
	mapImage := image.NewRGBA(source.Bounds())
	for x := 0; x < 5; x++ {
		for y := 0; y < 3; y++ { mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 128, A: 255}) }
	}

	positive := image.NewRGBA(source.Bounds())
	negative := image.NewRGBA(source.Bounds())
	displacementMapRGBA(positive, source, mapImage, 2, 0, 1)
	displacementMapRGBA(negative, source, mapImage, -2, 0, 1)

	if got := positive.RGBAAt(2, 1); got != source.RGBAAt(3, 1) {
		t.Fatalf("positive scale sample = %#v, want source x=3 %#v", got, source.RGBAAt(3, 0))
	}
	if got := negative.RGBAAt(2, 1); got != source.RGBAAt(1, 1) {
		t.Fatalf("negative scale sample = %#v, want source x=1 %#v", got, source.RGBAAt(1, 0))
	}
}

func TestDisplacementMapMaximumScaleClipsSamplesOutsideSource(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	mapImage := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, A: 255})
		}
	}

	// The parser's viewport-derived maximum is 4 * max(width,height) = 12.
	// At this scale the selected positive displacement sends every sample
	// outside the small source surface, which must resolve to transparent.
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 12, 0, 1)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("maximum-scale sample at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_map_scale_validation_test.go
func TestParseDisplacementMapScaleViewportBoundary(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	for _, scale := range []string{"12", "-12"} {
		t.Run("accepted "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if got, _, _, err := parseDisplacementMap(node, bounds); err != nil || got == 0 {
				t.Fatalf("parseDisplacementMap(scale=%q) = %v, error %v; want accepted nonzero scale", scale, got, err)
			}
		})
	}

	for _, scale := range []string{"12.0001", "-12.0001", "NaN", "+Inf", "-Inf"} {
		t.Run("rejected "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
				t.Fatalf("parseDisplacementMap(scale=%q) unexpectedly succeeded", scale)
			}
		})
	}
}

func TestParseDisplacementMapDefaultsAndSelectorValidation(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	node := &svgNode{attrs: map[string]string{}}
	scale, x, y, err := parseDisplacementMap(node, bounds)
	if err != nil || scale != 0 || x != 3 || y != 3 {
		t.Fatalf("default displacement map = scale %v, selectors %d/%d, error %v; want 0/A/A", scale, x, y, err)
	}

	for _, key := range []string{"xChannelSelector", "yChannelSelector"} {
		node := &svgNode{attrs: map[string]string{key: "Q"}}
		if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
			t.Fatalf("invalid %s unexpectedly succeeded", key)
		}
	}
}

// Source: filter_displacement_map_source_color_space_render_test.go
func TestSVGFilterDisplacementMapLinearRGBOnlyConvertsMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="displacement-source-space" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="linearRGB">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="1"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#displacement-source-space)">
			<rect x="0" y="0" width="1" height="2" fill="black"/>
			<rect x="1" y="0" width="1" height="2" fill="white"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// scale=1 and a white R channel sample the source halfway between
	// the black and white pixels. Source colors stay in their original
	// sRGB space, so the interpolated result is approximately 128, not 188.
	got := img.RGBAAt(0, 0)
	if got.R < 126 || got.R > 130 || got.G < 126 || got.G > 130 ||
		got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("halfway displaced source pixel = %#v, want opaque sRGB gray near 128", got)
	}
}

// Source: filter_displacement_map_source_color_space_test.go
// feDisplacementMap's color-interpolation-filters applies to in2 only.
// The displaced in image remains premultiplied and in its existing color
// space while the source interpolant samples between neighboring pixels.
func TestDisplacementMapKeepsSourceSamplingInOriginalColorSpace(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(1, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	tests := []struct {
		name       string
		mapRed     uint8
		mapGreen   uint8
		linearMap  bool
	}{
		{name: "sRGB map", mapRed: 191, mapGreen: 128},
		// These encoded values become approximately 0.75 and 0.50
		// in linearRGB, yielding the same half-pixel X offset and
		// effectively neutral Y offset as the sRGB case.
		{name: "linearRGB map", mapRed: 225, mapGreen: 188, linearMap: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					mapImage.SetNRGBA(x, y, color.NRGBA{
						R: tt.mapRed, G: tt.mapGreen, A: 255,
					})
				}
			}
			if tt.linearMap {
				linearMap := image.NewRGBA(mapImage.Bounds())
				convertFilterSurfaceColorSpace(linearMap, mapImage, true)
				mapImage = linearMap
			}

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)
			got := dst.RGBAAt(1, 0)
			// The source contains opaque sRGB red at x=1 and blue at x=2.
			// Its half-pixel interpolant must remain an sRGB-space blend;
			// converting in1 to linearRGB would produce much darker values.
			if got.R < 125 || got.R > 130 || got.G != 0 ||
				got.B < 125 || got.B > 130 || got.A != 255 {
				t.Fatalf("source sample = %#v, want an opaque sRGB red/blue midpoint", got)
			}
		})
	}
}

// Source: filter_displacement_map_test.go
func TestDisplacementMapUnpremultipliesSelectedColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// These premultiplied channels represent unpremultiplied R=G=128.
	// Both selected channels should therefore produce zero displacement.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 128})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 70, A: 255}) {
		t.Fatalf("center pixel = %#v, want unchanged source pixel after neutral unpremultiplied channel selection", got)
	}
}

func TestDisplacementMapAlphaSelectorUsesAlphaWithoutUnpremultiplying(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 140, A: 255}) {
		t.Fatalf("center pixel = %#v, want source sample displaced by the selected alpha channel", got)
	}
}

func TestDisplacementMapLinearRGBConversionChangesColorSelectorsButPreservesAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{R: 0, A: 255})
	source.SetRGBA(1, 0, color.RGBA{R: 100, A: 255})
	source.SetRGBA(2, 0, color.RGBA{R: 200, A: 255})

	mapImage := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 128, A: 128})
	}
	linearMap := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearMap, mapImage, true)

	// The selected red value is interpreted in the primitive's interpolation
	// space: encoded sRGB 128 becomes a substantially lower linear-light value.
	srgbOutput, linearOutput := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbOutput, source, mapImage, 2, 0, 3)
	displacementMapRGBA(linearOutput, source, linearMap, 2, 0, 3)
	if got, want := srgbOutput.RGBAAt(1, 0).R, uint8(100); got != want {
		t.Fatalf("sRGB-selected center red = %d, want neutral sample %d", got, want)
	}
	if got := linearOutput.RGBAAt(1, 0).R; got == srgbOutput.RGBAAt(1, 0).R {
		t.Fatalf("linearRGB red-channel selection produced %d, want a different displaced sample", got)
	}

	// Alpha is not gamma-corrected, so selecting A must yield identical
	// displacement regardless of whether the map surface is converted.
	srgbAlpha, linearAlpha := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbAlpha, source, mapImage, 2, 3, 3)
	displacementMapRGBA(linearAlpha, source, linearMap, 2, 3, 3)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		if got, want := linearAlpha.RGBAAt(x, 0), srgbAlpha.RGBAAt(x, 0); got != want {
			t.Fatalf("alpha-selected pixel at x=%d = %#v, want unchanged %#v", x, got, want)
		}
	}
}

func TestParseDisplacementMapDefaultsChannelSelectorsToAlpha(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "4"}}
	scale, xChannel, yChannel, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
	if err != nil {
		t.Fatalf("parseDisplacementMap() error = %v", err)
	}
	if scale != 4 || xChannel != 3 || yChannel != 3 {
		t.Fatalf("parsed displacement map = scale %v, channels (%d,%d); want scale 4 and alpha selectors", scale, xChannel, yChannel)
	}
}

func TestDisplacementMapTreatsMissingMapPixelsAsTransparentBlack(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{G: 180, A: 255})
	source.SetRGBA(1, 1, color.RGBA{R: 220, A: 255})

	// The map only covers the top-left pixel. Outside these bounds its input
	// is transparent black, so the default alpha selectors are both zero.
	mapImage := image.NewRGBA(image.Rect(0, 0, 1, 1))
	mapImage.SetRGBA(0, 0, color.RGBA{A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	// At (1,1), transparent-black map input displaces by (-1,-1), sampling
	// the green source pixel at (0,0), rather than skipping the operation.
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{G: 180, A: 255}) {
		t.Fatalf("pixel outside map bounds = %#v, want displaced source pixel from (0,0)", got)
	}
}

// Source: filter_displacement_map_validation_test.go
func TestParseDisplacementMapRejectsInvalidScaleAndSelectors(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
	}{
		{name: "scale nan", attrs: map[string]string{"scale": "NaN"}},
		{name: "scale infinity", attrs: map[string]string{"scale": "Infinity"}},
		{name: "scale overflow", attrs: map[string]string{"scale": "1e9999"}},
		{name: "scale with unit", attrs: map[string]string{"scale": "2px"}},
		{name: "invalid x selector", attrs: map[string]string{"xChannelSelector": "L"}},
		{name: "invalid y selector", attrs: map[string]string{"yChannelSelector": "luminance"}},
		{name: "lowercase x selector", attrs: map[string]string{"xChannelSelector": "r"}},
		{name: "lowercase y selector", attrs: map[string]string{"yChannelSelector": "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: tc.attrs}
			if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
				t.Fatalf("parseDisplacementMap(attrs=%v) accepted invalid values", tc.attrs)
			}
		})
	}
}

func TestParseDisplacementMapAcceptsAllChannelSelectors(t *testing.T) {
	for selector, want := range map[string]int{"R": 0, "G": 1, "B": 2, "A": 3} {
		t.Run(selector, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"scale": "2.5", "xChannelSelector": selector, "yChannelSelector": selector,
			}}
			scale, x, y, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
			if err != nil {
				t.Fatalf("parseDisplacementMap() error = %v", err)
			}
			if scale != 2.5 || x != want || y != want {
				t.Fatalf("parsed values = (%v, %d, %d), want (2.5, %d, %d)", scale, x, y, want, want)
			}
		})
	}
}

func TestParseDisplacementMapRejectsScaleBeyondViewportLimit(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "41"}}
	if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
		t.Fatal("parseDisplacementMap() accepted scale beyond viewport limit")
	}
}

// Source: filter_displacement_map_vertical_alpha_render_test.go
func TestSVGDisplacementMapUsesAlphaForPositiveVerticalOffset(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="vertical-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#8080ff" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#vertical-alpha-displacement)">
			<rect x="0" y="0" width="3" height="1" fill="blue"/>
			<rect x="0" y="1" width="3" height="1" fill="red"/>
			<rect x="0" y="2" width="3" height="1" fill="lime"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// R=128 is neutral on X; A=255 produces a +1px Y offset.
	got := img.RGBAAt(1, 1)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque green pixel sampled from (1,2)", got)
	}
}

// Source: filter_displacement_map_zero_scale_render_test.go
// A zero displacement must preserve the source pixels while the implicit
// primitive region still accounts for both named inputs.
func TestSVGFilterDisplacementMapZeroScaleRendersNamedSource(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="displacement-zero-scale" filterUnits="userSpaceOnUse"
				x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="white" x="6" y="1" width="2" height="1" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="0"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#displacement-zero-scale)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("source pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside source result (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_partial_allocation_cleanup_test.go
func TestSVGFilterDisplacementMapReleasesBothLinearInputsWhenOutputAllocationFailsFromfilterdisplacementpartialallocationcleanuptestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feDisplacementMap", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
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
	ids := map[string]*svgNode{"displacement": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed displacement output allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement map = %v, want empty", budget.filterStack)
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement"); err != nil {
		t.Fatalf("sRGB feDisplacementMap retry = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after displacement retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("displacement retry output pixel = %#v, want opaque red", got)
	}
}
