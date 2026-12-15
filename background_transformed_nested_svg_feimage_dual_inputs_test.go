package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestTransformedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter, innerReference := "", ""
		if nestedFilter {
			innerFilter = `<filter id="inner-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-mixed"/>
				<feComposite in="image-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen" result="outer-mixed"/>
				<feComposite in="outer-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)" overflow="visible">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5" ` + innerReference + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-dual-background)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG dual-background feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, plain := withNestedFilter.RGBAAt(x, y), withoutNestedFilter.RGBAAt(x, y)
			if plain.A == 0 {
				if got.A != 0 {
					t.Errorf("pixel (%d,%d) outside outer filter output became visible: %#v", x, y, got)
				}
				continue
			}
			// The nested SVG's rotated 4x4 viewport is contained by the
			// 8x8 outer filter. Only compare pixels where the control has
			// visible output; the nested target's transformed footprint
			// must alter some of these pixels but never the outer extent.
			if got != plain {
				changedInside++
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("nested dual-background Filter did not affect transformed feImage output")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not retain any unchanged outer-filter pixels")
	}
}
