package svg2image

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// --- Consolidated from transform_fuzz_test.go ---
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

// --- Consolidated from transform_limits_test.go ---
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
	want, err := parseTransformList("translate(2 3) rotate(90) scale(2 1)")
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

// --- Consolidated from transform_numeric_safety_test.go ---
func TestMakeTransformNormalizesLargeAngles(t *testing.T) {
	for _, name := range []string{"rotate", "skewX", "skewY"} {
		t.Run(name, func(t *testing.T) {
			m, err := makeTransform(name, []float64{1e308})
			if err != nil {
				t.Fatalf("makeTransform(%q) error = %v", name, err)
			}
			if !m.finite() {
				t.Fatalf("makeTransform(%q) returned non-finite matrix: %#v", name, m)
			}
		})
	}
}

func TestParseTransformListRejectsOverflowedComposition(t *testing.T) {
	for _, input := range []string{
		"scale(1e308) scale(1e308)",
		"matrix(1e308 0 0 1 0 0) translate(1e308 0)",
		"rotate(1e308) scale(1e308) scale(1e308)",
	} {
		t.Run(input, func(t *testing.T) {
			if m, err := parseTransformList(input); err == nil {
				t.Fatalf("parseTransformList(%q) = %#v, want an overflow error", input, m)
			}
		})
	}
}

func TestParseTransformListAcceptsLargeFiniteRotation(t *testing.T) {
	m, err := parseTransformList("rotate(1e308)")
	if err != nil {
		t.Fatalf("parseTransformList() error = %v", err)
	}
	if !m.finite() || math.Abs(m.a*m.a+m.b*m.b-1) > 1e-12 {
		t.Fatalf("unexpected rotation matrix: %#v", m)
	}
}

func TestMatrixFiniteRejectsNonFiniteComponents(t *testing.T) {
	m := identity()
	if !m.finite() {
		t.Fatal("identity matrix should be finite")
	}
	m.e = math.Inf(1)
	if m.finite() {
		t.Fatal("matrix with infinite translation should not be finite")
	}
}

func TestMultiplyFiniteMatricesRejectsNestedOverflow(t *testing.T) {
	parent := matrix{a: 1e308, d: 1}
	child := matrix{a: 2, d: 1}
	if got, err := multiplyFiniteMatrices(parent, child); err == nil {
		t.Fatalf("multiplyFiniteMatrices() = %#v, want overflow error", got)
	}
}

func TestMultiplyFiniteMatricesAcceptsFiniteComposition(t *testing.T) {
	parent := matrix{a: 2, d: 3, e: 4, f: 5}
	child := matrix{a: 7, d: 11, e: 13, f: 17}
	got, err := multiplyFiniteMatrices(parent, child)
	if err != nil {
		t.Fatalf("multiplyFiniteMatrices() error = %v", err)
	}
	if !got.finite() || got.a != 14 || got.d != 33 || got.e != 30 || got.f != 56 {
		t.Fatalf("unexpected composed matrix: %#v", got)
	}
}

// --- Consolidated from transform_separator_test.go ---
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

