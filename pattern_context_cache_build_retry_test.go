package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheFailedBuildReleasesReservationAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 3, 2)
	key := patternContextKey{definitionID: "retry-after-failed-build"}
	buildErr := errors.New("injected Pattern content failure")

	partial, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return buildErr
	})
	if ok || partial != nil {
		t.Fatalf("failed build returned tile=%p ok=%t, want nil/false", partial, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || len(cache.releases) != 0 {
		t.Fatalf("failed build published cache state: entries=%d pixels=%d releases=%d",
			len(cache.entries), cache.pixels, len(cache.releases))
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build retained %d temporary pixels, want 0", budget.usedPixels)
	}

	var built *image.RGBA
	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		built = dst
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("retry received partially rendered tile pixel %#v", got)
		}
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || tile == nil || tile != built {
		t.Fatalf("successful retry returned tile=%p built=%p ok=%t", tile, built, ok)
	}
	if len(cache.entries) != 1 || cache.pixels != 6 || len(cache.releases) != 1 || budget.usedPixels != 6 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d releases=%d reserved=%d, want 1/6/1/6",
			len(cache.entries), cache.pixels, len(cache.releases), budget.usedPixels)
	}
	if got := tile.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("successful retry pixel = %#v, want green", got)
	}

	// A cache hit must return the completed immutable tile without rerunning
	// the builder or changing its reservation.
	hit, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("cache hit unexpectedly reran the Pattern builder")
		return nil
	})
	if !ok || hit != tile || budget.usedPixels != 6 || len(cache.releases) != 1 {
		t.Fatalf("cache hit changed tile ownership: hit=%p ok=%t reserved=%d releases=%d",
			hit, ok, budget.usedPixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}
}
