package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedFilterRefreshesBothBackdropInputsAcrossSiblingScopes(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		low := `<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-dual)"/>
		</g>`
		high := `<g enable-background="new">
			<rect x="2" y="0" width="2" height="2" fill="lime" opacity="0.75"/>
			<rect x="2" y="0" width="2" height="2" fill="blue" filter="url(#shared-dual)"/>
		</g>`
		if reverse {
			low = strings.ReplaceAll(low, `x="0"`, `x="2"`)
			high = strings.ReplaceAll(high, `x="2"`, `x="0"`)
			low, high = high, low
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs><filter id="shared-dual">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="BackgroundImage" in2="alpha-gated" mode="screen"/>
			</filter></defs>` + low + high + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared dual-input filter (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	for _, reverse := range []bool{false, true} {
		got := render(t, reverse)
		for y := 0; y < 2; y++ {
			lowAlpha := got.RGBAAt(0, y).A
			highAlpha := got.RGBAAt(2, y).A
			if lowAlpha < 110 || lowAlpha > 150 {
				t.Errorf("reverse=%t low-backdrop alpha=%d, want a result reflecting the 25%% backdrop", reverse, lowAlpha)
			}
			if highAlpha < 225 || highAlpha > 255 {
				t.Errorf("reverse=%t high-backdrop alpha=%d, want a result reflecting the 75%% backdrop", reverse, highAlpha)
			}
			if highAlpha <= lowAlpha+70 {
				t.Errorf("reverse=%t shared filter did not refresh both backdrop inputs between sibling scopes: low=%d high=%d", reverse, lowAlpha, highAlpha)
			}
		}
	}
}
