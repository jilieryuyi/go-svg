package svg2image

import (
	"bytes"
	"testing"
	"strings"
)

func TestSVGLightingKeepsCallerBackdropAcrossNestedFeImageFilter(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="2" lighting-color="#e0c080"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="6"`
			}
			render := func(nestedBackdropRead bool) []byte {
				t.Helper()
				innerFilter, nestedFilter := "", ""
				if nestedBackdropRead {
					innerFilter = `<filter id="inner-backdrop">
						<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
						<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
					</filter>`
					nestedFilter = `filter="url(#inner-backdrop)"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
					<defs>
						` + innerFilter + `
						<filter id="outer-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8">
							<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-backdrop"/>
							<feImage href="#nested-target" x="0" y="0" width="10" height="8" result="nested-image"/>
							<PRIMITIVE in="BackgroundAlpha" ` + lightingAttrs + `>
								<feDistantLight azimuth="35" elevation="55"/>
							</PRIMITIVE>
						</filter>
						<rect id="nested-target" width="10" height="8" fill="#80c0e0" ` + nestedFilter + `/>
					</defs>
					<g enable-background="new">
						<rect width="10" height="8" fill="#d04020" opacity="0.55"/>
						<rect width="10" height="8" fill="#204080" filter="url(#outer-filter)"/>
					</g>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 10, Height: 8})
				if err != nil {
					t.Fatalf("Render nested backdrop Lighting fixture: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}

			withNestedBackdropRead := render(true)
			withoutNestedBackdropRead := render(false)
			if !bytes.Equal(withNestedBackdropRead, withoutNestedBackdropRead) {
				t.Fatal("nested feImage filter changed the caller's pinned BackgroundAlpha used by Lighting")
			}
		})
	}
}
