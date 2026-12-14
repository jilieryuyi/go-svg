package svg2image

import "testing"

func TestPatternViewBoxSliceCropsContentToTileViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 to fill the 1:1 tile viewport.
	// The child rectangle therefore occupies columns 2..3 in each tile.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("slice-scaled content should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("slice viewport should leave x=%d transparent, got %#v", x, got)
		}
	}
}
