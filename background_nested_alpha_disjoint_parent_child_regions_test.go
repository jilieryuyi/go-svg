package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedBackgroundAlphaPublicationDoesNotCrossDisjointRegions(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 1 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 2 0 1 1">
				<rect x="2" width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with disjoint regions: %v", err)
	}

	// The parent region [0,1) and child region [2,3) do not overlap.
	// The child therefore receives no ancestor backdrop pixels to read and
	// cannot publish a contribution into the parent snapshot. The outer
	// consumer sees only the original parent backdrop at x=0.
	for x, want := range []int{192, 128, 128, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}
