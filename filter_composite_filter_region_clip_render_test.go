package svg2image

import "testing"

func TestSVGCompositeInputUnionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="composite-filter-clip" filterUnits="userSpaceOnUse" x="1" y="0" width="2" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="2" y="1" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#composite-filter-clip)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left clipped pixel = %#v, want opaque red", got)
				}
			case y == 1 && x == 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("right clipped pixel = %#v, want opaque blue", got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside filter region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
