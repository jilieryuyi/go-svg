package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

func TestSVGLightingNamedResultCaseSensitivityAndFilterLocalScope(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="2"`
			}
			render := func(defs, target string) []byte {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
					<defs>` + defs + `</defs>` + target + `
				</svg>`
				img, err := Render([]byte(svg), Options{Width: 12, Height: 8})
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}
			makeFilter := func(id, input string) string {
				return `<filter id="` + id + `" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
					<feFlood flood-color="white" x="0" y="0" width="3" height="8" result="Height"/>
					<PRIMITIVE in="` + input + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="25" elevation="60"/>
					</PRIMITIVE>
				</filter>`
			}
			t.Run("result names are case-sensitive", func(t *testing.T) {
				defs := makeFilter("case-sensitive", "height")
				defs = strings.ReplaceAll(defs, "PRIMITIVE", primitiveTag)
				target := `<rect x="0" y="0" width="12" height="8" fill="black" filter="url(#case-sensitive)"/>`
				got := render(defs, target)
				baselineDefs := makeFilter("case-sensitive", "")
				baselineDefs = strings.ReplaceAll(baselineDefs, "PRIMITIVE", primitiveTag)
				want := render(baselineDefs, target)
				if !bytes.Equal(got, want) {
					t.Fatal("lowercase height unexpectedly resolved the result named Height; result identifiers must be case-sensitive")
				}
			})
			t.Run("named results do not leak between filter invocations", func(t *testing.T) {
				producer := `<filter id="producer" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
					<feFlood flood-color="white" result="private-height"/>
					<feOffset dx="0" dy="0"/>
				</filter>`
				consumer := makeFilter("consumer", "private-height")
				consumer = strings.ReplaceAll(consumer, "PRIMITIVE", primitiveTag)
				baseline := makeFilter("consumer", "")
				baseline = strings.ReplaceAll(baseline, "PRIMITIVE", primitiveTag)
				target := `<rect x="0" y="0" width="5" height="8" fill="white" filter="url(#producer)"/>
					<rect x="6" y="0" width="5" height="8" fill="black" filter="url(#consumer)"/>`
				got := render(producer+consumer, target)
				want := render(producer+baseline, target)
				if !bytes.Equal(got, want) {
					t.Fatal("consumer filter resolved a named result created by a different filter invocation")
				}
			})
		})
	}
}
