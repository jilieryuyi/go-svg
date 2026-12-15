package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterDropShadowFirstPrimitiveOmittedInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("first feDropShadow with omitted in differs from explicit SourceGraphic")
	}
}

func TestSVGFilterDropShadowAfterPrimitiveOmittedInputMatchesCurrent(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feFlood flood-color="red" x="2" y="2" width="3" height="3" result="paint"/>
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="16" height="8" fill="white" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("paint")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("feDropShadow after a prior primitive with omitted in differs from explicit previous result")
	}
}
