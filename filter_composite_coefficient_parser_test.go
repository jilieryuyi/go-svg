package svg2image

import "testing"

func TestParseCompositeCoefficientSVGNumberGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{name: "omitted defaults to zero", raw: "", want: 0},
		{name: "integer", raw: "2", want: 2},
		{name: "signed decimal with exponent", raw: " -1.25e+2 ", want: -125},
		{name: "leading decimal point", raw: ".5", want: 0.5},
		{name: "trailing decimal point", raw: "1.", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseCompositeCoefficient(tc.raw)
			if err != nil {
				t.Fatalf("parseCompositeCoefficient(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseCompositeCoefficientRejectsNonSVGNumbers(t *testing.T) {
	for _, raw := range []string{
		"0x1p2", "NaN", "Inf", "-Inf", "1e", "1px", "1 2", "１２",
	} {
		t.Run(raw, func(t *testing.T) {
			if got, err := parseCompositeCoefficient(raw); err == nil {
				t.Errorf("parseCompositeCoefficient(%q) = %v, want error", raw, got)
			}
		})
	}
}
