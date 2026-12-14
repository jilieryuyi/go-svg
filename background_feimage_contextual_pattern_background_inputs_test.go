package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeImageNestedContextualPatternFilterReadsBothBackgroundInputs(t *testing.T) {
	render := func(t *testing.T, readBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readBackground {
			nestedFilter = `<filter id="nested-pattern-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-pattern-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<pattern id="feimage-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="0.25" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + nestedFilter + `
			<svg id="feimage-context-target" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="4" height="4" fill="url(#feimage-context-pattern)"/>
				<rect x="0" y="0" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<filter id="nested-context-image" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feImage href="#feimage-context-target" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#nested-context-image)"/>
	</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feImage nested contextual Pattern/background fixture (readBackground=%t): %v", readBackground, err)
		}
		return dst
	}

	withBackgroundReads := render(t, true)
	withoutBackgroundReads := render(t, false)
	changedMarks, unchangedGaps := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := withBackgroundReads.RGBAAt(x, y)
			plain := withoutBackgroundReads.RGBAAt(x, y)
			// The nested Pattern has 2-device-pixel marks followed by
			// 2-device-pixel gaps after feImage scales its 4x4 viewport.
			inMark := x%4 < 2
			if inMark {
				if got == plain {
					t.Errorf("nested BackgroundImage/BackgroundAlpha Filter did not affect Pattern mark at (%d,%d): %#v", x, y, got)
				} else {
					changedMarks++
				}
			} else if got != plain {
				t.Errorf("nested Background Filter changed transparent Pattern gap at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedGaps++
			}
		}
	}
	if changedMarks == 0 {
		t.Fatal("nested feImage Filter did not change any contextual Pattern mark")
	}
	if unchangedGaps == 0 {
		t.Fatal("fixture did not exercise any transparent contextual Pattern gaps")
	}
}
