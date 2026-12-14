package svg2image

import (
	"image"
	"testing"
)

func TestPatternContextCacheIsRenderScopedAndCloseIsIdempotent(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	if first == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}
	if reused := budget.patternContextCacheForRender(); reused != first {
		t.Fatal("same render operation did not reuse its Pattern context cache")
	}

	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "render-one"}, image.Rect(0, 0, 4, 3), budget); !ok {
		t.Fatal("failed to allocate render-scoped Pattern tile")
	}
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels = %d, want 12", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("render close retained cache or pixel reservation: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}

	// Cleanup is deliberately safe to call more than once, including when a
	// render exits through multiple deferred cleanup paths.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated render close changed pixel accounting: %d", budget.usedPixels)
	}

	second := budget.patternContextCacheForRender()
	if second == nil || second == first {
		t.Fatal("a subsequent render reused the closed render's Pattern cache")
	}
	if _, ok := second.getOrAllocate(patternContextKey{definitionID: "render-two"}, image.Rect(0, 0, 2, 2), budget); !ok {
		t.Fatal("new render could not allocate a Pattern tile")
	}
	if budget.usedPixels != 4 {
		t.Fatalf("new render reserved pixels = %d, want 4", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render close leaked %d temporary pixels", budget.usedPixels)
	}
}
