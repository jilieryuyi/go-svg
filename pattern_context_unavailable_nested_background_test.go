package svg2image

import (
	"image"
	"testing"
)

func TestContextualPatternDoesNotFallThroughUnavailableNestedBackgroundScope(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-nearest-background",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackground != outer {
		t.Fatal("failed to build ancestor-context Pattern tile")
	}

	// The nearest new scope is unavailable. Background lookup must stop here
	// rather than falling through to the still-available ancestor snapshot.
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	inner := budget.background
	if inner == nil || inner.available || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("fixture did not establish an unavailable nearest new scope")
	}

	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil {
		t.Fatal("Pattern without Background-dependent content failed in unavailable scope")
	}
	if innerTile == outerTile || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("Pattern reused the ancestor Background snapshot inside unavailable nested scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 32 {
		t.Fatalf("scope-specific cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outer || activeBackgroundFrame(budget) != outer {
		t.Fatal("leaving unavailable nested scope did not restore ancestor frame")
	}
	restoredTile := pattern.contextualTile(target, identity())
	if restoredTile != outerTile || pattern.lastContextBackground != outer {
		t.Fatal("ancestor Pattern tile was not restored after unavailable nested scope")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}
