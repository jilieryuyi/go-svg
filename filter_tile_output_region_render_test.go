package svg2image

import "testing"

func TestSVGTileExplicitEmptyOutputRegionStaysTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-empty-output" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="tile-source"/>
				<feTile in="tile-source" x="3" y="1" width="0" height="2"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-empty-output)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel from empty feTile output region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTilePartialOutputRegionKeepsInputTilePhase(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="tile-partial-output" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="3" y="1" width="1" height="2" result="right"/>
				<feMerge result="pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="pattern" x="5"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#tile-partial-output)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x < 5 {
				if got.A != 0 {
					t.Errorf("pixel outside partial feTile output region at (%d,%d) = %#v, want transparent", x, y, got)
				}
				continue
			}
			phase := ((x-1)%4 + 4) % 4
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("partial tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("partial tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("partial tile transparent gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
