package svg2image

import (
 "errors"
 "fmt"
 "image"
 "testing"
)

func TestTemporarySurfaceBudgetRejectsAggregateOverflow(t *testing.T) {
 budget:=&temporarySurfaceBudget{}
 first,release,err:=budget.allocate(image.Rect(0,0,4096,2048))
 if err!=nil { t.Fatalf("first allocation failed: %v",err) }
 if first==nil { t.Fatal("first surface is nil") }
 if _,_,err=budget.allocate(image.Rect(0,0,4097,2048));!errors.Is(err,ErrTemporaryPixelLimit) {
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
	// buildPatterns only accepts definitions present in the authoritative
	// document ID table; provide the same mapping that Parse/Render supplies.
	ids := map[string]*svgNode{"tile": root.children[0]}
	patterns, release := buildPatterns(root, nil, ids, budget)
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-512); got != want {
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


func TestEmbeddedSVGByteBudgetRejectsAggregateOverflowAndReleases(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	release, err := budget.reserveEmbeddedSVGBytes(maxEmbeddedSVGResourceBytes - 4)
	if err != nil { t.Fatalf("reserve near-limit bytes: %v", err) }
	if _, err := budget.reserveEmbeddedSVGBytes(5); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("aggregate overflow error = %v, want ErrInputTooLarge", err)
	}
	if budget.usedEmbeddedSVGBytes != maxEmbeddedSVGResourceBytes-4 {
		t.Fatalf("used bytes after rejected reservation = %d", budget.usedEmbeddedSVGBytes)
	}
	release()
	release()
	if budget.usedEmbeddedSVGBytes != 0 {
		t.Fatalf("used bytes after release = %d, want 0", budget.usedEmbeddedSVGBytes)
	}
	if _, err := budget.reserveEmbeddedSVGBytes(maxEmbeddedSVGResourceBytes); err != nil {
		t.Fatalf("reserve full budget after release: %v", err)
	}
}

func TestEmbeddedSVGReferenceStackDetectsCyclesAndUnwinds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	leaveA, err := budget.enterEmbeddedSVGReference("resource-a")
	if err != nil { t.Fatal(err) }
	leaveB, err := budget.enterEmbeddedSVGReference("resource-b")
	if err != nil { t.Fatal(err) }
	if _, err := budget.enterEmbeddedSVGReference("resource-a"); err == nil {
		t.Fatal("expected recursive resource cycle to be rejected")
	}
	leaveA()
	if budget.embeddedSVGDepth != 1 || budget.embeddedSVGStack["resource-a"] {
		t.Fatalf("stack after outer unwind: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
	leaveB()
	if budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("stack after unwind: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
}

func TestEmbeddedSVGReferenceStackEnforcesDepthLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	leaves := make([]func(), 0, maxEmbeddedSVGReferenceDepth)
	for i := 0; i < maxEmbeddedSVGReferenceDepth; i++ {
		leave, err := budget.enterEmbeddedSVGReference(fmt.Sprintf("resource-%d", i))
		if err != nil { t.Fatalf("enter depth %d: %v", i+1, err) }
		leaves = append(leaves, leave)
	}
	if _, err := budget.enterEmbeddedSVGReference("too-deep"); err == nil {
		t.Fatal("expected nested SVG depth limit to reject additional resource")
	}
	for i := len(leaves)-1; i >= 0; i-- { leaves[i]() }
	if budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("stack after full unwind: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
}


func TestRenderTreeWithBudgetIsolatesDocumentStateAndSharesAccounting(t *testing.T) {
	background := &backgroundContext{}
	budget := &temporarySurfaceBudget{
		usedEmbeddedSVGBytes: 23,
		viewportWidth: 33, viewportHeight: 44,
		viewportOriginX: 5, viewportOriginY: 6,
		background: background,
	}
	releasePixels, err := budget.reservePixels(7)
	if err != nil { t.Fatal(err) }
	defer releasePixels()
	root := &svgNode{
		name: "svg",
		attrs: map[string]string{"viewBox": "0 0 10 10"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "10", "height": "10", "fill": "#ff0000"},
		}},
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render with shared budget: %v", err)
	}
	if budget.usedPixels != 7 || budget.usedEmbeddedSVGBytes != 23 {
		t.Fatalf("shared accounting changed: pixels=%d bytes=%d", budget.usedPixels, budget.usedEmbeddedSVGBytes)
	}
	if budget.viewportWidth != 33 || budget.viewportHeight != 44 ||
		budget.viewportOriginX != 5 || budget.viewportOriginY != 6 {
		t.Fatalf("parent viewport was not restored: %+v", budget)
	}
	if budget.background != background {
		t.Fatal("parent background scope was not restored")
	}
	if got := dst.RGBAAt(5, 5); got.R != 255 || got.G != 0 || got.B != 0 || got.A == 0 {
		t.Fatalf("rendered child document pixel = %#v, want opaque red", got)
	}
}


// L1070: nested SVG document state must unwind even when descendant rendering
// fails after the nested viewport has been installed.
func TestRenderTreeWithBudgetRestoresNestedViewportAndCachesAfterError(t *testing.T) {
	background := &backgroundContext{}
	patterns := &patternContextCache{}
	budget := &temporarySurfaceBudget{
		usedEmbeddedSVGBytes: 29,
		viewportWidth: 33, viewportHeight: 44,
		viewportOriginX: 5, viewportOriginY: 6,
		background: background,
		patternContexts: patterns,
		patternContextFailureGeneration: 7,
	}
	root := &svgNode{
		name: "svg",
		attrs: map[string]string{"viewBox": "0 0 10 10"},
		children: []*svgNode{{
			name: "svg",
			attrs: map[string]string{"viewBox": "2 3 5 6"},
			children: []*svgNode{{
				name: "rect",
				attrs: map[string]string{
					"width": "5", "height": "6",
					"transform": "matrix(1,0,0,1,NaN,0)",
				},
			}},
		}},
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err == nil {
		t.Fatal("nested descendant with a non-finite transform unexpectedly rendered")
	}
	if budget.viewportWidth != 33 || budget.viewportHeight != 44 ||
		budget.viewportOriginX != 5 || budget.viewportOriginY != 6 {
		t.Fatalf("parent viewport after nested render error = (%v,%v,%v,%v), want (33,44,5,6)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	if budget.background != background {
		t.Fatal("parent background context was not restored after nested render error")
	}
	if budget.patternContexts != patterns || budget.patternContextFailureGeneration != 7 {
		t.Fatal("parent pattern cache scope was not restored after nested render error")
	}
	if budget.usedEmbeddedSVGBytes != 29 || budget.usedPixels != 0 ||
		budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("resource accounting after nested render error: bytes=%d pixels=%d depth=%d stack=%v",
			budget.usedEmbeddedSVGBytes, budget.usedPixels, budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
}


// L1881: a failed reference callback must unwind both the local key and the
// render-wide scope counter, so a later independent traversal can reuse it.
func TestSVGReferenceScopeUnwindsAfterCallbackError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	stack := make(map[string]bool)
	wantErr := errors.New("synthetic referenced render failure")

	err := renderWithSVGReferenceStack(stack, "shared-target", func() error {
		if !stack["shared-target"] {
			t.Fatal("reference key was not installed for callback")
		}
		if budget.activeReferenceScopes != 1 {
			t.Fatalf("active reference scopes in callback = %d, want 1", budget.activeReferenceScopes)
		}
		return wantErr
	}, budget)
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderWithSVGReferenceStack() error = %v, want %v", err, wantErr)
	}
	if stack["shared-target"] || len(stack) != 0 {
		t.Fatalf("reference stack after callback error = %v, want empty", stack)
	}
	if budget.activeReferenceScopes != 0 {
		t.Fatalf("active reference scopes after callback error = %d, want 0", budget.activeReferenceScopes)
	}

	// The same target must be enterable after the failed callback unwinds.
	err = renderWithSVGReferenceStack(stack, "shared-target", func() error {
		if !stack["shared-target"] {
			t.Fatal("reference key was not restored for subsequent callback")
		}
		return nil
	}, budget)
	if err != nil {
		t.Fatalf("subsequent reference traversal failed: %v", err)
	}
	if len(stack) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("reference scope after subsequent traversal: stack=%v active=%d, want empty/0",
			stack, budget.activeReferenceScopes)
	}
}

func TestSVGReferenceScopeReleaseIsIdempotent(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	stack := make(map[string]bool)
	leave := enterSVGReferenceStackWithBudget(stack, "target", budget)
	if budget.activeReferenceScopes != 1 || !stack["target"] {
		t.Fatalf("entered scope: stack=%v active=%d, want target/1", stack, budget.activeReferenceScopes)
	}
	leave()
	leave()
	if len(stack) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("scope after repeated release: stack=%v active=%d, want empty/0", stack, budget.activeReferenceScopes)
	}
}


