package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
// Consolidated from background_test.go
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
		// The filter result has alpha 0.25 (128 source alpha × 0.5
		// backdrop alpha). It is then composited over the existing 0.5-alpha
		// red backdrop, so the final pixel alpha is 0.625 (160), not 64.
		if got.A < 158 || got.A > 162 {
			t.Errorf("pixel (%d,0) alpha = %d, want approximately 160 after compositing filtered alpha 64 over backdrop alpha 128", x, got.A)
		}
		if got.B < 62 || got.B > 66 || got.R < 94 || got.R > 98 {
			t.Errorf("pixel (%d,0) = %#v, want red backdrop 96 and blue filtered contribution 64", x, got)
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

	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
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
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="8 8"`},
		{name: "anisotropic-fractional-filterRes", filterRes: ` filterRes="13 11"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GO_SVG_BACKGROUND_TRACE", "1")
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<filter id="mask"` + tc.filterRes + `><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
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

			if got, want := dst.RGBAAt(4, 1), (color.RGBA{R: 128, G: 64, A: 192}); got != want {
				t.Fatalf("pixel inside composed transformed region = %#v, want premultiplied red-over-green %#v", got, want)
			}
			// The first half-opacity green rectangle is still painted outside
			// the enable-background capture region because overflow is visible.
			// Only the filtered red contribution must be absent there.
			for _, point := range [][2]int{{2, 3}, {4, 3}} {
				if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{G: 128, A: 128}); got != want {
					t.Errorf("pixel outside composed transformed BackgroundAlpha region (%d,%d) = %#v, want unchanged half-alpha green %#v", point[0], point[1], got, want)
				}
			}
		})
	}
}

// Consolidated from background_alpha_filter_graph_test.go
func TestFilterReusesBackgroundAlphaAcrossPrimitiveGraph(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="twice">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="first-mask"/>
			<feComposite in="first-mask" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#twice)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter with repeated BackgroundAlpha input: %v", err)
	}
	// The two in-graph composites each apply the same half-alpha backdrop.
	// The resulting quarter-alpha blue contribution is then composited over
	// the half-alpha red sibling (approximately 160 total alpha).
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("repeated BackgroundAlpha composite alpha = %d, want approximately 160", got)
	}
}

// Consolidated from background_region_transformed_pixel_center_boundary_test.go
func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0.25,
			y:      0.25,
			width:  1,
			height: 1,
		},
	}

	// The user-space region [0.25, 1.25) on each axis maps to
	// [1.5, 3.5) in device space. Pixel centers at 1.5 and 2.5
	// are included; the center at 3.5 is on the exclusive edge.
	transform := matrix{a: 2, d: 2, e: 1, f: 1}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure transformed fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 1, y: 1, want: true},
		{x: 2, y: 2, want: true},
		{x: 3, y: 2, want: false},
		{x: 2, y: 3, want: false},
		{x: 0, y: 1, want: false},
		{x: 1, y: 0, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_region_offset_surface_test.go
func TestBackgroundRegionUsesOffsetDestinationPixelCenters(t *testing.T) {
	bounds := image.Rect(7, 11, 11, 14)
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 7.5, y: 11.5, width: 2, height: 1.5},
	}
	if err := configureBackgroundRegion(frame, identity(), bounds); err != nil {
		t.Fatalf("configure offset background region: %v", err)
	}

	// The destination has a non-zero image origin. Region membership is
	// evaluated at absolute device-space pixel centers, not coordinates
	// relative to (0,0): [7.5,9.5) x [11.5,13).
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 7, y: 11, want: true},  // inclusive left/top corner
		{x: 8, y: 11, want: true},  // interior
		{x: 8, y: 12, want: true},  // interior below the top edge
		{x: 9, y: 12, want: false}, // exclusive right edge
		{x: 7, y: 13, want: false}, // outside destination region
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_feMerge_unavailable_subregion_named_result_redefinition_test.go
func TestFeMergeUnavailableBackdropSubregionRedefinesPriorNamedResult(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="shared"/>
			<feMerge x="1" y="0" width="1" height="1" result="shared">
				<feMergeNode in="BackgroundImage"/>
				<feMergeNode in="BackgroundAlpha"/>
			</feMerge>
			<feMerge><feMergeNode in="shared"/></feMerge>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable backdrop feMerge subregion named-result replacement: %v", err)
	}
	for x := 0; x < 2; x++ {
		if got := dst.RGBAAt(x, 0); got != (color.RGBA{}) {
			t.Errorf("pixel %d = %#v, want transparent; subregion merge must replace prior named result and unavailable backdrop inputs must be transparent", x, got)
		}
	}
}

// Consolidated from background_alpha_sibling_snapshot_progression_test.go
func TestBackgroundAlphaSiblingSnapshotsAdvanceAfterEachCompletedFilter(t *testing.T) {
	filters := []string{
		`<filter id="stage"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>`,
	}
	for stages, want := range []uint8{128, 192, 240, 255} {
		t.Run(fmt.Sprintf("completed_stages_%d", stages), func(t *testing.T) {
			var siblings strings.Builder
			for i := 0; i < stages; i++ {
				siblings.WriteString(`<rect width="1" height="1" fill="lime" filter="url(#stage)"/>`)
			}
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs>%s</defs><g enable-background="new">
					<rect width="1" height="1" fill="red" opacity="0.5"/>
					%s
				</g></svg>`, strings.Join(filters, ""), siblings.String())

			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render %d completed BackgroundAlpha stages: %v", stages, err)
			}
			got := int(dst.RGBAAt(0, 0).A)
			target := int(want)
			if got < target-2 || got > target+2 {
				t.Fatalf("alpha after %d completed stages = %d, want approximately %d", stages, got, want)
			}
		})
	}
}

// Consolidated from background_sequential_filtered_siblings_snapshot_test.go
func TestSequentialFilteredSiblingsObserveUpdatedBackdropSnapshots(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="mask"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#mask)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sequential filtered siblings: %v", err)
	}

	// The first filtered sibling sees alpha 128 and contributes alpha 128,
	// producing an accumulated backdrop alpha of 192. The second sibling
	// therefore receives alpha 192 as BackgroundAlpha; its alpha-192 result
	// is composited over alpha 192, yielding approximately 240.
	if got := dst.RGBAAt(0, 0).A; got < 238 || got > 242 {
		t.Fatalf("sequential filtered siblings alpha = %d, want approximately 240", got)
	}
}

// Consolidated from background_invalid_nested_new_filter_no_fallback_test.go
func TestInvalidNestedNewBackgroundAlphaDoesNotFallThroughToOuterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested BackgroundAlpha fixture: %v", err)
	}

	// The nearest new scope has a zero-width region, so its BackgroundAlpha
	// input is transparent black. It must not expose the valid outer red
	// backdrop. The filtered blue child therefore contributes no pixels.
	got := dst.RGBAAt(0, 0)
	if got.A < 126 || got.A > 130 || got.R < 126 || got.R > 130 || got.B != 0 {
		t.Fatalf("pixel after unavailable nested BackgroundAlpha = %#v, want half-alpha red only", got)
	}
}

// Consolidated from background_alpha_named_result_subregion_test.go
func TestBackgroundAlphaNamedResultPreservesPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="named-alpha">
			<feComposite in="BackgroundAlpha" in2="SourceGraphic" operator="in"
				x="1" y="1" width="2" height="2" result="backdrop-mask"/>
			<feComposite in="backdrop-mask" in2="SourceGraphic" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="blue" filter="url(#named-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha named-result subregion fixture: %v", err)
	}

	if got := dst.RGBAAt(1, 1).A; got != 192 {
		t.Fatalf("alpha inside named-result subregion = %d, want 192", got)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 128 {
			t.Errorf("alpha outside named-result subregion (%d,%d) = %d, want unchanged backdrop alpha 128", point[0], point[1], got)
		}
	}
}

// Consolidated from background_alpha_composite_transparency_integration_test.go
func TestBackgroundAlphaCompositeInAcrossTransparentPartialAndOpaqueBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="alpha-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="0" width="1" height="1" fill="red" opacity="0.5"/>
			<rect x="2" y="0" width="1" height="1" fill="green"/>
			<rect width="3" height="1" fill="blue" filter="url(#alpha-mask)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha composite-in coverage: %v", err)
	}

	tests := []struct {
		x    int
		want uint8
		desc string
	}{
		{x: 0, want: 0, desc: "transparent backdrop"},
		{x: 1, want: 192, desc: "half-alpha backdrop composited with half-alpha filtered source"},
		{x: 2, want: 255, desc: "opaque backdrop"},
	}
	for _, tt := range tests {
		if got := dst.RGBAAt(tt.x, 0).A; got != tt.want {
			t.Errorf("%s output alpha = %d, want %d (pixel %#v)", tt.desc, got, tt.want, dst.RGBAAt(tt.x, 0))
		}
	}
}

// Consolidated from background_blend_linear_rgb_inputs_test.go
func TestFeBlendBackgroundInputsHonorLinearRGBInterpolation(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend-linear-backdrop" color-interpolation-filters="` + colorSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend-linear-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feBlend with %s backdrop inputs: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	if srgb[3] == 0 || linear[3] == 0 {
		t.Fatalf("feBlend backdrop output unexpectedly transparent: sRGB=%v linearRGB=%v", srgb, linear)
	}
	if srgb == linear {
		t.Fatalf("feBlend ignored color-interpolation-filters for backdrop inputs: both outputs=%v", srgb)
	}
}

// Consolidated from background_filter_inputs_unavailable_scope_test.go
func TestBackgroundFilterInputsAreTransparentWithoutNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="backdrop-only">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<rect width="3" height="2" fill="blue" filter="url(#backdrop-only)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter without an enable-background new scope: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black when no new backdrop scope is active", x, y, got)
			}
		}
	}
}

func TestBackgroundFilterInputsDoNotFallBackToSourceGraphicWithoutNewScope(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "operator": "over",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("backdrop-only filter must not allocate SourceGraphic when no new scope is active")
	}
}

// Consolidated from background_blend_normal_transparency_integration_test.go
func TestFeBlendNormalBackdropInputsPreserveTransparentPartialAndOpaquePixels(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="backdrop-normal">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="0" width="1" height="1" fill="red" opacity="0.5"/>
			<rect x="2" y="0" width="1" height="1" fill="green"/>
			<rect width="3" height="1" fill="blue" filter="url(#backdrop-normal)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render normal feBlend with backdrop inputs: %v", err)
	}

	transparent := dst.RGBAAt(0, 0)
	if transparent.A != 0 {
		t.Fatalf("transparent backdrop output = %#v, want transparent pixel", transparent)
	}

	partial := dst.RGBAAt(1, 0)
	if partial.A == 0 || partial.R <= partial.B {
		t.Fatalf("partial backdrop output = %#v, want visible red-dominant pixel", partial)
	}

	opaque := dst.RGBAAt(2, 0)
	if opaque.A != 255 || opaque.G <= opaque.R || opaque.G <= opaque.B {
		t.Fatalf("opaque backdrop output = %#v, want opaque green-dominant pixel", opaque)
	}
}

// Consolidated from background_unavailable_nested_pattern_filter_isolation_test.go
func TestPatternFilterDoesNotReadAncestorBackdropThroughUnavailableNestedScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="pattern-backdrop-only">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
			<pattern id="pattern-with-backdrop-filter" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="lime" filter="url(#pattern-backdrop-only)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect width="3" height="1" fill="url(#pattern-with-backdrop-filter)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render Pattern filter in unavailable nested Background scope: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged ancestor red %#v; Pattern content must not bypass the unavailable nearest new scope",
				x, got, want)
		}
	}
}

// Consolidated from background_nested_alpha_region_publication_test.go
func TestNestedBackgroundAlphaPublicationRespectsExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 1 1">
				<rect x="1" width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render region-limited nested BackgroundAlpha publication: %v", err)
	}

	// The nested scope publishes its completed contribution only at x=1.
	// The outer sibling therefore reads the original ~128 backdrop at the
	// neighboring pixels and the updated ~160 backdrop inside the region.
	for x, want := range []int{192, 220, 192} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Consolidated from background_invalid_nested_new_combined_inputs_no_fallback_test.go
func TestInvalidNestedNewCombinedBackgroundInputsDoNotFallThroughToOuterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="combined-backdrop">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#combined-backdrop)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined inputs in unavailable nested new scope: %v", err)
	}

	// The nearest new scope has an empty region. Both BackgroundImage and
	// BackgroundAlpha must resolve to transparent black rather than exposing
	// the available outer red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.A < 126 || got.A > 130 || got.R < 126 || got.R > 130 || got.G != 0 || got.B != 0 {
				t.Errorf("pixel (%d,%d) with unavailable paired backdrop inputs = %#v, want half-alpha red only", x, y, got)
			}
		}
	}
}

// Consolidated from background_nested_alpha_transformed_region_publication_test.go
func TestNestedBackgroundAlphaPublicationUsesTransformedExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red" opacity="0.5"/>
			<g transform="translate(1 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested BackgroundAlpha publication: %v", err)
	}

	// The nested region is specified in its local user space and translated
	// one device pixel to the right. Its completed contribution must be
	// published to the parent only at x=1 before the outer sibling reads it.
	for x, want := range []int{192, 220, 192} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Consolidated from background_three_stage_alternating_alpha_image_filters_test.go
func TestThreeStageSiblingFiltersAlternateBackgroundAlphaAndImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="alpha-first">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="image-second">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<filter id="alpha-third">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="lime" filter="url(#alpha-first)"/>
			<rect width="2" height="2" fill="blue" filter="url(#image-second)"/>
			<rect width="2" height="2" fill="yellow" filter="url(#alpha-third)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render alternating BackgroundAlpha/BackgroundImage sibling chain: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 253 {
				t.Errorf("final alpha at (%d,%d) = %d, want >=253 after alternating BackgroundAlpha/BackgroundImage stages", x, y, got)
			}
		}
	}
}

// Consolidated from background_accumulate_group_opacity_snapshot_test.go
func TestIsolatedAccumulateGroupPublishesOpacityCompositedBackdropBeforeNextSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="accumulate" opacity="0.5">
				<rect x="0" y="0" width="2" height="2" fill="lime"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render isolated accumulate group backdrop fixture: %v", err)
	}

	// The accumulate group's opacity is applied to its completed group result
	// before it becomes part of the outer backdrop. Half-alpha green over the
	// existing half-alpha red yields ~192 alpha; the following blue sibling
	// masks against that updated snapshot and produces ~239 final alpha.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after opacity-composited accumulate group", got)
	}
}

// Consolidated from background_nested_alpha_contained_child_region_publication_test.go
func TestNestedBackgroundAlphaPublicationKeepsContainedChildRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 3 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 1 1">
				<rect x="1" width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with contained child region: %v", err)
	}

	// The child region [1,2) is wholly contained in the parent region [0,3).
	// Its contribution must update only x=1; the parent-only pixels retain
	// their seeded backdrop, and x=3 remains outside the parent's published
	// BackgroundAlpha region.
	for x, want := range []int{192, 220, 192, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Consolidated from background_nested_disabled_ancestor_seed_test.go
func TestNestedBackgroundSeedDoesNotFallBackPastUnavailableNewCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})

	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	disabledAncestor := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	inner := &backgroundContext{
		parent: disabledAncestor,
		mode: enableBackgroundNew,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: inner}
	dst := image.NewRGBA(bounds)

	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed nested background scope: %v", err)
	}
	if inner.surface == nil {
		t.Fatal("nested background surface was not initialized")
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("nested surface pixel = %#v, want transparent because the nearest ancestor new scope is unavailable", got)
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels = %d, want 1", budget.usedPixels)
	}
	if inner.release != nil {
		inner.release()
		inner.release = nil
		inner.surface = nil
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

// Consolidated from background_accumulate_child_transformed_snapshot_isolation_test.go
func TestNestedSnapshotFromAccumulateChildRetainsTransformedRegionIsolation(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			owner.surface.SetRGBA(x, y, color.RGBA{R: 20, G: 40, B: 60, A: 255})
		}
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulate := budget.background
	if accumulate == outer || accumulate.surface != outer.surface {
		t.Fatal("accumulate child must share the outer snapshot surface")
	}

	// The accumulate frame shares its ancestor's storage. Inject an invalid
	// pixel through that alias to ensure the next snapshot enforces the
	// inherited transformed region instead of trusting the shared surface.
	accumulate.surface.SetRGBA(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push snapshot from accumulate child: %v", err)
	}
	inner := budget.background
	if inner == outer || inner == accumulate || inner.regionTransform != transform ||
		inner.regionInverse != owner.regionInverse ||
		inner.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("snapshot created from accumulate child did not inherit the nearest new frame's transformed region")
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := inner.surface.RGBAAt(x, y)
			inside := x == 2 && (y == 0 || y == 1)
			if inside {
				if got != (color.RGBA{R: 20, G: 40, B: 60, A: 255}) {
					t.Errorf("inner snapshot pixel inside transformed region (%d,%d) = %#v, want original in-region pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("inner snapshot copied shared out-of-region pixel (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreInner()
	if budget.background != accumulate {
		t.Fatal("inner snapshot restore did not reinstate accumulate child")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("accumulate restore did not reinstate outer snapshot")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate owner")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

// Consolidated from background_accumulate_group_mask_clip_snapshot_test.go
func TestAccumulateGroupPublishesMaskedClippedOpacityResultBeforeBackdropSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="left-three" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="right-three" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="3" height="2"/>
			</clipPath>
			<filter id="read-updated-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<g enable-background="accumulate" opacity="0.5"
				mask="url(#left-three)" clip-path="url(#right-three)">
				<rect x="0" y="0" width="4" height="2" fill="lime"/>
			</g>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#read-updated-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render masked/clipped accumulate backdrop fixture: %v", err)
	}

	// The mask covers columns 0..2 and the ClipPath covers columns 1..3.
	// Their intersection is the only area where the half-opacity green group
	// contributes. The following sibling must read the completed masked,
	// clipped, opacity-composited backdrop (alpha ~191), not the raw group
	// source. Outside the intersection it sees only the original half-alpha
	// red sibling (alpha 128).
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y).A
			wantLow, wantHigh := uint8(188), uint8(194)
			if x == 1 || x == 2 {
				wantLow, wantHigh = 236, 242
			}
			if got < wantLow || got > wantHigh {
				t.Errorf("pixel (%d,%d) alpha = %d, want [%d,%d] after completed group publication", x, y, got, wantLow, wantHigh)
			}
		}
	}
}

// Consolidated from background_accumulate_nested_group_sibling_filter_snapshot_test.go
func TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop(t *testing.T) {
	fixtures := []struct {
		name string
		svg string
	}{
		{
			name: "background alpha filter",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs>
					<filter id="read-prior-alpha">
						<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
					</filter>
				</defs>
				<g enable-background="new">
					<g enable-background="accumulate" opacity="0.5">
						<rect width="2" height="2" fill="red" opacity="0.5"/>
						<rect width="2" height="2" fill="blue" filter="url(#read-prior-alpha)"/>
					</g>
				</g>
			</svg>`,
		},
		{
			name: "background image filter",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs>
					<filter id="read-prior-image">
						<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in"/>
					</filter>
				</defs>
				<g enable-background="new">
					<g enable-background="accumulate" opacity="0.5">
						<rect width="2" height="2" fill="red" opacity="0.5"/>
						<rect width="2" height="2" fill="blue" filter="url(#read-prior-image)"/>
					</g>
				</g>
			</svg>`,
		},
		{
			name: "equivalent explicit BackgroundImage child opacity",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<g>
					<g opacity="0.5">
						<rect width="2" height="2" fill="red" opacity="0.5"/>
						<rect width="2" height="2" fill="red" opacity="0.5"/>
					</g>
				</g>
			</svg>`,
		},
		{
			name: "equivalent explicit child opacity",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<g>
					<g opacity="0.5">
						<rect width="2" height="2" fill="red" opacity="0.5"/>
						<rect width="2" height="2" fill="blue" opacity="0.5"/>
					</g>
				</g>
			</svg>`,
		},
	}
	var rendered [][]byte
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			if _, _, err := renderDocument(strings.NewReader(fixture.svg), dst); err != nil {
				t.Fatalf("render fixture: %v", err)
			}
			rendered = append(rendered, append([]byte(nil), dst.Pix...))
		})
	}
	if len(rendered) != 4 {
		t.Fatalf("rendered %d fixtures, want 4", len(rendered))
	}
	for _, comparison := range []struct {
		name string
		got  []byte
		want []byte
	}{
		{name: "BackgroundAlpha", got: rendered[0], want: rendered[3]},
		{name: "BackgroundImage", got: rendered[1], want: rendered[2]},
	} {
		for i := range comparison.got {
			if comparison.got[i] != comparison.want[i] {
				t.Fatalf("%s nested accumulate output differs from explicit-opacity reference at byte %d: got %d, want %d", comparison.name, i, comparison.got[i], comparison.want[i])
			}
		}
	}
}


func markBackgroundTestSVGNamespaces(node *svgNode) {
	if node == nil { return }
	node.namespaceURI = svgNamespaceURI
	for _, child := range node.children { markBackgroundTestSVGNamespaces(child) }
}

func TestContainerHasDescendantBackgroundFilterFollowsUseReference(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha"}},
	}}
	definition := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "use", attrs: map[string]string{"href": "#reused-content"}},
	}}
	for _, node := range []*svgNode{filter, definition, container} { markBackgroundTestSVGNamespaces(node) }
	ids := map[string]*svgNode{
		"backdrop-filter": filter,
		"reused-content":  definition,
	}
	if !containerHasDescendantBackgroundFilter(container, ids) {
		t.Fatal("descendant filter in locally referenced use content was not detected")
	}
}


func TestContainerHasDescendantBackgroundFilterIgnoresUninstantiatedDefs(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "defs", children: []*svgNode{
			{name: "filter", attrs: map[string]string{"id": "unused-backdrop-filter"}},
				filter,
			}},
		{name: "rect", attrs: map[string]string{"fill": "red"}},
	}}
	for _, node := range []*svgNode{filter, container} { markBackgroundTestSVGNamespaces(node) }
	if containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"unused-backdrop-filter": filter,
	}) {
		t.Fatal("uninstantiated filter definition caused an unnecessary backdrop snapshot")
	}
}


func TestContainerHasDescendantBackgroundFilterIgnoresUnusedSymbol(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage"}},
	}}
	symbol := &svgNode{name: "symbol", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{symbol}}
	for _, node := range []*svgNode{filter, symbol, container} { markBackgroundTestSVGNamespaces(node) }
	if containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"backdrop-filter": filter,
	}) {
		t.Fatal("uninstantiated symbol caused an unnecessary backdrop snapshot")
	}
}

func TestContainerHasDescendantBackgroundFilterFollowsUseIntoSymbol(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage"}},
	}}
	symbol := &svgNode{name: "symbol", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "use", attrs: map[string]string{"href": "#reusable-symbol"}},
	}}
	for _, node := range []*svgNode{filter, symbol, container} { markBackgroundTestSVGNamespaces(node) }
	if !containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"backdrop-filter": filter,
		"reusable-symbol": symbol,
	}) {
		t.Fatal("filter in instantiated symbol was not detected through use")
	}
}


func TestContainerHasDescendantBackgroundFilterRecognizesAllPrimitiveInputSlots(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		want      bool
	}{
		{
			name: "primitive in",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{
				"in": " BackgroundImage ",
			}},
			want: true,
		},
		{
			name: "primitive in2",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
			}},
			want: true,
		},
		{
			name: "displacement map second input",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
			}},
			want: true,
		},
		{
			name: "feMergeNode input",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
			want: true,
		},
		{
			name: "feMerge ignores primitive input attributes",
			primitive: &svgNode{name: "feMerge", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}}}},
			want: false,
		},
		{
			name: "feFlood ignores input attributes",
			primitive: &svgNode{name: "feFlood", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "feTurbulence ignores input attributes",
			primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "BackgroundImage",
			}},
			want: false,
		},
		{
			name: "single-input primitive ignores in2",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "feMerge reads only merge-node inputs",
			primitive: &svgNode{name: "feMerge", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "ordinary named result",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "prior-result", "in2": "SourceGraphic",
			}},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := &svgNode{name: "filter", children: []*svgNode{tt.primitive}}
			container := &svgNode{name: "g", children: []*svgNode{
				{name: "rect", attrs: map[string]string{"filter": "url(#f)"}},
			}}
			for _, node := range []*svgNode{filter, tt.primitive, container} { markBackgroundTestSVGNamespaces(node) }
			got := containerHasDescendantBackgroundFilter(container, map[string]*svgNode{"f": filter})
			if got != tt.want {
				t.Fatalf("containerHasDescendantBackgroundFilter() = %t, want %t", got, tt.want)
			}
		})
	}
}

// Consolidated from background_accumulate_pattern_cache_generation_invalidation_test.go
func TestAccumulatePublicationInvalidatesOnlyStalePatternGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}

	oldKey := patternContextKey{
		definitionID: "accumulate-generation-lifecycle",
		background: owner, backgroundGeneration: owner.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate Pattern tile for original Background generation")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	reservedBeforePublication := budget.usedPixels

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(0, 0, color.RGBA{R: 190, G: 80, B: 30, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	newGeneration := owner.generation
	if newGeneration != oldKey.backgroundGeneration+1 {
		t.Fatalf("published Background generation = %d, want %d",
			newGeneration, oldKey.backgroundGeneration+1)
	}

	newKey := patternContextKey{
		definitionID: oldKey.definitionID,
		background: owner, backgroundGeneration: newGeneration,
	}
	newTile, ok := cache.getOrAllocate(newKey, bounds, budget)
	if !ok || newTile == nil {
		t.Fatal("allocate Pattern tile for published Background generation")
	}
	if newTile == oldTile {
		t.Fatal("new Background generation reused the stale Pattern tile")
	}
	if _, exists := cache.entries[oldKey]; exists {
		t.Fatal("old-generation Pattern cache entry survived new-generation lookup")
	}
	if entry, exists := cache.entries[newKey]; !exists || entry.tile != newTile {
		t.Fatal("new-generation Pattern cache entry was not retained")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale Pattern fast path still references the previous Background generation")
	}
	if len(cache.fastPatterns) != 0 {
		t.Fatalf("stale fast-path owner was not removed: %d remain", len(cache.fastPatterns))
	}
	if cache.pixels != 4 || budget.usedPixels != reservedBeforePublication {
		t.Fatalf("generation replacement accounting: cache=%d reserved=%d, want 4/%d",
			cache.pixels, budget.usedPixels, reservedBeforePublication)
	}
	if got := owner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 190, G: 80, B: 30, A: 255}) {
		t.Fatalf("published Background pixel = %#v", got)
	}

	// Leaving accumulate must preserve the ancestor frame's current-generation
	// cache tile; only exiting the owning new frame may release it.
	restoreAccumulate()
	if budget.background != owner || owner.generation != newGeneration ||
		cache.entries[newKey].tile != newTile || cache.pixels != 4 {
		t.Fatal("accumulate restore invalidated the still-current ancestor generation")
	}
	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Consolidated from background_accumulate_pattern_cache_generation_test.go
func TestPatternContextKeyChangesWhenAccumulateScopePublishesBackdrop(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		generation: 9, surface: backdrop,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2, background: frame,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("accumulate-background-update", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid Background frame did not produce a Pattern cache key")
		}
		return got
	}

	before := key()
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulateFrame := budget.background
	if activeBackgroundFrame(budget) != frame {
		t.Fatal("accumulate scope did not resolve the nearest ancestor new Background frame")
	}

	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 0, color.RGBA{R: 180, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	if frame.generation != 10 {
		t.Fatalf("Background generation after accumulate contribution = %d, want 10", frame.generation)
	}
	if got := backdrop.RGBAAt(1, 0); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("published Background pixel = %#v, want opaque red contribution", got)
	}
	after := key()
	if after == before {
		t.Fatal("accumulated Background contribution reused the pre-update Pattern cache key")
	}

	restore()
	if budget.background != frame {
		t.Fatal("leaving accumulate scope did not restore the exact ancestor Background frame")
	}
	if got := key(); got != after {
		t.Fatal("popping accumulate scope changed the still-active ancestor Background cache identity")
	}
	if accumulateFrame == frame || accumulateFrame.parent != frame {
		t.Fatal("accumulate scope did not retain its own stack frame linked to the ancestor")
	}
}

// Consolidated from background_accumulate_publication_nested_snapshot_test.go
func TestNestedSnapshotFromAccumulateChildCapturesPublishedRegionContribution(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulate := budget.background
	generationBeforePublish := outer.generation
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(2, 0, color.RGBA{R: 210, G: 30, B: 40, A: 255})
	layer.SetRGBA(0, 0, color.RGBA{B: 255, A: 255}) // outside the transformed region
	budget.accumulateBackgroundSurface(layer, 1)
	if outer.generation != generationBeforePublish+1 {
		t.Fatalf("owning snapshot generation after accumulate publication = %d, want %d", outer.generation, generationBeforePublish+1)
	}
	publishedGeneration := outer.generation
	if got := outer.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("published in-region contribution = %#v", got)
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("out-of-region contribution was published into outer snapshot: %#v", got)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested snapshot after accumulate publication: %v", err)
	}
	inner := budget.background
	if inner == outer || inner.parent != accumulate || inner.generation != publishedGeneration {
		t.Fatalf("nested snapshot ancestry/generation = frame %p parent %p generation %d, want parent %p generation %d",
			inner, inner.parent, inner.generation, accumulate, publishedGeneration)
	}
	if got := inner.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("nested snapshot missed completed accumulate contribution: %#v", got)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("nested snapshot copied outside-region contribution: %#v", got)
	}

	restoreInner()
	if budget.background != accumulate {
		t.Fatal("inner snapshot restore did not reinstate accumulate child")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("accumulate restore did not reinstate outer snapshot")
	}
	if got := outer.surface.RGBAAt(2, 0); got != (color.RGBA{R: 210, G: 30, B: 40, A: 255}) {
		t.Fatalf("restored outer snapshot lost published contribution: %#v", got)
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate original owner")
	}
	if got := owner.surface.RGBAAt(2, 0); got != (color.RGBA{}) {
		t.Fatalf("nested accumulate publication escaped into original owner: %#v", got)
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

// Consolidated from background_alpha_test.go
func TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "masked",
			}},
			{name: "feDiffuseLighting", attrs: map[string]string{
				"in": "masked", "surfaceScale": "1", "diffuseConstant": "1", "lighting-color": "white",
			}, children: []*svgNode{
				{name: "feDistantLight", attrs: map[string]string{"azimuth": "0", "elevation": "45"}},
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop},
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"f": filter}
	dst := image.NewRGBA(bounds)

	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit from the later primitive", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after BackgroundAlpha cache cleanup = %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after successful retry = %v, want empty", budget.filterStack)
	}
	// image.RGBA stores premultiplied channels: half-alpha red is
	// (128, 0, 0, 128), not unassociated (255, 0, 0, 128).
	if got := dst.RGBAAt(0, 0); got.R < 120 || got.G > 15 || got.B > 15 || got.A < 120 {
		t.Fatalf("retry output pixel = %#v, want premultiplied red masked by half-alpha backdrop", got)
	}
}

func TestFilterBackgroundAlphaAllocationFailureReleasesSourceForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 120, B: 160, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 40, G: 90, B: 130, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 60, B: 100, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 10, G: 30, B: 50, A: 192})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - int64(bounds.Dx()*bounds.Dy()),
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha materialization error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("budget after BackgroundAlpha allocation failure = %d, want original baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()))
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("BackgroundAlpha allocation failure mutated immutable backdrop")
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("BackgroundAlpha allocation failure leaked Filter/background state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}

	// Restore capacity and retry the same Filter against the same backdrop.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("BackgroundAlpha Filter retry after budget recovery: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful BackgroundAlpha retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful BackgroundAlpha retry changed caller backdrop context or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful BackgroundAlpha retry did not publish Filter output")
	}
}

func TestFilterGraphReusesBackgroundAlphaWithinTemporaryPixelBudget(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "masked",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "masked", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
}
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter graph should fit with one shared BackgroundAlpha allocation: %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d", got, want)
	}
	if got := dst.RGBAAt(0, 0).A; got != 64 {
		t.Fatalf("twice-masked output alpha = %d, want 64", got)
	}
}

func TestFilterGraphDoesNotAllocateUnusedBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("BackgroundImage-only filter should fit without a BackgroundAlpha allocation: %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after BackgroundImage-only filter = %d, want restored baseline %d", got, want)
	}
}

func TestBackgroundAlphaFilterRegionAndPostFilterClipComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<clipPath id="left-half">
			<rect x="2" y="2" width="2" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-alpha)" clip-path="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with post-filter clip: %v", err)
	}

	// The explicit background region and the final clip are independent:
	// only their intersection receives the filtered blue contribution.
	// Everywhere else, the already-painted half-alpha red sibling remains.
	for _, point := range [][2]int{{2, 2}, {3, 4}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 64, B: 128, A: 192}); got != want {
			t.Errorf("pixel inside background region and clip (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{5, 3}, {3, 6}, {1, 3}, {6, 6}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
			t.Errorf("pixel outside background-region/clip intersection (%d,%d) = %#v, want prior backdrop %#v", point[0], point[1], got, want)
		}
	}
}

func TestFilterBackgroundAlphaSnapshotReleasedAfterLaterPrimitiveFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 64})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 30, G: 80, B: 10, A: 128})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 30, B: 90, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "masked",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "masked", "in2": "BackgroundAlpha", "mode": "invalid-mode",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: frame,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil {
		t.Fatal("Filter with invalid later primitive unexpectedly succeeded")
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late Filter failure partially changed destination")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after late Filter failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("late Filter failure leaked caller state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late Filter failure mutated pinned backdrop")
	}

	// Repair only the invalid second input and retry with the same budget and
	// backdrop. This proves the failed invocation released its alpha snapshot.
	filter.children[1] = &svgNode{name: "feBlend", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha", "mode": "normal"}}
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("Filter retry after late primitive failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish Filter output")
	}
}

func TestBackgroundAlphaFilterRegionAndPostFilterMaskComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-alpha)" mask="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with post-filter alpha mask: %v", err)
	}

	// The explicit background region is x=[2,6), y=[2,6), while the
	// independent user-space mask is x=[2,4), y=[2,6). Only their
	// intersection admits the filtered blue contribution. The other
	// three sample classes must preserve the prior half-alpha red sibling.
	if got := dst.RGBAAt(3, 3).A; got != 192 {
		t.Fatalf("alpha inside background region and mask = %d, want 192", got)
	}
	for _, point := range [][2]int{{5, 3}, {1, 3}, {7, 7}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 128 {
			t.Errorf("alpha outside background-region/mask intersection (%d,%d) = %d, want prior backdrop alpha 128", point[0], point[1], got)
		}
	}
}

func TestBackgroundAlphaFirstLookupSharesSnapshotAcrossBackgroundImageReads(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 100, G: 20, B: 40, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-first",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-first", "in2": "BackgroundImage",
				"operator": "in", "result": "image-middle",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "image-middle", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{namespaceURI: svgNamespaceURI, name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// SourceGraphic, one cached BackgroundAlpha materialization, and three
	// primitive outputs consume twenty pixels. BackgroundImage borrows the
	// active backdrop and the final BackgroundAlpha read reuses its cache.
	baseline := int64(maxTemporarySurfacePixels) - 20
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
}
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"alpha-first": filter}, make(map[string]bool),
		make(map[string]bool), budget, "alpha-first"); err != nil {
		t.Fatalf("filter with BackgroundAlpha-first mixed lookups: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0).A, uint8(32); got != want {
		t.Fatalf("mixed BackgroundAlpha/BackgroundImage output alpha = %d, want %d", got, want)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after mixed lookups = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after mixed lookups = %v, want empty", budget.filterStack)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 100, G: 20, B: 40, A: 128}) {
		t.Fatalf("mixed lookups mutated backdrop pixel = %#v", got)
	}
}

func TestBackgroundAlphaAndImageRegionWithIndependentMaskAndClip(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="left-area" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<rect x="2" y="2" width="4" height="4" fill="white"/>
			</mask>
			<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="4" height="4"/>
			</clipPath>
			<filter id="read-both-background-inputs" filterUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="image-blend"/>
				<feComposite in="image-blend" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 2 2 4 4">
			<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="8" height="8" fill="blue"
				filter="url(#read-both-background-inputs)"
				mask="url(#left-area)" clip-path="url(#right-area)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundAlpha/BackgroundImage/Mask/ClipPath fixture: %v", err)
	}

	// The Background capture/filter region and alpha Mask cover [2,6)x[2,6),
	// while the independent ClipPath covers [3,7)x[2,6). Only their
	// intersection may receive the Filter output. The BackgroundImage blend
	// and BackgroundAlpha composite are both exercised inside that area.
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 3 && x < 6 && y >= 2 && y < 6 {
				if got.A < 188 || got.A > 196 || got.B <= got.R || got.G != 0 {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha near 192 with blue-filter contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 128, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

func TestBackgroundAlphaFilterOutputRespectsMaskAndClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="left-three" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="right-three" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="3" height="2"/>
			</clipPath>
			<filter id="background-alpha-in">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="red" opacity="0.5"/>
			<rect width="4" height="2" fill="blue" filter="url(#background-alpha-in)"
				mask="url(#left-three)" clip-path="url(#right-three)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with mask and clip intersection: %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 || x == 2 {
				if got.A < 190 || got.A > 194 {
					t.Errorf("pixel (%d,%d) alpha = %d, want approximately 192 after filtered blue is composited over red backdrop", x, y, got.A)
				}
				if got.B <= got.R {
					t.Errorf("pixel (%d,%d) = %#v, want blue filtered content inside intersection", x, y, got)
				}
			} else if got.A != 128 {
				t.Errorf("pixel (%d,%d) alpha = %d, want prior half-alpha red backdrop outside mask/clip intersection", x, y, got.A)
			}
		}
	}
}

func TestFilterBackgroundAlphaAllocationFailureReleasesEarlierSourceAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceAlpha",
				"operator": "in", "result": "source-alpha-result",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "source-alpha-result", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic, SourceAlpha, and the first primitive output fit exactly.
	// BackgroundAlpha is the next allocation and must fail. The failure must
	// release every earlier invocation-owned surface, not only its own input.
	baseline := int64(maxTemporarySurfacePixels) - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("filter failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed filter mutated its pinned backdrop")
	}

	// Restore capacity and retry without changing the graph. The second
	// attempt must allocate a fresh SourceAlpha and BackgroundAlpha pair.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter retry after partial input allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish filter output")
	}
}

func TestBackgroundAlphaRegionWithIndependentPostFilterMask(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="right-half" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="read-background-alpha" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 2">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#read-background-alpha)" mask="url(#right-half)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha region with independent alpha Mask: %v", err)
	}

	// The background region covers columns 0-1; the independent Mask covers
	// columns 1-2. Only column 1 is in both. Every excluded class must retain
	// the preceding half-alpha red sibling without a blue filtered contribution.
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 {
				if got.A < 188 || got.A > 196 || got.B <= got.R {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha about 192 with blue contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 128, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

func TestBackgroundAlphaRepeatedPrimitiveLookupsShareOneMaterialization(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 240, G: 80, B: 20, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "first-alpha-mask",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-alpha-mask", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	baseline := int64(maxTemporarySurfacePixels) - 16
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if err != nil {
		t.Fatalf("filter with repeated BackgroundAlpha lookups: %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixel budget after repeated lookups = %d, want restored baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated lookups = %v, want empty", budget.filterStack)
	}
	// Each feComposite operator="in" multiplies the preceding result alpha by
	// BackgroundAlpha. Reusing the same materialized input must not change its
	// value, but applying it twice correctly squares 128/255 to about 64/255.
	if got, want := dst.RGBAAt(0, 0).A, uint8(64); got != want {
		t.Fatalf("repeated BackgroundAlpha result alpha = %d, want %d", got, want)
	}
}

func TestBackgroundAlphaSnapshotIsReleasedAndRefreshedAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 64})
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feMorphology", attrs: map[string]string{"radius": "1"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic, BackgroundAlpha, and the first primitive output each
	// reserve four pixels. The second (CURRENT-consuming) primitive must fail,
	// exercising cleanup after the snapshot has been cached.
	baseline := int64(maxTemporarySurfacePixels) - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first filter evaluation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	// A retry in the same background scope must materialize a fresh alpha
	// surface from the changed backdrop, not retain the failed invocation's
	// cached 64-alpha snapshot.
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 192})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
		t.Fatalf("retry after changing backdrop: %v", err)
	}
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("retry output alpha = %d, want refreshed BackgroundAlpha 192", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after retry: filter=%v feImage=%v, want empty", budget.filterStack, useStack)
	}
}

func TestRepeatedBackgroundAlphaSnapshotsAreStableAndReleaseBudget(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 64})
	backdrop.SetRGBA(3, 4, color.RGBA{B: 255, A: 192})
	budget := &temporarySurfaceBudget{}

	first, releaseFirst, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("first BackgroundAlpha snapshot: %v", err)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget after first snapshot = %d, want 4", budget.usedPixels)
	}

	// The derived alpha input is an immutable snapshot, not a live view of
	// the backdrop. Mutating the source while the input is retained must not
	// change the materialized filter input.
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 17})
	if got, want := first.Pix[3], byte(64); got != want {
		t.Fatalf("materialized BackgroundAlpha changed with source backdrop: got %d, want snapshot alpha %d", got, want)
	}

	releaseFirst()
	releaseFirst()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after repeated first release = %d, want 0", budget.usedPixels)
	}

	// A second materialization after release must observe the updated source,
	// while the first retained snapshot above remained immutable.
	second, releaseSecond, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("second BackgroundAlpha snapshot: %v", err)
	}
	defer releaseSecond()
	if got, want := second.RGBAAt(2, 3), (color.RGBA{A: 17}); got != want {
		t.Fatalf("fresh BackgroundAlpha snapshot at mutated source pixel = %#v, want %#v", got, want)
	}
	if got, want := second.RGBAAt(3, 4), (color.RGBA{A: 192}); got != want {
		t.Fatalf("fresh BackgroundAlpha snapshot at unchanged source pixel = %#v, want %#v", got, want)
	}
	if got := backdrop.RGBAAt(2, 3); got != (color.RGBA{R: 255, A: 17}) {
		t.Fatalf("source backdrop changed during fresh alpha materialization: %#v", got)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget during second snapshot = %d, want 4", budget.usedPixels)
	}
	releaseSecond()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after second release = %d, want 0", budget.usedPixels)
	}
}

func TestFilterSourceAlphaAllocationFailureReleasesEarlierBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 70, G: 30, B: 10, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "background-alpha-result",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "background-alpha-result", "in2": "SourceAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic, BackgroundAlpha, and the first primitive output fit.
	// The later SourceAlpha allocation must fail and release the cached alpha
	// snapshot together with all other invocation-owned temporary surfaces.
	baseline := int64(maxTemporarySurfacePixels) - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("SourceAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after SourceAlpha allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("filter failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed filter mutated its pinned backdrop")
	}

	// Restore capacity and retry unchanged. Both lazily allocated inputs must
	// be recreated, and the successful invocation must release them as well.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter retry after SourceAlpha allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish filter output")
	}
}

func TestMakeBackgroundAlphaSurfaceClipsOffsetBackdropBounds(t *testing.T) {
	backdropBounds := image.Rect(1, 2, 4, 4)
	backdrop := image.NewRGBA(backdropBounds)
	backdrop.SetRGBA(1, 2, color.RGBA{R: 220, G: 30, B: 10, A: 64})
	backdrop.SetRGBA(2, 2, color.RGBA{R: 10, G: 200, B: 30, A: 128})
	backdrop.SetRGBA(3, 3, color.RGBA{B: 240, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	// The requested filter surface begins before the backdrop and extends
	// beyond its right edge. Only the intersection may receive alpha values.
	requestedBounds := image.Rect(-1, 1, 5, 5)
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, backdrop)
	if err != nil {
		t.Fatalf("make offset BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	if alpha.Bounds() != requestedBounds {
		t.Fatalf("alpha bounds = %v, want %v", alpha.Bounds(), requestedBounds)
	}
	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			got := alpha.RGBAAt(x, y)
			want := color.RGBA{}
			if image.Pt(x, y).In(backdrop.Bounds()) {
				want = color.RGBA{A: backdrop.RGBAAt(x, y).A}
			}
			if got != want {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha snapshot mutated the offset backdrop")
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceWithDisjointOffsetBoundsIsTransparent(t *testing.T) {
	backdrop := image.NewRGBA(image.Rect(4, 5, 7, 8))
	backdrop.SetRGBA(4, 5, color.RGBA{R: 255, A: 255})
	requestedBounds := image.Rect(-3, -2, -1, 0)
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, backdrop)
	if err != nil {
		t.Fatalf("make disjoint BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("disjoint BackgroundAlpha at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceBudgetFailureDoesNotLeakReservation(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 96})
	backdrop.SetRGBA(3, 3, color.RGBA{G: 255, A: 160})
	backdrop.SetRGBA(2, 4, color.RGBA{B: 255, A: 224})
	backdrop.SetRGBA(3, 4, color.RGBA{R: 10, G: 20, B: 30, A: 32})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	pressure, err := budget.reservePixels(maxTemporarySurfacePixels - 3)
	if err != nil {
		t.Fatalf("reserve synthetic budget pressure: %v", err)
	}

	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("make BackgroundAlpha error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if alpha != nil || release != nil {
		t.Fatalf("failed materialization returned alpha=%v release-nil=%t", alpha, release == nil)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("reserved pixels after failed allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-3)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed BackgroundAlpha materialization modified its source")
	}

	pressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after releasing pressure = %d, want 0", budget.usedPixels)
	}

	alpha, release, err = makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("retry BackgroundAlpha materialization after capacity recovery: %v", err)
	}
	if alpha == nil || release == nil {
		t.Fatal("successful retry returned a nil alpha surface or release function")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels after retry = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after successful retry release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceRespectsPaddedBackdropStride(t *testing.T) {
	bounds := image.Rect(5, 7, 7, 9)
	const stride = 16 // Two pixels occupy 8 bytes; retain padding per row.
	backdrop := &image.RGBA{
		Pix:    bytes.Repeat([]byte{0xA5}, stride*bounds.Dy()),
		Stride: stride,
		Rect:   bounds,
	}
	backdrop.SetRGBA(5, 7, color.RGBA{R: 240, G: 10, B: 20, A: 32})
	backdrop.SetRGBA(6, 7, color.RGBA{R: 20, G: 240, B: 10, A: 96})
	backdrop.SetRGBA(5, 8, color.RGBA{R: 10, G: 20, B: 240, A: 160})
	backdrop.SetRGBA(6, 8, color.RGBA{R: 80, G: 90, B: 100, A: 224})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(
		budget, bounds, backdrop,
	)
	if err != nil {
		t.Fatalf("make BackgroundAlpha from padded backdrop: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	wantAlpha := []uint8{32, 96, 160, 224}
	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{A: wantAlpha[i]}) {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want alpha %d", x, y, got, wantAlpha[i])
			}
			i++
		}
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha materialization modified source pixels or row padding")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

// Consolidated from background_combined_filter_mask_clip_failure_retry_test.go
func TestCombinedBackgroundFilterFailureRestoresNestedMaskClipScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "nested-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "2", "height": "2", "fill": "white"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "outer-clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "2", "height": "2"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"filter": "url(#combined-filter)",
			"mask": "url(#nested-mask)",
			"clip-path": "url(#outer-clip)",
		},
	}
	ids := map[string]*svgNode{
		"combined-filter": filter,
		"nested-mask": mask,
		"outer-clip": clip,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("combined-background Filter under Mask+ClipPath error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed nested Mask/ClipPath Filter changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("failed nested Mask/ClipPath Filter mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask/ClipPath Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after nested Mask/ClipPath failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure; retain the exact same nested effect graph.
	filter.children = filter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask/ClipPath combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask/ClipPath Filter retry changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask/ClipPath Filter retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask/ClipPath retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after nested Mask/ClipPath retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask/ClipPath retry produced no visible output")
	}
}

// Consolidated from background_composed_affine_nested_svg_combined_inputs_test.go
func TestComposedAffineNestedSVGFilterReadsBothBackgroundInputsFromSameRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-masked"/>
			<feBlend in="alpha-masked" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 1 5 0)" overflow="visible"
		enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue" filter="url(#backdrop-chain)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed affine BackgroundImage/BackgroundAlpha chain: %v", err)
	}

	// Both filter inputs must describe the same transformed explicit region:
	// BackgroundAlpha gates the blue source and BackgroundImage supplies the
	// half-alpha red backdrop. feBlend applies the normative premultiplied
	// alpha formula, then the filter result is composited over that sibling.
	if got, want := dst.RGBAAt(4, 1), (color.RGBA{R: 148, B: 117, A: 224}); got != want {
		t.Fatalf("pixel inside transformed region = %#v, want %#v", got, want)
	}
	// This point is inside the nested viewport but outside the explicit
	// background region. The filtered element must not consume either
	// background input there, leaving the earlier half-alpha red sibling.
	// (3,1) maps to the inclusive x=0 edge of the user-space region
	// under matrix(0 1 -1 1 5 0), so it is an inside sample, not an
	// outside-region assertion. (4,3) maps beyond the exclusive x=2 edge.
	if got, want := dst.RGBAAt(4, 3), (color.RGBA{R: 128, A: 128}); got != want {
		t.Errorf("pixel outside transformed region (4,3) = %#v, want %#v", got, want)
	}
}

// Consolidated from background_composed_affine_nested_svg_fractional_region_boundary_test.go
func TestComposedAffineNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="5" height="5"
		transform="matrix(1 -1 1 0 2 3)" overflow="visible"
		enable-background="new 0.5 1 2 1">
		<rect x="0" y="0" width="5" height="5" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="5" height="5" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed-affine nested SVG fractional background region: %v", err)
	}

	// The affine matrix maps x'=x+y+2 and y'=-x+3, combining
	// rotation, shear, and translation. The explicit user-space region
	// is [0.5, 2.5) x [1, 2). The chosen device pixel centers inverse-map
	// exactly to its edges, so left/top must be included and right/bottom
	// must remain excluded after the composed transform.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 3, y: 2, want: 192}, // inclusive left/top corner
		{x: 4, y: 1, want: 192}, // interior
		{x: 4, y: 2, want: 128}, // exclusive bottom edge
		{x: 5, y: 0, want: 128}, // exclusive right edge
		{x: 5, y: 1, want: 128}, // interior x, exclusive bottom edge
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("composed-affine nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}

func TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<filter id="background-input-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-masked"/>
			<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in" result="backdrop-masked"/>
			<feBlend in="alpha-masked" in2="backdrop-masked" mode="multiply"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="5" height="5"
		transform="matrix(1 -1 1 0 2 3)" overflow="visible"
		enable-background="new 0.5 1 2 1">
		<rect x="0" y="0" width="5" height="5" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="5" height="5" fill="blue" filter="url(#background-input-chain)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed-affine nested SVG with both background inputs: %v", err)
	}

	// The two inputs are exercised independently before blending: the
	// BackgroundAlpha path contributes blue, while the BackgroundImage path
	// contributes red. Inside the shared region both channels are present.
	// At an exclusive edge, neither path may add a contribution, leaving
	// only the previously painted half-alpha red sibling.
	for _, point := range [][2]int{{3, 2}, {4, 1}} {
		got := dst.RGBAAt(point[0], point[1])
		if got.R == 0 || got.B == 0 || got.A <= 128 {
			t.Errorf("pixel inside shared background region (%d,%d) = %#v, want red and blue contributions over prior backdrop", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{5, 0}, {4, 2}, {5, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
			t.Errorf("pixel outside shared background region (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_composed_affine_nested_svg_integration_test.go
func TestComposedAffineNestedSVGRegionScopesBackgroundImage(t *testing.T) {
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="8 8"`},
		{name: "anisotropic-fractional-filterRes", filterRes: ` filterRes="13 11"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GO_SVG_BACKGROUND_TRACE", "1")
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<filter id="observe"` + tc.filterRes + `><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
			</defs>
			<svg x="0" y="0" width="4" height="4"
				transform="matrix(0 1 -1 1 5 0)" overflow="visible"
				enable-background="new 0 0 2 2">
				<rect x="0" y="0" width="8" height="8" fill="blue"/>
				<rect x="0" y="0" width="8" height="8" fill="lime" filter="url(#observe)"/>
			</svg>
			</svg>`

			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render composed affine nested SVG background fixture: %v", err)
			}

			// The nested viewport uses a rotation+shear+translation matrix.
			// Its explicit 2x2 user-space backdrop region maps to a parallelogram.
			if got := dst.RGBAAt(4, 1); got != (color.RGBA{A: 255}) {
				t.Fatalf("pixel inside composed transformed region = %#v, want opaque black", got)
			}
			if got := dst.RGBAAt(4, 3); got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("pixel outside composed transformed region = %#v, want lime", got)
			}
		})
	}
}

// TestComposedAffineNestedSVGRegionBackgroundExtendsBeyondRegion isolates
// filterRes edge reconstruction from a painted geometry edge coincident with
// the enable-background region. The backdrop covers the region with a margin,
// so every in-region source sample should be fully covered before region clipping.
func TestComposedAffineNestedSVGRegionBackgroundExtendsBeyondRegion(t *testing.T) {
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="8 8"`},
		{name: "anisotropic-fractional-filterRes", filterRes: ` filterRes="13 11"`},
	} {
		t.Run("BackgroundAlpha/"+tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<filter id="mask"` + tc.filterRes + `><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
			</defs>
			<svg x="0" y="0" width="4" height="4"
				transform="matrix(0 1 -1 1 5 0)" overflow="visible"
				enable-background="new 0 0 2 2">
				<rect x="-1" y="-1" width="10" height="10" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="8" height="8" fill="red" filter="url(#mask)"/>
			</svg>
			</svg>`
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render extended-backdrop BackgroundAlpha fixture: %v", err)
			}
			if got, want := dst.RGBAAt(4, 1), (color.RGBA{R: 128, G: 64, A: 192}); got != want {
				t.Fatalf("extended-backdrop BackgroundAlpha pixel = %#v, want %#v", got, want)
			}
		})
		t.Run("BackgroundImage/"+tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<filter id="observe"` + tc.filterRes + `><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
			</defs>
			<svg x="0" y="0" width="4" height="4"
				transform="matrix(0 1 -1 1 5 0)" overflow="visible"
				enable-background="new 0 0 2 2">
				<rect x="-1" y="-1" width="10" height="10" fill="blue"/>
				<rect x="0" y="0" width="8" height="8" fill="lime" filter="url(#observe)"/>
			</svg>
			</svg>`
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render extended-backdrop BackgroundImage fixture: %v", err)
			}
			if got, want := dst.RGBAAt(4, 1), (color.RGBA{A: 255}); got != want {
				t.Fatalf("extended-backdrop BackgroundImage pixel = %#v, want opaque black %#v", got, want)
			}
		})
	}
}

// Consolidated from background_contextual_pattern_filter_mask_clip_test.go
func TestContextualPatternBackgroundFilterRespectsMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="contextual-backdrop" patternUnits="userSpaceOnUse"
			patternContentUnits="objectBoundingBox" x="2" y="2" width="2" height="2">
			<rect width="0.5" height="1" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-contextual-pattern-background">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-area" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<rect x="2" y="2" width="4" height="4" fill="white"/>
		</mask>
		<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
			<rect x="3" y="2" width="3" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="url(#contextual-backdrop)"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			FILTER_ATTRIBUTE mask="url(#middle-area)" clip-path="url(#right-area)"/>
	</g>
</svg>`

	render := func(filtered bool) *image.RGBA {
		markup := strings.Replace(svg, "FILTER_ATTRIBUTE", "", 1)
		if filtered {
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE",
				`filter="url(#read-contextual-pattern-background)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render contextual Pattern BackgroundImage Filter (filtered=%v): %v", filtered, err)
		}
		return dst
	}

	baseline := render(false)
	filtered := render(true)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			before, after := baseline.RGBAAt(x, y), filtered.RGBAAt(x, y)
			inside := x >= 3 && x < 6 && y >= 2 && y < 6
			if !inside && after != before {
				t.Errorf("pixel outside contextual Pattern/Mask/ClipPath intersection (%d,%d) changed: %#v -> %#v",
					x, y, before, after)
			}
			if inside && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("contextual Pattern BackgroundImage Filter changed no pixel inside the Mask/ClipPath intersection")
	}
}

// Consolidated from background_displacement_two_input_regression_test.go
func TestFeDisplacementMapCanUseBothBackdropInputsWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="displacement-backdrop-inputs">
				<feDisplacementMap in="BackgroundImage" in2="BackgroundAlpha"
					scale="0" xChannelSelector="A" yChannelSelector="A"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#displacement-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feDisplacementMap with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("displacement output = %#v, want non-transparent red backdrop-derived output without blue SourceGraphic", got)
	}
}

func TestFilterNeedsSourceGraphicForDisplacementMapOnlyWhenEitherInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feDisplacementMap", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feDisplacementMap should not require SourceGraphic")
	}

	for _, attrs := range []map[string]string{
		{"in": "SourceGraphic", "in2": "BackgroundAlpha"},
		{"in": "BackgroundImage", "in2": "SourceGraphic"},
	} {
		filter := &svgNode{name: "filter", children: []*svgNode{
			{name: "feDisplacementMap", attrs: attrs},
		}}
		if !filterNeedsSourceGraphic(filter) {
			t.Fatalf("feDisplacementMap inputs %#v must require SourceGraphic", attrs)
		}
	}
}

// Consolidated from background_distinct_sequential_filters_updated_snapshot_test.go
func TestDistinctSequentialFiltersObserveUpdatedBackgroundInputs(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="image-mask">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#alpha-mask)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#image-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render distinct sequential background filters: %v", err)
	}

	// The first filter masks opaque blue with the original 128-alpha red
	// backdrop, then composites that result to produce an approximately
	// 192-alpha backdrop. The second, distinct filter must read this updated
	// BackgroundImage rather than a stale frame from the first evaluation.
	// Its opaque green source is masked to approximately 192 alpha, and
	// compositing that over the 192-alpha backdrop yields approximately 240.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.A < 239 || got.A > 241 {
				t.Errorf("pixel (%d,%d) alpha after distinct sequential filters = %d, want approximately 240", x, y, got.A)
			}
			if got.G < 190 || got.G > 193 {
				t.Errorf("pixel (%d,%d) green after second BackgroundImage filter = %d, want approximately 192", x, y, got.G)
			}
		}
	}
}

// Consolidated from background_dual_input_filter_sibling_scope_refresh_test.go
func TestDualBackgroundFilterInputsRefreshAcrossSiblingScopes(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<g enable-background="new">
			<rect x="0" width="2" height="2" fill="#e02020" opacity="0.25"/>
			<rect x="0" width="2" height="2" fill="#2040e0" filter="url(#dual-input-filter)"/>
		</g>`
		right := `<g enable-background="new">
			<rect x="2" width="2" height="2" fill="#20d040" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="#e0c020" filter="url(#dual-input-filter)"/>
		</g>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="dual-input-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render dual-input Filter sibling scopes (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) depends on sibling traversal order: forward=%#v reversed=%#v", x, y, got, want)
			}
		}
	}
	left, right := forward.RGBAAt(0, 0), forward.RGBAAt(2, 0)
	if left == right {
		t.Fatalf("same Filter reused an identical backdrop snapshot across distinct sibling scopes: left=%#v right=%#v", left, right)
	}
	if left.A == 0 || right.A == 0 {
		t.Fatalf("dual-input sibling Filter unexpectedly produced transparent output: left alpha=%d right alpha=%d", left.A, right.A)
	}
}

// Consolidated from background_dual_inputs_failure_retry_refresh_test.go
func TestCombinedBackgroundInputsRefreshAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feColorMatrix", attrs: map[string]string{"type": "saturate", "values": "0"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime",
	}}
	ids := map[string]*svgNode{"combined-retry": filter}

	// BackgroundImage borrows the immutable device-space snapshot when no
	// filterRes is active. BackgroundAlpha and the first primitive output
	// each reserve four pixels; the second primitive must fail.
	baseline := int64(maxTemporarySurfacePixels) - 8
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 13, B: 19, A: 23})
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	parent := svgStyle{
		fill: color.RGBA{R: 255, A: 255}, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "combined-retry")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("combined BackgroundImage/BackgroundAlpha filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed combined-input evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, destinationBefore) {
		t.Fatalf("destination changed after failed combined-input filter: got %v, want %v", dst.Pix, destinationBefore)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
		t.Fatal("failed combined-input filter mutated the caller backdrop or replaced its background context")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed combined-input evaluation = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha. The retry must refresh both
	// BackgroundImage and its derived BackgroundAlpha materialization.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "combined-retry"); err != nil {
		t.Fatalf("combined BackgroundImage/BackgroundAlpha retry after backdrop change: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("combined-input retry output = %#v, want refreshed green opaque backdrop %#v", got, want)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful combined-input retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("scope state after combined-input retry: background=%p filter=%v feImage=%v",
			budget.background, budget.filterStack, useStack)
	}
}

// Consolidated from background_feimage_contextual_pattern_background_inputs_test.go
func TestFeImageNestedContextualPatternFilterReadsBothBackgroundInputs(t *testing.T) {
	render := func(t *testing.T, readBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readBackground {
			nestedFilter = `<filter id="nested-pattern-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-pattern-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<pattern id="feimage-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="0.25" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + nestedFilter + `
			<svg id="feimage-context-target" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="4" height="4" fill="url(#feimage-context-pattern)"/>
				<rect x="0" y="0" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<filter id="nested-context-image" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feImage href="#feimage-context-target" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#nested-context-image)"/>
	</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feImage nested contextual Pattern/background fixture (readBackground=%t): %v", readBackground, err)
		}
		return dst
	}

	withBackgroundReads := render(t, true)
	withoutBackgroundReads := render(t, false)
	changedMarks, unchangedGaps := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := withBackgroundReads.RGBAAt(x, y)
			plain := withoutBackgroundReads.RGBAAt(x, y)
			// The nested Pattern has 2-device-pixel marks followed by
			// 2-device-pixel gaps after feImage scales its 4x4 viewport.
			inMark := x%4 < 2
			if inMark {
				if got == plain {
					t.Errorf("nested BackgroundImage/BackgroundAlpha Filter did not affect Pattern mark at (%d,%d): %#v", x, y, got)
				} else {
					changedMarks++
				}
			} else {
				// BackgroundAlpha is transparent in the Pattern tile gap.
				// The explicit feComposite operator="in" therefore removes
				// the blue SourceGraphic there; comparing with the unfiltered
				// control would incorrectly expect that source to survive.
				if got.A != 0 {
					t.Errorf("BackgroundAlpha-gated output in transparent Pattern gap at (%d,%d) = %#v, want transparent", x, y, got)
				} else {
					unchangedGaps++
				}
			}
		}
	}
	if changedMarks == 0 {
		t.Fatal("nested feImage Filter did not change any contextual Pattern mark")
	}
	if unchangedGaps == 0 {
		t.Fatal("fixture did not exercise any transparent contextual Pattern gaps")
	}
}

// Consolidated from background_feimage_contextual_pattern_snapshot_test.go

func TestFeImageNestedSVGFragmentUsesPrimitiveViewport(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
	<defs>
		<svg id="small-fragment" x="1" y="1" width="2" height="2" viewBox="0 0 2 2">
			<rect x="0" y="0" width="2" height="2" fill="red"/>
		</svg>
		<filter id="fragment-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
			<feImage href="#small-fragment" x="0" y="0" width="4" height="4"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#fragment-filter)"/>
</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG feImage viewport fixture: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if got, want := dst.RGBAAt(x, y), (color.RGBA{R: 255, A: 255}); got != want {
				t.Errorf("nested SVG feImage pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestFeImageNestedSVGUsesContextualPatternContent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="feimage-context-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
			<rect x="0" y="0" width="0.25" height="1" fill="red"/>
		</pattern>
		<svg id="feimage-context-target" x="0" y="0" width="4" height="4"
			viewBox="0 0 4 4" overflow="hidden">
			<rect x="0" y="0" width="4" height="4" fill="url(#feimage-context-pattern)"/>
		</svg>
		<filter id="nested-context-image" filterUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<feImage href="#feimage-context-target" x="0" y="0" width="8" height="8"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="8" height="8" fill="blue"
		filter="url(#nested-context-image)"/>
</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feImage nested contextual Pattern fixture: %v", err)
	}

	// The referenced nested SVG is scaled from 4x4 to 8x8. Its contextual
	// Pattern paints half of each 2-user-unit tile, yielding 2-pixel marks
	// followed by 2-pixel transparent gaps in device space.
	for _, point := range [][2]int{{0, 0}, {1, 3}, {4, 0}, {5, 7}} {
		if got := dst.RGBAAt(point[0], point[1]); got.R < 240 || got.A < 240 {
			t.Errorf("feImage contextual Pattern mark at (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 0}, {3, 3}, {6, 0}, {7, 7}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("feImage contextual Pattern gap at (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_feimage_static_pattern_definition_lifecycle_test.go
func TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patternNode := &svgNode{
		name: "pattern",
		attrs: map[string]string{
			"id": "static-feimage-pattern",
			"width": "2", "height": "2",
			"patternUnits": "userSpaceOnUse",
			"patternContentUnits": "userSpaceOnUse",
		},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "2", "height": "2", "fill": "blue",
		}}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4",
			"fill": "url(#static-feimage-pattern)",
			"filter": "url(#nested-static-pattern-filter)",
		},
	}
	brokenFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feImage", attrs: map[string]string{
			"href": "#static-pattern-target",
			"x": "0", "y": "0", "width": "4", "height": "4",
		}}},
	}
	ids := map[string]*svgNode{
		"static-feimage-pattern": patternNode,
		"static-pattern-target": target,
		"nested-static-pattern-filter": brokenFilter,
		"outer-static-pattern-filter": outerFilter,
	}
	root := &svgNode{name: "svg", children: []*svgNode{patternNode}}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	defer releasePatterns()
	pattern := patterns["static-feimage-pattern"]
	if pattern == nil || pattern.tile == nil {
		t.Fatal("build static Pattern definition")
	}
	staticTile := pattern.tile
	staticTilePixels := append([]byte(nil), staticTile.Pix...)
	staticTileRect := staticTile.Rect
	staticTileStride := staticTile.Stride
	assertStaticTileUnchanged := func(stage string) {
		t.Helper()
		if pattern.tile != staticTile || !bytes.Equal(staticTile.Pix, staticTilePixels) ||
			staticTile.Rect != staticTileRect || staticTile.Stride != staticTileStride {
			t.Fatalf("%s mutated or replaced the pre-rasterized Pattern tile", stage)
		}
	}
	staticPixels := int64(staticTile.Bounds().Dx() * staticTile.Bounds().Dy())
	if budget.usedPixels != staticPixels {
		t.Fatalf("static Pattern reservation = %d, want %d", budget.usedPixels, staticPixels)
	}

	caller := &svgNode{name: "rect", attrs: map[string]string{
		"width": "4", "height": "4", "fill": "red",
	}}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	render := func() error {
		return applySVGFilter(dst, caller, inheritedSVGStyleForNode(caller), identity(), nil, patterns,
			ids, useStack, make(map[string]bool), budget, "outer-static-pattern-filter")
	}
	if err := render(); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage Filter failure = %v, want ErrUnsupportedElement", err)
	}
	assertStaticTileUnchanged("nested feImage failure")
	if budget.usedPixels != staticPixels {
		t.Fatalf("nested failure changed static Pattern reservation: got %d want %d", budget.usedPixels, staticPixels)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("nested failure leaked recursion state: filters=%v feImage=%v", budget.filterStack, useStack)
	}

	delete(target.attrs, "filter")
	// Separate static Pattern paintability from the outer feImage execution:
	// if this direct render succeeds but the following retry stays transparent,
	// the failure is in feImage fragment execution rather than the cached tile.
	direct := image.NewRGBA(bounds)
	if err := renderNode(direct, target, inheritedSVGStyleForNode(target), identity(), nil, patterns, ids,
		make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("direct static Pattern render after nested failure: %v", err)
	}
	directPainted := false
	for y := 0; y < direct.Bounds().Dy(); y++ {
		for x := 0; x < direct.Bounds().Dx(); x++ {
			pixel := direct.RGBAAt(x, y)
			if pixel.B > 200 && pixel.A > 200 {
				directPainted = true
				break
			}
		}
	}
	if !directPainted {
		t.Fatal("static Pattern tile remained intact but direct target paint was transparent after nested failure")
	}
	if err := render(); err != nil {
		t.Fatalf("nested feImage retry after removing injected failure: %v", err)
	}
	assertStaticTileUnchanged("successful nested feImage retry")
	if budget.usedPixels != staticPixels {
		t.Fatalf("successful retry changed static Pattern reservation: got %d want %d", budget.usedPixels, staticPixels)
	}
	painted := false
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.B > 200 && pixel.A > 200 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatal("retried nested feImage did not render the static Pattern")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("successful retry leaked recursion state: filters=%v feImage=%v", budget.filterStack, useStack)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != staticPixels {
		t.Fatalf("closing contextual cache changed static Pattern reservation: got %d want %d",
			budget.usedPixels, staticPixels)
	}
	releasePatterns()
	if budget.usedPixels != 0 {
		t.Fatalf("releasing static Pattern definitions retained %d temporary pixels", budget.usedPixels)
	}
}

// Consolidated from background_filter_compositor_test.go
func renderBackgroundCompositorFixture(t *testing.T, svg string, bounds image.Rectangle) *image.RGBA {
	t.Helper()
	dst := image.NewRGBA(bounds)
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render background compositor fixture: %v", err)
	}
	return dst
}

func TestBackgroundCaptureUsesFinalClipPathContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<clipPath id="left"><rect x="0" y="0" width="2" height="2"/></clipPath>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="blue" clip-path="url(#left)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside clipped backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside clipped backdrop = %#v, want unmodified lime", got)
	}
}

func TestBackgroundCaptureUsesFinalMaskContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<mask id="left" maskUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" mask-type="alpha">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</mask>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="blue" mask="url(#left)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside masked backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside masked backdrop = %#v, want unmodified lime", got)
	}
}

func TestBackgroundCaptureUsesFinalNestedSVGViewportContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs><filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" overflow="hidden">
			<rect x="0" y="0" width="4" height="2" fill="blue"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside nested viewport backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside nested viewport backdrop = %#v, want unmodified lime", got)
	}
}


func TestBackgroundCaptureUsesFinalFilterOutput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="flood"><feFlood flood-color="blue"/></filter>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#flood)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside filtered backdrop = %#v, want opaque black", got)
	}
}

func TestBackgroundCaptureIncludesUseInstanceContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<rect id="paint" x="0" y="0" width="4" height="2" fill="blue"/>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<use href="#paint"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside use backdrop = %#v, want opaque black", got)
	}
}

func TestBackgroundCaptureIncludesPatternPaintContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="2">
			<rect x="0" y="0" width="4" height="2" fill="blue"/>
		</pattern>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside Pattern backdrop = %#v, want opaque black", got)
	}
}


func TestNestedNewScopePublishesFinalContributionToAncestorOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="alpha"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<g enable-background="new">
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5"/>
		</g>
		<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#alpha)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("pixel alpha after nested contribution = %d, want 192 (one 50%% contribution plus one 50%% filtered contribution)", got)
	}
}


func TestBackgroundCaptureFailureRollsBackPixelsAndTemporarySurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	backdrop, releaseBackdrop, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate backdrop: %v", err)
	}
	defer releaseBackdrop()
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	owner := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	budget.background = owner
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	beforeDestination := dst.RGBAAt(0, 0)
	beforeBackdrop := backdrop.RGBAAt(0, 0)
	beforeUsedPixels := budget.usedPixels
	beforeCaptureOwner := budget.backgroundCaptureOwner

	badNode := &svgNode{name: "unsupportedBackgroundCaptureFixture"}
	err = renderNodeWithBackgroundCapture(
		dst, badNode, svgStyle{}, identity(),
		nil, nil, nil, nil, nil, budget,
	)
	if err == nil {
		t.Fatal("invalid child unexpectedly rendered successfully")
	}
	if got := dst.RGBAAt(0, 0); got != beforeDestination {
		t.Fatalf("destination changed after failed capture: %#v, want %#v", got, beforeDestination)
	}
	if got := backdrop.RGBAAt(0, 0); got != beforeBackdrop {
		t.Fatalf("backdrop changed after failed capture: %#v, want %#v", got, beforeBackdrop)
	}
	if budget.usedPixels != beforeUsedPixels {
		t.Fatalf("temporary surface budget after failed capture = %d, want %d", budget.usedPixels, beforeUsedPixels)
	}
	if budget.backgroundCaptureOwner != beforeCaptureOwner {
		t.Fatalf("capture owner after failed render = %p, want %p", budget.backgroundCaptureOwner, beforeCaptureOwner)
	}
}


func TestNestedBackgroundCaptureErrorRestoresScopeAndBudget(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	backdrop, releaseBackdrop, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate outer backdrop: %v", err)
	}
	defer releaseBackdrop()
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	outer := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	budget.background = outer
	dst := image.NewRGBA(bounds)
	beforeUsedPixels := budget.usedPixels
	beforeCaptureOwner := budget.backgroundCaptureOwner
	badChild := &svgNode{name: "unsupportedNestedBackgroundCaptureFixture"}
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new", "opacity": "0.5"},
		children: []*svgNode{badChild},
	}
	err = renderNodeWithBackgroundCapture(
		dst, group, svgStyle{}, identity(),
		nil, nil, nil, nil, nil, budget,
	)
	if err == nil {
		t.Fatal("nested invalid child unexpectedly rendered successfully")
	}
	if budget.background != outer {
		t.Fatalf("background scope after nested failure = %p, want outer scope %p", budget.background, outer)
	}
	if budget.backgroundCaptureOwner != beforeCaptureOwner {
		t.Fatalf("capture owner after nested failure = %p, want %p", budget.backgroundCaptureOwner, beforeCaptureOwner)
	}
	if budget.usedPixels != beforeUsedPixels {
		t.Fatalf("temporary surface budget after nested failure = %d, want %d", budget.usedPixels, beforeUsedPixels)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("outer backdrop mutated by failed nested render: %#v", got)
	}
}


func TestNestedGroupFilterPublishesCompletedBackgroundDependentOutput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="nested">
			<feFlood flood-color="blue" result="paint"/>
			<feBlend in="paint" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<filter id="observe">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red"/>
		<g filter="url(#nested)">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</g>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#observe)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel after nested group filter publication = %#v, want opaque black", got)
	}
}


func TestNestedGroupFilterCanReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="mask-by-backdrop">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
		<g filter="url(#mask-by-backdrop)">
			<rect x="0" y="0" width="2" height="2" fill="red"/>
		</g>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("pixel alpha after nested group BackgroundAlpha filter = %d, want 192 (half-alpha backdrop plus half-alpha filtered group)", got)
	}
}


func TestBackgroundCaptureUsesFinalFilterMaskAndClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<clipPath id="left-clip"><rect x="0" y="0" width="3" height="2"/></clipPath>
		<mask id="left-mask" maskUnits="userSpaceOnUse" x="0" y="0" width="4" height="2" mask-type="alpha">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</mask>
		<filter id="paint-blue"><feFlood flood-color="blue"/></filter>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#paint-blue)" mask="url(#left-mask)" clip-path="url(#left-clip)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#observe)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside filter/mask/clip intersection = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(2, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside mask but inside clip = %#v, want unmodified lime", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside clip = %#v, want unmodified lime", got)
	}
}

// Consolidated from background_filter_inputs_test.go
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

func TestActiveBackgroundFrameUnavailableInnerNewScopeBlocksAncestor(t *testing.T) {
	outerSurface := image.NewRGBA(image.Rect(0, 0, 1, 1))
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: outerSurface,
	}
	inner := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: false,
	}
	budget := &temporarySurfaceBudget{background: inner}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("active background frame = %#v, want nil; unavailable inner new scope must block ancestor", got)
	}
}

func TestSeedNestedBackgroundScopeDoesNotCrossUnavailableNewAncestor(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: outerSurface,
	}
	unavailable := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: false,
	}
	inner := &backgroundContext{parent: unavailable, mode: enableBackgroundNew, available: true}
	budget := &temporarySurfaceBudget{background: inner}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		t.Fatalf("seed nested background scope: %v", err)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("nested backdrop crossed unavailable new ancestor = %#v, want transparent black", got)
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels after seeding = %d, want 1", budget.usedPixels)
	}
	if inner.generation != 1 {
		t.Fatalf("nested Background generation = %d, want 1", inner.generation)
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("ancestor backdrop mutated = %#v, want original opaque red", got)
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

func TestSeedNestedBackgroundScopeDoesNotSkipNearestUninitializedNewScope(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	for _, tc := range []struct {
		name      string
		available bool
	}{
		{name: "unavailable", available: false},
		{name: "available_without_surface", available: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outerSurface := image.NewRGBA(bounds)
			outerSurface.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			outer := &backgroundContext{
				mode: enableBackgroundNew, available: true, surface: outerSurface,
			}
			middle := &backgroundContext{
				parent: outer, mode: enableBackgroundNew, available: tc.available,
			}
			inner := &backgroundContext{
				parent: middle, mode: enableBackgroundNew, available: true,
			}
			dst := image.NewRGBA(bounds)
			dst.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
			budget := &temporarySurfaceBudget{background: inner}
			if err := budget.seedCurrentBackgroundScope(dst); err != nil {
				t.Fatalf("seed nested scope behind nearest new boundary: %v", err)
			}
			defer inner.release()
			for x := 0; x < bounds.Dx(); x++ {
				if got := inner.surface.RGBAAt(x, 0); got != (color.RGBA{}) {
					t.Errorf("inner backdrop pixel %d = %#v, want transparent; nearest ancestor new scope blocks older canvases", x, got)
				}
			}
			if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("outer backdrop mutated while seeding isolated inner scope: %#v", got)
			}
		})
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


func TestFilterBackgroundAlphaOutsideNewScopeIsTransparentAtOrigin(t *testing.T) {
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
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 148, B: 117, A: 224}) {
		t.Fatalf("chained backdrop filter pixel = %#v, want alpha-aware multiply result (148, 0, 117, 224)", got)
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
	// image.RGBA stores premultiplied channels: the 1/3 red and 2/3 blue
	// blend at alpha 192 is stored as red=64 and blue=128.
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 64, G: 0, B: 128, A: 192}) {
		t.Fatalf("nested ancestor-alpha composite = %#v, want premultiplied red/blue blend with alpha 192", got)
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
	budget := &temporarySurfaceBudget{}
	snapshot, release, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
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
	if got, want := budget.usedPixels, int64(2); got != want {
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

	// RGBAAt exposes premultiplied channels; fully saturated red at alpha 192 stores R=192.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{R: 192, A: 192}); got != want {
		t.Fatalf("pixel inside BackgroundImage named-result subregion = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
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

	// The result is composited over the existing half-alpha red backdrop;
	// the final premultiplied red channel equals the resulting alpha.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{R: 160, A: 160}); got != want {
		t.Fatalf("pixel inside dual-input primitive subregion = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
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
				t.Errorf("pixel (%d,%d) = %#v, want untouched outer red %#v; unavailable BackgroundImage must not expose ancestor backdrop", x, y, got, want)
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
				t.Errorf("pixel (%d,%d) = %#v, want untouched outer red %#v; unavailable BackgroundAlpha must not expose ancestor backdrop", x, y, got, want)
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
	for _, node := range []*svgNode{filter, target, root} { markBackgroundTestSVGNamespaces(node) }
	if containerHasDescendantBackgroundFilter(root, ids) {
		t.Fatal("present empty href must suppress xlink:href fallback during background dependency traversal")
	}
	root.children[0].attrs = map[string]string{"xlink:href": "#target"}
	if !containerHasDescendantBackgroundFilter(root, ids) {
		t.Fatal("xlink:href must be used when the SVG 2 href attribute is absent")
	}
}

// Consolidated from background_filter_mask_clip_budget_retry_test.go
func TestBackgroundFilterBudgetFailureUnwindsNestedMaskClipScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "1", "height": "1",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "budget-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "1", "height": "1",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1", "fill": "white"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "budget-clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "lime",
			"filter": "url(#budget-filter)",
			"mask": "url(#budget-mask)",
			"clip-path": "url(#budget-clip)",
		},
	}
	ids := map[string]*svgNode{
		"budget-filter": filter,
		"budget-mask": mask,
		"budget-clip": clip,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 1, viewportHeight: 1,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	// The outer ClipPath layer and the Mask's target/content layers consume
	// three pixels. Leave no capacity for the Filter's SourceGraphic surface:
	// its allocation is the first one that must fail, while both outer scopes
	// are active.
	baseline := int64(maxTemporarySurfacePixels) - 3
	releaseReservation, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested Mask/ClipPath Background Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after nested Filter budget failure = %#v, want transparent (failed child must not publish partial output)", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested Filter budget failure changed the caller's Background context")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation after release = %d, want 0", budget.usedPixels)
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask/ClipPath Background Filter retry after budget recovery = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Filter retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask/ClipPath Filter retry produced no visible output")
	}
}

// Consolidated from background_filter_mask_sibling_failure_transaction_test.go
func TestBackgroundFilterMaskFailurePreservesCompletedSiblingForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	parent := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{
		background: parent,
		viewportWidth: 3,
		viewportHeight: 2,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	first := &svgNode{name: "rect", attrs: map[string]string{
		"x": "1", "y": "0", "width": "1", "height": "1", "fill": "red",
	}}
	// Use the same destination for both siblings so the completed first
	// contribution is observable and must survive a later effect failure.
	dst := image.NewRGBA(bounds)
	if err := renderNodeWithBackgroundCapture(dst, first, base, identity(),
		nil, nil, nil, make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render first completed sibling: %v", err)
	}
	firstVisible := append([]byte(nil), dst.Pix...)
	if parent.surface == nil {
		t.Fatal("first sibling did not publish a Background surface")
	}
	firstBackdrop := append([]byte(nil), parent.surface.Pix...)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "transaction-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "3", "height": "2",
		},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "3", "height": "2", "fill": "white",
		}}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "transaction-clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "1", "width": "2", "height": "2",
		}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "1", "width": "2", "height": "2", "fill": "lime",
		"filter": "url(#transaction-filter)",
		"mask": "url(#transaction-mask)",
		"clip-path": "url(#transaction-clip)",
	}}
	ids := map[string]*svgNode{
		"transaction-filter": filter,
		"transaction-mask": mask,
		"transaction-clip": clip,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNodeWithBackgroundCapture(dst, target, base, identity(),
		nil, nil, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("second sibling Filter/Mask failure = %v, want ErrUnsupportedElement", err)
	}
	if !bytes.Equal(dst.Pix, firstVisible) {
		t.Fatal("failed Filter/Mask sibling changed the already-published visible sibling")
	}
	if !bytes.Equal(parent.surface.Pix, firstBackdrop) {
		t.Fatal("failed Filter/Mask sibling changed the completed Background snapshot")
	}
	if budget.background != parent {
		t.Fatal("failed Filter/Mask sibling changed the active Background frame")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("temporary pixels after failed sibling = %d, want retained Background surface %d",
			budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("effect/reference stacks after failure: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}

	filter.children = filter.children[:1]
	if err := renderNodeWithBackgroundCapture(dst, target, base, identity(),
		nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("retry Filter/Mask sibling after repairing primitive: %v", err)
	}
	if budget.background != parent {
		t.Fatal("successful Filter/Mask retry changed the active Background frame")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("temporary pixels after successful retry = %d, want retained Background surface %d",
			budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("effect/reference stacks after retry: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if got, want := dst.RGBAAt(1, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("successful Filter/Mask retry output = %#v, want %#v", got, want)
	}
	if got := parent.surface.RGBAAt(1, 0); got.G < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("successful retry was not published to the parent Background surface: %#v", got)
	}
	parent.release()
	parent.release = nil
	parent.surface = nil
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after final Background cleanup = %d, want 0", budget.usedPixels)
	}
}

// Consolidated from background_image_filter_mask_region_composition_test.go
func TestBackgroundImageFilterRegionAndPostFilterMaskComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-image">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-image)" mask="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage filter with post-filter alpha mask: %v", err)
	}

	// BackgroundImage supplies the half-alpha red backdrop to multiply.
	// The independent mask admits only x=[2,4), while the explicit
	// background region is x=[2,6), y=[2,6). With opaque blue SourceGraphic,
	// the default linearRGB multiply result is encoded as blue=187, alpha=255.
	if got, want := dst.RGBAAt(3, 3), (color.RGBA{B: 187, A: 255}); got != want {
		t.Fatalf("pixel inside background region and mask = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{5, 3}, {1, 3}, {7, 7}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
			t.Errorf("pixel outside background-region/mask intersection (%d,%d) = %#v, want prior half-alpha red backdrop %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_image_region_mask_intersection_test.go
func TestBackgroundImageRegionWithIndependentPostFilterMask(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="right-half" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="blend-background-image" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 2">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#blend-background-image)" mask="url(#right-half)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage region with independent alpha Mask: %v", err)
	}

	// The filter output region follows the 2x2 BackgroundImage capture region,
	// while the independent Mask covers columns 1-2. Only column 1 is in both.
	// The default linearRGB feBlend result for opaque blue over half-alpha red
	// is blue=187 with opaque alpha; the mask does not reduce that pixel's alpha.
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 {
				if got != (color.RGBA{B: 187, A: 255}) {
					t.Errorf("intersection pixel (%d,%d) = %#v, want opaque-range multiply result", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 128, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_image_repeated_lookup_cache_test.go
func TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic",
				"operator": "in", "result": "first-image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-image-read", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-gated-image",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "alpha-gated-image",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}
	tests := []struct {
		name       string
		primitiveN int
		want       color.RGBA
	}{
		{name: "first BackgroundImage read", primitiveN: 1, want: color.RGBA{R: 100, G: 20, B: 40, A: 128}},
		{name: "BackgroundAlpha gates named result", primitiveN: 2, want: color.RGBA{R: 50, G: 10, B: 20, A: 64}},
		{name: "repeated BackgroundImage read", primitiveN: 3, want: color.RGBA{R: 25, G: 5, B: 10, A: 32}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backdrop := image.NewRGBA(bounds)
			backdrop.SetRGBA(0, 0, color.RGBA{R: 100, G: 20, B: 40, A: 128})
			backdropPixels := append([]byte(nil), backdrop.Pix...)
			background := &backgroundContext{
				mode: enableBackgroundNew, available: true, surface: backdrop,
			}
			// SourceGraphic, one derived BackgroundAlpha materialization, and
			// the requested primitive outputs fit within this shared peak.
			// BackgroundImage reads borrow the immutable backdrop.
			baseline := int64(maxTemporarySurfacePixels) - 20
			budget := &temporarySurfaceBudget{
				background: background,
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			filterCopy := *filter
			filterCopy.children = filter.children[:tt.primitiveN]
			if got := activeBackgroundFrame(budget); got != background {
				t.Fatalf("active Background frame = %p, want configured frame %p", got, background)
			}
			primary, planErr := svgFilterPrimaryPrimitiveIndices(&filterCopy)
			if planErr != nil {
				t.Fatalf("build primary filter dependency graph: %v", planErr)
			}
			plan, planErr := svgFilterDependencyPlan(&filterCopy)
			if planErr != nil {
				t.Fatalf("build filter dependency plan: %v", planErr)
			}
			usesPrimaryBackgroundImage := false
			usesPrimarySourceGraphic := false
			for _, dependency := range plan {
				if !primary[dependency.PrimitiveIndex] {
					continue
				}
				usesPrimaryBackgroundImage = usesPrimaryBackgroundImage || dependency.InputName == "BackgroundImage"
				usesPrimarySourceGraphic = usesPrimarySourceGraphic || dependency.InputName == "SourceGraphic"
			}
			if !usesPrimaryBackgroundImage || !usesPrimarySourceGraphic {
				t.Fatalf("primary dependency graph misses required inputs: BackgroundImage=%t SourceGraphic=%t plan=%+v primary=%v",
					usesPrimaryBackgroundImage, usesPrimarySourceGraphic, plan, primary)
			}
			if !filterNeedsSourceGraphic(&filterCopy) {
				t.Fatal("filter dependency analysis did not request SourceGraphic")
			}
			// Verify the exact target subtree independently of filter execution.
			// This distinguishes an empty SourceGraphic from a missing backdrop
			// input or a later primitive/compositor failure.
			sourceProbe, releaseSourceProbe, allocErr := budget.allocate(bounds)
			if allocErr != nil {
				t.Fatalf("allocate SourceGraphic probe: %v", allocErr)
			}
			// Use the renderer's normal initial inherited style. A zero-value
			// svgStyle has zero opacity/fill-opacity and is not a valid SVG root
			// style; it would make otherwise opaque SourceGraphic geometry
			// transparent in this direct renderNode probe.
			targetStyle := inheritedSVGStyleForNode(target)
			renderErr := renderNode(sourceProbe, target, targetStyle, identity(), nil, nil,
				map[string]*svgNode{}, make(map[string]bool), make(map[string]bool), budget)
			sourceProbePixel := sourceProbe.RGBAAt(0, 0)
			releaseSourceProbe()
			if renderErr != nil {
				t.Fatalf("render SourceGraphic probe: %v", renderErr)
			}
			if sourceProbePixel.A != 255 {
				t.Fatalf("independent SourceGraphic probe pixel = %#v, want opaque target geometry", sourceProbePixel)
			}
			dst := image.NewRGBA(bounds)
			if err := applySVGFilter(dst, target, targetStyle, identity(), nil, nil,
				map[string]*svgNode{"repeated-image": &filterCopy}, make(map[string]bool),
				make(map[string]bool), budget, "repeated-image"); err != nil {
				t.Fatalf("filter through %d primitive(s): %v", tt.primitiveN, err)
			}
			if got := dst.RGBAAt(0, 0); got != tt.want {
				t.Fatalf("output after %d primitive(s) = %#v, want %#v", tt.primitiveN, got, tt.want)
			}
			if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
				t.Fatal("BackgroundImage lookup mutated or replaced the caller backdrop")
			}
			if budget.usedPixels != baseline {
				t.Fatalf("temporary pixels after filter = %d, want baseline %d", budget.usedPixels, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after filter = %v, want empty", budget.filterStack)
			}
		})
	}
}

// Consolidated from background_image_snapshot_failure_retry_refresh_test.go
func TestBackgroundImageSnapshotIsRestoredAndRefreshedAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic", "operator": "in", "result": "first-image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-image-read", "in2": "SourceGraphic", "operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic and the first primitive output each reserve four pixels;
	// the dependent second output must exceed the remaining budget. The
	// explicit result edge keeps both primitives in the primary dependency tree.
	baseline := int64(maxTemporarySurfacePixels) - 8
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 13, B: 19, A: 23})
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, inheritedSVGStyleForNode(target), identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first filter evaluation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed evaluation = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, destinationBefore) {
		t.Fatalf("destination changed after failed BackgroundImage filter: got %v, want %v", dst.Pix, destinationBefore)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
		t.Fatal("failed BackgroundImage filter mutated the caller backdrop or replaced its background context")
	}

	// A retry in the same scope must observe the changed BackgroundImage,
	// rather than retaining any state from the failed invocation. Keep the
	// complete two-primitive dependency chain: truncating the consumer would
	// leave the named first result disconnected, so it would no longer execute.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	backdropBeforeRetry := append([]byte(nil), backdrop.Pix...)
	budget.usedPixels = baseline - 4 // make room for the second primitive on retry
	if err := applySVGFilter(dst, target, inheritedSVGStyleForNode(target), identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
		t.Fatalf("retry after changing backdrop: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("retry output = %#v, want refreshed BackgroundImage %#v", got, want)
	}
	if budget.usedPixels != baseline-4 {
		t.Fatalf("temporary pixels after successful retry = %d, want retained baseline %d", budget.usedPixels, baseline-4)
	}
	budget.usedPixels = baseline
	if !bytes.Equal(backdrop.Pix, backdropBeforeRetry) || budget.background != background {
		t.Fatal("successful BackgroundImage retry mutated the caller backdrop or replaced its background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after retry: filter=%v feImage=%v, want empty", budget.filterStack, useStack)
	}
}

// Consolidated from background_inputs_filter_mask_clip_composition_test.go
func TestBackgroundInputsFilterRegionMaskAndClipComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
			<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-strip" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
		<clipPath id="right-strip">
			<rect x="3" y="2" width="2" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-chain)" mask="url(#middle-strip)"
			clip-path="url(#right-strip)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundAlpha/BackgroundImage Filter with Mask and ClipPath: %v", err)
	}

	// The backdrop region is [2,6)x[2,6), the alpha Mask is
	// [2,4)x[2,6), and the ClipPath is [3,5)x[2,6). Only
	// x=[3,4), y=[2,6) belongs to all three regions. The expected
	// color includes feBlend's alpha-aware multiply result and the final
	// source-over composition with the previously painted half-alpha red.
	if got, want := dst.RGBAAt(3, 3), (color.RGBA{R: 148, B: 117, A: 224}); got != want {
		t.Fatalf("pixel in background/Mask/ClipPath intersection = %#v, want %#v", got, want)
	}
	// These points independently exercise Mask-only, ClipPath-only,
	// background-region-only, and outside-all coverage.
	for _, point := range [][2]int{{2, 3}, {4, 3}, {5, 3}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, A: 128}); got != want {
			t.Errorf("pixel outside combined coverage (%d,%d) = %#v, want unchanged backdrop %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_invalid_nested_new_sibling_image_snapshot_test.go
func TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-image">
				<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-image)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested invalid new BackgroundImage fixture: %v", err)
	}

	// The completed nested group must be published to the outer new scope
	// before the following sibling reads BackgroundImage. The captured
	// backdrop has approximately 192 alpha; compositing that filtered result
	// over the same backdrop yields approximately 239. Without publication,
	// the output would retain only the original half-alpha red backdrop.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after nested group BackgroundImage publication", got)
	}
}

// Consolidated from background_invalid_nested_new_sibling_snapshot_test.go
func TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested invalid new backdrop fixture: %v", err)
	}

	// The completed nested group (green over half-alpha red) must be
	// published to the outer new scope before the blue sibling evaluates
	// BackgroundAlpha. The resulting backdrop alpha is about 192; masking
	// the blue source by it and compositing over that backdrop yields about
	// 239. If the nested group is omitted from the outer snapshot, the result
	// is about 224 instead.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after nested group publication", got)
	}
}

// Consolidated from background_lighting_unavailable_nearest_new_scope_test.go
// Lighting must observe the nearest new Background scope, even when that
// scope's explicit region is empty. It must not fall through to an available
// ancestor backdrop while evaluating an feImage-referenced target.
func TestNestedFeImageLightingDoesNotFallBackPastUnavailableNearestNewScope(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{
			name: "diffuse",
			markup: `<feDiffuseLighting in="BackgroundAlpha" surfaceScale="1" diffuseConstant="1" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`,
		},
		{
			name: "specular",
			markup: `<feSpecularLighting in="BackgroundAlpha" surfaceScale="1" specularConstant="1" specularExponent="4" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`,
		},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			render := func(t *testing.T, filterReferencedTarget bool) *image.RGBA {
				t.Helper()
				innerFilter, innerFilterRef := "", ""
				if filterReferencedTarget {
					innerFilter = `<filter id="inner-lighting">
						` + primitive.markup + `
						<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
						<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
					</filter>`
					innerFilterRef = `filter="url(#inner-lighting)"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
					<defs>
						` + innerFilter + `
						<filter id="outer-feimage"><feImage href="#nested-target" x="0" y="0" width="2" height="1"/></filter>
						<rect id="nested-target" width="2" height="1" fill="lime" ` + innerFilterRef + `/>
					</defs>
					<g enable-background="new">
						<rect width="2" height="1" fill="red"/>
						<g enable-background="new 0 0 0 1">
							<rect width="2" height="1" fill="blue" filter="url(#outer-feimage)"/>
						</g>
					</g>
				</svg>`
				dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
				if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
					t.Fatalf("render nested feImage %s Lighting fixture (referenced filter=%t): %v", primitive.name, filterReferencedTarget, err)
				}
				return dst
			}

			withLighting := render(t, true)
			withoutLighting := render(t, false)
			for x := 0; x < 2; x++ {
				if got, want := withLighting.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
					t.Errorf("pixel (%d,0) with nested %s backdrop reads = %#v, want untouched outer red %#v", x, primitive.name, got, want)
				}
				if got := withoutLighting.RGBAAt(x, 0); got == (color.RGBA{R: 255, A: 255}) {
					t.Errorf("pixel (%d,0) without nested target filter = %#v, want visible referenced lime image", x, got)
				}
			}
		})
	}
}

// Consolidated from background_mask_content_clip_combined_background_failure_retry_test.go
func TestMaskContentClipPathCombinedBackgroundFilterFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
			{name: "feUnsupported"},
		},
	}
	maskContentClip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{
			"id": "mask-content-clip", "clipPathUnits": "userSpaceOnUse",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "0", "width": "1", "height": "2"},
		}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "combined-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"clip-path": "url(#mask-content-clip)",
				"filter": "url(#combined-mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#combined-mask)",
		},
	}
	ids := map[string]*svgNode{
		"combined-mask": mask,
		"combined-mask-filter": maskFilter,
		"mask-content-clip": maskContentClip,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Mask-content ClipPath combined-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed Mask-content ClipPath Filter changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("failed Mask-content ClipPath Filter mutated backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content ClipPath Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Mask-content ClipPath Filter failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same graph and state.
	maskFilter.children = maskFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content ClipPath combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content ClipPath Filter retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Mask-content ClipPath Filter retry mutated backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content ClipPath Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Mask-content ClipPath Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(1, 0).A; got == 0 {
		t.Fatal("successful Mask-content ClipPath Filter retry produced no visible clipped output")
	}
	if got := dst.RGBAAt(0, 0).A; got != 0 {
		t.Fatalf("successful Mask-content ClipPath Filter retry escaped clipped mask-content area: alpha=%d, want 0", got)
	}
}

// Consolidated from background_mask_content_combined_background_budget_retry_test.go
func TestMaskContentCombinedBackgroundFilterPixelBudgetFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "budget-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#budget-mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#budget-mask)",
		},
	}
	ids := map[string]*svgNode{
		"budget-mask":        mask,
		"budget-mask-filter": maskFilter,
	}
	// Mask evaluation reserves two full destination-sized surfaces before
	// rendering its content. Leave room for exactly those two 2x2 surfaces;
	// the Mask child's Filter must then fail when it requests its first
	// temporary surface.
	baseline := int64(maxTemporarySurfacePixels) - 2*int64(bounds.Dx()*bounds.Dy())
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("Mask-content combined-background Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after Mask-content Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("Mask-content Filter budget failure changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("Mask-content Filter budget failure mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after Mask-content Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Restore capacity and retry the exact same node graph and state.
	budget.usedPixels = 0
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content combined-background Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content Filter retry changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Mask-content Filter retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after budget recovery retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful Mask-content combined-background Filter retry produced no visible output")
	}
}

// Consolidated from background_mask_content_combined_background_failure_retry_test.go
func TestMaskContentCombinedBackgroundInputsFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "combined-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#combined-mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#combined-mask)",
		},
	}
	ids := map[string]*svgNode{
		"combined-mask":        mask,
		"combined-mask-filter": maskFilter,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Mask-content combined BackgroundAlpha/BackgroundImage Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed combined-input Mask Filter changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("failed combined-input Mask Filter mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after combined-input Mask Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after combined-input failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same graph and state.
	maskFilter.children = maskFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("combined-input Mask Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful combined-input Mask Filter retry changed the caller's Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful combined-input Mask Filter retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after combined-input retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after combined-input retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful combined-input Mask Filter retry produced no visible output")
	}
}

// Consolidated from background_mask_content_filter_failure_retry_test.go
func TestMaskContentBackgroundFilterFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	maskFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "background-masked",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "content-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#mask-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#content-mask)",
		},
	}
	ids := map[string]*svgNode{
		"content-mask": mask,
		"mask-filter":  maskFilter,
	}
	budget := &temporarySurfaceBudget{
		background:  background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Mask-content BackgroundAlpha Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after Mask-content Filter failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("failed Mask-content Filter changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("recursion state after Mask-content Filter failure: mask=%v filter=%v",
			budget.maskStack, budget.filterStack)
	}
	if len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("reference state after Mask-content Filter failure: use=%v clip=%v",
			useStack, clipStack)
	}

	// Remove only the injected unsupported primitive and retry the same
	// target, Mask, Filter, recursion maps, and temporary-surface budget.
	maskFilter.children = maskFilter.children[:1]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("Mask-content BackgroundAlpha Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful Mask-content Filter retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Mask-content Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("reference state after retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful Mask-content Filter retry produced no visible output")
	}
}

// Consolidated from background_mixed_new_accumulate_feimage_outer_failure_cleanup_test.go
func TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure(t *testing.T) {
	// Keep the allocation and Pattern-cache diagnostics self-contained: callers
	// only need to run this focused test, without shell environment setup.
	t.Setenv("GO_SVG_TEMP_PIXEL_TRACE", "1")
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "feimage")

	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdrop := []color.RGBA{
		{R: 255, G: 13, B: 29, A: 128}, {R: 17, G: 255, B: 31, A: 96},
		{R: 43, G: 59, B: 255, A: 192}, {R: 71, G: 83, B: 97, A: 224},
	}
	for i, pixel := range originalBackdrop {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	root := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "1", "height": "1",
	}, children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundImage", "mode": "multiply"}},
	}}
	middleFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{
			"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2", "result": "nested",
		}},
		{name: "feFlood", attrs: map[string]string{"flood-color": "blue", "result": "flood-a"}},
		{name: "feComposite", attrs: map[string]string{
			"in": "nested", "in2": "flood-a", "operator": "over", "result": "mixed-a",
		}},
		{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "flood-b"}},
		{name: "feBlend", attrs: map[string]string{
			"in": "mixed-a", "in2": "flood-b", "mode": "multiply",
			"color-interpolation-filters": "linearRGB",
		}},
	}}
	innerTarget := &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "lime", "filter": "url(#inner)"}}
	middleTarget := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)"}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// Reserve room for the nested feImage chain to finish and force failure
	// only when the outer Filter reaches its final linearRGB feBlend allocation.
	baseline := int64(maxTemporarySurfacePixels) - 27
	budget := &temporarySurfaceBudget{background: root, usedPixels: baseline, filterStack: make(map[string]bool)}
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	restoreInnerAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	innerAccumulate := budget.background
	if innerAccumulate == nil || innerAccumulate.parent != nestedNew ||
		nestedNew == nil || nestedNew.parent != accumulate ||
		accumulate == nil || accumulate.parent != root {
		t.Fatal("mixed new/accumulate fixture did not establish the expected parent chain")
	}

	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59}}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)
	apply := func() error {
		return applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, make(map[string]bool), budget, "outer")
	}
	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("outer-stage failure = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalDestination {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}
	if budget.background != innerAccumulate {
		t.Fatal("nested feImage failure did not restore the caller's innermost accumulate frame")
	}
	if budget.usedPixels != baseline || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("failure cleanup: reserved=%d filter=%v feImage=%v", budget.usedPixels, budget.filterStack, useStack)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("root backdrop pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}

	// Remove the outer failure and retry while the same mixed scope chain is
	// active; then unwind each caller-owned frame and verify exact restoration.
	outerFilter.children = outerFilter.children[:1]
	if err := apply(); err != nil {
		var backgroundFrames []string
		for frame := budget.background; frame != nil; frame = frame.parent {
			surfaceBounds := image.Rectangle{}
			if frame.surface != nil {
				surfaceBounds = frame.surface.Bounds()
			}
			backgroundFrames = append(backgroundFrames, fmt.Sprintf(
				"%p(mode=%d,available=%t,generation=%d,surface=%v,restorePending=%t)",
				frame, frame.mode, frame.available, frame.generation, surfaceBounds, frame.restorePending,
			))
		}
		t.Fatalf("retry with mixed scopes active: %v; temporaryPixels=%d baseline=%d backgroundFrames=%v filterStack=%v feImageStack=%v",
			err, budget.usedPixels, baseline, backgroundFrames, budget.filterStack, useStack)
	}
	if budget.background != innerAccumulate || budget.usedPixels != baseline ||
		len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("retry state: background=%p want=%p reserved=%d filter=%v feImage=%v",
			budget.background, innerAccumulate, budget.usedPixels, budget.filterStack, useStack)
	}

	restoreInnerAccumulate()
	if budget.background != nestedNew {
		t.Fatal("popping inner accumulate did not restore nested new")
	}
	restoreNew()
	if budget.background != accumulate {
		t.Fatal("popping nested new did not restore outer accumulate")
	}
	restoreAccumulate()
	if budget.background != root {
		t.Fatal("popping outer accumulate did not restore root Background")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("scope unwind changed caller-owned temporary baseline: got %d want %d", budget.usedPixels, baseline)
	}
}

// Consolidated from background_mixed_scope_feimage_failure_pattern_cache_test.go
func TestRenderFeImageFragmentNeverPublishesNestedBackdropWrites(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	for _, tc := range []struct {
		name string
		renderErr error
	}{
		{name: "successful fragment"},
		{name: "failed fragment", renderErr: ErrUnsupportedElement},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{
				viewportWidth: 1, viewportHeight: 1,
				filterStack: make(map[string]bool),
			}
			restoreOwner := budget.pushBackgroundScope(enableBackground{
				mode: enableBackgroundNew, regionValid: true,
			})
			defer restoreOwner()
			owner := budget.background
			if err := budget.ensureBackgroundSurface(bounds); err != nil {
				t.Fatalf("allocate caller backdrop: %v", err)
			}
			owner.surface.SetRGBA(0, 0, color.RGBA{R: 80, G: 20, A: 128})
			before := owner.surface.RGBAAt(0, 0)
			usedBefore := budget.usedPixels

			nestedLayer := image.NewRGBA(bounds)
			nestedLayer.SetRGBA(0, 0, color.RGBA{B: 200, A: 200})
			useStack := make(map[string]bool)
			err := renderFeImageFragment(image.NewRGBA(bounds), bounds, useStack,
				"nested-fragment", nil, func() error {
					budget.accumulateBackgroundSurface(nestedLayer, 1)
					if budget.background == owner {
						t.Fatal("nested feImage rendered directly into caller Background frame")
					}
					if got := budget.background.surface.RGBAAt(0, 0); got == before {
						t.Fatal("nested feImage did not write to its isolated snapshot")
					}
					return tc.renderErr
				}, budget)
			if !errors.Is(err, tc.renderErr) {
				t.Fatalf("renderFeImageFragment error = %v, want %v", err, tc.renderErr)
			}
			if budget.background != owner {
				t.Fatal("nested feImage did not restore caller Background frame")
			}
			if got := owner.surface.RGBAAt(0, 0); got != before {
				t.Fatalf("caller Background pixel changed from %#v to %#v", before, got)
			}
			if len(useStack) != 0 {
				t.Fatalf("feImage reference stack leaked: %v", useStack)
			}
			if budget.usedPixels != usedBefore {
				t.Fatalf("nested snapshot retained temporary pixels: got %d, want %d",
					budget.usedPixels, usedBefore)
			}
		})
	}
}


func TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	budget := &temporarySurfaceBudget{
		viewportWidth: 1, viewportHeight: 1,
		filterStack: make(map[string]bool),
	}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	defer restoreOwner()
	owner := budget.background
	baseline := budget.usedPixels
	cleanupCalls := 0

	err := renderFeImageFragment(
		image.NewRGBA(bounds), bounds, make(map[string]bool),
		"snapshot-cleanup-chain", nil,
		func() error {
			snapshot := budget.background
			if snapshot == nil || snapshot == owner {
				t.Fatal("feImage did not establish an isolated Background snapshot")
			}
			appendBackgroundAfterRestore(snapshot, func() {
				cleanupCalls++
			})
			return nil
		},
		budget,
	)
	if err != nil {
		t.Fatalf("renderFeImageFragment: %v", err)
	}
	if budget.background != owner {
		t.Fatalf("Background frame after feImage = %p, want owner %p", budget.background, owner)
	}
	if owner.surface != nil || owner.release != nil {
		t.Fatal("feImage did not roll back its lazily-created owner surface")
	}
	if cleanupCalls != 1 {
		t.Fatalf("additional snapshot cleanup calls = %d, want 1", cleanupCalls)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after feImage = %d, want %d", budget.usedPixels, baseline)
	}
}

func TestRenderFeImageFragmentPanicRestoresBackgroundAndReleasesSurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 1,
		filterStack: make(map[string]bool),
	}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	defer restoreOwner()
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate caller backdrop: %v", err)
	}
	owner.surface.SetRGBA(0, 0, color.RGBA{R: 70, A: 255})
	ownerPixel := owner.surface.RGBAAt(0, 0)
	ownerPixels := budget.usedPixels
	out, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage output: %v", err)
	}
	useStack := make(map[string]bool)

	func() {
		defer func() {
			if got := recover(); got != "nested render panic" {
				t.Fatalf("renderFeImageFragment panic = %v, want nested render panic", got)
			}
		}()
		_ = renderFeImageFragment(out, bounds, useStack, "panic-fragment", release,
			func() error {
				budget.accumulateBackgroundSurface(image.NewRGBA(bounds), 1)
				panic("nested render panic")
			}, budget)
	}()

	if budget.background != owner {
		t.Fatal("panic did not restore caller Background frame")
	}
	if got := owner.surface.RGBAAt(0, 0); got != ownerPixel {
		t.Fatalf("caller backdrop pixel after panic = %#v, want %#v", got, ownerPixel)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack leaked after panic: %v", useStack)
	}
	if budget.usedPixels != ownerPixels {
		t.Fatalf("temporary pixels after panic = %d, want caller baseline %d",
			budget.usedPixels, ownerPixels)
	}
}

func TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2, filterStack: make(map[string]bool)}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	root := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate root Background surface: %v", err)
	}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	rootPattern := newPattern("mixed-scope-root-cache", "red")
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	rootTile := rootPattern.contextualTile(targetBounds, identity(), nil)
	if rootTile == nil {
		t.Fatal("build root-scope contextual Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache state: cache=%p entries=%d pixels=%d", cache, len(cache.entries), cache.pixels)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new Background surface: %v", err)
	}
	nestedPattern := newPattern("mixed-scope-inner-cache", "blue")
	nestedTile := nestedPattern.contextualTile(targetBounds, identity(), nil)
	if nestedTile == nil || nestedTile == rootTile {
		t.Fatal("build independent nested-scope contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("nested cache state: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feUnsupported"}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	nestedTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage failure = %v, want ErrUnsupportedElement", err)
	}
	if budget.background != nestedNew {
		t.Fatal("nested feImage failure changed the caller's active new-scope frame")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("nested feImage failure damaged live Pattern cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	// The nested new scope is still active here, so asking the ancestor
	// Pattern to build/reuse a tile would correctly fail the active-scope key
	// check. Inspect the ancestor entry and fast path directly instead: the
	// failed feImage must not have evicted a still-live ancestor cache entry.
	rootEntryPreserved := false
	for key, entry := range cache.entries {
		if key.definitionID == rootPattern.definitionID+"|context|" && key.background == root && key.backgroundScope == root && key.backgroundGeneration == root.generation && entry.tile == rootTile {
			rootEntryPreserved = true
			break
		}
	}
	if !rootEntryPreserved || !rootPattern.lastContextValid || rootPattern.lastContextTile != rootTile ||
		rootPattern.lastContextCache != cache || rootPattern.lastContextBackground != root {
		var entryKeys strings.Builder
		for key, entry := range cache.entries {
			fmt.Fprintf(&entryKeys, " [id=%q background=%p scope=%p generation=%d tile=%p pixels=%d]",
				key.definitionID, key.background, key.backgroundScope, key.backgroundGeneration, entry.tile, entry.pixels)
		}
		t.Fatalf("failed nested feImage invalidated the still-live ancestor Pattern tile: entry=%v valid=%v tile=%p wantTile=%p cache=%p wantCache=%p background=%p wantBackground=%p scope=%p generation=%d fastOwners=%d entries=%d cachePixels=%d reserved=%d keys=%s",
			rootEntryPreserved, rootPattern.lastContextValid, rootPattern.lastContextTile, rootTile,
			rootPattern.lastContextCache, cache, rootPattern.lastContextBackground, root,
			rootPattern.lastContextBackgroundScope, rootPattern.lastContextBackgroundGeneration,
			len(cache.fastPatterns), len(cache.entries), cache.pixels, budget.usedPixels, entryKeys.String())
	}
	if got := nestedPattern.contextualTile(targetBounds, identity(), nil); got != nestedTile {
		t.Fatal("failed nested feImage invalidated the active nested-scope Pattern tile")
	}
	if budget.usedPixels != 16 || len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("Pattern cache reuse changed accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	restoreNew()
	if budget.background != accumulate {
		t.Fatal("nested new scope exit did not restore accumulate parent")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("nested scope exit retained inner cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if nestedPattern.lastContextTile != nil || nestedPattern.lastContextValid ||
		nestedPattern.lastContextCache != nil || nestedPattern.lastContextBackground != nil {
		t.Fatal("nested Pattern retained fast-path references after its scope exited")
	}
	restoreAccumulate()
	if budget.background != root {
		t.Fatal("accumulate scope exit did not restore root Background frame")
	}
	if got := rootPattern.contextualTile(targetBounds, identity(), nil); got != rootTile {
		t.Fatal("root Pattern cache entry was not reusable after nested failure and unwind")
	}
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked cache or surfaces: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Consolidated from background_multilevel_feimage_alpha_failure_cleanup_test.go
func TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry(t *testing.T) {
	// Keep nested Background and temporary-surface diagnostics self-contained.
	t.Setenv("GO_SVG_TEMP_PIXEL_TRACE", "1")
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "feimage")

	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdropPixels := []color.RGBA{
		{R: 255, G: 11, B: 19, A: 128},
		{R: 23, G: 255, B: 37, A: 96},
		{R: 41, G: 53, B: 255, A: 192},
		{R: 67, G: 79, B: 89, A: 224},
	}
	for i, pixel := range originalBackdropPixels {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			// Keep the first result independent of BackgroundAlpha. The second
			// primitive is the sole consumer, so removing it on retry also
			// removes the eager BackgroundAlpha surface allocation.
			{name: "feFlood", attrs: map[string]string{
				"flood-color": "lime", "result": "alpha-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-read", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	middleFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	innerTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	middleTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// Leave four pixels after the nested feImage outputs are reserved.
	// The first attempt spends those four pixels on BackgroundAlpha, so the
	// subsequent 4-pixel feFlood result must fail. Removing the sole
	// BackgroundAlpha consumer lets the same feFlood result fit on retry.
	baseline := int64(maxTemporarySurfacePixels) - 20
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalPixels := []color.RGBA{
		{R: 17, G: 31, B: 47, A: 63},
		{R: 71, G: 89, B: 107, A: 127},
		{R: 131, G: 149, B: 167, A: 191},
		{R: 193, G: 211, B: 229, A: 251},
	}
	for i, pixel := range originalPixels {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("multi-level nested filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalPixels {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failed nested filter = %#v, want original %#v", i%2, i/2, got, want)
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after multi-level failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after multi-level failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after multi-level failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after multi-level failure = %p, want original scope %p", budget.background, background)
	}
	for i, want := range originalBackdropPixels {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop snapshot pixel (%d,%d) after failed nested filter = %#v, want original %#v", i%2, i/2, got, want)
		}
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("multi-level nested filter retry after cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after multi-level retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after multi-level retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after multi-level retry = %p, want original scope %p", budget.background, background)
	}
	for i, want := range originalBackdropPixels {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop snapshot pixel (%d,%d) after nested filter retry = %#v, want original %#v", i%2, i/2, got, want)
		}
	}
}

// Consolidated from background_multilevel_feimage_background_image_snapshot_test.go
func TestMultiLevelFeImageBackgroundImageKeepsOuterBackdropSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="outer-backdrop-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundImage" operator="in"/>
			</filter>
			<rect id="inner-target" x="0" y="0" width="2" height="2" fill="lime" ` + func() string {
				if nestedFilter {
					return `filter="url(#inner-mask)"`
				}
				return ""
			}() + `/>
			<rect id="middle-target" x="0" y="0" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="url(#outer-backdrop-pattern)"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render multi-level feImage BackgroundImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			// The nested filter reduces the referenced image alpha to 128.
			// The outer filter must use the original half-alpha sibling as
			// BackgroundImage, not a backdrop modified by isolated feImage
			// rendering. The named middle-image result remains the foreground.
			if got := withNestedFilter.RGBAAt(x, y).A; got < 159 || got > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested BackgroundAlpha = %d, want approximately 160", x, y, got)
			}
			if got := withoutNestedFilter.RGBAAt(x, y).A; got < 191 || got > 193 {
				t.Fatalf("pixel (%d,%d) alpha without nested BackgroundAlpha = %d, want approximately 192", x, y, got)
			}
		}
	}
}

// Consolidated from background_multilevel_feimage_snapshot_isolation_test.go
func TestMultiLevelFeImageBackgroundAlphaKeepsOuterBackdropSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="outer-backdrop-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" x="0" y="0" width="2" height="2" fill="lime" ` + func() string {
				if nestedFilter {
					return `filter="url(#inner-mask)"`
				}
				return ""
			}() + `/>
			<rect id="middle-target" x="0" y="0" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="url(#outer-backdrop-pattern)"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render multi-level feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			// The inner BackgroundAlpha read intentionally changes the
			// referenced image's alpha from 255 to 128. The outer filter must
			// still read the original sibling backdrop (alpha 128), producing
			// alpha 64 before compositing over it (final alpha 160). Without
			// the inner filter, the outer result is alpha 128 (final alpha 192).
			if got := withNestedFilter.RGBAAt(x, y).A; got < 159 || got > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested BackgroundAlpha = %d, want approximately 160", x, y, got)
			}
			if got := withoutNestedFilter.RGBAAt(x, y).A; got < 191 || got > 193 {
				t.Fatalf("pixel (%d,%d) alpha without nested BackgroundAlpha = %d, want approximately 192", x, y, got)
			}
		}
	}
}

// Consolidated from background_multilevel_nested_feimage_backdrop_isolation_test.go
func TestMultilevelNestedFeImageBackdropScopesRemainIsolated(t *testing.T) {
	// Keep nested backdrop/surface diagnostics self-contained for this regression.
	t.Setenv("GO_SVG_TEMP_PIXEL_TRACE", "1")
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "feimage")

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="nested-scope-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-read-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="middle-compare-leaves">
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<filter id="outer-reference-middle">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="leaf-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#nested-scope-pattern)"
					filter="url(#leaf-read-alpha)"/>
			</g>
			<!-- The white rectangle seeds this group's Background buffer. Suppress its visible contribution when this group is referenced by feImage, while retaining its child pixels for nested BackgroundAlpha reads. -->
			<g id="middle-target" enable-background="new" opacity="0">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="green"
					filter="url(#middle-compare-leaves)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue"
				filter="url(#outer-reference-middle)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render multi-level nested feImage backdrop-isolation fixture: %v", err)
	}

	// The outer feImage enters the middle target; its Filter then evaluates
	// the same leaf target twice. Each leaf render reads BackgroundAlpha from
	// its own new scope and paints from the shared static Pattern. The XOR
	// must cancel, and neither nested level may alter the caller backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after multi-level nested feImage = %#v, want unchanged half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_multilevel_nested_feimage_dual_backdrop_reads_test.go
func TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated(t *testing.T) {
	// Keep nested Background and temporary-surface diagnostics self-contained.
	t.Setenv("GO_SVG_TEMP_PIXEL_TRACE", "1")
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "feimage")

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="dual-read-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-read-both-backdrops">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="middle-compare-leaves">
				<feImage href="#dual-read-leaf" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#dual-read-leaf" x="0" y="0" width="2" height="2" result="second"/>
				<!-- Porter-Duff xor does not cancel identical translucent inputs.
				     Arithmetic subtraction makes this an exact equality check. -->
				<feComposite in="first" in2="second" operator="arithmetic"
					k1="0" k2="1" k3="-1" k4="0"/>
			</filter>
			<filter id="outer-reference-middle">
				<feImage href="#dual-read-middle" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="dual-read-leaf" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#dual-read-static-pattern)"
					filter="url(#leaf-read-both-backdrops)"/>
			</g>
			<!-- The white rectangle seeds this group Background buffer. Since the group is referenced as an feImage, suppress its visible contribution while retaining child pixels for nested Background reads. -->
			<g id="dual-read-middle" enable-background="new" opacity="0">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="green"
					filter="url(#middle-compare-leaves)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue"
				filter="url(#outer-reference-middle)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render multi-level nested feImage dual-backdrop fixture: %v", err)
	}

	// The leaf Filter consumes both BackgroundAlpha and BackgroundImage in
	// one primitive chain. Repeated leaf references run beneath a separately
	// nested middle target; XOR must cancel them without changing the outer
	// caller's half-alpha red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after nested dual-backdrop reads = %#v, want unchanged half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_multilevel_nested_feimage_static_pattern_test.go
func TestMultilevelNestedFeImageRetainsSharedStaticPattern(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="multilevel-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-reference">
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="middle-reference">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="leaf-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="url(#multilevel-static-pattern)"/>
			</g>
			<g id="middle-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" filter="url(#leaf-reference)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="green" filter="url(#middle-reference)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render two-level nested feImage static-Pattern fixture: %v", err)
	}

	// The outer feImage renders the middle target, whose own Filter invokes
	// another feImage to render the leaf target. The leaf paints from the
	// document's shared pre-rasterized static Pattern definition.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.B < 250 || got.A < 250 {
				t.Errorf("pixel (%d,%d) after two-level nested feImage = %#v, want opaque blue from shared static Pattern", x, y, got)
			}
		}
	}
}

// Consolidated from background_nested_test.go
// Source: background_nested_test.go
// Source: background_nested_test.go
// Source: background_nested_test.go
// Source: background_nested_test.go
// Source: background_nested_alpha_composed_rotation_shear_publication_test.go
func TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="6" height="3" fill="red" opacity="0.5"/>
			<g transform="matrix(0 1 -1 1 4 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="6" height="3" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 3))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed rotation/shear nested BackgroundAlpha publication: %v", err)
	}

	// The composed affine transform maps the local unit region to the
	// parallelogram x'=4-y, y'=x+y. Only device pixel center (3.5, 0.5)
	// lies inside it. The later outer sibling must see the nested
	// contribution at that pixel and the original ancestor backdrop elsewhere.
	for _, sample := range []struct {
		x, y int
		want int
	}{
		{x: 2, y: 0, want: 192},
		{x: 3, y: 0, want: 220},
		{x: 4, y: 0, want: 192},
		{x: 3, y: 1, want: 192},
		{x: 3, y: 2, want: 192},
	} {
		if got := int(dst.RGBAAt(sample.x, sample.y).A); got < sample.want-3 || got > sample.want+3 {
			t.Errorf("alpha at (%d,%d) = %d, want approximately %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Source: background_nested_alpha_disjoint_parent_child_regions_test.go
func TestNestedBackgroundAlphaPublicationDoesNotCrossDisjointRegions(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 1 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 2 0 1 1">
				<rect x="2" width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with disjoint regions: %v", err)
	}

	// The parent region [0,1) and child region [2,3) do not overlap.
	// The child therefore receives no ancestor backdrop pixels to read and
	// cannot publish a contribution into the parent snapshot. The outer
	// consumer sees only the original parent backdrop at x=0.
	for x, want := range []int{192, 128, 128, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Source: background_nested_alpha_parent_child_region_intersection_test.go
func TestNestedBackgroundAlphaPublicationIntersectsParentAndChildRegions(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 2 1">
				<rect x="1" width="2" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with overlapping regions: %v", err)
	}

	// The parent backdrop region is [0,2), while the child region is [1,3).
	// The child can read the parent's seeded backdrop only in their overlap
	// at x=1. Its completed contribution is then published to the parent,
	// whose own region clips publication to the same overlap. The final outer
	// sibling sees the updated alpha at x=1, the original parent alpha at x=0,
	// and no parent BackgroundAlpha outside x=[0,2).
	for x, want := range []int{192, 220, 128, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Source: background_nested_alpha_rotated_region_publication_test.go
func TestNestedBackgroundAlphaPublicationUsesRotatedExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="2" fill="red" opacity="0.5"/>
			<g transform="matrix(0 1 -1 0 2 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="2" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested BackgroundAlpha publication: %v", err)
	}

	// The 90-degree affine transform maps the local [0,1) x [0,1)
	// background region to device-space [1,2) x [0,1). The outer sibling
	// must observe the nested contribution only at that transformed pixel.
	for _, sample := range []struct {
		x, y int
		want int
	}{
		{x: 0, y: 0, want: 192},
		{x: 1, y: 0, want: 220},
		{x: 2, y: 0, want: 192},
		{x: 1, y: 1, want: 192},
	} {
		if got := int(dst.RGBAAt(sample.x, sample.y).A); got < sample.want-3 || got > sample.want+3 {
			t.Errorf("alpha at (%d,%d) = %d, want approximately %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Source: background_nested_alpha_scope_parent_publication_test.go
func TestNestedBackgroundAlphaScopePublishesCompletedBackdropToOuterSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="1" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="1" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha scope publication: %v", err)
	}

	// The nested scope starts from the parent's ~128 alpha backdrop. Its
	// half-alpha source is masked by that snapshot, then composited back into
	// the parent, advancing the parent's backdrop to roughly 160. The outer
	// sibling must consume that completed value; consuming the stale ~128
	// parent snapshot would leave the final alpha near 192 instead of ~220.
	if got := dst.RGBAAt(0, 0).A; got < 217 || got > 223 {
		t.Fatalf("final alpha after nested-scope publication = %d, want approximately 220", got)
	}
}

// Source: background_nested_feimage_alpha_failure_cleanup_test.go
func TestNestedFeImageBackgroundAlphaFailureReleasesCachesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "0.5"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	// The outer feImage output, nested target capture layer, nested
	// SourceGraphic, BackgroundAlpha snapshot, and first nested primitive
	// output are simultaneously live and consume 20 pixels. The final
	// Gaussian blur needs one additional surface and must fail at this
	// boundary. It depends on the composite result, keeping BackgroundAlpha
	// reachable from the filter output rather than in a disconnected branch.
	baseline := int64(maxTemporarySurfacePixels) - 20
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested feImage filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested BackgroundAlpha failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested failure = %p, want original scope %p", budget.background, background)
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundAlpha cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested retry = %p, want original scope %p", budget.background, background)
	}
}

// Source: background_nested_feimage_alpha_snapshot_allocation_failure_retry_test.go
func TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			},
		}},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// The outer feImage result, nested target capture layer, and nested
	// SourceGraphic consume twelve pixels. Leave room for exactly those
	// surfaces so the nested BackgroundAlpha snapshot allocation itself
	// fails before its first primitive can run.
	baseline := int64(maxTemporarySurfacePixels) - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	before := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundAlpha snapshot allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("nested BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested snapshot allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested snapshot allocation failure changed caller background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested snapshot allocation failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 255, G: 17, B: 29, A: 128}) {
		t.Fatalf("caller backdrop after nested snapshot allocation failure = %#v, want original pixel", got)
	}

	// Remove the synthetic pressure and retry the unchanged nested graph.
	// All reservations created by the failed attempt must have been released.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundAlpha snapshot allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful nested retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after successful nested retry: background=%p filter=%v feImage=%v", budget.background, budget.filterStack, useStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful nested retry produced no visible output")
	}
}

// Source: background_nested_feimage_background_image_failure_cleanup_test.go
func TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage", "operator": "in",
				"result": "background-image-masked",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "background-image-masked", "in2": "SourceGraphic", "mode": "multiply",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// The outer feImage output, nested target capture layer, nested
	// SourceGraphic, and first nested primitive output consume 16 pixels.
	// The following primitive must fail.
	baseline := int64(maxTemporarySurfacePixels) - 16
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundImage filter error = %v, want ErrTemporaryPixelLimit", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}

	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested BackgroundImage failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested failure = %p, want original scope %p", budget.background, background)
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundImage cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested retry = %p, want original scope %p", budget.background, background)
	}
}

// Source: background_nested_feimage_background_image_snapshot_test.go
func TestNestedFeImageBackgroundImageReadDoesNotMutateCallerBackdrop(t *testing.T) {
	render := func(t *testing.T, readBackgroundImage bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if readBackgroundImage {
			innerFilter = `<filter id="inner-image-read">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
		}
		nestedFilter := ""
		if readBackgroundImage {
			nestedFilter = `filter="url(#inner-image-read)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage BackgroundImage fixture (read=%t): %v", readBackgroundImage, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withNestedRead.RGBAAt(x, y)
			baseline := withoutNestedRead.RGBAAt(x, y)
			if got.A < 191 || got.A > 193 {
				t.Fatalf("pixel (%d,%d) alpha after nested BackgroundImage read = %d, want approximately 192 (two half-alpha layers composited)", x, y, got.A)
			}
			if got.A != baseline.A {
				t.Fatalf("nested BackgroundImage read changed caller backdrop alpha: got %d, baseline %d", got.A, baseline.A)
			}
		}
	}
}

// Source: background_nested_feimage_combined_background_inputs_failure_cleanup_test.go
func TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	patternNode := &svgNode{
		name: "pattern",
		attrs: map[string]string{
			"id": "nested-backdrop-pattern",
			"patternUnits": "userSpaceOnUse",
			"patternContentUnits": "objectBoundingBox",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "0.5", "height": "1",
				"fill": "red", "opacity": "0.5",
			},
		}},
	}
	patternRoot := &svgNode{name: "svg", children: []*svgNode{patternNode}}
	patternIDs := map[string]*svgNode{"nested-backdrop-pattern": patternNode}
	patternBudget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	patterns, releasePatterns := buildPatterns(patternRoot, nil, patternIDs, patternBudget)
	backdropNode := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "url(#nested-backdrop-pattern)",
	}}
	baseStyle := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(backdrop, backdropNode, baseStyle, identity(), nil, patterns,
		patternIDs, make(map[string]bool), make(map[string]bool), patternBudget); err != nil {
		releasePatterns()
		t.Fatalf("render actual contextual Pattern backdrop for nested feImage: %v", err)
	}
	releasePatterns()
	patternBudget.closePatternContextCache()
	if patternBudget.usedPixels != 0 {
		t.Fatalf("Pattern backdrop construction retained %d temporary pixels", patternBudget.usedPixels)
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-masked",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-masked", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-background-inputs",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "combined-background-inputs", "in2": "SourceGraphic", "mode": "screen",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// Outer feImage output, nested target capture layer, nested SourceGraphic,
	// BackgroundImage raster input, its derived BackgroundAlpha surface, and
	// the two successful primitive outputs consume 28 pixels. The dependent
	// final primitive must fail without starving the two-primitive retry.
	baseline := int64(maxTemporarySurfacePixels) - 28
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested combined-background filter error = %v, want ErrTemporaryPixelLimit", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after combined-background failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after combined-background failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after combined-background failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after combined-background failure = %p, want original scope %p", budget.background, background)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested feImage combined-background failure mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}

	innerFilter.children = innerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested combined-background retry after cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after combined-background retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after combined-background retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after combined-background retry = %p, want original scope %p", budget.background, background)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested feImage combined-background retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
}

// Source: background_nested_feimage_combined_background_inputs_snapshot_test.go
func TestNestedFeImageCombinedBackgroundInputsPreserveCallerSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedBackgroundReads bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedBackgroundReads {
			innerFilter = `<filter id="inner-combined">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilter = `filter="url(#inner-combined)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage combined background inputs (nested reads=%t): %v", nestedBackgroundReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withNestedReads.RGBAAt(x, y)
			baseline := withoutNestedReads.RGBAAt(x, y)
			if got.A < 159 || got.A > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested combined background reads = %d, want approximately 160", x, y, got.A)
			}
			if baseline.A < 191 || baseline.A > 193 {
				t.Fatalf("control pixel (%d,%d) alpha = %d, want approximately 192", x, y, baseline.A)
			}
		}
	}
}

// Source: background_nested_feimage_combined_narrow_region_test.go
func TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive(t *testing.T) {
	render := func(t *testing.T, nestedReads bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedReads {
			innerFilter = `<filter id="inner-combined" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="mixed" x="1" width="1"/>
				<feComposite in="mixed" in2="BackgroundAlpha" operator="in"
					x="1" width="1"/>
			</filter>`
			nestedFilter = `filter="url(#inner-combined)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-read" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feImage href="#nested-target" x="0" y="0" width="4" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" width="4" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
			<rect width="4" height="2" fill="blue" filter="url(#outer-read)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested combined backdrop inputs (enabled=%t): %v", nestedReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got, want := withNestedReads.RGBAAt(x, y), withoutNestedReads.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside nested primitive region pixel (%d,%d) = %#v, want control %#v", x, y, got, want)
			}
		}
		if got, want := withNestedReads.RGBAAt(1, y), withoutNestedReads.RGBAAt(1, y); got == want {
			t.Errorf("inside nested primitive region pixel (1,%d) = %#v, want observable combined-input effect relative to %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_dual_input_cache_refresh_after_failure_test.go
func TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic",
				"operator": "in", "result": "image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "image-read", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-read",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// Outer feImage, nested SourceGraphic, BackgroundImage, BackgroundAlpha,
	// and the first two nested primitive outputs fit. The final composite
	// remains connected to that result chain and fails only after both
	// backdrop inputs have been read and cached.
	baseline := int64(maxTemporarySurfacePixels) - 20
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested filter late dual-input failure = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after late dual-input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || budget.background != background {
		t.Fatalf("state after late dual-input failure: filter=%v feImage=%v background=%p", budget.filterStack, useStack, budget.background)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after failed nested filter = %#v, want transparent", got)
	}

	// Change both backdrop color and alpha after failure. If either the
	// BackgroundImage borrow or the derived BackgroundAlpha surface survives
	// the failed invocation in a stale cache, the retry will not produce the
	// new opaque green pixel.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	innerFilter.children = innerFilter.children[:2]
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested dual-input retry after backdrop mutation = %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("nested dual-input retry pixel = %#v, want refreshed opaque green %#v", got, want)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful refreshed retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || budget.background != background {
		t.Fatalf("state after refreshed retry: filter=%v feImage=%v background=%p", budget.filterStack, useStack, budget.background)
	}
}

// Source: background_nested_feimage_femerge_primitive_subregion_test.go
func TestNestedFeImageFeMergeHonorsExplicitPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="nested-read-alpha" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feImage href="#nested-target" x="0" y="0" width="6" height="4" result="nested-image"/>
				<feMerge x="2" y="1" width="2" height="2" result="merged">
					<feMergeNode in="nested-image"/>
					<feMergeNode in="BackgroundImage"/>
				</feMerge>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect width="6" height="4" fill="red" opacity="0.5"/>
				<rect width="6" height="4" fill="lime" filter="url(#nested-read-alpha)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage/feMerge primitive subregion fixture: %v", err)
	}

	changedInside := 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 2 && x < 4 && y >= 1 && y < 3 {
				if got.A <= 128 {
					t.Errorf("pixel inside feMerge subregion (%d,%d) = %#v, want nested merge contribution over prior backdrop", x, y, got)
				} else {
					changedInside++
				}
				continue
			}
			// image.RGBA stores premultiplied channels: 50% red is
			// (128, 0, 0, 128), not unassociated (255, 0, 0, 128).
			if got.R < 127 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged premultiplied half-alpha red backdrop", x, y, got)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("feMerge subregion did not publish any nested feImage contribution")
	}
}

// Source: background_nested_feimage_filter_snapshot_test.go
func TestNestedFeImageFilterDoesNotMutateCallerBackdropSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="inner-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="outer-mask">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
			<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage filter snapshot fixture: %v", err)
	}

	// The referenced target is rendered into feImage's isolated intermediate
	// surface. Its own filter may read BackgroundAlpha, but its output must not
	// be published into the caller's backdrop. The outer composite therefore
	// still sees only the original half-alpha red sibling (~64 alpha source
	// contribution over that sibling, for ~160 final alpha).
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("outer filter alpha after nested feImage evaluation = %d, want approximately 160", got)
	}
}

// Source: background_nested_feimage_image_then_alpha_allocation_failure_retry_test.go
func TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply",
				"result": "image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// Outer feImage output, nested target capture layer, nested SourceGraphic,
	// and the first primitive output (which has already consumed BackgroundImage)
	// consume 16 pixels. The subsequent BackgroundAlpha snapshot allocation
	// must fail.
	baseline := int64(maxTemporarySurfacePixels) - 16
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundImage-then-BackgroundAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, destinationBefore) {
		t.Fatal("nested dual-input allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested dual-input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested dual-input failure changed caller background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested dual-input failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("nested dual-input failure mutated caller backdrop pixels")
	}

	// Remove only synthetic budget pressure. Reuse the same filter graph and
	// reference stacks to ensure no failed first-input lookup remains cached.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested dual-input retry after restoring budget = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested dual-input retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after nested dual-input retry: background=%p filter=%v feImage=%v", budget.background, budget.filterStack, useStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful nested dual-input retry produced no visible output")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful nested dual-input retry mutated caller backdrop pixels")
	}
}

// Source: background_nested_feimage_inside_mask_filter_preserves_caller_pair_test.go
func TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned(t *testing.T) {
	render := func(t *testing.T, nestedBackdropReads bool) *image.RGBA {
		t.Helper()
		nestedFilter, nestedFilterRef := "", ""
		if nestedBackdropReads {
			nestedFilter = `<filter id="mask-feimage-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			nestedFilterRef = `filter="url(#mask-feimage-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + nestedFilter + `
			<filter id="mask-content-feimage">
				<feImage href="#mask-feimage-target" x="0" y="0" width="4" height="4" result="nested-image"/>
				<feComposite in="nested-image" in2="SourceGraphic" operator="in"/>
			</filter>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="white" filter="url(#mask-content-feimage)"/>
			</mask>
			<filter id="outer-filter">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#outer-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="outer-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="white"/>
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
			<rect id="mask-feimage-target" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage inside Mask-content Filter (nestedBackdropReads=%t): %v", nestedBackdropReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changed := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedReads.RGBAAt(x, y), withoutNestedReads.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("caller alpha changed at (%d,%d) after nested Mask feImage Background reads: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changed = true
			}
		}
	}
	if !changed {
		t.Fatal("nested target Filter did not affect the feImage rendered inside Mask content")
	}
}

// Source: background_nested_feimage_mask_filter_preserves_caller_pair_test.go
func TestNestedFeImageMaskFilterPreservesCallerBackgroundPair(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter, maskFilterRef := "", ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="outer-filter">
				<!-- Pin the caller frame before entering the nested SVG and Mask. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="white"/>
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with combined-background Mask content Filter (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller alpha changed after nested Mask Filter: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("nested Mask content Filter did not affect its feImage result")
	}
}

// Source: background_nested_feimage_narrow_alpha_region_test.go
func TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedNarrowFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedNarrowFilter {
			innerFilter = `<filter id="inner-narrow" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					x="1" width="1" result="narrow-alpha"/>
				<feMerge>
					<feMergeNode in="SourceGraphic"/>
					<feMergeNode in="narrow-alpha"/>
				</feMerge>
			</filter>`
			nestedFilter = `filter="url(#inner-narrow)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-read" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feImage href="#nested-target" x="0" y="0" width="4" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" width="4" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
			<rect width="4" height="2" fill="blue" filter="url(#outer-read)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested narrow BackgroundAlpha region (enabled=%t): %v", nestedNarrowFilter, err)
		}
		return dst
	}

	withNarrowNestedRegion := render(t, true)
	withoutNestedFilter := render(t, false)

	// The inner primitive specifies only x and width. Its omitted y and height
	// must inherit the full input-subregion bounds (the 4x2 Filter region).
	// The nested filter's offset 1x2 primitive region must not narrow or replace
	// the caller's 4x2 BackgroundAlpha snapshot. Both sides outside that
	// subregion must retain their respective backdrop values.
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got := withNarrowNestedRegion.RGBAAt(x, y)
			want := withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside-region pixel (%d,%d) after nested narrow BackgroundAlpha = %#v, want outer full-region result %#v", x, y, got, want)
			}
		}
	}

	// The narrow inner primitive is active only on the offset column x=1. Its
	// clipped result must be observably different from the unfiltered target;
	// otherwise the outside-region equality above could pass without exercising
	// the nested primitive-region boundary at all.
	for y := 0; y < 2; y++ {
		got := withNarrowNestedRegion.RGBAAt(1, y)
		want := withoutNestedFilter.RGBAAt(1, y)
		if got == want {
			t.Errorf("inside-region pixel (1,%d) after nested narrow BackgroundAlpha = %#v, want a result distinct from unfiltered control %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_narrow_image_region_test.go
func TestNestedFeImageNarrowBackgroundImageRegionDoesNotClipOuterSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedNarrowFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedNarrowFilter {
			innerFilter = `<filter id="inner-narrow" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="arithmetic"
					k3="1" x="1" width="1" result="narrow-background"/>
				<feMerge>
					<feMergeNode in="SourceGraphic"/>
					<feMergeNode in="narrow-background"/>
				</feMerge>
			</filter>`
			nestedFilter = `filter="url(#inner-narrow)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-read" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feImage href="#nested-target" x="0" y="0" width="4" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" width="4" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
			<rect width="4" height="2" fill="blue" filter="url(#outer-read)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested narrow BackgroundImage region (enabled=%t): %v", nestedNarrowFilter, err)
		}
		return dst
	}

	withNarrowNestedRegion := render(t, true)
	withoutNestedFilter := render(t, false)

	// Only the offset x=1 column belongs to the inner primitive region. The
	// inner Filter's BackgroundImage lookup must still use its full 4x2 filter
	// region and must not replace or narrow the caller's outer snapshot.
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got := withNarrowNestedRegion.RGBAAt(x, y)
			want := withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside-region pixel (%d,%d) after nested narrow BackgroundImage = %#v, want outer full-region result %#v", x, y, got, want)
			}
		}
	}

	// k3=1 copies the BackgroundImage into the nested target on the selected
	// column, so this pixel must differ from the unfiltered green target.
	for y := 0; y < 2; y++ {
		got := withNarrowNestedRegion.RGBAAt(1, y)
		want := withoutNestedFilter.RGBAAt(1, y)
		if got == want {
			t.Errorf("inside-region pixel (1,%d) after nested narrow BackgroundImage = %#v, want a result distinct from unfiltered control %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_pins_caller_background_pair_alpha_first_test.go
func TestNestedFeImageCannotSplitCallerBackgroundAlphaAndImageFramesWhenAlphaIsReadFirst(t *testing.T) {
	render := func(t *testing.T, nestedBackdropRead bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedBackdropRead {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<!-- Resolve BackgroundAlpha first, pinning the caller's frame. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<!-- BackgroundImage must still come from the same caller frame. -->
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with caller BackgroundAlpha-first ordering (nestedBackdropRead=%t): %v", nestedBackdropRead, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller BackgroundImage alpha changed after nested read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested Filter did not affect transformed feImage pixels when caller resolved BackgroundAlpha first")
	}
}

// Source: background_nested_feimage_pins_caller_background_pair_test.go
func TestNestedFeImageCannotSplitCallerBackgroundImageAndAlphaFrames(t *testing.T) {
	render := func(t *testing.T, nestedBackdropRead bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedBackdropRead {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<!-- Resolve and pin the caller's BackgroundImage before nested rendering. -->
				<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-background"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<!-- BackgroundAlpha must still be derived from the caller's pinned frame. -->
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with caller BackgroundImage/Alpha inputs (nestedBackdropRead=%t): %v", nestedBackdropRead, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller BackgroundAlpha changed after nested BackgroundImage read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested Filter did not affect transformed feImage pixels")
	}
}

// Source: background_nested_feimage_repeated_snapshot_test.go
func TestRepeatedNestedFeImageFilterEvaluationsPreserveCallerBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="inner-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="outer-mask">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first-image"/>
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second-image"/>
			<feComposite in="second-image" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage filter snapshot fixture: %v", err)
	}

	// Both feImage primitives independently render the same internally
	// filtered target. Neither intermediate result may be published into the
	// caller's backdrop. The outer BackgroundAlpha lookup must therefore see
	// only the original half-alpha red sibling and produce approximately 160
	// alpha after compositing the masked blue source.
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("outer filter alpha after repeated nested feImage evaluation = %d, want approximately 160", got)
	}
}

// Source: background_nested_feimage_sibling_background_image_progression_test.go
func TestNestedFeImageSiblingFilterReadsUpdatedBackgroundImage(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) [4]uint8 {
		t.Helper()
		first := ""
		if includeFirstSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#read-alpha)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="read-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="read-image">
					<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="red" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-image)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst[3] <= withoutFirst[3]+25 {
		t.Fatalf("nested sibling BackgroundImage did not include the first sibling's published contribution: without first=%v with first=%v", withoutFirst, withFirst)
	}
	if withFirst[1] <= withoutFirst[1]+25 {
		t.Fatalf("nested sibling BackgroundImage green contribution did not advance: without first=%v with first=%v", withoutFirst, withFirst)
	}
}

// Source: background_nested_feimage_sibling_femerge_publication_test.go
func TestNestedFeImageSiblingFeMergePublishesBackdropForFollowingFilter(t *testing.T) {
	render := func(t *testing.T, includeMergeSibling bool) [4]uint8 {
		t.Helper()
		first := ""
		if includeMergeSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#publish-merge)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="publish-merge">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="read-image">
					<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="red" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-image)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with feMerge sibling=%t: %v", includeMergeSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutMerge := render(t, false)
	withMerge := render(t, true)
	if withMerge[3] <= withoutMerge[3]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published backdrop alpha: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
	if withMerge[1] <= withoutMerge[1]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published BackgroundImage: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
}

// Source: background_nested_feimage_sibling_fetile_background_alpha_progression_test.go
func TestNestedFeImageSiblingFeTileReadsPublishedBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, includePublisher bool) [4]uint8 {
		t.Helper()
		publisher := ""
		if includePublisher {
			publisher = `<rect width="4" height="4" fill="blue" filter="url(#publish)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs>
				<filter id="publish">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="tile-alpha" x="0" y="0" width="4" height="4"
					filterUnits="userSpaceOnUse">
					<feTile in="BackgroundAlpha" result="tiled-alpha"/>
					<feComposite in="SourceGraphic" in2="tiled-alpha" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					` + publisher + `
					<rect width="4" height="4" fill="lime" filter="url(#tile-alpha)"/>
				</g>
			</defs>
			<rect width="4" height="4" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage BackgroundAlpha feTile publisher=%t: %v", includePublisher, err)
		}
		got := dst.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	before := render(t, false)
	after := render(t, true)
	if after[3] <= before[3]+40 {
		t.Fatalf("feTile BackgroundAlpha did not observe the preceding sibling's published alpha: before=%v after=%v", before, after)
	}
	if after[1] <= before[1]+40 {
		t.Fatalf("following composite did not apply the tiled updated alpha to green SourceGraphic: before=%v after=%v", before, after)
	}
}

// Source: background_nested_feimage_sibling_fetile_background_image_progression_test.go
func TestNestedFeImageSiblingFeTileReadsPublishedBackgroundImage(t *testing.T) {
	render := func(t *testing.T, includePublisher bool) [4]uint8 {
		t.Helper()
		publisher := ""
		if includePublisher {
			publisher = `<rect width="4" height="4" fill="blue" filter="url(#publish)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs>
				<filter id="publish">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="tile-backdrop" x="0" y="0" width="4" height="4"
					filterUnits="userSpaceOnUse">
					<feTile in="BackgroundImage"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					` + publisher + `
					<rect width="4" height="4" fill="lime" filter="url(#tile-backdrop)"/>
				</g>
			</defs>
			<rect width="4" height="4" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage feTile publisher=%t: %v", includePublisher, err)
		}
		got := dst.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	before := render(t, false)
	after := render(t, true)
	if after[3] <= before[3]+40 {
		t.Fatalf("feTile did not observe the preceding sibling's published alpha: before=%v after=%v", before, after)
	}
	if after[2] <= before[2]+40 {
		t.Fatalf("feTile did not observe the preceding sibling's blue BackgroundImage contribution: before=%v after=%v", before, after)
	}
}

// Source: background_nested_feimage_sibling_filters_backdrop_snapshot_test.go
func TestNestedFeImageSiblingFiltersKeepBackdropSnapshotConsistent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="read-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="read-image">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="compare-references">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#read-alpha)"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-image)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#compare-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage sibling-filter fixture: %v", err)
	}

	// The nested target has two independent child filters: the first reads
	// BackgroundAlpha and the second reads BackgroundImage. Both repeated
	// feImage evaluations must observe the same target-scope backdrop state.
	// Their identical outputs cancel through XOR, without publishing either
	// nested rendering into the caller's half-alpha red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated sibling-filter feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Source: background_nested_feimage_sibling_snapshot_progression_test.go
func TestNestedFeImageSiblingFiltersObservePublishedBackdropProgression(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) uint8 {
		t.Helper()
		first := ""
		if includeFirstSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#read-alpha)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="read-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="white" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-alpha)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		return dst.RGBAAt(0, 0).A
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst <= withoutFirst+30 {
		t.Fatalf("second nested sibling Filter did not observe the first sibling's published backdrop: without first=%d with first=%d", withoutFirst, withFirst)
	}
	if withoutFirst < 185 || withoutFirst > 200 {
		t.Fatalf("single-sibling nested backdrop alpha = %d, want approximately 192", withoutFirst)
	}
	if withFirst < 225 {
		t.Fatalf("two-sibling nested backdrop alpha = %d, want at least 225", withFirst)
	}
}

// Source: background_nested_feimage_unavailable_caller_frame_test.go
func TestNestedFeImageCannotMakeUnavailableCallerBackgroundAvailable(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="nested-backdrop">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<filter id="outer-filter">
			<!-- Pin the caller's unavailable Background frame before nested rendering. -->
			<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-background"/>
			<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
			<!-- A nested available frame must not become the caller's BackgroundAlpha. -->
			<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<svg id="nested-target" x="1" y="1" width="4" height="4"
			viewBox="0 0 2 2" overflow="visible" enable-background="new 0 0 2 2">
			<rect width="2" height="2" fill="red"/>
			<rect width="2" height="2" fill="lime" filter="url(#nested-backdrop)"/>
		</svg>
	</defs>
	<!-- No enabled new-scope ancestor: the caller has no Background snapshot. -->
	<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage with unavailable caller Background: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent: nested Background scope leaked into caller", x, y, got)
			}
		}
	}
}

// Source: background_nested_mask_feimage_failure_restores_caller_test.go
func TestNestedMaskFeImageLateFailureRestoresCallerBackgroundForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 255, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 255, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "alpha"}},
		{name: "feBlend", attrs: map[string]string{"in": "alpha", "in2": "BackgroundImage", "mode": "multiply"}},
		{name: "feUnsupported", attrs: map[string]string{}},
	}}
	maskFeImageFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#mask-feimage-target", "x": "0", "y": "0", "width": "2", "height": "2", "result": "nested"}},
		{name: "feComposite", attrs: map[string]string{"in": "nested", "in2": "SourceGraphic", "operator": "in"}},
	}}
	mask := &svgNode{name: "mask", attrs: map[string]string{
		"id": "outer-mask", "mask-type": "alpha", "maskUnits": "userSpaceOnUse",
		"x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white", "filter": "url(#mask-feimage-filter)",
	}}}}
	nestedTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime",
	}}
	maskFeImageTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue", "filter": "url(#inner-filter)",
	}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2"}},
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer-filter": outerFilter,
		"inner-filter": innerFilter,
		"mask-feimage-filter": maskFeImageFilter,
		"outer-mask": mask,
		"nested-target": nestedTarget,
		"mask-feimage-target": maskFeImageTarget,
	}
	for _, node := range ids {
		if node.name == "filter" || node.name == "mask" {
			for _, child := range node.children {
				child.parent = node
			}
		}
	}
	// Attach the nested target's Mask so the outer feImage traversal enters
	// Mask content, whose Filter then performs another feImage reference.
	nestedTarget.attrs["mask"] = "url(#outer-mask)"
	root := &svgNode{name: "svg"}
	gradients := map[string]*svgGradient{}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	dst := image.NewRGBA(bounds)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, base, identity(), gradients, patterns, ids, useStack, clipStack, budget, "outer-filter")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested Mask feImage late failure = %v, want ErrUnsupportedElement", err)
	}
	if got := dst.Pix; !bytes.Equal(got, make([]byte, len(got))) {
		t.Fatalf("destination after nested Mask feImage failure = %v, want transparent", got)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("nested Mask feImage failure changed caller Background scope or pixels")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("scope state after nested failure: filter=%v use=%v clip=%v mask=%v", budget.filterStack, useStack, clipStack, budget.maskStack)
	}

	// Change the caller's existing surface in place before retrying. The
	// failed nested invocation must not leave a cached BackgroundAlpha snapshot
	// that survives into the next outer Filter evaluation.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			backdrop.SetRGBA(x, y, color.RGBA{})
		}
	}
	if bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("test setup did not mutate the caller's Background surface before retry")
	}

	innerFilter.children = innerFilter.children[:2]
	dst = image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, base, identity(), gradients, patterns, ids, useStack, clipStack, budget, "outer-filter"); err != nil {
		t.Fatalf("nested Mask feImage retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("nested Mask feImage retry changed caller Background scope")
	}
	if !bytes.Equal(backdrop.Pix, make([]byte, len(backdrop.Pix))) {
		t.Fatal("nested Mask feImage retry mutated the updated caller Background surface")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("scope state after retry: filter=%v use=%v clip=%v mask=%v", budget.filterStack, useStack, clipStack, budget.maskStack)
	}
	if !bytes.Equal(dst.Pix, make([]byte, len(dst.Pix))) {
		t.Fatalf("nested Mask feImage retry reused the failed invocation's stale BackgroundAlpha snapshot: output=%v, want transparent after caller backdrop was cleared", dst.Pix)
	}
}

// Source: background_nested_mask_pattern_cache_failure_retry_test.go
func TestNestedMaskDualBackgroundFilterFailurePreservesContextualPatternCacheForRetry(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="contextual-backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="nested-dual-input-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-input"/>
				<feBlend in="alpha-input" in2="BackgroundImage" mode="multiply"
					result="combined-inputs"/>
				<feUnsupported/>
			</filter>
			<mask id="inner-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					filter="url(#nested-dual-input-filter)"/>
			</mask>
			<mask id="outer-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					mask="url(#inner-context-mask)"/>
			</mask>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#contextual-backdrop)"/>
		<rect id="nested-mask-target" x="0" y="0" width="4" height="4"
			fill="lime" mask="url(#outer-context-mask)"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Mask contextual Pattern fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	cacheTile := cache.entries[func() patternContextKey {
		for key := range cache.entries {
			return key
		}
		return patternContextKey{}
	}()].tile
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background

	dst := image.NewRGBA(bounds)
	err = renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested Mask dual-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination after nested Filter failure at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("nested Filter failure changed caller Background context or Pattern backdrop")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cacheTile != cache.entries[func() patternContextKey {
			for key := range cache.entries {
				return key
			}
			return patternContextKey{}
		}()].tile {
		t.Fatal("nested Mask failure discarded or replaced the completed contextual Pattern cache entry")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("temporary pixels after nested Filter failure = %d, cache owns %d",
			budget.usedPixels, cache.pixels)
	}

	// Remove only the injected Filter failure. The nested Mask graph must
	// retry against the same render-scoped Pattern tile and original backdrop.
	filter := ids["nested-dual-input-filter"]
	filter.children = filter.children[:2]
	if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask dual-background Filter retry = %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("successful retry changed render-scoped Pattern cache ownership: cache=%p entries=%d pixels=%d budget=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful nested Filter retry changed caller Background context or Pattern backdrop")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask dual-background Filter retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Repeatedly reintroduce the same late Filter failure after a successful
	// render. Each failed pass must preserve the completed contextual tile,
	// leave the destination atomic, and permit another byte-identical retry.
	for attempt := 2; attempt <= 4; attempt++ {
		filter.children = append(filter.children, &svgNode{name: "feUnsupported", attrs: map[string]string{}})
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrUnsupportedElement) {
			t.Fatalf("nested Mask failure cycle %d error = %v, want ErrUnsupportedElement", attempt, err)
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("destination after failure cycle %d at (%d,%d) = %#v, want transparent", attempt, x, y, got)
				}
			}
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != int64(cache.pixels) || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("failure cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failure cycle %d leaked background or scope state", attempt)
		}

		filter.children = filter.children[:len(filter.children)-1]
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful retry cycle %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("successful retry cycle %d differs from first output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != int64(cache.pixels) || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("successful retry cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("successful retry cycle %d leaked background or scope state", attempt)
		}
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("render cache close retained resources: cache=%v budget=%d cachePixels=%d entries=%d",
			budget.patternContexts, budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: background_nested_mask_surface_budget_failure_retry_test.go
func TestNestedMaskInnerSurfaceBudgetFailureReleasesOuterAndRetries(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeMask := func(id, childMask string) *svgNode {
		attrs := map[string]string{
			"id": id, "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		}
		childAttrs := map[string]string{
			"width": "2", "height": "2", "fill": "white",
		}
		if childMask != "" {
			childAttrs["mask"] = "url(#" + childMask + ")"
		}
		return &svgNode{
			name: "mask", attrs: attrs,
			children: []*svgNode{{name: "rect", attrs: childAttrs}},
		}
	}
	innerMask := makeMask("inner-mask", "")
	outerMask := makeMask("outer-mask", "inner-mask")
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
	}
	// The outer Mask reserves two destination-sized surfaces. Permit one
	// additional inner-Mask surface, then force its second allocation to fail.
	baseline := int64(maxTemporarySurfacePixels) - 3*int64(bounds.Dx()*bounds.Dy())
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	releaseReservation, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err = renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested Mask allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after inner Mask allocation failure = %#v, want transparent", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after inner Mask allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("inner Mask allocation failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("inner Mask allocation failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after inner Mask allocation failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Repeat the same forced failure while the synthetic reservation remains
	// active. Each attempt must return to exactly the same budget baseline.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested Mask allocation attempt %d error = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("temporary pixels after failed attempt %d = %d, want baseline %d", attempt, budget.usedPixels, baseline)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after failed attempt %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
			t.Fatalf("failed attempt %d changed caller background state", attempt)
		}
	}

	// Release the synthetic pressure and retry the same nested graph.
	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing synthetic reservation = %d, want 0", budget.usedPixels)
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask retry after budget recovery = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Re-render repeatedly with fresh destinations to detect retained
	// temporary surfaces or state that accumulates across successful renders.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful render %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("nested Mask render %d differs from first successful output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixels after successful render %d = %d, want 0", attempt, budget.usedPixels)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after successful render %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("successful render %d changed caller background state", attempt)
		}
	}
}

// Source: background_nested_masks_dual_background_failure_retry_test.go
func TestNestedMaskCombinedBackgroundFilterFailureUnwindsEveryMaskScopeForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeFilter := func(injectFailure bool) *svgNode {
		children := []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
		}
		if injectFailure {
			children = append(children, &svgNode{name: "feUnsupported"})
		}
		return &svgNode{
			name: "filter",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0", "y": "0", "width": "2", "height": "2",
			},
			children: children,
		}
	}

	innerFilter := makeFilter(true)
	outerFilter := makeFilter(false)
	innerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "inner-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#inner-filter)",
			},
		}},
	}
	outerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "outer-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"mask": "url(#inner-mask)",
				"filter": "url(#outer-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
		"inner-filter": innerFilter, "outer-filter": outerFilter,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("inner Mask-content combined-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested Mask failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("nested Mask failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested Mask failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same nested effect graph
	// with the same destination, background, budget, and recursion maps.
	innerFilter.children = innerFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
}

// Source: background_nested_new_accumulate_new_pattern_cache_test.go
func TestNestedNewAccumulateNewPatternCacheOwnershipAndUnwind(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background: %v", err)
	}
	makePattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "white",
			}}},
			budget: budget,
		}
	}
	pattern := makePattern("new-accumulate-new")
	outerTile := pattern.contextualTile(bounds, identity(), nil)
	if outerTile == nil {
		t.Fatal("build outer Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 {
		t.Fatal("outer Pattern cache was not initialized")
	}

	restoreOuterAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	outerAccumulate := budget.background
	if outerAccumulate.parent != outer {
		t.Fatal("outer accumulate frame is not linked to outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity(), nil); got != outerTile {
		t.Fatal("outer accumulate frame changed nearest-new Pattern cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if inner.parent != outerAccumulate || inner == outer {
		t.Fatal("inner new frame is not nested below outer accumulate")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background: %v", err)
	}
	innerTile := pattern.contextualTile(bounds, identity(), nil)
	if innerTile == nil || innerTile == outerTile {
		t.Fatal("inner new frame reused the outer Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested cache before publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	if budget.background.parent != inner {
		t.Fatal("inner accumulate frame is not linked to inner new frame")
	}
	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 30, G: 210, B: 70, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	// The lazy surface allocation advances the initial generation to 1;
	// publishing this contribution changes its pixels and advances it again.
	if inner.generation != 2 {
		t.Fatalf("inner generation after accumulate publication = %d, want 2", inner.generation)
	}
	refreshedInnerTile := pattern.contextualTile(bounds, identity(), nil)
	if refreshedInnerTile == nil || refreshedInnerTile == innerTile {
		t.Fatal("inner Pattern cache was not refreshed after accumulate publication")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("cache after inner publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate()
	if budget.background != inner || inner.generation != 2 {
		t.Fatal("restoring inner accumulate did not preserve the published inner generation")
	}
	if got := pattern.contextualTile(bounds, identity(), nil); got != refreshedInnerTile {
		t.Fatal("inner Pattern tile was not reusable after accumulate unwind")
	}
	restoreInner()
	if budget.background != outerAccumulate {
		t.Fatal("inner new unwind did not restore outer accumulate frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("inner scope retained Pattern cache resources: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("shared Pattern retained an inner fast-path reference after inner scope exit")
	}
	if got := pattern.contextualTile(bounds, identity(), nil); got != outerTile {
		t.Fatal("outer Pattern tile was not restored after nested new/accumulate/new unwind")
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("outer accumulate unwind did not restore outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity(), nil); got != outerTile {
		t.Fatal("outer Pattern tile changed after outer accumulate unwind")
	}
	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final unwind leaked resources: frame=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_pattern_filter_failure_retry_cache_test.go
func TestNestedBackgroundPatternFilterFailurePreservesAncestorCacheAndRetries(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate ancestor Background: %v", err)
	}

	outerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-ancestor",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	outerTile := outerPattern.contextualTile(bounds, identity(), nil)
	if outerTile == nil {
		t.Fatal("build ancestor Pattern tile")
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache initialization: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate nested Background: %v", err)
	}
	brokenFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.5", "height": "1",
			"fill": "blue", "filter": "url(#nested-broken-filter)",
		},
	}
	innerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-child",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"nested-broken-filter": brokenFilter},
		budget: budget,
	}
	outerNested := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-parent",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#nested-child)",
		}}},
		patterns: map[string]*svgPattern{"nested-child": innerPattern},
		budget: budget,
	}
	nestedTarget := outerNested.contextualTile(bounds, identity(), nil)
	if nestedTarget != nil {
		t.Fatal("parent Pattern published a tile after its nested Pattern Filter failed")
	}
	if budget.background != inner {
		t.Fatal("failed nested Pattern Filter changed the active inner Background frame")
	}
	var ancestorEntry patternContextEntry
	ancestorEntries := 0
	for key, entry := range cache.entries {
		if key.background != outer || key.backgroundGeneration != outer.generation ||
			key.backgroundScope != outer ||
			!strings.HasPrefix(key.definitionID, "nested-filter-failure-ancestor") {
			continue
		}
		ancestorEntry = entry
		ancestorEntries++
	}
	if len(cache.entries) != 1 || ancestorEntries != 1 || ancestorEntry.tile != outerTile {
		var actual []string
		for key, entry := range cache.entries {
			actual = append(actual, fmt.Sprintf(
				"definition=%q background=%p generation=%d scope=%p tile=%p",
				key.definitionID, key.background, key.backgroundGeneration,
				key.backgroundScope, entry.tile))
		}
		t.Fatalf("failed nested Pattern build damaged ancestor cache: entries=%d ancestorEntries=%d outer=%p generation=%d expectedTile=%p actual=%v",
			len(cache.entries), ancestorEntries, outer, outer.generation, outerTile, actual)
	}
	if cache.pixels != 16 || budget.usedPixels != 48 {
		t.Fatalf("failed nested Pattern resource accounting: cache=%d reserved=%d, want 16/48",
			cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("failed nested Pattern Filter mutated ancestor tile pixels")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed nested Pattern left active build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	// Repair only the nested Filter and retry with the same live frames/cache.
	delete(innerChild.attrs, "filter")
	retried := outerNested.contextualTile(bounds, identity(), nil)
	if retried == nil {
		t.Fatal("nested Pattern did not recover after repairing its Filter")
	}
	if len(cache.entries) != 3 || cache.pixels != 48 || budget.usedPixels != 80 {
		t.Fatalf("successful nested retry accounting: entries=%d cache=%d reserved=%d, want 3/48/80",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) || outerPattern.contextualTile(bounds, identity(), nil) != outerTile {
		t.Fatal("successful nested retry changed or evicted ancestor Pattern tile")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner scope exit did not retain only ancestor resources: frame=%p entries=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		outerNested.lastContextTile != nil || outerNested.lastContextValid ||
		outerNested.lastContextCache != nil || outerNested.lastContextBackground != nil {
		t.Fatal("nested Pattern definitions retained fast-path references after scope exit")
	}
	if outerPattern.contextualTile(bounds, identity(), nil) != outerTile || !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("ancestor Pattern cache was not reusable after nested failure, retry, and unwind")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("closing empty cache changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: background_nested_pattern_generation_scope_unwind_test.go
func TestNestedBackgroundGenerationRefreshReleasesChildPatternTilesAndRestoresParentCache(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2,
	}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	rootFrame := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate root backdrop: %v", err)
	}
	pattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "red",
			}}},
			budget: budget,
		}
	}
	rootPattern := pattern("nested-generation-root")
	rootTile := rootPattern.contextualTile(bounds, identity(), nil)
	if rootTile == nil {
		t.Fatal("build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache: cache=%p entries=%d pixels=%d", cache, len(cache.entries), cache.pixels)
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	childFrame := budget.background
	if childFrame == rootFrame || childFrame.parent == nil {
		t.Fatal("nested new Background frame was not isolated from root")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate child backdrop: %v", err)
	}
	childPattern := pattern("nested-generation-child")
	firstChildTile := childPattern.contextualTile(bounds, identity(), nil)
	if firstChildTile == nil || firstChildTile == rootTile {
		t.Fatal("build independent child-scope Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("initial nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	secondChildTile := childPattern.contextualTile(bounds, identity(), nil)
	if secondChildTile == nil || secondChildTile == firstChildTile {
		t.Fatal("child Pattern reused a tile from the previous Background generation")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("refreshed nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextBackground != childFrame ||
		childPattern.lastContextBackgroundGeneration != childFrame.generation {
		t.Fatal("child Pattern fast path does not identify the refreshed child generation")
	}

	// An out-of-order parent restore must not pop the active child frame or
	// invalidate either frame's Pattern cache. The same closure must remain
	// usable once the child has been restored.
	restoreRoot()
	if budget.background != childFrame || len(cache.entries) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatal("out-of-order root restore changed the active child scope or its cache ownership")
	}

	restoreChild()
	if budget.background != rootFrame {
		t.Fatal("leaving nested Background scope did not restore exact root frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("child scope retained stale Pattern or backdrop resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextTile != nil || childPattern.lastContextValid ||
		childPattern.lastContextCache != nil || childPattern.lastContextBackground != nil {
		t.Fatal("child Pattern retained a fast-path reference after its Background scope exited")
	}
	if got := rootPattern.contextualTile(bounds, identity(), nil); got != rootTile {
		t.Fatal("root Pattern cache was not reusable after child generation refresh and unwind")
	}
	if budget.usedPixels != 8 || len(cache.entries) != 1 {
		t.Fatalf("root cache reuse changed resource accounting: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final scope cleanup leaked resources: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_pattern_parent_partial_failure_test.go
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

	if tile := parent.contextualTile(bounds, identity(), nil); tile != nil {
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
	// The child Pattern uses userSpaceOnUse tile units (3×2) but
	// objectBoundingBox content units. Its 1×1 content rectangle therefore
	// covers the tile origin, not the whole 3×2 tile. Sample an interior
	// pixel of that content rather than (1,1), which lies outside it.
	if got := childTile.RGBAAt(0, 0); got.B < 240 || got.A < 240 {
		t.Fatalf("completed child tile pixel = %#v, want opaque blue", got)
	}

	// Repair only the parent's trailing content node. The already completed
	// child tile must be reused rather than rasterized again.
	parent.content = parent.content[:1]
	retried := parent.contextualTile(bounds, identity(), nil)
	if retried == nil {
		t.Fatal("parent Pattern did not recover after removing the failing child element")
	}
	if len(cache.entries) != 2 || cache.pixels != 12 || budget.usedPixels != 24 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d reserved=%d, want 2/12/24",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := parent.contextualTile(bounds, identity(), nil); got != retried {
		t.Fatal("parent retry did not publish a reusable completed tile")
	}
	if got := child.contextualTile(bounds, identity(), nil); got != childTile {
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

// Source: background_nested_pattern_scope_error_retry_test.go
func TestNestedBackgroundPatternFilterSourceErrorReleasesInnerOwnersAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="inner-red" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="inner-blue" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
		</defs>
		<g id="nested-source" enable-background="new">
			<rect x="0" y="0" width="2" height="4" fill="url(#inner-red)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#inner-blue)"/>
			<rect x="0" y="0" width="-1" height="1" fill="white"/>
		</g>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Pattern source error fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	gradients := parseGradients(root)
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	outerPattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "ancestor-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := outerPattern.contextualTile(target, identity(), nil)
	if outerTile == nil {
		t.Fatal("ancestor contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache was not initialized: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	outerSurface := outer.surface

	render := func() error {
		return renderNodeWithBackgroundCapture(dst, ids["nested-source"], base,
			identity(), gradients, patterns, ids, make(map[string]bool),
			make(map[string]bool), budget)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		err = render()
		if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
			t.Fatalf("nested source attempt %d error = %v, want negative rectangle dimensions", attempt, err)
		}
		if budget.background != outer {
			t.Fatalf("failed nested source attempt %d did not restore ancestor Background frame", attempt)
		}
		if outer.surface != outerSurface || outer.surface == nil {
			t.Fatalf("failed nested source attempt %d released or replaced ancestor surface", attempt)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.pixels != 4 ||
			budget.usedPixels != 20 {
			t.Fatalf("failed nested source attempt %d leaked child resources or damaged ancestor cache: entries=%d owners=%d cachePixels=%d reserved=%d",
				attempt, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}
		ancestorTileFound := false
		for _, entry := range cache.entries {
			if entry.tile == outerTile {
				ancestorTileFound = true
				break
			}
		}
		if !ancestorTileFound {
			t.Fatalf("failed nested source attempt %d removed ancestor Pattern tile", attempt)
		}
		if outerPattern.contextualTile(target, identity(), nil) != outerTile {
			t.Fatalf("failed nested source attempt %d failed to reuse ancestor Pattern tile", attempt)
		}
		if !bytes.Equal(outerTile.Pix, outerPixels) {
			t.Fatalf("failed nested source attempt %d mutated ancestor Pattern pixels", attempt)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("failed nested source attempt %d leaked Filter stack: %v", attempt, budget.filterStack)
		}
	}

	// Repair the deliberately malformed child and retry through the same real
	// nested Background capture path. The successful child scope must also
	// invalidate its two Pattern owners on exit, leaving only the ancestor.
	ids["nested-source"].children[2].attrs["width"] = "1"
	if err := render(); err != nil {
		t.Fatalf("nested source retry after repairing child: %v", err)
	}
	if budget.background != outer || outer.surface != outerSurface {
		t.Fatal("successful nested source retry changed ancestor Background ownership")
	}
	ancestorTileFound := false
	for _, entry := range cache.entries {
		if entry.tile == outerTile {
			ancestorTileFound = true
			break
		}
	}
	if len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		!ancestorTileFound || cache.pixels != 4 || budget.usedPixels != 20 {
		t.Fatalf("successful nested source retry retained child cache resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if outerPattern.contextualTile(target, identity(), nil) != outerTile ||
		!bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("successful nested source retry did not preserve ancestor Pattern tile")
	}

	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 ||
		len(cache.fastPatterns) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("ancestor scope exit leaked resources: background=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: background_nested_scope_generation_transitions_test.go
func TestNestedBackgroundGenerationAndPatternIdentityAcrossScopeTransitions(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2,
		background: &backgroundContext{
			mode: enableBackgroundAccumulate,
			value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true},
		},
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("nested-background-transitions", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("active Background context did not produce a Pattern key")
		}
		return got
	}
	push := func(mode enableBackgroundMode) func() {
		return budget.pushBackgroundScope(enableBackground{
			mode: mode, regionValid: true,
		})
	}

	restoreOuter := push(enableBackgroundNew)
	outer := budget.background
	outerDst := image.NewRGBA(bounds)
	outerDst.SetRGBA(0, 0, color.RGBA{R: 40, A: 255})
	if err := budget.seedCurrentBackgroundScope(outerDst); err != nil {
		t.Fatalf("seed outer new scope: %v", err)
	}
	if outer.generation != 1 || outer.surface == nil {
		t.Fatalf("outer seed state = generation %d, surface %p; want generation 1 and a surface", outer.generation, outer.surface)
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("outer new scope imported pre-scope destination pixel = %#v, want transparent", got)
	}
	outerSeedKey := key()

	restoreOuterAccumulate := push(enableBackgroundAccumulate)
	outerLayer := image.NewRGBA(bounds)
	outerLayer.SetRGBA(1, 0, color.RGBA{G: 90, A: 255})
	budget.accumulateBackgroundSurface(outerLayer, 1)
	if outer.generation != 2 {
		t.Fatalf("outer generation after outer accumulate = %d, want 2", outer.generation)
	}
	outerUpdatedKey := key()
	if outerUpdatedKey == outerSeedKey {
		t.Fatal("outer accumulate contribution did not invalidate the outer Pattern key")
	}

	restoreInner := push(enableBackgroundNew)
	inner := budget.background
	innerDst := image.NewRGBA(bounds)
	innerDst.SetRGBA(2, 0, color.RGBA{B: 120, A: 255})
	if err := budget.seedCurrentBackgroundScope(innerDst); err != nil {
		t.Fatalf("seed inner new scope: %v", err)
	}
	if inner.generation != 1 || inner.surface == nil {
		t.Fatalf("inner seed state = generation %d, surface %p; want generation 1 and a surface", inner.generation, inner.surface)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("inner inherited pre-scope outer destination pixel = %#v, want transparent", got)
	}
	if got := inner.surface.RGBAAt(1, 0); got != (color.RGBA{G: 90, A: 255}) {
		t.Fatalf("inner inherited accumulated outer pixel = %#v, want outer green pixel", got)
	}
	if got := inner.surface.RGBAAt(2, 0); got != (color.RGBA{}) {
		t.Fatalf("inner imported pre-scope destination pixel = %#v, want transparent", got)
	}
	innerSeedKey := key()
	if innerSeedKey == outerUpdatedKey {
		t.Fatal("inner new scope reused its ancestor Pattern cache identity")
	}

	restoreInnerAccumulate := push(enableBackgroundAccumulate)
	innerLayer := image.NewRGBA(bounds)
	innerLayer.SetRGBA(0, 1, color.RGBA{R: 200, A: 255})
	budget.accumulateBackgroundSurface(innerLayer, 1)
	if inner.generation != 2 || outer.generation != 2 {
		t.Fatalf("inner accumulate generations = inner %d, outer %d; want 2 and 2", inner.generation, outer.generation)
	}
	innerUpdatedKey := key()
	if innerUpdatedKey == innerSeedKey {
		t.Fatal("inner accumulate contribution did not invalidate the inner Pattern key")
	}
	restoreInnerAccumulate()

	restoreInner()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate || budget.background.parent != outer {
		t.Fatal("popping inner new scope did not restore the outer accumulate frame")
	}
	if got := key(); got != outerUpdatedKey {
		t.Fatal("popping inner new scope did not restore the updated outer Pattern identity")
	}
	if got := outer.surface.RGBAAt(0, 1); got.A != 0 {
		t.Fatalf("inner contribution leaked into outer Background surface: %#v", got)
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("popping outer accumulate scope did not restore the outer new frame")
	}
	outerFinalLayer := image.NewRGBA(bounds)
	outerFinalLayer.SetRGBA(2, 1, color.RGBA{G: 210, A: 255})
	budget.accumulateBackgroundSurface(outerFinalLayer, 1)
	if outer.generation != 3 {
		t.Fatalf("outer generation after resumed accumulation = %d, want 3", outer.generation)
	}
	if got := key(); got == outerUpdatedKey {
		t.Fatal("resumed outer accumulation did not invalidate the restored Pattern key")
	}

	restoreOuter()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate {
		t.Fatal("popping outer new scope did not restore the root Background frame")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("nested Background scope cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}

// Source: background_nested_scope_pattern_cache_identity_test.go
func TestPatternContextKeyFollowsPushedNestedBackgroundScopes(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		generation: 11,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
		background: outer,
	}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("scope-lifecycle", bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid Background scope did not produce a Pattern context key")
		}
		return got
	}

	outerKey := key()

	// An accumulate frame is transparent to BackgroundImage/BackgroundAlpha
	// lookup and therefore must preserve the nearest ancestor new-frame key.
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulateFrame := budget.background
	if got := key(); got != outerKey {
		t.Fatal("accumulate frame unexpectedly shadowed its ancestor Background cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: true,
	})
	innerFrame := budget.background
	if innerFrame == accumulateFrame || innerFrame.parent != accumulateFrame {
		t.Fatal("nested new frame was not linked to the active accumulate frame")
	}
	if !innerFrame.available {
		t.Fatal("valid nested new frame unexpectedly disabled Background access")
	}
	innerKey := key()
	if innerKey == outerKey {
		t.Fatal("nested new frame reused its ancestor Pattern cache identity")
	}

	// Restore in stack order, as renderNodeContent does with deferred closures.
	restoreInner()
	if budget.background != accumulateFrame {
		t.Fatal("leaving nested new scope did not restore the exact accumulate frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("leaving nested new scope did not restore the ancestor cache identity")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("leaving accumulate scope did not restore the exact outer frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("outer cache identity changed after all nested scopes were popped")
	}
}

// Source: background_nested_scope_render_error_cleanup_test.go
func TestNestedNewBackgroundScopeRenderErrorRestoresParentAndReleasesChildSurfaces(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<g id="nested" enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" transform="translate("/>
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
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "transform") {
		t.Fatalf("nested render error = %v, want malformed child transform error", err)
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
	tile := pattern.contextualTile(targetBounds, identity(), nil)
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
		if pattern.contextualTile(targetBounds, identity(), nil) == nil {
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
	outerTile := pattern.contextualTile(targetBounds, identity(), nil)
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
	innerTile := pattern.contextualTile(targetBounds, identity(), nil)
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
	reusedOuterTile := pattern.contextualTile(targetBounds, identity(), nil)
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
	outerTile := outerPattern.contextualTile(targetBounds, identity(), nil)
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
		tile := pattern.contextualTile(targetBounds, identity(), nil)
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

	if got := outerPattern.contextualTile(targetBounds, identity(), nil); got != outerTile {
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
	ownerTile := pattern.contextualTile(target, identity(), nil)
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

	snapshotTile := pattern.contextualTile(target, identity(), nil)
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
	if got := pattern.contextualTile(target, identity(), nil); got != ownerTile {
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

// Source: background_nested_snapshot_allocation_failure_pattern_cache_retry_test.go
func TestNestedSnapshotAllocationFailurePreservesOuterPatternCacheForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	addPattern := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA, *svgPattern) {
		t.Helper()
		key := patternContextKey{
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern tile %q", id)
		}
		pattern := &svgPattern{
			lastContextTile: tile, lastContextValid: true,
			lastContextCache: cache, lastContextBackground: frame,
			lastContextBackgroundGeneration: frame.generation,
		}
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
		return key, tile, pattern
	}

	ownerKey, ownerTile, ownerPattern := addPattern("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile, outerPattern := addPattern("nested-snapshot-outer", outer)
	ownedPixels := budget.usedPixels
	if ownedPixels != 16 || cache.pixels != 8 || len(cache.entries) != 2 {
		t.Fatalf("outer snapshot accounting: reserved=%d cache=%d entries=%d, want 16/8/2",
			ownedPixels, cache.pixels, len(cache.entries))
	}

	// The second snapshot must fail without disturbing the already-live outer
	// snapshot or either frame's Pattern tile and fast-path owner.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot allocation unexpectedly succeeded beyond the pixel budget")
	}
	if budget.background != outer || outer.surface == nil || outer.release == nil ||
		budget.usedPixels != failedReservation {
		t.Fatal("failed nested snapshot allocation changed the active outer frame or reservation")
	}
	if budget.patternContexts != cache || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 8 || len(cache.fastPatterns) != 2 {
		t.Fatal("failed nested snapshot allocation changed existing Pattern cache entries")
	}
	if ownerPattern.lastContextTile != ownerTile || !ownerPattern.lastContextValid ||
		ownerPattern.lastContextCache != cache || ownerPattern.lastContextBackground != owner ||
		outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("failed nested snapshot allocation invalidated a live Pattern fast path")
	}

	// Restore the real reservation baseline and retry the nested snapshot.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("nested snapshot retry: %v", err)
	}
	inner := budget.background
	innerKey, innerTile, _ := addPattern("nested-snapshot-inner", inner)
	if inner == outer || budget.usedPixels != ownedPixels+8 ||
		len(cache.entries) != 3 || cache.entries[innerKey].tile != innerTile {
		t.Fatal("successful nested snapshot retry did not establish an independent cache owner")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot restore did not preserve owner and outer Pattern cache entries")
	}
	if _, exists := cache.entries[innerKey]; exists || budget.usedPixels != ownedPixels {
		t.Fatal("inner snapshot restore retained its cache tile or surface reservation")
	}
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile || budget.usedPixels != 8 {
		t.Fatal("outer snapshot restore did not preserve owner Pattern cache resources")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		ownerPattern.lastContextTile != nil || ownerPattern.lastContextValid ||
		outerPattern.lastContextTile != nil || outerPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_snapshot_allocation_failure_retry_test.go
func TestNestedBackgroundSnapshotAllocationFailureCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, G: 40, B: 20, A: 192})

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	if outer == nil || outer == owner || outer.parent != owner {
		t.Fatal("outer snapshot did not become a child of the owner frame")
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("outer snapshot pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})

	// Consume every remaining temporary pixel so the nested snapshot fails
	// before it can publish a child frame. The already-published outer
	// snapshot must remain active and unchanged.
	remaining := maxTemporarySurfacePixels - budget.usedPixels
	releasePressure, err := budget.reservePixels(remaining)
	if err != nil {
		t.Fatalf("reserve remaining temporary-pixel budget: %v", err)
	}
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded with an exhausted pixel budget")
	}
	if budget.background != outer {
		t.Fatal("failed nested snapshot changed the active Background frame")
	}
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("failed nested snapshot modified outer pixels: %#v", got)
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("reservation after failed nested snapshot = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels)
	}

	releasePressure()
	if budget.usedPixels != 8 {
		t.Fatalf("reservation after releasing pressure = %d, want owner+outer 8", budget.usedPixels)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested Background snapshot: %v", err)
	}
	inner := budget.background
	if inner == nil || inner == outer || inner.parent != outer {
		t.Fatal("retried nested snapshot did not become a child of the outer snapshot")
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("inner snapshot did not preserve inherited owner pixel: %#v", got)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("inner snapshot did not copy current outer snapshot pixel: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner snapshot restore did not reinstate outer frame")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
}

// Source: background_nested_snapshot_copy_on_write_test.go
func TestBackgroundSnapshotNestedCopyOnWriteAndRestore(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(2, 3, color.RGBA{R: 200, A: 128})
	ownerSurface.SetRGBA(3, 4, color.RGBA{G: 160, A: 192})
	ownerPixels := append([]byte(nil), ownerSurface.Pix...)

	owner := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface: ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}
	base := budget.usedPixels

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer background snapshot: %v", err)
	}
	outer := budget.background
	if outer == owner || outer.surface == owner.surface {
		t.Fatal("outer snapshot must own a distinct surface")
	}
	if got := outer.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot initial pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(2, 3, color.RGBA{B: 255, A: 255})
	if got := owner.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot mutation leaked into owner: %#v", got)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested background snapshot: %v", err)
	}
	inner := budget.background
	if inner == outer || inner.surface == outer.surface {
		t.Fatal("nested snapshot must own a distinct surface")
	}
	if got := inner.surface.RGBAAt(2, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("nested snapshot did not copy active outer snapshot: %#v", got)
	}
	inner.surface.SetRGBA(3, 4, color.RGBA{R: 255, A: 255})
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot mutation leaked into outer snapshot: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("nested snapshot restore selected frame %p, want outer %p", budget.background, outer)
	}
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot changed outer pixel after restore: %#v", got)
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer snapshot restore selected frame %p, want owner %p", budget.background, owner)
	}
	if !equalBytes(owner.surface.Pix, ownerPixels) {
		t.Fatal("nested snapshot lifecycle mutated the original owner surface")
	}
	if budget.usedPixels != base {
		t.Fatalf("temporary pixel budget after nested restores = %d, want %d", budget.usedPixels, base)
	}

	// Restores are one-shot; a duplicate call must not pop a newer scope.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("duplicate snapshot restore changed active owner to %p", budget.background)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Source: background_nested_snapshot_out_of_order_pattern_cache_test.go
func TestNestedSnapshotOutOfOrderRestorePreservesAncestorPatternCacheOwnership(t *testing.T) {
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
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern cache tile %q", id)
		}
		return key, tile
	}

	ownerKey, ownerTile := addEntry("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile := addEntry("nested-snapshot-outer", outer)

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner Background snapshot: %v", err)
	}
	inner := budget.background
	innerKey, innerTile := addEntry("nested-snapshot-inner", inner)
	if owner == outer || outer == inner || len(cache.entries) != 3 {
		t.Fatal("nested snapshots did not establish three independent cache owners")
	}
	if budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatalf("initial resource accounting: reserved=%d cache=%d, want 24/12",
			budget.usedPixels, cache.pixels)
	}

	// The outer restore is deliberately attempted while its inner snapshot
	// remains active. It must leave every frame's Pattern tile reachable.
	restoreOuter()
	if budget.background != inner || len(cache.entries) != 3 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile ||
		cache.entries[innerKey].tile != innerTile ||
		budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatal("out-of-order outer restore changed nested snapshot/cache ownership")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot exit did not invalidate only the inner Pattern entry")
	}
	if _, exists := cache.entries[innerKey]; exists ||
		budget.usedPixels != 16 || cache.pixels != 8 {
		t.Fatalf("inner snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	// The outer closure must remain retryable after the inner snapshot exits.
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile {
		t.Fatal("outer snapshot retry did not restore owner while preserving owner cache")
	}
	if _, exists := cache.entries[outerKey]; exists ||
		budget.usedPixels != 8 || cache.pixels != 4 {
		t.Fatalf("outer snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_snapshot_out_of_order_restore_test.go
func TestBackgroundSnapshotOuterRestoreWaitsForNestedSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, A: 255})
	owner := &backgroundContext{
		mode:      enableBackgroundNew,
		value:     enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface:   ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if outer == owner || inner == outer {
		t.Fatal("each nested snapshot must own a distinct context")
	}
	usedWithBoth := budget.usedPixels

	// An outer restore attempted before its child is restored must not
	// detach the active child or release either snapshot's surface.
	restoreOuter()
	if budget.background != inner {
		t.Fatalf("out-of-order outer restore selected %p, want active inner snapshot %p", budget.background, inner)
	}
	if budget.usedPixels != usedWithBoth {
		t.Fatalf("out-of-order outer restore changed pixel accounting: got %d, want %d", budget.usedPixels, usedWithBoth)
	}
	if inner.surface == nil || outer.surface == nil {
		t.Fatal("out-of-order outer restore released a still-active snapshot surface")
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("inner restore selected %p, want outer snapshot %p", budget.background, outer)
	}
	if outer.surface == nil {
		t.Fatal("inner restore released the parent snapshot surface")
	}

	// The first restore attempt was deferred; retrying it after the child
	// exits must release the outer snapshot and restore the original owner.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer restore selected %p, want original owner %p", budget.background, owner)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("pixel accounting after nested snapshot cleanup = %d, want 0", budget.usedPixels)
	}
	if outer.surface != nil || inner.surface != nil {
		t.Fatal("completed snapshot restores must release both owned surfaces")
	}
}

// Source: background_nested_snapshot_published_accumulate_failure_retry_test.go
func TestNestedSnapshotAllocationFailurePreservesPublishedAccumulateGenerationForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("Pattern cache was not initialized")
	}
	ownerKey := patternContextKey{definitionID: "owner-generation", background: owner, backgroundGeneration: owner.generation}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern tile")
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	initialGeneration := outer.generation
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 1, color.RGBA{R: 180, G: 70, B: 20, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	if outer.generation != initialGeneration+1 {
		t.Fatalf("published generation = %d, want %d", outer.generation, initialGeneration+1)
	}
	publishedGeneration := outer.generation
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("published outer pixel = %#v", got)
	}

	publishedKey := patternContextKey{definitionID: "outer-published-generation", background: outer, backgroundGeneration: publishedGeneration}
	publishedTile, ok := cache.getOrAllocate(publishedKey, bounds, budget)
	if !ok || publishedTile == nil {
		t.Fatal("allocate Pattern tile for published generation")
	}
	ownedPixels, cachePixels := budget.usedPixels, cache.pixels
	entryCount := len(cache.entries)
	if ownedPixels != 16 || cachePixels != 8 || entryCount != 2 {
		t.Fatalf("pre-failure accounting = reserved:%d cache:%d entries:%d, want 24/8/2", ownedPixels, cachePixels, entryCount)
	}

	// Exhaust the remaining reservation without changing the actual owned
	// surface/cache state. A nested snapshot must fail atomically.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded after budget exhaustion")
	}
	if budget.background != accumulate || outer.generation != publishedGeneration ||
		outer.surface.RGBAAt(1, 1) != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) ||
		budget.usedPixels != failedReservation || len(cache.entries) != entryCount ||
		cache.pixels != cachePixels || cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[publishedKey].tile != publishedTile {
		t.Fatal("failed nested snapshot disturbed published backdrop, generation, or live Pattern cache")
	}

	// Retry from the same active accumulate child after restoring the exact
	// reservation count. The new snapshot must observe the published pixels.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested snapshot after budget recovery: %v", err)
	}
	inner := budget.background
	if inner.parent != accumulate || inner.generation != publishedGeneration {
		t.Fatalf("retry snapshot parent/generation = %p/%d, want %p/%d",
			inner.parent, inner.generation, accumulate, publishedGeneration)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("retry snapshot missed published accumulate pixel: %#v", got)
	}
	restoreInner()
	if budget.background != accumulate || budget.usedPixels != ownedPixels {
		t.Fatal("inner restore did not retain published outer frame and reservation")
	}
	restoreAccumulate()
	if budget.background != outer || outer.generation != publishedGeneration {
		t.Fatal("accumulate restore did not reinstate the published outer snapshot")
	}
	restoreOuter()
	if budget.background != owner || owner.surface.RGBAAt(1, 1) != (color.RGBA{}) {
		t.Fatal("private accumulate publication escaped into original owner")
	}
	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 || len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels)
	}
}

// Source: background_nested_snapshot_transformed_region_isolation_test.go
func TestNestedBackgroundSnapshotsReapplyTransformedExplicitRegion(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ownerSurface.SetRGBA(x, y, color.RGBA{R: 12, G: 34, B: 56, A: 255})
		}
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	if outer.regionTransform != transform || outer.regionInverse != owner.regionInverse ||
		outer.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("outer snapshot did not retain transformed region metadata")
	}

	// Simulate an internal producer accidentally writing outside the region
	// after the first snapshot. A second snapshot must independently enforce
	// the inherited region instead of trusting its parent's pixel contents.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(outer, x, y) {
				outer.surface.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			}
		}
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if inner.regionTransform != transform || inner.regionInverse != owner.regionInverse ||
		inner.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("inner snapshot did not retain transformed region metadata")
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := inner.surface.RGBAAt(x, y)
			inside := x == 2 && (y == 0 || y == 1)
			if inside {
				if got != (color.RGBA{R: 12, G: 34, B: 56, A: 255}) {
					t.Errorf("inner snapshot pixel inside transformed region (%d,%d) = %#v, want owner pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("nested snapshot leaked pixel outside transformed region (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner restore did not reinstate outer snapshot")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

// Source: background_nested_svg_ancestor_dual_inputs_snapshot_test.go
func TestNestedSVGFilterRefreshesAncestorBackgroundAlphaAndImage(t *testing.T) {
	render := func(t *testing.T, innerFilter bool) *image.RGBA {
		t.Helper()
		filterDefinition := ""
		filterReference := ""
		if innerFilter {
			filterDefinition = `<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			filterReference = `filter="url(#inner-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + filterDefinition + `
			<filter id="ancestor-dual-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5" ` + filterReference + `/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="yellow"
				filter="url(#ancestor-dual-inputs)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG ancestor dual-input fixture (innerFilter=%t): %v", innerFilter, err)
		}
		return dst
	}

	withInnerFilter := render(t, true)
	withoutInnerFilter := render(t, false)

	// The nested Filter changes the nested SVG's completed contribution.
	// The ancestor's later Filter consumes that published result through
	// both BackgroundAlpha and BackgroundImage. Its output must therefore
	// differ from the control, while pixels beyond the nested viewport must
	// continue to observe only the original half-alpha red backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got == plain {
				t.Errorf("pixel (%d,%d) ancestor alpha with and without nested Filter is unchanged at %d", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with inner Filter: %d vs %d", x, y, got, plain)
			}
			if got < 191 || got > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192", x, y, got)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested SVG Filter did not affect any ancestor dual-input pixels")
	}
}

// Source: background_nested_svg_filter_test.go
func TestNestedSVGViewportFilterBackgroundAlphaRemainsScoped(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG BackgroundAlpha fixture: %v", err)
	}

	// Inside the nested viewport, the inner filter composites a half-alpha
	// red contribution over a half-alpha lime backdrop (alpha ~= 192).
	// The ancestor then consumes that completed nested contribution through
	// BackgroundAlpha once more, producing alpha ~= 239.
	if got := dst.RGBAAt(0, 0).A; got < 238 || got > 240 {
		t.Fatalf("pixel inside nested SVG viewport alpha = %d, want approximately 239", got)
	}
	// The nested SVG viewport clips both its visible contribution and the
	// backdrop published to the ancestor.
	if got := dst.RGBAAt(3, 0).A; got != 0 {
		t.Fatalf("pixel outside nested SVG viewport alpha = %d, want 0", got)
	}
}

// Source: background_nested_svg_mask_background_alpha_filter_test.go
func TestNestedSVGMaskFilterReadsBackgroundWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask BackgroundAlpha fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// The Mask's own Filter reads the active BackgroundAlpha while rendering
	// its offscreen content. Its intermediate white mask must not be
	// published as a painted sibling or replace the ancestor backdrop.
	// The changed mask coverage should affect only the nested SVG viewport;
	// outside that viewport the ancestor still sees the original backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundAlpha Filter is unchanged: %#v", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
			if got.A < 191 || got.A > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192 from original backdrop", x, y, got.A)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content Filter did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_background_image_filter_test.go
func TestNestedSVGMaskFilterReadsBackgroundImageWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-image)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask BackgroundImage fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// BackgroundImage is consumed only while painting the Mask's offscreen
	// content. Its intermediate surface must not become a sibling in the
	// ancestor's backdrop; only the masked nested SVG contribution is
	// published inside the nested viewport.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y); got != plain {
				changedPixels++
			} else {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundImage Filter is unchanged: %#v", x, y, got)
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content BackgroundImage Filter did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_clip_background_filter_test.go
func TestNestedSVGMaskBackgroundFilterContributionRespectsClipPath(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<clipPath id="nested-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="1" height="2"/>
			</clipPath>
			<filter id="ancestor-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)" clip-path="url(#nested-clip)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask/ClipPath background fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInsideClip := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			switch {
			case x == 0:
				if got == plain {
					t.Errorf("pixel inside nested ClipPath (%d,%d) did not reflect Mask-content Background Filter: %#v", x, y, got)
				} else {
					changedInsideClip++
				}
			default:
				if got != plain {
					t.Errorf("Mask-content Filter escaped nested ClipPath at (%d,%d): with=%#v without=%#v", x, y, got, plain)
				}
			}
			if x >= 2 && (got.A < 191 || got.A > 193) {
				t.Errorf("pixel outside nested viewport (%d,%d) alpha=%d, want original ancestor backdrop alpha about 192", x, y, got.A)
			}
		}
	}
	if changedInsideClip == 0 {
		t.Fatal("Mask-content Background Filter did not affect any pixel inside the nested ClipPath")
	}
}

// Source: background_nested_svg_mask_combined_background_inputs_filter_test.go
func TestNestedSVGMaskFilterReadsCombinedBackgroundInputsWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-combined-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-combined-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask combined BackgroundAlpha/BackgroundImage fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// The Mask content Filter reads both background channels from its active
	// nested scope. Its offscreen result must not be published as an ancestor
	// sibling: only the final masked nested-SVG contribution may reach the
	// ancestor backdrop. The later ancestor Filter must therefore behave
	// identically outside the nested viewport.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) with/without combined Mask-content Background Filter is unchanged: %#v", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with combined Mask Filter %#v, without %#v", x, y, got, plain)
			}
			if got.A < 191 || got.A > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192 from original ancestor backdrop", x, y, got.A)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Mask-content Filter did not affect nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_content_clip_background_filter_test.go
func TestNestedSVGMaskContentClipPathConstrainsCombinedBackgroundFilter(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-content-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-content-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<clipPath id="mask-content-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="1" height="2"/>
			</clipPath>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					clip-path="url(#mask-content-clip)" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask-content ClipPath/background fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInsideClip := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if x == 1 {
				if got == plain {
					t.Errorf("pixel inside Mask-content ClipPath (%d,%d) did not reflect combined Background Filter: %#v", x, y, got)
				} else {
					changedInsideClip++
				}
			} else if got != plain {
				t.Errorf("Mask-content Background Filter escaped its ClipPath at (%d,%d): with=%#v without=%#v", x, y, got, plain)
			}
			if x >= 2 && (got.A < 191 || got.A > 193) {
				t.Errorf("pixel outside nested viewport (%d,%d) alpha=%d, want original ancestor backdrop alpha about 192", x, y, got.A)
			}
		}
	}
	if changedInsideClip == 0 {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Mask-content Filter did not affect the clipped mask-content pixel")
	}
}

// Source: background_nested_svg_mask_dual_background_inputs_isolation_test.go
func TestNestedSVGMaskFilterConsumesBothBackgroundInputsWithoutPublishingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-dual-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-masked"/>
				<feComposite in="image-masked" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-dual-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + maskFilter + `
				<mask id="nested-dual-input-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="white" ` + maskFilterRef + `/>
				</mask>
				<filter id="ancestor-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="4" height="2" fill="red" opacity="0.5"/>
				<svg width="2" height="2" overflow="hidden" enable-background="new">
					<rect width="2" height="2" fill="lime" mask="url(#nested-dual-input-mask)"/>
				</svg>
				<rect width="4" height="2" fill="blue" filter="url(#ancestor-background-alpha)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask dual-background Filter (enabled=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withFilter := render(t, true)
	withoutFilter := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				t.Errorf("pixel outside nested Mask viewport (%d,%d) changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("Mask-content Filter consuming both BackgroundImage and BackgroundAlpha did not affect the nested contribution")
	}
}

// Source: background_nested_svg_mask_snapshot_isolation_test.go
func TestNestedSVGMaskDoesNotLeakIntoAncestorBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="white"/>
		</mask>
		<filter id="ancestor-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<svg x="0" y="0" width="2" height="2" overflow="hidden"
			enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="lime"
				mask="url(#left-half)"/>
		</svg>
		<rect x="0" y="0" width="2" height="2" fill="blue"
			filter="url(#ancestor-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG Mask/background snapshot isolation fixture: %v", err)
	}

	// The nested SVG contributes opaque lime only in the left column. Its
	// Mask's white geometry and its private enable-background surface must
	// not leak into the ancestor's published backdrop. The ancestor Filter
	// therefore sees alpha 255 on the left and only the original alpha 128
	// red sibling on the right.
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Errorf("ancestor-filtered pixel under visible nested Mask = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(1, 0), (color.RGBA{R: 64, B: 128, A: 192}); got != want {
		t.Errorf("ancestor-filtered pixel outside nested Mask = %#v, want %#v", got, want)
	}
}

// Source: background_nested_svg_nested_masks_dual_background_isolation_test.go
func TestNestedSVGNestedMasksKeepCombinedBackgroundFiltersInsideViewport(t *testing.T) {
	render := func(t *testing.T, filterNestedMaskContents bool) *image.RGBA {
		t.Helper()
		innerFilter, outerFilter := "", ""
		innerFilterRef, outerFilterRef := "", ""
		if filterNestedMaskContents {
			innerFilter = `<filter id="inner-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			outerFilter = `<filter id="outer-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-mask-background)"`
			outerFilterRef = `filter="url(#outer-mask-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + outerFilter + `
			<mask id="inner-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + innerFilterRef + `/>
			</mask>
			<mask id="outer-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					mask="url(#inner-mask)" ` + outerFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#outer-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG with nested Mask-content Background Filters (enabled=%t): %v", filterNestedMaskContents, err)
		}
		return dst
	}

	withNestedFilters := render(t, true)
	withoutNestedFilters := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withNestedFilters.RGBAAt(x, y)
			plain := withoutNestedFilters.RGBAAt(x, y)
			if x < 2 {
				if got != plain {
					changedInside++
				}
			} else {
				if got != plain {
					t.Errorf("nested Mask-content Background Filters leaked outside nested SVG at (%d,%d): with=%#v without=%#v", x, y, got, plain)
				}
				if got.A < 191 || got.A > 193 {
					t.Errorf("ancestor backdrop outside nested SVG at (%d,%d) alpha=%d, want approximately 192", x, y, got.A)
				}
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("nested Mask-content BackgroundAlpha/BackgroundImage Filters did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_pattern_outer_scope_snapshot_test.go
// A contextual Pattern sampled after a nested new viewport exits must see
// the completed contribution published to the ancestor Background frame.
// The same Pattern definition and target geometry are used in both renders;
// only the nested viewport's contribution changes.
func TestPatternAfterNestedViewportExitUsesRestoredOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="outer-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.5"/>
				<svg x="0" y="0" width="2" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="2" height="2" fill="` + nestedColor + `" opacity="0.75"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#outer-context-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render outer-scope Pattern after nested viewport (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")

	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, want := redNested.RGBAAt(x, y), blueNested.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with its backdrop color: red=%#v blue=%#v", x, y, got, want)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("outer-scope Pattern Filter did not observe the nested viewport's completed BackgroundImage contribution")
	}
}

 
// Reversing non-overlapping nested viewport traversal must not change the
// outer Pattern's contextual result. Each viewport publishes a different
// contribution, but the final outer snapshot is determined by the completed
// backdrop rather than by a stale per-sibling Pattern cache entry.
func TestOuterPatternSnapshotIsStableAcrossNestedViewportSiblingOrder(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.65"/>
		</svg>`
		right := `<svg x="2" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="2" y="0" width="2" height="2" fill="blue" opacity="0.8"/>
		</svg>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-sibling-backdrop">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="sibling-order-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-sibling-backdrop)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.4"/>
				` + left + right + `
				<rect x="0" y="0" width="4" height="2" fill="url(#sibling-order-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport sibling order (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y)
			if got != want {
				t.Errorf("pixel (%d,%d) depends on nested viewport sibling order: forward=%#v reversed=%#v", x, y, got, want)
			}
			if got.A == 0 {
				t.Errorf("outer Pattern output at (%d,%d) is unexpectedly transparent", x, y)
			}
		}
	}
}


// Paint the same Pattern target before and after a nested viewport publishes
// its contribution. The target bounds and transform are identical, so the
// only cache-key input expected to change is the ancestor Background generation.
func TestOuterPatternRebuildsContextTileAfterNestedViewportContribution(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-changing-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="changing-outer-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-changing-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.25"/>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
				<svg x="0" y="0" width="4" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="4" height="2" fill="` + nestedColor + `" opacity="0.6"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render repeated outer Pattern samples around nested contribution (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("second same-geometry Pattern sample did not observe the nested viewport's updated ancestor Background snapshot")
	}
}

// Source: background_nested_viewport_dual_background_pattern_cache_budget_failure_retry_test.go
func TestNestedViewportDualBackgroundFilterBudgetFailurePreservesContextualPatternCache(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#context-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="4" height="4"
			transform="translate(1 0) rotate(90 2 2)" overflow="hidden" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="2" height="4" fill="url(#context-pattern)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#second-context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	cacheTilePixels := append([]byte(nil), cacheTile.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep the completed Pattern tile reserved, allow SourceGraphic, the
	// nested enable-background:new backdrop surface, and the materialized
	// BackgroundAlpha view, then reject the Filter primitive output.
	// BackgroundImage borrows the immutable scope surface without allocation.
	// The nested SourceGraphic now samples two distinct contextual Pattern
	// definitions. Both completed tiles remain cached when the later Filter
	// primitive allocation is rejected.
	patternTilePixels := int64(2 * 8 * 8)
	baseline := int64(maxTemporarySurfacePixels) - 3*int64(bounds.Dx()*bounds.Dy()) - patternTilePixels
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	render := func() error {
		return renderNode(dst, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}

	nestedCacheTiles := make(map[patternContextKey]*image.RGBA)
	nestedCachePixels := make(map[patternContextKey][]byte)
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline+patternTilePixels {
			t.Fatalf("failed attempt %d budget = %d, want baseline plus retained nested Pattern tile %d", attempt, budget.usedPixels, baseline+patternTilePixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 3 ||
			cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}
		for key, entry := range cache.entries {
			if key == cacheKey {
				continue
			}
			if entry.tile == nil {
				t.Fatalf("failed attempt %d retained a nil nested Pattern tile", attempt)
			}
			if previous := nestedCacheTiles[key]; previous != nil && previous != entry.tile {
				t.Fatalf("failed attempt %d rebuilt nested Pattern cache entry %q", attempt, key.definitionID)
			}
			nestedCacheTiles[key] = entry.tile
			if nestedCachePixels[key] == nil {
				nestedCachePixels[key] = append([]byte(nil), entry.tile.Pix...)
			}
		}
		if len(nestedCacheTiles) != 2 {
			t.Fatalf("failed attempt %d cached %d nested Pattern tiles, want two", attempt, len(nestedCacheTiles))
		}
		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		for key, tile := range nestedCacheTiles {
			if !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
				t.Fatalf("failed attempt %d mutated nested contextual Pattern tile %q", attempt, key.definitionID)
			}
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked scopes: filter=%v mask=%v use=%v clip=%v",
				attempt, budget.filterStack, budget.maskStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("budget after pressure release = %d, want cache reservation %d", budget.usedPixels, cache.pixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 3 ||
		cache.entries[cacheKey].tile != cacheTile || len(nestedCacheTiles) != 2 {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	for key, tile := range nestedCacheTiles {
		if cache.entries[key].tile != tile || !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
			t.Fatalf("successful retry replaced or mutated nested contextual Pattern tile %q", key.definitionID)
		}
	}
	if budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("budget after successful retry = %d, want retained cache pixels %d", budget.usedPixels, cache.pixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish nested viewport dual-background output")
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}

// Source: background_nested_viewport_filter_scope_cleanup_budget_failure_retry_test.go
func TestNestedViewportFilterAllocationFailureInvalidatesInnerPatternsAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<pattern id="ancestor-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="1" fill="green" opacity="0.5"/>
			</pattern>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="8" height="8"
			fill="url(#ancestor-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="8" height="8"
			transform="translate(1 0) rotate(90 2 2)" overflow="visible" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="4" height="8" fill="url(#context-pattern)"/>
			<rect x="4" y="0" width="4" height="8" fill="url(#second-context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 8, 8)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	patternBasePixels := budget.usedPixels
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	backdrop := budget.background.surface
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	cacheTilePixels := append([]byte(nil), cacheTile.Pix...)
	background := budget.background
	if cacheKey.background != background {
		t.Fatal("ancestor Pattern cache entry is not owned by the ancestor Background frame")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// The two nested Pattern tiles are deliberately one pixel each. Their
	// transient peak (SourceGraphic, child Background surface, capture layer,
	// and both tiles) fits within this headroom. After the child scope exits,
	// SourceGraphic, the first Filter output, and BackgroundAlpha fit; the
	// second Filter output exceeds the remaining budget. The child scope must
	// release both Pattern tiles before Filter evaluation reaches that point.
	baseline := int64(maxTemporarySurfacePixels) - 7*int64(bounds.Dx()*bounds.Dy())/2
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	defer releasePressure()
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	renderTo := func(target *image.RGBA) error {
		return renderNode(target, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}
	render := func() error { return renderTo(dst) }

	// First exercise the exact nested viewport without its Filter. The two
	// child Pattern definitions must paint visible pixels, then their child
	// Background scope must evict both cache entries while retaining the
	// independently owned ancestor Pattern entry.
	filterValue := ids["nested-target"].attrs["filter"]
	ids["nested-target"].attrs["filter"] = ""
	warm := image.NewRGBA(bounds)
	if err := renderTo(warm); err != nil {
		t.Fatalf("warm nested viewport Pattern scope: %v", err)
	}
	ids["nested-target"].attrs["filter"] = filterValue
	warmPainted, warmRed, warmBlue := false, false, false
	for i := 0; i < len(warm.Pix); i += 4 {
		if warm.Pix[i+3] == 0 {
			continue
		}
		warmPainted = true
		warmRed = warmRed || warm.Pix[i] > warm.Pix[i+2]
		warmBlue = warmBlue || warm.Pix[i+2] > warm.Pix[i]
	}
	if !warmPainted || !warmRed || !warmBlue {
		t.Fatalf("nested viewport Pattern warm-up did not paint both child definitions: painted=%t red=%t blue=%t",
			warmPainted, warmRed, warmBlue)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatalf("nested viewport warm-up retained child Pattern owners: entries=%d owners=%d",
			len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after nested viewport warm-up = %d, want pressure baseline %d",
			budget.usedPixels, baseline)
	}

	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("failed attempt %d budget = %d, want pressure baseline after nested-scope cleanup %d", attempt, budget.usedPixels, baseline)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}

		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		if budget.background != background || background.surface != backdrop ||
			!bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed ancestor Background ownership or pixels", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked Filter/use/clip scopes", attempt)
		}
	}
	releasePressure()
	ancestorPixels := int64(bounds.Dx() * bounds.Dy())
	wantRetainedPixels := patternBasePixels + int64(cache.pixels) + ancestorPixels
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after pressure release = %d, want static Pattern, ancestor surface, and cache reservations %d", budget.usedPixels, wantRetainedPixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after successful retry = %d, want retained static Pattern, ancestor surface, and cache pixels %d", budget.usedPixels, wantRetainedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish nested viewport dual-background output")
	}
	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("ancestor scope exit retained cache owners: entries=%d owners=%d", len(cache.entries), len(cache.fastPatterns))
	}
	budget.closePatternContextCache()
	releasePatterns()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}

// Source: background_nested_viewport_pattern_alpha_refresh_test.go
// BackgroundAlpha consumed by a Pattern child Filter must track mutations
// inside the active nested SVG enable-background:new scope.
func TestNestedViewportPatternContentFilterRefreshesBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, makeBackdropOpaque bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if makeBackdropOpaque {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="nested-alpha-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background-alpha)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundAlpha fixture (opaque=%t): %v", makeBackdropOpaque, err)
		}
		return dst
	}

	translucent := render(t, false)
	opaque := render(t, true)
	before, after := translucent.RGBAAt(1, 1), opaque.RGBAAt(1, 1)
	if before.A >= after.A {
		t.Fatalf("nested viewport Pattern-content Filter did not observe refreshed BackgroundAlpha: translucent=%#v opaque=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("opaque nested BackgroundAlpha produced transparent Pattern content: %#v", after)
	}
}

// Source: background_nested_viewport_pattern_content_filter_test.go
// A Pattern child Filter must resolve BackgroundImage against the active
// nested SVG enable-background:new frame. Repainting the same target after a
// backdrop mutation must therefore build a fresh contextual tile rather than
// reuse the tile captured from the earlier nested viewport snapshot.
func TestNestedViewportPatternContentFilterRefreshesBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background">
					<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="nested-contextual-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundImage fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(1, 1), withMutation.RGBAAt(1, 1)
	if before == after {
		t.Fatalf("nested viewport Pattern-content Filter reused a stale BackgroundImage snapshot: before=%#v after=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("refreshed nested viewport Pattern-content Filter unexpectedly became transparent: %#v", after)
	}
}

// Source: background_nested_viewport_pattern_percentage_snapshot_test.go
func TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="nested-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2" fill="url(#nested-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested-viewBox Pattern backdrop fixture: %v", err)
	}

	// The active nested viewBox is 4x2 user units mapped to an 8x4
	// viewport. Pattern width=50% therefore produces a 2-unit tile
	// (four device pixels); each tile paints its first one-unit column.
	for _, point := range [][2]int{{0, 0}, {1, 3}, {4, 0}, {5, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in nested viewport Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{2, 0}, {3, 3}, {6, 0}, {7, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in nested viewport Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_new_accumulate_new_accumulate_feimage_dual_inputs_test.go
func TestNewAccumulateNewAccumulateNestedFeImagePublishesDualBackdropResult(t *testing.T) {
	render := func(t *testing.T, innerReadsBackdrop bool) *image.RGBA {
		t.Helper()
		innerFilter, innerReference := "", ""
		if innerReadsBackdrop {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="mixed"/>
				<feComposite in="mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="deep-feimage">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="ancestor-observer">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<rect id="inner-target" width="2" height="2" fill="lime" opacity="0.65" ` + innerReference + `/>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="red" opacity="0.35"/>
			<g enable-background="accumulate" opacity="0.75">
				<g enable-background="new">
					<rect width="2" height="2" fill="green" opacity="0.4"/>
					<g enable-background="accumulate" opacity="0.6">
						<rect width="2" height="2" fill="blue" opacity="0.65" filter="url(#deep-feimage)"/>
						<rect width="2" height="2" fill="white" opacity="0.25"/>
					</g>
				</g>
			</g>
			<rect width="4" height="2" fill="yellow" filter="url(#ancestor-observer)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested new/accumulate feImage fixture (inner backdrop=%t): %v", innerReadsBackdrop, err)
		}
		return dst
	}

	withInnerBackdrop := render(t, true)
	withoutInnerBackdrop := render(t, false)
	changed, unchanged := 0, 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got, plain := withInnerBackdrop.RGBAAt(x, y), withoutInnerBackdrop.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not propagate nested feImage dual-backdrop result through new/accumulate scopes: %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withInnerBackdrop.RGBAAt(x, y), withoutInnerBackdrop.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scopes changed: with=%#v without=%#v", x, y, got, plain)
			} else {
				unchanged++
			}
		}
	}
	if changed == 0 || unchanged == 0 {
		t.Fatalf("fixture coverage incomplete: changed=%d unchanged=%d", changed, unchanged)
	}
}

// Consolidated from background_new_accumulate_new_accumulate_order_test.go
func TestNewAccumulateNewAccumulateBackdropFollowsSiblingOrder(t *testing.T) {
	render := func(t *testing.T, deepestFilter, reverseSiblings bool) *image.RGBA {
		t.Helper()

		filterDefinition, filterReference := "", ""
		if deepestFilter {
			filterDefinition = `<filter id="deep-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			filterReference = `filter="url(#deep-background)"`
		}

		blue := `<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.65" ` + filterReference + `/>`
		white := `<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>`
		siblings := blue + white
		if reverseSiblings {
			siblings = white + blue
		}

		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + filterDefinition + `
				<filter id="ancestor-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
					<feBlend in="gated" in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.35"/>
				<g enable-background="accumulate" opacity="0.75">
					<g enable-background="new">
						<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.4"/>
						<g enable-background="accumulate" opacity="0.6">` + siblings + `</g>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#ancestor-background)"/>
			</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested background fixture (filter=%t reverse=%t): %v", deepestFilter, reverseSiblings, err)
		}
		return dst
	}

	forwardFiltered := render(t, true, false)
	forwardPlain := render(t, false, false)
	reverseFiltered := render(t, true, true)
	reversePlain := render(t, false, true)

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := forwardFiltered.RGBAAt(x, y), forwardPlain.RGBAAt(x, y); got == plain {
				t.Errorf("forward pixel (%d,%d) did not include deepest Filter contribution: %#v", x, y, got)
			}
			if got, plain := reverseFiltered.RGBAAt(x, y), reversePlain.RGBAAt(x, y); got == plain {
				t.Errorf("reverse pixel (%d,%d) did not include deepest Filter contribution: %#v", x, y, got)
			}
			forwardDelta := backgroundRGBAChannelDelta(forwardFiltered.RGBAAt(x, y), forwardPlain.RGBAAt(x, y))
			reverseDelta := backgroundRGBAChannelDelta(reverseFiltered.RGBAAt(x, y), reversePlain.RGBAAt(x, y))
			if forwardDelta == reverseDelta {
				t.Errorf("pixel (%d,%d) deepest Filter contribution did not change with sibling paint order: forward=%#v reverse=%#v", x, y, forwardDelta, reverseDelta)
			}
		}
		for x := 2; x < 4; x++ {
			for _, pair := range [][2]*image.RGBA{
				{forwardFiltered, forwardPlain},
				{reverseFiltered, reversePlain},
				{forwardFiltered, reverseFiltered},
				{forwardPlain, reversePlain},
			} {
				if got, want := pair[0].RGBAAt(x, y), pair[1].RGBAAt(x, y); got != want {
					t.Errorf("pixel (%d,%d) outside nested new scopes changed: got=%#v want=%#v", x, y, got, want)
				}
			}
		}
	}
}

func backgroundRGBAChannelDelta(got, baseline color.RGBA) [4]int {
	return [4]int{
		int(got.R) - int(baseline.R),
		int(got.G) - int(baseline.G),
		int(got.B) - int(baseline.B),
		int(got.A) - int(baseline.A),
	}
}

// Consolidated from background_new_accumulate_new_accumulate_snapshot_test.go
func TestNewAccumulateNewAccumulatePublishesCompletedNestedBackdrop(t *testing.T) {
	render := func(t *testing.T, deepestFilter bool) *image.RGBA {
		t.Helper()
		filterDefinition, filterReference := "", ""
		if deepestFilter {
			filterDefinition = `<filter id="deep-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			filterReference = `filter="url(#deep-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + filterDefinition + `
				<filter id="ancestor-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
					<feBlend in="gated" in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.35"/>
				<g enable-background="accumulate" opacity="0.75">
					<g enable-background="new">
						<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.4"/>
						<g enable-background="accumulate" opacity="0.6">
							<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.65" ` + filterReference + `/>
							<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>
						</g>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#ancestor-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render new/accumulate/new/accumulate fixture (deepestFilter=%t): %v", deepestFilter, err)
		}
		return dst
	}

	withDeepestFilter := render(t, true)
	withoutDeepestFilter := render(t, false)
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got, plain := withDeepestFilter.RGBAAt(x, y), withoutDeepestFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not reflect deepest Filter through both accumulate groups: %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withDeepestFilter.RGBAAt(x, y), withoutDeepestFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scopes changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changed == 0 {
		t.Fatal("deepest Filter did not propagate through nested accumulate/new publication")
	}
}

// Consolidated from background_new_accumulate_new_snapshot_test.go
func TestNewAccumulateNewNestedScopesPublishCompletedBackdropInOrder(t *testing.T) {
	render := func(t *testing.T, innerFilter bool) *image.RGBA {
		t.Helper()
		innerDefinition := ""
		innerReference := ""
		if innerFilter {
			innerDefinition = `<filter id="inner-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + innerDefinition + `
				<filter id="outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
					<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
				<g enable-background="accumulate" opacity="0.5">
					<g enable-background="new">
						<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
						<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5" ` + innerReference + `/>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#outer-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested new/accumulate/new fixture (innerFilter=%t): %v", innerFilter, err)
		}
		return dst
	}

	withInnerFilter := render(t, true)
	withoutInnerFilter := render(t, false)

	// The innermost new scope reads its own seeded backdrop. Its completed
	// contribution must then publish through the isolated accumulate group
	// (including that group's opacity) into the outer new scope. The final
	// outer Filter consumes the refreshed ancestor BackgroundAlpha/Image.
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerFilter.RGBAAt(x, y)
			plain := withoutInnerFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not reflect the inner new-scope Filter in the later ancestor snapshot: got %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got := withInnerFilter.RGBAAt(x, y)
			plain := withoutInnerFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scope changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changed == 0 {
		t.Fatal("innermost new-scope filter did not affect the later ancestor backdrop result")
	}
}

// Consolidated from background_pattern_background_image_mask_clip_intersection_test.go
func TestPatternBackgroundImageFilterRespectsMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
			x="2" y="2" width="2" height="2">
			<rect x="2" y="2" width="1" height="2" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-pattern-background">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-area" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<rect x="2" y="2" width="4" height="4" fill="white"/>
		</mask>
		<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
			<rect x="3" y="2" width="4" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="url(#backdrop-pattern)"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			FILTER_ATTRIBUTE mask="url(#middle-area)" clip-path="url(#right-area)"/>
	</g>
</svg>`

	render := func(filter bool) *image.RGBA {
		t.Helper()
		markup := strings.Replace(svg, "FILTER_ATTRIBUTE", "", 1)
		if filter {
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE", `filter="url(#read-pattern-background)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render Pattern BackgroundImage Mask/ClipPath fixture (filter=%v): %v", filter, err)
		}
		return dst
	}

	baseline := render(false)
	filtered := render(true)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			before, after := baseline.RGBAAt(x, y), filtered.RGBAAt(x, y)
			insideIntersection := x >= 3 && x < 6 && y >= 2 && y < 6
			if !insideIntersection && after != before {
				t.Errorf("pixel outside Mask/ClipPath/filter-region intersection (%d,%d) changed: before=%#v after=%#v", x, y, before, after)
			}
			if insideIntersection && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("BackgroundImage Pattern Filter did not change any pixel inside the Mask/ClipPath intersection")
	}

	// Explicitly retain transparent tile-gap and translucent-mark controls:
	// a full-surface comparison above ensures the effect is confined to the
	// shared region, while this check guards against an accidentally empty
	// baseline backdrop.
	if got := baseline.RGBAAt(2, 2); got == (color.RGBA{}) {
		t.Fatal("Pattern baseline unexpectedly transparent at the first painted tile mark")
	}
}

// Consolidated from background_pattern_dual_background_inputs_snapshot_test.go
func renderPatternBackgroundInputVariant(t *testing.T, firstInput, secondInput string) *image.RGBA {
	t.Helper()
	filterBody := `<feComposite in="SourceGraphic" in2="` + firstInput + `" operator="in" result="alpha-gated"/>
			<feBlend in="alpha-gated" in2="` + secondInput + `" mode="multiply"/>`
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="dual-input">` + filterBody + `</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
			<rect x="0" y="0" width="4" height="2" fill="red"
				filter="url(#dual-input)"/>
		</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render Pattern background input variant %q then %q: %v", firstInput, secondInput, err)
	}
	return dst
}

func TestPatternBackdropSupportsCombinedBackgroundAlphaAndImageInputs(t *testing.T) {
	both := renderPatternBackgroundInputVariant(t, "BackgroundAlpha", "BackgroundImage")
	alphaOnly := renderPatternBackgroundInputVariant(t, "BackgroundAlpha", "SourceGraphic")
	imageOnly := renderPatternBackgroundInputVariant(t, "SourceGraphic", "BackgroundImage")

	// The Pattern paints only the first column of each 2px tile. Both
	// backdrop inputs must be available to the same Filter graph: the
	// combined graph must differ from either single-input control.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		got := both.RGBAAt(point[0], point[1])
		if got == (color.RGBA{}) {
			t.Errorf("combined BackgroundAlpha/BackgroundImage output at Pattern mark (%d,%d) is transparent", point[0], point[1])
		}
		if got == alphaOnly.RGBAAt(point[0], point[1]) {
			t.Errorf("combined output at (%d,%d) unexpectedly matches BackgroundAlpha-only control: %#v", point[0], point[1], got)
		}
		if got == imageOnly.RGBAAt(point[0], point[1]) {
			t.Errorf("combined output at (%d,%d) unexpectedly matches SourceGraphic control: %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got := both.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("combined output in transparent Pattern gap (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// Consolidated from background_pattern_dual_inputs_budget_retry_test.go
func TestPatternDualBackgroundInputsBudgetFailureRestoresScopesForRetry(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="pattern-budget-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-input"/>
				<feBlend in="alpha-input" in2="BackgroundImage"
					mode="multiply" result="combined-inputs"/>
			</filter>
			<mask id="pattern-budget-mask" mask-type="alpha"
				maskUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					filter="url(#pattern-budget-filter)"/>
			</mask>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="2" height="2"
			fill="url(#backdrop-pattern)"/>
		<rect id="pattern-target" x="0" y="0" width="2" height="2"
			fill="lime" mask="url(#pattern-budget-mask)"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse Pattern dual-input budget fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 2, 2)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget); err != nil {
		releasePatterns()
		t.Fatalf("render actual Pattern backdrop: %v", err)
	}
	// The Pattern tile has already been painted into the backdrop. Release its
	// construction reservation so this test isolates the nested Mask/Filter
	// temporary-surface failure rather than Pattern tile allocation.
	releasePatterns()
	// Contextual Pattern tiles are owned by the render-scoped cache rather
	// than the buildPatterns release list. Close that cache explicitly before
	// positioning the synthetic Filter budget baseline below.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing contextual Pattern backdrop = %d, want 0", budget.usedPixels)
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background

	// The Mask wrapper reserves two destination-sized surfaces. Leave exactly
	// that capacity, so the nested Filter's SourceGraphic allocation fails.
	baseline := int64(maxTemporarySurfacePixels) - 2*int64(bounds.Dx()*bounds.Dy())
	budget.usedPixels = baseline
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 17, G: 31, B: 47, A: 255})
	dst.SetRGBA(1, 0, color.RGBA{R: 61, G: 73, B: 89, A: 193})
	dst.SetRGBA(0, 1, color.RGBA{R: 101, G: 113, B: 127, A: 129})
	dst.SetRGBA(1, 1, color.RGBA{R: 149, G: 163, B: 179, A: 67})
	destinationPixels := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err = renderNode(dst, ids["pattern-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("actual Pattern dual-input Mask-content Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, destinationPixels) {
		t.Fatalf("destination changed after Pattern Filter budget failure: got %v, want original %v", dst.Pix, destinationPixels)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after Pattern Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("Pattern Filter budget failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("actual Pattern backdrop mutated after budget failure: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Pattern Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Restore capacity and retry the same graph. Both background inputs must
	// still read the real Pattern-painted backdrop without leaking state.
	budget.usedPixels = 0
	if err := renderNode(dst, ids["pattern-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("actual Pattern dual-input Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after Pattern Filter retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful Pattern Filter retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful Pattern Filter retry mutated actual Pattern backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after Pattern Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful actual Pattern dual-input Filter retry produced no visible output")
	}
}

// Consolidated from background_pattern_dual_inputs_mask_clip_intersection_test.go
func TestPatternCombinedBackgroundInputsRespectMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
			x="2" y="2" width="2" height="2">
			<rect x="2" y="2" width="1" height="2" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-both-pattern-inputs" filterUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
				result="image-blend"/>
			<feComposite in="image-blend" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<mask id="middle-area" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<rect x="2" y="2" width="4" height="4" fill="white"/>
		</mask>
		<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
			<rect x="3" y="2" width="4" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="url(#backdrop-pattern)"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			FILTER_ATTRIBUTE mask="url(#middle-area)" clip-path="url(#right-area)"/>
	</g>
</svg>`

	render := func(filter bool) *image.RGBA {
		t.Helper()
		markup := strings.Replace(svg, "FILTER_ATTRIBUTE", "", 1)
		if filter {
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE", `filter="url(#read-both-pattern-inputs)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render combined Pattern BackgroundAlpha/BackgroundImage Mask/ClipPath fixture (filter=%v): %v", filter, err)
		}
		return dst
	}

	baseline := render(false)
	filtered := render(true)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			before, after := baseline.RGBAAt(x, y), filtered.RGBAAt(x, y)
			insideIntersection := x >= 3 && x < 6 && y >= 2 && y < 6
			if !insideIntersection && after != before {
				t.Errorf("pixel outside Pattern Background/Mask/ClipPath/filter-region intersection (%d,%d) changed: before=%#v after=%#v", x, y, before, after)
			}
			if insideIntersection && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Pattern Filter did not change any pixel inside the shared intersection")
	}
}

// Consolidated from background_pattern_filter_background_alpha_refresh_test.go
func TestPatternContentFilterRefreshesAfterBackgroundAlphaChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop, nestedContent bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="0" y="0" width="2" height="2" fill="lime"/>`
		}
		patternContent := `<rect x="0" y="0" width="2" height="2" fill="blue"
			filter="url(#pattern-reads-backdrop-alpha)"/>`
		if nestedContent {
			patternContent = `<g>` + patternContent + `</g>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-reads-backdrop-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="alpha-filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">` + patternContent + `
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#alpha-filtered-pattern)"/>
				` + mutation + `
				<rect x="0" y="0" width="2" height="2" fill="url(#alpha-filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern-content BackgroundAlpha Filter (mutation=%t nested=%t): %v", mutateBackdrop, nestedContent, err)
		}
		return dst
	}

	for _, nestedContent := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct_child", true: "nested_group"}[nestedContent], func(t *testing.T) {
			withoutMutation := render(t, false, nestedContent)
			withMutation := render(t, true, nestedContent)
			before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
			if before == after {
				t.Fatalf("Pattern content BackgroundAlpha Filter reused an identical result after backdrop alpha changed: %#v", after)
			}
			if after.B < 240 || after.A < 240 {
				t.Fatalf("Pattern content Filter after opaque backdrop = %#v, want opaque blue output", after)
			}
		})
	}
}

// Consolidated from background_pattern_filter_background_snapshot_refresh_test.go
func TestPatternContentFilterRefreshesAfterBackgroundSnapshotChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop, nestedContent bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="0" y="0" width="2" height="2" fill="lime"/>`
		}
		patternContent := `<rect x="0" y="0" width="2" height="2" fill="blue"
			filter="url(#pattern-reads-backdrop)"/>`
		if nestedContent {
			patternContent = `<g>` + patternContent + `</g>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-reads-backdrop">
					<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">` + patternContent + `
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#filtered-pattern)"/>
				` + mutation + `
				<rect x="0" y="0" width="2" height="2" fill="url(#filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern-content BackgroundImage Filter (mutation=%t nested=%t): %v", mutateBackdrop, nestedContent, err)
		}
		return dst
	}

	for _, nestedContent := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct_child", true: "nested_group"}[nestedContent], func(t *testing.T) {
			withoutMutation := render(t, false, nestedContent)
			withMutation := render(t, true, nestedContent)
			before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
			if before == after {
				t.Fatalf("Pattern content Filter reused an identical result after backdrop changed: %#v", after)
			}
			if after.R > 15 || after.G > 15 || after.B > 15 || after.A < 240 {
				t.Fatalf("Pattern content Filter after opaque lime backdrop = %#v, want opaque black multiply result", after)
			}
		})
	}
}

// Consolidated from background_pattern_translucent_background_image_snapshot_test.go
func TestBackgroundImageReadsTranslucentPatternTilesAndGaps(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#observe-background-image)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render translucent Pattern BackgroundImage fixture: %v", err)
	}

	// BackgroundImage retains the actual half-alpha Pattern pixels. The
	// in operator constrains the opaque red source by that backdrop alpha;
	// compositing the result over the original Pattern produces the
	// expected premultiplied purple sample. Empty tile columns stay empty.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel over translucent Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel over transparent Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_pattern_translucent_contribution_snapshot_test.go
func TestBackgroundCapturePublishesTranslucentPatternTilesOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render translucent Pattern backdrop fixture: %v", err)
	}

	// Each 2x2 tile paints only its left column. The translucent Pattern
	// contribution must be captured once, with the tile's transparent gap
	// preserved for the later BackgroundAlpha consumer.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in translucent Pattern tile (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in transparent Pattern tile gap (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_region_rotated_sheared_pixel_center_boundary_test.go
func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterRotation(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0.5,
			y:      0.5,
			width:  2,
			height: 1,
		},
	}
	// A quarter-turn maps the user-space rectangle to a vertical strip.
	// The inverse mapping must retain inclusive left/top and exclusive
	// right/bottom semantics even though the device-space axes are swapped.
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 4, f: 0}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure rotated fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 3, y: 0, want: true},  // inclusive user-space left and top edges
		{x: 3, y: 1, want: true},  // interior
		{x: 2, y: 0, want: false}, // exclusive user-space bottom edge
		{x: 3, y: 2, want: false}, // exclusive user-space right edge
		{x: 4, y: 0, want: false}, // outside transformed region
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("rotated backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterShear(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0,
			y:      0.5,
			width:  2,
			height: 1,
		},
	}
	// x'=x+y, y'=y. Device pixel centers therefore inverse-map to
	// integer x coordinates and half-integer y coordinates. This makes
	// both the inclusive top and exclusive bottom edges observable.
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 4)); err != nil {
		t.Fatalf("configure sheared fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 0, want: true},
		{x: 2, y: 0, want: false}, // exclusive user-space right edge
		{x: 0, y: 1, want: false}, // exclusive user-space bottom edge
		{x: 1, y: 1, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("sheared backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_repeated_accumulate_pattern_generation_reclamation_test.go
func TestRepeatedAccumulatePublicationsReclaimEachPriorPatternGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	baseline := budget.usedPixels

	var previousTile *image.RGBA
	var previousPattern *svgPattern
	var previousGeneration uint64
	for publication := 1; publication <= 3; publication++ {
		restoreAccumulate := budget.pushBackgroundScope(enableBackground{
			mode: enableBackgroundAccumulate, regionValid: true,
		})
		layer := image.NewRGBA(bounds)
		layer.SetRGBA(publication-1, 0, color.RGBA{
			R: uint8(40 * publication), G: uint8(20 * publication), A: 255,
		})
		budget.accumulateBackgroundSurface(layer, 1)
		generation := owner.generation
		if generation != uint64(publication) {
			t.Fatalf("publication %d generation = %d, want %d", publication, generation, publication)
		}

		key := patternContextKey{
			definitionID: "repeated-accumulate-generation",
			background: owner, backgroundGeneration: generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern tile for publication %d", publication)
		}
		if previousTile != nil {
			if _, exists := cache.entries[patternContextKey{
				definitionID: key.definitionID,
				background: owner, backgroundGeneration: previousGeneration,
			}]; exists {
				t.Fatalf("publication %d retained generation %d cache entry", publication, previousGeneration)
			}
			if previousPattern.lastContextTile != nil || previousPattern.lastContextValid ||
				previousPattern.lastContextCache != nil || previousPattern.lastContextBackground != nil ||
				previousPattern.lastContextBackgroundGeneration != 0 {
				t.Fatalf("publication %d retained previous generation %d fast path", publication, previousGeneration)
			}
			if tile == previousTile {
				t.Fatalf("publication %d reused previous generation tile", publication)
			}
		}
		if cache.pixels != 4 || budget.usedPixels != baseline+4 || len(cache.entries) != 1 {
			t.Fatalf("publication %d accounting: cachePixels=%d reserved=%d entries=%d, want 4/%d/1",
				publication, cache.pixels, budget.usedPixels, len(cache.entries), baseline+4)
		}
		if got := owner.surface.RGBAAt(publication-1, 0); got.A != 255 {
			t.Fatalf("publication %d did not reach owner surface: %#v", publication, got)
		}

		pattern := &svgPattern{
			lastContextTile: tile, lastContextValid: true,
			lastContextCache: cache, lastContextBackground: owner,
			lastContextBackgroundGeneration: generation,
		}
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
		previousTile, previousPattern, previousGeneration = tile, pattern, generation
		restoreAccumulate()
		if budget.background != owner || owner.generation != generation {
			t.Fatalf("publication %d restore changed ancestor frame or generation", publication)
		}
	}

	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		previousPattern.lastContextTile != nil || previousPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Consolidated from background_repeated_nested_feimage_dual_inputs_isolation_test.go
func TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="inner-backdrop">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="compare-references">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.6"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-backdrop)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#compare-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage dual-input isolation fixture: %v", err)
	}

	// Both references must render against equivalent private new-scope
	// snapshots. The inner filter consumes BackgroundAlpha and BackgroundImage;
	// its output must not be accumulated into the caller's backdrop. XOR of
	// the two equivalent feImage results is transparent, leaving only the
	// caller's original half-alpha red backdrop visible.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated isolated dual-input feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_repeated_nested_feimage_new_scope_restore_test.go
func TestRepeatedNestedFeImageNewScopeRestoresOuterBackdropSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first-image"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second-image"/>
				<feComposite in="second-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage new-scope fixture: %v", err)
	}

	// The referenced target creates its own new backdrop scope and renders
	// twice. Its opaque white backdrop makes the inner BackgroundAlpha mask
	// fully opaque. Once each referenced render returns, the caller must again
	// resolve BackgroundAlpha against only the original half-alpha red outer
	// backdrop. The final source-over result is therefore approximately 192
	// alpha; a leaked nested snapshot changes that value.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 191 || got > 193 {
				t.Errorf("pixel (%d,%d) alpha after repeated nested new-scope feImage = %d, want approximately 192 from restored outer half-alpha backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_repeated_nested_feimage_static_pattern_isolation_test.go
func TestRepeatedNestedFeImageStaticPatternRemainsIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="shared-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="read-private-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="compare-static-pattern-references">
				<feImage href="#static-pattern-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#static-pattern-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="static-pattern-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#shared-static-pattern)"
					filter="url(#read-private-alpha)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="green"
				filter="url(#compare-static-pattern-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage static-Pattern fixture: %v", err)
	}

	// Both nested references share one pre-rasterized static Pattern
	// definition, but each feImage evaluation has a private Background scope.
	// Equivalent outputs cancel through XOR; neither nested evaluation may
	// mutate the shared Pattern tile or publish into the caller's backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated static-Pattern feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Consolidated from background_rotated_nested_svg_dual_background_filter_test.go
func TestRotatedNestedSVGFilterReadsPriorSiblingBackdropAndPublishesOnce(t *testing.T) {
	render := func(t *testing.T, readNestedBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readNestedBackground {
			nestedFilter = `<filter id="nested-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-image"/>
				<feComposite in="with-image" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			` + nestedFilter + `
			<filter id="observe-ancestor">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
			<svg x="1" y="1" width="3" height="1"
				transform="rotate(90 2.5 1.5)" overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="6" height="4" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="6" height="4" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<rect x="0" y="0" width="6" height="4" fill="white" filter="url(#observe-ancestor)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render rotated nested SVG dual-background fixture (readNestedBackground=%t): %v", readNestedBackground, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := withNestedReads.RGBAAt(x, y)
			plain := withoutNestedReads.RGBAAt(x, y)
			// The 3x1 viewport rotates into a 1x3 device-space region.
			// Only fully interior pixel centers are asserted as changed.
			inside := x == 2 && (y == 0 || y == 1 || y == 2)
			if inside {
				if got == plain {
					t.Errorf("nested dual-background Filter did not affect ancestor output inside rotated viewport at (%d,%d): %#v", x, y, got)
				} else {
					changedInside++
				}
			} else if got != plain {
				t.Errorf("nested dual-background Filter leaked outside rotated viewport at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("fixture did not observe the nested dual-background Filter contribution")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not exercise pixels outside the rotated nested viewport")
	}
}

// Consolidated from background_rotated_nested_svg_fractional_region_integration_test.go
func TestRotatedNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 0 4 0)" overflow="visible"
		enable-background="new 0.5 0.5 2 1">
		<rect x="0" y="0" width="4" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested SVG fractional background region: %v", err)
	}

	// The user-space region [0.5, 2.5) x [0.5, 1.5) is rotated
	// into [2.5, 3.5] x [0.5, 2.5] in device space. Pixel centers on
	// the transformed inclusive left/top edges remain included; centers
	// on the transformed exclusive right/bottom edges remain excluded.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 3, y: 0, want: 192}, // inclusive transformed edge intersection
		{x: 3, y: 1, want: 192}, // interior
		{x: 2, y: 0, want: 128}, // exclusive user-space bottom edge
		{x: 3, y: 2, want: 128}, // exclusive user-space right edge
		{x: 3, y: 3, want: 128}, // outside capture region but inside nested viewport
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("rotated nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_rotated_nested_svg_viewport_test.go
func TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<svg x="1" y="1" width="3" height="1"
			transform="rotate(90 2.5 1.5)" overflow="hidden">
			<rect x="0" y="0" width="6" height="4" fill="blue"/>
		</svg>
		<rect x="0" y="0" width="6" height="4" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested SVG backdrop fixture: %v", err)
	}

	// The 3x1 nested viewport rotates around its center to a 1x3
	// device-space viewport. Only the two fully interior pixel centers
	// below are used for the positive assertion; edge pixels are avoided.
	for _, point := range [][2]int{{2, 0}, {2, 1}, {2, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("pixel inside rotated viewport (%d,%d) = %#v, want opaque black", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {3, 1}, {2, 3}, {4, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside rotated viewport (%d,%d) = %#v, want unmodified lime", point[0], point[1], got)
		}
	}
}

// Test the rotated nested viewport's visible contribution independently of
// BackgroundImage. If this passes while the capture integration test fails,
// viewport clipping/compositing is correct and the defect is in backdrop
// publication or sampling rather than nested SVG rasterization.
func TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<g enable-background="new">
		<svg x="1" y="1" width="3" height="1"
			transform="rotate(90 2.5 1.5)" overflow="hidden">
			<rect x="0" y="0" width="6" height="4" fill="blue"/>
		</svg>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested SVG viewport without backdrop filter: %v", err)
	}

	for _, point := range [][2]int{{2, 0}, {2, 1}, {2, 2}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel inside rotated nested viewport (%d,%d) = %#v, want opaque blue %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 1}, {3, 1}, {2, 3}, {4, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside rotated nested viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// Consolidated from background_rotated_nested_viewport_pattern_snapshot_test.go
func TestBackgroundCapturePublishesRotatedPatternInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="rotated-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="200%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="11" y="19" width="2" height="4"
			transform="matrix(0 1 -1 0 33 9)" fill="url(#rotated-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested-viewBox Pattern backdrop fixture: %v", err)
	}

	// The target rotation maps its 2x4 local rectangle onto the 4x2
	// nested viewport. The second half-tile Pattern mark maps to the
	// lower half of the viewport. Samples are strictly inside that mark
	// or its transparent complement, away from transformed boundaries.
	for _, point := range [][2]int{{2, 2}, {3, 2}, {4, 3}, {5, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in rotated Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{0, 0}, {7, 0}, {0, 3}, {7, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside rotated Pattern mark (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_rotated_pattern_background_image_snapshot_test.go
func TestBackgroundImageReadsRotatedPatternInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="rotated-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="200%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="11" y="19" width="2" height="4"
			transform="matrix(0 1 -1 0 33 9)" fill="url(#rotated-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-image)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested-viewBox Pattern BackgroundImage fixture: %v", err)
	}

	// The rotation maps the 2x4 target onto the 4x2 nested viewport.
	// BackgroundImage must expose the final transformed Pattern pixels,
	// including their half alpha, rather than an untransformed tile buffer.
	for _, point := range [][2]int{{2, 2}, {3, 2}, {4, 3}, {5, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in rotated Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{0, 0}, {7, 0}, {0, 3}, {7, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside rotated Pattern mark (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_rotated_sheared_region_test.go
func TestRotatedBackgroundRegionFiltersOnlyMappedBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
	<defs><filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g transform="matrix(0 1 -1 0 4 0)" enable-background="new 1 1 2 2">
		<rect x="0" y="0" width="4" height="4" fill="blue"/>
		<rect x="0" y="0" width="4" height="4" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 6, 6))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated BackgroundImage region: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside rotated region = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(0, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside rotated region = %#v, want unmodified lime", got)
	}
	if got := dst.RGBAAt(3, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel beyond rotated region = %#v, want unmodified lime", got)
	}
}

func TestShearedBackgroundRegionFiltersOnlyMappedBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs><filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g transform="matrix(1 0 1 1 0 0)" enable-background="new 0 0 2 2">
		<rect x="0" y="0" width="4" height="3" fill="blue"/>
		<rect x="0" y="0" width="4" height="3" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared BackgroundImage region: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside sheared region = %#v, want opaque black", got)
	}
	// This point is inside the transformed region's axis-aligned bounds but
	// outside its parallelogram; inverse mapping must reject the backdrop.
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside sheared parallelogram = %#v, want unmodified lime", got)
	}
}

// Consolidated from background_same_surface_mutation_refreshes_filter_snapshots_test.go
func TestFilterRefreshesBothBackgroundInputsAfterInPlaceSurfaceMutation(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 220, G: 30, B: 20, A: 64})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-gated",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-gated", "in2": "BackgroundImage", "mode": "screen",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "#4080c0",
	}}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"same-surface-filter": filter}
	render := func() *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(bounds)
		if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "same-surface-filter"); err != nil {
			t.Fatalf("apply Filter against current in-place Background surface: %v", err)
		}
		return dst
	}

	first := render()
	firstPixels := append([]byte(nil), first.Pix...)
	firstBackdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep both the backgroundContext and its surface pointer stable while
	// changing the pixels. A later Filter invocation must create a fresh
	// BackgroundAlpha snapshot and read the current BackgroundImage pixels.
	backdrop.SetRGBA(0, 0, color.RGBA{R: 20, G: 210, B: 70, A: 224})
	if bytes.Equal(firstBackdropPixels, backdrop.Pix) {
		t.Fatal("test setup did not mutate the backdrop pixels")
	}
	second := render()
	if bytes.Equal(firstPixels, second.Pix) {
		t.Fatalf("second Filter invocation reused stale BackgroundAlpha/BackgroundImage data: first=%v second=%v",
			firstPixels, second.Pix)
	}
	if budget.background != background || background.surface != backdrop {
		t.Fatal("Filter invocation replaced the caller's Background context or surface")
	}
	if !bytes.Equal(backdrop.Pix, []byte{
		20, 210, 70, 224, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}) {
		t.Fatalf("Filter invocation mutated the caller's in-place Background surface: %v", backdrop.Pix)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after repeated Filter invocations = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated invocations = %v, want empty", budget.filterStack)
	}
	if second.RGBAAt(0, 0).A == 0 {
		t.Fatal("second Filter invocation produced transparent output")
	}
}

// Consolidated from background_scope_seed_pattern_cache_identity_test.go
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
	cache := &patternContextCache{}
	firstTile, ok := cache.getOrBuild(beforeSeed, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(0, 0, color.RGBA{R: 220, A: 255})
		return nil
	})
	if !ok || firstTile == nil {
		t.Fatal("failed to build Pattern tile for the unseeded Background scope")
	}
	firstPixels := append([]byte(nil), firstTile.Pix...)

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
	secondTile, ok := cache.getOrBuild(afterSeed, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(0, 0, color.RGBA{B: 220, A: 255})
		return nil
	})
	if !ok || secondTile == nil || secondTile == firstTile {
		t.Fatal("seeded Background scope reused the unseeded Pattern cache tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 12 || budget.usedPixels != 18 {
		t.Fatalf("seed transition cache accounting: entries=%d cachePixels=%d reserved=%d, want 2/12/18",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if bytes.Equal(firstTile.Pix, secondTile.Pix) {
		t.Fatal("seeded and unseeded Pattern cache entries unexpectedly share pixel content")
	}
	if !bytes.Equal(firstTile.Pix, firstPixels) {
		t.Fatal("building the seeded-scope tile mutated the unseeded-scope cached image")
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

// Consolidated from background_scope_test.go
// Background scope selection and disabled-scope propagation coverage.
func TestActiveBackgroundFrameUsesNearestNewScope(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	innerAccumulate := &backgroundContext{
		parent: outer,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	if got := activeBackgroundFrame(budget); got != outer {
		t.Fatalf("activeBackgroundFrame() with accumulate child = %p, want outer new scope %p", got, outer)
	}

	innerNew := &backgroundContext{
		parent: innerAccumulate,
		mode: enableBackgroundNew,
		available: true,
	}
	budget.background = innerNew
	if got := activeBackgroundFrame(budget); got != innerNew {
		t.Fatalf("activeBackgroundFrame() with available inner new scope = %p, want inner scope %p", got, innerNew)
	}
}

func TestUnavailableNearestBackgroundScopeDoesNotFallThrough(t *testing.T) {
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
	}
	inner := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	budget := &temporarySurfaceBudget{background: inner}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("activeBackgroundFrame() with unavailable nearest new scope = %p, want nil (transparent background)", got)
	}
	if got := nearestBackgroundNewFrame(budget); got != inner {
		t.Fatalf("nearestBackgroundNewFrame() with unavailable nearest scope = %p, want the nearest disabled new canvas %p", got, inner)
	}
}

func TestEnsureBackgroundSurfaceAllocatesNearestDisabledNewCanvas(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: disabled}

	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 1, 1)); err != nil {
		t.Fatalf("ensure background surface: %v", err)
	}
	if disabled.surface == nil {
		t.Fatal("did not allocate the nearest disabled new-scope canvas")
	}
	if outer.surface != nil {
		t.Fatal("allocated the outer canvas instead of the nearest new scope")
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels = %d, want 1", budget.usedPixels)
	}
	if disabled.release != nil {
		disabled.release()
		disabled.release = nil
		disabled.surface = nil
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestAccumulateBackgroundSurfacePublishesToNearestDisabledNewCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	outerSurface := image.NewRGBA(bounds)
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	disabledSurface := image.NewRGBA(bounds)
	disabled := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false, surface: disabledSurface}
	budget := &temporarySurfaceBudget{background: disabled}
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})

	budget.accumulateBackgroundSurface(layer, 1)
	if got := disabledSurface.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("nearest new-scope pixel = %#v, want opaque green contribution", got)
	}
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("outer background pixel = %#v, want transparent; child contribution crossed the nearest new canvas", got)
	}
}

// Consolidated from background_shared_contextual_pattern_dual_inputs_sibling_test.go
func TestSharedContextualPatternRefreshesBothBackdropInputsAcrossSiblings(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<g enable-background="new">
			<rect x="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="0" width="2" height="2" fill="url(#shared-dual-backdrop-pattern)"/>
		</g>`
		right := `<g enable-background="new">
			<rect x="2" width="2" height="2" fill="lime" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="url(#shared-dual-backdrop-pattern)"/>
		</g>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="pattern-dual-backdrop-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="shared-dual-backdrop-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="2" height="2">
					<rect width="1" height="1" fill="white" filter="url(#pattern-dual-backdrop-filter)"/>
				</pattern>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared contextual Pattern with dual backdrop inputs (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) depends on sibling traversal order: forward=%#v reversed=%#v", x, y, got, want)
			}
		}
	}
	left, right := forward.RGBAAt(0, 0), forward.RGBAAt(2, 0)
	if left == right {
		t.Fatalf("shared Pattern did not distinguish sibling BackgroundImage/BackgroundAlpha snapshots: left=%#v right=%#v", left, right)
	}
	if left.A < 40 || left.A > 150 || right.A < 150 || right.A > 255 {
		t.Fatalf("unexpected dual-input sibling alpha results: left=%d right=%d", left.A, right.A)
	}
}

// Consolidated from background_shared_contextual_pattern_nested_scope_test.go
func TestSharedContextualPatternUsesNearestNestedBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="nested-pattern-backdrop">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<pattern id="shared-nested-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="white" filter="url(#nested-pattern-backdrop)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="gray" opacity="0.25"/>
			<rect width="2" height="2" fill="url(#shared-nested-context-pattern)"/>
			<g enable-background="new">
				<rect x="2" width="2" height="2" fill="lime" opacity="0.75"/>
				<rect x="2" width="2" height="2" fill="url(#shared-nested-context-pattern)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern in nested Background scopes: %v", err)
	}

	outer := dst.RGBAAt(0, 0)
	inner := dst.RGBAAt(2, 0)
	if outer == inner {
		t.Fatalf("shared Pattern reused identical backdrop result across nested scopes: outer=%#v inner=%#v", outer, inner)
	}
	if outer.A < 30 || inner.A < 150 {
		t.Fatalf("Pattern did not observe each scope's BackgroundAlpha snapshot: outer alpha=%d inner alpha=%d", outer.A, inner.A)
	}
	if inner.G <= inner.R {
		t.Fatalf("nested Pattern did not observe its lime BackgroundImage contribution: %#v", inner)
	}
}

// Consolidated from background_shared_contextual_pattern_sibling_image_test.go
func TestSharedContextualPatternReadsEachSiblingBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="pattern-backdrop-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>
			<pattern id="shared-contextual-image-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect width="1" height="1" fill="white" filter="url(#pattern-backdrop-image)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red"/>
			<rect width="2" height="2" fill="url(#shared-contextual-image-pattern)"/>
		</g>
		<g enable-background="new">
			<rect x="2" width="2" height="2" fill="lime"/>
			<rect x="2" width="2" height="2" fill="url(#shared-contextual-image-pattern)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern BackgroundImage in sibling scopes: %v", err)
	}

	left := dst.RGBAAt(0, 0)
	right := dst.RGBAAt(2, 0)
	if left.R <= left.G || right.G <= right.R {
		t.Fatalf("shared Pattern did not observe each sibling's distinct BackgroundImage: left=%#v right=%#v", left, right)
	}
	if left.A < 240 || right.A < 240 {
		t.Fatalf("sibling BackgroundImage results lost backdrop opacity: left alpha=%d right alpha=%d", left.A, right.A)
	}
}

// Consolidated from background_shared_contextual_pattern_sibling_snapshot_test.go
func TestSharedContextualPatternReadsEachSiblingBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="pattern-backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<pattern id="shared-contextual-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect width="1" height="1" fill="blue" filter="url(#pattern-backdrop-alpha)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.25"/>
			<rect width="2" height="2" fill="url(#shared-contextual-pattern)"/>
		</g>
		<g enable-background="new">
			<rect x="2" width="2" height="2" fill="red" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="url(#shared-contextual-pattern)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern in sibling Background scopes: %v", err)
	}

	// Both groups reuse the same Pattern definition and have identical target
	// dimensions. Their only relevant difference is the alpha already present
	// in their respective Background snapshots.
	left := dst.RGBAAt(0, 0)
	right := dst.RGBAAt(2, 0)
	if left == right {
		t.Fatalf("shared Pattern reused one sibling's BackgroundAlpha snapshot: left=%#v right=%#v", left, right)
	}
	if left.A < 40 || left.A > 90 {
		t.Errorf("first sibling alpha=%d, want a value reflecting its 0.25 backdrop", left.A)
	}
	if right.A < 150 || right.A > 210 {
		t.Errorf("second sibling alpha=%d, want a value reflecting its 0.75 backdrop", right.A)
	}
}

// Consolidated from background_shared_filter_dual_inputs_sibling_scopes_test.go
func TestSharedFilterRefreshesBothBackdropInputsAcrossSiblingScopes(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		low := `<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-dual)"/>
		</g>`
		high := `<g enable-background="new">
			<rect x="2" y="0" width="2" height="2" fill="lime" opacity="0.75"/>
			<rect x="2" y="0" width="2" height="2" fill="blue" filter="url(#shared-dual)"/>
		</g>`
		if reverse {
			low, high = high, low
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs><filter id="shared-dual">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="BackgroundImage" in2="alpha-gated" mode="screen"/>
			</filter></defs>` + low + high + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared dual-input filter (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	for _, reverse := range []bool{false, true} {
		got := render(t, reverse)
		for y := 0; y < 2; y++ {
			lowAlpha := got.RGBAAt(0, y).A
			highAlpha := got.RGBAAt(2, y).A
			if lowAlpha < 110 || lowAlpha > 150 {
				t.Errorf("reverse=%t low-backdrop alpha=%d, want a result reflecting the 25%% backdrop", reverse, lowAlpha)
			}
			if highAlpha < 225 || highAlpha > 255 {
				t.Errorf("reverse=%t high-backdrop alpha=%d, want a result reflecting the 75%% backdrop", reverse, highAlpha)
			}
			if highAlpha <= lowAlpha+70 {
				t.Errorf("reverse=%t shared filter did not refresh both backdrop inputs between sibling scopes: low=%d high=%d", reverse, lowAlpha, highAlpha)
			}
		}
	}
}

// Consolidated from background_shared_filter_same_scope_refresh_test.go
func TestSharedFilterRefreshesBackgroundAlphaBetweenSiblingEvaluations(t *testing.T) {
	render := func(t *testing.T, insertBackdropMutation bool) uint8 {
		t.Helper()
		mutation := ""
		if insertBackdropMutation {
			mutation = `<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="shared-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-alpha)"/>
				` + mutation + `
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#shared-alpha)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared filter with intermediate backdrop mutation=%t: %v", insertBackdropMutation, err)
		}
		return dst.RGBAAt(0, 0).A
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	if withMutation <= withoutMutation+40 {
		t.Fatalf("second shared-filter evaluation did not observe updated same-scope backdrop alpha: without mutation=%d with mutation=%d", withoutMutation, withMutation)
	}
	if withMutation < 230 {
		t.Fatalf("final alpha after same-scope backdrop mutation = %d, want >=230", withMutation)
	}
}

// Consolidated from background_shared_filter_sibling_scope_cache_isolation_test.go
func TestSharedFilterReevaluatesBackgroundAlphaForEachSiblingScope(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-filter)"/>
			</g>`
		right := `
			<g enable-background="new">
				<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
				<rect x="2" y="0" width="2" height="2" fill="blue" filter="url(#shared-filter)"/>
			</g>`
		if reverse {
			left, right = right, left
			// Keep the two scopes at their original positions while reversing
			// their paint order, so each result is checked independently.
			left = strings.ReplaceAll(left, "x=\"0\"", "x=\"2\"")
			right = strings.ReplaceAll(right, "x=\"2\"", "x=\"0\"")
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="shared-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared-filter sibling scopes (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	for _, reverse := range []bool{false, true} {
		got := render(t, reverse)
		for y := 0; y < 2; y++ {
			for x, want := range []struct {
				min, max int
			}{{111, 113}, {237, 240}} {
				pixel := got.RGBAAt(x*2, y)
				if int(pixel.A) < want.min || int(pixel.A) > want.max {
					t.Errorf("reverse=%t scope=%d pixel (%d,%d) alpha=%d, want [%d,%d]", reverse, x, x*2, y, pixel.A, want.min, want.max)
				}
			}
		}
	}
}

// Consolidated from background_sheared_nested_svg_feimage_dual_inputs_test.go
func TestShearedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter, innerReference := "", ""
		if nestedFilter {
			innerFilter = `<filter id="inner-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-mixed"/>
				<feComposite in="image-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen" result="outer-mixed"/>
				<feComposite in="outer-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(1 0 0.5 1 0 0)" overflow="visible">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5" ` + innerReference + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-dual-background)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render sheared nested SVG dual-background feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	changedPixels, unchangedPixels := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, plain := withNestedFilter.RGBAAt(x, y), withoutNestedFilter.RGBAAt(x, y)
			if plain.A == 0 {
				if got.A != 0 {
					t.Errorf("pixel (%d,%d) outside outer filter output became visible: %#v", x, y, got)
				}
				continue
			}
			if got != plain {
				changedPixels++
			} else {
				unchangedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested dual-background Filter did not affect sheared feImage output")
	}
	if unchangedPixels == 0 {
		t.Fatal("fixture did not retain any unchanged outer-filter pixels")
	}
}

// Consolidated from background_sheared_nested_svg_fractional_region_integration_test.go
func TestShearedNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="3"
		transform="matrix(1 0 1 1 0 0)" overflow="visible"
		enable-background="new 0 0.5 2 1">
		<rect x="-2" y="0" width="8" height="3" fill="red" opacity="0.5"/>
		<rect x="-2" y="0" width="8" height="3" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared nested SVG fractional background region: %v", err)
	}

	// x'=x+y, y'=y. The explicit user-space region [0, 2) x
	// [0.5, 1.5) includes device pixel centers (0.5, 0.5) and
	// (1.5, 0.5), but excludes the right-edge center (2.5, 0.5)
	// and every center on the exclusive bottom edge y'=1.5.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 0, y: 0, want: 192}, // inclusive top and left
		{x: 1, y: 0, want: 192}, // interior
		{x: 2, y: 0, want: 128}, // exclusive user-space right edge
		{x: 0, y: 1, want: 128}, // exclusive user-space bottom edge
		{x: 1, y: 1, want: 128}, // bottom edge remains excluded after shear
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("sheared nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Consolidated from background_sheared_nested_viewport_pattern_snapshot_test.go
func TestBackgroundCapturePublishesShearedPatternInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="sheared-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2"
			transform="matrix(1 0 0.5 1 -10 0)" fill="url(#sheared-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared nested-viewBox Pattern backdrop fixture: %v", err)
	}

	// The target's x'=x+0.5*(y-20) shear shifts the first half-tile
	// Pattern mark progressively rightward with y. The selected samples
	// are away from transformed mark and viewport boundaries: they prove
	// the Pattern's sheared contribution reaches BackgroundAlpha while
	// the adjacent tile gaps remain transparent.
	for _, point := range [][2]int{{1, 0}, {2, 3}, {6, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in sheared Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{3, 0}, {4, 3}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in sheared Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_sheared_pattern_background_image_snapshot_test.go
func TestBackgroundImageReadsShearedPatternInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="sheared-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2"
			transform="matrix(1 0 0.5 1 -10 0)" fill="url(#sheared-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-image)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared nested-viewBox Pattern BackgroundImage fixture: %v", err)
	}

	// The x'=x+0.5*(y-20) shear shifts the Pattern marks rightward as
	// y increases. BackgroundImage must expose the transformed half-alpha
	// pixels at their final device locations, preserving transparent gaps.
	for _, point := range [][2]int{{1, 0}, {2, 3}, {6, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in sheared Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{3, 0}, {4, 3}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in sheared Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Compare the two Filter backdrop access paths over the complete device surface.
// Both fixtures share the same nested viewport, sheared Pattern and SourceGraphic;
// only BackgroundAlpha versus BackgroundImage differs.
func TestBackgroundShearedPatternAlphaAndImageSnapshotsMatchEveryPixel(t *testing.T) {
	render := func(t *testing.T, backdropInput string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="sheared-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse"
				x="10" y="20" width="50%" height="100%">
				<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="observe"><feComposite in="SourceGraphic" in2="` + backdropInput + `" operator="in"/></filter>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
			preserveAspectRatio="none" overflow="hidden" enable-background="new">
			<rect x="10" y="20" width="4" height="2"
				transform="matrix(1 0 0.5 1 -10 0)" fill="url(#sheared-pattern)"/>
			<rect x="10" y="20" width="4" height="2" fill="red" filter="url(#observe)"/>
		</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested-viewBox sheared Pattern with %s: %v", backdropInput, err)
		}
		return dst
	}

	alpha := render(t, "BackgroundAlpha")
	full := render(t, "BackgroundImage")
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			if got, want := full.RGBAAt(x, y), alpha.RGBAAt(x, y); got != want {
				t.Errorf("BackgroundImage pixel (%d,%d) = %#v, BackgroundAlpha reference = %#v", x, y, got, want)
			}
		}
	}
}

// Isolate nested-viewBox Pattern sampling from Filter Background publication.
// If this fails, the missing pixels originate before BackgroundAlpha/Image reads.
func TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter(t *testing.T) {
	render := func(t *testing.T, dimensions string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="sheared-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse"
				x="10" y="20" ` + dimensions + `>
				<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
			</pattern>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
			preserveAspectRatio="none" overflow="hidden">
			<rect x="10" y="20" width="4" height="2"
				transform="matrix(1 0 0.5 1 -10 0)" fill="url(#sheared-pattern)"/>
		</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested-viewBox Pattern (%s) without Filter backdrop: %v", dimensions, err)
		}
		return dst
	}

	// The nested viewBox is 4×2 user units, so 50%×100% must resolve to
	// exactly 2×2 user units. Compare every output pixel against that
	// equivalent absolute-length Pattern, not just a few selected samples.
	percentage := render(t, `width="50%" height="100%"`)
	absolute := render(t, `width="2" height="2"`)
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			if got, want := percentage.RGBAAt(x, y), absolute.RGBAAt(x, y); got != want {
				t.Errorf("percentage Pattern pixel (%d,%d) = %#v, absolute 2×2 reference = %#v", x, y, got, want)
			}
		}
	}
	for _, point := range [][2]int{{1, 0}, {2, 3}, {6, 3}} {
		if got, want := percentage.RGBAAt(point[0], point[1]), (color.RGBA{B: 128, A: 128}); got != want {
			t.Errorf("direct Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{3, 0}, {4, 3}, {1, 3}} {
		if got := percentage.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("direct Pattern gap (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// Consolidated from background_sibling_render_error_transaction_test.go
func TestCompletedBackgroundSiblingRemainsPublishedWhenLaterSiblingFails(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<rect x="0" y="0" width="1" height="1" fill="green"/>
		<rect x="2" y="0" width="-1" height="1" fill="red"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse sibling transaction fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	parent := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{background: parent, viewportWidth: 3, viewportHeight: 2}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	gradients := parseGradients(root)
	patterns := map[string]*svgPattern{}
	ids := map[string]*svgNode{}

	if err := renderNodeWithBackgroundCapture(dst, root.children[0], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render first valid sibling: %v", err)
	}
	if parent.surface == nil {
		t.Fatal("first completed sibling did not initialize the parent Background surface")
	}
	firstVisible := dst.RGBAAt(0, 0)
	firstBackdrop := parent.surface.RGBAAt(0, 0)
	if firstVisible.A == 0 || firstBackdrop.A == 0 {
		t.Fatalf("first sibling was not published: visible=%#v backdrop=%#v", firstVisible, firstBackdrop)
	}
	backdropBeforeFailure := append([]byte(nil), parent.surface.Pix...)
	generationBeforeFailure := parent.generation
	visibleBeforeFailure := append([]byte(nil), dst.Pix...)

	err = renderNodeWithBackgroundCapture(dst, root.children[1], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
		t.Fatalf("second sibling error = %v, want negative rectangle dimensions", err)
	}
	if budget.background != parent {
		t.Fatal("later sibling failure changed the active parent Background frame")
	}
	if !bytes.Equal(dst.Pix, visibleBeforeFailure) {
		t.Fatal("failed sibling partially changed the visible destination")
	}
	if !bytes.Equal(parent.surface.Pix, backdropBeforeFailure) {
		t.Fatal("failed sibling partially changed the already-published Background contribution")
	}
	if parent.generation != generationBeforeFailure {
		t.Fatalf("failed sibling changed Background generation: got %d, want %d", parent.generation, generationBeforeFailure)
	}
	if budget.usedPixels != int64(dst.Bounds().Dx()*dst.Bounds().Dy()) {
		t.Fatalf("temporary pixels after sibling failure = %d, want only the retained parent surface (%d)",
			budget.usedPixels, dst.Bounds().Dx()*dst.Bounds().Dy())
	}
	if parent.release == nil {
		t.Fatal("parent Background surface lost its release callback")
	}
	parent.release()
	parent.release = nil
	parent.surface = nil
	if budget.usedPixels != 0 {
		t.Fatalf("parent cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}

// Consolidated from background_sibling_scope_pattern_cache_isolation_test.go
func TestSiblingBackgroundScopesKeepPatternCacheIdentityIsolated(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	root := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate root Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	keyFor := func(frame *backgroundContext) patternContextKey {
		t.Helper()
		return patternContextKey{
			definitionID: "same-pattern-in-sibling-scopes",
			background: frame, backgroundGeneration: frame.generation,
		}
	}
	rootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || rootTile == nil {
		t.Fatal("allocate root-scope Pattern tile")
	}
	rootPattern := &svgPattern{
		lastContextTile: rootTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: root,
		lastContextBackgroundGeneration: root.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{rootPattern: {}}
	rootGeneration := root.generation

	restoreFirst := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	first := budget.background
	if first == root || first.parent != root {
		t.Fatal("first sibling did not receive an independent child Background frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate first sibling Background surface: %v", err)
	}
	firstTile, ok := cache.getOrAllocate(keyFor(first), bounds, budget)
	if !ok || firstTile == nil || firstTile == rootTile {
		t.Fatal("first sibling did not receive an independent Pattern tile")
	}
	firstPattern := &svgPattern{
		lastContextTile: firstTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: first,
		lastContextBackgroundGeneration: first.generation,
	}
	cache.fastPatterns[firstPattern] = struct{}{}
	restoreFirst()

	if budget.background != root {
		t.Fatal("restoring first sibling did not return to root scope")
	}
	if _, exists := cache.entries[keyFor(first)]; exists ||
		firstPattern.lastContextTile != nil || firstPattern.lastContextValid ||
		firstPattern.lastContextCache != nil || firstPattern.lastContextBackground != nil {
		t.Fatal("first sibling cache entry or fast path survived its scope")
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("first sibling teardown invalidated the root Pattern entry")
	}
	if root.generation != rootGeneration || rootPattern.lastContextTile != rootTile ||
		!rootPattern.lastContextValid || rootPattern.lastContextBackground != root {
		t.Fatal("first sibling teardown changed root generation or fast path")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	second := budget.background
	if second == first || second == root || second.parent != root {
		t.Fatal("second sibling reused another scope's Background frame")
	}
	if second.generation != first.generation {
		t.Fatalf("sibling initial generations differ: first=%d second=%d", first.generation, second.generation)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate second sibling Background surface: %v", err)
	}
	secondTile, ok := cache.getOrAllocate(keyFor(second), bounds, budget)
	if !ok || secondTile == nil || secondTile == rootTile || secondTile == firstTile {
		t.Fatal("second sibling reused a Pattern tile from another Background frame")
	}
	secondPattern := &svgPattern{
		lastContextTile: secondTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: second,
		lastContextBackgroundGeneration: second.generation,
	}
	cache.fastPatterns[secondPattern] = struct{}{}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("second sibling cache accounting: entries=%d pixels=%d, want 2/8", len(cache.entries), cache.pixels)
	}
	restoreSecond()

	if budget.background != root {
		t.Fatal("restoring second sibling did not return to root scope")
	}
	if _, exists := cache.entries[keyFor(second)]; exists ||
		secondPattern.lastContextTile != nil || secondPattern.lastContextValid {
		t.Fatal("second sibling cache entry or fast path survived its scope")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("sibling teardown did not preserve only root cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("second sibling teardown invalidated the root Pattern entry")
	}
	if rootPattern.lastContextTile != rootTile || !rootPattern.lastContextValid {
		t.Fatal("second sibling teardown invalidated root Pattern fast path")
	}

	cache.close()
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		rootPattern.lastContextTile != nil || rootPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d pixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Consolidated from background_sibling_scope_shared_pattern_fast_path_test.go
func TestSharedPatternFastPathIsClearedBetweenSiblingBackgroundScopes(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	root := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate root Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}

	pattern := &svgPattern{}
	bind := func(frame *backgroundContext, tile *image.RGBA) {
		t.Helper()
		pattern.lastContextTile = tile
		pattern.lastContextValid = true
		pattern.lastContextCache = cache
		pattern.lastContextBackground = frame
		pattern.lastContextBackgroundGeneration = frame.generation
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
	}
	keyFor := func(frame *backgroundContext) patternContextKey {
		t.Helper()
		return patternContextKey{
			definitionID: "one-shared-pattern-definition",
			background: frame, backgroundGeneration: frame.generation,
		}
	}

	rootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || rootTile == nil {
		t.Fatal("allocate root-scope Pattern tile")
	}
	bind(root, rootTile)

	restoreFirst := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	first := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate first sibling Background surface: %v", err)
	}
	firstTile, ok := cache.getOrAllocate(keyFor(first), bounds, budget)
	if !ok || firstTile == nil || firstTile == rootTile {
		t.Fatal("first sibling did not allocate an independent Pattern tile")
	}
	bind(first, firstTile)
	restoreFirst()

	if budget.background != root {
		t.Fatal("restoring first sibling did not return to root scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("first sibling teardown retained the shared Pattern fast path")
	}
	if _, exists := cache.entries[keyFor(first)]; exists {
		t.Fatal("first sibling Pattern cache entry survived scope teardown")
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("first sibling teardown invalidated the root Pattern cache entry")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	second := budget.background
	if second == first || second == root || second.parent != root {
		t.Fatal("second sibling did not receive a distinct Background frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate second sibling Background surface: %v", err)
	}
	secondTile, ok := cache.getOrAllocate(keyFor(second), bounds, budget)
	if !ok || secondTile == nil || secondTile == rootTile || secondTile == firstTile {
		t.Fatal("second sibling reused a Pattern tile from another Background scope")
	}
	bind(second, secondTile)
	restoreSecond()

	if budget.background != root {
		t.Fatal("restoring second sibling did not return to root scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("second sibling teardown retained the shared Pattern fast path")
	}
	if _, exists := cache.entries[keyFor(second)]; exists {
		t.Fatal("second sibling Pattern cache entry survived scope teardown")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("sibling teardown retained unexpected cache state: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	// The same Pattern definition must be able to bind back to its still-live
	// root tile after both sibling scopes have exited.
	reusedRootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || reusedRootTile != rootTile {
		t.Fatal("shared Pattern definition could not reuse the root-scope tile")
	}
	bind(root, reusedRootTile)

	cache.close()
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Consolidated from background_snapshot_test.go


func TestBackgroundCaptureFailureRollsBackNewOwnerSurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	for _, tc := range []struct {
		name string
		used int64
		transform matrix
		wantErr bool
	}{
		{name: "layer allocation failure", used: maxTemporarySurfacePixels - 4, transform: identity(), wantErr: true},
		{name: "child render failure", transform: matrix{a: math.NaN(), d: 1}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{usedPixels: tc.used}
			restore := budget.pushBackgroundScope(enableBackground{
				mode: enableBackgroundNew, regionValid: true,
			})
			defer restore()
			owner := budget.background
			generation := owner.generation
			dst := image.NewRGBA(bounds)
			dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
			before := append([]byte(nil), dst.Pix...)
			err := renderNodeWithBackgroundCapture(dst,
				&svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}},
				svgStyle{}, tc.transform, nil, nil, nil,
				make(map[string]bool), make(map[string]bool), budget)
			if (err != nil) != tc.wantErr {
				t.Fatalf("capture error = %v, wantErr %t", err, tc.wantErr)
			}
			if err == nil {
				t.Fatal("failure fixture unexpectedly rendered successfully")
			}
			if owner.surface != nil || owner.release != nil || owner.generation != generation {
				t.Fatalf("failed capture retained owner state: surface=%p release=%t generation=%d, want nil/nil/%d",
					owner.surface, owner.release != nil, owner.generation, generation)
			}
			if budget.usedPixels != tc.used {
				t.Fatalf("temporary pixels after failed capture = %d, want %d", budget.usedPixels, tc.used)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("failed capture partially published destination pixels")
			}
		})
	}
}

func TestBackgroundSnapshotSecondAllocationFailureRollsBackLazyOwnerSurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	baseline := int64(maxTemporarySurfacePixels) - 4
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2, usedPixels: baseline,
	}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	defer restoreOwner()
	owner := budget.background
	initialGeneration := owner.generation

	// The first 2x2 allocation can fit exactly; the snapshot's second
	// allocation must fail. The entire operation should be atomic.
	if _, err := budget.pushBackgroundSnapshot(bounds); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("snapshot with only one surface worth of budget = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.background != owner {
		t.Fatal("failed snapshot changed the active Background frame")
	}
	if owner.surface != nil || owner.release != nil || owner.generation != initialGeneration {
		t.Fatalf("failed snapshot retained lazy owner state: surface=%p release=%t generation=%d, want nil/nil/%d",
			owner.surface, owner.release != nil, owner.generation, initialGeneration)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed snapshot = %d, want original baseline %d", budget.usedPixels, baseline)
	}
}

func TestUnavailableBackgroundSnapshotSecondAllocationFailureRollsBackLazyCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	baseline := int64(maxTemporarySurfacePixels) - 4
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2, usedPixels: baseline,
	}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	defer restoreOwner()
	owner := budget.background
	initialGeneration := owner.generation
	if owner.available {
		t.Fatal("fixture must begin with an unavailable Background input")
	}

	// Unavailable means BackgroundImage/Alpha cannot be read; it does not
	// mean the new scope lacks its child-paint canvas. The first allocation
	// creates that canvas, while the second snapshot allocation must fail.
	if _, err := budget.pushBackgroundSnapshot(bounds); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("unavailable-scope snapshot with one surface of budget = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.background != owner || owner.available {
		t.Fatal("failed snapshot changed the active unavailable Background scope")
	}
	if owner.surface != nil || owner.release != nil || owner.generation != initialGeneration {
		t.Fatalf("failed snapshot retained unavailable lazy canvas: surface=%p release=%t generation=%d, want nil/nil/%d",
			owner.surface, owner.release != nil, owner.generation, initialGeneration)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed unavailable snapshot = %d, want original baseline %d",
			budget.usedPixels, baseline)
	}
}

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

// Consolidated from background_symbol_use_accumulate_snapshot_test.go
func TestBackgroundCapturePublishesSymbolUseThroughAccumulateOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2">
	<defs>
		<symbol id="paint" viewBox="0 0 2 2" preserveAspectRatio="none">
			<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
		</symbol>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<g enable-background="accumulate">
			<use href="#paint" x="1" y="0" width="4" height="2"/>
		</g>
		<rect x="0" y="0" width="6" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render symbol use inside accumulate backdrop fixture: %v", err)
	}

	// preserveAspectRatio=none maps the 2x2 symbol viewBox to the 4x2
	// use viewport. The first symbol column therefore covers [1,3) after
	// the use x offset. Its half-alpha contribution must publish once
	// through the nested accumulate group into the outer new scope.
	for _, point := range [][2]int{{1, 0}, {2, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel inside symbol use (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {5, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside symbol contribution (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_three_level_feimage_alternating_inputs_test.go
func TestThreeLevelFeImageAlternatingBackgroundInputsPreserveCallerSnapshot(t *testing.T) {
	render := func(t *testing.T, innerReadsBackground bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		innerFilterRef := ""
		if innerReadsBackground {
			innerFilter = `<filter id="inner-filter">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-filter)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2" result="inner-image"/>
				<feComposite in="inner-image" in2="BackgroundImage" operator="in"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" width="2" height="2" fill="lime" ` + innerFilterRef + `/>
			<rect id="middle-target" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="url(#backdrop)"/>
			<rect width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render three-level alternating backdrop fixture (inner read=%t): %v", innerReadsBackground, err)
		}
		return dst
	}

	withInnerRead := render(t, true)
	withoutInnerRead := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerRead.RGBAAt(x, y)
			control := withoutInnerRead.RGBAAt(x, y)
			if got.A >= control.A {
				t.Errorf("pixel (%d,%d) alpha with innermost BackgroundAlpha read = %d, want less than control %d", x, y, got.A, control.A)
			}
			if got.A == 0 || control.A == 0 {
				t.Errorf("pixel (%d,%d) unexpectedly transparent: nested=%#v control=%#v", x, y, got, control)
			}
		}
	}
}

// Consolidated from background_three_level_feimage_combined_failure_cleanup_test.go
func TestThreeLevelFeImageCombinedBackdropFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdrop := []color.RGBA{
		{R: 255, G: 13, B: 29, A: 128},
		{R: 17, G: 255, B: 31, A: 96},
		{R: 43, G: 59, B: 255, A: 192},
		{R: 71, G: 83, B: 97, A: 224},
	}
	for i, pixel := range originalBackdrop {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply",
		}},
		{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
	}}
	middleFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	innerTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
	}}
	middleTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// Outer and middle feImage outputs, nested SourceGraphic, BackgroundAlpha,
	// and the two successful primitive outputs account for 24 live pixels.
	baseline := int64(maxTemporarySurfacePixels) - 24
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11},
		{R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41},
		{R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("three-level combined-background filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalDestination {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after failure = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}

	innerFilter.children = innerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("three-level combined-background retry = %v", err)
	}
	if budget.usedPixels != baseline || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after retry: pixels=%d filter=%v feImage=%v", budget.usedPixels, budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after retry = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after retry = %#v, want %#v", i%2, i/2, got, want)
		}
	}
}

// Consolidated from background_three_level_feimage_innermost_dual_backdrop_inputs_test.go
func TestThreeLevelFeImageInnermostFilterReadsBothBackdropInputs(t *testing.T) {
	render := func(t *testing.T, innerReadsBackdrop bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		innerFilterRef := ""
		if innerReadsBackdrop {
			innerFilter = `<filter id="inner-filter">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
				<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-filter)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2" result="inner-image"/>
				<feComposite in="inner-image" in2="BackgroundImage" operator="in"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" width="2" height="2" fill="lime" ` + innerFilterRef + `/>
			<rect id="middle-target" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="url(#backdrop)"/>
			<rect width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render three-level feImage dual-backdrop fixture (inner read=%t): %v", innerReadsBackdrop, err)
		}
		return dst
	}

	withInnerReads := render(t, true)
	withoutInnerReads := render(t, false)
	different := false
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerReads.RGBAAt(x, y)
			control := withoutInnerReads.RGBAAt(x, y)
			if got.A >= control.A {
				t.Errorf("pixel (%d,%d) alpha with innermost BackgroundImage+BackgroundAlpha reads = %d, want less than control %d", x, y, got.A, control.A)
			}
			if got.A == 0 || control.A == 0 {
				t.Errorf("pixel (%d,%d) unexpectedly transparent: nested=%#v control=%#v", x, y, got, control)
			}
			if got != control {
				different = true
			}
		}
	}
	if !different {
		t.Fatal("innermost dual backdrop reads did not affect the three-level feImage result")
	}
}

// Consolidated from background_three_level_feimage_outer_stage_failure_cleanup_test.go
func TestThreeLevelFeImageOuterStageFailureRestoresCompletedNestedScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdrop := []color.RGBA{
		{R: 255, G: 13, B: 29, A: 128},
		{R: 17, G: 255, B: 31, A: 96},
		{R: 43, G: 59, B: 255, A: 192},
		{R: 71, G: 83, B: 97, A: 224},
	}
	for i, pixel := range originalBackdrop {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply",
		}},
	}}
	middleFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{
			"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2",
		}},
		// The final primitive must consume the preceding feImage result.
		// An input-independent feFlood would make the complete nested chain
		// unreachable in the filter dependency graph and would never execute.
		{name: "feBlend", attrs: map[string]string{"mode": "multiply"}},
	}}
	innerTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
	}}
	middleTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// The complete three-level feImage chain, including both innermost backdrop
	// primitives, completes before the outer Filter's flood allocation fails.
	// Its live outputs account for 24 pixels at the failure boundary.
	baseline := int64(maxTemporarySurfacePixels) - 24
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11},
		{R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41},
		{R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("three-level combined-background filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalDestination {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after failure = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}

	outerFilter.children = outerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("three-level combined-background retry = %v", err)
	}
	if budget.usedPixels != baseline || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after retry: pixels=%d filter=%v feImage=%v", budget.usedPixels, budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after retry = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after retry = %#v, want %#v", i%2, i/2, got, want)
		}
	}
}

// Consolidated from background_three_level_nested_alpha_ancestor_region_test.go
func TestThreeLevelNestedBackgroundAlphaUsesEveryAncestorRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 4 1">
			<rect width="5" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 2 1">
				<g enable-background="new 2 0 2 1">
					<rect x="2" width="1" height="1" fill="lime" opacity="0.5"
						filter="url(#read-background-alpha)"/>
				</g>
			</g>
			<rect width="5" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 5, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-level nested BackgroundAlpha scopes: %v", err)
	}

	// The leaf region [2,4) overlaps the middle [1,3) and root [0,4)
	// only at x=2. The leaf contribution must pass through both ancestor
	// publication boundaries; x=1 and x=3 retain the root backdrop, while
	// x=0 is root-only and x=4 is outside the root region.
	for x, want := range []int{192, 192, 220, 192, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Consolidated from background_three_stage_alternating_filter_snapshots_test.go
func TestThreeStageFiltersConsumeRefreshedBackgroundInputs(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="read-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="read-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-alpha)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#read-image)"/>
		<rect x="0" y="0" width="2" height="2" fill="yellow" filter="url(#read-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-stage alternating BackgroundAlpha/BackgroundImage filters: %v", err)
	}

	// The first Filter reads the original ~128-alpha red backdrop and
	// composites a ~128-alpha blue contribution, leaving ~192 alpha.
	// The second, distinct Filter must read that refreshed BackgroundImage
	// and contributes ~192 alpha, leaving ~240. The third Filter reads the
	// refreshed BackgroundAlpha (~240), so the final alpha saturates to 255.
	// A stale snapshot at either transition produces a lower final alpha.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got != 255 {
				t.Errorf("pixel (%d,%d) alpha after three alternating background filters = %d, want 255", x, y, got)
			}
		}
	}
}

// Consolidated from background_three_stage_refreshed_alpha_filters_test.go
func TestThreeStageSiblingFiltersConsumeRefreshedBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="stage-one">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="stage-two">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="stage-three">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="lime" filter="url(#stage-one)"/>
			<rect width="2" height="2" fill="blue" filter="url(#stage-two)"/>
			<rect width="2" height="2" fill="yellow" filter="url(#stage-three)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-stage BackgroundAlpha sibling chain: %v", err)
	}

	// Each filtered sibling must publish its completed composited output before
	// the next Filter captures BackgroundAlpha. The expected progression is
	// approximately 128 -> 192 -> 240 -> 255; a stale first-stage snapshot
	// would leave the final alpha materially below full coverage.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 253 {
				t.Errorf("final alpha at (%d,%d) = %d, want >=253 after three refreshed BackgroundAlpha stages", x, y, got)
			}
		}
	}
}

// Consolidated from background_transformed_nested_feimage_explicit_region_snapshot_test.go
func TestTransformedNestedFeImageExplicitBackgroundRegionPreservesCallerSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedFilter {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested feImage with explicit Background region (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller snapshot alpha changed after nested BackgroundImage read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested explicit-region BackgroundImage read did not affect any transformed feImage pixels")
	}
}

// Consolidated from background_transformed_nested_svg_alpha_test.go
func TestTransformedNestedSVGBackgroundRegionClipsBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="1" y="1" width="2" height="2" transform="translate(1 0)" overflow="hidden" enable-background="new 0 0 1 2">
		<rect x="0" y="0" width="6" height="4" fill="lime" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="red" filter="url(#mask-by-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG BackgroundAlpha fixture: %v", err)
	}

	// The one-unit region maps to device x=[2,3). The half-alpha first
	// sibling is visible to BackgroundAlpha only in that transformed column.
	if got := dst.RGBAAt(2, 1).A; got != 192 {
		t.Fatalf("alpha inside transformed background region = %d, want 192", got)
	}
	if got := dst.RGBAAt(3, 1).A; got != 0 {
		t.Fatalf("alpha outside transformed background region = %d, want 0", got)
	}
	if got := dst.RGBAAt(1, 1).A; got != 0 {
		t.Fatalf("alpha before transformed viewport = %d, want 0", got)
	}
	if got := dst.RGBAAt(4, 1).A; got != 0 {
		t.Fatalf("alpha after transformed viewport = %d, want 0", got)
	}
}

// Consolidated from background_transformed_nested_svg_dual_inputs_test.go
func TestTransformedNestedSVGFilterPublishesDualBackgroundInputsOnce(t *testing.T) {
	render := func(t *testing.T, readNestedBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readNestedBackground {
			nestedFilter = `<filter id="nested-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-image"/>
				<feComposite in="with-image" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + nestedFilter + `
			<filter id="observe-ancestor">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<svg x="0" y="0" width="2" height="2" transform="translate(1 0)"
				overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="4" height="2" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#observe-ancestor)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG dual-background fixture (readNestedBackground=%t): %v", readNestedBackground, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withNestedReads.RGBAAt(x, y)
			plain := withoutNestedReads.RGBAAt(x, y)
			// The nested viewport is translated to [1,3) on the x axis.
			// Its dual-input Filter must affect the contribution published
			// to the ancestor, while pixels outside the viewport stay equal.
			if x >= 1 && x < 3 {
				if got == plain {
					t.Errorf("nested dual-background Filter did not affect ancestor output at (%d,%d): %#v", x, y, got)
				} else {
					changedInside++
				}
			} else if got != plain {
				t.Errorf("nested dual-background Filter leaked outside transformed viewport at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("fixture did not observe any nested dual-background Filter contribution")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not exercise pixels outside transformed nested viewport")
	}
}

// Consolidated from background_transformed_nested_svg_feimage_dual_inputs_test.go
func TestTransformedNestedSVGFeImageAlternatesBothBackdropInputsWithoutLeaking(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter, innerReference := "", ""
		if nestedFilter {
			innerFilter = `<filter id="inner-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-mixed"/>
				<feComposite in="image-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen" result="outer-mixed"/>
				<feComposite in="outer-mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)" overflow="visible">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5" ` + innerReference + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-dual-background)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG dual-background feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, plain := withNestedFilter.RGBAAt(x, y), withoutNestedFilter.RGBAAt(x, y)
			if plain.A == 0 {
				if got.A != 0 {
					t.Errorf("pixel (%d,%d) outside outer filter output became visible: %#v", x, y, got)
				}
				continue
			}
			// The nested SVG's rotated 4x4 viewport is contained by the
			// 8x8 outer filter. Only compare pixels where the control has
			// visible output; the nested target's transformed footprint
			// must alter some of these pixels but never the outer extent.
			if got != plain {
				changedInside++
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("nested dual-background Filter did not affect transformed feImage output")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not retain any unchanged outer-filter pixels")
	}
}

// Consolidated from background_transformed_nested_svg_feimage_snapshot_test.go
func TestTransformedNestedSVGFeImagePreservesOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		innerFilterRef := ""
		if nestedFilter {
			innerFilterRef = `filter="url(#inner-mask)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)" overflow="visible">
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerFilterRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render transformed nested SVG feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := withNestedFilter.RGBAAt(x, y).A
			plain := withoutNestedFilter.RGBAAt(x, y).A
			switch {
			case plain >= 127 && plain <= 129:
				if got < 127 || got > 129 {
					t.Errorf("pixel (%d,%d) outside transformed feImage coverage alpha = %d, want approximately 128", x, y, got)
				}
			case plain >= 191 && plain <= 193:
				changedPixels++
				if got < 159 || got > 161 {
					t.Errorf("pixel (%d,%d) inside transformed feImage coverage alpha = %d, want approximately 160 (plain result %d)", x, y, got, plain)
				}
			default:
				t.Errorf("pixel (%d,%d) unfiltered reference alpha = %d, want approximately 128 or 192", x, y, plain)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("transformed nested SVG feImage produced no covered pixels; fixture did not exercise the viewport transform")
	}
}

// Consolidated from background_transformed_nested_svg_filter_budget_failure_retry_test.go
func TestTransformedNestedSVGBackgroundAlphaAllocationFailureRollsBackAndRetries(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 31, G: 255, B: 43, A: 192})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	nested := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "4", "height": "4",
			"transform": "translate(1 0) rotate(90 2 2)",
			"overflow": "hidden", "filter": "url(#nested-filter)",
		},
		children: []*svgNode{
			{name: "rect", attrs: map[string]string{
				"x": "0", "y": "0", "width": "4", "height": "4", "fill": "lime",
			}},
		},
	}
	ids := map[string]*svgNode{"nested-filter": filter}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 4, viewportHeight: 4,
	}
	// SourceGraphic and BackgroundAlpha each need one full-canvas surface.
	// Leave room for exactly those two allocations, then fail the primitive
	// output allocation while the transformed nested viewport is active.
	baseline := int64(maxTemporarySurfacePixels) - 2*int64(bounds.Dx()*bounds.Dy())
	releasePressure, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dst.SetRGBA(3, 3, color.RGBA{R: 19, G: 23, B: 29, A: 31})
	before := append([]byte(nil), dst.Pix...)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)

	render := func() error {
		return applySVGFilter(dst, nested, base, identity(), nil, nil, ids,
			useStack, clipStack, budget, "nested-filter")
	}
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("transformed nested Filter allocation attempt %d error = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed transformed nested Filter attempt %d partially changed destination: got %v, want %v", attempt, dst.Pix, before)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("temporary pixels after failed attempt %d = %d, want baseline %d", attempt, budget.usedPixels, baseline)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after failed attempt %d: filter=%v use=%v clip=%v",
				attempt, budget.filterStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing synthetic pressure = %d, want 0", budget.usedPixels)
	}
	if err := render(); err != nil {
		t.Fatalf("transformed nested Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after successful retry: filter=%v use=%v clip=%v",
			budget.filterStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful transformed nested Filter retry did not publish output")
	}
}

// Consolidated from background_transformed_nested_svg_filter_test.go
func TestTransformedNestedSVGFilterKeepsOwnAndAncestorBackdropScopes(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" transform="translate(1 0)"
			overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG BackgroundAlpha fixture: %v", err)
	}

	// The translated nested viewport occupies [1,3) on the x axis. Its
	// inner filter consumes the half-alpha prior sibling, then the ancestor
	// consumes the completed nested contribution once through BackgroundAlpha.
	for _, point := range [][2]int{{1, 0}, {2, 0}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got < 238 || got > 240 {
			t.Errorf("pixel inside transformed nested SVG (%d,%d) alpha = %d, want approximately 239", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{0, 0}, {3, 0}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("pixel outside transformed nested SVG (%d,%d) alpha = %d, want 0", point[0], point[1], got)
		}
	}
}

// Consolidated from background_transformed_nested_svg_pattern_cache_budget_failure_retry_test.go
func TestTransformedNestedSVGFilterBudgetFailurePreservesContextualPatternCache(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#context-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="4" height="4"
			transform="translate(1 0) rotate(90 2 2)" overflow="hidden"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="4" height="4" fill="url(#context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep the completed Pattern tile reserved, allow SourceGraphic and the
	// BackgroundAlpha snapshot, then reject the Filter primitive output.
	// The nested target creates one additional 8x8 contextual Pattern tile
	// while rendering SourceGraphic, before BackgroundAlpha is captured.
	patternTilePixels := int64(8 * 8)
	baseline := int64(maxTemporarySurfacePixels) - 2*int64(bounds.Dx()*bounds.Dy()) - patternTilePixels
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	render := func() error {
		return renderNode(dst, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}

	var nestedCacheKey patternContextKey
	var nestedCacheTile *image.RGBA
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("transformed nested Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline+patternTilePixels {
			t.Fatalf("failed attempt %d budget = %d, want baseline plus retained nested Pattern tile %d", attempt, budget.usedPixels, baseline+patternTilePixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 2 ||
			cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tile", attempt)
		}
		for key, entry := range cache.entries {
			if key == cacheKey { continue }
			if nestedCacheTile == nil {
				nestedCacheKey, nestedCacheTile = key, entry.tile
			} else if key != nestedCacheKey || entry.tile != nestedCacheTile {
				t.Fatalf("failed attempt %d rebuilt or replaced nested contextual Pattern cache hit", attempt)
			}
		}
		if nestedCacheTile == nil {
			t.Fatalf("failed attempt %d did not publish nested contextual Pattern tile", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked scopes: filter=%v mask=%v use=%v clip=%v",
				attempt, budget.filterStack, budget.maskStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("budget after pressure release = %d, want cache reservation %d", budget.usedPixels, cache.pixels)
	}
	if err := render(); err != nil {
		t.Fatalf("transformed nested Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 2 ||
		cache.entries[cacheKey].tile != cacheTile || cache.entries[nestedCacheKey].tile != nestedCacheTile {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tile")
	}
	if budget.usedPixels != int64(cache.pixels) {
		t.Fatalf("budget after successful retry = %d, want retained cache pixels %d", budget.usedPixels, cache.pixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish transformed nested SVG output")
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}

// Consolidated from background_transformed_nested_svg_region_test.go
func TestTransformedNestedSVGBackgroundRegionClipsFilterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<svg x="1" y="1" width="2" height="2" transform="translate(1 0)" overflow="hidden" enable-background="new 0 0 1 2">
		<rect x="0" y="0" width="6" height="4" fill="blue"/>
		<rect x="0" y="0" width="6" height="4" fill="lime" filter="url(#observe)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG background region fixture: %v", err)
	}

	// The transformed viewport begins at device x=2. Its explicit one-unit
	// background region maps to x=[2,3), so only that column exposes the blue
	// prior sibling to BackgroundImage.
	for _, point := range [][2]int{{2, 1}, {2, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("pixel inside transformed background region (%d,%d) = %#v, want opaque black", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 1}, {3, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside transformed background region but inside viewport (%d,%d) = %#v, want unmodified lime", point[0], point[1], got)
		}
	}
	// The nested SVG has overflow:hidden. Pixels outside its transformed
	// viewport must remain untouched by both the blue backdrop and the
	// filtered lime sibling; the filter's background region cannot enlarge
	// the containing viewport.
	for _, point := range [][2]int{{1, 1}, {4, 1}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside transformed nested SVG viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// Consolidated from background_transformed_nested_svg_viewport_test.go
func TestBackgroundCaptureUsesTransformedNestedSVGViewportContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<svg x="1" y="1" width="2" height="2" transform="translate(1 0)" overflow="hidden">
			<rect x="0" y="0" width="6" height="4" fill="blue"/>
		</svg>
		<rect x="0" y="0" width="6" height="4" fill="lime" filter="url(#observe)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested SVG backdrop fixture: %v", err)
	}

	// The nested viewport is translated from [1,3) to [2,4) on the x axis.
	// Its overflowing blue child must contribute to the parent backdrop only
	// inside the transformed viewport.
	for _, point := range [][2]int{{2, 1}, {3, 2}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{A: 255}) {
			t.Errorf("pixel inside transformed viewport (%d,%d) = %#v, want opaque black", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {4, 1}, {2, 0}, {2, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside transformed viewport (%d,%d) = %#v, want unmodified lime", point[0], point[1], got)
		}
	}
}

// Consolidated from background_translated_rotated_nested_svg_dual_background_filter_test.go
func TestTranslatedRotatedNestedSVGFilterPublishesWithinTransformedViewport(t *testing.T) {
	render := func(t *testing.T, readNestedBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter := ""
		nestedFilterRef := ""
		if readNestedBackground {
			nestedFilter = `<filter id="nested-dual-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-image"/>
				<feComposite in="with-image" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-dual-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			` + nestedFilter + `
			<filter id="observe-ancestor">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
			<svg x="1" y="1" width="3" height="1"
				transform="translate(1 0) rotate(90 2.5 1.5)"
				overflow="hidden" enable-background="new">
				<rect x="0" y="0" width="6" height="4" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="6" height="4" fill="blue" ` + nestedFilterRef + `/>
			</svg>
			<rect x="0" y="0" width="6" height="4" fill="white" filter="url(#observe-ancestor)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render translated and rotated nested SVG fixture (readNestedBackground=%t): %v", readNestedBackground, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changedInside, unchangedOutside := 0, 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := withNestedReads.RGBAAt(x, y)
			plain := withoutNestedReads.RGBAAt(x, y)
			// The 90-degree rotation maps the 3x1 viewport to x=[2,3),
			// y=[0,3); the additional translation moves that column to x=3.
			// Pixel centers at y=0,1,2 are therefore inside the viewport.
			inside := x == 3 && (y == 0 || y == 1 || y == 2)
			if inside {
				if got == plain {
					t.Errorf("nested dual-background Filter did not affect transformed viewport at (%d,%d): %#v", x, y, got)
				} else {
					changedInside++
				}
			} else if got != plain {
				t.Errorf("nested dual-background Filter leaked outside translated/rotated viewport at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedOutside++
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("fixture did not observe the nested dual-background Filter contribution")
	}
	if unchangedOutside == 0 {
		t.Fatal("fixture did not exercise pixels outside the transformed nested viewport")
	}
}

// Consolidated from background_unavailable_fallback_late_failure_retry_test.go
func TestUnavailableBackdropFallbackReleasedAfterLateFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
				"operator": "over", "result": "fallback-read",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "MissingBackdropResult", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	// SourceGraphic, both primitive outputs, and the shared transparent
	// fallback require sixteen pixels on retry. The first attempt fails before
	// allocating its second primitive output.
	baseline := int64(maxTemporarySurfacePixels) - 16
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil || errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("late unresolved input error = %v, want unresolved-input error", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late Filter failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after late Filter failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after failure: %v", budget.filterStack)
	}

	// Repair only the later input and retry with the exact same budget.
	filter.children[1].attrs["in2"] = "BackgroundImage"
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after unavailable-backdrop fallback cleanup: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after successful retry = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after retry: %v", budget.filterStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish Filter output")
	}
}

// Consolidated from background_unavailable_inputs_reuse_fallback_budget_test.go
func TestUnavailableBackgroundInputsReuseOneTransparentSurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
				"operator": "over", "result": "image-first",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "BackgroundImage",
				"operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(bounds)
	// Two primitive outputs plus one cached transparent fallback each need
	// four pixels. Repeated input lookups must not allocate another fallback.
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 12}
	ids := map[string]*svgNode{"filter": filter}

	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "filter"); err != nil {
		t.Fatalf("apply filter with repeated unavailable backdrop inputs: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-12 {
		t.Fatalf("temporary pixels after filter = %d, want baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-12)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black", x, y, got)
			}
		}
	}
}

// Consolidated from background_unavailable_middle_snapshot_isolation_test.go
func TestBackgroundSnapshotDoesNotFallBackPastUnavailableMiddleScope(t *testing.T) {
	outerSurface := image.NewRGBA(image.Rect(0, 0, 1, 1))
	outerSurface.SetRGBA(0, 0, color.RGBA{R: 40, G: 80, B: 120, A: 255})
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: outerSurface,
	}
	middle := &backgroundContext{
		parent: outer,
		mode: enableBackgroundNew,
		available: false,
	}
	innerAccumulate := &backgroundContext{
		parent: middle,
		mode: enableBackgroundAccumulate,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: innerAccumulate}
	initialUsedPixels := budget.usedPixels

	restore, err := budget.pushBackgroundSnapshot(image.Rect(0, 0, 1, 1))
	if err != nil {
		t.Fatalf("pushBackgroundSnapshot() error = %v", err)
	}
	if restore == nil {
		t.Fatal("pushBackgroundSnapshot() returned a nil restore function")
	}
	defer restore()

	if budget.background != innerAccumulate {
		t.Fatalf("active background scope = %p, want unchanged accumulate scope %p", budget.background, innerAccumulate)
	}
	if budget.usedPixels != initialUsedPixels {
		t.Fatalf("temporary-surface pixel budget = %d, want unchanged %d when nearest new scope is unavailable", budget.usedPixels, initialUsedPixels)
	}
	if got := outerSurface.RGBAAt(0, 0); got != (color.RGBA{R: 40, G: 80, B: 120, A: 255}) {
		t.Fatalf("outer backdrop pixel changed to %#v; unavailable middle scope must prevent ancestor snapshot access", got)
	}

	// The no-op restore returned for an unavailable backdrop must remain safe
	// even if a later traversal has installed a different active scope.
	restore()
	restoreNewScope := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	newScope := budget.background
	restore()
	if budget.background != newScope {
		t.Fatalf("stale unavailable-snapshot restore selected %p, want newer scope %p", budget.background, newScope)
	}
	if budget.usedPixels != initialUsedPixels {
		t.Fatalf("stale unavailable-snapshot restore changed pixel accounting: got %d, want %d", budget.usedPixels, initialUsedPixels)
	}
	restoreNewScope()
	if budget.background != innerAccumulate {
		t.Fatalf("new scope restore selected %p, want original accumulate scope %p", budget.background, innerAccumulate)
	}
}

// Consolidated from background_unavailable_nested_accumulate_filter_isolation_test.go
func TestUnavailableNestedNewScopeBlocksAncestorBackdropThroughAccumulate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="read-both-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<g enable-background="accumulate">
					<rect width="3" height="1" fill="lime" filter="url(#read-both-backdrop-inputs)"/>
				</g>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested new/accumulate backdrop fixture: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged outer red %#v; accumulate must not bypass the unavailable nearest new scope", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeRemainsNearestAcrossAccumulateFrames(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	inner := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	accumulate := &backgroundContext{parent: inner, mode: enableBackgroundAccumulate, available: true}
	budget := &temporarySurfaceBudget{background: accumulate}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("activeBackgroundFrame() = %p, want nil for unavailable nearest new scope", got)
	}
	if got := nearestBackgroundNewFrame(budget); got != inner {
		t.Fatalf("nearestBackgroundNewFrame() = %p, want unavailable inner scope %p", got, inner)
	}
}

// Consolidated from background_unavailable_nested_pattern_chain_filter_isolation_test.go
func TestNestedPatternFilterCannotEscapeUnavailableBackgroundScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="deepest-backdrop-read">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<pattern id="deepest-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="lime" filter="url(#deepest-backdrop-read)"/>
			</pattern>
			<pattern id="middle-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="url(#deepest-pattern)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect width="3" height="1" fill="url(#middle-pattern)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested Pattern Filter in unavailable Background scope: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged ancestor red %#v; nested Pattern Filter must see transparent BackgroundAlpha",
				x, got, want)
		}
	}
}

// Consolidated from background_unavailable_nested_scope_dual_inputs_test.go
func TestUnavailableNestedNewScopeDoesNotExposeAncestorBackdropToFilters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
		<defs>
			<filter id="read-inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="read-inner-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect x="0" width="1" height="1" fill="lime" filter="url(#read-inner-alpha)"/>
				<rect x="1" width="1" height="1" fill="blue" filter="url(#read-inner-image)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested new-scope fixture: %v", err)
	}

	// The nearest nested new scope is unavailable. Both background inputs
	// must therefore resolve to transparent black rather than falling through
	// to the available outer red backdrop.
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) after unavailable-scope background read = %#v, want untouched outer red %#v", x, got, want)
		}
	}
}

// Consolidated from background_unavailable_nested_scope_feimage_backdrop_test.go
func TestNestedFeImageDoesNotFallBackPastUnavailableNearestNewScope(t *testing.T) {
	render := func(t *testing.T, filterReferencedTarget bool) *image.RGBA {
		t.Helper()
		innerFilter, innerFilterRef := "", ""
		if filterReferencedTarget {
			innerFilter = `<filter id="inner-backdrop-read">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
				<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-backdrop-read)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
			<defs>
				` + innerFilter + `
				<filter id="outer-feimage">
					<feImage href="#nested-target" x="0" y="0" width="2" height="1"/>
				</filter>
				<rect id="nested-target" width="2" height="1" fill="lime" ` + innerFilterRef + `/>
			</defs>
			<g enable-background="new">
				<rect width="2" height="1" fill="red"/>
				<g enable-background="new 0 0 0 1">
					<rect width="2" height="1" fill="blue" filter="url(#outer-feimage)"/>
				</g>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage unavailable nearest-scope fixture (referenced filter=%t): %v", filterReferencedTarget, err)
		}
		return dst
	}

	withBackdropRead := render(t, true)
	withoutBackdropRead := render(t, false)
	for x := 0; x < 2; x++ {
		if got, want := withBackdropRead.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) with nested target backdrop reads = %#v, want untouched outer red %#v", x, got, want)
		}
		if got := withoutBackdropRead.RGBAAt(x, 0); got == (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel (%d,0) without nested target backdrop filter = %#v, want visible referenced lime image", x, got)
		}
	}
}

// Consolidated from background_unavailable_scope_pattern_filter_failure_retry_test.go
func TestUnavailableBackgroundScopePatternFilterFailurePreservesAncestorAndRetries(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate ancestor Background: %v", err)
	}
	outerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-ancestor",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	outerTile := outerPattern.contextualTile(bounds, identity(), nil)
	if outerTile == nil {
		t.Fatal("build ancestor Pattern tile")
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache initialization: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}

	// The nearest new scope is deliberately unavailable. Pattern content must
	// use a transparent Background input, but its cache still belongs to this
	// scope and must be reclaimed when the scope exits.
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	inner := budget.background
	if inner == nil || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("expected an unavailable nearest Background scope")
	}
	brokenFilter := &svgNode{
		name: "filter",
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.5", "height": "1",
			"fill": "blue", "filter": "url(#unavailable-broken-filter)",
		},
	}
	innerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-child",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"unavailable-broken-filter": brokenFilter},
		budget: budget,
	}
	parent := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-filter-retry-parent",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#unavailable-child)",
		}}},
		patterns: map[string]*svgPattern{"unavailable-child": innerPattern},
		budget: budget,
	}

	if tile := parent.contextualTile(bounds, identity(), nil); tile != nil {
		t.Fatal("parent Pattern published a tile after nested Filter failure")
	}
	if budget.background != inner || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("failed nested Filter changed the unavailable Background scope")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("failed build changed ancestor/cache accounting: entries=%d cache=%d reserved=%d, want 1/16/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	ancestorKey := patternContextKey{
		definitionID: outerPattern.definitionID,
		background: outer,
		backgroundGeneration: outer.generation,
		backgroundScope: outer,
	}
	if entry, ok := cache.entries[ancestorKey]; !ok || entry.tile != outerTile {
		t.Fatal("failed unavailable-scope build evicted the ancestor Pattern tile")
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("failed unavailable-scope build mutated ancestor Pattern pixels")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed build leaked Pattern/Filter stack state: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	// Repair only the nested Filter and retry using the same unavailable scope,
	// Pattern definitions, cache, and ancestor snapshot.
	delete(innerChild.attrs, "filter")
	retried := parent.contextualTile(bounds, identity(), nil)
	if retried == nil {
		t.Fatal("nested Pattern did not recover after repairing its Filter")
	}
	if len(cache.entries) != 3 || cache.pixels != 48 || budget.usedPixels != 64 {
		t.Fatalf("successful retry accounting: entries=%d cache=%d reserved=%d, want 3/48/64",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	for _, pattern := range []*svgPattern{innerPattern, parent} {
		key := patternContextKey{
			definitionID: pattern.definitionID,
			backgroundScope: inner,
		}
		if entry, ok := cache.entries[key]; !ok || entry.tile == nil {
			t.Fatalf("successful retry did not publish %q under unavailable scope identity", pattern.definitionID)
		}
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("successful retry mutated ancestor Pattern pixels")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked Pattern/Filter stack state: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("unavailable scope exit did not reclaim only its Pattern resources: frame=%p entries=%d owners=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for _, pattern := range []*svgPattern{innerPattern, parent} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackgroundScope != nil {
			t.Fatalf("Pattern %q retained fast-path ownership after unavailable scope exit", pattern.definitionID)
		}
	}
	if outerPattern.contextualTile(bounds, identity(), nil) != outerTile ||
		!bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("ancestor Pattern cache was not reusable after unavailable-scope retry and unwind")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("closing empty cache changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Consolidated from background_use_transformed_instance_snapshot_test.go
func TestBackgroundCapturePublishesTransformedUseInstanceExactlyOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2">
	<defs>
		<rect id="paint" x="0" y="0" width="2" height="2" fill="blue" opacity="0.5"/>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<use href="#paint" x="1" transform="translate(1 0)"/>
		<rect x="0" y="0" width="6" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed use-instance backdrop fixture: %v", err)
	}

	// The referenced rectangle is translated by both the use x attribute
	// and its own transform, so its final footprint is [2,4)x[0,2).
	// Its half-alpha contribution must enter the backdrop exactly once.
	for _, point := range [][2]int{{2, 0}, {3, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel inside transformed use instance (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{1, 0}, {4, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel outside transformed use instance (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}


func TestSVGFilterInvocationMaterializesPinnedBackgroundImageAndAlpha(t *testing.T) {
	deviceBounds := image.Rect(9, 15, 12, 17)
	context, err := newSVGFilterRasterExecutionContext(deviceBounds, deviceBounds, 6, 4)
	if err != nil { t.Fatal(err) }
	budget := &temporarySurfaceBudget{}
	invocation, err := newSVGFilterRasterInvocation(context, nil, budget)
	if err != nil { t.Fatal(err) }
	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			backdrop.SetRGBA(x, y, color.RGBA{R: 40, G: 80, B: 120, A: uint8(30 + (x-deviceBounds.Min.X)*40 + (y-deviceBounds.Min.Y)*20)})
		}
	}
	backgroundImage, backgroundAlpha, err := invocation.materializeBackgroundInputs(backdrop)
	if err != nil { invocation.Close(); t.Fatal(err) }
	if backgroundImage.Bounds() != context.rasterBounds() || backgroundAlpha.Bounds() != context.rasterBounds() {
		invocation.Close()
		t.Fatalf("background bounds = image %v alpha %v, want %v", backgroundImage.Bounds(), backgroundAlpha.Bounds(), context.rasterBounds())
	}
	// The invocation owns an immutable snapshot even if the active frame is
	// later changed by nested rendering.
	backdrop.SetRGBA(deviceBounds.Min.X, deviceBounds.Min.Y, color.RGBA{A: 255})
	for _, point := range []image.Point{
		{X: backgroundImage.Bounds().Min.X + 1, Y: backgroundImage.Bounds().Min.Y + 1},
		{X: backgroundImage.Bounds().Max.X - 2, Y: backgroundImage.Bounds().Max.Y - 2},
	} {
		gotImage := backgroundImage.RGBAAt(point.X, point.Y)
		gotAlpha := backgroundAlpha.RGBAAt(point.X, point.Y)
		if gotImage.A == 0 || gotAlpha.A != gotImage.A {
			invocation.Close()
			t.Errorf("pinned background image/alpha at %v = %#v / %#v", point, gotImage, gotAlpha)
		}
		if gotAlpha.R != 0 || gotAlpha.G != 0 || gotAlpha.B != 0 {
			invocation.Close()
			t.Errorf("BackgroundAlpha RGB at %v = %#v, want zero RGB", point, gotAlpha)
		}
	}
	if budget.usedPixels != int64(context.rasterBounds().Dx()*context.rasterBounds().Dy()*2) {
		invocation.Close()
		t.Fatalf("reserved pixels = %d, want two raster surfaces (%v)", budget.usedPixels, context.rasterBounds())
	}
	invocation.Close()
	if budget.usedPixels != 0 { t.Fatalf("invocation cleanup left %d reserved pixels", budget.usedPixels) }
}

func TestSVGFilterInvocationBackgroundMaterializationRejectsInvalidFrame(t *testing.T) {
	deviceBounds := image.Rect(2, 4, 4, 6)
	context, err := newSVGFilterRasterExecutionContext(deviceBounds, deviceBounds, 4, 4)
	if err != nil { t.Fatal(err) }
	invocation, err := newSVGFilterRasterInvocation(context, nil, &temporarySurfaceBudget{})
	if err != nil { t.Fatal(err) }
	if _, _, err := invocation.materializeBackgroundInputs(image.NewRGBA(image.Rect(0, 0, 2, 2))); err == nil {
		invocation.Close()
		t.Fatal("expected mismatched background bounds to be rejected")
	}
	invocation.Close()
	if _, _, err := invocation.materializeBackgroundInputs(image.NewRGBA(deviceBounds)); err == nil {
		t.Fatal("expected closed invocation to be rejected")
	}
}


// L2515: direct BackgroundAlpha resampling uses the invocation's raster-to-user
// mapping, preserves non-zero device origins, and publishes alpha only.
func TestMakeBackgroundAlphaRasterSurfaceResamplesNonZeroDeviceBounds(t *testing.T) {
	deviceBounds := image.Rect(10, 20, 14, 22)
	context, err := newSVGFilterRasterExecutionContext(deviceBounds, deviceBounds, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x, alpha := range []uint8{0, 100, 200, 255} {
			backdrop.SetRGBA(deviceBounds.Min.X+x, y, color.RGBA{R: 90, G: 70, B: 50, A: alpha})
		}
	}
	before := append([]byte(nil), backdrop.Pix...)
	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaRasterSurface(context, budget, backdrop, nil)
	if err != nil {
		t.Fatalf("make BackgroundAlpha raster surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()
	if got, want := alpha.Bounds(), context.rasterBounds(); got != want {
		t.Fatalf("BackgroundAlpha raster bounds = %v, want %v", got, want)
	}
	for x, want := range []uint8{50, 228} {
		got := alpha.RGBAAt(x, 0)
		if got != (color.RGBA{A: want}) {
			t.Errorf("BackgroundAlpha raster pixel (%d,0) = %#v, want alpha-only %#v", x, got, color.RGBA{A: want})
		}
	}
	if got, want := budget.usedPixels, int64(2); got != want {
		t.Fatalf("reserved pixels = %d, want %d", got, want)
	}
	if !bytes.Equal(backdrop.Pix, before) {
		t.Fatal("BackgroundAlpha raster resampling mutated the immutable device backdrop")
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("released BackgroundAlpha raster left %d reserved pixels", budget.usedPixels)
	}
}


// L2580: BackgroundImage must be materialized from the active new-scope
// backdrop into the filterRes raster, not replaced with a transparent input.
func TestFilterBackgroundImageFilterResUsesBackdropSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="16 16"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f"` + tc.filterRes + `>
					<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
				</filter></defs>
				<g enable-background="new">
					<rect width="8" height="8" fill="red"/>
					<rect x="2" y="2" width="4" height="4" fill="blue" filter="url(#f)"/>
				</g>
			</svg>`
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render BackgroundImage with %s: %v", tc.name, err)
			}
			if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 255, A: 255}); got != want {
				t.Fatalf("backdrop outside filtered target = %#v, want %#v", got, want)
			}
			if got, want := dst.RGBAAt(4, 4), (color.RGBA{A: 255}); got != want {
				t.Fatalf("BackgroundImage multiply result = %#v, want opaque black %#v", got, want)
			}
		})
	}
}

// L2581: BackgroundAlpha must be derived from the same active backdrop
// snapshot when the filter executes in a separate filterRes raster. The
// assertion samples the target's interior so it measures backdrop alpha,
// not low-resolution SourceGraphic edge resampling.
func TestFilterBackgroundAlphaFilterResUsesBackdropSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="16 16"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f"` + tc.filterRes + `>
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter></defs>
				<g enable-background="new">
					<rect width="8" height="8" fill="red" opacity="0.5"/>
					<rect x="2" y="2" width="4" height="4" fill="blue" filter="url(#f)"/>
				</g>
			</svg>`
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render BackgroundAlpha with %s: %v", tc.name, err)
			}
			if got, want := dst.RGBAAt(0, 0).A, uint8(128); got != want {
				t.Fatalf("backdrop alpha outside filtered target = %d, want %d", got, want)
			}
			if got, want := dst.RGBAAt(4, 4).A, uint8(192); got != want {
				t.Fatalf("BackgroundAlpha composite output alpha = %d, want %d", got, want)
			}
		})
	}
}

// L2582: BackgroundImage and BackgroundAlpha must coexist in one filterRes
// graph, with named primitive results retaining the invocation snapshot.
func TestFilterCombinedBackgroundInputsFilterResNamedResults(t *testing.T) {
	for _, tc := range []struct {
		name, filterRes string
	}{
		{name: "device-raster"},
		{name: "filterRes-raster", filterRes: ` filterRes="8 8"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><filter id="f"` + tc.filterRes + `>
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated-source"/>
					<feBlend in="alpha-gated-source" in2="BackgroundImage"
						mode="multiply" result="combined-backdrop"/>
					<feComposite in="combined-backdrop" in2="BackgroundAlpha"
						operator="in" result="final-alpha-gated"/>
				</filter></defs>
				<g enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					<rect x="1" y="1" width="2" height="2" fill="blue" filter="url(#f)"/>
				</g>
			</svg>`
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render combined BackgroundImage/BackgroundAlpha with %s: %v", tc.name, err)
			}
			if got, want := dst.RGBAAt(0, 0).A, uint8(128); got != want {
				t.Fatalf("backdrop alpha outside filtered target = %d, want %d", got, want)
			}
			// filterRes first resamples the device-rendered SourceGraphic into
			// its independent raster, then restores the completed named-result
			// chain to device pixels. The aligned device-raster path therefore
			// retains its exact 176 alpha, while the filterRes round trip has the
			// expected two-stage interpolation/byte-quantization result.
			wantAlpha := uint8(176)
			if tc.filterRes != "" {
				wantAlpha = 174
			}
			if got := dst.RGBAAt(1, 1).A; got != wantAlpha {
				t.Fatalf("combined named-result output alpha = %d, want %d", got, wantAlpha)
			}
		})
	}
}


// TestBackgroundAlphaFilterResRoundTripPreservesUniformBackdrop verifies both
// filterRes sampling directions independently of geometry-edge antialiasing.
// A constant device-space alpha field must remain constant at interior samples
// for square and anisotropic intermediate rasters.
func TestBackgroundAlphaFilterResRoundTripPreservesUniformBackdrop(t *testing.T) {
	deviceBounds := image.Rect(0, 0, 8, 8)
	filterRegion := image.Rect(3, 0, 5, 4)
	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			backdrop.Pix[backdrop.PixOffset(x, y)+3] = 128
		}
	}

	for _, tc := range []struct {
		name string
		width, height int
	}{
		{name: "square", width: 8, height: 8},
		{name: "anisotropic", width: 13, height: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(deviceBounds, filterRegion, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create filterRes execution context: %v", err)
			}
			budget := &temporarySurfaceBudget{}
			alpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, backdrop, nil)
			if err != nil {
				t.Fatalf("materialize BackgroundAlpha raster: %v", err)
			}
			alphaReleased := false
			releaseAlphaOnce := func() {
				if !alphaReleased {
					releaseAlpha()
					alphaReleased = true
				}
			}
			t.Cleanup(releaseAlphaOnce)

			restored, releaseRestored, err := budget.allocate(deviceBounds)
			if err != nil {
				t.Fatalf("allocate restored device surface: %v", err)
			}
			restoredReleased := false
			releaseRestoredOnce := func() {
				if !restoredReleased {
					releaseRestored()
					restoredReleased = true
				}
			}
			t.Cleanup(releaseRestoredOnce)
			if err := resampleFilterSurfaceToDevice(restored, alpha, context.rasterSpace); err != nil {
				t.Fatalf("restore BackgroundAlpha to device space: %v", err)
			}

			if got := restored.RGBAAt(4, 1).A; got != 128 {
				t.Errorf("uniform BackgroundAlpha after filterRes round trip = %d, want 128", got)
			}
			if got := restored.RGBAAt(2, 1).A; got != 0 {
				t.Errorf("BackgroundAlpha outside filter region = %d, want transparent", got)
			}
			releaseRestoredOnce()
			releaseAlphaOnce()
			if budget.usedPixels != 0 {
				t.Errorf("temporary pixel budget after releases = %d, want 0", budget.usedPixels)
			}
		})
	}
}


// TestBackgroundAlphaFilterResSamplesSharpStepAtRasterPixelCenters pins the
// device-to-filterRes interpolation stage independently from final device
// restoration. The non-zero device origin catches accidental origin-zero
// assumptions while the sharp alpha edge makes each sample weight observable.
func TestBackgroundAlphaFilterResSamplesSharpStepAtRasterPixelCenters(t *testing.T) {
	deviceBounds := image.Rect(10, 20, 18, 28)
	filterRegion := image.Rect(13, 20, 15, 24)
	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := 14; x < deviceBounds.Max.X; x++ {
			backdrop.Pix[backdrop.PixOffset(x, y)+3] = 255
		}
	}

	for _, tc := range []struct {
		name string
		width, height int
		samples map[int]uint8
		restoredLeading, restoredInside uint8
	}{
		{name: "square", width: 8, height: 8, samples: map[int]uint8{3: 96, 4: 159}, restoredLeading: 16, restoredInside: 239},
		{name: "anisotropic", width: 13, height: 11, samples: map[int]uint8{6: 128, 7: 167}, restoredLeading: 8, restoredInside: 248},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(deviceBounds, filterRegion, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create filterRes execution context: %v", err)
			}
			budget := &temporarySurfaceBudget{}
			alpha, release, err := makeBackgroundAlphaRasterSurface(context, budget, backdrop, nil)
			if err != nil {
				t.Fatalf("materialize sharp-step BackgroundAlpha raster: %v", err)
			}
			released := false
			releaseOnce := func() {
				if !released {
					release()
					released = true
				}
			}
			t.Cleanup(releaseOnce)

			for x, want := range tc.samples {
				if got := alpha.RGBAAt(x, 5).A; got != want {
					t.Errorf("filterRes alpha at raster (%d,5) = %d, want %d", x, got, want)
				}
			}
			if got := alpha.RGBAAt(0, 5).A; got != 0 {
				t.Errorf("filterRes alpha before sharp edge = %d, want 0", got)
			}
			if got := alpha.RGBAAt(tc.width-1, 5).A; got != 255 {
				t.Errorf("filterRes alpha after sharp edge = %d, want 255", got)
			}

			restored, releaseRestored, err := budget.allocate(deviceBounds)
			if err != nil {
				t.Fatalf("allocate restored device surface: %v", err)
			}
			restoredReleased := false
			releaseRestoredOnce := func() {
				if !restoredReleased {
					releaseRestored()
					restoredReleased = true
				}
			}
			t.Cleanup(releaseRestoredOnce)
			if err := resampleFilterSurfaceToDevice(restored, alpha, context.rasterSpace); err != nil {
				t.Fatalf("restore sharp-step BackgroundAlpha to device space: %v", err)
			}
			if got := restored.RGBAAt(13, 22).A; got != tc.restoredLeading {
				t.Errorf("restored alpha at leading filter-region edge = %d, want %d", got, tc.restoredLeading)
			}
			if got := restored.RGBAAt(14, 22).A; got != tc.restoredInside {
				t.Errorf("restored alpha at sharp-edge device sample = %d, want %d", got, tc.restoredInside)
			}
			if got := restored.RGBAAt(12, 22).A; got != 0 {
				t.Errorf("restored alpha outside filter region = %d, want 0", got)
			}
			if got := restored.RGBAAt(17, 22).A; got != 0 {
				t.Errorf("restored alpha beyond filter region = %d, want 0", got)
			}
			releaseRestoredOnce()
			releaseOnce()
			if budget.usedPixels != 0 {
				t.Errorf("temporary pixel budget after releases = %d, want 0", budget.usedPixels)
			}
		})
	}
}


// TestBackgroundAlphaInvocationMatchesDirectFilterResSampling keeps the
// invocation-owned BackgroundImage→BackgroundAlpha path equivalent to the
// alpha-only direct resampler for every pixel in a non-zero-origin raster.
func TestBackgroundAlphaInvocationMatchesDirectFilterResSampling(t *testing.T) {
	deviceBounds := image.Rect(10, 20, 18, 28)
	filterRegion := image.Rect(13, 21, 16, 25)
	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			alpha := uint8(17 + (x-deviceBounds.Min.X)*23 + (y-deviceBounds.Min.Y)*11)
			if x >= 14 {
				alpha = uint8(96 + (y-deviceBounds.Min.Y)*19)
			}
			backdrop.SetRGBA(x, y, color.RGBA{R: uint8(x * 7), G: uint8(y * 3), B: 211, A: alpha})
		}
	}

	for _, tc := range []struct {
		name string
		width, height int
	}{
		{name: "square", width: 8, height: 8},
		{name: "anisotropic", width: 13, height: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(deviceBounds, filterRegion, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create filterRes execution context: %v", err)
			}

			directBudget := &temporarySurfaceBudget{}
			direct, releaseDirect, err := makeBackgroundAlphaRasterSurface(context, directBudget, backdrop, nil)
			if err != nil {
				t.Fatalf("materialize direct BackgroundAlpha raster: %v", err)
			}
			directReleased := false
			releaseDirectOnce := func() {
				if !directReleased {
					releaseDirect()
					directReleased = true
				}
			}
			t.Cleanup(releaseDirectOnce)

			invocationBudget := &temporarySurfaceBudget{}
			invocation, err := newSVGFilterRasterInvocation(context, nil, invocationBudget)
			if err != nil {
				t.Fatalf("create filter raster invocation: %v", err)
			}
			t.Cleanup(invocation.Close)
			backgroundImage, backgroundAlpha, err := invocation.materializeBackgroundInputs(backdrop)
			if err != nil {
				t.Fatalf("materialize invocation BackgroundImage/BackgroundAlpha: %v", err)
			}
			if backgroundImage.Bounds() != context.rasterBounds() || backgroundAlpha.Bounds() != context.rasterBounds() {
				t.Fatalf("invocation raster bounds = image %v alpha %v, want %v", backgroundImage.Bounds(), backgroundAlpha.Bounds(), context.rasterBounds())
			}

			for y := context.rasterBounds().Min.Y; y < context.rasterBounds().Max.Y; y++ {
				for x := context.rasterBounds().Min.X; x < context.rasterBounds().Max.X; x++ {
					want := direct.RGBAAt(x, y).A
					if got := backgroundAlpha.RGBAAt(x, y); got != (color.RGBA{A: want}) {
						t.Errorf("invocation BackgroundAlpha at (%d,%d) = %#v, want alpha-only %#v", x, y, got, color.RGBA{A: want})
					}
					if got := backgroundImage.RGBAAt(x, y).A; got != want {
						t.Errorf("invocation BackgroundImage alpha at (%d,%d) = %d, want direct alpha %d", x, y, got, want)
					}
				}
			}

			invocation.Close()
			releaseDirectOnce()
			if invocationBudget.usedPixels != 0 {
				t.Errorf("invocation budget after close = %d, want 0", invocationBudget.usedPixels)
			}
			if directBudget.usedPixels != 0 {
				t.Errorf("direct resampling budget after release = %d, want 0", directBudget.usedPixels)
			}
		})
	}
}


// TestBackgroundRegionPreservesRotatedHalfOpenPixelCenters verifies the
// inverse-mapped membership test for a composed rotation/shear transform.
// Its axis-aligned device bounds contain pixels that are outside the actual
// transformed region, so checking the bounding box alone is insufficient.
func TestBackgroundRegionPreservesRotatedHalfOpenPixelCenters(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0,
			y:      0,
			width:  2,
			height: 2,
		},
	}
	transform := matrix{a: 0, b: 1, c: -1, d: 1, e: 5, f: 0}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 8, 8)); err != nil {
		t.Fatalf("configure rotated/sheared background region: %v", err)
	}
	if got, want := frame.regionDeviceBounds, image.Rect(3, 0, 5, 4); got != want {
		t.Fatalf("rotated region device bounds = %v, want %v", got, want)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 4, y: 0, want: true},
		{x: 3, y: 1, want: true},
		{x: 4, y: 1, want: true},
		{x: 3, y: 2, want: true},
		{x: 4, y: 2, want: false},
		{x: 3, y: 3, want: false},
		{x: 4, y: 3, want: false},
		{x: 2, y: 1, want: false},
		{x: 5, y: 1, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}


// TestBackgroundAccumulationClipsRotatedRegionWithoutAABBLeak verifies that
// completed child pixels are published only inside the inverse-mapped region,
// not merely anywhere in its axis-aligned device bounds.
func TestBackgroundAccumulationClipsRotatedRegionWithoutAABBLeak(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 8)
	budget := &temporarySurfaceBudget{}
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate background accumulation surface: %v", err)
	}
	defer release()

	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		hasRegion: true,
		region: enableBackgroundRegion{
			x: 0, y: 0, width: 2, height: 2,
		},
		surface: surface,
	}
	frame.value = enableBackground{mode: enableBackgroundNew, regionValid: true, hasRegion: true, region: frame.region}
	if err := configureBackgroundRegion(frame, matrix{a: 0, b: 1, c: -1, d: 1, e: 5, f: 0}, bounds); err != nil {
		t.Fatalf("configure rotated background accumulation region: %v", err)
	}
	budget.background = frame

	layer := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			layer.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)

	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 4, y: 0, want: 255},
		{x: 3, y: 1, want: 255},
		{x: 4, y: 1, want: 255},
		{x: 3, y: 2, want: 255},
		{x: 4, y: 2, want: 0},
		{x: 3, y: 3, want: 0},
		{x: 4, y: 3, want: 0},
		{x: 2, y: 1, want: 0},
		{x: 5, y: 1, want: 0},
	} {
		if got := surface.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("accumulated background alpha at (%d,%d) = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
	if got := budget.usedPixels; got <= 0 {
		t.Fatalf("surface allocation accounting unexpectedly released before cleanup: %d", got)
	}
	release()
	if got := budget.usedPixels; got != 0 {
		t.Fatalf("surface budget after release = %d, want 0", got)
	}
}


// TestBackgroundSnapshotPreservesRotatedRegionAndClipsLaterAccumulation
// verifies that an isolated snapshot copies only the transformed region and
// retains its inverse mapping for subsequent sibling publication.
func TestBackgroundSnapshotPreservesRotatedRegionAndClipsLaterAccumulation(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 8)
	budget := &temporarySurfaceBudget{}
	parentSurface, parentRelease, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate parent background surface: %v", err)
	}
	defer parentRelease()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			parentSurface.SetRGBA(x, y, color.RGBA{G: 128, A: 128})
		}
	}
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
		hasRegion: true, surface: parentSurface,
	}
	frame.value = enableBackground{mode: enableBackgroundNew, regionValid: true, hasRegion: true, region: frame.region}
	if err := configureBackgroundRegion(frame, matrix{a: 0, b: 1, c: -1, d: 1, e: 5, f: 0}, bounds); err != nil {
		t.Fatalf("configure parent rotated region: %v", err)
	}
	budget.background = frame

	restore, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push rotated background snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == nil || snapshot == frame || snapshot.surface == nil {
		t.Fatal("pushBackgroundSnapshot did not install an independent surface")
	}
	if snapshot.regionTransform != frame.regionTransform ||
		snapshot.regionInverse != frame.regionInverse ||
		snapshot.regionDeviceBounds != frame.regionDeviceBounds ||
		!snapshot.regionMapped || snapshot.regionEmpty {
		t.Fatal("snapshot did not preserve the parent's transformed region mapping")
	}

	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 4, y: 0, want: 128},
		{x: 3, y: 1, want: 128},
		{x: 4, y: 1, want: 128},
		{x: 3, y: 2, want: 128},
		{x: 4, y: 2, want: 0},
		{x: 3, y: 3, want: 0},
		{x: 2, y: 1, want: 0},
	} {
		got := snapshot.surface.RGBAAt(sample.x, sample.y)
		if got.A != sample.want {
			t.Errorf("snapshot alpha at (%d,%d) = %d, want %d", sample.x, sample.y, got.A, sample.want)
		}
		want := color.RGBA{}
		if sample.want != 0 {
			want = color.RGBA{G: 128, A: 128}
		}
		if got != want {
			t.Errorf("snapshot pixel at (%d,%d) = %#v, want copied premultiplied pixel %#v", sample.x, sample.y, got, want)
		}
	}

	layer := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			layer.SetRGBA(x, y, color.RGBA{R: 255, A: 128})
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)
	for _, sample := range []struct {
		x, y int
		want color.RGBA
	}{
		{x: 4, y: 0, want: color.RGBA{R: 128, G: 64, A: 192}},
		{x: 3, y: 1, want: color.RGBA{R: 128, G: 64, A: 192}},
		{x: 4, y: 2, want: color.RGBA{}},
		{x: 3, y: 3, want: color.RGBA{}},
	} {
		if got := snapshot.surface.RGBAAt(sample.x, sample.y); got != sample.want {
			t.Errorf("snapshot after sibling accumulation at (%d,%d) = %#v, want %#v", sample.x, sample.y, got, sample.want)
		}
	}
	restore()
	if budget.background != frame {
		t.Fatal("restoring snapshot did not reinstate parent background frame")
	}
	if got := budget.usedPixels; got != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("surface budget after snapshot restore = %d, want parent allocation %d", got, bounds.Dx()*bounds.Dy())
	}
}

// TestRotatedBackgroundAlphaSamplingUsesAccumulatedRegionPixels exercises the
// region-masked accumulation buffer through the same alpha-only rasterizer
// used by BackgroundAlpha filter inputs.
func TestRotatedBackgroundAlphaSamplingUsesAccumulatedRegionPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 8)
	budget := &temporarySurfaceBudget{}
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate rotated backdrop: %v", err)
	}
	defer release()

	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, hasRegion: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
		surface: surface,
	}
	frame.value = enableBackground{mode: enableBackgroundNew, regionValid: true, hasRegion: true, region: frame.region}
	if err := configureBackgroundRegion(frame, matrix{a: 0, b: 1, c: -1, d: 1, e: 5, f: 0}, bounds); err != nil {
		t.Fatalf("configure rotated backdrop region: %v", err)
	}
	budget.background = frame

	layer := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			layer.SetRGBA(x, y, color.RGBA{G: 128, A: 128})
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)

	if got, want := frame.surface.RGBAAt(4, 1).A, uint8(128); got != want {
		t.Fatalf("accumulated rotated-region alpha at (4,1) = %d, want %d", got, want)
	}
	for _, point := range [][2]int{{2, 3}, {4, 3}, {4, 2}} {
		if got := frame.surface.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("accumulated alpha outside rotated region at %v = %d, want 0", point, got)
		}
	}

	for _, tc := range []struct {
		name string
		width, height int
	}{
		{name: "device-raster", width: 8, height: 8},
		{name: "filterRes-square", width: 8, height: 8},
		{name: "filterRes-anisotropic", width: 13, height: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(bounds, bounds, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create BackgroundAlpha raster context: %v", err)
			}
			alpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, frame.surface, nil)
			if err != nil {
				t.Fatalf("materialize rotated BackgroundAlpha: %v", err)
			}
			defer releaseAlpha()

			nonzero := 0
			for y := alpha.Bounds().Min.Y; y < alpha.Bounds().Max.Y; y++ {
				for x := alpha.Bounds().Min.X; x < alpha.Bounds().Max.X; x++ {
					got := alpha.RGBAAt(x, y)
					if got.R != 0 || got.G != 0 || got.B != 0 {
						t.Errorf("BackgroundAlpha RGB at (%d,%d) = %#v, want zero", x, y, got)
					}
					if got.A > 128 {
						t.Errorf("BackgroundAlpha at (%d,%d) = %d, exceeds captured alpha 128", x, y, got.A)
					}
					if got.A != 0 {
						nonzero++
					}
				}
			}
			if nonzero == 0 {
				t.Fatal("rotated BackgroundAlpha raster contains no captured pixels")
			}
		})
	}
}


// TestFilterResConstantOutputRestoresWithoutAlphaLoss isolates the final
// filterRes-to-device restoration and ordinary source-over compositor. A
// uniform intermediate result must remain uniform at interior device pixels;
// transformed BackgroundAlpha edge sampling is tested independently above.
func TestFilterResConstantOutputRestoresWithoutAlphaLoss(t *testing.T) {
	deviceBounds := image.Rect(0, 0, 8, 8)
	filterRegion := image.Rect(3, 0, 5, 4)
	for _, tc := range []struct {
		name string
		width, height int
	}{
		{name: "square", width: 8, height: 8},
		{name: "anisotropic", width: 13, height: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(deviceBounds, filterRegion, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create filterRes execution context: %v", err)
			}

			dst := image.NewRGBA(deviceBounds)
			for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
				for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
					dst.SetRGBA(x, y, color.RGBA{G: 128, A: 128})
				}
			}
			raster := image.NewRGBA(context.rasterBounds())
			for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
				for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
					raster.SetRGBA(x, y, color.RGBA{R: 128, A: 128})
				}
			}
			deviceScratch := image.NewRGBA(deviceBounds)
			if err := compositeSVGFilterRasterSurface(dst, raster, deviceScratch, context, filterRegion, floatBoundsFromRect(context.rasterBounds()), 1, nil, false, nil, false); err != nil {
				t.Fatalf("restore and composite constant filterRes output: %v", err)
			}

			if got, want := dst.RGBAAt(4, 1), (color.RGBA{R: 128, G: 64, A: 192}); got != want {
				t.Fatalf("constant filterRes output after device restoration = %#v, want %#v", got, want)
			}
			if got, want := dst.RGBAAt(2, 1), (color.RGBA{G: 128, A: 128}); got != want {
				t.Fatalf("pixel outside filter region after restoration = %#v, want unchanged backdrop %#v", got, want)
			}
		})
	}
}

// TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges
// keeps the alpha-only fast path byte-for-byte consistent with the full
// BackgroundImage rasterization for a clipped affine backdrop. The source
// snapshot contains a transformed parallelogram with transparent pixels
// outside the enable-background region; filterRes samples both its interior
// and its half-open boundary.
func TestBackgroundAlphaFilterResMatchesBackgroundImageAcrossAffineRegionEdges(t *testing.T) {
	deviceBounds := image.Rect(10, 18, 22, 30)
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0.25, y: 0.25, width: 2, height: 1.5},
		hasRegion: true,
	}
	transform := matrix{a: 1, b: 0.25, c: -0.5, d: 1, e: 12, f: 20}
	if err := configureBackgroundRegion(frame, transform, deviceBounds); err != nil {
		t.Fatalf("configure affine Background region: %v", err)
	}

	backdrop := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			if !backgroundPixelInRegion(frame, x, y) {
				continue
			}
			alpha := uint8(32 + ((x-deviceBounds.Min.X)*17+(y-deviceBounds.Min.Y)*23)%224)
			backdrop.SetRGBA(x, y, color.RGBA{
				R: alpha / 2, G: alpha / 3, B: alpha / 4, A: alpha,
			})
		}
	}

	context, err := newSVGFilterRasterExecutionContext(
		deviceBounds, deviceBounds, 19, 17,
	)
	if err != nil {
		t.Fatalf("create affine-edge filterRes context: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	backgroundImage, releaseImage, err := materializeSVGFilterRasterInput(context, backdrop, budget)
	if err != nil {
		t.Fatalf("materialize BackgroundImage filterRes: %v", err)
	}
	defer releaseImage()

	backgroundAlpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, backdrop, nil)
	if err != nil {
		t.Fatalf("materialize BackgroundAlpha filterRes: %v", err)
	}
	defer releaseAlpha()

	if backgroundImage.Bounds() != backgroundAlpha.Bounds() {
		t.Fatalf("filterRes bounds differ: BackgroundImage=%v BackgroundAlpha=%v",
			backgroundImage.Bounds(), backgroundAlpha.Bounds())
	}
	for y := backgroundImage.Bounds().Min.Y; y < backgroundImage.Bounds().Max.Y; y++ {
		for x := backgroundImage.Bounds().Min.X; x < backgroundImage.Bounds().Max.X; x++ {
			got := backgroundAlpha.RGBAAt(x, y)
			want := color.RGBA{A: backgroundImage.RGBAAt(x, y).A}
			if got != want {
				t.Fatalf("filterRes affine-edge alpha at (%d,%d) = %#v, want BackgroundImage alpha-only %#v",
					x, y, got, want)
			}
		}
	}
	if got, want := budget.usedPixels, int64(19*17*2); got != want {
		t.Fatalf("reserved filterRes pixels = %d, want %d before releases", got, want)
	}
}


// TestFilterResRoundTripPreservesUniformDeviceSurfaceAcrossOffsetRegions
// isolates the two resampling stages from filter primitive execution and
// affine clipping. A uniform premultiplied surface must remain uniform after
// device -> filterRes -> device conversion, including non-zero device origins
// and anisotropic raster dimensions.
func TestFilterResRoundTripPreservesUniformDeviceSurfaceAcrossOffsetRegions(t *testing.T) {
	for _, tc := range []struct {
		name string
		bounds image.Rectangle
		width, height int
	}{
		{name: "upscaled-anisotropic", bounds: image.Rect(10, 18, 22, 30), width: 19, height: 17},
		{name: "downscaled-anisotropic", bounds: image.Rect(7, 11, 19, 23), width: 5, height: 9},
		{name: "non-square-origin-zero", bounds: image.Rect(0, 0, 8, 6), width: 13, height: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := newSVGFilterRasterExecutionContext(tc.bounds, tc.bounds, tc.width, tc.height)
			if err != nil {
				t.Fatalf("create filterRes context: %v", err)
			}
			source := image.NewRGBA(tc.bounds)
			want := color.RGBA{R: 37, G: 61, B: 19, A: 127}
			for y := tc.bounds.Min.Y; y < tc.bounds.Max.Y; y++ {
				for x := tc.bounds.Min.X; x < tc.bounds.Max.X; x++ {
					source.SetRGBA(x, y, want)
				}
			}
			budget := &temporarySurfaceBudget{}
			raster, release, err := materializeSVGFilterRasterInput(context, source, budget)
			if err != nil {
				t.Fatalf("materialize filterRes input: %v", err)
			}
			defer release()

			restored := image.NewRGBA(tc.bounds)
			if err := resampleFilterSurfaceToDevice(restored, raster, context.rasterSpace); err != nil {
				t.Fatalf("restore filterRes output: %v", err)
			}
			for y := tc.bounds.Min.Y; y < tc.bounds.Max.Y; y++ {
				for x := tc.bounds.Min.X; x < tc.bounds.Max.X; x++ {
					if got := restored.RGBAAt(x, y); got != want {
						t.Fatalf("uniform round-trip pixel (%d,%d) = %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}

// TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes exercises the
// complete capture-to-input boundary without filter primitive execution:
// transformed-region clipping, backdrop accumulation, filterRes materialization,
// and the alpha-only fast path must all describe the same captured pixels.
// TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes keeps the alpha-only
// optimization equivalent to the ordinary BackgroundImage resampler for
// non-uniform content, transparent edges, offset device origins and anisotropic
// filterRes dimensions. The source pattern deliberately varies per channel so
// accidental reuse of color-channel data cannot satisfy the alpha comparison.
func TestPatternedAffineBackgroundAlphaMatchesImageAtFilterRes(t *testing.T) {
	deviceBounds := image.Rect(10, 18, 22, 30)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, hasRegion: true,
		region: enableBackgroundRegion{x: 0.25, y: 0.25, width: 2, height: 1.5},
	}
	transform := matrix{a: 1, b: 0.25, c: -0.5, d: 1, e: 12, f: 20}
	if err := configureBackgroundRegion(frame, transform, deviceBounds); err != nil {
		t.Fatalf("configure affine backdrop region: %v", err)
	}
	budget := &temporarySurfaceBudget{background: frame}
	if err := budget.ensureBackgroundSurface(deviceBounds); err != nil {
		t.Fatalf("allocate captured backdrop: %v", err)
	}
	t.Cleanup(func() {
		if frame.release != nil {
			frame.release()
			frame.release = nil
		}
	})

	layer := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			alpha := uint8((x*29 + y*17) % 256)
			// Keep RGB premultiplied while making all channels non-uniform.
			layer.SetRGBA(x, y, color.RGBA{
				R: uint8(int(alpha) * ((x*23)%256) / 255),
				G: uint8(int(alpha) * ((y*31)%256) / 255),
				B: alpha / 3,
				A: alpha,
			})
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)

	context, err := newSVGFilterRasterExecutionContext(deviceBounds, deviceBounds, 19, 17)
	if err != nil {
		t.Fatalf("create affine filterRes context: %v", err)
	}
	backgroundImage, releaseImage, err := materializeSVGFilterRasterInput(context, frame.surface, budget)
	if err != nil {
		t.Fatalf("materialize captured BackgroundImage: %v", err)
	}
	t.Cleanup(releaseImage)
	backgroundAlpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, frame.surface, nil)
	if err != nil {
		t.Fatalf("materialize captured BackgroundAlpha: %v", err)
	}
	t.Cleanup(releaseAlpha)

	inside, outside, varied := 0, 0, false
	firstAlpha := uint8(0)
	for y := context.rasterBounds().Min.Y; y < context.rasterBounds().Max.Y; y++ {
		for x := context.rasterBounds().Min.X; x < context.rasterBounds().Max.X; x++ {
			want := backgroundImage.RGBAAt(x, y).A
			if got := backgroundAlpha.RGBAAt(x, y).A; got != want {
				t.Fatalf("patterned BackgroundAlpha at raster (%d,%d) = %d, want BackgroundImage alpha %d",
					x, y, got, want)
			}
			if want == 0 {
				outside++
			} else {
				inside++
			}
			if x == context.rasterBounds().Min.X && y == context.rasterBounds().Min.Y {
				firstAlpha = want
			} else if want != firstAlpha {
				varied = true
			}
		}
	}
	if inside == 0 || outside == 0 || !varied {
		t.Fatalf("patterned affine capture coverage inside=%d outside=%d varied=%v; want transparent, covered and non-uniform samples",
			inside, outside, varied)
	}
}

func TestCapturedAffineBackgroundAlphaMatchesImageAtFilterRes(t *testing.T) {
	deviceBounds := image.Rect(10, 18, 22, 30)
	budget := &temporarySurfaceBudget{}
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0.25, y: 0.25, width: 2, height: 1.5},
	}
	transform := matrix{a: 1, b: 0.25, c: -0.5, d: 1, e: 12, f: 20}
	if err := configureBackgroundRegion(frame, transform, deviceBounds); err != nil {
		t.Fatalf("configure affine backdrop region: %v", err)
	}
	budget.background = frame
	if err := budget.ensureBackgroundSurface(deviceBounds); err != nil {
		t.Fatalf("allocate captured backdrop: %v", err)
	}
	t.Cleanup(func() {
		if frame.release != nil {
			frame.release()
			frame.release = nil
		}
	})
	layer := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			layer.SetRGBA(x, y, color.RGBA{G: 128, A: 128})
		}
	}
	budget.accumulateBackgroundSurface(layer, 1)

	context, err := newSVGFilterRasterExecutionContext(deviceBounds, deviceBounds, 19, 17)
	if err != nil {
		t.Fatalf("create affine filterRes context: %v", err)
	}
	backgroundImage, releaseImage, err := materializeSVGFilterRasterInput(context, frame.surface, budget)
	if err != nil {
		t.Fatalf("materialize captured BackgroundImage: %v", err)
	}
	t.Cleanup(releaseImage)
	backgroundAlpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, frame.surface, nil)
	if err != nil {
		t.Fatalf("materialize captured BackgroundAlpha: %v", err)
	}
	t.Cleanup(releaseAlpha)

	inside, outside := 0, 0
	for y := context.rasterBounds().Min.Y; y < context.rasterBounds().Max.Y; y++ {
		for x := context.rasterBounds().Min.X; x < context.rasterBounds().Max.X; x++ {
			want := color.RGBA{A: backgroundImage.RGBAAt(x, y).A}
			if got := backgroundAlpha.RGBAAt(x, y); got != want {
				t.Fatalf("captured BackgroundAlpha at raster (%d,%d) = %#v, want BackgroundImage alpha %#v",
					x, y, got, want)
			}
			if want.A == 0 {
				outside++
			} else {
				inside++
			}
		}
	}
	if inside == 0 || outside == 0 {
		t.Fatalf("affine capture coverage inside=%d outside=%d; want both non-empty", inside, outside)
	}
}


// DEV-045: filterRes backdrop samples must follow the complete filter-to-device
// transform, including rotation and anisotropic intermediate dimensions.
func TestAffineFilterResBackgroundInputsFollowFilterToDevice(t *testing.T) {
	deviceBounds := image.Rect(0, 0, 16, 16)
	filterToDevice := matrix{a: 0, b: 1, c: -1, d: 0, e: 12, f: 2}
	geometry := svgFilterRasterGeometry{
		filterToDevice: filterToDevice,
		x: 0, y: 0, width: 8, height: 4,
		valid: true,
	}
	context, err := newSVGFilterRasterExecutionContextWithGeometry(
		deviceBounds, deviceBounds, 8, 4, geometry,
	)
	if err != nil {
		t.Fatalf("create rotated anisotropic filterRes context: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	source := image.NewRGBA(deviceBounds)
	for y := deviceBounds.Min.Y; y < deviceBounds.Max.Y; y++ {
		for x := deviceBounds.Min.X; x < deviceBounds.Max.X; x++ {
			alpha := uint8(1 + x*11 + y*7)
			source.SetRGBA(x, y, color.RGBA{
				R: alpha / 3, G: alpha / 2, B: alpha / 4, A: alpha,
			})
		}
	}

	backgroundImage, releaseImage, err := materializeSVGFilterRasterInput(context, source, budget)
	if err != nil {
		t.Fatalf("materialize affine BackgroundImage: %v", err)
	}
	t.Cleanup(releaseImage)
	backgroundAlpha, releaseAlpha, err := makeBackgroundAlphaRasterSurface(context, budget, source, nil)
	if err != nil {
		t.Fatalf("materialize affine BackgroundAlpha: %v", err)
	}
	t.Cleanup(releaseAlpha)

	// The filter raster is 8x4 while its device-space footprint is rotated.
	// Pixel centers therefore map to device sample indices (11-y, 2+x).
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			deviceX, deviceY := 11-y, 2+x
			want := source.RGBAAt(deviceX, deviceY)
			if got := backgroundImage.RGBAAt(x, y); got != want {
				t.Fatalf("BackgroundImage raster (%d,%d) = %#v, want device (%d,%d) %#v",
					x, y, got, deviceX, deviceY, want)
			}
			if got, wantAlpha := backgroundAlpha.RGBAAt(x, y), (color.RGBA{A: want.A}); got != wantAlpha {
				t.Fatalf("BackgroundAlpha raster (%d,%d) = %#v, want device (%d,%d) alpha %#v",
					x, y, got, deviceX, deviceY, wantAlpha)
			}
		}
	}
}


func TestAccumulateBackgroundRestoreWaitsForNestedNewScopeAndClearsBorrow(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}

	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	ownerSurface := owner.surface

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	if accumulate.surface != ownerSurface {
		t.Fatal("accumulate frame must borrow the owner surface")
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	child := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate child surface: %v", err)
	}
	childSurface := child.surface
	if childSurface == ownerSurface || budget.usedPixels != 8 {
		t.Fatalf("nested surfaces are not independently reserved: child=%p owner=%p pixels=%d",
			childSurface, ownerSurface, budget.usedPixels)
	}

	// An out-of-order restore must remain retryable and must not clear a
	// borrowed surface while the nested owner is still active.
	restoreAccumulate()
	if budget.background != child || accumulate.surface != ownerSurface ||
		budget.usedPixels != 8 {
		t.Fatal("out-of-order accumulate restore disturbed the active child")
	}

	restoreChild()
	if budget.background != accumulate || child.surface != nil ||
		budget.usedPixels != 4 {
		t.Fatal("child restore did not return to the accumulate frame")
	}
	restoreAccumulate()
	if budget.background != owner || accumulate.surface != nil ||
		accumulate.release != nil || budget.usedPixels != 4 {
		t.Fatalf("accumulate restore did not clear only its borrowed reference: background=%p surface=%p release=%v pixels=%d",
			budget.background, accumulate.surface, accumulate.release != nil, budget.usedPixels)
	}

	// A repeated restore closure must not pop a later, unrelated scope.
	restoreLater := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	later := budget.background
	restoreAccumulate()
	if budget.background != later {
		t.Fatal("repeated accumulate restore popped a later scope")
	}
	restoreLater()
	restoreOwner()
	if budget.background != nil || owner.surface != nil || budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked state: background=%p ownerSurface=%p pixels=%d",
			budget.background, owner.surface, budget.usedPixels)
	}
}


// A nested snapshot that remains active must keep the lazily-created owner
// surface alive when the enclosing feImage snapshot cannot unwind.
func TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	root := &backgroundContext{mode: enableBackgroundNew, available: true}
	budget := &temporarySurfaceBudget{background: root}
	var outerSnapshot *backgroundContext
	var restoreInner func()

	err := renderFeImageFragment(
		image.NewRGBA(bounds),
		bounds,
		make(map[string]bool),
		"outer-feimage",
		nil,
		func() error {
			outerSnapshot = budget.background
			var err error
			restoreInner, err = budget.pushBackgroundSnapshot(bounds)
			return err
		},
		budget,
	)
	if err == nil || !strings.Contains(err.Error(), "unbalanced Background snapshot") {
		t.Fatalf("render nested feImage fragment error = %v, want unbalanced Background snapshot", err)
	}
	if outerSnapshot == nil || budget.background == outerSnapshot ||
		budget.background == nil || budget.background.parent != outerSnapshot {
		t.Fatalf("nested snapshot stack = current %p outer %p, want a live inner child", budget.background, outerSnapshot)
	}
	if root.surface == nil || root.release == nil {
		t.Fatal("owner surface was rolled back while a nested snapshot still referenced its ancestry")
	}

	// Unwind the deliberately retained inner snapshot. Its restore must
	// automatically pop the pending outer feImage snapshot and release the
	// owner scaffolding only after the child no longer references it.
	restoreInner()
	if budget.background != root {
		t.Fatalf("inner snapshot restore = %p, want pending outer restore to return to root %p", budget.background, root)
	}
	if outerSnapshot.release != nil || outerSnapshot.surface != nil || outerSnapshot.restorePending || outerSnapshot.restore != nil {
		t.Fatal("pending outer snapshot was not fully released after its child unwound")
	}
	if root.release != nil || root.surface != nil {
		t.Fatal("feImage owner scaffolding was not released after deferred snapshot unwind")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after deferred nested unwind = %d, want 0", budget.usedPixels)
	}
}


func TestFeImageRenderErrorReportsUnbalancedBackgroundSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	root := &backgroundContext{mode: enableBackgroundNew, available: true}
	budget := &temporarySurfaceBudget{background: root}
	wantErr := errors.New("nested fragment render failed")
	var restoreInner func()

	err := renderFeImageFragment(
		image.NewRGBA(bounds),
		bounds,
		make(map[string]bool),
		"outer-feimage-error",
		nil,
		func() error {
			var err error
			restoreInner, err = budget.pushBackgroundSnapshot(bounds)
			if err != nil {
				return err
			}
			return wantErr
		},
		budget,
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("render error = %v, want to preserve %v", err, wantErr)
	}
	if !strings.Contains(err.Error(), "unbalanced Background snapshot") {
		t.Fatalf("render error = %v, want unbalanced Background snapshot context", err)
	}
	if budget.background == nil || budget.background.parent == nil ||
		root.surface == nil || root.release == nil {
		t.Fatal("failed nested render did not preserve its active snapshot ancestry")
	}

	// Complete the deliberately interrupted unwind in stack order. The
	// pending outer snapshot must restore itself and release its owner
	// scaffolding even when the fragment render returned an error.
	restoreInner()
	if budget.background != root {
		t.Fatalf("inner snapshot restore left Background frame %p active, want root %p", budget.background, root)
	}
	if root.release != nil || root.surface != nil {
		t.Fatal("feImage owner scaffolding was not released after deferred error-path unwind")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after deferred error-path unwind = %d, want 0", budget.usedPixels)
	}
}


func TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	outer := budget.background
	released := 0
	outer.release = func() { released++ }

	restoreInner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	inner := budget.background
	restoreOuter()
	if budget.background != inner || !outer.restorePending {
		t.Fatal("outer scope restore should remain pending while its child is active")
	}
	if released != 0 {
		t.Fatal("outer scope resources were released while the child still referenced the scope")
	}

	restoreInner()
	if budget.background != outer || !outer.restorePending {
		t.Fatal("child restore should reinstate the pending outer frame without cascading its restore")
	}
	if released != 0 {
		t.Fatal("outer scope resources were released before its explicit restore retry")
	}

	restoreOuter()
	if budget.background != nil {
		t.Fatalf("explicit outer retry left Background frame %p active, want nil", budget.background)
	}
	if released != 1 {
		t.Fatalf("outer scope release count = %d, want exactly one", released)
	}
	if outer.restore != nil || outer.restorePending {
		t.Fatal("restored outer scope retained its pending restore callback")
	}
}


// Consolidated Background owner rollback regression.
func TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	ownerGeneration := uint64(0)
	if owner.generation != 1 || owner.surface == nil || owner.release == nil {
		t.Fatalf("owner setup: generation=%d surface=%p release=%t",
			owner.generation, owner.surface, owner.release != nil)
	}
	ownerHadSurface := false

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested Background snapshot: %v", err)
	}
	snapshot := budget.background
	restoreChildScope := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	childScope := budget.background

	var rollbackCount int
	rollback := func() {
		rollbackCount++
		if ownerHadSurface || owner.surface == nil {
			return
		}
		if owner.release != nil {
			owner.release()
			owner.release = nil
		}
		owner.surface = nil
		owner.generation = ownerGeneration
	}
	rollbackBackgroundOwnerSurfaceAfterDescendants(
		budget, owner, rollback,
	)
	// The outer snapshot requests restoration while a nested scope still
	// references it. Owner rollback must remain pending until both unwind.
	restoreSnapshot()
	if !snapshot.restorePending || budget.background != childScope {
		t.Fatal("snapshot restore was not deferred behind the active child scope")
	}
	if owner.surface == nil || owner.release == nil || rollbackCount != 0 {
		t.Fatal("owner surface was rolled back before nested snapshot ancestry unwound")
	}

	restoreChildScope()
	if budget.background != snapshot {
		t.Fatalf("child unwind restored frame %p, want pending snapshot %p", budget.background, snapshot)
	}
	// Generic scope restoration is deliberately non-cascading. The snapshot
	// owner retries its pending restore after its direct child has unwound.
	restoreSnapshot()
	if budget.background != owner {
		t.Fatalf("explicit snapshot retry restored frame %p, want owner %p", budget.background, owner)
	}
	if owner.surface != nil || owner.release != nil || owner.generation != ownerGeneration {
		t.Fatalf("deferred owner rollback left state: surface=%p release=%t generation=%d",
			owner.surface, owner.release != nil, owner.generation)
	}
	if rollbackCount != 1 || budget.usedPixels != 0 {
		t.Fatalf("deferred rollback count=%d reserved=%d, want 1 and 0",
			rollbackCount, budget.usedPixels)
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("final cleanup: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}


func TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	var calls []int
	appendBackgroundAfterRestore(frame, func() {
		calls = append(calls, 1)
	})
	appendBackgroundAfterRestore(frame, func() {
		calls = append(calls, 2)
	})

	restore()
	if budget.background != nil {
		t.Fatalf("restored callback frame left Background frame %p active", budget.background)
	}
	if len(calls) != 2 || calls[0] != 1 || calls[1] != 2 {
		t.Fatalf("afterRestore callbacks = %v, want registration order [1 2]", calls)
	}
	if frame.afterRestore != nil {
		t.Fatal("restored frame retained its afterRestore callback chain")
	}
}


func TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	ownerGeneration := uint64(0)
	childRestore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	rollbackCount := 0
	rollback := func() {
		rollbackCount++
		if owner.release != nil {
			owner.release()
			owner.release = nil
		}
		owner.surface = nil
		owner.generation = ownerGeneration
	}
	rollbackBackgroundOwnerSurfaceAfterDescendants(budget, owner, rollback)
	if owner.surface == nil || rollbackCount != 0 {
		t.Fatal("owner surface was rolled back while its direct child scope was active")
	}
	childRestore()
	if budget.background != owner || owner.surface != nil || owner.release != nil ||
		owner.generation != ownerGeneration || rollbackCount != 1 || budget.usedPixels != 0 {
		t.Fatalf("direct child scope unwind: frame=%p owner=%p surface=%p release=%t generation=%d rollback=%d reserved=%d",
			budget.background, owner, owner.surface, owner.release != nil,
			owner.generation, rollbackCount, budget.usedPixels)
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("final cleanup: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}


// backgroundTestClipPolygon clips a convex polygon to one axis-aligned
// half-plane. It is deliberately test-local and does not use renderer
// clipping/rasterization code, keeping the coverage oracle independent.
func backgroundTestClipPolygon(polygon [][2]float64, axis int, edge float64, keepGreater bool) [][2]float64 {
	if len(polygon) == 0 {
		return nil
	}
	inside := func(point [2]float64) bool {
		if keepGreater {
			return point[axis] >= edge
		}
		return point[axis] <= edge
	}
	intersection := func(a, b [2]float64) [2]float64 {
		delta := b[axis] - a[axis]
		if delta == 0 {
			return a
		}
		t := (edge - a[axis]) / delta
		return [2]float64{
			a[0] + t*(b[0]-a[0]),
			a[1] + t*(b[1]-a[1]),
		}
	}
	result := make([][2]float64, 0, len(polygon)+2)
	previous := polygon[len(polygon)-1]
	previousInside := inside(previous)
	for _, current := range polygon {
		currentInside := inside(current)
		switch {
		case currentInside && previousInside:
			result = append(result, current)
		case currentInside && !previousInside:
			result = append(result, intersection(previous, current), current)
		case !currentInside && previousInside:
			result = append(result, intersection(previous, current))
		}
		previous, previousInside = current, currentInside
	}
	return result
}

// backgroundTestAffinePixelCoverage computes exact polygon/pixel intersection
// area for a transformed rectangle. It intentionally avoids antialiasing,
// sampleFilterBilinear, and all renderer-owned coverage helpers.
func backgroundTestAffinePixelCoverage(transform matrix, rect floatBounds, pixel image.Rectangle) float64 {
	polygon := [][2]float64{
		{transform.a*rect.minX + transform.c*rect.minY + transform.e, transform.b*rect.minX + transform.d*rect.minY + transform.f},
		{transform.a*rect.maxX + transform.c*rect.minY + transform.e, transform.b*rect.maxX + transform.d*rect.minY + transform.f},
		{transform.a*rect.maxX + transform.c*rect.maxY + transform.e, transform.b*rect.maxX + transform.d*rect.maxY + transform.f},
		{transform.a*rect.minX + transform.c*rect.maxY + transform.e, transform.b*rect.minX + transform.d*rect.maxY + transform.f},
	}
	polygon = backgroundTestClipPolygon(polygon, 0, float64(pixel.Min.X), true)
	polygon = backgroundTestClipPolygon(polygon, 0, float64(pixel.Max.X), false)
	polygon = backgroundTestClipPolygon(polygon, 1, float64(pixel.Min.Y), true)
	polygon = backgroundTestClipPolygon(polygon, 1, float64(pixel.Max.Y), false)
	if len(polygon) < 3 {
		return 0
	}
	twiceArea := 0.0
	for i, point := range polygon {
		next := polygon[(i+1)%len(polygon)]
		twiceArea += point[0]*next[1] - next[0]*point[1]
	}
	return math.Abs(twiceArea) / 2
}

// TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap establishes
// analytically known partial/full pixel coverage for a rotated/sheared
// rectangle. It is a geometry oracle for subsequent filterRes sampling tests,
// not an assertion that bilinear reconstruction must equal area coverage.
func TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap(t *testing.T) {
	transform := matrix{a: 0, b: 1, c: -1, d: 1, e: 5, f: 0}
	rect := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	for _, tc := range []struct {
		name string
		pixel image.Rectangle
		want float64
	}{
		{name: "left-half-covered", pixel: image.Rect(3, 1, 4, 2), want: 0.5},
		{name: "interior-full", pixel: image.Rect(4, 1, 5, 2), want: 1},
		{name: "interior-full-lower", pixel: image.Rect(3, 2, 4, 3), want: 1},
		{name: "right-half-covered", pixel: image.Rect(4, 2, 5, 3), want: 0.5},
		{name: "outside", pixel: image.Rect(2, 1, 3, 2), want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := backgroundTestAffinePixelCoverage(transform, rect, tc.pixel); math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("independent affine coverage for pixel %v = %.12f, want %.12f", tc.pixel, got, tc.want)
			}
		})
	}
}
