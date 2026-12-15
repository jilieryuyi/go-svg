package svg2image

import "testing"

func TestSVGFilterTurbulenceForwardAndUnresolvedResultsFallBackToCurrentInput(t *testing.T) {
	const width, height = 13, 9
	render := func(reference string) []byte {
		t.Helper()
		chain := `<feTurbulence result="noise" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>`
		if reference != "" {
			chain += `<feComposite in="` + reference + `" in2="SourceGraphic" operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9">` + chain + `</filter></defs>
			<rect width="13" height="9" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render(reference=%q): %v", reference, err) }
		return append([]byte(nil), img.Pix...)
	}
	baseline := render("")
	for _, reference := range []string{"not-yet-defined", "missing-result"} {
		got := render(reference)
		if len(got) != len(baseline) { t.Fatalf("reference %q changed buffer size", reference) }
		for i := range baseline {
			if got[i] != baseline[i] {
				t.Fatalf("reference %q did not fall back to current result at byte %d: got %d, want %d", reference, i, got[i], baseline[i])
			}
		}
	}
}

func TestSVGFilterEmptyNamedResultKeepsEmptySubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="2" y="2" width="0" height="3" flood-color="red" result="empty"/>
			<feComposite in="empty" in2="SourceGraphic" operator="over"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil { t.Fatalf("Render: %v", err) }
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty named result widened its subregion at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}
