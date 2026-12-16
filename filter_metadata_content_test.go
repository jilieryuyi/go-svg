package svg2image

import (
	"bytes"
	"image/color"
	"testing"
)

func TestSVGFilterMetadataIsIgnoredAroundPrimitives(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f">
			<feOffset dx="2" dy="0"/>
			<feColorMatrix type="saturate" values="0"/>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="#ff0000" filter="url(#f)"/>
	</svg>`)
	withMetadata := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f">
			<metadata>document provenance</metadata>
			<feOffset dx="2" dy="0"/>
			<metadata><record>additional descriptive data</record></metadata>
			<feColorMatrix type="saturate" values="0"/>
			<metadata>trailing descriptive data</metadata>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="#ff0000" filter="url(#f)"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	want, err := Render(base, opts)
	if err != nil {
		t.Fatalf("Render baseline filter: %v", err)
	}
	got, err := Render(withMetadata, opts)
	if err != nil {
		t.Fatalf("Render filter containing metadata: %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("metadata changed SVG filter output")
	}
	pixel := got.RGBAAt(3, 2)
	if pixel.A != 255 || pixel.R != pixel.G || pixel.G != pixel.B {
		t.Fatalf("filter output at translated pixel = %#v, want opaque grayscale", pixel)
	}
	if got.RGBAAt(1, 2).A != 0 {
		t.Fatal("feOffset unexpectedly retained the unshifted source pixel")
	}
}

func TestSVGFilterMetadataBeforeFirstMergePreservesDefaultSourceGraphic(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f"><feMerge><feMergeNode/></feMerge></filter></defs>
		<rect x="1" y="1" width="3" height="2" fill="#804020" filter="url(#f)"/>
	</svg>`)
	withMetadata := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f">
			<metadata><provenance>first child is descriptive only</provenance></metadata>
			<feMerge><feMergeNode/></feMerge>
		</filter></defs>
		<rect x="1" y="1" width="3" height="2" fill="#804020" filter="url(#f)"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	want, err := Render(base, opts)
	if err != nil {
		t.Fatalf("Render baseline first-primitive feMerge: %v", err)
	}
	got, err := Render(withMetadata, opts)
	if err != nil {
		t.Fatalf("Render metadata-prefixed feMerge: %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("metadata before the first feMerge changed its default SourceGraphic input")
	}
	pixel := got.RGBAAt(2, 2)
	if pixel.R < 125 || pixel.R > 131 || pixel.G < 62 || pixel.G > 66 || pixel.B < 30 || pixel.B > 34 || pixel.A != 255 {
		t.Fatalf("first feMerge default input pixel = %#v, want opaque source color", pixel)
	}
}

// Consolidated SVG filter child content-model coverage.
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
	descriptive := render(`<title>Merge title</title><feMergeNode in="SourceGraphic"><title>First input</title></feMergeNode><desc>Merge description</desc><metadata><meta>ignored</meta></metadata><feMergeNode in="paint"/>`)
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

func TestSVGFilterComponentTransferAcceptsInertScriptElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f">
			<feComponentTransfer>
				<script>throw new Error("must not execute")</script>
				<feFuncR type="linear" slope="0" intercept="0.25">
					<script>throw new Error("must not execute")</script>
				</feFuncR>
			</feComponentTransfer>
		</filter></defs>
		<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() with inert feComponentTransfer script children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("component-transfer pixel = %#v, want approximately (64,64,128,255)", got)
	}
}

func TestSVGFilterMergeAcceptsInertScriptElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f">
			<feFlood flood-color="#00ff00" result="green"/>
			<feMerge>
				<script>throw new Error("must not execute")</script>
				<feMergeNode in="green"><script>throw new Error("must not execute")</script></feMergeNode>
			</feMerge>
		</filter></defs>
		<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() with inert feMerge script children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.G < 250 || got.R > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("feMerge pixel = %#v, want opaque green", got)
	}
}

func TestParseComponentTransferRejectsNonContentModelChildAlongsideScript(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "script"},
		{name: "feFuncR", attrs: map[string]string{"type": "identity"}, children: []*svgNode{{name: "script"}}},
		{name: "feFuncG"},
	}}
	if _, err := parseComponentTransfer(primitive); err != nil {
		t.Fatalf("script children should be inert while valid transfer functions remain accepted: %v", err)
	}
	primitive.children = append(primitive.children, &svgNode{name: "feMergeNode"})
	if _, err := parseComponentTransfer(primitive); err == nil {
		t.Fatal("expected non-content-model feMergeNode child to be rejected")
	}
}

func TestSVGFilterMergeNodeAcceptsInertAnimationContent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" result="blue"/>
			<feMerge><feMergeNode in="blue">
				<animate attributeName="in" values="blue;SourceGraphic" dur="1s"/>
				<set attributeName="in" to="SourceGraphic"/>
			</feMergeNode></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feMergeNode animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
		t.Fatalf("pixel = %#v, want static blue input (animation must remain inert)", got)
	}
}

func TestSVGFilterComponentTransferFunctionAcceptsInertAnimationContent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feComponentTransfer>
				<feFuncR type="linear" slope="0" intercept="0">
					<animate attributeName="slope" values="0;1" dur="1s"/>
					<set attributeName="intercept" to="1"/>
				</feFuncR>
			</feComponentTransfer>
		</filter></defs>
		<rect width="3" height="3" fill="#804080" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feFunc animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 0 || got.G < 62 || got.G > 66 || got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("pixel = %#v, want approximately (0,64,128,255); animation must remain inert", got)
	}
}

func TestSVGFilterMergeNodeRejectsUnsupportedChildElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f"><feFlood flood-color="blue" result="blue"/>
			<feMerge><feMergeNode in="blue"><feOffset dx="1"/></feMergeNode></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected unsupported feMergeNode child to be rejected")
	}
}
