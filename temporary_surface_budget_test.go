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


func TestPatternTilesShareTemporarySurfaceBudget(t *testing.T) {
	root := &svgNode{
		name: "svg",
		children: []*svgNode{{
			name: "pattern",
			attrs: map[string]string{
				"id": "tile", "patternUnits": "userSpaceOnUse",
				"width": "8", "height": "8",
			},
			children: []*svgNode{{
				name: "rect",
				attrs: map[string]string{"width": "8", "height": "8"},
			}},
		}},
	}
	budget := &temporarySurfaceBudget{}
	patterns, release := buildPatterns(root, nil, nil, budget)
	if len(patterns) != 1 {
		t.Fatalf("built patterns = %d, want 1", len(patterns))
	}
	if got, want := budget.usedPixels, int64(32*32); got != want {
		t.Fatalf("reserved pixels = %d, want %d", got, want)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestPatternTilesRespectRemainingTemporarySurfaceBudget(t *testing.T) {
	root := &svgNode{
		name: "svg",
		children: []*svgNode{{
			name: "pattern",
			attrs: map[string]string{
				"id": "tile", "patternUnits": "userSpaceOnUse",
				"width": "8", "height": "8",
			},
		}},
	}
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 512}
	patterns, release := buildPatterns(root, nil, nil, budget)
	defer release()
	if len(patterns) != 0 {
		t.Fatalf("built patterns = %d, want none when the budget is exhausted", len(patterns))
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-512; got != want {
		t.Fatalf("reserved pixels = %d, want %d", got, want)
	}
}

func TestTemporarySurfaceBudgetReleaseIsIdempotent(t *testing.T) {
 budget:=&temporarySurfaceBudget{}
 _,release,err:=budget.allocate(image.Rect(0,0,4,4))
 if err!=nil { t.Fatal(err) }
 release()
 release()
 if budget.usedPixels!=0 { t.Fatalf("used pixels after repeated release = %d, want 0",budget.usedPixels) }
 _,releaseNext,err:=budget.allocate(image.Rect(0,0,4,4))
 if err!=nil { t.Fatalf("allocation after repeated release failed: %v",err) }
 releaseNext()
}

func TestPixelReservationReleaseIsIdempotent(t *testing.T) {
 budget:=&temporarySurfaceBudget{usedPixels:maxTemporarySurfacePixels-8}
 release,err:=budget.reservePixels(8)
 if err!=nil { t.Fatal(err) }
 release()
 release()
 if budget.usedPixels!=maxTemporarySurfacePixels-8 { t.Fatalf("used pixels after repeated reservation release = %d",budget.usedPixels) }
}

func TestTemporarySurfaceBudgetRejectsCoordinateSpanOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	budget := &temporarySurfaceBudget{}
	surface, release, err := budget.allocate(image.Rect(minInt, 0, maxInt, 1))
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if surface != nil || release != nil {
		t.Fatalf("oversized allocation returned surface %v and release callback %v", surface, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("used pixels after rejected allocation = %d, want 0", budget.usedPixels)
	}
}

func TestTemporarySurfaceBudgetRejectsInvertedBounds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rectangle{Min: image.Pt(4, 0), Max: image.Pt(0, 4)}
	surface, release, err := budget.allocate(bounds)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if surface != nil || release != nil {
		t.Fatalf("inverted bounds returned surface %v and release callback %v", surface, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("used pixels after rejected inverted bounds = %d, want 0", budget.usedPixels)
	}
}

func TestTemporarySurfaceBudgetAcceptsOffsetBoundsWithinLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(-100, 200, -96, 204)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocation with offset bounds failed: %v", err)
	}
	defer release()
	if surface.Bounds() != bounds {
		t.Fatalf("surface bounds = %v, want %v", surface.Bounds(), bounds)
	}
	if budget.usedPixels != 16 {
		t.Fatalf("used pixels = %d, want 16", budget.usedPixels)
	}
}
