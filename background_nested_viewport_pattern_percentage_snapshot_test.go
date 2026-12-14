package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="nested-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2" fill="url(#nested-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested-viewBox Pattern backdrop fixture: %v", err)
	}

	// The active nested viewBox is 4x2 user units mapped to an 8x4
	// viewport. Pattern width=50% therefore produces a 2-unit tile
	// (four device pixels); each tile paints its first one-unit column.
	for _, point := range [][2]int{{0, 0}, {1, 3}, {4, 0}, {5, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in nested viewport Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{2, 0}, {3, 3}, {6, 0}, {7, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in nested viewport Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
