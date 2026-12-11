package svg2image

import (
	"math"
	"testing"
)

func TestCubicExtremaWithQuadraticDerivative(t *testing.T) {
	var b floatBounds
	p0,p1,p2,p3:=pathPoint{0,0},pathPoint{100,0},pathPoint{-50,0},pathPoint{20,0}
	addCubicExtremaBounds(&b,p0,p1,p2,p3)
	// Dense evaluation independently verifies that the reported interval encloses
	// the curve and that both interior extrema are included.
	minimum,maximum:=math.Inf(1),math.Inf(-1)
	for i:=0;i<=100000;i++ {
		u:=float64(i)/100000
		v:=u*u*u*p0.x+3*u*u*(1-u)*p1.x+3*u*(1-u)*(1-u)*p2.x+(1-u)*(1-u)*(1-u)*p3.x
		if v<minimum {minimum=v};if v>maximum {maximum=v}
	}
	if math.Abs(b.minX-minimum)>1e-5||math.Abs(b.maxX-maximum)>1e-5 {
		t.Fatalf("analytic cubic bounds [%v,%v], sampled [%v,%v]",b.minX,b.maxX,minimum,maximum)
	}
}
