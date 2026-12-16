package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterFeImagePercentEncodedFragmentRenders(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<symbol id="source-shape" viewBox="0 0 4 4">
				<rect width="4" height="4" fill="#ff0000"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#source%2Dshape" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A == 0 {
		t.Fatalf("encoded feImage fragment pixel = %#v, want opaque red", got)
	}
}
