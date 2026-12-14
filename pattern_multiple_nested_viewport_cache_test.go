package svg2image

import "testing"

func TestPatternViewportCacheSeparatesMultipleNestedViewBoxes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="20" viewBox="0 0 60 20">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect width="2" height="20" fill="red"/>
			</pattern>
		</defs>
		<svg x="10" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
		</svg>
		<svg x="30" y="0" width="20" height="12" viewBox="5 10 20 12">
			<rect x="5" y="10" width="20" height="12" fill="url(#p)"/>
		</svg>
		<rect x="0" y="12" width="60" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 60, Height: 20})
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

	// First nested viewBox: x=13, tile width=6.
	for _, point := range [][2]int{{13, 1}, {19, 1}} {
		if !red(point[0], point[1]) {
			t.Errorf("first nested Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	if !transparent(16, 1) {
		t.Errorf("first nested Pattern gap unexpectedly painted: %#v", img.RGBAAt(16, 1))
	}

	// Second nested viewBox: x=10 in its local coordinates, tile width=10.
	for _, point := range [][2]int{{35, 1}, {45, 1}} {
		if !red(point[0], point[1]) {
			t.Errorf("second nested Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	if !transparent(40, 1) {
		t.Errorf("second nested Pattern gap unexpectedly painted: %#v", img.RGBAAt(40, 1))
	}

	// After both nested scopes exit, the root viewport must be restored:
	// x=15 and tile width=30, with the original root-sized content tile.
	if !red(15, 15) {
		t.Errorf("root Pattern mark missing after nested viewport scopes: %#v", img.RGBAAt(15, 15))
	}
	if !transparent(18, 15) {
		t.Errorf("root Pattern content leaked from a nested cache entry: %#v", img.RGBAAt(18, 15))
	}
}
