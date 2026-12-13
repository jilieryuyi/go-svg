package svg2image

import (
 "errors"
 "image"
 "testing"
)

func TestTemporarySurfaceBudgetRejectsAggregateOverflow(t *testing.T) {
 budget:=&temporarySurfaceBudget{}
 first,release,err:=budget.allocate(image.Rect(0,0,4096,2048))
 if err!=nil { t.Fatalf("first allocation failed: %v",err) }
 if first==nil { t.Fatal("first surface is nil") }
 if _,_,err=budget.allocate(image.Rect(0,0,4096,2048));!errors.Is(err,ErrTemporaryPixelLimit) {
  t.Fatalf("second allocation error = %v, want ErrTemporaryPixelLimit",err)
 }
 release()
 third,releaseThird,err:=budget.allocate(image.Rect(0,0,4096,2048))
 if err!=nil { t.Fatalf("allocation after release failed: %v",err) }
 if third==nil { t.Fatal("third surface is nil") }
 releaseThird()
}

func TestTemporarySurfaceBudgetRejectsSingleOversizedSurface(t *testing.T) {
 budget:=&temporarySurfaceBudget{}
 if _,_,err:=budget.allocate(image.Rect(0,0,8192,4096));!errors.Is(err,ErrTemporaryPixelLimit) {
  t.Fatalf("allocation error = %v, want ErrTemporaryPixelLimit",err)
 }
}