// L1882: the combined depth must count each visible reference once, while
// retaining scopes hidden behind contextual Pattern traversal's fresh maps.
func TestActiveSVGReferenceDepthCombinesVisibleStacksAndHiddenScopes(t *testing.T) {
	tests := []struct {
		name       string
		use        int
		clip       int
		mask       int
		filter     int
		pattern    int
		active     int
		want       int
	}{
		{
			name: "visible per-kind stacks exceed mirrored budget counter",
			use: 2, clip: 1, mask: 2, filter: 1, pattern: 1,
			active: 5, want: 7,
		},
		{
			name: "hidden contextual scopes exceed caller-visible stacks",
			use: 1, clip: 1, mask: 1, filter: 0, pattern: 0,
			active: 9, want: 9,
		},
		{
			name: "mirrored scopes are not double counted",
			use: 2, clip: 1, mask: 1, filter: 1, pattern: 1,
			active: 6, want: 6,
		},
		{
			name: "empty stacks and nil budget",
			want: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			makeStack := func(prefix string, count int) map[string]bool {
				stack := make(map[string]bool, count)
				for i := 0; i < count; i++ {
					stack[fmt.Sprintf("%s-%d", prefix, i)] = true
				}
				return stack
			}
			budget := &temporarySurfaceBudget{
				maskStack: makeStack("mask", tc.mask),
				filterStack: makeStack("filter", tc.filter),
				activeReferenceScopes: tc.active,
			}
			if tc.pattern > 0 {
				budget.patternContexts = &patternContextCache{
					buildingDefinitions: makeStack("pattern", tc.pattern),
				}
			}
			var got int
			if tc.name == "empty stacks and nil budget" {
				got = activeSVGReferenceDepth(nil, nil, nil)
			} else {
				got = activeSVGReferenceDepth(makeStack("use", tc.use), makeStack("clip", tc.clip), budget)
			}
			if int64(got) != int64(tc.want) {
				t.Fatalf("activeSVGReferenceDepth() = %d, want %d", got, tc.want)
			}
		})
	}
}
