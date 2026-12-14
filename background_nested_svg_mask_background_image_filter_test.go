package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGMaskFilterReadsBackgroundImageWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-image)"`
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
			t.Fatalf("render nested SVG Mask BackgroundImage fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// BackgroundImage is consumed only while painting the Mask's offscreen
	// content. Its intermediate surface must not become a sibling in the
	// ancestor's backdrop; only the masked nested SVG contribution is
	// published inside the nested viewport.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y); got != plain {
				changedPixels++
			} else {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundImage Filter is unchanged: %#v", x, y, got)
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content BackgroundImage Filter did not affect the nested SVG contribution")
	}
}
