package svg2image

import (
	"image/color"
	"testing"
)

func assertContextPaintPixel(t *testing.T, img interface{ At(x, y int) color.Color }, x, y int, want string) {
	t.Helper()
	got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	switch want {
	case "blue":
		if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
			t.Fatalf("pixel at (%d,%d) = %#v, want opaque blue fallback", x, y, got)
		}
	case "green":
		if got.G < 200 || got.R > 40 || got.B > 40 || got.A < 240 {
			t.Fatalf("pixel at (%d,%d) = %#v, want opaque green fallback", x, y, got)
		}
	}
}

func TestContextFillPreservesMissingPaintServerFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs><g id="shape"><rect width="3" height="3" fill="context-fill"/></g></defs>
		<use href="#shape" fill="url(#missing-gradient) blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextPaintPixel(t, img, 1, 1, "blue")
}

func TestContextStrokePreservesWrongTypePaintServerFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="5">
		<defs>
			<rect id="not-a-gradient" width="1" height="1"/>
			<g id="shape"><rect x="1" y="1" width="3" height="3" fill="none" stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#not-a-gradient) green"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextPaintPixel(t, img, 1, 2, "green")
}
