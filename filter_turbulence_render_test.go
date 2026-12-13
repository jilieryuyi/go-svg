package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterTurbulenceIsDeterministicForSeed(t *testing.T) {
	render := func(seed string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<defs><filter id="noise"><feTurbulence type="fractalNoise" baseFrequency="0.2 0.15" numOctaves="3" seed="` + seed + `"/></filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 12
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	first := render("17")
	second := render("17")
	if !bytes.Equal(first, second) {
		t.Fatal("feTurbulence output changed for identical inputs and seed")
	}
	otherSeed := render("18")
	if bytes.Equal(first, otherSeed) {
		t.Fatal("feTurbulence output should change when the seed changes")
	}
}
