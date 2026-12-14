package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestTransformedNestedSVGBackgroundRegionClipsFilterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<svg x="1" y="1" width="2" height="2" transform="translate(1 0)" overflow="hidden" enable-background="new 0 0 1 2">
		<rect x="0" y="0" width="6" height="4" fill="blue"/>
		<rect x="0" y="0" width="6" height="4" fill="lime" filter="url(#observe)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG background region fixture: %v", err)
	}

	// The transformed viewport begins at device x=2. Its explicit one-unit
	// background region maps to x=[2,3), so only that column exposes the blue
	// prior sibling to BackgroundImage.
	for _, point := range [][2]int{{2, 1}, {2, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("pixel inside transformed background region (%d,%d) = %#v, want opaque black", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 1}, {3, 2}, {1, 1}, {4, 1}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside transformed background region (%d,%d) = %#v, want unmodified lime", point[0], point[1], got)
		}
	}
}
