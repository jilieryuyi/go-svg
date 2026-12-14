package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestInvalidNestedNewBackgroundAlphaDoesNotFallThroughToOuterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested BackgroundAlpha fixture: %v", err)
	}

	// The nearest new scope has a zero-width region, so its BackgroundAlpha
	// input is transparent black. It must not expose the valid outer red
	// backdrop. The filtered blue child therefore contributes no pixels.
	got := dst.RGBAAt(0, 0)
	if got.A < 126 || got.A > 130 || got.R < 126 || got.R > 130 || got.B != 0 {
		t.Fatalf("pixel after unavailable nested BackgroundAlpha = %#v, want half-alpha red only", got)
	}
}
