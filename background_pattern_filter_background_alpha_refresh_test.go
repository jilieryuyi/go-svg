package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestPatternContentFilterRefreshesAfterBackgroundAlphaChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="0" y="0" width="2" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-reads-backdrop-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="alpha-filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect x="0" y="0" width="2" height="2" fill="blue"
						filter="url(#pattern-reads-backdrop-alpha)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#alpha-filtered-pattern)"/>
				` + mutation + `
				<rect x="0" y="0" width="2" height="2" fill="url(#alpha-filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern-content BackgroundAlpha Filter (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
	if before == after {
		t.Fatalf("Pattern content BackgroundAlpha Filter reused an identical result after backdrop alpha changed: %#v", after)
	}
	if after.B < 240 || after.A < 240 {
		t.Fatalf("Pattern content Filter after opaque backdrop = %#v, want opaque blue output", after)
	}
}
