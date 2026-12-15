package svg2image

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseComponentTransferTableValuesSVGNumberList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{name: "whitespace separators", raw: "0.1 0.2 0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma separators", raw: "0.1,0.2,0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma whitespace separators", raw: "0.1, 0.2 ,\t0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "adjacent signed numbers", raw: "0.1-0.2+0.3", want: []float64{0.1, -0.2, 0.3}},
		{name: "adjacent exponent numbers", raw: "1e-1-2E-1", want: []float64{0.1, -0.2}},
		{name: "leading decimal and explicit plus", raw: ".25 +.5", want: []float64{0.25, 0.5}},
		{name: "signed number after comma", raw: "0.1,-0.2", want: []float64{0.1, -0.2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "table", "tableValues": tt.raw},
			})
			if err != nil {
				t.Fatalf("parseComponentTransferFunction(%q): %v", tt.raw, err)
			}
			if !reflect.DeepEqual(got.values, tt.want) {
				t.Fatalf("tableValues = %#v, want %#v", got.values, tt.want)
			}
		})
	}
}

func TestParseComponentTransferTableValuesRejectsMalformedNumberLists(t *testing.T) {
	for _, raw := range []string{
		",0.1",
		"0.1,",
		"0.1,,0.2",
		"0.1, ,0.2",
		"0.1.2",
		"0.1x0.2",
		"0.1e",
		"0.1e+",
		"0.1\u00a00.2",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "discrete", "tableValues": raw},
			})
			if err == nil {
				t.Fatalf("expected malformed tableValues %q to be rejected", raw)
			}
		})
	}
}

func TestParseComponentTransferTableValuesEnforcesCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 257)
	_, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err == nil {
		t.Fatal("expected more than 256 table values to be rejected")
	}
}

func TestParseComponentTransferTableValuesAcceptsCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 256)
	got, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err != nil {
		t.Fatalf("expected exactly 256 table values to be accepted: %v", err)
	}
	if len(got.values) != 256 {
		t.Fatalf("table value count = %d, want 256", len(got.values))
	}
}
