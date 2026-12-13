package svg2image

import (
	"math"
	"testing"
)

func TestTransformNumbersRejectsMalformedSeparators(t *testing.T) {
	for _, input := range []string{",1", "1,", "1,,2", "1, ,2", ",", "1,\t,2", "1.2.3"} {
		if _, err := transformNumbers(input); err == nil {
			t.Errorf("transformNumbers(%q) unexpectedly succeeded", input)
		}
	}
}

func TestTransformNumbersAcceptsSVGSeparators(t *testing.T) {
	for _, input := range []string{"1 2", "1,2", "1 , 2", "1-2", "1+2", "1e-3,2E+2", ".5 .6", "+1-2"} {
		if _, err := transformNumbers(input); err != nil {
			t.Errorf("transformNumbers(%q): %v", input, err)
		}
	}
}

func TestParseTransformListSeparators(t *testing.T) {
	valid := []string{"translate(1) scale(2)", "translate(1),scale(2)", "translate(1) , scale(2)", " translate(1) "}
	for _, input := range valid {
		if _, err := parseTransformList(input); err != nil {
			t.Errorf("parseTransformList(%q): %v", input, err)
		}
	}
	invalid := []string{",translate(1)", "translate(1),", "translate(1),,scale(2)", "translate(1)scale(2)", "translate(1), ,scale(2)"}
	for _, input := range invalid {
		if _, err := parseTransformList(input); err == nil {
			t.Errorf("parseTransformList(%q) unexpectedly succeeded", input)
		}
	}
}

func TestTransformListKeepsCompositionOrder(t *testing.T) {
	m, err := parseTransformList("translate(10 20) scale(2)")
	if err != nil {
		t.Fatal(err)
	}
	x, y := m.point(1, 1)
	if math.Abs(x-12) > 1e-12 || math.Abs(y-22) > 1e-12 {
		t.Fatalf("point = (%g,%g), want (12,22)", x, y)
	}
}
