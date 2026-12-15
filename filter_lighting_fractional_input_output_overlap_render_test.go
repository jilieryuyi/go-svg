package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingFractionalInputOutputOverlapEdges(t *testing.T) {
	cases := []struct {
		name, inputX, inputY, inputWidth, inputHeight string
		outputX, outputY, outputWidth, outputHeight string
		minX, minY, maxX, maxY int
	}{
		{
			name: "fractional input extends past output left and top",
			inputX: "1.25", inputY: "0.5", inputWidth: "3.5", inputHeight: "3.25",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
		},
		{
			name: "fractional input extends past output right and bottom",
			inputX: "3.25", inputY: "2.25", inputWidth: "3.5", inputHeight: "3.5",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
		},
		{
			name: "fractional input clips across all output edges",
			inputX: "0.75", inputY: "0.5", inputWidth: "6.5", inputHeight: "5.75",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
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
						<filter id="fractional-light-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.inputX + `" y="` + tc.inputY + `" width="` + tc.inputWidth + `" height="` + tc.inputHeight + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="` + tc.outputX + `" y="` + tc.outputY + `" width="` + tc.outputWidth + `" height="` + tc.outputHeight + `" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#fractional-light-overlap)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= tc.minX && x < tc.maxX && y >= tc.minY && y < tc.maxY
						if inside {
							if got.A != 255 {
								t.Errorf("inside fractional-overlap output (%d,%d) = %#v, want opaque output", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside fractional-overlap output (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}