// L517 — SVG transform functions with equivalent affine matrices must
// produce the same six matrix components and transform representative points.
func TestSVGTransformFunctionsMatchEquivalentMatrices(t *testing.T) {
	tests := []struct {
		name, function, equivalent string
	}{
		{name: "matrix and translate", function: "matrix(1 0 0 1 10 20)", equivalent: "translate(10 20)"},
		{name: "one-argument translate", function: "translate(10)", equivalent: "translate(10 0)"},
		{name: "one-argument scale", function: "scale(2)", equivalent: "scale(2 2)"},
		{name: "centered rotation", function: "rotate(90 5 7)", equivalent: "translate(5 7) rotate(90) translate(-5 -7)"},
		{name: "skew x", function: "skewX(45)", equivalent: "matrix(1 0 1 1 0 0)"},
		{name: "skew y", function: "skewY(45)", equivalent: "matrix(1 1 0 1 0 0)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseTransformList(tc.function)
			if err != nil {
				t.Fatalf("parseTransformList(%q): %v", tc.function, err)
			}
			want, err := parseTransformList(tc.equivalent)
			if err != nil {
				t.Fatalf("parseTransformList(%q): %v", tc.equivalent, err)
			}
			gotValues := []float64{got.a, got.b, got.c, got.d, got.e, got.f}
			wantValues := []float64{want.a, want.b, want.c, want.d, want.e, want.f}
			for i := range gotValues {
				if math.Abs(gotValues[i]-wantValues[i]) > 1e-12 {
					t.Fatalf("matrix component %d = %.16g, equivalent = %.16g; got %#v want %#v",
						i, gotValues[i], wantValues[i], got, want)
				}
			}
			for _, point := range [][2]float64{{0, 0}, {1, 1}, {-3, 4}, {10, -5}} {
				gx, gy := got.point(point[0], point[1])
				wx, wy := want.point(point[0], point[1])
				if math.Abs(gx-wx) > 1e-10 || math.Abs(gy-wy) > 1e-10 {
					t.Fatalf("point (%g,%g) maps to (%g,%g), equivalent maps to (%g,%g)",
						point[0], point[1], gx, gy, wx, wy)
				}
			}
		})
	}
}

// L517 — nested transform-list composition follows SVG's post-multiplication
// order, including the effect on both basis vectors and translation.
func TestSVGTransformListCompositionMatchesCombinedMatrix(t *testing.T) {
	got, err := parseTransformList("translate(10 20) scale(2) rotate(90)")
	if err != nil {
		t.Fatalf("parseTransformList(): %v", err)
	}
	want, err := parseTransformList("matrix(0 2 -2 0 10 20)")
	if err != nil {
		t.Fatalf("parse expected matrix: %v", err)
	}
	gotValues := []float64{got.a, got.b, got.c, got.d, got.e, got.f}
	wantValues := []float64{want.a, want.b, want.c, want.d, want.e, want.f}
	for i := range gotValues {
		if math.Abs(gotValues[i]-wantValues[i]) > 1e-12 {
			t.Fatalf("composed matrix = %#v, expected matrix = %#v", got, want)
		}
	}
	x, y := got.point(1, 1)
	if math.Abs(x-8) > 1e-12 || math.Abs(y-22) > 1e-12 {
		t.Fatalf("composed point = (%g,%g), want (8,22)", x, y)
	}
}

// L517 — transform function arity and unknown function names are rejected
// consistently rather than silently accepting an identity or partial matrix.
func TestSVGTransformFunctionsRejectInvalidArityAndNames(t *testing.T) {
	invalid := []string{
		"matrix(1 0 0 1 0)",
		"matrix(1 0 0 1 0 0 1)",
		"translate()",
		"translate(1 2 3)",
		"scale(1 2 3)",
		"rotate(10 2)",
		"rotate(10 2 3 4)",
		"skewX()",
		"skewY(1 2)",
		"skew(10)",
		"perspective(10)",
	}
	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			if got, err := parseTransformList(input); err == nil {
				t.Fatalf("parseTransformList(%q) = %#v, want an error", input, got)
			}
		})
	}
}


// L518 — SVG transform numbers accept the complete decimal/exponent forms
// and sign-adjacent number boundaries permitted by comma-wsp grammar.
func TestSVGTransformNumberLexicalFormsAndCompactSeparators(t *testing.T) {
	valid := []string{
		".5", "1.", "+1", "-2", "1e3", "1E-3", "+.5e+2",
		"1-2", "1+2", "1e-3-2E+2", "1,2", "1 , 2", "1\t2", "1\n2", "1\r2",
	}
	for _, input := range valid {
		t.Run(input, func(t *testing.T) {
			if _, err := transformNumbers(input); err != nil {
				t.Fatalf("transformNumbers(%q): %v", input, err)
			}
		})
	}
}

