package svg2image

import (
	"image/color"
	"testing"
)

// context-fill and context-stroke have no paint when no context element exists.
func TestContextPaintWithoutContextElementResolvesToNone(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"8\" height=\"4\">" +
		"<rect x=\"0\" y=\"0\" width=\"3\" height=\"3\" fill=\"context-fill\"/>" +
		"<rect x=\"4\" y=\"0\" width=\"3\" height=\"3\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/>" +
		"</svg>")
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{1, 1}, {4, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel at (%d,%d) = %#v, want transparent because no context element exists", point[0], point[1], got)
		}
	}
}
