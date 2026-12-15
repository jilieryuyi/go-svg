package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterBlendForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="forward-region" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feBlend` + inAttr + ` in2="far" mode="normal" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#forward-region)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}
