package svg2image

import (
	"image"
	"image/color"
	"testing"
)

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
