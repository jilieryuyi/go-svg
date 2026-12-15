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


func TestBlendFilterSurfacesNoCompositeMixingFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	got := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Premultiplied source: straight RGB ~= (0.8, 0.4, 0.2), alpha ~= 0.5.
	copy(source.Pix, []byte{102, 51, 26, 128})
	// Premultiplied backdrop: straight RGB ~= (0.2, 0.6, 0.8), alpha ~= 0.25.
	copy(backdrop.Pix, []byte{13, 38, 51, 64})

	blendFilterSurfacesNoComposite(got, source, backdrop, "normal")
	for channel := 0; channel < 4; channel++ {
		if got.Pix[channel] != source.Pix[channel] {
			t.Errorf("normal no-composite channel %d = %d, want source value %d", channel, got.Pix[channel], source.Pix[channel])
		}
	}

	blendFilterSurfacesNoComposite(got, source, backdrop, "multiply")
	sourceAlpha := float64(source.Pix[3]) / 255
	backdropAlpha := float64(backdrop.Pix[3]) / 255
	for channel := 0; channel < 3; channel++ {
		sourcePremultiplied := float64(source.Pix[channel]) / 255
		backdropStraight := float64(backdrop.Pix[channel]) / 255 / backdropAlpha
		sourceStraight := sourcePremultiplied / sourceAlpha
		blend := sourceStraight * backdropStraight
		mixed := (1-backdropAlpha)*sourceStraight + backdropAlpha*blend
		want := filterByte(mixed * sourceAlpha * 255)
		if got.Pix[channel] != want {
			t.Errorf("multiply no-composite channel %d = %d, want %d", channel, got.Pix[channel], want)
		}
	}
	if got.Pix[3] != source.Pix[3] {
		t.Errorf("multiply no-composite alpha = %d, want source alpha %d", got.Pix[3], source.Pix[3])
	}
}

func TestBlendFilterSurfacesNonOverlappingInputBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(1, 0, 2, 1))
	regular := image.NewRGBA(image.Rect(0, 0, 2, 1))
	noComposite := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(source.Pix, []byte{80, 40, 20, 128})
	copy(backdrop.Pix, []byte{10, 20, 30, 64})

	blendFilterSurfaces(regular, source, backdrop, "multiply")
	blendFilterSurfacesNoComposite(noComposite, source, backdrop, "multiply")

	sourcePixel := regular.PixOffset(0, 0)
	backdropPixel := regular.PixOffset(1, 0)
	if got := regular.Pix[sourcePixel : sourcePixel+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("regular source-only pixel = %v, want source pixel", got)
	}
	if got := regular.Pix[backdropPixel : backdropPixel+4]; got[0] != 10 || got[1] != 20 || got[2] != 30 || got[3] != 64 {
		t.Errorf("regular backdrop-only pixel = %v, want backdrop pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(0, 0) : noComposite.PixOffset(0, 0)+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("no-composite source-only pixel = %v, want source pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(1, 0) : noComposite.PixOffset(1, 0)+4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Errorf("no-composite backdrop-only pixel = %v, want transparent pixel", got)
	}
}

func TestFilterColorInterpolationDefaultsToLinearRGB(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		want string
	}{
		{name: "omitted", attrs: map[string]string{}, want: "linearRGB"},
		{name: "initial", attrs: map[string]string{"color-interpolation-filters": "initial"}, want: "linearRGB"},
		{name: "auto", attrs: map[string]string{"color-interpolation-filters": "auto"}, want: "linearRGB"},
		{name: "explicit sRGB", attrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "explicit linearRGB", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}, want: "linearRGB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := filterColorInterpolation(&svgNode{attrs: tc.attrs}, nil)
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("filterColorInterpolation() = %q, want %q", got, tc.want)
			}
		})
	}
}
