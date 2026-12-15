package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned(t *testing.T) {
	render := func(t *testing.T, nestedBackdropReads bool) *image.RGBA {
		t.Helper()
		nestedFilter, nestedFilterRef := "", ""
		if nestedBackdropReads {
			nestedFilter = `<filter id="mask-feimage-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			nestedFilterRef = `filter="url(#mask-feimage-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + nestedFilter + `
			<filter id="mask-content-feimage">
				<feImage href="#mask-feimage-target" x="0" y="0" width="4" height="4" result="nested-image"/>
				<feComposite in="nested-image" in2="SourceGraphic" operator="in"/>
			</filter>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="white" filter="url(#mask-content-feimage)"/>
			</mask>
			<filter id="outer-filter">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#outer-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="outer-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
			<rect id="mask-feimage-target" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage inside Mask-content Filter (nestedBackdropReads=%t): %v", nestedBackdropReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changed := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedReads.RGBAAt(x, y), withoutNestedReads.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("caller alpha changed at (%d,%d) after nested Mask feImage Background reads: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changed = true
			}
		}
	}
	if !changed {
		t.Fatal("nested target Filter did not affect the feImage rendered inside Mask content")
	}
}
