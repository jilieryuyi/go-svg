package svg2image

import (
	"bytes"
	"testing"
)

func TestParseComponentTransferAllowsDescriptiveChildren(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "title"},
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0.75"}, children: []*svgNode{{name: "desc"}}},
		{name: "metadata"},
	}}
	functions, err := parseComponentTransfer(primitive)
	if err != nil {
		t.Fatalf("parse descriptive component-transfer children: %v", err)
	}
	if got := functions[0].apply(0.2); got != 0.75 {
		t.Fatalf("red transfer result = %v, want 0.75", got)
	}
}

func TestParseComponentTransferStillRejectsUnsupportedDynamicChildren(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "feFuncR", children: []*svgNode{{name: "animate"}}},
	}}
	if _, err := parseComponentTransfer(primitive); err == nil {
		t.Fatal("expected unsupported animation child to be rejected by the static renderer")
	}
}

func TestSVGFilterDescriptiveChildrenDoNotChangeComponentTransferPixels(t *testing.T) {
	render := func(children string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + children + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", children, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	plain := render(`<feFuncR type="linear" slope="0.5" intercept="0.1"/>`)
	descriptive := render(`<title>Transfer title</title><desc>Transfer description</desc><metadata><meta>ignored metadata</meta></metadata><feFuncR type="linear" slope="0.5" intercept="0.1"><title>Function title</title><desc>Function description</desc></feFuncR>`)
	if !bytes.Equal(plain, descriptive) {
		t.Fatal("descriptive component-transfer children changed rendered pixels")
	}
}

func TestSVGFilterDescriptiveChildrenDoNotChangeFeMergePixels(t *testing.T) {
	render := func(children string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feFlood flood-color="#204060" result="paint"/><feMerge>` + children + `</feMerge></filter></defs>
			<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", children, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	plain := render(`<feMergeNode in="SourceGraphic"/><feMergeNode in="paint"/>`)
	descriptive := render(`<title>Merge title</title><feMergeNode in="SourceGraphic"/><desc>Merge description</desc><metadata><meta>ignored</meta></metadata><feMergeNode in="paint"/>`)
	if !bytes.Equal(plain, descriptive) {
		t.Fatal("descriptive feMerge children changed rendered pixels")
	}
}

func TestSVGFilterDescriptiveOnlyFeMergeStillRequiresMergeNode(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f"><feMerge><title>Empty merge</title><desc>No nodes</desc></feMerge></filter></defs>
		<rect width="4" height="4" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	if _, err := Render([]byte(svg), opts); err == nil {
		t.Fatal("expected feMerge without feMergeNode to remain invalid")
	}
}


func TestSVGFilterPrimitiveDescriptiveChildrenDoNotChangePixels(t *testing.T) {
	tests := []struct {
		name, primitive, attributes string
	}{
		{name: "flood", primitive: "feFlood", attributes: `flood-color="#204060"`},
		{name: "offset", primitive: "feOffset", attributes: `dx="1" dy="0"`},
		{name: "blur", primitive: "feGaussianBlur", attributes: `stdDeviation="0"`},
		{name: "image", primitive: "feImage", attributes: `href="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+j2ioAAAAASUVORK5CYII="`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			render := func(children string) []byte {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="f"><` + test.primitive + " " + test.attributes + `>` + children + `</` + test.primitive + `></filter></defs>
					<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
				</svg>`
				opts := DefaultOptions()
				opts.Width, opts.Height = 8, 8
				img, err := Render([]byte(svg), opts)
				if err != nil {
					t.Fatalf("Render with descriptive children: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}
			plain := render("")
			descriptive := render(`<title>Primitive title</title><desc>Primitive description</desc><metadata><rdf:RDF xmlns:rdf="urn:rdf"><rdf:Description><custom>opaque metadata</custom></rdf:Description></rdf:RDF></metadata>`)
			if !bytes.Equal(plain, descriptive) {
				t.Fatal("descriptive children changed filter primitive pixels")
			}
		})
	}
}

func TestSVGFilterPrimitiveStillRejectsUnsupportedChildren(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f"><feFlood flood-color="red"><animate attributeName="flood-opacity" from="0" to="1"/></feFlood></filter></defs>
		<rect width="4" height="4" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	if _, err := Render([]byte(svg), opts); err == nil {
		t.Fatal("expected unsupported dynamic child to remain rejected")
	}
}
