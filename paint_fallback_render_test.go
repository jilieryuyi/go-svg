package svg2image

import (
	"bytes"
	"testing"
)

func renderPaintFallbackFilterFixture(t *testing.T, property, value string) []byte {
	t.Helper()
	target := ""
	if property == "fill" {
		target = `<rect x="1" y="3" width="5" height="4" fill="` + value + `" stroke="none" filter="url(#f)"/>`
	} else {
		target = `<path d="M2 5H9" fill="none" stroke="` + value + `" stroke-width="4" filter="url(#f)"/>`
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="f"><feOffset in="` + map[string]string{"fill": "FillPaint", "stroke": "StrokePaint"}[property] + `" dx="2"/></filter></defs>
		` + target + `
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(%s fallback %q): %v", property, value, err) }
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterPaintServerFallbackRendersForFillAndStroke(t *testing.T) {
	for _, tc := range []struct{ property, fallback, literal string }{
		{"fill", "url(#missing-fill) #e04020", "#e04020"},
		{"stroke", "url('#missing-stroke') #20c080", "#20c080"},
		{"fill", "url(#missing-fill) currentColor", "#8040c0"},
	} {
		t.Run(tc.property+"/"+tc.fallback, func(t *testing.T) {
			fallback := tc.fallback
			literal := tc.literal
			if literal == "#8040c0" {
				fallback = `<g color="#8040c0"><rect x="1" y="3" width="5" height="4" fill="url(#missing-fill) currentColor" stroke="none" filter="url(#f)"/></g>`
				_ = fallback
			}
			got := renderPaintFallbackFilterFixture(t, tc.property, tc.fallback)
			want := renderPaintFallbackFilterFixture(t, tc.property, tc.literal)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s paint-server fallback %q differs from literal paint %q", tc.property, tc.fallback, tc.literal)
			}
		})
	}
}
