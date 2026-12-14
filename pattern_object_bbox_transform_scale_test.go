package svg2image

import "testing"

func TestPatternObjectBoundingBoxScaleTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="scale(2)">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{2, 3} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("scaled Pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("scaled Pattern tile/content should leave x=%d transparent: %#v", x, got)
		}
	}
}
