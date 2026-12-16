package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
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

func TestFilterBackgroundImageOutsideNewScopeIsTransparent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage without a new scope: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("unavailable BackgroundImage result = %#v, want SourceGraphic over transparent black", got)
	}
}
func TestMakeBackgroundAlphaSurfaceCopiesOnlyAlphaAndReleasesBudget(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	surface := image.NewRGBA(bounds)
	surface.SetRGBA(2, 3, color.RGBA{R: 200, G: 10, B: 20, A: 64})
	surface.SetRGBA(3, 4, color.RGBA{R: 30, G: 40, B: 50, A: 192})
	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, surface)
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

func TestMakeBackgroundAlphaSurfaceRejectsNilBackdrop(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	if _, _, err := makeBackgroundAlphaSurface(budget, image.Rect(0, 0, 1, 1), nil); err == nil {
		t.Fatal("nil backdrop unexpectedly produced an alpha surface")
	}
}
func TestSeedOutermostBackgroundScopeStartsTransparent(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: enableBackgroundAccumulate}}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed new background scope: %v", err)
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("outermost new backdrop pixel = %#v, want transparent black", got)
	}
	if budget.usedPixels != 2 {
		t.Fatalf("seed reservation = %d, want 2", budget.usedPixels)
	}
	if budget.background.generation != 1 {
		t.Fatalf("seeded Background generation = %d, want 1", budget.background.generation)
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

func TestSeedOutermostBackgroundScopeIgnoresOffscreenCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: enableBackgroundNew, available: true}}
	if err := budget.seedCurrentBackgroundScope(layer); err != nil {
		t.Fatalf("seed offscreen group background: %v", err)
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pre-scope destination pixel = %#v, want transparent black", got)
	}
	if got := budget.background.surface.RGBAAt(1, 0); got != (color.RGBA{}) {
		t.Fatalf("current layer pixel at scope entry = %#v, want transparent black", got)
	}
}
func TestBackgroundImageExcludesPixelsPaintedBeforeNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<g enable-background="new"><rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/></g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter with pre-scope backdrop: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pre-scope backdrop blend = %#v, want source blue over transparent new buffer", got)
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

func TestConfigureBackgroundRegionMapsAndClipsUserSpaceRegion(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 1, y: 1, width: 2, height: 2},
	}
	bounds := image.Rect(0, 0, 5, 5)
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 4, f: 0}
	if err := configureBackgroundRegion(frame, transform, bounds); err != nil {
		t.Fatalf("configure rotated region: %v", err)
	}
	if got, want := frame.regionDeviceBounds, image.Rect(1, 1, 3, 3); got != want {
		t.Fatalf("device region = %v, want %v", got, want)
	}
	if !backgroundPixelInRegion(frame, 1, 1) || !backgroundPixelInRegion(frame, 2, 2) {
		t.Fatal("rotated region rejected pixels whose centers map inside user-space region")
	}
	if backgroundPixelInRegion(frame, 0, 1) || backgroundPixelInRegion(frame, 3, 2) {
		t.Fatal("rotated region accepted pixels outside transformed region")
	}
}

func TestBackgroundRegionUsesInverseMappingForShear(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
	}
	if err := configureBackgroundRegion(frame, matrix{a: 1, b: 0, c: 1, d: 1}, image.Rect(0, 0, 5, 4)); err != nil {
		t.Fatalf("configure sheared region: %v", err)
	}
	if !backgroundPixelInRegion(frame, 1, 1) {
		t.Fatal("sheared region rejected an interior pixel")
	}
	if backgroundPixelInRegion(frame, 3, 0) {
		t.Fatal("sheared region accepted a pixel inside its bounding box but outside its parallelogram")
	}
}

func TestConfigureBackgroundRegionRejectsDerivedOverflow(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: math.MaxFloat64 / 2, y: 0, width: math.MaxFloat64 / 2, height: 1},
	}
	if err := configureBackgroundRegion(frame, matrix{a: 2, d: 1}, image.Rect(0, 0, 4, 4)); err == nil {
		t.Fatal("overflowing transformed region unexpectedly succeeded")
	}
	frame.region = enableBackgroundRegion{x: math.MaxFloat64, y: 0, width: math.MaxFloat64, height: 1}
	if err := configureBackgroundRegion(frame, identity(), image.Rect(0, 0, 4, 4)); err == nil {
		t.Fatal("overflowing region max coordinate unexpectedly succeeded")
	}
}

func TestBackgroundFilterCapturesOnlyExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new 1 1 2 2">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render region-limited BackgroundImage: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("inside-region blend = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("outside-region blend = %#v, want source blue over transparent backdrop", got)
	}
}

func TestBackgroundFilterRegionUsesElementTransform(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g transform="matrix(2 0 0 2 2 0)" enable-background="new 1 1 1 1">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed BackgroundImage region: %v", err)
	}
	if got := dst.RGBAAt(4, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("transformed-region pixel = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("outside transformed region = %#v, want source blue", got)
	}
}


func TestBackgroundAlphaIsTransparentOutsideExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<g enable-background="new 1 1 2 2">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render region-limited BackgroundAlpha: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("inside-region alpha composite = %#v, want opaque blue", got)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("outside-region alpha composite = %#v, want unchanged red backdrop", got)
	}
}


func TestBackgroundRegionUsesNestedSVGViewBoxMapping(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<rect x="0" y="0" width="8" height="8" fill="red"/>
	<svg x="1" y="1" width="6" height="6" viewBox="0 0 3 3" enable-background="new 1 1 1 1">
	<rect x="0" y="0" width="3" height="3" fill="red"/>
	<rect x="0" y="0" width="3" height="3" fill="blue" filter="url(#f)"/>
	</svg></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG region: %v", err)
	}
	if got := dst.RGBAAt(3, 3); got != (color.RGBA{A: 255}) {
		t.Fatalf("nested viewBox region pixel = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(2, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("outside nested viewBox region = %#v, want source blue", got)
	}
}


func TestConfigureBackgroundRegionClipsToDestinationBounds(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: -1, y: -1, width: 2, height: 2},
	}
	bounds := image.Rect(0, 0, 2, 2)
	if err := configureBackgroundRegion(frame, identity(), bounds); err != nil {
		t.Fatalf("configure partially visible region: %v", err)
	}
	if got, want := frame.regionDeviceBounds, image.Rect(0, 0, 1, 1); got != want {
		t.Fatalf("clipped device bounds = %v, want %v", got, want)
	}
	if !backgroundPixelInRegion(frame, 0, 0) || backgroundPixelInRegion(frame, 1, 1) {
		t.Fatal("destination clipping did not preserve the exact region boundary")
	}
}

func TestConfigureBackgroundRegionTreatsSingularTransformAsEmpty(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
	}
	if err := configureBackgroundRegion(frame, matrix{a: 0, d: 1}, image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("configure singular region transform: %v", err)
	}
	if !frame.regionEmpty || backgroundPixelInRegion(frame, 0, 0) {
		t.Fatal("singular transformed region should expose no backdrop pixels")
	}
}


func TestNestedAccumulateGroupPublishesSiblingsInPainterOrder(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
	<defs><filter id="f"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new 1 1 2 2">
	<g enable-background="accumulate">
	<rect x="0" y="0" width="4" height="4" fill="red"/>
	<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#f)"/>
	</g>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested accumulate siblings: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("later sibling did not see earlier backdrop: %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("outside outer background region = %#v, want source blue", got)
	}
}


func TestFilterBackgroundAlphaOutsideNewScopeIsTransparent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha without a new scope: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("unavailable BackgroundAlpha result = %#v, want transparent black", got)
	}
}


func TestNewContainerOwnOpacityDoesNotAffectItsBackgroundBuffer(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<g enable-background="new" opacity="0.5">
	<rect x="0" y="0" width="2" height="2" fill="red"/>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render new container with opacity: %v", err)
	}
	if got := dst.RGBAAt(0, 0).A; got != 128 {
		t.Fatalf("result alpha = %d, want 128; the new container's own opacity must not be applied to BackgroundAlpha", got)
	}
}

func TestChildGroupOpacityIsIncludedInAncestorBackgroundBuffer(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<g enable-background="new">
	<g opacity="0.5"><rect x="0" y="0" width="2" height="2" fill="red"/></g>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render child group opacity in background buffer: %v", err)
	}
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("result alpha = %d, want 192 after a half-alpha prior sibling masks the blue source", got)
	}
}


func TestFilterChainCanReadBackgroundAlphaThenBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="backdrop-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="backdrop-masked"/>
			<feBlend in="backdrop-masked" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-chain)"/>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render chained BackgroundAlpha/BackgroundImage filter: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 192}) {
		t.Fatalf("chained backdrop filter pixel = %#v, want opaque-black RGB with alpha 192", got)
	}
}


