package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingAlphaStepUnderShearedTargetTransform(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="2.5" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="5"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="alpha-step-light" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<PRIMITIVE in="SourceGraphic" x="2" y="2" width="8" height="6" ` + lightingAttrs + `>
							<feDistantLight azimuth="35" elevation="55"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<g transform="matrix(1 0 0.35 1 0.25 0.5)" filter="url(#alpha-step-light)">
					<rect x="2" y="2" width="4" height="6" fill="black" opacity="0.25"/>
					<rect x="6" y="2" width="4" height="6" fill="black"/>
				</g>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with sheared SVG alpha step: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					p := img.RGBAAt(x, y)
					if p.A == 0 {
						continue
					}
					// The transformed group bounds are [2.95,12.35] x
					// [2.5,8.5]. Keep the assertion conservative at fractional edges.
					if x < 2 || x >= 13 || y < 2 || y >= 9 {
						t.Errorf("%s leaked beyond transformed alpha-step target at (%d,%d): %#v", primitiveTag, x, y, p)
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 255 {
						t.Errorf("diffuse output alpha at (%d,%d) = %d, want 255", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("specular output alpha at (%d,%d) = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
					seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
				}
			}
			if len(seen) < 2 {
				t.Fatalf("%s did not preserve distinct lighting responses across the source alpha step: %d colors", primitiveTag, len(seen))
			}
		})
	}
}
