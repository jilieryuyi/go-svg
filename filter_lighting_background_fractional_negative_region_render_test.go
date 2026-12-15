package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

// Fractional and negative enable-background bounds are rasterized in the
// same user-space region as an equivalent explicit filter height map.
func TestSVGLightingBackgroundInputsHonorFractionalNegativeEnableBackgroundRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run(primitiveTag+"/"+backdropInput, func(t *testing.T) {
				lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="6"`
				}
				render := func(useBackdrop bool) []byte {
					t.Helper()
					heightSource := `<feFlood flood-color="white" flood-opacity="0.5" x="-1.5" y="0.5" width="5.25" height="3.5" result="height-map"/>`
					scope := ""
					if useBackdrop {
						heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>`
						scope = `<g enable-background="new -1.5 0.5 5.25 3.5"><rect width="6" height="4" fill="#804020" opacity="0.5"/>`
					}
					filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">` + heightSource + `
						<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
					</filter>`
					closeScope := ""
					if useBackdrop {
						closeScope = `</g>`
					}
					svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4"><defs>` + filter + `</defs>` + scope + `
						<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>` + closeScope + `
					</svg>`
					svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
					img, err := Render([]byte(svg), Options{Width: 6, Height: 4})
					if err != nil {
						t.Fatalf("Render fractional/negative enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
					}
					return append([]byte(nil), img.Pix...)
				}

				if got, want := render(true), render(false); !bytes.Equal(got, want) {
					t.Fatalf("Lighting from %s differs from equivalent height map clipped to fractional negative enable-background region", backdropInput)
				}
			})
		}
	}
}
