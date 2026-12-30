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

// Consolidated from mask_region_user_space_benchmark_test.go
func BenchmarkSVGSmallUserSpaceMaskOnLargeCanvas(b *testing.B) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512">
		<defs>
			<mask id="small" maskUnits="userSpaceOnUse"
				x="240" y="240" width="16" height="16"
				maskContentUnits="userSpaceOnUse">
				<rect x="-1000" y="-1000" width="2000" height="2000" fill="white"/>
			</mask>
		</defs>
		<rect width="512" height="512" fill="black" mask="url(#small)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 512, 512
	b.ReportAllocs()
	b.SetBytes(512 * 512 * 4)
	for i := 0; i < b.N; i++ {
		if _, err := Render(source, opts); err != nil {
			b.Fatal(err)
		}
	}
}

// Consolidated from mask_region_user_space_rotation_quadrilateral_render_test.go
func TestSVGUserSpaceMaskRegionRotationDoesNotExpandToAxisAlignedBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs>
			<mask id="rotated-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="-10" y="-10" width="20" height="20" fill="green"
			transform="rotate(45)" mask="url(#rotated-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(1, 5); got != 255 {
		t.Errorf("pixel inside rotated mask quadrilateral alpha=%d, want 255", got)
	}
	if got := alphaAt(5, 1); got != 0 {
		t.Errorf("pixel in AABB but outside rotated mask quadrilateral alpha=%d, want 0", got)
	}
}

// Consolidated from mask_region_user_space_rotated_non_square_render_test.go
func TestSVGUserSpaceMaskRegionRotatedNonSquareBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs>
			<mask id="rotated-nonsquare" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3"
				maskContentUnits="userSpaceOnUse">
				<rect x="-40" y="-40" width="100" height="100" fill="white"/>
			</mask>
		</defs>
		<rect x="-20" y="-20" width="56" height="56" fill="orange"
			transform="rotate(30 8 8)" mask="url(#rotated-nonsquare)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(rotated non-square userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(7, 1); got != 255 {
		t.Errorf("pixel inside rotated non-square region alpha=%d, want 255", got)
	}
	if got := alphaAt(4, 1); got != 0 {
		t.Errorf("pixel in rotated region AABB but outside quadrilateral alpha=%d, want 0", got)
	}
}

// Consolidated from mask_region_user_space_percentage_viewport_test.go
func TestSVGUserSpaceMaskPercentageRegionUsesViewportAxes(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs>
			<mask id="viewport-region" maskUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%"
				maskContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="40" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="4" y="2" width="32" height="16" fill="green" mask="url(#viewport-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(percentage mask region): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(20, 10); got != 255 {
		t.Errorf("inside 25%%/50%% viewport region alpha=%d, want 255", got)
	}
	for _, point := range [][2]int{{8, 10}, {32, 10}, {20, 4}, {20, 16}} {
		if got := alphaAt(point[0], point[1]); got != 0 {
			t.Errorf("outside viewport-relative mask region at %v alpha=%d, want 0", point, got)
		}
	}
}

// Consolidated from mask_region_user_space_bounded_surface_render_test.go
func TestSVGUserSpaceMaskRegionUsesBoundedSurfacesWithNonZeroOrigin(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
		<defs>
			<mask id="small-region" maskUnits="userSpaceOnUse"
				x="20" y="15" width="8" height="6"
				maskContentUnits="userSpaceOnUse">
				<rect x="-100" y="-100" width="300" height="300" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="64" height="48" fill="navy"
			mask="url(#small-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 64, 48
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(small non-zero-origin mask region): %v", err)
	}
	for _, point := range [][2]int{{20, 15}, {24, 18}, {27, 20}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 255 {
			t.Errorf("inside region at %v alpha=%d, want 255", point, got)
		}
	}
	for _, point := range [][2]int{{19, 18}, {28, 18}, {24, 14}, {24, 21}, {40, 30}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("outside region at %v alpha=%d, want 0", point, got)
		}
	}
}

// Consolidated from mask_region_user_space_target_translation_render_test.go
func TestSVGUserSpaceMaskRegionTracksTranslatedTargetTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<mask id="translated-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="6" height="16"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="3" width="8" height="8" fill="red"
			transform="translate(8 0)" mask="url(#translated-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(transformed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(11, 6); got != 255 {
		t.Errorf("translated target inside transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(15, 6); got != 0 {
		t.Errorf("translated target beyond transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(5, 6); got != 0 {
		t.Errorf("untransformed source location alpha=%d, want 0", got)
	}
}

