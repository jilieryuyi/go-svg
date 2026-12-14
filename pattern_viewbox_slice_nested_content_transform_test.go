package svg2image

import "testing"

func TestPatternViewBoxSliceClipsNestedTransformedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<g transform="translate(0.5 0)">
					<g>
						<rect x="1" y="0" width="1" height="2" fill="red"/>
					</g>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested content Group shifts the rectangle by one tile-space pixel
	// after the viewBox scale. Only its final column remains inside each tile.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("nested slice content should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("nested slice content should be clipped or transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
