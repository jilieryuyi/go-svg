package svg2image

import (
	"bytes"
	"testing"
)

func TestParseComponentTransferDuplicateChannelUsesLastFunction(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0"}},
		{name: "feFuncG", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0.25"}},
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "1"}},
	}}
	functions, err := parseComponentTransfer(primitive)
	if err != nil {
		t.Fatalf("parse duplicate channel functions: %v", err)
	}
	if got := functions[0].apply(0.4); got != 1 {
		t.Fatalf("red function result = %v, want last definition result 1", got)
	}
	if got := functions[1].apply(0.4); got != 0.25 {
		t.Fatalf("green function result = %v, want 0.25", got)
	}
}

func TestSVGFilterDuplicateComponentTransferUsesLastFunctionPixels(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	duplicate := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	lastOnly := render(`<feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	if !bytes.Equal(duplicate, lastOnly) {
		t.Fatal("duplicate component transfer does not match rendering with only the last channel function")
	}
}

func TestSVGFilterDuplicateComponentTransferOrderChangesWinningFunction(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 4
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	zeroThenOne := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	oneThenZero := render(`<feFuncR type="linear" slope="0" intercept="1"/><feFuncR type="linear" slope="0" intercept="0"/>`)
	if bytes.Equal(zeroThenOne, oneThenZero) {
		t.Fatal("reversing duplicate component transfer order did not change the winning function")
	}
}
