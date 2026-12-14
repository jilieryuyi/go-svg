package svg2image

import (
	"image/color"
	"testing"
)

func TestPatternHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="href-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="xlink-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#href-base" xlink:href="#xlink-base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	got := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("unprefixed href should take precedence over xlink:href: %#v", got)
	}
	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}
