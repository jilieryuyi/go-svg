package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingBuiltinInput(t *testing.T, primitive, input, target string, background bool) []byte {
	t.Helper()
	lightingAttrs := `surfaceScale="2" lighting-color="#d08040"`
	if primitive == "feDiffuseLighting" {
		lightingAttrs += ` diffuseConstant="1"`
	} else {
		lightingAttrs += ` specularConstant="1" specularExponent="8"`
	}
	filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="10" color-interpolation-filters="linearRGB">
		<` + primitive + ` in="` + input + `" ` + lightingAttrs + `><feDistantLight azimuth="35" elevation="55"/></` + primitive + `>
	</filter>`
	prefix := ""
	if background {
		prefix = `<g enable-background="new"><rect x="1" y="1" width="8" height="6" fill="white" opacity="0.65"/>`
	}
	suffix := ""
	if background {
		suffix = `</g>`
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>` + filter + `</defs>` + prefix + target + suffix + `
	</svg>`
	img, err := Render([]byte(svg), Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render %s with %s: %v", primitive, input, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGLightingBuiltinInputAlphaEquivalence(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			cases := []struct {
				name string
				a, b string
				target string
				background bool
			}{
				{name: "SourceGraphic and SourceAlpha", a: "SourceGraphic", b: "SourceAlpha", target: `<rect x="2" y="2" width="5" height="4" fill="white" opacity="0.7" filter="url(#lighting)"/>`},
				{name: "BackgroundImage and BackgroundAlpha", a: "BackgroundImage", b: "BackgroundAlpha", target: `<rect x="2" y="2" width="5" height="4" fill="black" filter="url(#lighting)"/>`, background: true},
				{name: "FillPaint and SourceGraphic", a: "FillPaint", b: "SourceGraphic", target: `<rect x="2" y="2" width="5" height="4" fill="white" stroke="none" filter="url(#lighting)"/>`},
				{name: "StrokePaint and SourceGraphic", a: "StrokePaint", b: "SourceGraphic", target: `<path d="M2 4H8" fill="none" stroke="white" stroke-width="3" filter="url(#lighting)"/>`},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					got := renderLightingBuiltinInput(t, primitive, tc.a, tc.target, tc.background)
					want := renderLightingBuiltinInput(t, primitive, tc.b, tc.target, tc.background)
					if !bytes.Equal(got, want) {
						t.Fatalf("%s and %s must produce identical Lighting because only input alpha defines the height field", tc.a, tc.b)
					}
				})
			}
		})
	}
}
