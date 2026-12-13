package svg2image

import (
	"math"
	"testing"
)

func TestTransformNumbersRejectsMalformedCommaSeparators(t *testing.T) {
	for _, input := range []string{",1", "1,", "1,,2", "1, ,2", ",", "1,\t,2"} {
		t.Run(input, func(t *testing.T) {
			if _, err := transformNumbers(input); err == nil {
				t.Fatalf("transformNumbers(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestTransformNumbersAcceptsSVGNumberSeparators(t *testing.T) {
	for _, input := range []string{"1 2", "1,2", "1 , 2", "1-2", "1e-3,2E+2", ".5 .6", "+1-2"} {
		t.Run(input, func(t *testing.T) {
			if _, err := transformNumbers(input); err != nil {
				t.Fatalf("transformNumbers(%q): %v", input, err)
			}
		})
	}
}

func TestParseTransformListRejectsMalformedSeparators(t *testing.T) {
	for _, input := range []string{
		",translate(1)", "translate(1),", "translate(1),,scale(2)",
		"translate(1)scale(2)", "translate(1), ,scale(2)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseTransformList(input); err == nil {
				t.Fatalf("parseTransformList(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseTransformListAcceptsValidSeparators(t *testing.T) {
	for _, input := range []string{"translate(1) scale(2)", "translate(1),scale(2)", "translate(1) , scale(2)", " translate(1) "} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseTransformList(input); err != nil {
				t.Fatalf("parseTransformList(%q): %v", input, err)
			}
		})
	}
}

func TestParseTransformListRejectsNonFiniteArguments(t *testing.T) {
	for _, input := range []string{"scale(1e999)", "translate(NaN)", "rotate(Inf)"} {
		if _, err := parseTransformList(input); err == nil {
			t.Errorf("parseTransformList(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseTransformListPreservesCompositionOrder(t *testing.T) {
	m, err := parseTransformList("translate(10 20) scale(2)")
	if err != nil {
		t.Fatal(err)
	}
	x, y := m.point(1, 1)
	if math.Abs(x-12) > 1e-12 || math.Abs(y-22) > 1e-12 {
		t.Fatalf("transformed point = (%g,%g), want (12,22)", x, y)
	}
}
