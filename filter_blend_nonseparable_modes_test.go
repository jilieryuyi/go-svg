package svg2image

import (
	"fmt"
	"image"
	"math"
	"testing"
)

func TestBlendNonSeparableColorW3CFormulas(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	tests := []struct {
		mode string
		want [3]float64
	}{
		{"hue", [3]float64{0.5745714285714286, 0.2888571428571429, 0.1745714285714286}},
		{"saturation", [3]float64{0.0785, 0.4285, 0.7785}},
		{"color", [3]float64{0.734, 0.234, 0.034}},
		{"luminosity", [3]float64{0.266, 0.466, 0.666}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := blendNonSeparableColor(backdrop, source, tc.mode)
			for channel := range got {
				if math.Abs(got[channel]-tc.want[channel]) > 1e-9 {
					t.Errorf("channel %d = %.12f, want %.12f (color %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestBlendNonSeparableColorPreservesSelectedComponents(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		got := blendNonSeparableColor(backdrop, source, mode)
		if math.Abs(lumBlendColor(got)-lumBlendColor(backdrop)) > 1e-9 && mode != "luminosity" {
			t.Errorf("%s luminosity = %.12f, want backdrop luminosity %.12f", mode, lumBlendColor(got), lumBlendColor(backdrop))
		}
		if mode == "luminosity" && math.Abs(lumBlendColor(got)-lumBlendColor(source)) > 1e-9 {
			t.Errorf("luminosity mode luminosity = %.12f, want source luminosity %.12f", lumBlendColor(got), lumBlendColor(source))
		}
	}
	gray := [3]float64{0.4, 0.4, 0.4}
	if got := blendNonSeparableColor(gray, source, "saturation"); got != gray {
		t.Errorf("saturation blend over gray backdrop = %v, want unchanged %v", got, gray)
	}
}

func TestBlendNonSeparableColorHandlesAchromaticAndBoundaryInputs(t *testing.T) {
	samples := [][2][3]float64{
		{{0, 0, 0}, {1, 1, 1}},
		{{1, 1, 1}, {0, 0, 0}},
		{{0.5, 0.5, 0.5}, {0.2, 0.8, 0.4}},
		{{0.1, 0.1, 0.1}, {0.9, 0.2, 0.7}},
	}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				got := blendNonSeparableColor(sample[0], sample[1], mode)
				for channel, value := range got {
					if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
						t.Errorf("sample %d channel %d = %v outside [0,1] (color %v)", i, channel, value, got)
					}
				}
			}
		})
	}
}

func TestBlendNonSeparableModesPixelAndNoCompositePaths(t *testing.T) {
	modes := []string{"hue", "saturation", "color", "luminosity"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
			noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{204, 77, 26, 255})
			copy(backdrop.Pix, []byte{51, 102, 153, 255})
			blendFilterSurfaces(regular, source, backdrop, mode)
			blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)
			for channel := 0; channel < 4; channel++ {
				delta := int(regular.Pix[channel]) - int(noComposite.Pix[channel])
				if delta < -1 || delta > 1 {
					t.Errorf("channel %d regular=%d no-composite=%d", channel, regular.Pix[channel], noComposite.Pix[channel])
				}
			}
			if regular.Pix[0] > regular.Pix[3] || regular.Pix[1] > regular.Pix[3] || regular.Pix[2] > regular.Pix[3] {
				t.Errorf("regular blend produced invalid premultiplied pixel %v", regular.Pix)
			}
		})
	}
}

func TestSVGFeBlendAcceptsNonSeparableModes(t *testing.T) {
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="#cc4d1a" result="source"/>
			<feFlood flood-color="#336699" result="backdrop"/>
			<feBlend in="source" in2="backdrop" mode="%s"/>
			</filter></defs><rect width="4" height="4" fill="white" filter="url(#f)"/>
			</svg>`, mode)
			if _, err := Render([]byte(source), Options{Width: 4, Height: 4}); err != nil {
				t.Fatalf("Render() rejected feBlend mode %q: %v", mode, err)
			}
		})
	}
}

func TestSVGFeBlendAcceptsOverlayMode(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f"><feFlood flood-color="#cc4d1a" result="source"/>
		<feFlood flood-color="#336699" result="backdrop"/>
		<feBlend in="source" in2="backdrop" mode="overlay"/></filter></defs>
		<rect width="4" height="4" fill="white" filter="url(#f)"/></svg>`)
	if _, err := Render(source, Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() rejected overlay feBlend mode: %v", err)
	}
}
