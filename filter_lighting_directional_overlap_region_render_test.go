package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingInputExtendingPastOutputEdgesPreservesOutputRegion(t *testing.T) {
	cases := []struct {
		name string
		inputX, inputY, inputWidth, inputHeight string
		outputX, outputY, outputWidth, outputHeight string
	}{
		{
			name: "input extends left and top",
			inputX: "1", inputY: "1", inputWidth: "5", inputHeight: "4",
			outputX: "3", outputY: "2", outputWidth: "4", outputHeight: "4",
		},
		{
			name: "input extends right and bottom",
			inputX: "4", inputY: "3", inputWidth: "4", inputHeight: "3",
			outputX: "1", outputY: "1", outputWidth: "4", outputHeight: "4",
		},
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
						<filter id="directional-light-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.inputX + `" y="` + tc.inputY + `" width="` + tc.inputWidth + `" height="` + tc.inputHeight + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="` + tc.outputX + `" y="` + tc.outputY + `" width="` + tc.outputWidth + `" height="` + tc.outputHeight + `" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#directional-light-overlap)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				minX, minY := 0, 0
				maxX, maxY := 0, 0
				switch tc.name {
				case "input extends left and top":
					minX, minY, maxX, maxY = 3, 2, 7, 6
				case "input extends right and bottom":
					minX, minY, maxX, maxY = 1, 1, 5, 5
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= minX && x < maxX && y >= minY && y < maxY
						if inside && got.A != 255 {
							t.Errorf("inside output region (%d,%d) = %#v, want opaque", x, y, got)
						} else if !inside && got.A != 0 {
							t.Errorf("outside output region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}
