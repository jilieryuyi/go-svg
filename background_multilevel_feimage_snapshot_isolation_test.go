package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestMultiLevelFeImageBackgroundAlphaKeepsOuterBackdropSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="outer-backdrop-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" x="0" y="0" width="2" height="2" fill="lime" ` + func() string {
				if nestedFilter {
					return `filter="url(#inner-mask)"`
				}
				return ""
			}() + `/>
			<rect id="middle-target" x="0" y="0" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="url(#outer-backdrop-pattern)"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render multi-level feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			// The inner BackgroundAlpha read intentionally changes the
			// referenced image's alpha from 255 to 128. The outer filter must
			// still read the original sibling backdrop (alpha 128), producing
			// alpha 64 before compositing over it (final alpha 160). Without
			// the inner filter, the outer result is alpha 128 (final alpha 192).
			if got := withNestedFilter.RGBAAt(x, y).A; got < 159 || got > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested BackgroundAlpha = %d, want approximately 160", x, y, got)
			}
			if got := withoutNestedFilter.RGBAAt(x, y).A; got < 191 || got > 193 {
				t.Fatalf("pixel (%d,%d) alpha without nested BackgroundAlpha = %d, want approximately 192", x, y, got)
			}
		}
	}
}
