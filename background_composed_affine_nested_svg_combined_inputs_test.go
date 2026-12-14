package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestComposedAffineNestedSVGFilterReadsBothBackgroundInputsFromSameRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-masked"/>
			<feBlend in="alpha-masked" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 1 5 0)" overflow="visible"
		enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue" filter="url(#backdrop-chain)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed affine BackgroundImage/BackgroundAlpha chain: %v", err)
	}

	// Both filter inputs must describe the same transformed explicit region:
	// BackgroundAlpha gates the blue source and BackgroundImage supplies the
	// red backdrop for multiply. The resulting black contribution is then
	// composited over the half-alpha red sibling.
	if got, want := dst.RGBAAt(4, 1), (color.RGBA{A: 192}); got != want {
		t.Fatalf("pixel inside transformed region = %#v, want %#v", got, want)
	}
	// This point is inside the nested viewport but outside the explicit
	// background region. The filtered element must not consume either
	// background input there, leaving the earlier half-alpha red sibling.
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside transformed region (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}
