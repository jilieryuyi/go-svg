package svg2image

import "testing"

func TestSVGFilterTileUsesTransparentNamedResultDeclaredSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="tile-transparent-gaps" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="1" width="1" height="2" result="right"/>
				<feMerge result="pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="pattern"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#tile-transparent-gaps)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			phase := ((x-1)%5 + 5) % 5
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("transparent tile gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
