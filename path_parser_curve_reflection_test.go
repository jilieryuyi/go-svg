package svg2image

import (
	"reflect"
	"testing"
)

func assertEquivalentPathGeometry(t *testing.T, shorthand, expanded string) {
	t.Helper()

	got, err := parsePath(shorthand)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", shorthand, err)
	}
	want, err := parsePath(expanded)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", expanded, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("flattened geometry differs\nshorthand: %#v\nexpanded:  %#v", got, want)
	}

	gotBounds, err := exactPathBounds(shorthand)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", shorthand, err)
	}
	wantBounds, err := exactPathBounds(expanded)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", expanded, err)
	}
	if !reflect.DeepEqual(gotBounds, wantBounds) {
		t.Fatalf("exact bounds differ\nshorthand: %#v\nexpanded:  %#v", gotBounds, wantBounds)
	}
}

func TestSmoothCubicReflectsImmediatelyPreviousCubicControl(t *testing.T) {
	t.Run("after cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 S20 -10 20 0",
			"M0 0 C0 10 10 10 10 0 C10 -10 20 -10 20 0",
		)
	})

	t.Run("after smooth cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 S20 -10 20 0 S30 10 30 0",
			"M0 0 C0 10 10 10 10 0 C10 -10 20 -10 20 0 C20 10 30 10 30 0",
		)
	})
}

func TestSmoothCubicDoesNotReflectAcrossNonCubicCommand(t *testing.T) {
	assertEquivalentPathGeometry(t,
		"M0 0 C0 10 10 10 10 0 L15 0 S20 5 25 0",
		"M0 0 C0 10 10 10 10 0 L15 0 C15 0 20 5 25 0",
	)
}

func TestSmoothQuadraticReflectsImmediatelyPreviousQuadraticControl(t *testing.T) {
	t.Run("after quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 T20 0",
			"M0 0 Q5 10 10 0 Q15 -10 20 0",
		)
	})

	t.Run("after smooth quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 T20 0 T30 0",
			"M0 0 Q5 10 10 0 Q15 -10 20 0 Q25 10 30 0",
		)
	})
}

func TestSmoothQuadraticDoesNotReflectAcrossNonQuadraticCommand(t *testing.T) {
	assertEquivalentPathGeometry(t,
		"M0 0 Q5 10 10 0 L15 0 T25 0",
		"M0 0 Q5 10 10 0 L15 0 Q15 0 25 0",
	)
}

func TestSmoothCurveDoesNotReflectControlFromOtherCurveFamily(t *testing.T) {
	t.Run("smooth cubic after quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 S20 5 25 0",
			"M0 0 Q5 10 10 0 C10 0 20 5 25 0",
		)
	})

	t.Run("smooth quadratic after cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 T20 0",
			"M0 0 C0 10 10 10 10 0 Q10 0 20 0",
		)
	})
}

func TestSmoothCurveAfterClosePathStartsWithNoPreviousControl(t *testing.T) {
	t.Run("smooth cubic after close", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 Z S20 5 25 0",
			"M0 0 C0 10 10 10 10 0 Z C0 0 20 5 25 0",
		)
	})

	t.Run("smooth quadratic after close", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 Z T20 0",
			"M0 0 Q5 10 10 0 Z Q0 0 20 0",
		)
	})
}
