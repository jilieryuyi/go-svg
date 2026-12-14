package svg2image

import "testing"

func TestSVGTilePrimitiveIsClippedToItsSubregion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs>
			<filter id="tile" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6">
				<feTile x="2" y="1" width="2" height="3"/>
			</filter>
		</defs>
		<rect width="6" height="6" fill="red" filter="url(#tile)"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 4
			if inside {
				if got.R < 240 || got.A < 240 {
					t.Errorf("pixel inside feTile subregion at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside feTile subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
