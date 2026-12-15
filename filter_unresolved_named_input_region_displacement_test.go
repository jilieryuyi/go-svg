package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionDisplacementMapForwardInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	far := image.Rect(12, 11, 16, 15)
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in": "future", "in2": "far"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, map[string]image.Rectangle{"far": far})
	if want := current.Union(far); got != want {
		t.Fatalf("displacement map input region = %v, want CURRENT fallback union %v", got, want)
	}
}

func TestSVGFilterDisplacementMapForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="displacement-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feDisplacementMap` + inAttr + ` in2="far" scale="2" xChannelSelector="R" yChannelSelector="G" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#displacement-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(displacement map primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feDisplacementMap primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}
