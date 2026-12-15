package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingRotatedNamedInputRegionDefinesInheritedOutput(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs>
					<filter id="rotated-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
						<PRIMITIVE in="height-map" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect x="2" y="2" width="8" height="8" transform="translate(16 0) rotate(90)" fill="black" filter="url(#rotated-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with rotated named input bounds: %v", primitiveTag, err)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 8 && x < 12 && y >= 4 && y < 8
					if inside {
						if got.A != 255 {
							t.Errorf("inside rotated inherited input region (%d,%d) = %#v, want opaque output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside rotated inherited input region (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
