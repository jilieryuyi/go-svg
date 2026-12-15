package svg2image

import (
	"image"
	"testing"
)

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
