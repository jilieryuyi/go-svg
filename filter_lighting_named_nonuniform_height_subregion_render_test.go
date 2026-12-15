package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingNamedTurbulenceHeightAndPrimitiveSubregion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="4" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="8"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
				<defs><filter id="noise-light" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="12" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feTurbulence type="fractalNoise" baseFrequency="0.19 0.13" numOctaves="2" seed="7" result="height-field"/>
					<PRIMITIVE in="height-field" x="3" y="2" width="7" height="7" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="14" height="12" fill="black" filter="url(#noise-light)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 14, Height: 12})
			if err != nil {
				t.Fatalf("Render %s with named non-uniform alpha height field: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 12; y++ {
				for x := 0; x < 14; x++ {
					p := img.RGBAAt(x, y)
					inside := x >= 3 && x < 10 && y >= 2 && y < 9
					if !inside {
						if p.A != 0 {
							t.Errorf("outside %s primitive subregion (%d,%d) = %#v, want transparent", primitiveTag, x, y, p)
						}
						continue
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 255 {
						t.Errorf("inside diffuse subregion (%d,%d) alpha = %d, want 255", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("inside specular subregion (%d,%d) alpha = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
					seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
				}
			}
			if len(seen) < 3 {
				t.Fatalf("%s output has only %d distinct pixels in clipped region; expected non-uniform height-driven lighting", primitiveTag, len(seen))
			}
		})
	}
}
