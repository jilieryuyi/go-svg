package svg2image

import "testing"

func TestPatternViewBoxSliceClippingSurvivesRotatedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(8 0) rotate(90)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The square target is rotated into the [4,8]×[0,4] device-space
	// bounds. Pattern content must remain clipped to that transformed shape.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if got.A != 0 {
				painted++
				if x < 4 || x >= 8 || y >= 4 {
					t.Errorf("rotated Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
				}
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated Pattern target produced no painted pixels")
	}
}
