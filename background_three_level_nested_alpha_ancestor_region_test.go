package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestThreeLevelNestedBackgroundAlphaUsesEveryAncestorRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 4 1">
			<rect width="5" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 2 1">
				<g enable-background="new 2 0 2 1">
					<rect x="2" width="1" height="1" fill="lime" opacity="0.5"
						filter="url(#read-background-alpha)"/>
				</g>
			</g>
			<rect width="5" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 5, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-level nested BackgroundAlpha scopes: %v", err)
	}

	// The leaf region [2,4) overlaps the middle [1,3) and root [0,4)
	// only at x=2. The leaf contribution must pass through both ancestor
	// publication boundaries; x=1 and x=3 retain the root backdrop, while
	// x=0 is root-only and x=4 is outside the root region.
	for x, want := range []int{192, 192, 220, 192, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}
