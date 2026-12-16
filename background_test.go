package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// Consolidated from background_region_vertical_pixel_center_boundary_test.go
func TestBackgroundRegionUsesHalfOpenVerticalPixelCenterBoundaries(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x: 0,
			y: 0.5,
			width: 2,
			height: 2,
		},
	}
	if err := configureBackgroundRegion(frame, identity(), image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("configure fractional background region: %v", err)
	}

	// Pixel centers at y=0.5 and y=1.5 are inside [0.5, 2.5).
	// The center at y=2.5 lies exactly on the exclusive bottom edge.
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 1, want: true},
		{x: 0, y: 2, want: false},
		{x: 1, y: 3, want: false},
		{x: 2, y: 0, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_region_pixel_center_boundary_test.go
func TestBackgroundRegionUsesHalfOpenPixelCenterBoundaries(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0.5, y: 0, width: 2, height: 1},
	}
	if err := configureBackgroundRegion(frame, identity(), image.Rect(0, 0, 4, 2)); err != nil {
		t.Fatalf("configure fractional background region: %v", err)
	}

	// Pixel centers are (0.5,0.5), (1.5,0.5), (2.5,0.5), and
	// (3.5,0.5). The first is exactly on the inclusive left edge; the
	// third is exactly on the exclusive right edge.
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 0, want: true},
		{x: 2, y: 0, want: false},
		{x: 3, y: 0, want: false},
		{x: 0, y: 1, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_feMerge_named_result_empty_region_redefinition_test.go
func TestFeMergeNamedResultRedefinitionReplacesPriorNonEmptyRegionWithEmptyRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="shared"/>
			<feFlood flood-color="blue" x="1" y="0" width="0" height="1" result="shared"/>
			<feMerge><feMergeNode in="shared"/></feMerge>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render empty redefined named result: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got := dst.RGBAAt(x, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel %d = %#v, want transparent after empty named-result replacement", x, got)
		}
	}
}

// Consolidated from background_alpha_composite_source_alpha_product_test.go
func TestBackgroundAlphaCompositeInMultipliesSourceAndBackdropAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
		<defs>
			<filter id="multiply-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="1" fill="red" opacity="0.5"/>
			<rect width="2" height="1" fill="blue" opacity="0.5"
				filter="url(#multiply-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha source/backdrop alpha multiplication: %v", err)
	}

	for x := 0; x < 2; x++ {
		got := dst.RGBAAt(x, 0)
		if got.A < 62 || got.A > 66 {
			t.Errorf("pixel (%d,0) alpha = %d, want approximately 64 from 0.5 source alpha × 0.5 backdrop alpha", x, got.A)
		}
		if got.B <= got.R {
			t.Errorf("pixel (%d,0) = %#v, want blue filtered source contribution", x, got)
		}
	}
}

// Consolidated from background_composed_rotation_shear_region_test.go
func TestBackgroundRegionUsesComposedRotationAndShearMapping(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
	}
	// This affine matrix represents a rotation composed with a shear and
	// translation. The transformed region is a parallelogram, not its bounds.
	composed := matrix{a: 0, b: 1, c: -1, d: 1, e: 4, f: 0}
	if err := configureBackgroundRegion(frame, composed, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure composed rotation/shear region: %v", err)
	}
	if !backgroundPixelInRegion(frame, 3, 1) {
		t.Fatal("composed transform rejected a pixel whose center maps inside the user-space region")
	}
	if backgroundPixelInRegion(frame, 2, 0) {
		t.Fatal("composed transform accepted a pixel outside the transformed parallelogram")
	}
	if backgroundPixelInRegion(frame, 3, 3) {
		t.Fatal("composed transform accepted a pixel inside the bounding box but outside the region")
	}
}

// Consolidated from background_alpha_transparency_levels_test.go
func TestMakeBackgroundAlphaSurfacePreservesTransparentAndOpaqueCoverage(t *testing.T) {
	bounds := image.Rect(3, 4, 6, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(3, 4, color.RGBA{R: 90, G: 40, B: 20, A: 0})
	backdrop.SetRGBA(4, 4, color.RGBA{R: 80, G: 30, B: 10, A: 96})
	backdrop.SetRGBA(5, 4, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}
	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, frame)
	if err != nil {
		t.Fatalf("make BackgroundAlpha surface: %v", err)
	}
	defer release()

	want := []color.RGBA{{}, {A: 96}, {A: 255}}
	for i, x := range []int{3, 4, 5} {
		if got := alpha.RGBAAt(x, 4); got != want[i] {
			t.Errorf("BackgroundAlpha pixel (%d,4) = %#v, want alpha-only %#v", x, 4, want[i])
		}
	}
	if got, wantPixels := budget.usedPixels, int64(3); got != wantPixels {
		t.Fatalf("reserved pixels = %d, want %d", got, wantPixels)
	}
}

// Consolidated from background_feMerge_named_result_redefinition_region_test.go
func TestFeMergeUsesLatestNamedResultAndItsSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="shared"/>
			<feFlood flood-color="blue" x="1" y="0" width="1" height="1" result="shared"/>
			<feMerge><feMergeNode in="shared"/></feMerge>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated named filter result: %v", err)
	}

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel from shadowed named result = %#v, want transparent", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel from latest named result = %#v, want opaque blue", got)
	}
}

// Consolidated from background_composed_affine_nested_svg_alpha_integration_test.go
func TestComposedAffineNestedSVGRegionScopesBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="mask"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 1 5 0)" overflow="visible"
		enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="8" height="8" fill="lime" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="red" filter="url(#mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed affine nested SVG BackgroundAlpha fixture: %v", err)
	}

	if got := dst.RGBAAt(4, 1).A; got != 192 {
		t.Fatalf("alpha inside composed transformed region = %d, want 192", got)
	}
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("alpha outside composed transformed region (%d,%d) = %d, want 0", point[0], point[1], got)
		}
	}
}
