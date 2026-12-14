package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGMaskFilterReadsBackgroundWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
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
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask BackgroundAlpha fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// The Mask's own Filter reads the active BackgroundAlpha while rendering
	// its offscreen content. Its intermediate white mask must not be
	// published as a painted sibling or replace the ancestor backdrop.
	// The changed mask coverage should affect only the nested SVG viewport;
	// outside that viewport the ancestor still sees the original backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundAlpha Filter is unchanged: %#v", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
			if got.A < 191 || got.A > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192 from original backdrop", x, y, got.A)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content Filter did not affect the nested SVG contribution")
	}
}
