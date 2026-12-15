package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundAlphaFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background-alpha" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundAlpha" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha feTile fixture: %v", err)
	}

	// BackgroundAlpha is also a built-in filter input. Its tile source must
	// retain the complete filter region, not the preceding 2x2 CURRENT result.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{A: 255}); got != want {
		t.Fatalf("original backdrop alpha mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundAlpha feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}
