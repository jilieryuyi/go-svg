package svg2image

import (
 "strings"
 "testing"
)

func TestParseDashArrayLimitsValues(t *testing.T) {
 raw:=strings.TrimSuffix(strings.Repeat("1 ",maxSVGDashArrayValues+1)," ")
 if got:=parseDashArray(raw);got!=nil { t.Fatalf("oversized dash array returned %d values",len(got)) }
}

func TestParseDashArrayRejectsOverflowingSum(t *testing.T) {
 if got:=parseDashArray("1e308 1e308");got!=nil { t.Fatalf("overflowing dash sum returned %v",got) }
}

func TestParseDashArrayDuplicatesOddSequenceWithinLimit(t *testing.T) {
 got:=parseDashArray("2, 3, 4")
 want:=[]float64{2,3,4,2,3,4}
 if len(got)!=len(want) { t.Fatalf("dash values = %v, want %v",got,want) }
 for i:=range want { if got[i]!=want[i] { t.Fatalf("dash values = %v, want %v",got,want) } }
}

func TestParseDashArrayRejectsOddSequenceThatWouldExceedLimit(t *testing.T) {
 raw:=strings.TrimSuffix(strings.Repeat("1 ",maxSVGDashArrayValues/2+1)," ")
 if got:=parseDashArray(raw);got!=nil { t.Fatalf("odd oversized dash array returned %d values",len(got)) }
}
