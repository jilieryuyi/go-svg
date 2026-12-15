package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapUsesAbsoluteCoordinatesAcrossDifferentBounds(t *testing.T) {
	tests := []struct {
		name       string
		sourceRect image.Rectangle
		mapRect    image.Rectangle
		mapColor   color.RGBA
		want       []color.RGBA
	}{
		{
			name:       "map starts one pixel to the right",
			sourceRect: image.Rect(10, 20, 13, 22),
			mapRect:    image.Rect(11, 20, 13, 22),
			mapColor:   color.RGBA{R: 255, G: 128, A: 255},
			want: []color.RGBA{
				{},
				{B: 255, A: 255},
				{},
			},
		},
		{
			name:       "source starts one pixel to the right",
			sourceRect: image.Rect(11, 20, 14, 22),
			mapRect:    image.Rect(10, 20, 13, 21),
			mapColor:   color.RGBA{R: 255, G: 128, A: 255},
			want: []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(tt.sourceRect)
			colors := []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			}
			for x := tt.sourceRect.Min.X; x < tt.sourceRect.Max.X; x++ {
				source.SetRGBA(x, 20, colors[x-tt.sourceRect.Min.X])
				source.SetRGBA(x, 21, colors[x-tt.sourceRect.Min.X])
			}

			mapImage := image.NewRGBA(tt.mapRect)
			for x := tt.mapRect.Min.X; x < tt.mapRect.Max.X; x++ {
				mapImage.SetRGBA(x, 20, tt.mapColor)
				mapImage.SetRGBA(x, 21, tt.mapColor)
			}

			dst := image.NewRGBA(image.Rect(10, 20, 13, 21))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

			for x, want := range tt.want {
				got := dst.RGBAAt(10+x, 20)
				if got != want {
					t.Errorf("pixel (%d,20) = %#v, want %#v", 10+x, got, want)
				}
			}
		})
	}
}

func TestDisplacementMapTreatsNonzeroOriginOutsideSourceAsTransparent(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(5, 7, color.RGBA{R: 255, A: 255})
	source.SetRGBA(6, 7, color.RGBA{G: 255, A: 255})
	source.SetRGBA(5, 8, color.RGBA{R: 255, A: 255})
	source.SetRGBA(6, 8, color.RGBA{G: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(5, 7, 7, 8))
	for x := 5; x < 7; x++ {
		mapImage.SetRGBA(x, 7, color.RGBA{R: 255, G: 128, A: 255})
		mapImage.SetRGBA(x, 8, color.RGBA{R: 255, G: 128, A: 255})
	}

	dst := image.NewRGBA(image.Rect(4, 7, 7, 8))
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(4, 7); got != (color.RGBA{}) {
		t.Fatalf("pixel before source origin = %#v, want transparent", got)
	}
	if got := dst.RGBAAt(5, 7); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel at source origin = %#v, want green sample", got)
	}
	if got := dst.RGBAAt(6, 7); got != (color.RGBA{}) {
		t.Fatalf("pixel beyond source end = %#v, want transparent", got)
	}
}
