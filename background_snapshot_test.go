package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotAllocationFailurePreservesOwnerPatternCacheForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	key := patternContextKey{
		definitionID: "snapshot-allocation-failure-owner",
		background: owner,
		backgroundGeneration: owner.generation,
	}
	tile, ok := cache.getOrAllocate(key, bounds, budget)
	if !ok {
		t.Fatal("allocate owner Pattern cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	ownedPixels := budget.usedPixels
	if ownedPixels != 8 || cache.pixels != 4 {
		t.Fatalf("initial resource accounting: reserved=%d cache=%d, want 8 and 4", ownedPixels, cache.pixels)
	}

	// Force only the next 2x2 allocation to exceed the global pixel budget.
	// The already-owned Background and Pattern resources remain live.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("snapshot allocation unexpectedly succeeded beyond the pixel budget")
	}
	if budget.background != owner || owner.surface == nil || owner.release == nil ||
		budget.usedPixels != failedReservation {
		t.Fatal("failed snapshot allocation changed owner scope or pixel reservation")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cache.entries[key].tile != tile || cache.pixels != 4 ||
		pattern.lastContextTile != tile || !pattern.lastContextValid ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner {
		t.Fatal("failed snapshot allocation invalidated the live owner Pattern cache")
	}

	// Restore the real accounting baseline and retry. The successful snapshot
	// must coexist with the original owner cache and unwind without leaks.
	budget.usedPixels = ownedPixels
	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("snapshot retry after allocation failure: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.surface == nil ||
		budget.usedPixels != ownedPixels+4 ||
		cache.entries[key].tile != tile || pattern.lastContextTile != tile {
		t.Fatal("successful retry disturbed the owner Pattern cache or accounting")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil ||
		budget.usedPixels != ownedPixels || cache.entries[key].tile != tile {
		t.Fatal("snapshot restore did not preserve owner resources after retry")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

func TestSnapshotDualBackgroundInputsFailureRetryPreservesPatternOwnerCache(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface.SetRGBA(0, 0, color.RGBA{R: 200, G: 40, B: 20, A: 128})

	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	key := patternContextKey{
		definitionID: "snapshot-dual-input-owner",
		background: owner, backgroundGeneration: owner.generation,
	}
	tile, ok := cache.getOrAllocate(key, bounds, budget)
	if !ok || tile == nil {
		t.Fatal("allocate owner contextual Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	ownerPixels := append([]byte(nil), owner.surface.Pix...)
	ownerReservations := budget.usedPixels

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private Background snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.surface == nil {
		t.Fatal("snapshot did not create an isolated Background surface")
	}
	snapshotPixels := append([]byte(nil), snapshot.surface.Pix...)

	// Change the owner after snapshot creation. The nested Filter must read
	// both BackgroundImage and BackgroundAlpha from the immutable snapshot,
	// not from the now-different owner surface.
	owner.surface.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage",
				"operator": "in", "result": "image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "image-read", "in2": "BackgroundAlpha",
				"operator": "in", "result": "both-inputs-read",
			}},
			{name: "feUnsupported", attrs: map[string]string{}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{"snapshot-dual-input-filter": filter}
		destination := image.NewRGBA(bounds)
	destination.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	destinationBefore := append([]byte(nil), destination.Pix...)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	render := func() error {
		return applySVGFilter(destination, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, clipStack, budget, "snapshot-dual-input-filter")
	}

	if err := render(); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("late dual-input Filter failure = %v, want ErrUnsupportedElement", err)
	}
	if !bytes.Equal(destination.Pix, destinationBefore) {
		t.Fatal("failed dual-input Filter partially published its destination")
	}
	if budget.background != snapshot || !bytes.Equal(snapshot.surface.Pix, snapshotPixels) {
		t.Fatal("failed dual-input Filter changed the active snapshot frame")
	}
	if !bytes.Equal(owner.surface.Pix, []byte{
		0, 0, 255, 255, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}) {
		t.Fatal("owner backdrop mutation was not retained independently of the snapshot")
	}
	if cache.entries[key].tile != tile || pattern.lastContextTile != tile ||
		!pattern.lastContextValid || pattern.lastContextBackground != owner ||
		budget.usedPixels != ownerReservations+4 {
		t.Fatal("dual-input failure changed owner Pattern cache or snapshot resource ownership")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after dual-input failure: filter=%v use=%v clip=%v",
			budget.filterStack, useStack, clipStack)
	}

	// Remove only the late failure and retry against the same snapshot.
	filter.children = filter.children[:2]
	destination = image.NewRGBA(bounds)
	if err := render(); err != nil {
		t.Fatalf("dual-input Filter retry against retained snapshot: %v", err)
	}
	if destination.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful dual-input retry produced no visible output")
	}
	if budget.background != snapshot || !bytes.Equal(snapshot.surface.Pix, snapshotPixels) {
		t.Fatal("successful dual-input retry changed the active snapshot")
	}
	if cache.entries[key].tile != tile || pattern.lastContextTile != tile ||
		budget.usedPixels != ownerReservations+8 {
		t.Fatal("successful dual-input retry disturbed owner Pattern cache or snapshot accounting")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after successful retry: filter=%v use=%v clip=%v",
			budget.filterStack, useStack, clipStack)
	}

	restoreSnapshot()
	if budget.background != owner || cache.entries[key].tile != tile ||
		budget.usedPixels != ownerReservations {
		t.Fatal("snapshot restore did not preserve owner Pattern cache and reservation")
	}
	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

func TestBackgroundSnapshotCopiesOnlyPixelsInsideExplicitRegion(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 3}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 1, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	if err := configureBackgroundRegion(owner, identity(), bounds); err != nil {
		t.Fatalf("configure explicit Background region: %v", err)
	}
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface, owner.release = surface, release

	// Deliberately poison pixels outside the declared region. The owner
	// surface normally receives region-clipped contributions, but snapshots
	// must enforce the region boundary themselves rather than relying on
	// every producer having maintained that invariant.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			surface.SetRGBA(x, y, color.RGBA{R: 255, G: 32, B: 16, A: 255})
		}
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push explicit-region Background snapshot: %v", err)
	}
	snapshot := budget.background
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := snapshot.surface.RGBAAt(x, y)
			inside := x >= 1 && x < 3 && y == 1
			if inside {
				if got != (color.RGBA{R: 255, G: 32, B: 16, A: 255}) {
					t.Errorf("snapshot pixel inside explicit region (%d,%d) = %#v, want copied owner pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("snapshot leaked owner pixel outside explicit region (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatal("snapshot restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

func TestBackgroundSnapshotRestoreWaitsForNestedAccumulateScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	ownerSurface := owner.surface
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 100, A: 255})

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface
	if snapshot == owner || snapshotSurface == nil || snapshotSurface == ownerSurface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}
	if got := snapshotSurface.RGBAAt(0, 0); got != (color.RGBA{R: 100, A: 255}) {
		t.Fatalf("snapshot initial pixel = %#v, want copied owner pixel", got)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	if accumulate == snapshot || accumulate.surface != snapshotSurface {
		t.Fatal("accumulate child must be a distinct frame sharing the snapshot surface")
	}
	if budget.usedPixels != 8 {
		t.Fatalf("owner and snapshot reservation = %d, want 8", budget.usedPixels)
	}

	// A snapshot restore attempted inside a sharing accumulate frame must
	// defer: the child still relies on the snapshot-owned surface.
	restoreSnapshot()
	if budget.background != accumulate || snapshot.surface != snapshotSurface ||
		accumulate.surface != snapshotSurface || budget.usedPixels != 8 {
		t.Fatal("out-of-order restore released or detached the active accumulate backdrop")
	}
	accumulate.surface.SetRGBA(1, 1, color.RGBA{G: 140, A: 255})
	if got := snapshot.surface.RGBAAt(1, 1); got != (color.RGBA{G: 140, A: 255}) {
		t.Fatalf("accumulate frame did not share snapshot pixels: got %#v", got)
	}
	if got := owner.surface.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("accumulate write escaped into original owner: got %#v", got)
	}

	restoreAccumulate()
	if budget.background != snapshot || snapshot.surface != snapshotSurface ||
		budget.usedPixels != 8 {
		t.Fatal("accumulate restore did not reinstate the still-live snapshot")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil ||
		budget.usedPixels != 4 {
		t.Fatalf("snapshot retry did not release only its surface: background=%p surface=%p release=%v reserved=%d",
			budget.background, snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	if got := owner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 100, A: 255}) {
		t.Fatalf("snapshot cleanup changed owner pixels: got %#v", got)
	}

	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil ||
		budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked state: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}

func TestBackgroundSnapshotRestoreIsOneShotAcrossNewerScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 120, A: 255})
	owner := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface: ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push Background snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.surface == owner.surface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatalf("snapshot restore selected %p, want original owner %p", budget.background, owner)
	}
	if snapshot.surface != nil || budget.usedPixels != 0 {
		t.Fatalf("snapshot cleanup incomplete: surface=%p usedPixels=%d", snapshot.surface, budget.usedPixels)
	}

	// A newer scope may be installed after the snapshot has been restored.
	restoreNewScope := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	newScope := budget.background
	if newScope == owner {
		t.Fatal("new Background scope did not create a frame")
	}

	// A duplicate invocation of the old snapshot restore must not pop the
	// newer frame or release resources that belong to that frame.
	restoreSnapshot()
	if budget.background != newScope {
		t.Fatalf("duplicate snapshot restore selected %p, want newer scope %p", budget.background, newScope)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("duplicate snapshot restore changed pixel accounting: got %d, want 0", budget.usedPixels)
	}

	restoreNewScope()
	if budget.background != owner {
		t.Fatalf("new scope restore selected %p, want original owner %p", budget.background, owner)
	}
}

