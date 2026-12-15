package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingNonuniformAlphaAcrossShearedFractionalBoundary(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="3" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="4"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="sheared-fractional-height" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feTurbulence type="fractalNoise" baseFrequency="0.31 0.23" numOctaves="2" seed="19" result="noise"/>
						<feComponentTransfer in="noise" result="height-map"><feFuncA type="discrete" tableValues="0 0.25 1"/></feComponentTransfer>
						<PRIMITIVE in="height-map" x="0.24" y="0.22" width="0.52" height="0.56" ` + lightingAttrs + `>
							<feDistantLight azimuth="35" elevation="55"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect x="2" y="2" width="10" height="8" transform="matrix(1 0 0.35 1 0.25 0.5)" fill="black" filter="url(#sheared-fractional-height)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with non-uniform sheared fractional height field: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					p := img.RGBAAt(x, y)
					// The target's sheared bounding box is [2.95,15.75] x
					// [2.5,10.5]. The primitive subregion is strictly inside
					// that box; assert clipping to the target's conservative
					// raster bounds without overfitting fractional edge rounding.
					if p.A != 0 {
						if x < 2 || x >= 16 || y < 2 || y >= 11 {
							t.Errorf("%s leaked outside transformed target bounds at (%d,%d): %#v", primitiveTag, x, y, p)
						}
						seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 0 && p.A != 255 {
						t.Errorf("diffuse alpha at (%d,%d) = %d, want opaque when covered", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("specular alpha at (%d,%d) = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
				}
			}
			if len(seen) < 3 {
				t.Fatalf("%s produced %d distinct nontransparent pixels; want height-field variation", primitiveTag, len(seen))
			}
		})
	}
}
