package svg2image

import (
	"strings"
	"testing"
)

func FuzzParseGradientReference(f *testing.F) {
	for _, seed := range []string{
		"url(#paint)", "url('#paint')", "url(\"#paint\")",
		"url(https://example.invalid/paint.svg#id)", "none", "", "url(#)",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		_ = parseGradientReference(raw)
	})
}

func FuzzRenderSmallSVG(f *testing.F) {
	seeds := []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M1 1 C9 1 9 9 1 9 Z" fill="blue"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><linearGradient id="g"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs><circle cx="4" cy="4" r="3" fill="url(#g)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="red"/></pattern></defs><rect width="8" height="8" fill="url(#p)"/></svg>`,
	}
	for _, seed := range seeds { f.Add(seed) }
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 || !strings.Contains(source, "<svg") { return }
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		_, _ = Render([]byte(source), opts)
	})
}

func BenchmarkRenderGradientStroke(b *testing.B) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
		<defs><linearGradient id="g" x1="0" y1="0" x2="256" y2="256" gradientUnits="userSpaceOnUse">
			<stop offset="0" stop-color="#ff3300"/><stop offset="1" stop-color="#2255ff"/>
		</linearGradient></defs>
		<path d="M16 128 C48 8 208 248 240 128" fill="none" stroke="url(#g)" stroke-width="18" stroke-linecap="round" stroke-linejoin="round"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 256, 256
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Render(source, opts); err != nil { b.Fatal(err) }
	}
}

func BenchmarkRenderPattern(b *testing.B) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="16" height="16" patternTransform="rotate(15)">
			<rect width="8" height="16" fill="#2255ff"/><circle cx="12" cy="8" r="2" fill="#ff3300"/>
		</pattern></defs>
		<rect width="256" height="256" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 256, 256
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Render(source, opts); err != nil { b.Fatal(err) }
	}
}
