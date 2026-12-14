package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestActiveBackgroundFrameSkipsAccumulateScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: enableBackgroundAccumulate}}
	outer := &backgroundContext{parent: budget.background, mode: enableBackgroundNew, available: true}
	inner := &backgroundContext{parent: outer, mode: enableBackgroundAccumulate, available: true}
	budget.background = inner
	if got := activeBackgroundFrame(budget); got != outer {
		t.Fatalf("active background frame = %p, want nearest enabled new frame %p", got, outer)
	}
}

func TestActiveBackgroundFrameRejectsUnavailableNewScope(t *testing.T) {
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: enableBackgroundNew, available: false}}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("active background frame = %#v, want nil for unavailable scope", got)
	}
	if got := activeBackgroundFrame(nil); got != nil {
		t.Fatalf("nil budget returned background frame %#v", got)
	}
}

func TestFilterAcceptsBackgroundImageInActiveNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<rect x="1" y="1" width="2" height="2" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter using BackgroundImage: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("preceding sibling pixel = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("multiply result pixel = %#v, want opaque black from red backdrop and blue source", got)
	}
}

func TestFilterAcceptsBackgroundAlphaInActiveNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<g enable-background="new">
	<rect x="0" y="0" width="4" height="4" fill="red" opacity="0.5"/>
	<rect x="1" y="1" width="2" height="2" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter using BackgroundAlpha: %v", err)
	}
	if got := dst.RGBAAt(1, 1).A; got != 192 {
		t.Fatalf("composited alpha = %d, want 192 after 50%% backdrop alpha masks opaque source", got)
	}
}

func TestFilterRejectsBackgroundImageOutsideNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage"/></filter></defs>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err == nil {
		t.Fatal("filter using BackgroundImage outside enable-background:new unexpectedly succeeded")
	}
}
func TestMakeBackgroundAlphaSurfaceCopiesOnlyAlphaAndReleasesBudget(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	surface := image.NewRGBA(bounds)
	surface.SetRGBA(2, 3, color.RGBA{R: 200, G: 10, B: 20, A: 64})
	surface.SetRGBA(3, 4, color.RGBA{R: 30, G: 40, B: 50, A: 192})
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: surface}
	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, frame)
	if err != nil {
		t.Fatalf("make background alpha surface: %v", err)
	}
	if got := alpha.RGBAAt(2, 3); got != (color.RGBA{A: 64}) {
		t.Fatalf("first alpha pixel = %#v, want alpha-only 64", got)
	}
	if got := alpha.RGBAAt(3, 4); got != (color.RGBA{A: 192}) {
		t.Fatalf("second alpha pixel = %#v, want alpha-only 192", got)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("reserved pixels = %d, want 4", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceRejectsUnavailableCapture(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: false, surface: image.NewRGBA(image.Rect(0, 0, 1, 1))}
	if _, _, err := makeBackgroundAlphaSurface(budget, image.Rect(0, 0, 1, 1), frame); err == nil {
		t.Fatal("unavailable background capture unexpectedly produced alpha surface")
	}
}
func TestSeedCurrentBackgroundScopeCopiesDestinationAtEntry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: enableBackgroundAccumulate}}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed new background scope: %v", err)
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("seeded backdrop pixel = %#v, want pre-existing opaque red", got)
	}
	if budget.usedPixels != 2 {
		t.Fatalf("seed reservation = %d, want 2", budget.usedPixels)
	}
}

func TestSeedNestedBackgroundScopeStartsFromAncestorAndOverlaysCurrentLayer(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	ancestorSurface := image.NewRGBA(bounds)
	ancestorSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, surface: ancestorSurface}
	inner := &backgroundContext{parent: ancestor, mode: enableBackgroundNew, available: true}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	budget := &temporarySurfaceBudget{background: inner}
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed nested background scope: %v", err)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("inherited backdrop pixel = %#v, want ancestor red", got)
	}
	if got := inner.surface.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("nested layer pixel = %#v, want overlaid blue", got)
	}
	if got := ancestor.surface.RGBAAt(1, 0); got != (color.RGBA{}) {
		t.Fatalf("nested scope mutated ancestor backdrop: %#v", got)
	}
}

func TestSeedBackgroundScopeUsesOuterSeedForOffscreenGroupLayer(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	outer := image.NewRGBA(bounds)
	outer.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	budget := &temporarySurfaceBudget{backgroundSeed: outer, background: &backgroundContext{mode: enableBackgroundNew, available: true}}
	if err := budget.seedCurrentBackgroundScope(layer); err != nil {
		t.Fatalf("seed offscreen group background: %v", err)
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("outer destination pixel = %#v, want green", got)
	}
	if got := budget.background.surface.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("offscreen sibling pixel = %#v, want blue", got)
	}
}
func TestBackgroundImageIncludesPixelsPaintedBeforeNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<g enable-background="new"><rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/></g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter with pre-scope backdrop: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pre-scope backdrop blend = %#v, want opaque black", got)
	}
}

func TestNestedNewScopeBackgroundImageIncludesAncestorBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<g enable-background="new"><rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/></g>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested new scope filter: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("nested backdrop blend = %#v, want opaque black", got)
	}
}