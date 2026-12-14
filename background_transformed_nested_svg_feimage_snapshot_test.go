package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestTransformedNestedSVGFeImagePreservesOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		innerFilterRef := ""
		if nestedFilter {
			innerFilterRef = `filter="url(#inner-mask)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)" overflow="visible">
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerFilterRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := withNestedFilter.RGBAAt(x, y).A
			plain := withoutNestedFilter.RGBAAt(x, y).A
			switch {
			case plain >= 127 && plain <= 129:
				if got < 127 || got > 129 {
					t.Errorf("pixel (%d,%d) outside transformed feImage coverage alpha = %d, want approximately 128", x, y, got)
				}
			case plain >= 191 && plain <= 193:
				changedPixels++
				if got < 159 || got > 161 {
					t.Errorf("pixel (%d,%d) inside transformed feImage coverage alpha = %d, want approximately 160 (plain result %d)", x, y, got, plain)
				}
			default:
				t.Errorf("pixel (%d,%d) unfiltered reference alpha = %d, want approximately 128 or 192", x, y, plain)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("transformed nested SVG feImage produced no covered pixels; fixture did not exercise the viewport transform")
	}
}
