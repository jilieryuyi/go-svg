package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeMergeUsesLatestNamedResultAndItsSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="shared"/>
			<feFlood flood-color="blue" x="1" y="0" width="1" height="1" result="shared"/>
			<feMerge><feMergeNode in="shared"/></feMerge>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated named filter result: %v", err)
	}

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel from shadowed named result = %#v, want transparent", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel from latest named result = %#v, want opaque blue", got)
	}
}
