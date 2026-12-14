package svg2image

import "testing"

func TestPatternViewBoxSliceClippingSurvivesSkewedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) skewX(20)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// skewX(20) maps the target square to a parallelogram whose bounding
	// box is contained in x=[2, 2+4+tan(20°)*4], y=[1,5].
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x > 9 || y < 1 || y >= 5 {
				t.Errorf("skewed Pattern target painted outside conservative bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("skewed Pattern target produced no painted pixels")
	}
}
