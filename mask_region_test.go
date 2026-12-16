package svg2image

import (
	"bytes"
	"fmt"
	"math"
	"testing"
)

// --- Consolidated from mask_region_negative_oversized_bounds_render_test.go ---
func TestSVGMaskRegionNegativeOffsetAndOversizedObjectBoundingBoxExtent(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14">
		<defs>
			<mask id="expanded" maskUnits="objectBoundingBox"
				x="-25%" y="-25%" width="150%" height="150%"
				maskContentUnits="objectBoundingBox">
				<rect x="0" y="0" width="1" height="1" fill="white"/>
			</mask>
			<mask id="user-region" maskUnits="userSpaceOnUse"
				x="-2" y="0" width="20" height="14"
				maskContentUnits="userSpaceOnUse">
				<rect x="-10" y="0" width="40" height="14" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="8" fill="red" mask="url(#expanded)"/>
		<rect x="14" y="2" width="8" height="8" fill="blue" mask="url(#user-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 14
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(mask region boundaries): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(5, 5); got != 255 {
		t.Errorf("negative/oversized objectBoundingBox region clipped target interior: alpha=%d, want 255", got)
	}
	if got := alphaAt(16, 5); got != 255 {
		t.Errorf("userSpaceOnUse region should retain target portion inside x<=18: alpha=%d, want 255", got)
	}
	if got := alphaAt(20, 5); got != 0 {
		t.Errorf("userSpaceOnUse region should clip target portion beyond x=18: alpha=%d, want 0", got)
	}
	if got := alphaAt(25, 5); got != 0 {
		t.Errorf("outside both masked targets alpha=%d, want 0", got)
	}
}

// --- Consolidated from mask_region_user_space_bounded_clip_filter_render_test.go ---
func TestSVGBoundedMaskSurfaceRendersNestedClipPathAndFilter(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="22" y="14" width="4" height="5"/>
			</clipPath>
			<filter id="shift"><feOffset dx="1" dy="0"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)">
					<rect x="20" y="12" width="8" height="9" fill="white" filter="url(#shift)"/>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded mask with nested clipPath and filter: %v", err)
	}
	for _, point := range [][2]int{{22, 14}, {24, 16}, {25, 18}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 255 {
			t.Errorf("expected visible clipped/filter output at %v, alpha=%d", point, got)
		}
	}
	for _, point := range [][2]int{{21, 16}, {26, 16}, {24, 20}, {31, 16}, {40, 30}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("expected transparent pixel outside clipped/filter output at %v, alpha=%d", point, got)
		}
	}
}

// --- Consolidated from mask_region_user_space_bounded_filter_expansion_render_test.go ---
func TestSVGBoundedMaskFilterCanShiftSourceIntoMaskRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="19" y="14" width="1" height="1"/>
			</clipPath>
			<filter id="shift" filterUnits="userSpaceOnUse" x="19" y="12" width="12" height="9">
				<feOffset dx="1" dy="0"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)">
					<rect x="19" y="14" width="1" height="1" fill="white" filter="url(#shift)"/>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded Mask with source outside region shifted inward: %v", err)
	}
	if got := img.RGBAAt(20, 14).A; got != 255 {
		t.Fatalf("filtered source just outside Mask region should shift into pixel (20,14), alpha=%d", got)
	}
	for _, point := range [][2]int{{19, 14}, {21, 14}, {20, 13}, {20, 15}, {31, 14}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("expected transparent pixel outside shifted Mask output at %v, alpha=%d", point, got)
		}
	}
}

// --- Consolidated from mask_region_user_space_bounded_filter_influence_render_test.go ---
func TestSVGBoundedMaskFilterExpansionCoversBlurAndMorphology(t *testing.T) {
	tests := []struct {
		name, filter string
		wantX, wantY int
	}{
		{
			name: "gaussian blur spreads source inward",
			filter: `<filter id="f" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feGaussianBlur stdDeviation="1"/></filter>`,
			wantX: 20, wantY: 14,
		},
		{
			name: "morphology dilation spreads source inward",
			filter: `<filter id="f" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feMorphology operator="dilate" radius="1"/></filter>`,
			wantX: 20, wantY: 14,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
				<defs>` + tt.filter + `
					<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="19" y="14" width="1" height="1"/></clipPath>
					<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
						maskContentUnits="userSpaceOnUse" mask-type="alpha">
						<g clip-path="url(#clip)"><rect x="19" y="14" width="1" height="1" fill="white" filter="url(#f)"/></g>
					</mask>
				</defs>
				<rect width="48" height="36" fill="red" mask="url(#m)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 48, 36
			img, err := Render(source, opts)
			if err != nil {
				t.Fatalf("Render bounded Mask with expanding Filter: %v", err)
			}
			if got := img.RGBAAt(tt.wantX, tt.wantY).A; got == 0 {
				t.Fatalf("Filter output should expand source into Mask at (%d,%d), alpha=0", tt.wantX, tt.wantY)
			}
			if got := img.RGBAAt(19, 14).A; got != 0 {
				t.Fatalf("source outside final Mask region leaked at (19,14), alpha=%d", got)
			}
			if got := img.RGBAAt(31, 14).A; got != 0 {
				t.Fatalf("Filter output escaped Mask region at (31,14), alpha=%d", got)
			}
		})
	}
}

