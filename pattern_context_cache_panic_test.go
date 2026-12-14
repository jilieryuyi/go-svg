package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheBuilderPanicReleasesReservationAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 7, 5)

	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("builder panic was unexpectedly swallowed")
			}
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated renderer panic")
		})
	}()

	if budget.usedPixels != 0 {
		t.Fatalf("builder panic leaked %d temporary pixels", budget.usedPixels)
	}
	if cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("builder panic published partial cache state: pixels=%d entries=%d releases=%d",
			cache.pixels, len(cache.entries), len(cache.releases))
	}

	want := color.RGBA{R: 17, G: 34, B: 51, A: 255}
	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(3, 2, want)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("same key could not be retried after builder panic")
	}
	if got := tile.RGBAAt(3, 2); got != want {
		t.Fatalf("retry tile pixel = %#v, want %#v", got, want)
	}
	if budget.usedPixels != 35 || cache.pixels != 35 || len(cache.entries) != 1 || len(cache.releases) != 1 {
		t.Fatalf("successful retry accounting = budget:%d cache:%d entries:%d releases:%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels after retry", budget.usedPixels)
	}
}
