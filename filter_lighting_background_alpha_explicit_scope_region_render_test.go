package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

func TestSVGLightingBackgroundAlphaHonorsExplicitEnableBackgroundRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run(primitiveTag+"/"+backdropInput, func(t *testing.T) {
			lightingAttrs := `surfaceScale="3" lighting-color="#f0c080"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="8"`
			}
			render := func(useBackdrop bool) []byte {
				t.Helper()
				heightSource := `<feFlood flood-color="white" flood-opacity="0.5"
					x="2" y="1" width="4" height="3" result="height-map"/>`
				scope := ""
				if useBackdrop {
					heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic"
						operator="in" result="height-map"/>`
					scope = `<g enable-background="new 2 1 4 3">
						<rect width="8" height="5" fill="#804020" opacity="0.5"/>`
				}
				filter := `<filter id="lighting" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse"
					color-interpolation-filters="sRGB">` + heightSource + `
					<PRIMITIVE in="height-map" x="0" y="0" width="8" height="5" ` + lightingAttrs + `>
						<feDistantLight azimuth="25" elevation="40"/>
					</PRIMITIVE>
				</filter>`
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
					<defs>` + filter + `</defs>` + scope + `
					<rect width="8" height="5" fill="#204060" filter="url(#lighting)"/>
					` + func() string {
						if useBackdrop {
							return `</g>`
						}
						return ""
					}() + `
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 5})
				if err != nil {
					t.Fatalf("Render explicit enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
				}
				return append([]byte(nil), img.Pix...)
			}

			got := render(true)
			want := render(false)
			if !bytes.Equal(got, want) {
				t.Fatal("Lighting from ` + backdropInput + ` differs from an equivalent half-alpha height map clipped to the explicit enable-background region")
			}
			})
		}
	}
}
