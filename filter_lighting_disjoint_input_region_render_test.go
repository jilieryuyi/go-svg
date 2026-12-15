package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingInputRegionDisjointFromPrimitiveOutputRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
				<defs>
					<filter id="disjoint-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0" y="1" width="2" height="3" result="height-map"/>
						<PRIMITIVE in="height-map" x="4" y="1" width="3" height="3" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect width="8" height="6" fill="black" filter="url(#disjoint-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 6})
			if err != nil {
				t.Fatalf("Render %s with disjoint input and output regions: %v", primitiveTag, err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 8; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 4 && x < 7 && y >= 1 && y < 4
					if inside {
						if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
							t.Errorf("inside disjoint-input lighting output (%d,%d) = %#v, want opaque white from the flat transparent height field", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside disjoint-input lighting output (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
