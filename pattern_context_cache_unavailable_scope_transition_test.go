package svg2image

import (
	"image"
	"testing"
)

func TestPatternCacheRejectsBuildWhenUnavailableBackgroundScopeChanges(t *testing.T) {
	first := &backgroundContext{mode: enableBackgroundNew, available: false}
	second := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: first}
	cache := &patternContextCache{}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-transition", targetBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != first {
		t.Fatal("key did not capture the unavailable nearest Background scope")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, func(*image.RGBA) error {
		// Switch to another unavailable new scope. The active Background
		// snapshot remains nil, so only scope-identity validation detects it.
		budget.background = second
		return nil
	})
	if ok || tile != nil {
		t.Fatalf("cross-scope build returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cross-scope build leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
}
