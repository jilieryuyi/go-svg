package svg2image

import (
	"math"
	"testing"
)

func TestParseViewBoxValidValues(t *testing.T) {
	cases := []struct {
		input string
		want [4]float64
	}{
		{"0 0 100 50", [4]float64{0, 0, 100, 50}},
		{"-10,-20,200,100", [4]float64{-10, -20, 200, 100}},
		{"1e1 2E1 3e2 4e2", [4]float64{10, 20, 300, 400}},
		{"1-2 30 40", [4]float64{1, -2, 30, 40}},
	}
	for _, tc := range cases {
		x, y, w, h, present, err := parseViewBox(tc.input)
		if err != nil { t.Errorf("parseViewBox(%q): %v", tc.input, err); continue }
		if !present { t.Errorf("parseViewBox(%q) did not report presence", tc.input); continue }
		got := [4]float64{x, y, w, h}
		for i := range got { if math.Abs(got[i]-tc.want[i]) > 1e-12 { t.Errorf("parseViewBox(%q) = %v, want %v", tc.input, got, tc.want); break } }
	}
}

func TestParseViewBoxRejectsMalformedValues(t *testing.T) {
	for _, input := range []string{
		"1 2 3", "1 2 3 4 5", "1,,2 3 4", ",1 2 3 4",
		"1 2 3,", "1 2 -3 4", "1 2 3 0", "NaN 0 10 10",
		"0 0 +Inf 10", "0 0 1e999 10",
	} {
		if _, _, _, _, _, err := parseViewBox(input); err == nil {
			t.Errorf("parseViewBox(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseViewBoxAbsent(t *testing.T) {
	_, _, _, _, present, err := parseViewBox("  ")
	if err != nil || present { t.Fatalf("got present=%v err=%v, want absent without error", present, err) }
}

// Consolidated from preserve_aspect_ratio_parser_test.go
func TestParsePreserveAspectRatioDefaults(t *testing.T) {
	align, mode, err := parsePreserveAspectRatio("")
	if err != nil || align != "xMidYMid" || mode != "meet" {
		t.Fatalf("got (%q,%q,%v), want (xMidYMid,meet,nil)", align, mode, err)
	}
}

func TestParsePreserveAspectRatioValidValues(t *testing.T) {
	valid := []string{
		"none", "none", "xMinYMin", "xMidYMid meet", "xMaxYMax slice",
		"defer xMinYMid", "defer xMaxYMin slice",
	}
	for _, input := range valid {
		if _, _, err := parsePreserveAspectRatio(input); err != nil {
			t.Errorf("parsePreserveAspectRatio(%q): %v", input, err)
		}
	}
}

func TestParsePreserveAspectRatioRejectsMalformedValues(t *testing.T) {
	invalid := []string{
		"defer", "xmidYMid", "xMidYMidBogus", "xMidYMid meet extra",
		"xMidYMid stretch", "none meet", "xMinYMin slice meet",
	}
	for _, input := range invalid {
		if _, _, err := parsePreserveAspectRatio(input); err == nil {
			t.Errorf("parsePreserveAspectRatio(%q) unexpectedly succeeded", input)
		}
	}
}
