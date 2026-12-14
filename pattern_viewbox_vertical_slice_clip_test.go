package svg2image

import "testing"

func TestPatternViewBoxVerticalSliceClipsAtTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="3.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is scaled by 2 and aligned at the bottom of
	// each square tile. The child extends below the tile and must be clipped.
	for _, y := range []int{3, 7} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("visible vertical slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{0, 1, 2, 4, 5, 6} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("vertical slice should clip outside tile at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
