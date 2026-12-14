package svg2image

import "testing"

func TestPatternViewBoxSliceClipsAtLeftTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="-0.5" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the left edge of each tile. Only its in-tile
	// half-column is visible; the negative half must not wrap into a gap.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("left-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

func TestPatternViewBoxSliceClipsAtTopTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="-0.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the top edge of each tile. Its negative half-row
	// is clipped, while the first in-tile row repeats at every tile origin.
	for _, y := range []int{0, 4} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("top-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{1, 2, 3, 5, 6, 7} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("top-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