// Consolidated from mask_region_user_space_nonuniform_scale_render_test.go
func TestSVGUserSpaceMaskRegionTracksNonUniformlyScaledTarget(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14">
		<defs>
			<mask id="scaled-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="12"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="4" height="8" fill="blue"
			transform="translate(4 1) scale(2 1)" mask="url(#scaled-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 14
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(non-uniformly scaled userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(9, 6); got != 255 {
		t.Errorf("scaled target inside transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(12, 6); got != 0 {
		t.Errorf("scaled target beyond transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(3, 6); got != 0 {
		t.Errorf("pre-transform source position alpha=%d, want 0", got)
	}
}

// Consolidated from mask_region_user_space_nested_transform_render_test.go
func TestSVGUserSpaceMaskRegionComposesNestedTargetTransforms(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">
		<defs>
			<mask id="nested-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="8"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<g transform="translate(5 1)">
			<rect x="1" y="1" width="6" height="6" fill="purple"
				transform="translate(2 0)" mask="url(#nested-region)"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(nested transformed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(9, 4); got != 255 {
		t.Errorf("pixel inside nested transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(12, 4); got != 0 {
		t.Errorf("pixel beyond nested transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(4, 4); got != 0 {
		t.Errorf("pixel at untransformed source position alpha=%d, want 0", got)
	}
}

// Consolidated mask region and mask support regression coverage.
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
				<rect x="19" y="14" width="2" height="1"/>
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
					<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="19" y="14" width="2" height="1"/></clipPath>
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
			<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="18" y="14" width="3" height="1"/></clipPath>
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
		// Keep translation at zero: adding a 1e-150 Y contribution to -2
		// rounds it away before the inverse ever receives the point.
		{name: "highly anisotropic", m: matrix{a: 1e150, d: 1e-150}, x: 0.25, y: 0.75},
		// This remains ill-conditioned, but its forward-coordinate separation
		// is large enough for a meaningful double-precision round trip.
		{name: "nearly singular", m: matrix{a: 1, b: 1, c: 1, d: 1 + 1e-8}, x: 0.3, y: 0.6},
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

func TestMaskReferenceRenders(t *testing.T) {
	cases := []struct {
		name      string
		attribute string
	}{
		{"presentation attribute", `mask="url(#m)"`},
		{"inline style", `style="mask: url(#m)"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" ` + tc.attribute + `/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			_, err := Render(src, opts)
			if err != nil { t.Fatalf("Render returned unexpected mask error: %v", err) }
		})
	}
}

func TestMaskNoneAndInitialValuesPreservePainting(t *testing.T) {
	values := []string{"none", "initial", "unset"}
	for _, value := range values {
		for _, syntax := range []string{"attribute", "style"} {
			t.Run(syntax+"/"+value, func(t *testing.T) {
				mask := `mask="` + value + `"`
				if syntax == "style" {
					mask = `style="mask: ` + value + `"`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red" ` + mask + `/></svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 8, 8
				img, err := Render(src, opts)
				if err != nil {
					t.Fatalf("Render returned error for mask=%s (%s): %v", value, syntax, err)
				}
				r, g, b, a := img.At(4, 4).RGBA()
				if r == 0 || g != 0 || b != 0 || a == 0 {
					t.Fatalf("center pixel = (%d, %d, %d, %d), want opaque red", r, g, b, a)
				}
			})
		}
	}
}

func TestMaskImportantDeclarationUsesCSSPriority(t *testing.T) {
	cases := []struct {
		name        string
		style       string
		wantVisible bool
	}{
		{"important URL", "mask: url(#m) !important", false},
		{"important none overrides URL", "mask: none !important; mask: url(#m)", true},
		{"important URL overrides none", "mask: none; mask: url(#m) !important", false},
		{"later important none wins", "mask: url(#m) !important; mask: none !important", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" style="` + tc.style + `"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render returned unexpected error: %v", err) }
			got := img.RGBAAt(4, 4)
			if visible := got.A > 0; visible != tc.wantVisible {
				t.Fatalf("center alpha = %d, visible=%v; want visible=%v", got.A, visible, tc.wantVisible)
			}
		})
	}
}

func TestCSSImportantPriorityIsSharedAcrossProperties(t *testing.T) {
	cases := []struct {
		name  string
		style string
		want  string
	}{
		{"mask important none", "mask: none !important; mask: url(#m)", ""},
		{"mask important URL", "mask: none; mask: url(#m) !important", "mask"},
		{"visibility important hidden", "visibility: hidden !important; visibility: visible", "hidden"},
		{"clip path important none", "clip-path: none !important; clip-path: url(#missing)", ""},
		{"spaced important", "mask: none ! important; mask: url(#m)", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{attrs: map[string]string{"mask": "none", "style": tc.style}}
			if tc.want == "mask" {
				n.attrs["mask"] = "none"
				if got := nodeProperty(n, "mask"); got != "url(#m)" {
					t.Fatalf("nodeProperty(mask) = %q, want url(#m)", got)
				}
				return
			}
			if tc.name == "visibility important hidden" {
				got := styleFor(n, svgStyle{visibility: "visible"}).visibility
				if got != tc.want { t.Fatalf("visibility = %q, want %q", got, tc.want) }
				return
			}
			if tc.name == "clip path important none" {
				got, ok := styleProperty(n, "clip-path")
				if !ok || got != "none" { t.Fatalf("clip-path = %q, %v; want none, true", got, ok) }
				return
			}
			if got := nodeProperty(n, "mask"); got != tc.want {
				t.Fatalf("nodeProperty(mask) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCSSImportantBeatsLaterNormalDeclaration(t *testing.T) {
	decls := cssDeclarations("FiLl: red !important; fill: blue; fill: green !important")
	if got := decls["fill"]; got != "green" {
		t.Fatalf("resolved fill = %q, want green", got)
	}
	decls = cssDeclarations("mask: none ! important; mask: url(#m)")
	if got := decls["mask"]; got != "none" {
		t.Fatalf("resolved mask = %q, want none", got)
	}
}

func TestCSSImportantPreservesPaintInheritanceKeywords(t *testing.T) {
	parent := svgStyle{fill: color.RGBA{R: 255, A: 255}, stroke: color.RGBA{B: 255, A: 255}}
	n := &svgNode{attrs: map[string]string{"style": "fill: inherit !important; fill: blue; stroke: initial !important; stroke: red"}}
	got := styleFor(n, parent)
	if got.fill != parent.fill {
		t.Fatalf("fill = %#v, want inherited parent fill %#v", got.fill, parent.fill)
	}
	if got.stroke != nil {
		t.Fatalf("stroke = %#v, want nil for initial", got.stroke)
	}
}

func TestCSSOpacityInitialAndInheritanceSemantics(t *testing.T) {
	parent := svgStyle{opacity: 0.4, fillOpacity: 0.3, strokeOpacity: 0.6, strokeWidth: 5}
	t.Run("unset opacity resets non-inherited property", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "opacity: unset"}}
		got := styleFor(n, parent)
		if got.opacity != 1 {
			t.Fatalf("opacity = %v, want 1 for unset", got.opacity)
		}
	})
	t.Run("inherit opacity uses parent value", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "opacity: inherit"}}
		got := styleFor(n, parent)
		if got.opacity != parent.opacity {
			t.Fatalf("opacity = %v, want inherited value %v", got.opacity, parent.opacity)
		}
	})
	t.Run("initial resets inherited paint properties", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "fill-opacity: initial; stroke-opacity: initial; stroke-width: initial"}}
		got := styleFor(n, parent)
		if got.fillOpacity != 1 || got.strokeOpacity != 1 || got.strokeWidth != 1 {
			t.Fatalf("initial values = fill-opacity %v, stroke-opacity %v, stroke-width %v; want all 1", got.fillOpacity, got.strokeOpacity, got.strokeWidth)
		}
	})
}

func TestClipGeometryRemovesStrokeRegardlessOfCSSPropertyCase(t *testing.T) {
	n := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"stroke": "red",
			"style": "FiLl: blue; STROKE: red !important; opacity: 0.5",
		},
	}
	got := clipGeometryNode(n)
	if _, ok := got.attrs["stroke"]; ok {
		t.Fatal("clip geometry retained presentation stroke attribute")
	}
	decls := cssDeclarations(got.attrs["style"])
	if _, ok := decls["stroke"]; ok {
		t.Fatalf("clip geometry retained CSS stroke declaration: %q", got.attrs["style"])
	}
	if decls["fill"] != "blue" || decls["opacity"] != "0.5" {
		t.Fatalf("clip geometry lost unrelated declarations: %#v", decls)
	}
}

func TestClipPathClipRuleInheritsIntoGeometry(t *testing.T) {
	// clip-rule is inherited from the clipPath resource into its geometry.
	// Use a CSS declaration here: the presentation-attribute applicability
	// whitelist is element-specific and this isolated node has no graphics
	// element ancestry to establish a valid XML presentation-attribute host.
	clip := &svgNode{
		name: "clipPath", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "clip-rule: evenodd"},
	}
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	clipStyle := styleFor(clip, base)
	child := &svgNode{attrs: map[string]string{}}
	childStyle := styleFor(child, clipStyle)
	if childStyle.clipRule != "evenodd" {
		t.Fatalf("clip geometry clip-rule = %q, want inherited evenodd", childStyle.clipRule)
	}
}

func TestClipRuleDoesNotOverrideOrdinaryFillRule(t *testing.T) {
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
		fillRule: "nonzero",
	}
	n := &svgNode{attrs: map[string]string{"clip-rule": "evenodd"}}
	got := styleFor(n, base)
	if got.fillRule != "nonzero" {
		t.Fatalf("clip-rule changed ordinary fill-rule to %q", got.fillRule)
	}
	if got.clipRule != "evenodd" {
		t.Fatalf("clip-rule = %q, want evenodd", got.clipRule)
	}
}

func TestClipRuleOverridesAtNestedGeometryNodes(t *testing.T) {
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
		fillRule: "nonzero", clipGeometry: true,
	}
	clip := &svgNode{attrs: map[string]string{"clip-rule": "evenodd"}}
	clipStyle := styleFor(clip, base)
	group := &svgNode{attrs: map[string]string{}}
	groupStyle := styleFor(group, clipStyle)
	child := &svgNode{attrs: map[string]string{"style": "clip-rule: nonzero"}}
	childStyle := styleFor(child, groupStyle)
	if childStyle.fillRule != "nonzero" {
		t.Fatalf("nested geometry fill-rule = %q, want child clip-rule nonzero", childStyle.fillRule)
	}
	if childStyle.clipRule != "nonzero" {
		t.Fatalf("nested geometry clip-rule = %q, want nonzero", childStyle.clipRule)
	}
}

func TestNodeGeometryBoundsUseTransformOrder(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "1", "y": "2", "width": "2", "height": "3",
			"transform": "scale(2)",
		},
	}
	use := &svgNode{
		name: "use",
		attrs: map[string]string{"href": "#target", "x": "5", "y": "7"},
	}
	bounds, err := nodeGeometryBounds(use, map[string]*svgNode{"target": target}, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if !bounds.valid || bounds.minX != 7 || bounds.maxX != 11 || bounds.minY != 11 || bounds.maxY != 17 {
		t.Fatalf("use bounds = %+v, want x=[7,11] y=[11,17]", bounds)
	}
}

func TestNodeGeometryBoundsIgnoresDisplayNoneDescendants(t *testing.T) {
	group := &svgNode{
		name: "g",
		children: []*svgNode{
			{
				name: "rect",
				attrs: map[string]string{
					"x": "100", "y": "100", "width": "500", "height": "500",
					"style": "display: none",
				},
			},
			{
				name: "rect",
				attrs: map[string]string{
					"x": "2", "y": "3", "width": "4", "height": "5",
				},
			},
		},
	}
	bounds, err := nodeGeometryBounds(group, nil, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if !bounds.valid || bounds.minX != 2 || bounds.maxX != 6 || bounds.minY != 3 || bounds.maxY != 8 {
		t.Fatalf("group bounds = %+v, want x=[2,6] y=[3,8]", bounds)
	}
}

func TestNodeGeometryBoundsDisplayNoneGroupIsEmpty(t *testing.T) {
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"display": "none"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "20", "height": "30"},
		}},
	}
	bounds, err := nodeGeometryBounds(group, nil, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if bounds.valid {
		t.Fatalf("display:none group contributed geometry bounds: %+v", bounds)
	}
}

func TestAlphaMaskAppliesSourceAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	// image.RGBA stores premultiplied color channels, so half-alpha red
	// has R approximately equal to A rather than an opaque red channel.
	if got.R < 120 || got.R > 136 || got.G != 0 || got.B != 0 ||
		got.A < 120 || got.A > 136 {
		t.Fatalf("alpha mask pixel = %#v, want premultiplied red with about 50%% alpha", got)
	}
}

func TestLuminanceMaskUsesMaskColorBrightness(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m">
			<rect width="4" height="8" fill="white"/>
			<rect x="4" width="4" height="8" fill="black"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("white luminance mask should reveal source: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("black luminance mask should hide source: %#v", got)
	}
}

func TestObjectBoundingBoxMaskContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskContentUnits="objectBoundingBox" mask-type="alpha">
			<rect width="0.5" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="blue" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("objectBoundingBox mask should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("objectBoundingBox mask should hide second half: %#v", got)
	}
}

func TestMaskCombinesWithClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white"/></mask>
			<clipPath id="c"><rect width="4" height="8"/></clipPath>
		</defs>
		<rect width="8" height="8" fill="red" mask="url(#m)" clip-path="url(#c)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("combined mask and clip should reveal clipped source: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("clip path should still hide second half: %#v", got)
	}
}

func TestMaskReferenceCycleTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m"><rect width="8" height="8" fill="white" mask="url(#m)"/></mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("cyclic mask reference should terminate safely: %v", err) }
	if got := img.RGBAAt(4, 4); got.A != 0 {
		t.Fatalf("cyclic mask content should be transparent: %#v", got)
	}
}

func TestUserSpaceMaskRegionClipsRenderedMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="4" height="8" mask-type="alpha">
			<rect width="8" height="8" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="green" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.G < 100 || got.A < 240 {
		t.Fatalf("user-space mask region should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("user-space mask region should clip second half: %#v", got)
	}
}

func TestObjectBoundingBoxMaskRegionClipsRenderedMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="objectBoundingBox" maskContentUnits="objectBoundingBox" x="0" y="0" width="0.5" height="1" mask-type="alpha">
			<rect width="1" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("objectBoundingBox mask region should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("objectBoundingBox mask region should clip second half: %#v", got)
	}
}

func TestLuminanceMaskUsesLinearRGB(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m"><rect width="8" height="8" fill="#808080"/></mask></defs>
		<rect width="8" height="8" fill="blue" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.A < 50 || got.A > 60 {
		t.Fatalf("50%% gray linear luminance alpha = %d, want approximately 55", got.A)
	}
}

func TestMaskComposesWithGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask></defs>
		<g opacity="0.5" mask="url(#m)"><rect width="8" height="8" fill="red"/></g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	// RGBAAt exposes premultiplied channels; compare the unpremultiplied
	// color while keeping the independently meaningful alpha assertion.
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.R < 240 || got.A < 55 || got.A > 72 {
		t.Fatalf("mask and group opacity pixel = %#v, want red with about 25%% alpha", got)
	}
}

func TestNestedMasksComposeWithoutRecursion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="inner" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask>
			<mask id="outer" mask-type="alpha"><rect width="8" height="8" fill="white" mask="url(#inner)"/></mask>
		</defs>
		<rect width="8" height="8" fill="blue" mask="url(#outer)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	// RGBAAt returns premultiplied color channels: a fully blue pixel
	// with 50% alpha has B approximately 128, not 255.
	if got.B < 120 || got.B > 136 || got.A < 120 || got.A > 136 {
		t.Fatalf("nested mask pixel = %#v, want approximately 50%% blue with 50%% alpha", got)
	}
}

func TestMaskRegionClampsExtremeCoordinatesBeforeRasterBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="objectBoundingBox" maskContentUnits="objectBoundingBox" x="-1e300" y="-1e300" width="2e300" height="2e300" mask-type="alpha">
			<rect width="1" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("extreme but intersecting mask region should remain bounded and visible: %#v", got)
	}
}

// Consolidated related test coverage.
func renderMaskOpacityFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 36, Height: 12})
	if err != nil {
		t.Fatalf("Render mask-opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func alphaAt(pix []byte, x, y int) byte {
	return pix[(y*36+x)*4+3]
}

func TestSVGMaskLuminanceMultipliesLinearLightByMaskAlpha(t *testing.T) {
	pix := renderMaskOpacityFixture(t, `
		<defs>
			<mask id="alpha" mask-type="alpha"><rect width="1" height="1" fill="white" opacity=".5"/></mask>
			<mask id="black" mask-type="luminance"><rect width="1" height="1" fill="black" opacity=".5"/></mask>
			<mask id="gray" mask-type="luminance"><rect width="1" height="1" fill="#808080" opacity=".5"/></mask>
		</defs>
		<rect x="1" y="1" width="10" height="10" fill="red" mask="url(#alpha)"/>
		<rect x="13" y="1" width="10" height="10" fill="red" mask="url(#black)"/>
		<rect x="25" y="1" width="10" height="10" fill="red" mask="url(#gray)"/>
	`)
	if a := alphaAt(pix, 5, 5); a < 126 || a > 129 {
		t.Fatalf("alpha mask retained alpha = %d, want about 128 regardless of white luminance", a)
	}
	if a := alphaAt(pix, 17, 5); a != 0 {
		t.Fatalf("black luminance mask alpha = %d, want 0", a)
	}
	// #808080 is approximately 0.216 linear-light luminance. With mask
	// element opacity .5, the effective mask coverage is about 0.108.
	if a := alphaAt(pix, 29, 5); a < 26 || a > 29 {
		t.Fatalf("half-alpha gray luminance mask alpha = %d, want about 27", a)
	}
}

func TestSVGGroupOpacityComposesOnceBeforeAlphaMaskCoverage(t *testing.T) {
	pix := renderMaskOpacityFixture(t, `
		<defs>
			<mask id="half" mask-type="alpha">
				<rect width="1" height="1" fill="white" opacity=".5"/>
			</mask>
		</defs>
		<g opacity=".5" mask="url(#half)">
			<rect x="1" y="1" width="20" height="10" fill="red"/>
			<rect x="10" y="1" width="20" height="10" fill="blue"/>
		</g>
	`)
	// The overlapping children first form an opaque group pixel. Group
	// opacity .5 and mask coverage .5 are each applied once: 25% alpha.
	if a := alphaAt(pix, 15, 5); a < 62 || a > 65 {
		t.Fatalf("overlap alpha = %d, want about 64 after group opacity and mask", a)
	}
	if a := alphaAt(pix, 5, 5); a < 62 || a > 65 {
		t.Fatalf("single-child alpha = %d, want about 64 after group opacity and mask", a)
	}
	if a := alphaAt(pix, 34, 5); a != 0 {
		t.Fatalf("outside group alpha = %d, want 0", a)
	}
}

func TestSVGMaskTypePresentationAttributeAndInlineStyleCascade(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="12">
		<defs>
			<mask id="attribute-luminance" mask-type="luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="attribute-alpha" mask-type="alpha" style="mask-type: luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="inline-alpha" mask-type="luminance" style="mask-type: alpha">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="inline-luminance" mask-type="alpha" style="mask-type: luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
		</defs>
		<rect x="1" y="1" width="6" height="8" fill="red" mask="url(#attribute-luminance)"/>
		<rect x="8" y="1" width="6" height="8" fill="red" mask="url(#attribute-alpha)"/>
		<rect x="15" y="1" width="6" height="8" fill="red" mask="url(#inline-alpha)"/>
		<rect x="22" y="1" width="6" height="8" fill="red" mask="url(#inline-luminance)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 12
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(mask-type cascade): %v", err)
	}
	alphaAt := func(x, y int) uint8 {
		return img.RGBAAt(x, y).A
	}
	if got := alphaAt(3, 4); got != 0 {
		t.Errorf("presentation attribute luminance mask alpha = %d, want 0 for opaque black", got)
	}
	if got := alphaAt(10, 4); got != 0 {
		t.Errorf("inline luminance style must override alpha presentation attribute: alpha = %d, want 0", got)
	}
	if got := alphaAt(17, 4); got != 255 {
		t.Errorf("inline alpha style must override luminance presentation attribute: alpha = %d, want 255", got)
	}
	if got := alphaAt(24, 4); got != 0 {
		t.Errorf("inline luminance style must override alpha presentation attribute: alpha = %d, want 0", got)
	}
}

func TestUserSpaceMaskPercentagesUseCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="50%" y="25%" width="20" height="20">
				<rect x="45" y="15" width="20" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="45" y="15" width="20" height="20" fill="red" mask="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	red := color.RGBA{R: 255, A: 255}
	// 50% and 25% resolve against the 100x80 viewport, producing
	// a mask region at (50,20) with size 20x20.
	if got := img.RGBAAt(55, 25); got != red {
		t.Fatalf("pixel inside viewport-relative mask region = %#v, want %#v", got, red)
	}
	if got := img.RGBAAt(47, 17); got != (color.RGBA{}) {
		t.Fatalf("pixel outside viewport-relative mask region = %#v, want transparent", got)
	}
}

func TestUserSpaceMaskDefaultRegionUsesCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse">
				<rect x="10" y="10" width="20" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="10" y="10" width="20" height="20" fill="red" mask="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	red := color.RGBA{R: 255, A: 255}
	// The default user-space region is (-10%,-10%) with size
	// (120%,120%) of the current 100x80 viewport, so it contains
	// the entire target even though the target itself is only 20x20.
	if got := img.RGBAAt(25, 25); got != red {
		t.Fatalf("pixel inside default viewport-relative mask region = %#v, want %#v", got, red)
	}
}

func TestUserSpaceMaskPercentagesUseNestedViewBoxExtent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="50" viewBox="0 0 60 50">
		<svg x="10" y="10" width="40" height="40" viewBox="10 20 40 40">
			<defs>
				<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
					x="50%" y="50%" width="20" height="20">
					<rect x="10" y="20" width="20" height="20" fill="white"/>
				</mask>
			</defs>
			<rect x="10" y="20" width="20" height="20" fill="red" mask="url(#m)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 60, Height: 50})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	red := color.RGBA{R: 255, A: 255}
	// The nested viewBox is 40x40, so the mask region begins at
	// user-space (20,20), not at 50% of the 20x20 target bounds.
	if got := img.RGBAAt(25, 15); got != red {
		t.Fatalf("pixel inside nested viewport-relative mask region = %#v, want %#v", got, red)
	}
	if got := img.RGBAAt(15, 15); got != (color.RGBA{}) {
		t.Fatalf("pixel outside nested viewport-relative mask region = %#v, want transparent", got)
	}
}


// L561: Mask url() references use the same percent-decoded local fragment
// grammar as ClipPath and Marker references.
func TestMaskPercentEncodedFragmentReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<mask id="maské" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="white"/>
			</mask>
		</defs>
		<rect width="8" height="4" fill="red" mask="url(#mask%C3%A9)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("inside percent-encoded Mask = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("outside percent-encoded Mask region = %#v, want transparent", got)
	}
}


// L600: exercise one reference chain across Masking, <use>, and Filter
// Effects. The mask content is instantiated from a reusable subtree whose
// filter samples a separate same-document feImage target.
func TestMaskUseFilterFeImageReferenceComposition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<rect id="image-source" width="12" height="8" fill="white"/>
			<filter id="image-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<feImage href="#image-source" x="0" y="0" width="12" height="8"/>
			</filter>
			<g id="mask-shape">
				<rect width="12" height="8" fill="white" filter="url(#image-filter)"/>
			</g>
			<mask id="composed-mask" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<use href="#mask-shape"/>
			</mask>
			<clipPath id="left-half">
				<rect width="6" height="8"/>
			</clipPath>
		</defs>
		<rect width="12" height="8" fill="red" mask="url(#composed-mask)" clip-path="url(#left-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() mask/use/filter/feImage composition: %v", err)
	}
	if got := img.RGBAAt(3, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("mask/use/filter/feImage chain should reveal clipped source: %#v", got)
	}
	if got := img.RGBAAt(9, 4); got.A != 0 {
		t.Fatalf("outer clipPath should hide the right half after mask composition: %#v", got)
	}
}

// L600: a mask -> use -> mask cycle crosses two reference mechanisms and
// must fail closed without leaving a partially painted source behind.
func TestMaskUseCrossReferenceCycleTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="mask-content">
				<rect width="8" height="8" fill="white" mask="url(#recursive-mask)"/>
			</g>
			<mask id="recursive-mask" mask-type="alpha">
				<use href="#mask-content"/>
			</mask>
		</defs>
		<rect width="8" height="8" fill="blue" mask="url(#recursive-mask)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() mixed mask/use cycle should terminate safely: %v", err)
	}
	if got := img.RGBAAt(4, 4); got.A != 0 {
		t.Fatalf("mixed mask/use cycle should fail closed to transparent: %#v", got)
	}
}


// buildNestedMaskReferenceChainSVG creates a same-document mask chain whose
// active mask-stack depth is exactly maskCount at the deepest invocation.
func buildNestedMaskReferenceChainSVG(maskCount int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1" viewBox="0 0 1 1"><defs>`)
	for i := 0; i < maskCount; i++ {
		if i+1 == maskCount {
			fmt.Fprintf(&source, `<mask id="mask-%d" mask-type="alpha"><rect width="1" height="1" fill="white"/></mask>`, i)
			continue
		}
		fmt.Fprintf(&source, `<mask id="mask-%d" mask-type="alpha"><rect width="1" height="1" fill="white" mask="url(#mask-%d)"/></mask>`, i, i+1)
	}
	source.WriteString(`</defs><rect width="1" height="1" fill="red" mask="url(#mask-0)"/></svg>`)
	return []byte(source.String())
}

func TestNestedMaskReferenceDepthAcceptsOneBelowLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	img, err := Render(buildNestedMaskReferenceChainSVG(maxSVGReferenceDepth-1), opts)
	if err != nil {
		t.Fatalf("Render() one below mask reference-depth limit returned error: %v", err)
	}
	if got := img.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("one-below-limit nested mask output = %#v, want opaque red", got)
	}
}

func TestNestedMaskReferenceDepthAcceptsExactLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	img, err := Render(buildNestedMaskReferenceChainSVG(maxSVGReferenceDepth), opts)
	if err != nil {
		t.Fatalf("Render() at mask reference-depth limit returned error: %v", err)
	}
	if got := img.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("exact-limit nested mask output = %#v, want opaque red", got)
	}
}

func TestNestedMaskReferenceDepthRejectsOneOverLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	if _, err := Render(buildNestedMaskReferenceChainSVG(maxSVGReferenceDepth+1), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() one over mask reference-depth limit error = %v, want ErrDocumentTooComplex", err)
	}
}


// buildMixedMaskUseFilterReferenceDepthSVG builds a deliberately mixed
// reference chain. The host ClipPath is deferred while its Mask is composed,
// so it is not simultaneously active with the Marker subtree. At the deepest
// feImage entry the live scopes include the Marker-child ClipPath, maskCount
// Mask references (including the optional Marker-child Mask), useCount <use>
// instances plus the Marker reference, one Filter, and the feImage edge.
func buildMixedMaskUseFilterReferenceDepthSVG(maskCount, useCount int, extraMarkerMask bool) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1" viewBox="0 0 1 1"><defs>`)
	source.WriteString(`<rect id="mixed-filter-source" width="1" height="1" fill="white"/>`)
	source.WriteString(`<filter id="mixed-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="1" height="1"><feImage href="#mixed-filter-source" x="0" y="0" width="1" height="1"/></filter>`)
	markerMask := ""
	if extraMarkerMask {
		source.WriteString(`<mask id="mixed-extra-marker-mask" mask-type="alpha"><rect width="1" height="1" fill="white"/></mask>`)
		markerMask = ` mask="url(#mixed-extra-marker-mask)"`
	}
	fmt.Fprintf(&source, `<marker id="mixed-marker" markerUnits="userSpaceOnUse" markerWidth="1" markerHeight="1" refX="0" refY="0" orient="0"><rect width="1" height="1" fill="white" clip-path="url(#mixed-inner-clip)" filter="url(#mixed-filter)"%s/></marker>`, markerMask)
	source.WriteString(`<clipPath id="mixed-outer-clip"><rect width="1" height="1"/></clipPath>`)
	source.WriteString(`<clipPath id="mixed-inner-clip"><rect width="1" height="1"/></clipPath>`)
	for i := 0; i < maskCount; i++ {
		if i < useCount {
			fmt.Fprintf(&source, `<mask id="mixed-mask-%d" mask-type="alpha"><use href="#mixed-use-%d"/></mask>`, i, i)
			continue
		}
		source.WriteString(`<mask id="mixed-mask-` + fmt.Sprint(i) + `" mask-type="alpha"><path d="M0 0 L1 1" fill="none" stroke="white" marker-end="url(#mixed-marker)"/></mask>`)
	}
	for i := 0; i < useCount; i++ {
		if i+1 < maskCount {
			fmt.Fprintf(&source, `<g id="mixed-use-%d"><rect width="1" height="1" fill="white" mask="url(#mixed-mask-%d)"/></g>`, i, i+1)
		} else {
			fmt.Fprintf(&source, `<g id="mixed-use-%d"><path d="M0 0 L1 1" fill="none" stroke="white" marker-end="url(#mixed-marker)"/></g>`, i)
		}
	}
	source.WriteString(`</defs><rect width="1" height="1" fill="red" mask="url(#mixed-mask-0)" clip-path="url(#mixed-outer-clip)"/></svg>`)
	return []byte(source.String())
}

// L601/L630: exercise the shared reference budget across ClipPath, Mask,
// <use>, Marker, Filter, and feImage. Count only scopes that are simultaneously
// active in the render traversal; the host ClipPath is deferred by its Mask,
// while the Marker-child ClipPath remains active during the feImage path.
func TestMixedMaskClipUseFilterReferenceDepthBoundary(t *testing.T) {
	t.Setenv("GO_SVG_REFERENCE_DEPTH_TRACE", "1")
	tests := []struct {
		name      string
		maskCount int
		useCount  int
		wantDepth int
		extraMarkerMask bool
		wantErr   bool
	}{
		{name: "one below", maskCount: 125, useCount: 124, extraMarkerMask: true, wantDepth: maxSVGReferenceDepth - 1},
		{name: "exact limit", maskCount: 126, useCount: 125, wantDepth: maxSVGReferenceDepth},
		{name: "one over", maskCount: 126, useCount: 126, extraMarkerMask: true, wantDepth: maxSVGReferenceDepth + 1, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := DefaultOptions()
			opts.Width, opts.Height = 1, 1
			img, err := Render(buildMixedMaskUseFilterReferenceDepthSVG(tc.maskCount, tc.useCount, tc.extraMarkerMask), opts)
			if tc.wantErr {
				if !errors.Is(err, ErrDocumentTooComplex) {
					t.Fatalf("Render() at mixed reference depth %d error = %v, want ErrDocumentTooComplex", tc.wantDepth, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Render() at mixed reference depth %d returned error: %v", tc.wantDepth, err)
			}
			if got := img.RGBAAt(0, 0); got.R == 0 || got.A == 0 || got.G != 0 || got.B != 0 {
				t.Fatalf("mixed reference depth %d output = %#v, want visible red (Marker edge is antialiased and stored premultiplied)", tc.wantDepth, got)
			}
		})
	}
}


// L601/L630: after a mixed reference-depth failure, the same render budget and
// parsed document must be reusable once the over-depth edge is repaired.
func TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry(t *testing.T) {
	t.Setenv("GO_SVG_REFERENCE_DEPTH_TRACE", "1")
	source := buildMixedMaskUseFilterReferenceDepthSVG(126, 126, true)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() mixed reference fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	sentinel := color.RGBA{B: 73, A: 255}
	dst.SetRGBA(0, 0, sentinel)

	if _, _, err := renderTreeWithBudget(root, dst, budget); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("first renderTreeWithBudget() error = %v, want ErrDocumentTooComplex", err)
	}
	if got := dst.RGBAAt(0, 0); got != sentinel {
		t.Fatalf("failed mixed reference render changed destination pixel: got %#v, want %#v", got, sentinel)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 || budget.usedPixels != 0 || budget.background != nil || budget.activeReferenceScopes != 0 {
		t.Fatalf("mixed reference failure leaked render state: masks=%v filters=%v pixels=%d background=%p",
			budget.maskStack, budget.filterStack, budget.usedPixels, budget.background)
	}

	var findNode func(*svgNode) *svgNode
	findNode = func(node *svgNode) *svgNode {
		if node == nil {
			return nil
		}
		if node.attrs["id"] == "mixed-use-124" {
			return node
		}
		for _, child := range node.children {
			if found := findNode(child); found != nil {
				return found
			}
		}
		return nil
	}
	lastUse := findNode(root)
	if lastUse == nil || len(lastUse.children) != 1 {
		t.Fatal("mixed reference fixture is missing the final <use> target")
	}
	// Remove the final nested Mask edge. The fixture now has 257 simultaneous
	// scopes before repair; removing this edge brings it back to the 256 limit.
	lastUse.children[0].attrs["mask"] = "none"

	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("retry with the same document and render budget failed: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("same-budget retry output = %#v, want opaque red", got)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 || budget.usedPixels != 0 || budget.background != nil || budget.activeReferenceScopes != 0 {
		t.Fatalf("successful retry left render state behind: masks=%v filters=%v pixels=%d background=%p",
			budget.maskStack, budget.filterStack, budget.usedPixels, budget.background)
	}
}


func TestMaskObjectBoundingBoxUsesDirectNestedSVGViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<mask id="left-half" maskUnits="objectBoundingBox" maskContentUnits="objectBoundingBox"
				x="0" y="0" width="1" height="1">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
		</defs>
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10"
			preserveAspectRatio="none" mask="url(#left-half)">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{12, 8}, {18, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested SVG objectBoundingBox mask interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{22, 8}, {28, 12}, {8, 8}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG objectBoundingBox mask exterior %v = %#v, want transparent", point, got)
		}
	}
}


