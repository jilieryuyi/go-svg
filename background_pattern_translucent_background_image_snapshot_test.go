package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundImageReadsTranslucentPatternTilesAndGaps(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#observe-background-image)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render translucent Pattern BackgroundImage fixture: %v", err)
	}

	// BackgroundImage retains the actual half-alpha Pattern pixels. The
	// in operator constrains the opaque red source by that backdrop alpha;
	// compositing the result over the original Pattern produces the
	// expected premultiplied purple sample. Empty tile columns stay empty.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel over translucent Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel over transparent Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
