package svg2image

import "testing"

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
