package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendPreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) (uint8, uint8, uint8, uint8) {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend-backdrop">
					<feBlend in="` + first + `" in2="` + second + `" mode="normal"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feBlend inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got.R, got.G, got.B, got.A
	}

	imageOverAlpha := render(t, "BackgroundImage", "BackgroundAlpha")
	alphaOverImage := render(t, "BackgroundAlpha", "BackgroundImage")

	if imageOverAlpha == alphaOverImage {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha feBlend inputs produced identical pixels: %#v", imageOverAlpha)
	}
	if imageOverAlpha[0] <= alphaOverImage[0] {
		t.Fatalf("input order did not preserve BackgroundImage contribution: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
	if imageOverAlpha[3] == 0 || alphaOverImage[3] == 0 {
		t.Fatalf("feBlend produced transparent output for backdrop inputs: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
}