func TestBackgroundSnapshotRestoreWaitsForMixedAccumulateAndNewScopes(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	if accumulate.surface != snapshotSurface {
		t.Fatal("accumulate frame must share snapshot surface")
	}
	restoreNestedNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	if nestedNew == accumulate || nestedNew.surface != nil {
		t.Fatal("nested new frame must be independent and initially unallocated")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new surface: %v", err)
	}
	nestedSurface := nestedNew.surface
	if nestedSurface == snapshotSurface || budget.usedPixels != 12 {
		t.Fatalf("mixed nested reservations = %d, want 12 distinct pixels", budget.usedPixels)
	}

	// The snapshot restore is deliberately attempted while two descendants
	// are active. It must remain retryable throughout both stack transitions.
	restoreSnapshot()
	if budget.background != nestedNew || snapshot.surface != snapshotSurface ||
		accumulate.surface != snapshotSurface || nestedNew.surface != nestedSurface ||
		budget.usedPixels != 12 {
		t.Fatal("snapshot restore disturbed mixed nested scopes")
	}

	restoreNestedNew()
	if budget.background != accumulate || nestedNew.surface != nil ||
		nestedNew.release != nil || budget.usedPixels != 8 {
		t.Fatal("nested new restore did not release only its private surface")
	}
	restoreSnapshot()
	if budget.background != accumulate || snapshot.surface != snapshotSurface ||
		budget.usedPixels != 8 {
		t.Fatal("snapshot restore should still defer while accumulate descendant is active")
	}

	restoreAccumulate()
	if budget.background != snapshot || accumulate.surface != nil ||
		budget.usedPixels != 8 {
		t.Fatal("accumulate restore did not return to snapshot frame")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil ||
		snapshot.release != nil || budget.usedPixels != 4 {
		t.Fatalf("snapshot retry failed after all descendants exited: background=%p surface=%p release=%v reserved=%d",
			budget.background, snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil ||
		budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked resources: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}

func TestBackgroundSnapshotRestoreWaitsForNestedNewScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	ownerSurface := owner.surface

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotSurface := snapshot.surface
	if snapshot == owner || snapshotSurface == nil || snapshotSurface == ownerSurface {
		t.Fatal("snapshot must own a distinct frame and surface")
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	child := budget.background
	if child == snapshot {
		t.Fatal("nested new scope did not create an independent frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new-scope surface: %v", err)
	}
	childSurface := child.surface
	usedWithChild := budget.usedPixels
	if childSurface == nil || childSurface == snapshotSurface || usedWithChild != 12 {
		t.Fatalf("nested state: childSurface=%p snapshotSurface=%p reserved=%d, want distinct surfaces and 12 pixels",
			childSurface, snapshotSurface, usedWithChild)
	}

	// The snapshot restore must defer while a normal nested new scope is
	// active, preserving both surfaces and allowing the same closure to retry.
	restoreSnapshot()
	if budget.background != child {
		t.Fatalf("out-of-order snapshot restore selected %p, want active child %p", budget.background, child)
	}
	if budget.usedPixels != usedWithChild ||
		owner.surface != ownerSurface || snapshot.surface != snapshotSurface ||
		child.surface != childSurface {
		t.Fatal("out-of-order snapshot restore changed active surface ownership or budget accounting")
	}

	restoreChild()
	if budget.background != snapshot {
		t.Fatalf("child restore selected %p, want snapshot %p", budget.background, snapshot)
	}
	if child.surface != nil || child.release != nil || budget.usedPixels != 8 {
		t.Fatalf("child restore retained resources: surface=%p release=%v reserved=%d",
			child.surface, child.release != nil, budget.usedPixels)
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatalf("snapshot retry selected %p, want original owner %p", budget.background, owner)
	}
	if snapshot.surface != nil || snapshot.release != nil || budget.usedPixels != 4 {
		t.Fatalf("snapshot retry retained resources: surface=%p release=%v reserved=%d",
			snapshot.surface, snapshot.release != nil, budget.usedPixels)
	}
	if owner.surface != ownerSurface {
		t.Fatal("snapshot cleanup changed the original owner surface")
	}

	restoreOwner()
	if budget.background != nil || owner.surface != nil || owner.release != nil || budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked state: background=%p surface=%p release=%v reserved=%d",
			budget.background, owner.surface, owner.release != nil, budget.usedPixels)
	}
}

func TestDeferredSnapshotRestorePreservesPatternCacheUntilSnapshotExit(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}

	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	addEntry := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA) {
		t.Helper()
		key := patternContextKey{
			definitionID: id,
			background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok {
			t.Fatalf("allocate Pattern cache entry %q", id)
		}
		return key, tile
	}
	ownerKey, ownerTile := addEntry("snapshot-restore-owner", owner)

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotKey, snapshotTile := addEntry("snapshot-restore-private", snapshot)

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	if activeBackgroundFrame(budget) != snapshot {
		t.Fatal("accumulate descendant did not resolve the private snapshot frame")
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	child := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new Background surface: %v", err)
	}
	childKey, childTile := addEntry("snapshot-restore-child", child)
	if budget.usedPixels != 24 {
		t.Fatalf("reserved pixels with three surfaces and three cache tiles = %d, want 24", budget.usedPixels)
	}

	// An early restore must be a true no-op: descendant and snapshot cache
	// entries, including their fast-path owners, remain valid until their
	// corresponding Background frames actually leave the stack.
	restoreSnapshot()
	if budget.background != child || len(cache.entries) != 3 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[snapshotKey].tile != snapshotTile ||
		cache.entries[childKey].tile != childTile ||
		budget.usedPixels != 24 {
		t.Fatal("deferred snapshot restore invalidated cache entries or changed live resource accounting")
	}

	restoreChild()
	if budget.background != accumulate || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[snapshotKey].tile != snapshotTile ||
		budget.usedPixels != 16 {
		t.Fatal("nested new exit did not invalidate only its own Pattern cache and surface")
	}
	restoreSnapshot()
	if budget.background != accumulate || len(cache.entries) != 2 ||
		cache.entries[snapshotKey].tile != snapshotTile {
		t.Fatal("snapshot restore was not deferred while accumulate descendant remained active")
	}

	restoreAccumulate()
	if budget.background != snapshot {
		t.Fatal("accumulate exit did not restore the snapshot frame")
	}
	restoreSnapshot()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("snapshot exit did not invalidate only snapshot resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked Background or Pattern resources: frame=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

func TestBackgroundSnapshotPreservesTransformedRegionAndPublishedPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background

	// Rotate the user-space region clockwise and translate it into the
	// destination. Its device-space footprint is [2,3) x [0,2).
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner backdrop: %v", err)
	}

	layer, releaseLayer, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate foreground layer: %v", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := layer.PixOffset(x, y)
			layer.Pix[i] = 0
			layer.Pix[i+1] = 255
			layer.Pix[i+2] = 0
			layer.Pix[i+3] = 255
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)
	releaseLayer()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			want := x == 2 && (y == 0 || y == 1)
			got := owner.surface.RGBAAt(x, y).A == 255
			if got != want {
				t.Errorf("owner backdrop alpha at (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push transformed-region snapshot: %v", err)
	}
	snapshot := budget.background
	if !snapshot.regionMapped || snapshot.regionEmpty ||
		snapshot.regionDeviceBounds != owner.regionDeviceBounds ||
		snapshot.regionTransform != owner.regionTransform ||
		snapshot.regionInverse != owner.regionInverse {
		t.Fatal("snapshot did not preserve the owner's transformed region mapping")
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			want := x == 2 && (y == 0 || y == 1)
			got := snapshot.surface.RGBAAt(x, y).A == 255
			if got != want {
				t.Errorf("snapshot alpha at (%d,%d) = %v, want %v", x, y, got, want)
			}
			if gotRegion := backgroundPixelInRegion(snapshot, x, y); gotRegion != want {
				t.Errorf("snapshot region membership at (%d,%d) = %v, want %v", x, y, gotRegion, want)
			}
		}
	}

	restoreSnapshot()
	if budget.background != owner {
		t.Fatal("snapshot restore did not reinstate the owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}
