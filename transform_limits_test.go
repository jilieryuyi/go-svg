package svg2image

import (
	"errors"
	"strings"
	"testing"
)

func TestParseTransformListEnforcesFunctionBudget(t *testing.T) {
	valid := strings.TrimSpace(strings.Repeat("translate(0) ", maxSVGTransformFunctions))
	if _, err := parseTransformList(valid); err != nil {
		t.Fatalf("parseTransformList() rejected %d valid functions: %v", maxSVGTransformFunctions, err)
	}

	tooMany := valid + " translate(0)"
	if _, err := parseTransformList(tooMany); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseTransformList() error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestTransformNumbersRejectsExcessArgumentsEarly(t *testing.T) {
	for _, input := range []string{
		"translate(1 2 3 4 5 6 7)",
		"matrix(1 0 0 1 0 0 1)",
		"scale(1 2 3 4 5 6 7)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseTransformList(input); err == nil {
				t.Fatal("expected excess transform arguments to be rejected")
			}
		})
	}
}

func TestTransformNumbersAcceptsMaximumValidArgumentCount(t *testing.T) {
	if _, err := parseTransformList("matrix(1 0 0 1 12 34)"); err != nil {
		t.Fatalf("parseTransformList() rejected a six-argument matrix: %v", err)
	}
}
