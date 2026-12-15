package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingInheritedNamedInputBoundsUnderShear(t *testing.T) {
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
					<filter id="sheared-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
						<PRIMITIVE in="height-map" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect x="2" y="2" width="8" height="8" transform="matrix(1 0 0.5 1 0 0)" fill="black" filter="url(#sheared-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with sheared inherited named-input bounds: %v", primitiveTag, err)
			}

			// The objectBoundingBox input region maps to [4,8]x[4,8]
			// in target coordinates. The shear x' = x + 0.5*y maps its
			// conservative device-space bounds to [6,12]x[4,8].
			seenLit := false
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 6 && x < 12 && y >= 4 && y < 8
					if !inside {
						if got.A != 0 {
							t.Errorf("outside sheared %s inherited input region (%d,%d) = %#v, want transparent", primitiveTag, x, y, got)
						}
						continue
					}
					if primitiveTag == "feDiffuseLighting" && got.A != 255 {
						t.Errorf("inside sheared diffuse region (%d,%d) alpha = %d, want opaque output", x, y, got.A)
					}
					if primitiveTag == "feSpecularLighting" && got.A != max(got.R, max(got.G, got.B)) {
						t.Errorf("inside sheared specular region (%d,%d) alpha = %d, want max RGB %d", x, y, got.A, max(got.R, max(got.G, got.B)))
					}
					if got.A != 0 {
						seenLit = true
					}
				}
			}
			if !seenLit {
				t.Fatalf("%s produced no visible pixels in the sheared inherited region", primitiveTag)
			}
		})
	}
}
