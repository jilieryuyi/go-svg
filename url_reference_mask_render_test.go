package svg2image

import (
	"image/color"
	"testing"
)

func TestMaskReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="red" mask="URL( '#m' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
		t.Fatalf("inside mask pixel = %#v, want visible red", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside mask pixel = %#v, want transparent", outside)
	}
}
