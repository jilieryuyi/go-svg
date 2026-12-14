package svg2image

import "testing"

func TestSVGFilterEmptyNamedResultPartialRegionDoesNotExpandToCurrent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="empty-partial-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="0" y="0" width="0" height="5" result="empty"/>
				<feFlood flood-color="red" x="1" y="1" width="6" height="3" result="visible"/>
				<feComposite in="empty" in2="empty" operator="arithmetic" k4="1" x="2"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#empty-partial-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel after partial primitive referencing empty named result at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
