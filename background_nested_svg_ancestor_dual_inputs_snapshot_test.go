package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGFilterRefreshesAncestorBackgroundAlphaAndImage(t *testing.T) {
	render := func(t *testing.T, innerFilter bool) *image.RGBA {
		t.Helper()
		filterDefinition := ""
		filterReference := ""
		if innerFilter {
			filterDefinition = `<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			filterReference = `filter="url(#inner-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + filterDefinition + `
			<filter id="ancestor-dual-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5" ` + filterReference + `/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="yellow"
				filter="url(#ancestor-dual-inputs)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG ancestor dual-input fixture (innerFilter=%t): %v", innerFilter, err)
		}
		return dst
	}

	withInnerFilter := render(t, true)
	withoutInnerFilter := render(t, false)

	// The nested Filter changes the nested SVG's completed contribution.
	// The ancestor's later Filter consumes that published result through
	// both BackgroundAlpha and BackgroundImage. Its output must therefore
	// differ from the control, while pixels beyond the nested viewport must
	// continue to observe only the original half-alpha red backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got == plain {
				t.Errorf("pixel (%d,%d) ancestor alpha with and without nested Filter is unchanged at %d", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with inner Filter: %d vs %d", x, y, got, plain)
			}
			if got < 191 || got > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192", x, y, got)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested SVG Filter did not affect any ancestor dual-input pixels")
	}
}
