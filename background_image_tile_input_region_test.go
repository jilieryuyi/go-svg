package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundImageFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundImage" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage feTile fixture: %v", err)
	}

	// The preceding feFlood narrows CURRENT to 2x2. BackgroundImage is a
	// built-in filter input, however, so feTile must use the complete 8x4
	// filter region as its source tile rather than repeating that intermediate.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("original backdrop mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundImage feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}
