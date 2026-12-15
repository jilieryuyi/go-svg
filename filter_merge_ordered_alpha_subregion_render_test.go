package svg2image

import "testing"

func TestSVGFilterFeMergePreservesOrderedAlphaInsideExplicitSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="ordered-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" result="red-layer"/>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue-layer"/>
				<feFlood flood-color="lime" flood-opacity="0" result="transparent-layer"/>
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode in="red-layer"/>
					<feMergeNode in="blue-layer"/>
					<feMergeNode in="transparent-layer"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="6" height="4" fill="white" filter="url(#ordered-merge)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render ordered feMerge with explicit subregion: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 3
			if !inside {
				if got.A != 0 {
					t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want transparent", x, y, got)
				}
				continue
			}
			if got.R < 61 || got.R > 67 || got.G != 0 || got.B < 125 || got.B > 131 || got.A < 188 || got.A > 194 {
				t.Errorf("ordered feMerge pixel (%d,%d) = %#v, want premultiplied RGBA near (64,0,128,191)", x, y, got)
			}
		}
	}
}
