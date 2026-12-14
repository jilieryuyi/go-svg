package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestTransformedNestedSVGBackgroundRegionClipsBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="1" y="1" width="2" height="2" transform="translate(1 0)" overflow="hidden" enable-background="new 0 0 1 2">
		<rect x="0" y="0" width="6" height="4" fill="lime" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="red" filter="url(#mask-by-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG BackgroundAlpha fixture: %v", err)
	}

	// The one-unit region maps to device x=[2,3). The half-alpha first
	// sibling is visible to BackgroundAlpha only in that transformed column.
	if got := dst.RGBAAt(2, 1).A; got != 192 {
		t.Fatalf("alpha inside transformed background region = %d, want 192", got)
	}
	if got := dst.RGBAAt(3, 1).A; got != 0 {
		t.Fatalf("alpha outside transformed background region = %d, want 0", got)
	}
	if got := dst.RGBAAt(1, 1).A; got != 0 {
		t.Fatalf("alpha before transformed viewport = %d, want 0", got)
	}
	if got := dst.RGBAAt(4, 1).A; got != 0 {
		t.Fatalf("alpha after transformed viewport = %d, want 0", got)
	}
}
