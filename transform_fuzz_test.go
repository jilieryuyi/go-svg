package svg2image

import (
	"math"
	"strings"
	"testing"
)

func FuzzParseTransformListIsDeterministicAndFinite(f *testing.F) {
	for _, seed := range []string{
		"",
		"translate(10 20) scale(2)",
		"translate(1),rotate(45,10,10),skewX(-12)",
		"matrix(1 0 0 1 12 34)",
		"translate(1-2) scale(.5)",
		"rotate(1e308)",
		"scale(1e308) scale(1e308)",
		"translate(1,,2)",
		"matrix(1 0 0 1 0 0 1)",
		strings.Repeat("translate(0) ", maxSVGTransformFunctions+1),
		"translate(" + strings.Repeat("9", 4096) + ")",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Keep fuzz work bounded independently of the production input limit.
		if len(input) > 1<<16 {
			return
		}

		got, err := parseTransformList(input)
		again, againErr := parseTransformList(input)
		if (err == nil) != (againErr == nil) {
			t.Fatalf("non-deterministic acceptance: first error %v, second error %v", err, againErr)
		}
		if err != nil {
			return
		}
		if got != again {
			t.Fatalf("non-deterministic transform: %#v != %#v", got, again)
		}
		if !got.finite() {
			t.Fatalf("accepted transform contains non-finite values: %#v", got)
		}
		for _, value := range []float64{got.a, got.b, got.c, got.d, got.e, got.f} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("accepted transform contains invalid component: %#v", got)
			}
		}
	})
}

func TestTransformFunctionBudgetAcceptsWhitespaceAndCommaSeparators(t *testing.T) {
	for _, separator := range []string{" ", ","} {
		input := strings.Repeat("translate(0)"+separator, maxSVGTransformFunctions-1) + "translate(0)"
		if _, err := parseTransformList(input); err != nil {
			t.Fatalf("parseTransformList() rejected %d functions separated by %q: %v", maxSVGTransformFunctions, separator, err)
		}
	}
}
