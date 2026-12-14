package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaFilterRegionAndPostFilterMaskComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-alpha)" mask="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with post-filter alpha mask: %v", err)
	}

	// The explicit background region is x=[2,6), y=[2,6), while the
	// independent user-space mask is x=[2,4), y=[2,6). Only their
	// intersection admits the filtered blue contribution. The other
	// three sample classes must preserve the prior half-alpha red sibling.
	if got := dst.RGBAAt(3, 3).A; got != 192 {
		t.Fatalf("alpha inside background region and mask = %d, want 192", got)
	}
	for _, point := range [][2]int{{5, 3}, {1, 3}, {7, 7}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 128 {
			t.Errorf("alpha outside background-region/mask intersection (%d,%d) = %d, want prior backdrop alpha 128", point[0], point[1], got)
		}
	}
}
