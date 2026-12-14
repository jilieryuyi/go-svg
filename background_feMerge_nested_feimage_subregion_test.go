package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedFeImageFeMergeRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feImage href="#nested-target" x="0" y="0" width="4" height="4"
					result="nested-image"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="nested-image"/>
				</feMerge>
			</filter>
			<rect id="nested-target" width="4" height="4" fill="lime"
				filter="url(#inner-alpha)"/>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage merge primitive subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel inside nested feImage feMerge subregion = %#v, want opaque lime", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside nested feImage feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop",
				point[0], point[1], got)
		}
	}
}
