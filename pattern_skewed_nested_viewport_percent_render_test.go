package svg2image

import "testing"

func TestPatternPercentagesRenderInsideSkewedNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="skewX(15)">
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

	// The percentage-derived tile lattice starts at (4,3) with an 8x6
	// period. Within the target, repeated marks begin at (12,21),
	// (20,21), (12,27), and (20,27). The nested viewBox maps these
	// to (10,3), (18,3), (10,9), and (18,9) before ancestor skewX(15).
	for _, point := range [][2]int{{11, 4}, {19, 4}, {13, 10}, {21, 10}} {
		if !isRed(point[0], point[1]) {
			t.Errorf("skewed nested viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{16, 4}, {24, 4}, {17, 10}, {25, 10}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("skewed nested viewport Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// The skewed viewport is a parallelogram. These samples lie outside
	// its transformed left/right edges or beyond its top/bottom edges.
	for _, point := range [][2]int{{8, 5}, {27, 5}, {10, 13}, {29, 13}, {10, 1}, {20, 1}, {20, 15}, {30, 15}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("Pattern escaped skewed nested viewport at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}
