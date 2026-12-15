package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingReadsLatestReusedNamedResultAfterInterveningPrimitives(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><filter id="lighting-result-reuse" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
					<feFlood flood-color="white" x="0" y="0" width="2" height="4" result="height"/>
					<feFlood flood-color="red" x="2" y="0" width="2" height="4" result="intervening"/>
					<feFlood flood-color="white" x="5" y="0" width="2" height="4" result="height"/>
					<PRIMITIVE in="height" x="0" y="0" width="8" height="4" ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="8" height="4" fill="black" filter="url(#lighting-result-reuse)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render %s reading a redefined named result: %v", primitiveTag, err)
			}

			latestResultVisible := false
			for y := 0; y < 4; y++ {
				for x := 0; x < 8; x++ {
					pixel := img.RGBAAt(x, y)
					inLatestResult := x >= 5 && x < 7
					if inLatestResult && pixel.A != 0 {
						latestResultVisible = true
					}
					if !inLatestResult && pixel.A != 0 {
						t.Errorf("%s output outside latest height result at (%d,%d) = %#v, want transparent", primitiveTag, x, y, pixel)
					}
				}
			}
			if !latestResultVisible {
				t.Fatalf("%s produced no output from the most recent result named height", primitiveTag)
			}
		})
	}
}
