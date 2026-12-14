package svg2image

import "testing"

func TestPatternObjectBoundingBoxTransformMovesTileInTargetSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="translate(0.25 0)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{2, 4, 6} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("translated objectBoundingBox Pattern unexpectedly painted x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{3, 5} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("translated objectBoundingBox Pattern tile missing at x=%d: %#v", x, got)
		}
	}
}
