package svg2image

import (
	"image/color"
	"testing"
)

// --- Consolidated from context_paint_cyclic_gradient_fallback_render_test.go ---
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
			<g id="shape"><rect x="1.5" y="1.5" width="3" height="3" fill="none" stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#a) #654321"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextFallbackColor(t, img, 3, 1, color.NRGBA{R: 0x65, G: 0x43, B: 0x21, A: 255})
}

// --- Consolidated from context_paint_reference_fallback_render_test.go ---
func assertContextPaintPixel(t *testing.T, img interface{ At(x, y int) color.Color }, x, y int, want string) {
	t.Helper()
	got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	switch want {
	case "blue":
		if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
			t.Fatalf("pixel at (%d,%d) = %#v, want opaque blue fallback", x, y, got)
		}
	case "green":
		if got.G != 128 || got.R != 0 || got.B != 0 || got.A != 255 {
			t.Fatalf("pixel at (%d,%d) = %#v, want opaque CSS green fallback (#008000)", x, y, got)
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
			<g id="shape"><rect x="1.5" y="1.5" width="3" height="3" fill="none" stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#not-a-gradient) green"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertContextPaintPixel(t, img, 3, 1, "green")
}

// --- Consolidated from context_paint_without_context_element_render_test.go ---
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


// L1374: custom-property substitution must preserve SVG paint-server fallback
// tokens so unresolved references can fall back during painting.
func TestContextFillCustomPropertyPreservesMissingPaintServerFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs><g id="shape"><rect width="3" height="3" fill="context-fill"/></g></defs>
		<use href="#shape" style="--paint: url(#missing-gradient) #123456; fill: var(--paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 3
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	assertContextFallbackColor(t, img, 1, 1, color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 255})
}

func TestContextStrokeCustomPropertyPreservesWrongTypePaintServerFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="5">
		<defs>
			<rect id="not-a-gradient" width="1" height="1"/>
			<g id="shape"><rect x="1.5" y="1.5" width="3" height="3" fill="none" stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" style="--paint: url(#not-a-gradient) #654321; stroke: var(--paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 5
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	assertContextFallbackColor(t, img, 1, 2, color.NRGBA{R: 0x65, G: 0x43, B: 0x21, A: 255})
}
