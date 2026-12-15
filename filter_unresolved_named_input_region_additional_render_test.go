package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterMergeForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inAttr := ""
		if input != "" {
			inAttr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="merge-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feMerge result="combined"><feMergeNode` + inAttr + `/><feMergeNode in="far"/></feMerge>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#merge-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(merge input %q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feMergeNode input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}

func TestSVGFilterCompositeForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="composite-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feComposite` + inAttr + ` in2="far" operator="over" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#composite-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(composite primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feComposite primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}
