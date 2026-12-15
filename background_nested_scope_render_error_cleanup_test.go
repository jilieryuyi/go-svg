package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedNewBackgroundScopeRenderErrorRestoresParentAndReleasesChildSurfaces(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<g id="nested" enable-background="new">
			<rect x="0" y="0" width="-1" height="2" fill="red"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Background error fixture: %v", err)
	}
	nested := root.children[0]
	ids := map[string]*svgNode{"nested": nested}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))
	parentSurface := image.NewRGBA(dst.Bounds())
	parentSurface.SetRGBA(0, 0, color.RGBA{B: 90, A: 255})
	parent := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: parentSurface,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{
		background: parent,
		filterStack: make(map[string]bool),
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err = renderNodeWithBackgroundCapture(
		dst, nested, base, identity(), parseGradients(root),
		map[string]*svgPattern{}, ids, make(map[string]bool),
		make(map[string]bool), budget,
	)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
		t.Fatalf("nested render error = %v, want negative rectangle dimensions", err)
	}
	if budget.background != parent {
		t.Fatal("nested render error did not restore the exact parent Background frame")
	}
	if parent.surface != parentSurface {
		t.Fatal("nested render error replaced or released the parent-owned Background surface")
	}
	// The parent surface is caller-owned and is not budget-reserved here.
	// All allocations made by the failing nested traversal (capture layer,
	// nested Background surface) must have been released.
	if budget.usedPixels != 0 {
		t.Fatalf("nested render error leaked %d temporary pixels", budget.usedPixels)
	}
	if got, want := parentSurface.RGBAAt(0, 0), (color.RGBA{B: 90, A: 255}); got != want {
		t.Fatalf("nested render error mutated parent Background surface: got %#v want %#v", got, want)
	}
}


