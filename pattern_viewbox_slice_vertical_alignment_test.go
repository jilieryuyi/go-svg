package svg2image

import "testing"

func TestPatternViewBoxSliceVerticalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="top" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="0.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMid slice">
				<rect x="0" y="1.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="bottom" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="2.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="8" fill="url(#top)"/>
		<rect x="4" y="0" width="4" height="8" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="8" fill="url(#bottom)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is sliced into a square tile, producing vertical
	// offsets of 0, -2 and -4 pixels. The child rectangles are positioned in
	// source coordinates so each alignment paints rows 1-2 in each tile.
	wantRed := map[int]bool{0: true, 1: true, 4: true, 5: true, 8: true, 9: true}
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if wantRed[x] && (y == 1 || y == 2 || y == 5 || y == 6) {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("vertically aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("vertically aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
