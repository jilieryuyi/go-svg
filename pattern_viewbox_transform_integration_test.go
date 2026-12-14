package svg2image

import "testing"

func TestPatternTransformComposesWithViewBoxTilePlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2" patternTransform="translate(2 0)">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("translated viewBox Pattern should leave x=%d transparent: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("translated viewBox content missing at x=%d: %#v", x, got)
		}
	}
}

func TestPatternTransformCSSOverrideComposesWithViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2" patternTransform="translate(6 0)"
				style="transform: translate(2px, 0px)">
				<rect width="1" height="2" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("CSS transform should move viewBox Pattern away from origin: %#v", got)
	}
	if got := img.RGBAAt(2, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("CSS transform was not composed with viewBox content mapping: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("presentation transform unexpectedly overrode inline CSS transform: %#v", got)
	}
}
