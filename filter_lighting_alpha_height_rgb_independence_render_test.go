package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterLightingSurfaceHeightDependsOnAlphaNotSourceRGB(t *testing.T) {
	bounds := image.Rect(-2, 3, 5, 10)
	withRGB := image.NewRGBA(bounds)
	withoutRGB := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := withRGB.PixOffset(x, y)
			alpha := uint8(35 + (x-bounds.Min.X)*19 + (y-bounds.Min.Y)*13)
			withRGB.Pix[i], withRGB.Pix[i+1], withRGB.Pix[i+2], withRGB.Pix[i+3] = uint8(x*31+17), uint8(y*23+9), uint8(x*y*7+101), alpha
			j := withoutRGB.PixOffset(x, y)
			withoutRGB.Pix[j], withoutRGB.Pix[j+1], withoutRGB.Pix[j+2], withoutRGB.Pix[j+3] = 0, 0, 0, alpha
		}
	}

	for _, specular := range []bool{false, true} {
		name := "diffuse"
		if specular {
			name = "specular"
		}
		t.Run(name, func(t *testing.T) {
			parameters := svgFilterLightingParameters{
				surfaceScale: 2.25, kernelUnitX: 0.75, kernelUnitY: 1.25,
				lightingColor: "#c08050",
				light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{
					"x": 1.5, "y": 7, "z": 13,
				}},
			}
			if specular {
				parameters.specularConstant, parameters.specularExponent = 0.85, 7
			} else {
				parameters.diffuseConstant = 0.9
			}
			render := func(src *image.RGBA) *image.RGBA {
				dst := image.NewRGBA(bounds)
				var err error
				if specular {
					err = renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB")
				} else {
					err = renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB")
				}
				if err != nil {
					t.Fatalf("render %s lighting: %v", name, err)
				}
				return dst
			}
			got, want := render(withRGB), render(withoutRGB)
			for y := bounds.Min.Y + 1; y < bounds.Max.Y-1; y++ {
				for x := bounds.Min.X + 1; x < bounds.Max.X-1; x++ {
					gi, wi := got.PixOffset(x, y), want.PixOffset(x, y)
					for channel := 0; channel < 4; channel++ {
						if got.Pix[gi+channel] != want.Pix[wi+channel] {
							t.Fatalf("pixel (%d,%d) channel %d = %d with source RGB, want %d with identical alpha and zero RGB", x, y, channel, got.Pix[gi+channel], want.Pix[wi+channel])
						}
					}
				}
			}
		})
	}
}
