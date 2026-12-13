package svg2image

import (
	"math"
	"testing"
)

func assertNear(t *testing.T, got,want float64) {
	t.Helper()
	if math.Abs(got-want)>1e-8 {t.Fatalf("got %.12f, want %.12f",got,want)}
}

func TestExactPathBoundsCubicBezierExtrema(t *testing.T) {
	b,err:=exactPathBounds("M0 0 C0 100 100 100 100 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,100)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,75)
}

func TestExactPathBoundsQuadraticBezierExtrema(t *testing.T) {
	b,err:=exactPathBounds("M0 0 Q50 100 100 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,100)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,50)
}

func TestExactPathBoundsSmoothAndRelativeBezierCommands(t *testing.T) {
	b,err:=exactPathBounds("M10 10 c0 40 40 40 40 0 s40 -40 40 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,10);assertNear(t,b.maxX,90)
	assertNear(t,b.minY,-20);assertNear(t,b.maxY,40)
}

func TestExactPathBoundsRejectsMalformedBezier(t *testing.T) {
	if _,err:=exactPathBounds("M0 0 C1 2 3");err==nil {t.Fatal("expected malformed path error")}
}

// TestExactPathBoundsSmoothReflectionAvoidsIntermediateOverflow verifies that
// reflected controls remain finite when the current point is near float64 limits.
func TestExactPathBoundsSmoothReflectionAvoidsIntermediateOverflow(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 C1.7e308 0 1.7e308 0 1.7e308 0 S1.7e308 0 1.7e308 0",
		"M1.7e308 0 Q1.7e308 0 1.7e308 0 T1.7e308 0",
	} {
		bounds, err := exactPathBounds(data)
		if err != nil {
			t.Fatalf("exactPathBounds(%q) rejected finite reflected controls: %v", data, err)
		}
		if !bounds.valid {
			t.Fatalf("exactPathBounds(%q) returned invalid bounds", data)
		}
		for _, value := range []float64{bounds.minX, bounds.minY, bounds.maxX, bounds.maxY} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("exactPathBounds(%q) returned non-finite bounds: %#v", data, bounds)
			}
		}
		if bounds.minX != 1.7e308 || bounds.maxX != 1.7e308 {
			t.Fatalf("exactPathBounds(%q) = %#v, want x bounds at 1.7e308", data, bounds)
		}
	}
}
