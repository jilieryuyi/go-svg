package svg2image

import "testing"

func TestPatternWhitespaceHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="   " xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("present whitespace href must suppress legacy fallback; pixel (%d,%d) = %#v", x, y, got)
			}
		}
	}
}

func TestPatternUsesXLinkHrefWhenHrefAttributeIsAbsent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(0, 2)
	if got.B < 240 || got.A < 240 {
		t.Fatalf("xlink:href should be used when href is absent: %#v", got)
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}
