package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundCapturePublishesTranslucentPatternTilesOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render translucent Pattern backdrop fixture: %v", err)
	}

	// Each 2x2 tile paints only its left column. The translucent Pattern
	// contribution must be captured once, with the tile's transparent gap
	// preserved for the later BackgroundAlpha consumer.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in translucent Pattern tile (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in transparent Pattern tile gap (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}
