package svg2image

import (
	"bytes"
	"testing"
)

func renderGradientCurrentColorStop(t *testing.T, stopMarkup string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<g color="#8040c0">
			<defs><linearGradient id="paint">` + stopMarkup + `</linearGradient></defs>
			<rect width="12" height="6" fill="url(#paint)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render gradient stop %q: %v", stopMarkup, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGGradientStopColorCurrentColorUsesInheritedColor(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor differs from inherited color")
	}
}

func TestSVGGradientStopColorCurrentColorUsesStopLocalColorOverride(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor" style="color:#e04020"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#e04020"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor differs from stop-local computed color")
	}
}
