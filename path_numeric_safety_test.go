package svg2image

import (
 "errors"
 "strings"
 "testing"
)

func TestParsePathImplicitCurveStartCountsTowardPointBudget(t *testing.T) {
 input := strings.Repeat("C0 100 100 -100 100 0 ",256)
 _,err:=parsePathWithTolerance(input,0.000001)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("parsePathWithTolerance error = %v, want ErrDocumentTooComplex",err) }
}

func TestArcToPointsRejectsNonFiniteGeometry(t *testing.T) {
 _,err:=arcToPoints(pathPoint{0,0},pathPoint{10,10},1e308,1e308,0,false,true,0.25,4096)
 if err==nil { t.Fatal("expected invalid arc geometry error") }
}
