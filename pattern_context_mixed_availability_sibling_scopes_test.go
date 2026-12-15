package svg2image

import (
	"image"
	"testing"
)

func TestContextualPatternSeparatesAvailableAndUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "mixed-availability-sibling-scopes",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	restoreAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	available := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate available sibling Background surface: %v", err)
	}
	availableTile := pattern.contextualTile(target, identity())
	if availableTile == nil || pattern.lastContextBackground != available ||
		pattern.lastContextBackgroundScope != available {
		t.Fatal("failed to build Pattern tile in available sibling scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("available sibling cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}
	restoreAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("available sibling teardown retained its Pattern tile or fast path")
	}

	restoreUnavailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	unavailable := budget.background
	if unavailable == available || unavailable.available ||
		activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != unavailable {
		t.Fatal("fixture did not establish an unavailable sibling Background scope")
	}
	unavailableTile := pattern.contextualTile(target, identity())
	if unavailableTile == nil || unavailableTile == availableTile ||
		pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != unavailable {
		t.Fatal("unavailable sibling reused or misidentified the available sibling tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("unavailable sibling cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	restoreUnavailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable sibling teardown retained its Pattern tile or fast path")
	}

	restoreSecondAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	secondAvailable := budget.background
	if err := budget.ensureBackgroundSurface(imageRect2x2); err != nil {
		t.Fatalf("allocate second available sibling Background surface: %v", err)
	}
	secondAvailableTile := pattern.contextualTile(target, identity())
	if secondAvailableTile == nil || secondAvailableTile == availableTile ||
		secondAvailableTile == unavailableTile ||
		pattern.lastContextBackground != secondAvailable ||
		pattern.lastContextBackgroundScope != secondAvailable {
		t.Fatal("second available sibling reused a tile from another scope")
	}
	restoreSecondAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("second available sibling teardown leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("final render-cache close retained Pattern state")
	}
}

var imageRect2x2 = image.Rect(0, 0, 2, 2)
