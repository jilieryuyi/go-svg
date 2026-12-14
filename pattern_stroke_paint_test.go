package svg2image

import "testing"

func TestPatternPaintServerCanBeUsedForStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="stroke-pattern" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M1 4 H7" fill="none" stroke="url(#stroke-pattern)" stroke-width="2"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, point := range [][2]int{{1, 3}, {3, 3}, {5, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("Pattern stroke should paint red stripe at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {4, 3}, {6, 3}, {3, 1}, {3, 6}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("Pattern stroke tile gap or outside stroke should remain transparent at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}
