package svg2image

import (
	"bytes"
	"testing"
)

func renderPointSpotLightingAlphaFixture(t *testing.T, primitive, input, fill string) []byte {
	t.Helper()
	namedHeight := ""
	if input == "named-height" {
		namedHeight = `<feComponentTransfer in="SourceAlpha" result="named-height"><feFuncA type="identity"/></feComponentTransfer>`
	}
	var light string
	switch primitive {
	case "fePointLight":
		light = `<fePointLight x="6" y="5" z="12"/>`
	case "feSpotLight":
		light = `<feSpotLight x="6" y="5" z="12" pointsAtX="6" pointsAtY="5" pointsAtZ="0" specularExponent="2" limitingConeAngle="45"/>`
	default:
		t.Fatalf("unsupported light source %q", primitive)
	}
	lighting := `<feSpecularLighting in="` + input + `" surfaceScale="3" specularConstant="1" specularExponent="5" lighting-color="#d08040">` + light + `</feSpecularLighting>`
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="lighting" x="0" y="0" width="12" height="10" color-interpolation-filters="sRGB">` + namedHeight + lighting + `</filter></defs>
		<rect x="2" y="2" width="8" height="6" fill="` + fill + `" opacity="0.6" filter="url(#lighting)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render %s with %s input and fill %s: %v", primitive, input, fill, err)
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

func TestSVGFilterPointAndSpotLightingUseAlphaAsHeightNotRGB(t *testing.T) {
	for _, primitive := range []string{"fePointLight", "feSpotLight"} {
		t.Run(primitive, func(t *testing.T) {
			for _, input := range []string{"SourceGraphic", "SourceAlpha"} {
				t.Run(input, func(t *testing.T) {
					red := renderPointSpotLightingAlphaFixture(t, primitive, input, "#ff0000")
					blue := renderPointSpotLightingAlphaFixture(t, primitive, input, "#0000ff")
					if !bytes.Equal(red, blue) {
						t.Fatalf("%s with %s input changed when only source RGB changed", primitive, input)
					}
				})
			}
		})
	}
}

func TestSVGFilterPointAndSpotLightingSourceGraphicSourceAlphaEquivalent(t *testing.T) {
	for _, primitive := range []string{"fePointLight", "feSpotLight"} {
		t.Run(primitive, func(t *testing.T) {
			sourceGraphic := renderPointSpotLightingAlphaFixture(t, primitive, "SourceGraphic", "#40a0e0")
			sourceAlpha := renderPointSpotLightingAlphaFixture(t, primitive, "SourceAlpha", "#40a0e0")
			if !bytes.Equal(sourceGraphic, sourceAlpha) {
				t.Fatalf("%s output from SourceGraphic and SourceAlpha should match for identical source alpha", primitive)
			}
		})
	}
}

func TestSVGFilterPointAndSpotLightingProduceVisibleHighlights(t *testing.T) {
	for _, primitive := range []string{"fePointLight", "feSpotLight"} {
		t.Run(primitive, func(t *testing.T) {
			pixels := renderPointSpotLightingAlphaFixture(t, primitive, "SourceAlpha", "#40a0e0")
			visible := 0
			for i := 3; i < len(pixels); i += 4 {
				if pixels[i] != 0 {
					visible++
				}
			}
			if visible == 0 {
				t.Fatalf("%s fixture produced no visible specular highlight; equivalence checks could pass on empty output", primitive)
			}
		})
	}
}

func TestSVGFilterPointAndSpotLightingNamedAlphaIntermediateEquivalent(t *testing.T) {
	for _, primitive := range []string{"fePointLight", "feSpotLight"} {
		t.Run(primitive, func(t *testing.T) {
			sourceAlpha := renderPointSpotLightingAlphaFixture(t, primitive, "SourceAlpha", "#40a0e0")
			namedHeight := renderPointSpotLightingAlphaFixture(t, primitive, "named-height", "#40a0e0")
			if !bytes.Equal(sourceAlpha, namedHeight) {
				t.Fatalf("%s output from SourceAlpha and a named identity-alpha intermediate should match", primitive)
			}
		})
	}
}
