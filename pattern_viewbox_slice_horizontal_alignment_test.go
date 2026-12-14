package svg2image

import "testing"

func TestPatternViewBoxSliceHorizontalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="left" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMidYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="right" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect x="3" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#left)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#right)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// For a 4x2 viewBox sliced into a 4x4 tile, the horizontal alignment
	// offsets are 0, -2 and -4 device pixels. Each fixture positions its
	// child so that the expected visible pair distinguishes that alignment.
	wantRed := map[int]bool{2: true, 3: true, 4: true, 5: true, 10: true, 11: true}
	for y := 0; y < 4; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if wantRed[x] {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
