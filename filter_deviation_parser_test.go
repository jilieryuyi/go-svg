package svg2image

import (
	"math"
	"testing"
)

func TestParseFilterDeviationUsesSVGNumberAndWhitespaceGrammar(t *testing.T) {
	valid := []struct {
		input string
		x, y  float64
	}{
		{"", 0, 0},
		{" \t\r\n", 0, 0},
		{"1", 1, 1},
		{"+1.25", 1.25, 1.25},
		{".5 2.", .5, 2},
		{"1e-2, +3E+1", .01, 30},
		{"1 , 2", 1, 2},
		{"1\t2", 1, 2},
	}
	for _, tc := range valid {
		t.Run(tc.input, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tc.input)
			if err != nil {
				t.Fatalf("parseFilterDeviation(%q): %v", tc.input, err)
			}
			if x != tc.x || y != tc.y {
				t.Fatalf("parseFilterDeviation(%q) = (%v, %v), want (%v, %v)", tc.input, x, y, tc.x, tc.y)
			}
		})
	}

	invalid := []string{
		"1\v2", "1\f2", "1\u00a02", "\u00a01",
		"0x1p2", "NaN", "+Inf", "1e", ".", "1,,2",
		"1, ,2", "1,", ",1", "1 2 3", "1-2",
		"-1", "1 -2", "1e999",
	}
	for _, input := range invalid {
		t.Run("reject_"+input, func(t *testing.T) {
			if x, y, err := parseFilterDeviation(input); err == nil {
				t.Fatalf("parseFilterDeviation(%q) = (%v, %v), want an error", input, x, y)
			}
		})
	}
}

func FuzzParseFilterDeviation(f *testing.F) {
	for _, seed := range []string{
		"", "0", "1 2", "1,2", "1 , 2", "1e-3 4E+2",
		"1,,2", "1\v2", "0x1p2", "NaN", "-1",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		x, y, err := parseFilterDeviation(input)
		if err != nil {
			return
		}
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			t.Fatalf("successful parse returned non-finite values: (%v, %v)", x, y)
		}
		if x < 0 || y < 0 {
			t.Fatalf("successful parse returned negative values: (%v, %v)", x, y)
		}
	})
}
