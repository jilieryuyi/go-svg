package svg2image

import "testing"

func TestPatternPercentagesWithNestedViewBoxMeetAndSlice(t *testing.T) {
	tests := []struct {
		name, preserve string
		marks, gaps [][2]int
	}{
		{
			name: "meet letterboxes vertically",
			preserve: "xMidYMid meet",
			// The 16x8 viewBox is centered in a 16x12 viewport.
			// Percentage tile geometry is 8x4 at viewBox (14,22).
			marks: [][2]int{{12, 6}, {13, 7}, {20, 6}, {12, 10}},
			gaps: [][2]int{{16, 6}, {12, 8}, {18, 6}},
		},
		{
			name: "slice crops horizontally",
			preserve: "xMidYMid slice",
			// Slice scales the viewBox by 1.5 and crops 4 viewport
			// units from each horizontal side. Tile period becomes 12x6.
			marks: [][2]int{{10, 5}, {11, 6}, {22, 5}, {10, 11}},
			gaps: [][2]int{{16, 5}, {10, 8}, {7, 5}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
						x="25%" y="25%" width="50%" height="50%">
						<rect width="2" height="2" fill="red"/>
					</pattern>
				</defs>
				<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 8"
					preserveAspectRatio="` + tt.preserve + `" overflow="hidden">
					<rect x="10" y="20" width="16" height="8" fill="url(#p)"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 48, Height: 28})
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}

			isRed := func(x, y int) bool {
				got := img.RGBAAt(x, y)
				return got.R >= 240 && got.G <= 15 && got.B <= 15 && got.A >= 240
			}
			isClear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

			for _, point := range tt.marks {
				if !isRed(point[0], point[1]) {
					t.Errorf("Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}
			for _, point := range tt.gaps {
				if !isClear(point[0], point[1]) {
					t.Errorf("Pattern tile gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}

			// The nested SVG viewport is [8,24) x [2,14), regardless
			// of whether its viewBox content is letterboxed or sliced.
			for y := 2; y < 14; y++ {
				for x := 0; x < 8; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to left at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
				for x := 24; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to right at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to top at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 14; y < 28; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to bottom at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
		})
	}
}
