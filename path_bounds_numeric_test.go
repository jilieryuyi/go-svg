package svg2image

import (
 "math"
 "testing"
)

func TestExactPathBoundsRejectsArcOverflow(t *testing.T) {
 _,err:=exactPathBounds("M0 0 A1e308 1e308 0 0 1 10 10")
 if err==nil { t.Fatal("expected overflowing arc bounds to be rejected") }
}

func TestExactPathBoundsRejectsRelativeCoordinateOverflow(t *testing.T) {
 _,err:=exactPathBounds("M1e308 0 l1e308 0")
 if err==nil { t.Fatal("expected overflowing relative coordinate to be rejected") }
}

func TestExactPathBoundsRejectsNonFiniteArcRotation(t *testing.T) {
 _,err:=exactPathBounds("M0 0 A10 10 1e308 0 1 20 0")
 if err==nil || math.IsNaN(1) { t.Fatal("expected invalid arc rotation to be rejected") }
}
