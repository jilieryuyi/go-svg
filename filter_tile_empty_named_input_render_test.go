package svg2image

import "testing"

func TestSVGFilterTileWithEmptyNamedInputRemainsTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-empty" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="2" y="1" width="0" height="2" result="empty"/>
				<feFlood flood-color="blue" x="1" y="1" width="6" height="3"/>
				<feTile in="empty"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-empty)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel tiled from empty named input at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
