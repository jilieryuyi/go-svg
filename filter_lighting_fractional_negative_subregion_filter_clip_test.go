package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingFractionalNegativePrimitiveRegionIntersectsFilterClip(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
				<defs><filter id="fractional-negative-clip" filterUnits="userSpaceOnUse"
					x="0.5" y="0.5" width="3" height="3" primitiveUnits="userSpaceOnUse">
					<PRIMITIVE in="SourceGraphic" x="-0.75" y="1.25" width="3.5" height="2.5" ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="8" height="7" fill="black" filter="url(#fractional-negative-clip)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
			if err != nil {
				t.Fatalf("Render %s with negative/fractional primitive region and filter clip: %v", primitiveTag, err)
			}

			visible := false
			for y := 0; y < 7; y++ {
				for x := 0; x < 8; x++ {
					pixel := img.RGBAAt(x, y)
					// Intersection of primitive [-0.75,2.75)×[1.25,3.75)
					// and filter [0.5,3.5)×[0.5,3.5), conservatively
					// raster-bounded to x=[0,3), y=[1,4).
					insideIntersection := x >= 0 && x < 3 && y >= 1 && y < 4
					if insideIntersection && pixel.A != 0 {
						visible = true
					}
					if !insideIntersection && pixel.A != 0 {
						t.Errorf("outside fractional primitive/filter intersection at (%d,%d) = %#v, want transparent", x, y, pixel)
					}
				}
			}
			if !visible {
				t.Fatal("expected visible Lighting output within the clipped intersection")
			}
		})
	}
}
