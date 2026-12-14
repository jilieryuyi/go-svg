package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundImageFilterRegionAndPostFilterMaskComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-image">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-image)" mask="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage filter with post-filter alpha mask: %v", err)
	}

	// BackgroundImage supplies the half-alpha red backdrop to multiply.
	// The independent mask admits only x=[2,4), while the explicit
	// background region is x=[2,6), y=[2,6).
	if got, want := dst.RGBAAt(3, 3), (color.RGBA{R: 85, A: 192}); got != want {
		t.Fatalf("pixel inside background region and mask = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{5, 3}, {1, 3}, {7, 7}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside background-region/mask intersection (%d,%d) = %#v, want prior half-alpha red backdrop %#v", point[0], point[1], got, want)
		}
	}
}
