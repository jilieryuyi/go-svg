package svg2image

import (
	"math"
	"math/big"
	"testing"
)

func TestArcVectorAngleRetainsNearCollinearCrossProduct(t *testing.T) {
	const (
		ax = 0.1
		ay = 0.3
		bx = 0.2
		by = 0.6000000000000001
	)

	got := arcVectorAngle(ax, ay, bx, by)

	// Use exact float64 inputs with extra precision to build an independent
	// determinant oracle. The naive two-product subtraction loses low bits.
	precise := func(v float64) *big.Float {
		return new(big.Float).SetPrec(256).SetFloat64(v)
	}
	left := new(big.Float).SetPrec(256).Mul(precise(ax), precise(by))
	right := new(big.Float).SetPrec(256).Mul(precise(ay), precise(bx))
	cross, _ := new(big.Float).SetPrec(256).Sub(left, right).Float64()
	dotLeft := new(big.Float).SetPrec(256).Mul(precise(ax), precise(bx))
	dotRight := new(big.Float).SetPrec(256).Mul(precise(ay), precise(by))
	dot, _ := new(big.Float).SetPrec(256).Add(dotLeft, dotRight).Float64()
	want := math.Atan2(cross, dot)

	if math.Signbit(got) != math.Signbit(want) || math.Abs(got-want) > math.Abs(want)*1e-12 {
		t.Fatalf("arcVectorAngle = %.17g, want %.17g", got, want)
	}
}

func TestArcVectorAngleReversesWhenVectorsAreSwapped(t *testing.T) {
	got := arcVectorAngle(0.1, 0.3, 0.2, 0.6000000000000001)
	reversed := arcVectorAngle(0.2, 0.6000000000000001, 0.1, 0.3)
	if math.Abs(got+reversed) > math.Abs(got)*1e-12 {
		t.Fatalf("reversed angle = %.17g, want %.17g", reversed, -got)
	}
}
