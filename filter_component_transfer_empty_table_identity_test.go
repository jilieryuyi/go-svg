package svg2image

import (
	"bytes"
	"reflect"
	"testing"
)

func TestParseComponentTransferEmptyTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		t.Run(kind, func(t *testing.T) {
			fn, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncR",
				attrs: map[string]string{"type": kind},
			})
			if err != nil {
				t.Fatalf("parse empty %s tableValues: %v", kind, err)
			}
			if len(fn.values) != 0 {
				t.Fatalf("values = %#v, want empty identity table", fn.values)
			}
			for _, input := range []float64{0, 0.1, 0.5, 0.999, 1} {
				if got := fn.apply(input); got != input {
					t.Errorf("%s identity(%v) = %v, want %v", kind, input, got, input)
				}
			}
		})
	}
}

func TestParseComponentTransferWhitespaceTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		fn, err := parseComponentTransferFunction(&svgNode{
			name: "feFuncA",
			attrs: map[string]string{"type": kind, "tableValues": " \t\n "},
		})
		if err != nil {
			t.Fatalf("%s whitespace-only tableValues: %v", kind, err)
		}
		if !reflect.DeepEqual(fn.values, []float64{}) {
			t.Fatalf("%s values = %#v, want empty slice", kind, fn.values)
		}
	}
}

func TestSVGFilterComponentTransferEmptyTableValuesMatchesIdentityPixels(t *testing.T) {
	render := func(function string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + function + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#8c4ab2" fill-opacity="0.75" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", function, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	identity := render(`<feFuncR type="identity"/><feFuncA type="identity"/>`)
	emptyTable := render(`<feFuncR type="table"/><feFuncA type="table"/>`)
	emptyDiscrete := render(`<feFuncR type="discrete"/><feFuncA type="discrete"/>`)
	if !bytes.Equal(emptyTable, identity) {
		t.Fatal("empty table transfer differs from explicit identity transfer")
	}
	if !bytes.Equal(emptyDiscrete, identity) {
		t.Fatal("empty discrete transfer differs from explicit identity transfer")
	}
}
