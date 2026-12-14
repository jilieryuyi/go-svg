package svg2image

import "testing"

func TestPatternViewBoxSliceClipsIntoNonSquareTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 into a 6:4 tile. The excess
	// horizontal content is cropped on the right by the Pattern viewport.
	for _, x := range []int{2, 3, 8, 9} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("non-square slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 10, 11} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("non-square slice should clip or leave gap at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
