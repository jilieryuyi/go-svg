package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterFeImageRendersInternalFragment(t *testing.T) {
	for _, tc := range []struct {
		name string
		href string
	}{
		{name: "href", href: "href"},
		{name: "xlink href", href: "xlink:href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
					<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
						<feImage ` + tc.href + `="#source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			if got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("referenced fragment center pixel = %#v, want opaque red", got)
			}
			if got := color.RGBAModel.Convert(img.At(8, 8)).(color.RGBA); got.A != 0 {
				t.Fatalf("pixel outside referenced fragment = %#v, want transparent filter output", got)
			}
		})
	}
}
