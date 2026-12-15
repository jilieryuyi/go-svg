package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeMergeUnavailableBackdropSubregionRedefinesPriorNamedResult(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="shared"/>
			<feMerge x="1" y="0" width="1" height="1" result="shared">
				<feMergeNode in="BackgroundImage"/>
				<feMergeNode in="BackgroundAlpha"/>
			</feMerge>
			<feMerge><feMergeNode in="shared"/></feMerge>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable backdrop feMerge subregion named-result replacement: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got := dst.RGBAAt(x, 0); got != (color.RGBA{}) {
			t.Errorf("pixel %d = %#v, want transparent; subregion merge must replace prior named result and unavailable backdrop inputs must be transparent", x, got)
		}
	}
}
