package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageFeMergeHonorsExplicitPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="nested-read-alpha" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feImage href="#nested-target" x="0" y="0" width="6" height="4" result="nested-image"/>
				<feMerge x="2" y="1" width="2" height="2" result="merged">
					<feMergeNode in="nested-image"/>
					<feMergeNode in="BackgroundImage"/>
				</feMerge>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect width="6" height="4" fill="red" opacity="0.5"/>
				<rect width="6" height="4" fill="lime" filter="url(#nested-read-alpha)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage/feMerge primitive subregion fixture: %v", err)
	}

	changedInside := 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 2 && x < 4 && y >= 1 && y < 3 {
				if got.A <= 128 {
					t.Errorf("pixel inside feMerge subregion (%d,%d) = %#v, want nested merge contribution over prior backdrop", x, y, got)
				} else {
					changedInside++
				}
				continue
			}
			if got.R < 250 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("feMerge subregion did not publish any nested feImage contribution")
	}
}
