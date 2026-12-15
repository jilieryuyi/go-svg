package svg2image

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseColorMatrixValuesUsesSVGNumberListGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{
			name: "comma whitespace and adjacent signed values",
			raw:  "1, 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1-0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			name: "exponent and leading decimal values",
			raw:  "1e0 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 .0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseColorMatrixValues("matrix", tt.raw)
			if err != nil {
				t.Fatalf("parseColorMatrixValues: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("values = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseColorMatrixValuesRejectsMalformedSVGNumberLists(t *testing.T) {
	for _, raw := range []string{
		",1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0,",
		"1,,0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1x0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0\u00a0",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseColorMatrixValues("matrix", raw); err == nil {
				t.Fatalf("expected malformed number list to be rejected: %q", raw)
			}
		})
	}
}

func TestParseColorMatrixValuesRetainsEmptyValueDefaults(t *testing.T) {
	matrix, err := parseColorMatrixValues("matrix", "")
	if err != nil {
		t.Fatalf("empty matrix should use identity default: %v", err)
	}
	if len(matrix) != 20 || matrix[0] != 1 || matrix[6] != 1 || matrix[12] != 1 || matrix[18] != 1 {
		t.Fatalf("unexpected default matrix: %#v", matrix)
	}
	saturate, err := parseColorMatrixValues("saturate", "  ")
	if err != nil || !reflect.DeepEqual(saturate, []float64{1}) {
		t.Fatalf("empty saturate default = %#v, err %v", saturate, err)
	}
	if _, err := parseColorMatrixValues("matrix", strings.Repeat("0 ", 21)); err == nil {
		t.Fatal("expected matrix with more than 20 values to be rejected")
	}
}