// L672: a descendant failure after a Mask has acquired its isolated surfaces
// must release the Mask reference and pixel reservations, allowing retry.
func TestMaskDescendantFailureReleasesScopeAndAllowsRetry(t *testing.T) {
	t.Setenv("GO_SVG_MASK_RETRY_TRACE", "1")
	bounds := image.Rect(0, 0, 4, 4)
	dst := image.NewRGBA(bounds)
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "4", "height": "4", "maskContentUnits": "userSpaceOnUse",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "4", "fill": "white",
				"transform": "translate(NaN 0)",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "4", "height": "4", "fill": "red", "mask": "url(#retry-mask)",
	}}
	ids := map[string]*svgNode{"retry-mask": mask}
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	useStack["caller-scope"] = true
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		maskStack: make(map[string]bool), filterStack: make(map[string]bool),
	}

	initialStyle := inheritedSVGStyleForNode(nil)
	err := renderNode(dst, target, initialStyle, identity(), nil, nil, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("renderNode() with invalid Mask descendant transform = %v, want ErrUnsupportedTransform", err)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-scope"] || len(clipStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed Mask render leaked state: mask=%v filter=%v use=%v clip=%v pixels=%d",
			budget.maskStack, budget.filterStack, useStack, clipStack, budget.usedPixels)
	}

	delete(mask.children[0].attrs, "transform")
	if err := renderNode(dst, target, initialStyle, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("renderNode() retry with the same document and budget: %v", err)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-scope"] || len(clipStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("successful Mask retry leaked state: mask=%v filter=%v use=%v clip=%v pixels=%d",
			budget.maskStack, budget.filterStack, useStack, clipStack, budget.usedPixels)
	}
	if got := dst.RGBAAt(2, 2); got.A == 0 || got.R < 200 {
		t.Fatalf("successful Mask retry did not paint the target: %#v", got)
	}
}


