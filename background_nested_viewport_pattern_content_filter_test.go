package svg2image

import (
	"image"
	"strings"
	"testing"
)

// A Pattern child Filter must resolve BackgroundImage against the active
// nested SVG enable-background:new frame. Repainting the same target after a
// backdrop mutation must therefore build a fresh contextual tile rather than
// reuse the tile captured from the earlier nested viewport snapshot.
func TestNestedViewportPatternContentFilterRefreshesBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background">
					<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="nested-contextual-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundImage fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(1, 1), withMutation.RGBAAt(1, 1)
	if before == after {
		t.Fatalf("nested viewport Pattern-content Filter reused a stale BackgroundImage snapshot: before=%#v after=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("refreshed nested viewport Pattern-content Filter unexpectedly became transparent: %#v", after)
	}
}