func TestBackgroundScopeExitInvalidatesPatternTilesBeforeReleasingSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
	}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	bounds := image.Rect(0, 0, 4, 4)
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate scope-owned Background surface: %v", err)
	}
	if frame.surface == nil || budget.usedPixels != 16 {
		t.Fatalf("Background surface allocation: surface=%p reserved=%d, want surface and 16 pixels", frame.surface, budget.usedPixels)
	}

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-owned-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	tile := pattern.contextualTile(targetBounds, identity())
	if tile == nil {
		t.Fatal("contextual Pattern tile build failed inside Background scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		pattern.lastContextBackground != frame || budget.usedPixels != 32 {
		t.Fatalf("in-scope cache state: cache=%p entries=%d owners=%d background=%p reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), pattern.lastContextBackground, budget.usedPixels)
	}

	restore()
	if budget.background != nil {
		t.Fatal("Background scope exit did not restore the root frame")
	}
	if frame.surface != nil || frame.release != nil {
		t.Fatal("Background scope exit retained its owned surface or release closure")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("Background scope exit retained Pattern fast-path references to the ended scope")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 {
		t.Fatalf("scope exit retained cache resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	// The render cache remains open; its later close must tolerate entries
	// already invalidated and released by the Background scope boundary.
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestRepeatedBackgroundScopesDoNotAccumulateReleasedPatternEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "repeated-scope-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	for i := 0; i < 32; i++ {
		restore := budget.pushBackgroundScope(enableBackground{
			mode: enableBackgroundNew, regionValid: true,
		})
		if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
			t.Fatalf("scope %d Background allocation: %v", i, err)
		}
		if pattern.contextualTile(targetBounds, identity()) == nil {
			t.Fatalf("scope %d contextual Pattern tile build failed", i)
		}
		cache := budget.patternContexts
		if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
			cache.pixels != 16 || budget.usedPixels != 32 {
			t.Fatalf("scope %d live state: cache=%p entries=%d owners=%d cachePixels=%d reserved=%d",
				i, cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}

		restore()
		if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
			cache.pixels != 0 || budget.usedPixels != 0 {
			t.Fatalf("scope %d retained released cache state: entries=%d owners=%d cachePixels=%d reserved=%d",
				i, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("scope %d retained Pattern fast-path references", i)
		}
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final close retained resources: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestInnerBackgroundScopeExitPreservesOuterPatternCacheEntry(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-scope-cache-preservation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerTile := pattern.contextualTile(targetBounds, identity())
	if outerTile == nil {
		t.Fatal("outer contextual Pattern tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || budget.usedPixels != 32 {
		t.Fatalf("outer cache state: cache=%p entries=%d reserved=%d",
			cache, len(cache.entries), budget.usedPixels)
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	innerTile := pattern.contextualTile(targetBounds, identity())
	if innerTile == nil || innerTile == outerTile {
		t.Fatal("inner scope did not build an independent contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 64 ||
		pattern.lastContextBackground != inner {
		t.Fatalf("nested cache state: entries=%d cachePixels=%d reserved=%d owner=%p",
			len(cache.entries), cache.pixels, budget.usedPixels, pattern.lastContextBackground)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner scope exit did not restore the outer Background frame")
	}
	if inner.surface != nil || inner.release != nil {
		t.Fatal("inner scope exit retained its owned Background surface")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner scope exit damaged outer cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	outerEntryFound := false
	for key, entry := range cache.entries {
		if key.background == outer && entry.tile == outerTile {
			outerEntryFound = true
		}
	}
	if !outerEntryFound {
		t.Fatal("inner scope exit removed the outer Background cache entry")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("inner scope exit retained the inner Pattern fast-path references")
	}

	// The outer entry must remain reusable even though the Pattern's single
	// fast-path slot was invalidated when the inner scope ended.
	reusedOuterTile := pattern.contextualTile(targetBounds, identity())
	if reusedOuterTile != outerTile {
		t.Fatal("returning to the outer scope did not reuse its still-live cached tile")
	}
	if pattern.lastContextBackground != outer || pattern.lastContextCache != cache ||
		budget.usedPixels != 32 {
		t.Fatalf("outer fast path was not restored without reallocating: background=%p cache=%p reserved=%d",
			pattern.lastContextBackground, pattern.lastContextCache, budget.usedPixels)
	}

	restoreOuter()
	if budget.background != nil || outer.surface != nil || outer.release != nil {
		t.Fatal("outer scope exit did not release and restore its Background state")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final outer cleanup retained resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("final outer scope exit retained Pattern fast-path references")
	}
}


func TestNestedBackgroundScopeExitInvalidatesMultipleRealPatternOwners(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	outerPattern := newPattern("outer-owner", "red")
	innerPatternA := newPattern("inner-owner-a", "green")
	innerPatternB := newPattern("inner-owner-b", "blue")
	patterns := []*svgPattern{outerPattern, innerPatternA, innerPatternB}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerTile := outerPattern.contextualTile(targetBounds, identity())
	if outerTile == nil {
		t.Fatal("build outer Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("outer state: cache=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	innerTiles := make([]*image.RGBA, 0, 2)
	for i, pattern := range patterns[1:] {
		tile := pattern.contextualTile(targetBounds, identity())
		if tile == nil || tile == outerTile {
			t.Fatalf("build independent inner Pattern tile %d", i)
		}
		innerTiles = append(innerTiles, tile)
	}
	if len(cache.entries) != 3 || len(cache.fastPatterns) != 3 ||
		cache.pixels != 48 || budget.usedPixels != 80 {
		t.Fatalf("nested state: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	restoreInner()
	if budget.background != outer || inner.surface != nil || inner.release != nil {
		t.Fatal("inner scope exit did not restore outer frame and release inner surface")
	}
	if len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner exit retained incorrect resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner scope exit invalidated the outer Pattern's live fast path")
	}
	for i, pattern := range patterns[1:] {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Fatalf("inner Pattern owner %d retained exited-scope references", i)
		}
		if cache.fastPatterns != nil {
			if _, ok := cache.fastPatterns[pattern]; ok {
				t.Fatalf("inner Pattern owner %d remained registered after scope exit", i)
			}
		}
	}
	for i, tile := range innerTiles {
		if tile == nil {
			t.Fatalf("inner tile %d unexpectedly nil", i)
		}
	}

	if got := outerPattern.contextualTile(targetBounds, identity()); got != outerTile {
		t.Fatal("outer Pattern did not reuse its original tile after inner scope exit")
	}
	if budget.usedPixels != 32 || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("outer tile reuse allocated or retained extra resources: entries=%d owners=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), budget.usedPixels)
	}

	restoreOuter()
	if budget.background != nil || outer.surface != nil || outer.release != nil ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("outer scope cleanup leaked resources: background=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for i, pattern := range patterns {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("Pattern owner %d retained references after final cleanup", i)
		}
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("idempotent final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestAccumulateSnapshotPatternCacheIsIsolatedAndRestored(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface.SetRGBA(1, 1, color.RGBA{R: 180, A: 255})

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "accumulate-snapshot-cache-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	ownerTile := pattern.contextualTile(target, identity())
	if ownerTile == nil {
		t.Fatal("build owner-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || budget.usedPixels != 32 {
		t.Fatalf("owner state: cache=%p entries=%d reserved=%d", cache, len(cache.entries), budget.usedPixels)
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private accumulate snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.parent != owner || snapshot.surface == owner.surface {
		t.Fatal("snapshot did not own an independent Background frame and surface")
	}
	if got := snapshot.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("snapshot did not copy owner backdrop: got %#v", got)
	}
	snapshot.surface.SetRGBA(1, 1, color.RGBA{B: 200, A: 255})
	if got := owner.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("mutating private snapshot changed owner backdrop: %#v", got)
	}

	snapshotTile := pattern.contextualTile(target, identity())
	if snapshotTile == nil || snapshotTile == ownerTile {
		t.Fatal("snapshot scope reused the owner's contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 64 ||
		pattern.lastContextBackground != snapshot {
		t.Fatalf("snapshot cache state: entries=%d pixels=%d reserved=%d owner=%p",
			len(cache.entries), cache.pixels, budget.usedPixels, pattern.lastContextBackground)
	}

	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil {
		t.Fatal("snapshot restore did not return to owner or release snapshot surface")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("snapshot restore damaged owner cache accounting: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	for key, entry := range cache.entries {
		if key.background != owner || entry.tile != ownerTile {
			t.Fatal("snapshot restore retained the private tile or removed the owner tile")
		}
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("snapshot restore retained fast-path references to its ended scope")
	}
	if got := pattern.contextualTile(target, identity()); got != ownerTile {
		t.Fatal("owner Pattern tile was not reusable after snapshot restore")
	}
	if budget.usedPixels != 32 || len(cache.entries) != 1 {
		t.Fatalf("owner tile reuse changed accounting: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	restoreOwner()
	if budget.background != nil || len(cache.entries) != 0 ||
		len(cache.fastPatterns) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked resources: background=%p entries=%d owners=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
}
