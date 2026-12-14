package svg2image

import "testing"

func TestPatternViewBoxSliceComposesWithAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<mask id="window" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<rect x="3" y="0" width="5" height="4" fill="white"/>
			</mask>
		</defs>
		<rect width="8" height="4" fill="url(#p)" mask="url(#window)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice maps the Pattern child to columns 2 and 3 in each tile.
	// The alpha mask retains columns 3 through 7, leaving one red column
	// from each repeated tile at x=3 and x=7.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Mask intersection should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Mask composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
