package svg2image

import (
	"image/color"
	"testing"
)

func assertContextFallbackColor(t *testing.T, img interface{ At(x, y int) color.Color }, x, y int, want color.NRGBA) {
	t.Helper()
	got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	if got.R != want.R || got.G != want.G || got.B != want.B || got.A != want.A {
		t.Fatalf("pixel at (%d,%d) = %#v, want %#v", x, y, got, want)
	}
}

func TestContextFillUsesFallbackForCyclicGradientReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
			<g id="shape"><rect width="3" height="3" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#a) #123456"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextFallbackColor(t, img, 1, 1, color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 255})
}

func TestContextStrokeUsesFallbackForCyclicGradientReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="5">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
			<g id="shape"><rect x="1" y="1" width="3" height="3" fill="none" stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#a) #654321"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextFallbackColor(t, img, 1, 2, color.NRGBA{R: 0x65, G: 0x43, B: 0x21, A: 255})
}
