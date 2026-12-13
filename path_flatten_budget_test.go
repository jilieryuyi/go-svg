package svg2image

import (
 "errors"
 "testing"
)

func TestFlattenCubicEnforcesPointBudgetDuringRecursion(t *testing.T) {
 out:=[]pathPoint{{0,0}}
 err:=flattenCubic(&out,pathPoint{0,0},pathPoint{0,100},pathPoint{100,-100},pathPoint{100,0},0.000001,0,2)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("flattenCubic error = %v, want ErrDocumentTooComplex",err) }
 if len(out)>2 { t.Fatalf("point count = %d, budget = 2",len(out)) }
}

func TestFlattenQuadraticEnforcesPointBudgetDuringRecursion(t *testing.T) {
 out:=[]pathPoint{{0,0}}
 err:=flattenQuadratic(&out,pathPoint{0,0},pathPoint{50,100},pathPoint{100,0},0.000001,0,2)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("flattenQuadratic error = %v, want ErrDocumentTooComplex",err) }
 if len(out)>2 { t.Fatalf("point count = %d, budget = 2",len(out)) }
}
