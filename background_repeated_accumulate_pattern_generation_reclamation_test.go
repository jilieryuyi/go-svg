package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRepeatedAccumulatePublicationsReclaimEachPriorPatternGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	baseline := budget.usedPixels

	var previousTile *image.RGBA
	var previousPattern *svgPattern
	var previousGeneration uint64
	for publication := 1; publication <= 3; publication++ {
		restoreAccumulate := budget.pushBackgroundScope(enableBackground{
			mode: enableBackgroundAccumulate, regionValid: true,
		})
		layer := image.NewRGBA(bounds)
		layer.SetRGBA(publication-1, 0, color.RGBA{
			R: uint8(40 * publication), G: uint8(20 * publication), A: 255,
		})
		budget.accumulateBackgroundSurface(layer, 1)
		generation := owner.generation
		if generation != uint64(publication) {
			t.Fatalf("publication %d generation = %d, want %d", publication, generation, publication)
		}

		key := patternContextKey{
			definitionID: "repeated-accumulate-generation",
			background: owner, backgroundGeneration: generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern tile for publication %d", publication)
		}
		if previousTile != nil {
			if _, exists := cache.entries[patternContextKey{
				definitionID: key.definitionID,
				background: owner, backgroundGeneration: previousGeneration,
			}]; exists {
				t.Fatalf("publication %d retained generation %d cache entry", publication, previousGeneration)
			}
			if previousPattern.lastContextTile != nil || previousPattern.lastContextValid ||
				previousPattern.lastContextCache != nil || previousPattern.lastContextBackground != nil ||
				previousPattern.lastContextBackgroundGeneration != 0 {
				t.Fatalf("publication %d retained previous generation %d fast path", publication, previousGeneration)
			}
			if tile == previousTile {
				t.Fatalf("publication %d reused previous generation tile", publication)
			}
		}
		if cache.pixels != 4 || budget.usedPixels != baseline+4 || len(cache.entries) != 1 {
			t.Fatalf("publication %d accounting: cachePixels=%d reserved=%d entries=%d, want 4/%d/1",
				publication, cache.pixels, budget.usedPixels, len(cache.entries), baseline+4)
		}
		if got := owner.surface.RGBAAt(publication-1, 0); got.A != 255 {
			t.Fatalf("publication %d did not reach owner surface: %#v", publication, got)
		}

		pattern := &svgPattern{
			lastContextTile: tile, lastContextValid: true,
			lastContextCache: cache, lastContextBackground: owner,
			lastContextBackgroundGeneration: generation,
		}
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
		previousTile, previousPattern, previousGeneration = tile, pattern, generation
		restoreAccumulate()
		if budget.background != owner || owner.generation != generation {
			t.Fatalf("publication %d restore changed ancestor frame or generation", publication)
		}
	}

	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		previousPattern.lastContextTile != nil || previousPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
