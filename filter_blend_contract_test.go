package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestSVGFilterBlendDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("SourceGraphic"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feBlend in must default to SourceGraphic")
	}
}

func TestSVGFilterBlendDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("backdrop"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feBlend in after a primitive must default to its previous result")
	}
}

func TestSVGFilterBlendRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feBlend mode="normal"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feBlend without required in2 must be rejected")
	}
}

func TestSVGFilterBlendDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(2, 2, 4, 4), filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterBlendDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want clipped union %v", got, want)
	}
}
