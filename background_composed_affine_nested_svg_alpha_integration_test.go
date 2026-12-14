package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestComposedAffineNestedSVGRegionScopesBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="mask"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 1 5 0)" overflow="visible"
		enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="8" height="8" fill="lime" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="red" filter="url(#mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed affine nested SVG BackgroundAlpha fixture: %v", err)
	}

	if got := dst.RGBAAt(4, 1).A; got != 192 {
		t.Fatalf("alpha inside composed transformed region = %d, want 192", got)
	}
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("alpha outside composed transformed region (%d,%d) = %d, want 0", point[0], point[1], got)
		}
	}
}
