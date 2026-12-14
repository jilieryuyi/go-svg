package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestTransformedNestedSVGFilterKeepsOwnAndAncestorBackdropScopes(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" transform="translate(1 0)"
			overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG BackgroundAlpha fixture: %v", err)
	}

	// The translated nested viewport occupies [1,3) on the x axis. Its
	// inner filter consumes the half-alpha prior sibling, then the ancestor
	// consumes the completed nested contribution once through BackgroundAlpha.
	for _, point := range [][2]int{{1, 0}, {2, 0}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got < 238 || got > 240 {
			t.Errorf("pixel inside transformed nested SVG (%d,%d) alpha = %d, want approximately 239", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{0, 0}, {3, 0}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("pixel outside transformed nested SVG (%d,%d) alpha = %d, want 0", point[0], point[1], got)
		}
	}
}
