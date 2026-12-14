package svg2image

import "testing"

func TestPatternInvalidHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#missing" xlink:href="#base"/>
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
				t.Fatalf("invalid non-empty href must not fall back to xlink:href; pixel (%d,%d) = %#v", x, y, got)
			}
		}
	}
}
