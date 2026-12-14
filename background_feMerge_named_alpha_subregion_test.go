package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeMergeNamedBackgroundAlphaResultRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="merge-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-derived"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="alpha-derived"/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#merge-subregion)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render named BackgroundAlpha result in feMerge subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel inside feMerge subregion = %#v, want opaque blue named result over backdrop", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop", point[0], point[1], got)
		}
	}
}