// L518 — malformed decimals, exponents, comma-wsp sequences, and non-SVG
// whitespace must be rejected by the transform number parser.
func TestSVGTransformNumberGrammarRejectsMalformedTokens(t *testing.T) {
	invalid := []string{
		".", "+.", "1.2.3", "1e", "1e+", "1e-", "1e++2",
		",1", "1,", "1,,2", "1, ,2", "1,\t,2",
		"1\f2", "1\v2", "1\u00a02", "1\u20032",
	}
	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			if values, err := transformNumbers(input); err == nil {
				t.Fatalf("transformNumbers(%q) = %#v, want an error", input, values)
			}
		})
	}
}

// L518 — valid compact numeric separators in transform arguments produce
// the same affine matrix as their explicitly separated equivalents.
func TestSVGTransformCompactAndSeparatedNumbersAreEquivalent(t *testing.T) {
	pairs := []struct {
		name, compact, separated string
	}{
		{name: "signed adjacent translate", compact: "translate(10-20)", separated: "translate(10 -20)"},
		{name: "fractional scale", compact: "scale(.5+.25)", separated: "scale(0.5 0.25)"},
		{name: "exponent matrix", compact: "matrix(1e0 0 0 1e0 1e1-2e1)", separated: "matrix(1 0 0 1 10 -20)"},
	}
	for _, tc := range pairs {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseTransformList(tc.compact)
			if err != nil {
				t.Fatalf("parseTransformList(%q): %v", tc.compact, err)
			}
			want, err := parseTransformList(tc.separated)
			if err != nil {
				t.Fatalf("parseTransformList(%q): %v", tc.separated, err)
			}
			if got != want {
				t.Fatalf("compact matrix = %#v, separated matrix = %#v", got, want)
			}
		})
	}
}

// L518 — SVG transform function names are case-sensitive and function-list
// separators cannot be omitted or left trailing.
func TestSVGTransformListRejectsCaseAndSeparatorViolations(t *testing.T) {
	invalid := []string{
		"Translate(1)", "ROTATE(90)", "SkewX(10)",
		"translate(1),", "translate(1),,scale(2)",
		"translate(1)scale(2)", "translate(1)\fscale(2)",
		"translate(1)\vscale(2)", "translate(1)\u00a0scale(2)",
	}
	for _, input := range invalid {
		t.Run(input, func(t *testing.T) {
			if got, err := parseTransformList(input); err == nil {
				t.Fatalf("parseTransformList(%q) = %#v, want an error", input, got)
			}
		})
	}
}


func TestParseTransformOriginResolvesKeywordsAndLengthsAgainstReferenceBox(t *testing.T) {
	box := floatBounds{minX: 10, minY: 20, maxX: 110, maxY: 220, valid: true}
	cases := []struct { name, input string; x, y float64 }{
		{name:"center",input:"center",x:60,y:120},
		{name:"percentage pair",input:"25% 75%",x:35,y:170},
		{name:"reversed edge keywords",input:"top right",x:110,y:20},
		{name:"length pair",input:"12px 3px",x:22,y:23},
		{name:"vertical keyword alone",input:"bottom",x:60,y:220},
		{name:"vertical keyword then length",input:"top 10px",x:20,y:20},
		{name:"length then vertical keyword",input:"10px bottom",x:20,y:220},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T){
			x,y,err:=parseTransformOrigin(tc.input,box,16,16)
			if err!=nil { t.Fatalf("parseTransformOrigin(%q) error = %v",tc.input,err) }
			if math.Abs(x-tc.x)>1e-9 || math.Abs(y-tc.y)>1e-9 { t.Fatalf("origin = (%g,%g), want (%g,%g)",x,y,tc.x,tc.y) }
		})
	}
}

