package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterTurbulencePublicRenderAcceptsFrequencyAboveFour(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="noise"><feTurbulence baseFrequency="5 6" numOctaves="2" seed="17"/></filter></defs>
		<rect width="12" height="10" fill="white" filter="url(#noise)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render rejected finite positive baseFrequency above 4: %v", err)
	}
	if img.Bounds().Dx() != 12 || img.Bounds().Dy() != 10 {
		t.Fatalf("render bounds = %v, want 12x10", img.Bounds())
	}
}

func TestSVGFilterTurbulenceLargeSeedMatchesNormalizedSeed(t *testing.T) {
	render := func(seed string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<defs><filter id="noise"><feTurbulence baseFrequency="0.2 0.15" numOctaves="3" seed="` + seed + `"/></filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 12, Height: 12})
		if err != nil {
			t.Fatalf("Render(seed=%s): %v", seed, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if !bytes.Equal(render("1000000000000"), render("2147483646")) {
		t.Fatal("large positive seed output differs from its normalized modulus ceiling")
	}
}
