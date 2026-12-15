package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestParseTurbulenceAllowsNineOctavesForEightBitOutput(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "0.17 0.13",
			"numOctaves":    "9",
			"seed":          "29",
			"type":          "fractalNoise",
		},
	}
	cfg, err := parseTurbulence(node, image.Rect(0, 0, 16, 16))
	if err != nil {
		t.Fatalf("parseTurbulence rejected nine octaves: %v", err)
	}
	if cfg.octaves != 9 {
		t.Fatalf("parsed numOctaves = %d, want 9", cfg.octaves)
	}
}

func TestSVGFilterTurbulencePublicRenderUsesNinthOctave(t *testing.T) {
	render := func(octaves string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">
			<defs><filter id="noise" color-interpolation-filters="sRGB">
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="` + octaves + `" seed="29"/>
			</filter></defs>
			<rect width="24" height="24" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 24})
		if err != nil {
			t.Fatalf("Render(numOctaves=%s): %v", octaves, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	eight := render("8")
	nine := render("9")
	if bytes.Equal(eight, nine) {
		t.Fatal("numOctaves=9 produced the same pixels as numOctaves=8; the ninth octave may have been ignored")
	}
	if again := render("9"); !bytes.Equal(nine, again) {
		t.Fatal("numOctaves=9 output is not deterministic for identical inputs")
	}
}
