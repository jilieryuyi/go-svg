package svg2image

import (
	"math"
	"testing"
)

func TestExactPathBoundsEllipticalArcSemicircle(t *testing.T) {
	b,err:=exactPathBounds("M0 0 A10 10 0 0 1 20 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,20)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,10)
}

func TestExactPathBoundsRotatedEllipticalArc(t *testing.T) {
	b,err:=exactPathBounds("M-5 0 A10 5 90 0 1 5 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,-5);assertNear(t,b.maxX,5)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,10)
}

func TestExactPathBoundsArcRadiusCorrection(t *testing.T) {
	b,err:=exactPathBounds("M0 0 A5 5 0 0 1 20 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,20)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,10)
}

func TestCubicExtremaRootEquation(t *testing.T) {
	var b floatBounds
	addCubicExtremaBounds(&b,pathPoint{0,0},pathPoint{0,100},pathPoint{100,100},pathPoint{100,0})
	if math.Abs(b.maxY-75)>1e-8 {t.Fatalf("cubic maximum should be 75, got %v",b.maxY)}
}
