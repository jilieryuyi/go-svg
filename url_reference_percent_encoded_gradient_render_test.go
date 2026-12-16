package svg2image

import (
	"image/color"
	"testing"
)

func TestPercentEncodedGradientFragmentRenders(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="paint-gradient"><stop offset="0" stop-color="#ff0000"/></linearGradient></defs>
		<rect width="4" height="4" fill="url(#paint%2Dgradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A == 0 {
		t.Fatalf("percent-encoded gradient pixel = %#v, want opaque red", got)
	}
}
