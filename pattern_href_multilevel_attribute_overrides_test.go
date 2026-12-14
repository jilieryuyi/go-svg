package svg2image

import "testing"

func TestPatternHrefMultiLevelAttributeOverridesComposeByNearestDefinition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" x="1" width="3"/>
			<pattern id="leaf" href="#middle" y="1" height="2"/>
		</defs>
		<rect width="8" height="6" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			wantPaint := x%3 == 1 && y%2 == 1
			got := img.RGBAAt(x, y)
			if wantPaint {
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited x/width/y/height values should paint at (%d,%d), got %#v", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("overridden multi-level tile should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
