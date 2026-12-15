package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingOutputIsClippedToFilterRegion(t *testing.T) {
	cases := []struct {
		name string
		filterX, filterY, filterWidth, filterHeight string
		primitiveX, primitiveY, primitiveWidth, primitiveHeight string
		wantVisible bool
	}{
		{
			name: "filter region partially clips primitive output",
			filterX: "2", filterY: "1", filterWidth: "3", filterHeight: "3",
			primitiveX: "0", primitiveY: "0", primitiveWidth: "8", primitiveHeight: "8",
			wantVisible: true,
		},
		{
			name: "filter region and primitive output are disjoint",
			filterX: "2", filterY: "1", filterWidth: "3", filterHeight: "3",
			primitiveX: "0", primitiveY: "0", primitiveWidth: "1", primitiveHeight: "1",
			wantVisible: false,
		},
	}

	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="white"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="lighting-clip" filterUnits="userSpaceOnUse"
						x="` + tc.filterX + `" y="` + tc.filterY + `" width="` + tc.filterWidth + `" height="` + tc.filterHeight + `"
						primitiveUnits="userSpaceOnUse">
						<PRIMITIVE in="SourceGraphic" x="` + tc.primitiveX + `" y="` + tc.primitiveY + `"
							width="` + tc.primitiveWidth + `" height="` + tc.primitiveHeight + `" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect width="8" height="8" fill="black" filter="url(#lighting-clip)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				visible := false
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						pixel := img.RGBAAt(x, y)
						insideFilter := x >= 2 && x < 5 && y >= 1 && y < 4
						insidePrimitive := x >= 0 && x < 8 && y >= 0 && y < 8
						if tc.name == "filter region and primitive output are disjoint" {
							insidePrimitive = x >= 0 && x < 1 && y >= 0 && y < 1
						}
						wantVisible := insideFilter && insidePrimitive
						if wantVisible && pixel.A != 0 {
							visible = true
						}
						if !wantVisible && pixel.A != 0 {
							t.Errorf("pixel outside filter/primitive intersection at (%d,%d) = %#v, want transparent", x, y, pixel)
						}
					}
				}
				if visible != tc.wantVisible {
					t.Fatalf("visible output = %v, want %v", visible, tc.wantVisible)
				}
			})
		}
	}
}
