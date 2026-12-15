package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingPartiallyOverlappingInputAndOutputRegions(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
				<defs>
					<filter id="partial-light-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="1" y="2" width="3" height="2" result="height-map"/>
						<PRIMITIVE in="height-map" x="3" y="1" width="4" height="5" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect width="8" height="7" fill="black" filter="url(#partial-light-overlap)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
			if err != nil {
				t.Fatalf("Render %s with partially overlapping input/output regions: %v", primitiveTag, err)
			}
			for y := 0; y < 7; y++ {
				for x := 0; x < 8; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 3 && x < 7 && y >= 1 && y < 6
					if inside {
						if got.A != 255 {
							t.Errorf("inside partial-overlap lighting output (%d,%d) = %#v, want opaque output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside partial-overlap lighting output (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
