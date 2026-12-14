package svg2image

import "testing"

func TestPatternPercentagesResolveBeforeAncestorViewportTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(3 1) scale(1.5)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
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

	// In the nested viewBox (10,20,16,12), the percentage-derived
	// tile origin is (4,3) and its size is (8,6). The target rectangle
	// intersects repeated tiles at (12,21), (20,21), (12,27), and
	// (20,27); after the viewBox and ancestor transforms, their device
	// origins are (18,5.5), (30,5.5), (18,14.5), and (30,14.5).
	for _, point := range [][2]int{{19, 7}, {20, 8}, {31, 7}, {32, 8}, {19, 16}, {20, 17}, {31, 16}, {32, 17}} {
		if !isRed(point[0], point[1]) {
			t.Errorf("transformed nested viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{25, 7}, {27, 7}, {19, 11}, {31, 11}, {25, 16}, {19, 13}, {31, 13}, {25, 16}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("Pattern percentage content unexpectedly painted in tile gap at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// The transformed nested SVG viewport occupies device bounds [15,39) x [4,22).
	for y := 4; y < 22; y++ {
		for x := 0; x < 15; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to left at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
		for x := 39; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to right at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to top at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
	for y := 22; y < 28; y++ {
		for x := 0; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to bottom at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
}
