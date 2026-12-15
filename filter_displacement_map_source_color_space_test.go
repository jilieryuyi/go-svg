package svg2image

import (
	"image"
	"image/color"
	"testing"
)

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
