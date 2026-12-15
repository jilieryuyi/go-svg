package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedBackgroundGenerationRefreshReleasesChildPatternTilesAndRestoresParentCache(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2,
	}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	rootFrame := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate root backdrop: %v", err)
	}
	pattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "red",
			}}},
			budget: budget,
		}
	}
	rootPattern := pattern("nested-generation-root")
	rootTile := rootPattern.contextualTile(bounds, identity())
	if rootTile == nil {
		t.Fatal("build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache: cache=%p entries=%d pixels=%d", cache, len(cache.entries), cache.pixels)
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	childFrame := budget.background
	if childFrame == rootFrame || childFrame.parent == nil {
		t.Fatal("nested new Background frame was not isolated from root")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate child backdrop: %v", err)
	}
	childPattern := pattern("nested-generation-child")
	firstChildTile := childPattern.contextualTile(bounds, identity())
	if firstChildTile == nil || firstChildTile == rootTile {
		t.Fatal("build independent child-scope Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("initial nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	secondChildTile := childPattern.contextualTile(bounds, identity())
	if secondChildTile == nil || secondChildTile == firstChildTile {
		t.Fatal("child Pattern reused a tile from the previous Background generation")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("refreshed nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextBackground != childFrame ||
		childPattern.lastContextBackgroundGeneration != childFrame.generation {
		t.Fatal("child Pattern fast path does not identify the refreshed child generation")
	}

	// An out-of-order parent restore must not pop the active child frame or
	// invalidate either frame's Pattern cache. The same closure must remain
	// usable once the child has been restored.
	restoreRoot()
	if budget.background != childFrame || len(cache.entries) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatal("out-of-order root restore changed the active child scope or its cache ownership")
	}

	restoreChild()
	if budget.background != rootFrame {
		t.Fatal("leaving nested Background scope did not restore exact root frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("child scope retained stale Pattern or backdrop resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextTile != nil || childPattern.lastContextValid ||
		childPattern.lastContextCache != nil || childPattern.lastContextBackground != nil {
		t.Fatal("child Pattern retained a fast-path reference after its Background scope exited")
	}
	if got := rootPattern.contextualTile(bounds, identity()); got != rootTile {
		t.Fatal("root Pattern cache was not reusable after child generation refresh and unwind")
	}
	if budget.usedPixels != 8 || len(cache.entries) != 1 {
		t.Fatalf("root cache reuse changed resource accounting: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final scope cleanup leaked resources: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
