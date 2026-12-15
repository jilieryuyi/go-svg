package svg2image

import (
	"image"
	"testing"
)

func TestNestedPatternParentFailureRetainsCompletedChildWithinBackgroundScope(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 3, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background: %v", err)
	}
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background: %v", err)
	}

	child := &svgPattern{
		width: 3, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-retained-completed-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	brokenNode := &svgNode{name: "feUnsupported"}
	parent := &svgPattern{
		width: 3, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-failing-parent",
		content: []*svgNode{
			{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#completed-child)",
			}},
			brokenNode,
		},
		patterns: map[string]*svgPattern{"completed-child": child},
		budget: budget,
	}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent Pattern published a tile after a later child element failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 {
		t.Fatalf("parent failure should retain only completed child tile: cache=%p entries=%d",
			cache, len(cache.entries))
	}
	var childTile *image.RGBA
	for key, entry := range cache.entries {
		if key.definitionID == child.definitionID && key.background == inner &&
			key.backgroundGeneration == inner.generation {
			childTile = entry.tile
			break
		}
	}
	if childTile == nil {
		t.Fatal("completed nested child tile was not retained in the active Background frame")
	}
	if cache.pixels != 6 || budget.usedPixels != 18 {
		t.Fatalf("after parent failure: cachePixels=%d reserved=%d, want 6/18",
			cache.pixels, budget.usedPixels)
	}
	if len(cache.buildingDefinitions) != 0 || len(cache.fastPatterns) != 1 {
		t.Fatalf("parent failure left active builds or published an incomplete fast path: builds=%v fastOwners=%d",
			cache.buildingDefinitions, len(cache.fastPatterns))
	}
	if got := childTile.RGBAAt(1, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("completed child tile pixel = %#v, want opaque blue", got)
	}

	// Repair only the parent's trailing content node. The already completed
	// child tile must be reused rather than rasterized again.
	parent.content = parent.content[:1]
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("parent Pattern did not recover after removing the failing child element")
	}
	if len(cache.entries) != 2 || cache.pixels != 12 || budget.usedPixels != 24 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d reserved=%d, want 2/12/24",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := parent.contextualTile(bounds, identity()); got != retried {
		t.Fatal("parent retry did not publish a reusable completed tile")
	}
	if got := child.contextualTile(bounds, identity()); got != childTile {
		t.Fatal("parent retry rebuilt or replaced the completed child tile")
	}
	if len(cache.fastPatterns) != 2 || len(cache.buildingDefinitions) != 0 ||
		len(budget.filterStack) != 0 {
		t.Fatalf("successful parent retry left inconsistent fast/build/filter state: fast=%d builds=%v filters=%v",
			len(cache.fastPatterns), cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 6 {
		t.Fatalf("inner Background unwind retained child/parent Pattern resources: frame=%p entries=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if child.lastContextTile != nil || child.lastContextValid ||
		child.lastContextCache != nil || child.lastContextBackground != nil ||
		parent.lastContextTile != nil || parent.lastContextValid ||
		parent.lastContextCache != nil || parent.lastContextBackground != nil {
		t.Fatal("nested Pattern definitions retained fast-path references after scope exit")
	}
	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
