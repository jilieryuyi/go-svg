package svg2image

import (
	"errors"
	"math"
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


func TestParseCSSPatternTransformSupports2DUnits(t *testing.T) {
	got, err := parseCSSPatternTransform("translate(2px, 3px) rotate(0.25turn) scale(2)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want, err := parseTransformList("translate(2 3) rotate(90) scale(2)")
	if err != nil {
		t.Fatalf("parseTransformList() reference error: %v", err)
	}
	if got != want {
		t.Fatalf("CSS transform matrix mismatch: got %#v, want %#v", got, want)
	}
}

func TestParseCSSPatternTransformRejectsUnsupportedUnits(t *testing.T) {
	for _, input := range []string{
		"translate(10%, 0px)",
		"translate(1em, 0px)",
		"rotate(10)",
		"rotate(1rad) translateZ(2px)",
	} {
		if _, err := parseCSSPatternTransform(input); err == nil {
			t.Errorf("parseCSSPatternTransform(%q) unexpectedly succeeded", input)
		}
	}
}



func TestParseCSSPatternTransformSupportsAxisScaleFunctions(t *testing.T) {
	got, err := parseCSSPatternTransform("scaleX(2) scaleY(3)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want := matrix{a: 2, d: 3}
	if got != want {
		t.Fatalf("axis scale matrix mismatch: got %#v, want %#v", got, want)
	}
}

func TestParseCSSPatternTransformEnforcesFunctionBudget(t *testing.T) {
	valid := strings.TrimSpace(strings.Repeat("scale(1) ", maxSVGTransformFunctions))
	if _, err := parseCSSPatternTransform(valid); err != nil {
		t.Fatalf("CSS parser rejected function budget boundary: %v", err)
	}
	if _, err := parseCSSPatternTransform(valid + " scale(1)"); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("CSS parser over-budget error = %v, want ErrDocumentTooComplex", err)
	}
}



func TestParseCSSPatternTransformAcceptsCaseInsensitiveFunctionsAndUnits(t *testing.T) {
	got, err := parseCSSPatternTransform("TRANSLATE(2PX, 3Px) ROTATE(90DEG) SCALEX(2)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want, err := parseTransformList("translate(2 3) rotate(90) scaleX(2)")
	if err != nil {
		t.Fatalf("parseTransformList() reference error: %v", err)
	}
	if got != want {
		t.Fatalf("case-insensitive CSS transform matrix mismatch: got %#v, want %#v", got, want)
	}
}

func TestParseCSSPatternTransformSupportsCSSMatrix(t *testing.T) {
	got, err := parseCSSPatternTransform("matrix(1, 0, 0, 1, 4, 5)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want := matrix{a: 1, d: 1, e: 4, f: 5}
	if got != want {
		t.Fatalf("matrix transform mismatch: got %#v, want %#v", got, want)
	}
}



func TestParseCSSPatternTransformAxisFunctionsAndSkewMatrix(t *testing.T) {
	got, err := parseCSSPatternTransform("translateX(4px) translateY(5px) skew(10deg, 20deg)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want := matrix{
		a: 1,
		b: math.Tan(20 * math.Pi / 180),
		c: math.Tan(10 * math.Pi / 180),
		d: 1,
		e: 4,
		f: 5,
	}
	if math.Abs(got.a-want.a) > 1e-12 || math.Abs(got.b-want.b) > 1e-12 ||
		math.Abs(got.c-want.c) > 1e-12 || math.Abs(got.d-want.d) > 1e-12 ||
		math.Abs(got.e-want.e) > 1e-12 || math.Abs(got.f-want.f) > 1e-12 {
		t.Fatalf("CSS axis/skew matrix mismatch: got %#v, want %#v", got, want)
	}
}



func TestParseCSSPatternTransformAcceptsFormFeedWhitespace(t *testing.T) {
	got, err := parseCSSPatternTransform("translate(2px\f, 3px)\fscaleY(2)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() rejected CSS form-feed whitespace: %v", err)
	}
	want := matrix{a: 1, d: 2, e: 2, f: 3}
	if got != want {
		t.Fatalf("form-feed transform matrix mismatch: got %#v, want %#v", got, want)
	}
}



func TestParseCSSPatternTransformRejectsEmptyCommaArguments(t *testing.T) {
	for _, input := range []string{
		"matrix(1, , 0, 1, 2, 3)",
		"matrix(1 , ,0, 1, 2, 3)",
		"translate(1px,, 2px)",
		"translate(1px, ,2px)",
		"scale(,2)",
		"rotate(20deg,)",
	} {
		if _, err := parseCSSPatternTransform(input); err == nil {
			t.Errorf("parseCSSPatternTransform(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseCSSPatternTransformPreservesFunctionListMatrixOrder(t *testing.T) {
	got, err := parseCSSPatternTransform("translate(10px, 0px) scale(2)")
	if err != nil {
		t.Fatalf("parseCSSPatternTransform() error: %v", err)
	}
	want := matrix{a: 2, d: 2, e: 10}
	if got != want {
		t.Fatalf("CSS transform composition matrix mismatch: got %#v, want %#v", got, want)
	}
}



func TestParseCSSPatternTransformRequiresCommaSeparatedArguments(t *testing.T) {
	for _, input := range []string{
		"translate(1px 2px)",
		"matrix(1 0 0 1 2 3)",
		"skew(10deg 20deg)",
	} {
		if _, err := parseCSSPatternTransform(input); err == nil {
			t.Errorf("parseCSSPatternTransform(%q) unexpectedly accepted whitespace-only argument separators", input)
		}
	}
}

