package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheNestedBuildFailureRetainsCompletedChildForRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	childKey := patternContextKey{definitionID: "nested-child"}
	parentKey := patternContextKey{definitionID: "nested-parent"}
	childBounds := image.Rect(0, 0, 3, 2)
	parentBounds := image.Rect(0, 0, 4, 3)
	childPixel := color.RGBA{R: 30, G: 90, B: 150, A: 255}

	var firstChild *image.RGBA
	if _, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(tile *image.RGBA) error {
			tile.SetRGBA(1, 1, childPixel)
			return nil
		})
		if !childOK || child == nil {
			t.Fatal("nested child tile failed to build")
		}
		firstChild = child
		parent.SetRGBA(0, 0, color.RGBA{A: 255})
		return ErrDocumentTooComplex
	}); ok {
		t.Fatal("parent tile was published after its builder failed")
	}

	if firstChild == nil || len(cache.entries) != 1 || cache.entries[childKey].tile != firstChild {
		t.Fatal("completed nested child was not retained after parent failure")
	}
	if cache.pixels != 6 || budget.usedPixels != 6 || len(cache.releases) != 1 {
		t.Fatalf("after parent failure: entries=%d cachePixels=%d budget=%d releases=%d; want 1/6/6/1",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}
	if got := firstChild.RGBAAt(1, 1); got != childPixel {
		t.Fatalf("nested child changed after parent failure: got %#v want %#v", got, childPixel)
	}

	parentBuilds := 0
	retriedParent, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		parentBuilds++
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(*image.RGBA) error {
			t.Fatal("completed nested child unexpectedly rebuilt during parent retry")
			return nil
		})
		if !childOK || child != firstChild {
			t.Fatal("parent retry did not reuse the completed nested child")
		}
		parent.SetRGBA(2, 1, color.RGBA{G: 220, A: 255})
		return nil
	})
	if !ok || retriedParent == nil || parentBuilds != 1 {
		t.Fatalf("parent retry: tile=%v ok=%v builds=%d", retriedParent, ok, parentBuilds)
	}
	if got := retriedParent.RGBAAt(2, 1); got != (color.RGBA{G: 220, A: 255}) {
		t.Fatalf("retried parent content = %#v, want opaque green", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 18 || budget.usedPixels != 18 || len(cache.releases) != 2 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d budget=%d releases=%d; want 2/18/18/2",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("nested failure/retry close leaked resources: budget=%d cachePixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}
	if !errors.Is(ErrDocumentTooComplex, ErrDocumentTooComplex) {
		t.Fatal("sanity check failed")
	}
}