// L729: luminance masks use linear-light Rec. 709 channel weights.
func TestLuminanceMaskUsesLinearRGBChannelWeights(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="24" height="8">
				<rect width="8" height="8" fill="red"/>
				<rect x="8" width="8" height="8" fill="lime"/>
				<rect x="16" width="8" height="8" fill="blue"/>
			</mask>
		</defs>
		<rect width="24" height="8" fill="white" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Linear-light luminance of the three sRGB primaries is approximately
	// 0.2126, 0.7152, and 0.0722 respectively.
	for _, tc := range []struct {
		name string
		x    int
		want uint8
	}{
		{name: "red", x: 4, want: 54},
		{name: "green", x: 12, want: 182},
		{name: "blue", x: 20, want: 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 4).A
			if delta := int(got) - int(tc.want); delta < -2 || delta > 2 {
				t.Fatalf("%s luminance alpha = %d, want %d ± 2", tc.name, got, tc.want)
			}
		})
	}
}


// L730: the CSS initial value of mask-type is luminance.
func TestSVGMaskTypeInitialUsesLuminance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<mask id="default"><rect width="8" height="8" fill="black"/></mask>
			<mask id="initial" style="mask-type: initial"><rect width="8" height="8" fill="black"/></mask>
		</defs>
		<rect width="8" height="8" fill="red" mask="url(#default)"/>
		<rect x="8" width="8" height="8" fill="red" mask="url(#initial)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(mask-type: initial): %v", err)
	}
	for _, x := range []int{4, 12} {
		if got := img.RGBAAt(x, 4).A; got != 0 {
			t.Errorf("black luminance mask at x=%d alpha=%d, want 0", x, got)
		}
	}
}


