package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"testing"
)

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
