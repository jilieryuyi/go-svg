package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2">
	<defs>
		<symbol id="paint" viewBox="0 0 2 2" preserveAspectRatio="none">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</symbol>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<g enable-background="accumulate">
			<use href="#paint" x="1" y="0" width="4" height="2"/>
		</g>
		<rect x="0" y="0" width="6" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render symbol use inside accumulate backdrop fixture: %v", err)
	}

	// preserveAspectRatio=none maps the 2x2 symbol viewBox to the 4x2
	// use viewport. The first symbol column therefore covers [1,3) after
	// the use x offset. Its half-alpha contribution must publish once
	// through the nested accumulate group into the outer new scope.
	for _, point := range [][2]int{{1, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel inside symbol use (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {5, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside symbol contribution (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