func TestComposeTransformOriginPreservesPivot(t *testing.T) {
	transform,err:=parseTransformList("rotate(90)")
	if err!=nil { t.Fatal(err) }
	got,err:=composeTransformOrigin(transform,12,7)
	if err!=nil { t.Fatalf("composeTransformOrigin() error = %v",err) }
	x,y:=got.point(12,7)
	if math.Abs(x-12)>1e-9 || math.Abs(y-7)>1e-9 { t.Fatalf("pivot mapped to (%g,%g), want (12,7)",x,y) }
	if _,_,err:=parseTransformOrigin("left top",floatBounds{},16,16);err==nil { t.Fatal("invalid reference bounds accepted") }
}


func TestSVGTransformBoxSelectsPrecomputedReferenceBounds(t *testing.T) {
	fill:=floatBounds{minX:-2,minY:3,maxX:8,maxY:13,valid:true}
	stroke:=floatBounds{minX:-4,minY:1,maxX:10,maxY:15,valid:true}
	view:=floatBounds{minX:5,minY:6,maxX:105,maxY:206,valid:true}
	ctx:=svgTransformContext{localFillBox:fill,localStrokeBox:stroke,viewBox:view,hasViewBox:true}
	for _,tc:=range []struct{name string; kind svgTransformReferenceBoxKind; want floatBounds}{
		{"fill-box",svgTransformFillBox,fill},{"stroke-box",svgTransformStrokeBox,stroke},{"view-box",svgTransformViewBox,view},
	}{
		t.Run(tc.name,func(t *testing.T){got,err:=svgTransformReferenceBox(tc.kind,ctx);if err!=nil{t.Fatal(err)};if got!=tc.want{t.Fatalf("box=%+v want %+v",got,tc.want)}})
	}
	if _,err:=parseSVGTransformBox("unknown");err==nil{t.Fatal("unknown transform-box accepted")}
}

func TestResolveSVGTransformUsesSelectedReferenceBoxWithoutTraversal(t *testing.T) {
	ctx:=svgTransformContext{
		viewportWidth:40,viewportHeight:20,viewportOriginX:-10,viewportOriginY:5,
		fontSize:16,rootFontSize:16,
		localFillBox:floatBounds{minX:10,minY:20,maxX:30,maxY:60,valid:true},
		localStrokeBox:floatBounds{minX:8,minY:18,maxX:32,maxY:62,valid:true},
	}
	got,err:=resolveSVGTransform("rotate(90)","center","fill-box",ctx)
	if err!=nil{t.Fatalf("resolveSVGTransform() error = %v",err)}
	x,y:=got.point(20,40)
	if math.Abs(x-20)>1e-9||math.Abs(y-40)>1e-9{t.Fatalf("fill-box center moved to (%g,%g)",x,y)}
	got,err=resolveSVGTransform("rotate(90)","center","view-box",ctx)
	if err!=nil{t.Fatalf("view-box fallback error = %v",err)}
	x,y=got.point(10,15)
	if math.Abs(x-10)>1e-9||math.Abs(y-15)>1e-9{t.Fatalf("view-box center moved to (%g,%g)",x,y)}
}


func TestTransformBoxIsRecognizedAsPresentationProperty(t *testing.T) {
	n:=&svgNode{name:"rect",attrs:map[string]string{"transform-box":"stroke-box"}}
	if got:=nodeProperty(n,"transform-box");got!="stroke-box"{t.Fatalf("transform-box property = %q, want stroke-box",got)}
}


// L1160: inverse mapping must reject singular affine transforms instead of
// manufacturing coordinates for a collapsed two-dimensional basis.
func TestAffineInverseRejectsSingularAndInvalidMatrices(t *testing.T) {
	tests := []struct {
		name string
		matrix matrix
	}{
		{name: "zero-x-scale", matrix: matrix{a: 0, d: 1}},
		{name: "zero-y-scale", matrix: matrix{a: 1, d: 0}},
		{name: "collinear-columns", matrix: matrix{a: 1, b: 2, c: 2, d: 4}},
		{name: "zero-matrix", matrix: matrix{}},
		{name: "non-finite-component", matrix: matrix{a: 1, d: 1, e: math.NaN()}},
		{name: "unrepresentable-reciprocal", matrix: matrix{a: 1e-320, d: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := newAffineInverse(tc.matrix); ok {
				t.Fatalf("newAffineInverse(%#v) unexpectedly accepted a singular or invalid matrix", tc.matrix)
			}
		})
	}
}

