package svg2image

import "testing"

func TestPatternObjectBoundingBoxTransformOrderWithTranslateThenScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="translate(0.25 0) scale(2)">
				<rect width="0.25" height="1" fill="green"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{4, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.G < 240 || got.A < 240 {
			t.Fatalf("post-multiplied Pattern transform should paint x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 8, 9} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("Pattern transform order should leave x=%d transparent: %#v", x, got)
		}
	}
}
