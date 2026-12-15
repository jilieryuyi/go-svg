package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageCannotSplitCallerBackgroundAlphaAndImageFramesWhenAlphaIsReadFirst(t *testing.T) {
	render := func(t *testing.T, nestedBackdropRead bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedBackdropRead {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<!-- Resolve BackgroundAlpha first, pinning the caller's frame. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<!-- BackgroundImage must still come from the same caller frame. -->
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with caller BackgroundAlpha-first ordering (nestedBackdropRead=%t): %v", nestedBackdropRead, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller BackgroundImage alpha changed after nested read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested Filter did not affect transformed feImage pixels when caller resolved BackgroundAlpha first")
	}
}