// L1160: a very ill-conditioned but invertible transform remains usable;
// inverse point mapping must recover local coordinates without NaN/Inf.
func TestAffineInverseRoundTripsNearSingularAndAnisotropicTransforms(t *testing.T) {
	tests := []struct {
		name string
		matrix matrix
		point [2]float64
		tolerance float64
	}{
		{
			name: "near-singular-shear",
			matrix: matrix{a: 1, b: 0, c: 1, d: 1e-8, e: 17, f: -9},
			point: [2]float64{2, 3},
			tolerance: 1e-7,
		},
		{
			name: "highly-anisotropic",
			matrix: matrix{a: 1e150, d: 1e-150, e: 2, f: -3},
			point: [2]float64{1e-150, 1e150},
			tolerance: 1e-7,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inverse, ok := newAffineInverse(tc.matrix)
			if !ok {
				t.Fatalf("newAffineInverse(%#v) rejected an invertible matrix", tc.matrix)
			}
			deviceX, deviceY := tc.matrix.point(tc.point[0], tc.point[1])
			if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) {
				t.Fatalf("forward transform produced non-finite point (%g, %g)", deviceX, deviceY)
			}
			localX, localY, valid := inverse.point(tc.matrix, deviceX, deviceY)
			if !valid {
				t.Fatal("inverse point mapping rejected a finite transformed point")
			}
			if math.Abs(localX-tc.point[0]) > tc.tolerance || math.Abs(localY-tc.point[1]) > tc.tolerance {
				t.Fatalf("round trip = (%g, %g), want (%g, %g)", localX, localY, tc.point[0], tc.point[1])
			}
		})
	}
}


// L1393: SVG transform-list functions are accumulated as matrix products.
// With column-vector point mapping, T*R*S applies S first, then R, then T.
func TestSVGTransformListCompositionOrderForVectorEffectFixtures(t *testing.T) {
	got, err := parseTransformList("translate(12 1) rotate(90) scale(2 3)")
	if err != nil {
		t.Fatalf("parseTransformList: %v", err)
	}
	x, y := got.point(1, 1)
	if math.Abs(x-9) > 1e-9 || math.Abs(y-3) > 1e-9 {
		t.Fatalf("transform list mapped (1,1) to (%g,%g), want (9,3)", x, y)
	}

	// Reversing the function order is observably different: S*R*T.
	reversed, err := parseTransformList("scale(2 3) rotate(90) translate(12 1)")
	if err != nil {
		t.Fatalf("parse reversed transform list: %v", err)
	}
	rx, ry := reversed.point(1, 1)
	if math.Abs(rx+4) > 1e-9 || math.Abs(ry-39) > 1e-9 {
		t.Fatalf("reversed transform list mapped (1,1) to (%g,%g), want (-4,39)", rx, ry)
	}
}


func TestParseSVGTransformOrCSSSupportsCSSUnitsAndLegacySVGForms(t *testing.T) {
	for _, tc := range []struct {
		name string
		input string
		want string
	}{
		{
			name: "CSS angle and pixel lengths",
			input: "rotate(90deg) translate(2px, 3px)",
			want: "rotate(90) translate(2 3)",
		},
		{
			name: "legacy SVG whitespace-separated numbers",
			input: "translate(2 3) rotate(90)",
			want: "translate(2 3) rotate(90)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGTransformOrCSS(tc.input)
			if err != nil {
				t.Fatalf("parseSVGTransformOrCSS(%q): %v", tc.input, err)
			}
			want, err := parseTransformList(tc.want)
			if err != nil {
				t.Fatalf("parseTransformList(%q): %v", tc.want, err)
			}
			if got != want {
				t.Fatalf("transform matrix = %#v, want %#v", got, want)
			}
		})
	}
}
