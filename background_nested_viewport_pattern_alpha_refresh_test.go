package svg2image

import (
	"image"
	"strings"
	"testing"
)

// BackgroundAlpha consumed by a Pattern child Filter must track mutations
// inside the active nested SVG enable-background:new scope.
func TestNestedViewportPatternContentFilterRefreshesBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, makeBackdropOpaque bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if makeBackdropOpaque {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="nested-alpha-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background-alpha)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundAlpha fixture (opaque=%t): %v", makeBackdropOpaque, err)
		}
		return dst
	}

	translucent := render(t, false)
	opaque := render(t, true)
	before, after := translucent.RGBAAt(1, 1), opaque.RGBAAt(1, 1)
	if before.A >= after.A {
		t.Fatalf("nested viewport Pattern-content Filter did not observe refreshed BackgroundAlpha: translucent=%#v opaque=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("opaque nested BackgroundAlpha produced transparent Pattern content: %#v", after)
	}
}
