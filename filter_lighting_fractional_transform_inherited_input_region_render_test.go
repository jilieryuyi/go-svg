package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingInheritedNamedInputBoundsUnderFractionalAndScaledTransforms(t *testing.T) {
	transforms := []struct {
		name, value string
		minX, minY, maxX, maxY int
	}{
		{name: "fractional translation", value: "translate(0.5 0.25)", minX: 4, minY: 4, maxX: 9, maxY: 9},
		{name: "non-uniform scale", value: "scale(1.5 1.25)", minX: 6, minY: 5, maxX: 12, maxY: 10},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, transform := range transforms {
			t.Run(primitiveTag+"/"+transform.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
					<defs>
						<filter id="transformed-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
							<PRIMITIVE in="height-map" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect x="2" y="2" width="8" height="8" transform="` + transform.value + `" fill="black" filter="url(#transformed-light-input)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, transform.name, err)
				}
				for y := 0; y < 16; y++ {
					for x := 0; x < 16; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= transform.minX && x < transform.maxX && y >= transform.minY && y < transform.maxY
						if inside {
							if got.A != 255 {
								t.Errorf("inside %s inherited input region (%d,%d) = %#v, want opaque output", transform.name, x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside %s inherited input region (%d,%d) = %#v, want transparent", transform.name, x, y, got)
						}
					}
				}
			})
		}
	}
}
