package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingNegativeFractionalNamedInputOrigins(t *testing.T) {
	cases := []struct {
		name, x, y, width, height string
	}{
		{name: "negative x origin", x: "-0.75", y: "1.25", width: "3.5", height: "2.5"},
		{name: "negative y origin", x: "1.25", y: "-0.5", width: "2.5", height: "3.5"},
		{name: "negative x and y origins", x: "-0.75", y: "-0.5", width: "3.5", height: "3.5"},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
					<defs>
						<filter id="negative-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.x + `" y="` + tc.y + `" width="` + tc.width + `" height="` + tc.height + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="0" y="0" width="4" height="4" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#negative-light-input)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x < 4 && y < 4
						if inside && got.A != 255 {
							t.Errorf("inside output region (%d,%d) = %#v, want opaque lighting output", x, y, got)
						} else if !inside && got.A != 0 {
							t.Errorf("outside output region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}
