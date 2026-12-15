package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

func TestSVGLightingNamedResultsAreIsolatedAcrossNestedFeImageFilters(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="3"`
			}
			render := func(outerLightingInput, innerLightingInput string) []byte {
				t.Helper()
				inner := `<filter id="inner" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
					<PRIMITIVE in="` + innerLightingInput + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
					<feFlood flood-color="white" result="inner-secret"/>
				</filter>`
				outer := `<filter id="outer" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
					<feFlood flood-color="white" result="outer-secret"/>
					<feImage href="#nested-shape" x="0" y="0" width="8" height="8"/>
					<feFlood flood-color="white" result="outer-secret-copy"/>
					<PRIMITIVE in="` + outerLightingInput + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
				</filter>`
				inner = strings.ReplaceAll(inner, "PRIMITIVE", primitiveTag)
				outer = strings.ReplaceAll(outer, "PRIMITIVE", primitiveTag)
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs>` + inner + outer + `</defs>
					<rect id="nested-shape" width="8" height="8" fill="#80a0c0" filter="url(#inner)"/>
					<rect width="8" height="8" fill="#406080" filter="url(#outer)"/>
				</svg>`
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render nested feImage filter: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}

			t.Run("inner filter cannot resolve outer result", func(t *testing.T) {
				got := render("", "outer-secret")
				want := render("", "")
				if !bytes.Equal(got, want) {
					t.Fatal("nested filter resolved a named result belonging to its outer filter invocation")
				}
			})
			t.Run("outer filter cannot resolve inner result", func(t *testing.T) {
				got := render("inner-secret", "")
				want := render("", "")
				if !bytes.Equal(got, want) {
					t.Fatal("outer filter resolved a named result created by nested feImage rendering")
				}
			})
			t.Run("outer result survives nested filter invocation", func(t *testing.T) {
				got := render("outer-secret", "")
				want := render("outer-secret-copy", "")
				if !bytes.Equal(got, want) {
					t.Fatal("nested filter invocation displaced an outer named result that should remain available")
				}
			})
		})
	}
}
