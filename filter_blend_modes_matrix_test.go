package svg2image

import (
	"fmt"
	"image"
	"testing"
)

func TestBlendFilterSurfacesAllModesAlphaMatrix(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	samples := [][2][4]uint8{
		{{0, 0, 0, 0}, {32, 64, 96, 128}},
		{{128, 32, 16, 128}, {0, 0, 0, 0}},
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{255, 0, 0, 255}, {0, 255, 0, 255}},
		{{0, 0, 0, 255}, {255, 255, 255, 255}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for sampleIndex, sample := range samples {
				source := image.NewRGBA(image.Rect(0, 0, 1, 1))
				backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
				regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
				noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(source.Pix, sample[0][:])
				copy(backdrop.Pix, sample[1][:])

				blendFilterSurfaces(regular, source, backdrop, mode)
				blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)

				wantRegularAlpha := filterByte((float64(sample[0][3])/255+
					float64(sample[1][3])/255-
					float64(sample[0][3])/255*float64(sample[1][3])/255)*255)
				if regular.Pix[3] != wantRegularAlpha {
					t.Errorf("sample %d regular alpha=%d, want %d", sampleIndex, regular.Pix[3], wantRegularAlpha)
				}
				if noComposite.Pix[3] != sample[0][3] {
					t.Errorf("sample %d no-composite alpha=%d, want source alpha %d", sampleIndex, noComposite.Pix[3], sample[0][3])
				}
				for channel := 0; channel < 3; channel++ {
					if regular.Pix[channel] > regular.Pix[3] {
						t.Errorf("sample %d regular channel %d=%d exceeds alpha %d", sampleIndex, channel, regular.Pix[channel], regular.Pix[3])
					}
					if noComposite.Pix[channel] > noComposite.Pix[3] {
						t.Errorf("sample %d no-composite channel %d=%d exceeds alpha %d", sampleIndex, channel, noComposite.Pix[channel], noComposite.Pix[3])
					}
				}
			}
		})
	}
}

func TestSVGFeBlendAllModesColorSpacesAndAlphaCombinations(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	alphaPairs := [][2]string{{"0.25", "0.75"}, {"0.5", "0.5"}, {"1", "1"}}
	for _, mode := range modes {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			for _, alphaPair := range alphaPairs {
				for _, noComposite := range []bool{false, true} {
					name := fmt.Sprintf("%s/%s/source-alpha-%s/backdrop-alpha-%s/no-composite-%t",
						mode, colorSpace, alphaPair[0], alphaPair[1], noComposite)
					t.Run(name, func(t *testing.T) {
						attribute := ""
						if noComposite {
							attribute = ` no-composite="no-composite"`
						}
						svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
						<defs><filter id="f" color-interpolation-filters="%s">
						<feFlood flood-color="#cc4d1a" flood-opacity="%s" result="source"/>
						<feFlood flood-color="#336699" flood-opacity="%s" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="%s"%s/>
						</filter></defs><rect width="2" height="2" fill="white" filter="url(#f)"/>
						</svg>`, colorSpace, alphaPair[0], alphaPair[1], mode, attribute)
						if _, err := Render([]byte(svg), Options{Width: 2, Height: 2}); err != nil {
							t.Fatalf("Render rejected valid feBlend case: %v", err)
						}
					})
				}
			}
		}
	}
}
