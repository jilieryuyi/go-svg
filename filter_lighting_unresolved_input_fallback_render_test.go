package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

func TestSVGFilterLightingForwardAndMissingInputReferencesUseDefaultInput(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			light := `<feDistantLight azimuth="0" elevation="90"/>`

			render := func(filterBody string) []byte {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="unresolved-input" color-interpolation-filters="linearRGB">` + filterBody + `</filter></defs>
					<rect width="8" height="8" fill="white" filter="url(#unresolved-input)"/>
				</svg>`
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render filter body %q: %v", filterBody, err)
				}
				return append([]byte(nil), img.Pix...)
			}

			t.Run("forward reference falls back to first primitive default", func(t *testing.T) {
				forward := `<PRIMITIVE in="defined-later" result="lit" ` + lightingAttrs + `>` + light + `</PRIMITIVE>
					<feFlood flood-color="red" result="defined-later"/>
					<feOffset in="lit" dx="0" dy="0"/>`
				baseline := `<PRIMITIVE result="lit" ` + lightingAttrs + `>` + light + `</PRIMITIVE>
					<feFlood flood-color="red"/>
					<feOffset in="lit" dx="0" dy="0"/>`
				forward = strings.ReplaceAll(forward, "PRIMITIVE", primitiveTag)
				baseline = strings.ReplaceAll(baseline, "PRIMITIVE", primitiveTag)
				if got, want := render(forward), render(baseline); !bytes.Equal(got, want) {
					t.Fatal("forward reference did not behave like an omitted in attribute on the first primitive")
				}
			})

			t.Run("missing reference falls back to previous primitive result", func(t *testing.T) {
				missing := `<feFlood flood-color="white" flood-opacity="1" result="base"/>
					<PRIMITIVE in="does-not-exist" ` + lightingAttrs + `>` + light + `</PRIMITIVE>`
				baseline := `<feFlood flood-color="white" flood-opacity="1" result="base"/>
					<PRIMITIVE ` + lightingAttrs + `>` + light + `</PRIMITIVE>`
				missing = strings.ReplaceAll(missing, "PRIMITIVE", primitiveTag)
				baseline = strings.ReplaceAll(baseline, "PRIMITIVE", primitiveTag)
				if got, want := render(missing), render(baseline); !bytes.Equal(got, want) {
					t.Fatal("missing named result did not behave like an omitted in attribute on a subsequent primitive")
				}
			})
		})
	}
}
