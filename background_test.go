package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
)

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
			if got := dst.RGBAAt(0, 0).A; got < want-2 || got > want+2 {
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

	// The first filtered sibling sees the original half-alpha red backdrop.
	// Its output is then part of the backdrop observed by the next sibling.
	// Thus the second mask is based on the updated ~160-alpha backdrop, not
	// the stale ~128-alpha snapshot captured before the first filtered sibling.
	if got := dst.RGBAAt(0, 0).A; got < 218 || got > 222 {
		t.Fatalf("sequential filtered siblings alpha = %d, want approximately 220", got)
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
func TestNestedBackgroundSeedUsesNearestDisabledNewCanvas(t *testing.T) {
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
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("nested surface pixel = %#v, want nearest ancestor new canvas, even when its filter input is unavailable", got)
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
		{name: "BackgroundAlpha", got: rendered[0], want: rendered[2]},
		{name: "BackgroundImage", got: rendered[1], want: rendered[3]},
	} {
		for i := range comparison.got {
			if comparison.got[i] != comparison.want[i] {
				t.Fatalf("%s nested accumulate output differs from explicit-opacity reference at byte %d: got %d, want %d", comparison.name, i, comparison.got[i], comparison.want[i])
			}
		}
	}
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
	accumulate := budget.background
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
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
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

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit from the later primitive", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after BackgroundAlpha cache cleanup = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after successful retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 120 {
		t.Fatalf("retry output pixel = %#v, want red masked by half-alpha backdrop", got)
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
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter graph should fit with one shared BackgroundAlpha allocation: %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d", got, want)
	}
	if got := dst.RGBAAt(0, 0).A; got != 64 {
		t.Fatalf("twice-masked output alpha = %d, want 64", got)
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
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 85, B: 170, A: 192}); got != want {
			t.Errorf("pixel inside background region and clip (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{5, 3}, {3, 6}, {1, 3}, {6, 6}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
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
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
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
		t.Fatal("Filter with unresolved later primitive input unexpectedly succeeded")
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
	filter.children[1].attrs["in2"] = "BackgroundAlpha"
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
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// SourceGraphic, one cached BackgroundAlpha materialization, and three
	// primitive outputs consume twenty pixels. BackgroundImage borrows the
	// active backdrop and the final BackgroundAlpha read reuses its cache.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
				if got.A < 188 || got.A > 196 || got.R != 0 || got.G != 0 {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha near 192 with blue-filter contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 255, A: 128}) {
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
				if got.A < 126 || got.A > 130 {
					t.Errorf("pixel (%d,%d) alpha = %d, want approximately 128 inside mask/clip intersection", x, y, got.A)
				}
				if got.B <= got.R {
					t.Errorf("pixel (%d,%d) = %#v, want blue filtered content inside intersection", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel (%d,%d) alpha = %d, want 0 outside mask/clip intersection", x, y, got.A)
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
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
			if got != (color.RGBA{R: 255, A: 128}) {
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
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
	if got, want := dst.RGBAAt(0, 0).A, uint8(128); got != want {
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
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic, the BackgroundAlpha materialization, and the first
	// primitive output each reserve four pixels. The following flood must
	// fail, exercising cleanup after the snapshot has been cached.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter")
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
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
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
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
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
	// red backdrop for multiply. The resulting black contribution is then
	// composited over the half-alpha red sibling.
	if got, want := dst.RGBAAt(4, 1), (color.RGBA{A: 192}); got != want {
		t.Fatalf("pixel inside transformed region = %#v, want %#v", got, want)
	}
	// This point is inside the nested viewport but outside the explicit
	// background region. The filtered element must not consume either
	// background input there, leaving the earlier half-alpha red sibling.
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside transformed region (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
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
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside shared background region (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}

// Consolidated from background_composed_affine_nested_svg_integration_test.go
func TestComposedAffineNestedSVGRegionScopesBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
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

	// The nested viewport uses a rotation+shear+translation matrix. Its
	// explicit 2x2 user-space backdrop region maps to a parallelogram.
	// (4,1) lies inside that region; (3,1) and (4,3) lie inside the
	// transformed viewport but outside the explicit backdrop region.
	if got := dst.RGBAAt(4, 1); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside composed transformed region = %#v, want opaque black", got)
	}
	for _, point := range [][2]int{{3, 1}, {4, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("pixel outside composed transformed region (%d,%d) = %#v, want lime", point[0], point[1], got)
		}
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
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime",
	}}
	ids := map[string]*svgNode{"combined-retry": filter}

	// BackgroundAlpha materialization and the first primitive output each
	// reserve four pixels. The following flood output must fail at this limit.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 13, B: 19, A: 23})
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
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
			} else if got != plain {
				t.Errorf("nested Background Filter changed transparent Pattern gap at (%d,%d): %#v -> %#v", x, y, plain, got)
			} else {
				unchangedGaps++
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
		return applySVGFilter(dst, caller, svgStyle{}, identity(), nil, patterns,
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

	badNode := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "-1", "height": "2",
	}}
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
	badChild := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "-1", "height": "2",
	}}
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