func TestNestedNewScopeBackgroundAlphaIncludesAncestorBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="ancestor-alpha"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#ancestor-alpha)"/>
		</g>
	</g></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha filter: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 85, G: 0, B: 170, A: 192}) {
		t.Fatalf("nested ancestor-alpha composite = %#v, want red/blue blend with alpha 192", got)
	}
}


func TestFailedFilterValidationRestoresFilterReferenceStack(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		children: []*svgNode{{
			name: "feBlend",
			attrs: map[string]string{"in2": "SourceGraphic", "mode": "unsupported"},
		}},
	}
	ids := map[string]*svgNode{"broken": filter}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	node := &svgNode{name: "rect", attrs: map[string]string{}}

	for attempt := 0; attempt < 2; attempt++ {
		err := applySVGFilter(dst, node, svgStyle{}, identity(), nil, nil, ids, nil, nil, budget, "broken")
		if err == nil || !strings.Contains(err.Error(), "unsupported SVG feBlend mode") {
			t.Fatalf("attempt %d error = %v, want unsupported feBlend mode validation error", attempt+1, err)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("attempt %d left filter reference stack populated: %#v", attempt+1, budget.filterStack)
		}
	}
}


func TestBackgroundScopeReleaseIsIdempotentAndRestoresParent(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	parent := &backgroundContext{mode: enableBackgroundNew, available: true}
	budget := &temporarySurfaceBudget{background: parent}

	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	child := budget.background
	if child == nil || child.parent != parent {
		t.Fatalf("pushed background scope = %#v, want child of parent scope", child)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate child backdrop: %v", err)
	}
	if child.surface == nil || child.release == nil {
		t.Fatal("child backdrop surface was not allocated")
	}
	if got, want := budget.usedPixels, int64(bounds.Dx()*bounds.Dy()); got != want {
		t.Fatalf("temporary pixels while child scope is active = %d, want %d", got, want)
	}

	restore()
	if budget.background != parent {
		t.Fatalf("background after restore = %p, want parent %p", budget.background, parent)
	}
	if child.surface != nil || child.release != nil {
		t.Fatalf("child surface retained after restore: surface=%p release=%v", child.surface, child.release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after restore = %d, want 0", budget.usedPixels)
	}

	restore()
	if budget.background != parent || budget.usedPixels != 0 {
		t.Fatalf("second restore changed state: background=%p usedPixels=%d", budget.background, budget.usedPixels)
	}
}


func TestBackgroundAlphaSnapshotDoesNotTrackLaterBackdropMutation(t *testing.T) {
	bounds := image.Rect(3, 4, 5, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(3, 4, color.RGBA{R: 220, G: 80, B: 40, A: 96})
	backdrop.SetRGBA(4, 4, color.RGBA{B: 200, A: 192})
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	budget := &temporarySurfaceBudget{}
	snapshot, release, err := makeBackgroundAlphaSurface(budget, bounds, surface)
	if err != nil {
		t.Fatalf("materialize BackgroundAlpha snapshot: %v", err)
	}
	defer release()

	backdrop.SetRGBA(3, 4, color.RGBA{G: 255, A: 224})
	backdrop.SetRGBA(4, 4, color.RGBA{})
	if got, want := snapshot.RGBAAt(3, 4), (color.RGBA{A: 96}); got != want {
		t.Errorf("first cached alpha pixel changed with backdrop mutation: got=%#v want=%#v", got, want)
	}
	if got, want := snapshot.RGBAAt(4, 4), (color.RGBA{A: 192}); got != want {
		t.Errorf("second cached alpha pixel changed with backdrop mutation: got=%#v want=%#v", got, want)
	}
	if got, want := budget.usedPixels, 2; got != want {
		t.Fatalf("snapshot reservation after source mutation = %d, want %d", got, want)
	}
}


func TestFilterDisplacementMapConsumesBackgroundAlphaAsAlphaChannel(t *testing.T) {
	render := func(t *testing.T, mapInput string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
			<defs>
				<filter id="backdrop-displacement">
					<feDisplacementMap in="SourceGraphic" in2="` + mapInput + `"
						scale="2" xChannelSelector="A" yChannelSelector="G"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="3" fill="red" opacity="0.5"/>
				<rect x="2" y="0" width="2" height="3" fill="red"/>
				<rect x="0" y="0" width="6" height="3" fill="blue"
					filter="url(#backdrop-displacement)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 6, 3))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render displacement map with %s: %v", mapInput, err)
		}
		return dst
	}

	backgroundAlpha := render(t, "BackgroundAlpha")
	sourceAlpha := render(t, "SourceAlpha")
	if bytes.Equal(backgroundAlpha.Pix, sourceAlpha.Pix) {
		t.Fatal("BackgroundAlpha displacement map produced the same pixels as SourceAlpha control; backdrop alpha did not affect displacement")
	}
	changed := 0
	for i := 0; i < len(backgroundAlpha.Pix); i += 4 {
		if !bytes.Equal(backgroundAlpha.Pix[i:i+4], sourceAlpha.Pix[i:i+4]) {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("no output pixel changed when displacement map input switched to BackgroundAlpha")
	}
}


func TestFilterDisplacementMapConsumesBackgroundImageColorChannels(t *testing.T) {
	render := func(t *testing.T, mapInput string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
			<defs>
				<filter id="backdrop-displacement">
					<feDisplacementMap in="SourceGraphic" in2="` + mapInput + `"
						scale="2" xChannelSelector="R" yChannelSelector="G"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="3" fill="red"/>
				<rect x="2" y="0" width="2" height="3" fill="lime"/>
				<rect x="0" y="0" width="6" height="3" fill="blue"
					filter="url(#backdrop-displacement)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 6, 3))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render displacement map with %s: %v", mapInput, err)
		}
		return dst
	}

	backgroundImage := render(t, "BackgroundImage")
	sourceGraphic := render(t, "SourceGraphic")
	if bytes.Equal(backgroundImage.Pix, sourceGraphic.Pix) {
		t.Fatal("BackgroundImage displacement map produced the same pixels as SourceGraphic control; backdrop color channels did not affect displacement")
	}
	changed := 0
	for i := 0; i < len(backgroundImage.Pix); i += 4 {
		if !bytes.Equal(backgroundImage.Pix[i:i+4], sourceGraphic.Pix[i:i+4]) {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("no output pixel changed when displacement map input switched to BackgroundImage")
	}
}


