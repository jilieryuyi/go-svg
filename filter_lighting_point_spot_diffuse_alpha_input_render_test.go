package svg2image

import (
	"bytes"
	"testing"
)

func renderDiffusePointSpotAlphaFixture(t *testing.T, lightKind, input, fill string) []byte {
	t.Helper()
	var light string
	switch lightKind {
	case "fePointLight":
		light = `<fePointLight x="6" y="5" z="12"/>`
	case "feSpotLight":
		light = `<feSpotLight x="6" y="5" z="12" pointsAtX="6" pointsAtY="5" pointsAtZ="0" specularExponent="2" limitingConeAngle="45"/>`
	default:
		t.Fatalf("unsupported light source %q", lightKind)
	}
	lighting := `<feDiffuseLighting in="` + input + `" surfaceScale="3" diffuseConstant="1" lighting-color="#d08040">` + light + `</feDiffuseLighting>`
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="lighting" x="0" y="0" width="12" height="10" color-interpolation-filters="sRGB">` + lighting + `</filter></defs>
		<rect x="2" y="2" width="8" height="6" fill="` + fill + `" opacity="0.6" filter="url(#lighting)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render diffuse Lighting with %s and %s input: %v", lightKind, input, err)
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

func TestSVGFilterDiffusePointAndSpotLightingUseAlphaAsHeightNotRGB(t *testing.T) {
	for _, lightKind := range []string{"fePointLight", "feSpotLight"} {
		t.Run(lightKind, func(t *testing.T) {
			for _, input := range []string{"SourceGraphic", "SourceAlpha"} {
				t.Run(input, func(t *testing.T) {
					red := renderDiffusePointSpotAlphaFixture(t, lightKind, input, "#ff0000")
					blue := renderDiffusePointSpotAlphaFixture(t, lightKind, input, "#0000ff")
					if !bytes.Equal(red, blue) {
						t.Fatalf("%s diffuse Lighting with %s input changed when only source RGB changed", lightKind, input)
					}
				})
			}
		})
	}
}

func TestSVGFilterDiffusePointAndSpotLightingSourceGraphicSourceAlphaEquivalent(t *testing.T) {
	for _, lightKind := range []string{"fePointLight", "feSpotLight"} {
		t.Run(lightKind, func(t *testing.T) {
			sourceGraphic := renderDiffusePointSpotAlphaFixture(t, lightKind, "SourceGraphic", "#40a0e0")
			sourceAlpha := renderDiffusePointSpotAlphaFixture(t, lightKind, "SourceAlpha", "#40a0e0")
			if !bytes.Equal(sourceGraphic, sourceAlpha) {
				t.Fatalf("%s diffuse Lighting output from SourceGraphic and SourceAlpha should match for identical source alpha", lightKind)
			}
			visible := false
			for i := 3; i < len(sourceAlpha); i += 4 {
				if sourceAlpha[i] != 0 {
					visible = true
					break
				}
			}
			if !visible {
				t.Fatalf("%s diffuse Lighting fixture produced no visible output", lightKind)
			}
		})
	}
}
