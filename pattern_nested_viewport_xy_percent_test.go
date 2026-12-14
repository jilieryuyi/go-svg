package svg2image

import "testing"

func TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="25%" width="50%" height="50%">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
		</svg>
		<rect x="0" y="0" width="16" height="12" fill="url(#p)"/>
		<rect x="0" y="12" width="16" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatal(err)
	}

	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	transparent := func(x, y int) bool {
		return img.RGBAAt(x, y).A == 0
	}

	// Root viewport: x=10, y=6, tile size=20x12.
	for _, point := range [][2]int{{10, 6}, {11, 7}, {10, 18}} {
		if !red(point[0], point[1]) {
			t.Errorf("root viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{10, 2}, {10, 13}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("root viewport Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// Nested viewBox 10 20 12 12: x=3, y=3, tile size=6x6.
	// The viewBox transform maps visible repeated marks to device positions (25,1) and (31,7).
	for _, point := range [][2]int{{25, 1}, {26, 2}, {31, 7}} {
		if !red(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{28, 1}, {25, 4}, {31, 4}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}
