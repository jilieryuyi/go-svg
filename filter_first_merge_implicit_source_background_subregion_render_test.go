package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFirstFeMergeImplicitSourceGraphicAndBackgroundImageRespectSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="blue" filter="url(#first-merge)"/>
		</g>
		<defs>
			<filter id="first-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode/>
					<feMergeNode in="BackgroundImage"/>
				</feMerge>
			</filter>
		</defs>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render first-primitive feMerge fixture: %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 2 && x < 4 && y >= 1 && y < 3 {
				if got.B < 100 || got.R < 100 || got.G > 15 || got.A < 240 {
					t.Errorf("first feMerge output at (%d,%d) = %#v, want opaque blend of SourceGraphic and BackgroundImage", x, y, got)
				}
				continue
			}
			if got.R < 250 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel outside first feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}
