package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendPrimitiveColorInterpolationOverridesFilter(t *testing.T) {
	render := func(t *testing.T, filterSpace, primitiveSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend" color-interpolation-filters="` + filterSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply" color-interpolation-filters="` + primitiveSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render filter space %q with primitive space %q: %v", filterSpace, primitiveSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	primitiveSRGB := render(t, "linearRGB", "sRGB")
	filterSRGB := render(t, "sRGB", "sRGB")
	if primitiveSRGB != filterSRGB {
		t.Fatalf("primitive sRGB override = %v, filter sRGB baseline = %v", primitiveSRGB, filterSRGB)
	}

	primitiveLinear := render(t, "sRGB", "linearRGB")
	filterLinear := render(t, "linearRGB", "linearRGB")
	if primitiveLinear != filterLinear {
		t.Fatalf("primitive linearRGB override = %v, filter linearRGB baseline = %v", primitiveLinear, filterLinear)
	}

	if primitiveSRGB == primitiveLinear {
		t.Fatalf("fixture does not distinguish primitive sRGB %v from linearRGB %v", primitiveSRGB, primitiveLinear)
	}
}
