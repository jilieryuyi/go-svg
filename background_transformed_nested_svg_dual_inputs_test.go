package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestTransformedNestedSVGFilterPublishesDualBackgroundInputsOnce(t *testing.T) {
	render := func(t *testing.T, readNestedBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readNestedBackground {
			nestedFilter = `<filter id="nested-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-image"/>
				<feComposite in="with-image" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + nestedFilter + `
			<filter id="observe-ancestor">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<svg x="0" y="0" width="2" height="2" transform="translate(1 0)"
				overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="4" height="2" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#observe-ancestor)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG dual-background fixture (readNestedBackground=%t): %v", readNestedBackground, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withNestedReads.RGBAAt(x, y)
			plain := withoutNestedReads.RGBAAt(x, y)
			// The nested viewport is translated to [1,3) on the x axis.
			// Its dual-input Filter must affect the contribution published
			// to the ancestor, while pixels outside the viewport stay equal.
			if x >= 1 && x < 3 {
				if got == plain {
					t.Errorf("nested dual-background Filter did not affect ancestor output at (%d,%d): %#v", x, y, got)
				} else {
					changedInside++
				}
			} else if got != plain {
				t.Errorf("nested dual-background Filter leaked outside transformed viewport at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("fixture did not observe any nested dual-background Filter contribution")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not exercise pixels outside transformed nested viewport")
	}
}
