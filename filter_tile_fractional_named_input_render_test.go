package svg2image

import "testing"

func TestSVGFilterTileUsesRasterizedFractionalNamedInputBounds(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="tile-fractional-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1.25" y="1.25" width="0.5" height="1.5" result="left"/>
				<feFlood flood-color="blue" x="3.25" y="1.25" width="0.5" height="1.5" result="right"/>
				<feMerge result="fractional-pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="fractional-pattern"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#tile-fractional-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			phase := ((x-1)%3 + 3) % 3
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("fractional tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("fractional tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("fractional tile transparent gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
