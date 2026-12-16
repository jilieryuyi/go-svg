package svg2image

import (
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
