package svg2image

import (
	"image"
	"fmt"
	"image/color"
	"testing"
)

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
		displacementMapRGBA(dst, newSource(), mapImage, 2, 0, 1)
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
			displacementMapRGBA(dst, newSource(), linearMap, 2, 0, 1)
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
