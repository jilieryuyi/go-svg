package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingSourceInputFixture(t *testing.T, input, fill string) []byte {
	t.Helper()
	lighting := `<feDiffuseLighting in="` + input + `" surfaceScale="3" diffuseConstant="1" lighting-color="#d08040"><feDistantLight azimuth="35" elevation="55"/></feDiffuseLighting>`
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="lighting" x="0" y="0" width="12" height="10" color-interpolation-filters="sRGB">` + lighting + `</filter></defs>
		<rect x="2" y="2" width="8" height="6" fill="` + fill + `" opacity="0.6" filter="url(#lighting)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render %s input with fill %s: %v", input, fill, err)
	}
	pixels := make([]byte, 0, 12*10*4)
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			p := img.RGBAAt(x, y)
			pixels = append(pixels, p.R, p.G, p.B, p.A)
		}
	}
	return pixels
}

func TestSVGFilterLightingSourceGraphicUsesAlphaAsHeightNotRGB(t *testing.T) {
	for _, input := range []string{"SourceGraphic", "SourceAlpha"} {
		t.Run(input, func(t *testing.T) {
			red := renderLightingSourceInputFixture(t, input, "#ff0000")
			blue := renderLightingSourceInputFixture(t, input, "#0000ff")
			if !bytes.Equal(red, blue) {
				t.Fatalf("%s Lighting output changed when only source RGB changed; alpha geometry is identical", input)
			}
		})
	}
}

func TestSVGFilterLightingSourceGraphicAndSourceAlphaAreEquivalent(t *testing.T) {
	sourceGraphic := renderLightingSourceInputFixture(t, "SourceGraphic", "#40a0e0")
	sourceAlpha := renderLightingSourceInputFixture(t, "SourceAlpha", "#40a0e0")
	if !bytes.Equal(sourceGraphic, sourceAlpha) {
		t.Fatal("Lighting from SourceGraphic and SourceAlpha should produce identical output for the same source alpha")
	}
}
