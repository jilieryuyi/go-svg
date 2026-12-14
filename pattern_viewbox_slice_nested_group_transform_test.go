package svg2image

import "testing"

func TestPatternViewBoxSliceClippingSurvivesNestedGroupTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<g transform="scale(2 1)">
				<rect width="4" height="4" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Nested transforms place the 4×4 target in [2,10)×[1,5).
	// Pattern paint must remain clipped to the composed group transform.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("nested transformed Pattern target painted outside bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("nested transformed Pattern target produced no painted pixels")
	}
}
