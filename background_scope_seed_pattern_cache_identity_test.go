package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextKeyChangesWhenNestedBackgroundScopeIsSeeded(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	ancestorSurface := image.NewRGBA(bounds)
	ancestorSurface.SetRGBA(0, 0, color.RGBA{R: 80, A: 128})
	ancestor := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 4,
		surface: ancestorSurface,
	}
	nested := &backgroundContext{
		parent: ancestor, mode: enableBackgroundNew, available: true,
		generation: 0,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2, background: nested,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("seeded-background-scope", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid nested Background scope did not produce a Pattern key")
		}
		return got
	}

	beforeSeed := key()
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(1, 1, color.RGBA{B: 96, A: 192})
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed nested Background scope: %v", err)
	}
	if nested.surface == nil || nested.release == nil || nested.generation != 1 {
		t.Fatalf("seed did not publish a new Background surface and generation: surface=%p release=%v generation=%d",
			nested.surface, nested.release != nil, nested.generation)
	}
	if got := nested.surface.RGBAAt(0, 0); got != (color.RGBA{R: 80, A: 128}) {
		t.Fatalf("seeded nested backdrop pixel = %#v, want inherited ancestor pixel", got)
	}
	if got := nested.surface.RGBAAt(1, 1); got != (color.RGBA{B: 96, A: 192}) {
		t.Fatalf("seeded nested destination pixel = %#v, want current destination pixel", got)
	}

	afterSeed := key()
	if afterSeed == beforeSeed {
		t.Fatal("seeding nested Background surface reused the pre-seed Pattern cache key")
	}
	if again := key(); again != afterSeed {
		t.Fatal("unchanged seeded Background scope did not retain stable Pattern cache identity")
	}

	budget.closePatternContextCache()
	if nested.release != nil {
		nested.release()
		nested.release = nil
	}
	if budget.usedPixels != 0 {
		t.Fatalf("Background scope cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}
