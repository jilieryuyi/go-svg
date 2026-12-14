package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestComposedAffineNestedSVGRegionScopesBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 1 5 0)" overflow="visible"
		enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="8" height="8" fill="blue"/>
		<rect x="0" y="0" width="8" height="8" fill="lime" filter="url(#observe)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed affine nested SVG background fixture: %v", err)
	}

	// The nested viewport uses a rotation+shear+translation matrix. Its
	// explicit 2x2 user-space backdrop region maps to a parallelogram.
	// (4,1) lies inside that region; (3,1) and (4,3) lie inside the
	// transformed viewport but outside the explicit backdrop region.
	if got := dst.RGBAAt(4, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside composed transformed region = %#v, want opaque black", got)
	}
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside composed transformed region (%d,%d) = %#v, want lime", point[0], point[1], got)
		}
	}
}