// L731: mask-type is inherited; unset follows inherit while initial resets it.
func TestSVGMaskTypeInheritanceAndUnset(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8">
		<defs style="mask-type: alpha">
			<mask id="inherited"><rect width="8" height="8" fill="black"/></mask>
			<mask id="inherit" style="mask-type: inherit"><rect width="8" height="8" fill="black"/></mask>
			<mask id="unset" style="mask-type: unset"><rect width="8" height="8" fill="black"/></mask>
			<mask id="initial" style="mask-type: initial"><rect width="8" height="8" fill="black"/></mask>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="red" mask="url(#inherited)"/>
		<rect x="8" y="0" width="8" height="8" fill="red" mask="url(#inherit)"/>
		<rect x="16" y="0" width="8" height="8" fill="red" mask="url(#unset)"/>
		<rect x="24" y="0" width="8" height="8" fill="red" mask="url(#initial)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(mask-type inheritance): %v", err)
	}
	for _, x := range []int{4, 12, 20} {
		if got := img.RGBAAt(x, 4).A; got != 255 {
			t.Errorf("inherited alpha mask at x=%d alpha=%d, want 255", x, got)
		}
	}
	if got := img.RGBAAt(28, 4).A; got != 0 {
		t.Errorf("initial luminance mask alpha=%d, want 0 for opaque black", got)
	}
}


