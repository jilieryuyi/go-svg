package svg2image

import "testing"

func TestPatternViewBoxSliceComposesWithOffsetFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feOffset dx="1" dy="0"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="url(#p)" filter="url(#shift)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice paints source columns 2-3 in each 4px tile. The offset
	// filter moves that paint one pixel right, and its explicit filter
	// region clips the final repeated tile at the right edge of the canvas.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 4 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Filter output should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Filter composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
