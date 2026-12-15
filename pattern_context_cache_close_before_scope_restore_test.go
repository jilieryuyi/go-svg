package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheCloseThenBackgroundScopeRestoreIsSafe(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: false,
	})
	frame := budget.background
	if frame == nil || frame.available {
		t.Fatal("expected an unavailable new Background scope")
	}
	cache := budget.patternContextCacheForRender()
	key := patternContextKey{
		definitionID: "close-before-scope-restore",
		backgroundScope: frame,
	}
	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("build Pattern tile in unavailable scope")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("render-cache close did not release Pattern ownership before scope restore")
	}

	// The deferred root-scope restore follows cache teardown in renderTree.
	// It must tolerate the cache already being closed and must not double
	// release any Pattern reservation.
	restore()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("scope restore after cache close leaked state: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated cache close changed released accounting: %d", budget.usedPixels)
	}
}
