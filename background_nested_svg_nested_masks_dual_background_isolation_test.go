package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGNestedMasksKeepCombinedBackgroundFiltersInsideViewport(t *testing.T) {
	render := func(t *testing.T, filterNestedMaskContents bool) *image.RGBA {
		t.Helper()
		innerFilter, outerFilter := "", ""
		innerFilterRef, outerFilterRef := "", ""
		if filterNestedMaskContents {
			innerFilter = `<filter id="inner-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			outerFilter = `<filter id="outer-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-mask-background)"`
			outerFilterRef = `filter="url(#outer-mask-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + outerFilter + `
			<mask id="inner-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + innerFilterRef + `/>
			</mask>
			<mask id="outer-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					mask="url(#inner-mask)" ` + outerFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#outer-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG with nested Mask-content Background Filters (enabled=%t): %v", filterNestedMaskContents, err)
		}
		return dst
	}

	withNestedFilters := render(t, true)
	withoutNestedFilters := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withNestedFilters.RGBAAt(x, y)
			plain := withoutNestedFilters.RGBAAt(x, y)
			if x < 2 {
				if got != plain {
					changedInside++
				}
			} else {
				if got != plain {
					t.Errorf("nested Mask-content Background Filters leaked outside nested SVG at (%d,%d): with=%#v without=%#v", x, y, got, plain)
				}
				if got.A < 191 || got.A > 193 {
					t.Errorf("ancestor backdrop outside nested SVG at (%d,%d) alpha=%d, want approximately 192", x, y, got.A)
				}
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("nested Mask-content BackgroundAlpha/BackgroundImage Filters did not affect the nested SVG contribution")
	}
}
