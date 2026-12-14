package svg2image

import "testing"

func TestPatternViewBoxNonZeroOriginComposesWithPatternTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="10 20 4 2" preserveAspectRatio="xMinYMid meet"
				patternTransform="translate(2 0)">
				<rect x="11" y="20" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-zero viewBox origin maps the child to tile-local x=[1,2),
	// y=[1,3). patternTransform translates the repeating tile lattice by
	// two user units, so the red column appears at x=3,7,11,15.
	for y := 0; y < 4; y++ {
		for x := 0; x < 16; x++ {
			got := img.RGBAAt(x, y)
			wantRed := (x == 3 || x == 7 || x == 11 || x == 15) && (y == 1 || y == 2)
			if wantRed {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("transformed non-zero-origin viewBox should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("unexpected paint outside transformed non-zero-origin viewBox content at (%d,%d): %#v", x, y, got)
			}
		}
	}
}
