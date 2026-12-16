package svg2image

import (
	"image/color"
	"testing"
)

func TestSVG2PaintServerNoneFallbackRendersNoPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<rect width="4" height="4" fill="url(#missing) none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("none fallback pixel = %#v, want transparent", got)
	}
}
