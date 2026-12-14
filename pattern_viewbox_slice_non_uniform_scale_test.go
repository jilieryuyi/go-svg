package svg2image

import "testing"

func TestPatternViewBoxSliceClippingSurvivesNonUniformTargetScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) scale(2 1)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-uniform scale maps the 4×4 target to an 8×4 device-space
	// rectangle at [2,10)×[1,5). Pattern paint must stay within that extent.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("scaled Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("non-uniformly scaled Pattern target produced no painted pixels")
	}
}
