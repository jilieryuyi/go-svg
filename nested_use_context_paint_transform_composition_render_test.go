package svg2image

import (
	"image/color"
	"testing"
)

// The context paint frame includes the referencing use transform and x/y placement.
func TestNestedUseContextFillGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"4\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" fill=\"context-fill\"/></g>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" fill=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 4
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 { t.Fatalf("left pixel = %#v, want opaque red-dominant", left) }
	if right.B <= right.R || right.A < 240 { t.Fatalf("right pixel = %#v, want opaque blue-dominant", right) }
}

// context-stroke must compose the same transformed instance frame.
func TestNestedUseContextStrokeGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"5\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" stroke=\"context-stroke\"/></g>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" stroke=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 5
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 { t.Fatalf("left stroke pixel = %#v, want red-dominant", left) }
	if right.B <= right.R || right.A < 200 { t.Fatalf("right stroke pixel = %#v, want blue-dominant", right) }
}