func TestFilterDisplacementMapDefaultsPrimaryInputWithBackgroundImageMap(t *testing.T) {
	render := func(t *testing.T, primaryInput string) *image.RGBA {
		t.Helper()
		inputAttribute := ""
		if primaryInput != "" {
			inputAttribute = `in="` + primaryInput + `" `
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
			<defs><filter id="backdrop-displacement">
				<feDisplacementMap ` + inputAttribute + `in2="BackgroundImage"
					scale="2" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="3" fill="red"/>
				<rect x="2" y="0" width="2" height="3" fill="lime"/>
				<rect x="0" y="0" width="6" height="3" fill="blue"
					filter="url(#backdrop-displacement)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 6, 3))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render displacement map with primary input %q: %v", primaryInput, err)
		}
		return dst
	}

	implicitSourceGraphic := render(t, "")
	explicitSourceGraphic := render(t, "SourceGraphic")
	if !bytes.Equal(implicitSourceGraphic.Pix, explicitSourceGraphic.Pix) {
		t.Fatal("omitted feDisplacementMap in did not default to SourceGraphic when in2 is BackgroundImage")
	}
}


func TestBackgroundImageNamedResultPreservesPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="named-image">
			<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in"
				x="1" y="1" width="2" height="2" result="backdrop-image"/>
			<feComposite in="backdrop-image" in2="SourceGraphic" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="blue" filter="url(#named-image)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage named-result subregion fixture: %v", err)
	}

	if got, want := dst.RGBAAt(1, 1), (color.RGBA{R: 255, A: 192}); got != want {
		t.Fatalf("pixel inside BackgroundImage named-result subregion = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside BackgroundImage named-result subregion (%d,%d) = %#v, want unchanged backdrop %#v", point[0], point[1], got, want)
		}
	}
}


func TestBackgroundImageAndAlphaInputsComposeWithinPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="dual-backdrop">
			<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="in"
				x="1" y="1" width="2" height="2"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="blue" filter="url(#dual-backdrop)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundImage/BackgroundAlpha primitive subregion: %v", err)
	}

	if got, want := dst.RGBAAt(1, 1), (color.RGBA{R: 255, A: 160}); got != want {
		t.Fatalf("pixel inside dual-input primitive subregion = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside dual-input primitive subregion (%d,%d) = %#v, want unchanged backdrop %#v", point[0], point[1], got, want)
		}
	}
}

