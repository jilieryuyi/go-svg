package svg2image

import "testing"

func TestSVGFilterCompositeWithImplicitCurrentInputKeepsBothInputSubregions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="5" y="1" width="2" height="2" result="right"/>
				<feComposite in2="left" operator="over"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="green" filter="url(#composite)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			insideLeft := x >= 1 && x < 3 && y >= 1 && y < 3
			insideRight := x >= 5 && x < 7 && y >= 1 && y < 3
			if insideLeft {
				if got.R < 240 || got.B > 15 || got.A < 240 {
					t.Errorf("left input pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if insideRight {
				if got.B < 240 || got.R > 15 || got.A < 240 {
					t.Errorf("current input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside input union at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
