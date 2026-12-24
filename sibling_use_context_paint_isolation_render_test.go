package svg2image

import (
	"image/color"
	"testing"
)

// Sibling use instances must not leak their context paint into one another.
func TestSiblingUseInstancesKeepContextFillIsolated(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"10\" height=\"3\">" +
		"<defs><g id=\"leaf\"><rect x=\"0\" y=\"0\" width=\"2\" height=\"2\" fill=\"context-fill\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" fill=\"context-fill\"/></g></defs>" +
		"<use href=\"#wrapper\" x=\"1\" fill=\"red\"/>" +
		"<use href=\"#wrapper\" x=\"6\" fill=\"blue\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	red := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	blue := color.NRGBAModel.Convert(img.At(6, 1)).(color.NRGBA)
	if red.R < 200 || red.G > 30 || red.B > 30 || red.A < 240 { t.Fatalf("first use pixel = %#v, want opaque red", red) }
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 240 { t.Fatalf("second use pixel = %#v, want opaque blue", blue) }
}

// The stroke channel has the same per-instance isolation requirement.
func TestSiblingUseInstancesKeepContextStrokeIsolated(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"10\" height=\"4\">" +
		"<defs><g id=\"leaf\"><rect x=\"0\" y=\"1.5\" width=\"2\" height=\"1\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" stroke=\"context-stroke\"/></g></defs>" +
		"<use href=\"#wrapper\" x=\"1\" stroke=\"red\"/>" +
		"<use href=\"#wrapper\" x=\"6\" stroke=\"blue\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	red := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	blue := color.NRGBAModel.Convert(img.At(6, 1)).(color.NRGBA)
	if red.R < 200 || red.G > 30 || red.B > 30 || red.A < 200 { t.Fatalf("first use stroke = %#v, want red", red) }
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 200 { t.Fatalf("second use stroke = %#v, want blue", blue) }
}
