package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGMaskContentClipPathConstrainsCombinedBackgroundFilter(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-content-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-content-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<clipPath id="mask-content-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="1" height="2"/>
			</clipPath>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					clip-path="url(#mask-content-clip)" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask-content ClipPath/background fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInsideClip := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if x == 1 {
				if got == plain {
					t.Errorf("pixel inside Mask-content ClipPath (%d,%d) did not reflect combined Background Filter: %#v", x, y, got)
				} else {
					changedInsideClip++
				}
			} else if got != plain {
				t.Errorf("Mask-content Background Filter escaped its ClipPath at (%d,%d): with=%#v without=%#v", x, y, got, plain)
			}
			if x >= 2 && (got.A < 191 || got.A > 193) {
				t.Errorf("pixel outside nested viewport (%d,%d) alpha=%d, want original ancestor backdrop alpha about 192", x, y, got.A)
			}
		}
	}
	if changedInsideClip == 0 {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Mask-content Filter did not affect the clipped mask-content pixel")
	}
}