// L736: mask-type participates in the author stylesheet cascade and inherits
// through referenced Mask resource ancestors.
func renderMaskTypeStylesheetCase(t *testing.T, stylesheet, defsAttrs, maskAttrs string) uint8 {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<style>`+stylesheet+`</style>
		<defs `+defsAttrs+`>
			<mask id="m" `+maskAttrs+`><rect width="8" height="8" fill="black"/></mask>
		</defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(mask-type stylesheet cascade): %v", err)
	}
	return img.RGBAAt(4, 4).A
}

func TestSVGMaskTypeStylesheetCascade(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		defsAttrs  string
		maskAttrs  string
		wantAlpha  uint8
	}{
		{
			name:       "direct stylesheet declaration",
			stylesheet: `mask { mask-type: alpha }`,
			wantAlpha:  255,
		},
		{
			name:       "inherited stylesheet declaration",
			stylesheet: `defs { mask-type: alpha }`,
			wantAlpha:  255,
		},
		{
			name:       "important stylesheet beats inline normal",
			stylesheet: `mask { mask-type: alpha !important }`,
			maskAttrs:  `style="mask-type: luminance"`,
			wantAlpha:  255,
		},
		{
			name:       "initial resets inherited stylesheet value",
			stylesheet: `defs { mask-type: alpha } mask.reset { mask-type: initial }`,
			maskAttrs:  `class="reset"`,
			wantAlpha:  0,
		},
		{
			name:       "unset inherits stylesheet value",
			stylesheet: `defs { mask-type: alpha } mask { mask-type: unset }`,
			wantAlpha:  255,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderMaskTypeStylesheetCase(t, tc.stylesheet, tc.defsAttrs, tc.maskAttrs); got != tc.wantAlpha {
				t.Fatalf("mask output alpha = %d, want %d", got, tc.wantAlpha)
			}
		})
	}
}


