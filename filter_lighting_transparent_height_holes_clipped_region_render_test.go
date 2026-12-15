package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingNamedTransparentHeightHolesAndClippedSubregion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="5" lighting-color="#c08050"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="6"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
				<defs><filter id="cutout-light" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="12" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feTurbulence type="fractalNoise" baseFrequency="0.21 0.17" numOctaves="2" seed="11" result="noise"/>
					<feComponentTransfer in="noise" result="height-cutout"><feFuncA type="discrete" tableValues="0 1"/></feComponentTransfer>
					<PRIMITIVE in="height-cutout" x="-2.5" y="-1.5" width="10" height="9" ` + lightingAttrs + `>
						<feDistantLight azimuth="25" elevation="60"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="14" height="12" fill="black" filter="url(#cutout-light)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 14, Height: 12})
			if err != nil {
				t.Fatalf("Render %s with transparent named height holes and clipped subregion: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 12; y++ {
				for x := 0; x < 14; x++ {
					p := img.RGBAAt(x, y)
					inside := x >= 0 && x < 8 && y >= 0 && y < 8
					if !inside {
						if p.A != 0 {
							t.Errorf("outside clipped %s subregion (%d,%d) = %#v, want transparent", primitiveTag, x, y, p)
						}
						continue
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 255 {
						t.Errorf("diffuse output alpha at (%d,%d) = %d, want opaque 255", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("specular output alpha at (%d,%d) = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
					seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
				}
			}
			if len(seen) < 3 {
				t.Fatalf("%s clipped output contains only %d distinct pixels; expected variation from the transparent alpha cutout", primitiveTag, len(seen))
			}
		})
	}
}
