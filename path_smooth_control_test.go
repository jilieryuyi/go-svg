package svg2image

import (
	"reflect"
	"testing"
)

func TestSmoothCubicAfterNonCurveCommandDoesNotReflectOldControl(t *testing.T) {
	got, err := parsePath("M0 0 C0 10 10 10 10 0 L20 0 S30 10 40 0")
	if err != nil { t.Fatal(err) }
	want, err := parsePath("M0 0 C0 10 10 10 10 0 L20 0 C20 0 30 10 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth cubic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothQuadraticAfterNonCurveCommandDoesNotReflectOldControl(t *testing.T) {
	got, err := parsePath("M0 0 Q10 10 20 0 L30 0 T40 0")
	if err != nil { t.Fatal(err) }
	want, err := parsePath("M0 0 Q10 10 20 0 L30 0 Q30 0 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth quadratic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothCurveCommandsStillReflectCompatibleControlPoints(t *testing.T) {
	cubic, err := parsePath("M0 0 C0 10 10 10 10 0 S20 -10 30 0")
	if err != nil { t.Fatal(err) }
	cubicExplicit, err := parsePath("M0 0 C0 10 10 10 10 0 C10 -10 20 -10 30 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(cubic, cubicExplicit) {
		t.Fatal("smooth cubic should reflect the preceding cubic control point")
	}

	quadratic, err := parsePath("M0 0 Q10 10 20 0 T40 0")
	if err != nil { t.Fatal(err) }
	quadraticExplicit, err := parsePath("M0 0 Q10 10 20 0 Q30 -10 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(quadratic, quadraticExplicit) {
		t.Fatal("smooth quadratic should reflect the preceding quadratic control point")
	}
}
