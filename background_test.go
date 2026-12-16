package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
)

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
