package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageCombinedBackgroundInputsPreserveCallerSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedBackgroundReads bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedBackgroundReads {
			innerFilter = `<filter id="inner-combined">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilter = `filter="url(#inner-combined)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-combined">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
				<feBlend in="nested-image" in2="BackgroundImage" mode="multiply" result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-combined)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage combined background inputs (nested reads=%t): %v", nestedBackgroundReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withNestedReads.RGBAAt(x, y)
			baseline := withoutNestedReads.RGBAAt(x, y)
			if got.A < 159 || got.A > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested combined background reads = %d, want approximately 160", x, y, got.A)
			}
			if got != baseline {
				t.Fatalf("nested combined background reads changed caller output at (%d,%d): got %#v, baseline %#v", x, y, got, baseline)
			}
		}
	}
}
