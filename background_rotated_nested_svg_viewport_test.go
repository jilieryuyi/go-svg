package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<svg x="1" y="1" width="3" height="1"
			transform="rotate(90 2.5 1.5)" overflow="hidden">
			<rect x="0" y="0" width="6" height="4" fill="blue"/>
		</svg>
		<rect x="0" y="0" width="6" height="4" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested SVG backdrop fixture: %v", err)
	}

	// The 3x1 nested viewport rotates around its center to a 1x3
	// device-space viewport. Only the two fully interior pixel centers
	// below are used for the positive assertion; edge pixels are avoided.
	for _, point := range [][2]int{{2, 1}, {2, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("pixel inside rotated viewport (%d,%d) = %#v, want opaque black", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {3, 1}, {2, 0}, {2, 3}, {4, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside rotated viewport (%d,%d) = %#v, want unmodified lime", point[0], point[1], got)
		}
	}
}
