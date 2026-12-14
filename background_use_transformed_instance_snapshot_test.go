package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2">
	<defs>
		<rect id="paint" x="0" y="0" width="2" height="2" fill="blue" opacity="0.5"/>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<use href="#paint" x="1" transform="translate(1 0)"/>
		<rect x="0" y="0" width="6" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed use-instance backdrop fixture: %v", err)
	}

	// The referenced rectangle is translated by both the use x attribute
	// and its own transform, so its final footprint is [2,4)x[0,2).
	// Its half-alpha contribution must enter the backdrop exactly once.
	for _, point := range [][2]int{{2, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel inside transformed use instance (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {4, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside transformed use instance (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