// L747: Mask content currentColor is resolved from the Mask resource's
// computed color and custom-property ancestry, not the masked host element.
func TestMaskCurrentColorUsesResourceCustomPropertyContext(t *testing.T) {
	render := func(t *testing.T, defsAttrs, maskStyle, hostColor string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs ` + defsAttrs + `>
				<mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" mask-type="luminance" style="` + maskStyle + `">
					<rect width="8" height="4" fill="currentColor"/>
				</mask>
			</defs>
			<rect width="8" height="4" fill="red" color="` + hostColor + `" mask="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 4})
		if err != nil { t.Fatalf("Render(Mask currentColor custom property): %v", err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedVariable := render(t, `style="--mask-paint: green"`, `color: var(--mask-paint)`, "blue")
	literalGreen := render(t, `color="green"`, `color: green`, "red")
	if !bytes.Equal(inheritedVariable, literalGreen) {
		t.Fatal("Mask currentColor did not resolve its inherited custom property independently of host color")
	}

	invalidVariable := render(t, `color="blue"`, `color: var(--missing-mask-paint)`, "green")
	literalBlue := render(t, `color="blue"`, `color: blue`, "red")
	if !bytes.Equal(invalidVariable, literalBlue) {
		t.Fatal("invalid Mask color var() did not inherit resource ancestor color")
	}
}


// L748: CSS-wide mask-type keywords are interpreted after var() substitution.
func TestSVGMaskTypeCSSWideKeywordsAfterCustomPropertySubstitution(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="8">
		<defs style="mask-type: alpha">
			<mask id="initial" style="mask-type: var(--missing-initial, initial)"><rect width="8" height="8" fill="#808080"/></mask>
			<mask id="inherit" style="mask-type: var(--missing-inherit, inherit)"><rect width="8" height="8" fill="#808080"/></mask>
			<mask id="unset" style="mask-type: var(--missing-unset, unset)"><rect width="8" height="8" fill="#808080"/></mask>
			<mask id="invalid" style="--mode: not-a-mask-mode; mask-type: var(--mode)"><rect width="8" height="8" fill="#808080"/></mask>
			<mask id="fallback" style="mask-type: var(--missing, initial)"><rect width="8" height="8" fill="#808080"/></mask>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="red" mask="url(#initial)"/>
		<rect x="8" y="0" width="8" height="8" fill="red" mask="url(#inherit)"/>
		<rect x="16" y="0" width="8" height="8" fill="red" mask="url(#unset)"/>
		<rect x="24" y="0" width="8" height="8" fill="red" mask="url(#invalid)"/>
		<rect x="32" y="0" width="8" height="8" fill="red" mask="url(#fallback)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render(mask-type var() CSS-wide keywords): %v", err) }
	for _, x := range []int{4, 36} {
		if got := img.RGBAAt(x, 4).A; got < 50 || got > 60 {
			t.Errorf("initial/fallback luminance mask alpha at x=%d = %d, want approximately 54", x, got)
		}
	}
	for _, x := range []int{12, 20, 28} {
		if got := img.RGBAAt(x, 4).A; got != 255 {
			t.Errorf("inherit/unset/invalid mask-type should inherit alpha at x=%d, got %d", x, got)
		}
	}
}


// L1286: conditional attributes on a referenced Mask resource root do not
// suppress the referencing paint operation. Descendant graphics still run
// their own conditional-processing tests.
func TestMaskConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<mask id="conditional-mask" requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<rect width="16" height="8" fill="white"
					requiredFeatures="urn:renderer:unsupported"/>
				<rect width="8" height="8" fill="white"/>
			</mask>
		</defs>
		<rect width="16" height="8" fill="green" mask="url(#conditional-mask)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8, Languages: []string{"en"}})
	if err != nil {
		t.Fatalf("Render(conditional Mask resource root): %v", err)
	}
	inside := img.RGBAAt(4, 4)
	if inside.G < 120 || inside.G > 136 || inside.R > 40 || inside.A < 240 {
		t.Fatalf("inside eligible Mask child = %#v, want opaque CSS green (#008000)", inside)
	}
	outside := img.RGBAAt(12, 4)
	if outside.A != 0 {
		t.Fatalf("area contributed only by ineligible Mask child = %#v, want transparent", outside)
	}
}


// L1888: a Mask child instantiates a Filter-bearing target through <use>.
// The nested Filter failure must restore the caller's pre-existing scope
// baseline, and the same resource graph must remain reusable after repair.
func TestMaskUseNestedFilterFailurePreservesCallerScopesAndCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	dst := image.NewRGBA(bounds)
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "4", "height": "4", "maskContentUnits": "userSpaceOnUse",
			"mask-type": "alpha",
		},
		children: []*svgNode{{
			name: "use", attrs: map[string]string{"href": "#filtered-mask-shape"},
		}},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4"},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	filteredShape := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4", "fill": "white", "filter": "url(#nested-filter)",
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4", "fill": "red", "mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"outer-mask": mask, "nested-filter": filter, "filtered-mask-shape": filteredShape,
	}
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	useStack["caller-owned-scope"] = true
	const callerScopeBaseline = 1
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		maskStack: make(map[string]bool), filterStack: make(map[string]bool),
		activeReferenceScopes: callerScopeBaseline,
	}

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Mask -> use -> Filter descendant failure = %v, want ErrUnsupportedElement", err)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-owned-scope"] || len(clipStack) != 0 ||
		budget.activeReferenceScopes != callerScopeBaseline || budget.usedPixels != 0 {
		t.Fatalf("nested failure did not restore caller baseline: mask=%v filter=%v use=%v clip=%v active=%d pixels=%d",
			budget.maskStack, budget.filterStack, useStack, clipStack,
			budget.activeReferenceScopes, budget.usedPixels)
	}

	// Repair the nested Filter only; preserve the Mask, <use> instance,
	// referenced target, caller scopes, destination, and shared budget.
	filter.children[0] = &svgNode{
		name: "feFlood", attrs: map[string]string{"flood-color": "white", "flood-opacity": "1"},
	}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("same-budget Mask -> use -> Filter retry failed: %v", err)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-owned-scope"] || len(clipStack) != 0 ||
		budget.activeReferenceScopes != callerScopeBaseline || budget.usedPixels != 0 {
		t.Fatalf("successful retry did not preserve caller baseline: mask=%v filter=%v use=%v clip=%v active=%d pixels=%d",
			budget.maskStack, budget.filterStack, useStack, clipStack,
			budget.activeReferenceScopes, budget.usedPixels)
	}
	if got := dst.RGBAAt(2, 2); got.A == 0 || got.R < 200 {
		t.Fatalf("successful Mask -> use -> Filter retry did not paint the target: %#v", got)
	}
}