func TestSVGBoundedMaskNestedFilterChainCanExpandSourceIntoMask(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<filter id="first" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feOffset dx="1" dy="0"/></filter>
			<filter id="second" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feOffset dx="1" dy="0"/></filter>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="18" y="14" width="1" height="1"/></clipPath>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)" filter="url(#first)">
					<g filter="url(#second)"><rect x="18" y="14" width="1" height="1" fill="white"/></g>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded Mask with nested Filter chain: %v", err)
	}
	if got := img.RGBAAt(20, 14).A; got != 255 {
		t.Fatalf("nested Filter chain should move source into Mask at (20,14), alpha=%d", got)
	}
	for _, point := range [][2]int{{18, 14}, {19, 14}, {21, 14}, {31, 14}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("unexpected output outside final nested Filter Mask result at %v, alpha=%d", point, got)
		}
	}
}

// --- Consolidated from mask_region_user_space_bounded_fractional_clip_filter_render_test.go ---
func TestSVGBoundedMaskFractionalRotatedClipFilterMatchesComposedTransform(t *testing.T) {
	parent, err := parseTransformList("translate(18 8) rotate(17)")
	if err != nil {
		t.Fatal(err)
	}
	child, err := parseTransformList("skewX(11)")
	if err != nil {
		t.Fatal(err)
	}
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil {
		t.Fatal(err)
	}
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)

	defs := `<defs>
		<clipPath id="clip" clipPathUnits="userSpaceOnUse">
			<rect x="1" y="1" width="11" height="7"/>
		</clipPath>
		<filter id="shift"><feOffset dx="0.75" dy="0.5"/></filter>
		<mask id="m" maskUnits="userSpaceOnUse" x="0.25" y="0.25"
			width="13.5" height="8.5" maskContentUnits="userSpaceOnUse" mask-type="alpha">
			<g clip-path="url(#clip)">
				<rect width="14" height="9" fill="white" filter="url(#shift)"/>
			</g>
		</mask>
	</defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="44">` + defs +
		`<g transform="translate(18 8) rotate(17)"><rect width="14" height="9" transform="skewX(11)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="44">` + defs +
		`<rect width="14" height="9" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 56, 44
	gotNested, err := Render(nested, opts)
	if err != nil {
		t.Fatalf("Render nested fractional bounded Mask: %v", err)
	}
	gotFlat, err := Render(flat, opts)
	if err != nil {
		t.Fatalf("Render composed-matrix fractional bounded Mask: %v", err)
	}
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested rotate/skew with fractional bounded Mask, ClipPath, and Filter differs from equivalent composed matrix")
	}

	partial, opaque := 0, 0
	for i := 3; i < len(gotNested.Pix); i += 4 {
		a := gotNested.Pix[i]
		if a > 0 && a < 255 {
			partial++
		}
		if a == 255 {
			opaque++
		}
	}
	if partial == 0 {
		t.Fatal("expected fractional transformed Mask edges to produce partial coverage")
	}
	if opaque == 0 {
		t.Fatal("expected clipped and filtered Mask content to retain opaque interior pixels")
	}
}

// --- Consolidated from mask_region_user_space_bounded_nested_viewport_render_test.go ---
func TestSVGBoundedMaskSurfaceWithRotatedSkewedTargetAndNestedViewport(t *testing.T) {
	parent, err := parseTransformList("translate(18 8) rotate(17)")
	if err != nil { t.Fatal(err) }
	child, err := parseTransformList("skewX(11)")
	if err != nil { t.Fatal(err) }
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil { t.Fatal(err) }
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)
	defs := `<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="14" height="9" maskContentUnits="userSpaceOnUse">
		<svg x="-2" y="-2" width="18" height="13" viewBox="0 0 18 13" opacity="0.8">
			<rect x="-20" y="-20" width="60" height="60" fill="white"/>
		</svg>
	</mask></defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">` + defs +
		`<g transform="translate(18 8) rotate(17)"><rect width="14" height="9" transform="skewX(11)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">` + defs +
		`<rect width="14" height="9" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	gotNested, err := Render(nested, opts)
	if err != nil { t.Fatalf("Render nested rotated/skewed bounded mask: %v", err) }
	gotFlat, err := Render(flat, opts)
	if err != nil { t.Fatalf("Render composed-matrix bounded mask: %v", err) }
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested rotation/skew with nested SVG mask viewport differs from equivalent composed matrix")
	}
}

// --- Consolidated from mask_region_user_space_fractional_edge_coverage_render_test.go ---
func TestSVGUserSpaceMaskRegionFractionalEdgesUseSubpixelCoverage(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<mask id="fractional-region" maskUnits="userSpaceOnUse"
				x="2.25" y="2" width="4.5" height="4"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="red"
			mask="url(#fractional-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(fractional userSpaceOnUse mask region): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	for _, point := range [][2]int{{4, 4}} {
		if got := alphaAt(point[0], point[1]); got != 255 {
			t.Errorf("fully covered mask-region pixel at %v alpha=%d, want 255", point, got)
		}
	}
	for _, x := range []int{2, 6} {
		got := alphaAt(x, 4)
		if got < 175 || got > 205 {
			t.Errorf("fractional horizontal boundary pixel x=%d alpha=%d, want approximately 191 (3/4 coverage)", x, got)
		}
	}
	for _, point := range [][2]int{{1, 4}, {7, 4}, {4, 1}, {4, 6}} {
		if got := alphaAt(point[0], point[1]); got != 0 {
			t.Errorf("outside fractional mask region at %v alpha=%d, want 0", point, got)
		}
	}
}

// --- Consolidated from mask_region_user_space_noncommuting_transform_equivalence_test.go ---
func TestSVGMaskRegionNonCommutingNestedTransformsMatchComposedMatrix(t *testing.T) {
	parent, err := parseTransformList("translate(4 2) rotate(30)")
	if err != nil { t.Fatal(err) }
	child, err := parseTransformList("skewX(20)")
	if err != nil { t.Fatal(err) }
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil { t.Fatal(err) }
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)
	defs := `<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="10" height="7" maskContentUnits="userSpaceOnUse"><rect x="-30" y="-30" width="80" height="80" fill="white"/></mask></defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">` + defs +
		`<g transform="translate(4 2) rotate(30)"><rect x="0" y="0" width="10" height="7" transform="skewX(20)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">` + defs +
		`<rect x="0" y="0" width="10" height="7" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 18
	gotNested, err := Render(nested, opts)
	if err != nil { t.Fatalf("Render nested non-commuting transforms: %v", err) }
	gotFlat, err := Render(flat, opts)
	if err != nil { t.Fatalf("Render equivalent composed matrix: %v", err) }
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested translate/rotate + skew transforms differ from equivalent composed matrix")
	}
}

// --- Consolidated from mask_region_user_space_skew_inverse_stability_test.go ---
func TestSVGUserSpaceMaskRegionSkewKeepsQuadrilateralCoverage(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs>
			<mask id="skewed-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4"
				maskContentUnits="userSpaceOnUse">
				<rect x="-40" y="-40" width="100" height="100" fill="white"/>
			</mask>
		</defs>
		<rect x="-20" y="-20" width="60" height="60" fill="teal"
			transform="skewX(30)" mask="url(#skewed-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(skewed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(4, 1); got != 255 {
		t.Errorf("pixel inside skewed region alpha=%d, want 255", got)
	}
	if got := alphaAt(0, 3); got != 0 {
		t.Errorf("pixel in skewed region AABB but outside quadrilateral alpha=%d, want 0", got)
	}
}

func TestAffineInverseHandlesAnisotropicAndNearlySingularMatrices(t *testing.T) {
	cases := []struct {
		name string
		m matrix
		x, y float64
	}{
		{name: "highly anisotropic", m: matrix{a: 1e150, d: 1e-150, e: 3, f: -2}, x: 0.25, y: 0.75},
		{name: "nearly singular", m: matrix{a: 1, b: 1, c: 1, d: 1 + 1e-12, e: -4, f: 7}, x: 0.3, y: 0.6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, ok := newAffineInverse(tc.m)
			if !ok {
				t.Fatal("newAffineInverse rejected finite invertible matrix")
			}
			px, py := tc.m.point(tc.x, tc.y)
			gotX, gotY, ok := inv.point(tc.m, px, py)
			if !ok || math.Abs(gotX-tc.x) > 1e-6 || math.Abs(gotY-tc.y) > 1e-6 {
				t.Fatalf("inverse round trip=(%g,%g), valid=%v; want (%g,%g)", gotX, gotY, ok, tc.x, tc.y)
			}
		})
	}
}
