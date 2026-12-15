package svg2image

import (
	"image"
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
		{name: "low alpha half-step rounds upward", premulR: 1, alpha: 2, wantSource: 2},
		{name: "fully saturated at low alpha", premulR: 2, alpha: 2, wantSource: 2},
		{name: "zero premultiplied channel remains zero", premulR: 0, alpha: 2, wantSource: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 3, 1))
			source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
			source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for x := 0; x < 3; x++ {
				i := mapImage.PixOffset(x, 0)
				// Write a valid premultiplied RGBA tuple directly so the
				// low-alpha quantization boundary is explicit and repeatable.
				mapImage.Pix[i] = tt.premulR
				mapImage.Pix[i+1] = 1
				mapImage.Pix[i+2] = 0
				mapImage.Pix[i+3] = tt.alpha
			}

			dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

			want := []color.RGBA{{}, {G: 255, A: 255}, {}}
			if tt.wantSource == 2 {
				want = []color.RGBA{{G: 255, A: 255}, {B: 255, A: 255}, {}}
			}
			if tt.wantSource == 0 {
				want = []color.RGBA{{}, {R: 255, A: 255}, {G: 255, A: 255}}
			}
			for x := range want {
				if got := dst.RGBAAt(x, 0); got != want[x] {
					t.Errorf("pixel (%d,0) = %#v, want %#v", x, got, want[x])
				}
			}
		})
	}
}

func TestDisplacementMapAlphaSelectorKeepsPremultipliedAlphaValue(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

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
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("alpha channel selection = %#v, want green sample from neutral G and positive A offset", got)
	}
}