func TestActiveBackgroundFrameDoesNotSkipUnavailableNearestNewScope(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	inner := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: inner}

	if got := nearestBackgroundNewFrame(budget); got != inner {
		t.Fatalf("nearest new frame = %p, want unavailable inner frame %p", got, inner)
	}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("active background frame = %p, want nil rather than falling through to available ancestor %p", got, outer)
	}
}

func TestActiveBackgroundFrameDoesNotFallBackPastUnavailableMiddleNewScope(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	middle := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	innerAccumulate := &backgroundContext{parent: middle, mode: enableBackgroundAccumulate, available: true}
	budget := &temporarySurfaceBudget{background: innerAccumulate}

	if got := nearestBackgroundNewFrame(budget); got != middle {
		t.Fatalf("nearest new frame = %p, want unavailable middle frame %p", got, middle)
	}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("active background frame = %p, want nil rather than falling through to outer frame %p", got, outer)
	}
}

func TestActiveBackgroundFrameUsesSameScopeForImageAndAlphaInputs(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	inner := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: inner}

	// Both SVG background filter inputs are resolved through activeBackgroundFrame.
	// Keeping the resolver result nil ensures neither input can bypass the
	// unavailable nearest new scope and read a more distant ancestor.
	for _, input := range []string{"BackgroundImage", "BackgroundAlpha"} {
		if got := activeBackgroundFrame(budget); got != nil {
			t.Errorf("%s resolved to frame %p, want unavailable", input, got)
		}
	}
}

func TestFilterBackgroundAlphaOutsideNewScopeIsTransparent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs><filter id="f"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter></defs>
	<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#f)"/>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha without a new scope: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) with unavailable BackgroundAlpha = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestUnavailableNestedNewScopeBlendDoesNotReadAncestorBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs><filter id="screen-backdrop">
		<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen"/>
	</filter></defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="blue" filter="url(#screen-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render blend with unavailable nested BackgroundImage: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want blue %#v; unavailable BackgroundImage must not expose outer red", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeDisplacementMapDoesNotReadAncestorBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
	<defs><filter id="displace-backdrop">
		<feDisplacementMap in="BackgroundImage" in2="SourceGraphic" scale="0"/>
		<feColorMatrix type="matrix" values="
			0 0 0 0 0
			0 0 0 0 0
			1 0 0 0 0
			0 0 0 1 0"/>
	</filter></defs>
	<g enable-background="new">
		<rect width="3" height="3" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="3" height="3" fill="blue" filter="url(#displace-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render displacement map with unavailable nested BackgroundImage: %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if got, want := dst.RGBAAt(x, y), (color.RGBA{R: 255, A: 255}); got != want {
				t.Errorf("pixel (%d,%d) = %#v, want untouched outer red %#v; unavailable BackgroundImage must not expose ancestor backdrop", x, y, want)
			}
		}
	}
}

func TestUnavailableNestedNewScopeDisplacementMapDoesNotReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
	<defs><filter id="displace-alpha-backdrop">
		<feDisplacementMap in="BackgroundAlpha" in2="SourceGraphic" scale="0"/>
		<feColorMatrix type="matrix" values="
			0 0 0 0 0
			0 0 0 0 0
			0 0 0 1 0
			0 0 0 1 0"/>
	</filter></defs>
	<g enable-background="new">
		<rect width="3" height="3" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="3" height="3" fill="blue" filter="url(#displace-alpha-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render displacement map with unavailable nested BackgroundAlpha: %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if got, want := dst.RGBAAt(x, y), (color.RGBA{R: 255, A: 255}); got != want {
				t.Errorf("pixel (%d,%d) = %#v, want untouched outer red %#v; unavailable BackgroundAlpha must not expose ancestor backdrop", x, y, want)
			}
		}
	}
}

