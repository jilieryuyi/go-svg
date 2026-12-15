package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingShearedNamedInputBoundsUseConservativeDeviceClip(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="sheared-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
						<PRIMITIVE in="height-map" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect x="2" y="2" width="8" height="8" transform="matrix(1 0.5 0.75 1 0.5 0.25)" fill="black" filter="url(#sheared-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with sheared named input bounds: %v", primitiveTag, err)
			}
			// The source height-map occupies target-local [4,8] x [4,8].
			// Transforming all four corners yields device bounds [7.5,14.5] x
			// [6.25,12.25], so conservative pixel clipping is [7,15) x [6,13).
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 7 && x < 15 && y >= 6 && y < 13
					if inside {
						if got.A != 255 {
							t.Errorf("inside sheared inherited input region (%d,%d) = %#v, want opaque output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside sheared inherited input region (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
