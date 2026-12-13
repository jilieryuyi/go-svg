package svg2image

import (
	"image"
	"testing"
)

func TestRenderTurbulenceGeneratesIndependentAlphaChannel(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 32, 32))
	cfg := turbulenceConfig{
		frequencyX: 0.17,
		frequencyY: 0.13,
		octaves:    3,
		seed:       29,
		tile:       dst.Bounds(),
	}
	renderTurbulence(dst, cfg)

	minAlpha, maxAlpha := uint8(255), uint8(0)
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.A < minAlpha {
				minAlpha = pixel.A
			}
			if pixel.A > maxAlpha {
				maxAlpha = pixel.A
			}
			if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
				t.Fatalf("pixel at (%d,%d) is not premultiplied: %#v", x, y, pixel)
			}
		}
	}
	if minAlpha == maxAlpha {
		t.Fatalf("turbulence alpha channel is constant at %d; want spatial variation", minAlpha)
	}
}

func TestRenderFractalTurbulenceKeepsPremultipliedChannels(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 24, 24))
	cfg := turbulenceConfig{
		frequencyX: 0.21,
		frequencyY: 0.18,
		octaves:    4,
		seed:       7,
		fractal:    true,
		tile:       dst.Bounds(),
	}
	renderTurbulence(dst, cfg)

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
				t.Fatalf("fractal noise pixel at (%d,%d) is not premultiplied: %#v", x, y, pixel)
			}
		}
	}
}