// L1904: mask-type retains cascade metadata when var() produces CSS-wide keywords.
func TestSVGMaskTypeVarCSSWideKeywordsPreserveCascade(t *testing.T) {
	renderMask := func(t *testing.T, defs, rules string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="8">
			<style>` + rules + `</style>
			<defs style="mask-type: alpha">` + defs + `</defs>
			<rect width="48" height="8" fill="red" mask="url(#m)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 48, 8
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(mask-type CSS-wide cascade): %v", err) }
		return img
	}
	// A half-gray mask distinguishes luminance (about 54/255) from alpha (255).
	assertLuminance := func(t *testing.T, img interface{ RGBAAt(int, int) color.RGBA }, want bool) {
		t.Helper()
		got := img.RGBAAt(4, 4).A
		if want && (got < 50 || got > 60) {
			t.Fatalf("mask alpha = %d, want luminance alpha near 54", got)
		}
		if !want && got != 255 {
			t.Fatalf("mask alpha = %d, want alpha mask 255", got)
		}
	}
	t.Run("direct revert reaches initial", func(t *testing.T) {
		img := renderMask(t, `<mask id="m" style="mask-type: revert"><rect width="8" height="8" fill="#808080"/></mask>`, "")
		assertLuminance(t, img, true)
	})
	t.Run("var fallback revert reaches initial", func(t *testing.T) {
		img := renderMask(t, `<mask id="m" style="mask-type: var(--missing, revert)"><rect width="8" height="8" fill="#808080"/></mask>`, "")
		assertLuminance(t, img, true)
	})
	t.Run("var fallback revert-layer exposes base layer", func(t *testing.T) {
		img := renderMask(t, `<mask id="m"><rect width="8" height="8" fill="#808080"/></mask>`,
			`@layer base, theme;
			@layer base { mask { mask-type: luminance; } }
			@layer theme { mask { mask-type: var(--missing, revert-layer); } }`)
		assertLuminance(t, img, true)
	})
	t.Run("revert-layer with no remaining author declaration uses inherited value", func(t *testing.T) {
		img := renderMask(t, `<mask id="m" style="mask-type: var(--missing, revert-layer)"><rect width="8" height="8" fill="#808080"/></mask>`, "")
		assertLuminance(t, img, false)
	})
}


// L2152: a later non-mask node owns a duplicate ID; the earlier fully
// transparent mask must not remain reachable.
func TestDuplicateIDWonByNonMaskDisablesEarlierMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><mask id="shared" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"><rect width="8" height="4" fill="black"/></mask></defs>
		<rect id="shared" width="1" height="1"/>
		<rect width="8" height="4" fill="red" mask="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render duplicate ID shadowing mask: %v", err) }
	got := img.RGBAAt(4, 2)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("shadowed mask remained active: pixel = %#v, want opaque red with unresolved mask", got)
	}
}


// L2153: when multiple Masks share an ID, the final document target supplies
// the mask content.
func TestDuplicateMaskIDUsesFinalResource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<mask id="shared" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"><rect width="8" height="4" fill="black"/></mask>
			<mask id="shared" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"><rect width="8" height="4" fill="white"/></mask>
		</defs>
		<rect width="8" height="4" fill="red" mask="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render duplicate Mask resources: %v", err) }
	got := img.RGBAAt(4, 2)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("final Mask target was not used: %#v, want opaque red", got)
	}
}


func TestMaskCSSReferenceRespectsDocumentURIIdentity(t *testing.T) {
	root := &svgNode{documentBaseURI: "https://example.test/art.svg"}
	maskConsumer := &svgNode{
		name: "rect", parent: root,
		effectiveBaseURI: "https://example.test/art.svg",
	}
	if got := svgNodeCSSURLReference(maskConsumer, "url(https://example.test/art.svg#mask)"); got != "mask" {
		t.Fatalf("same-document Mask URL = %q, want mask", got)
	}
	if got := svgNodeCSSURLReference(maskConsumer, "url(https://cdn.example.test/other.svg#mask)"); got != "" {
		t.Fatalf("external-document Mask URL = %q, want unresolved", got)
	}
	externalBaseConsumer := &svgNode{
		name: "rect", parent: root,
		effectiveBaseURI: "https://cdn.example.test/fragment.svg",
	}
	if got := svgNodeCSSURLReference(externalBaseConsumer, "url(#mask)"); got != "" {
		t.Fatalf("Mask fragment under external XML Base = %q, want unresolved", got)
	}
}

func TestMaskReferenceUsesEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, xmlBase string
		wantMask bool
	}{
		{name: "relative base remains current document", xmlBase: "drawing.svg", wantMask: true},
		{name: "relative base points to another resource", xmlBase: "assets/", wantMask: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"8\" height=\"4\" xml:base=\"" + tc.xmlBase + "\">" +
				"<defs><mask id=\"half\" mask-type=\"alpha\" maskUnits=\"userSpaceOnUse\" x=\"0\" y=\"0\" width=\"8\" height=\"4\" maskContentUnits=\"userSpaceOnUse\">" +
				"<rect width=\"4\" height=\"4\" fill=\"white\"/></mask></defs>" +
				"<rect width=\"8\" height=\"4\" fill=\"lime\" mask=\"url(#half)\"/></svg>")
			img, err := Render(source, Options{Width: 8, Height: 4, BaseURI: "https://example.test/drawing.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			left, right := img.RGBAAt(1, 2), img.RGBAAt(6, 2)
			if left.G < 240 || left.R > 15 || left.A < 240 { t.Fatalf("Mask interior = %#v, want opaque lime", left) }
			if tc.wantMask {
				if right.A != 0 { t.Fatalf("same-document Mask outside pixel = %#v, want transparent", right) }
			} else if right.G < 240 || right.R > 15 || right.A < 240 {
				t.Fatalf("external-resource Mask incorrectly selected local content: %#v, want opaque lime", right)
			}
		})
	}
}


// DEV-032: userSpaceOnUse mask geometry accepts CSS absolute and font-relative lengths.
func TestUserSpaceMaskFontRelativeAndAbsoluteLengths(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="1rem" y="2ex" width="3em" height="8ex">
				<rect width="80" height="60" fill="white"/>
			</mask>
		</defs>
		<rect width="80" height="60" fill="red" font-size="10" mask="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 60})
	if err != nil { t.Fatalf("Render(userSpaceOnUse mask font-relative lengths): %v", err) }
	red := color.RGBA{R: 255, A: 255}
	// Root rem is 16px; target em is 10px and ex falls back to half the font size.
	// The mask region is (16,10) with size (30,40).
	if got := img.RGBAAt(20, 20); got != red { t.Fatalf("inside mask region = %#v, want %#v", got, red) }
	for _, point := range [][2]int{{10, 20}, {20, 5}, {50, 20}, {20, 52}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) { t.Errorf("outside mask region at %v = %#v, want transparent", point, got) }
	}
}


// DEV-032 follow-up: CSS absolute units resolve against the 96dpi CSS pixel.
func TestUserSpaceMaskCSSAbsoluteLengths(t *testing.T) {
	cases := []struct {
		name, x, y, width, height string
		inside [2]int
	}{
		// 1px,2px + 1in,2.54cm gives the region [1,97) x [2,98).
		// Keep the sample inside that 96px-by-96px region.
		{"px-in-cm", "1px", "2px", "1in", "2.54cm", [2]int{50, 50}},
		// 72pt,6pc + 25.4mm,101.6q gives [96,192) x [96,192).
		{"mm-q-pt-pc", "72pt", "6pc", "25.4mm", "101.6q", [2]int{110, 110}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="210" height="210">
				<defs><mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
					x="%s" y="%s" width="%s" height="%s"><rect width="210" height="210" fill="white"/></mask></defs>
				<rect width="210" height="210" fill="red" mask="url(#m)"/>
			</svg>`, tc.x, tc.y, tc.width, tc.height))
			img, err := Render(src, Options{Width: 210, Height: 210})
			if err != nil { t.Fatalf("Render(userSpaceOnUse absolute mask lengths): %v", err) }
			red := color.RGBA{R: 255, A: 255}
			point := tc.inside
			if got := img.RGBAAt(point[0], point[1]); got != red {
				t.Errorf("inside absolute-unit mask at %v = %#v, want %#v", point, got, red)
			}
			for _, point := range [][2]int{{0, 110}, {110, 0}, {194, 110}, {110, 194}} {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("outside absolute-unit mask at %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}
