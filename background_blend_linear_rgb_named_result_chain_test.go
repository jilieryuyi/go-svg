package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendLinearRGBNamedBackdropResultCanFeedAnotherBlend(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="linear-backdrop-chain" color-interpolation-filters="` + colorSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="screen" result="first-backdrop"/>
					<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#linear-backdrop-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render chained backdrop feBlend with %s: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	if srgb[3] == 0 || linear[3] == 0 {
		t.Fatalf("chained backdrop output unexpectedly transparent: sRGB=%v linearRGB=%v", srgb, linear)
	}
	if srgb == linear {
		t.Fatalf("linearRGB was not applied across named-result feBlend chain: both outputs=%v", srgb)
	}
	if linear[0] == 0 && linear[1] == 0 && linear[2] == 0 {
		t.Fatalf("linearRGB named-result chain produced black output: %v", linear)
	}
}
