package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRotatedNestedSVGFilterReadsPriorSiblingBackdropAndPublishesOnce(t *testing.T) {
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
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			` + nestedFilter + `
			<filter id="observe-ancestor">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
			<svg x="1" y="1" width="3" height="1"
				transform="rotate(90 2.5 1.5)" overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="6" height="4" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="6" height="4" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<rect x="0" y="0" width="6" height="4" fill="white" filter="url(#observe-ancestor)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render rotated nested SVG dual-background fixture (readNestedBackground=%t): %v", readNestedBackground, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := withNestedReads.RGBAAt(x, y)
			plain := withoutNestedReads.RGBAAt(x, y)
			// The 3x1 viewport rotates into a 1x3 device-space region.
			// Only fully interior pixel centers are asserted as changed.
			inside := x == 2 && (y == 1 || y == 2)
			if inside {
				if got == plain {
					t.Errorf("nested dual-background Filter did not affect ancestor output inside rotated viewport at (%d,%d): %#v", x, y, got)
				} else {
					changedInside++
				}
			} else if got != plain {
				t.Errorf("nested dual-background Filter leaked outside rotated viewport at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("fixture did not observe the nested dual-background Filter contribution")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not exercise pixels outside the rotated nested viewport")
	}
}
