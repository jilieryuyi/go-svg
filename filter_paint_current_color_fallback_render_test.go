package svg2image

import (
	"bytes"
	"testing"
)

func renderPaintCurrentColorFallbackInput(t *testing.T, paintInput, paintValue string) []byte {
	t.Helper()
	var target string
	switch paintInput {
	case "FillPaint":
		target = `<rect x="1" y="3" width="4" height="4" fill="` + paintValue + `" stroke="none" filter="url(#paint)"/>`
	case "StrokePaint":
		target = `<path d="M2 5H8" fill="none" stroke="` + paintValue + `" stroke-width="3" filter="url(#paint)"/>`
	default:
		t.Fatalf("unsupported paint input %q", paintInput)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="paint"><feOffset in="` + paintInput + `" dx="2"/></filter></defs>
		<g color="#8040c0">` + target + `</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(%s fallback %q): %v", paintInput, paintValue, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterFillPaintCurrentColorFallbackMatchesLiteralColor(t *testing.T) {
	got := renderPaintCurrentColorFallbackInput(t, "FillPaint", "url(#missing) currentColor")
	want := renderPaintCurrentColorFallbackInput(t, "FillPaint", "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("FillPaint currentColor fallback differs from the same explicit inherited color")
	}
}

func TestSVGFilterStrokePaintCurrentColorFallbackMatchesLiteralColor(t *testing.T) {
	got := renderPaintCurrentColorFallbackInput(t, "StrokePaint", "url(#missing) currentColor")
	want := renderPaintCurrentColorFallbackInput(t, "StrokePaint", "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("StrokePaint currentColor fallback differs from the same explicit inherited color")
	}
}