func TestUnavailableNestedNewScopeBlendDoesNotReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs><filter id="multiply-alpha-backdrop">
		<feBlend in="SourceGraphic" in2="BackgroundAlpha" mode="multiply"/>
	</filter></defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="blue" filter="url(#multiply-alpha-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render blend with unavailable nested BackgroundAlpha: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want blue %#v; unavailable BackgroundAlpha must not expose opaque ancestor alpha", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeCompositeDoesNotReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs><filter id="composite-alpha-backdrop">
		<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
	</filter></defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="blue" filter="url(#composite-alpha-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composite with unavailable nested BackgroundAlpha: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want untouched outer red %#v; unavailable BackgroundAlpha must not expose ancestor alpha", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs><filter id="merge-alpha-backdrop">
		<feMerge>
			<feMergeNode in="SourceGraphic"/>
			<feMergeNode in="BackgroundAlpha"/>
		</feMerge>
	</filter></defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="blue" filter="url(#merge-alpha-backdrop)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render merge with unavailable nested BackgroundAlpha: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want blue %#v; unavailable BackgroundAlpha must not expose opaque ancestor alpha", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeMergeDoesNotReadAncestorBackgroundImageOrAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs><filter id="merge-all-backdrop-inputs">
		<feMerge>
			<feMergeNode in="SourceGraphic"/>
			<feMergeNode in="BackgroundImage"/>
			<feMergeNode in="BackgroundAlpha"/>
		</feMerge>
	</filter></defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<g enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="blue" filter="url(#merge-all-backdrop-inputs)"/>
		</g>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render merge with unavailable nested backdrop inputs: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want blue %#v; unavailable BackgroundImage and BackgroundAlpha must not expose ancestor backdrop", x, got, want)
		}
	}
}

func TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="nested-alpha-read">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="caller-image">
			<feImage href="#nested-target" x="0" y="0" width="2" height="1"/>
		</filter>
		<g id="nested-target" enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="lime" filter="url(#nested-alpha-read)"/>
		</g>
	</defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<rect width="2" height="1" fill="blue" filter="url(#caller-image)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feImage target with unavailable nested BackgroundAlpha scope: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want caller red %#v; nested feImage target must not borrow caller BackgroundAlpha", x, got, want)
		}
	}
}

func TestNestedFeImageUnavailableNewScopeDoesNotReadCallerBackgroundImageOrAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="nested-both-backdrop-reads">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-masked"/>
			<feComposite in="image-masked" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="caller-image">
			<feImage href="#nested-target" x="0" y="0" width="2" height="1"/>
		</filter>
		<g id="nested-target" enable-background="new 0 0 0 1">
			<rect width="2" height="1" fill="lime" filter="url(#nested-both-backdrop-reads)"/>
		</g>
	</defs>
	<g enable-background="new">
		<rect width="2" height="1" fill="red"/>
		<rect width="2" height="1" fill="blue" filter="url(#caller-image)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feImage target with unavailable nested BackgroundImage and BackgroundAlpha: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want caller red %#v; nested feImage target must not borrow either caller backdrop input", x, got, want)
		}
	}
}

func TestNestedFeImageFollowupPrimitivesKeepCallerBackdropSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="nested-target-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="caller-filter">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
			<feComposite in="nested-image" in2="BackgroundImage" operator="in" result="image-masked"/>
			<feComposite in="image-masked" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" width="2" height="2" fill="lime" filter="url(#nested-target-mask)"/>
	</defs>
	<g enable-background="new">
		<rect width="2" height="2" fill="red" opacity="0.5"/>
		<rect width="2" height="2" fill="blue" filter="url(#caller-filter)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render caller filter primitives after nested feImage: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			// The nested target's filter yields a half-alpha image. The two
			// caller-side composites then consume the original half-alpha
			// BackgroundImage and BackgroundAlpha snapshots, leaving a
			// quarter-alpha filter result over the original half-alpha red
			// sibling (approximately 144 final alpha).
			if got := dst.RGBAAt(x, y).A; got < 143 || got > 145 {
				t.Errorf("pixel (%d,%d) alpha after caller follow-up primitives = %d, want approximately 144; nested feImage must not replace the caller backdrop snapshot", x, y, got)
			}
		}
	}
}


func TestContainerBackgroundFilterTraversalHonorsUseHrefPresencePrecedence(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feBlend", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage"}}}}
	target := &svgNode{name: "g", children: []*svgNode{{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}}}}
	ids := map[string]*svgNode{"target": target, "backdrop-filter": filter}
	root := &svgNode{name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": "", "xlink:href": "#target"}}}}
	if containerHasDescendantBackgroundFilter(root, ids) {
		t.Fatal("present empty href must suppress xlink:href fallback during background dependency traversal")
	}
	root.children[0].attrs = map[string]string{"xlink:href": "#target"}
	if !containerHasDescendantBackgroundFilter(root, ids) {
		t.Fatal("xlink:href must be used when the SVG 2 href attribute is absent")
	}
}
