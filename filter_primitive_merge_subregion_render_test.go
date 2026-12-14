package svg2image

import "testing"

func TestSVGFilterMergeOutputPreservesUnionOfNamedInputSubregions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<filter id="merge-union" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2" result="right"/>
				<feMerge><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
			</filter>
		</defs>
		<rect width="10" height="6" fill="white" filter="url(#merge-union)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y >= 1 && y < 3 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("left merge input at (%d,%d) = %#v, want opaque red", x, y, got) }
			case y >= 1 && y < 3 && x >= 7 && x < 9:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 { t.Errorf("right merge input at (%d,%d) = %#v, want opaque blue", x, y, got) }
			default:
				if got.A != 0 { t.Errorf("pixel outside merge input union at (%d,%d) = %#v, want transparent", x, y, got) }
			}
		}
	}
}
