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
			mapRect:    image.Rect(10, 20, 13, 22),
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


func TestDisplacementMapZeroScalePreservesSource(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 2)
	source := image.NewRGBA(bounds)
	mapImage := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(20 + x*40), G: uint8(30 + y*50), A: 255})
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 127, A: 255})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 0, 0, 1)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if got, want := dst.RGBAAt(x, y), source.RGBAAt(x, y); got != want {
				t.Fatalf("zero-scale pixel (%d,%d) = %#v, want source %#v", x, y, got, want)
			}
		}
	}
}

func TestDisplacementMapSmallerMapUsesTransparentInputOutsideItsBounds(t *testing.T) {
	sourceBounds := image.Rect(0, 0, 4, 3)
	source := image.NewRGBA(sourceBounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(40 + x*50), A: 255})
		}
	}
	mapImage := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	dst := image.NewRGBA(sourceBounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 3)

	if got, want := dst.RGBAAt(1, 1), source.RGBAAt(2, 1); got != want {
		t.Fatalf("inside-map sample = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(3, 1), source.RGBAAt(2, 1); got != want {
		t.Fatalf("outside-map sample = %#v, want %#v", got, want)
	}
}

func TestDisplacementMapTransparentMapUsesZeroColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{B: uint8(40 + x*50), A: 255})
		}
	}
	mapImage := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 3)

	if got, want := dst.RGBAAt(2, 1), source.RGBAAt(1, 1); got != want {
		t.Fatalf("transparent-map sample = %#v, want %#v", got, want)
	}
}
