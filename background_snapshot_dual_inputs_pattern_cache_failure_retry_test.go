package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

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
	source := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	destination := image.NewRGBA(bounds)
	destination.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	destinationBefore := append([]byte(nil), destination.Pix...)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	render := func() error {
		return applySVGFilter(destination, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, clipStack, budget, "snapshot-dual-input-filter")
	}
	_ = source // SourceGraphic is generated from target by the Filter evaluator.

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
		budget.usedPixels != ownerReservations+8 {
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
