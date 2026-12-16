package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// Consolidated from nested_use_context_fill_inheritance_render_test.go
// context-fill must recursively resolve through an intermediate nested use.
// The inner use inherits the outer use paint and descendants consume it.
func TestNestedUseContextFillRecursivelyInheritsOuterPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<g id="nested-context-fill-shapes">
				<rect x="0" y="1" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="1" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="outer-context-fill-instance">
				<use href="#nested-context-fill-shapes" fill="context-fill"/>
			</g>
		</defs>
		<use href="#outer-context-fill-instance" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(1, 1), image.Pt(7, 1)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested context-fill pixel at %v = %#v, want opaque red", point, got)
		}
	}
}

// Consolidated from nested_use_context_stroke_inheritance_render_test.go
// Context paint references are recursive: the nested use inherits
// context-stroke from the outer use, and its shadow-tree descendants
// must resolve that value back to the outer use paint.
func TestNestedUseContextStrokeRecursivelyInheritsOuterPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<g id="nested-context-stroke-shapes">
				<rect x="0" y="1" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="2"/>
				<rect x="6" y="1" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="outer-context-stroke-instance">
				<use href="#nested-context-stroke-shapes" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#outer-context-stroke-instance" stroke="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(1, 0), image.Pt(7, 0)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 200 {
			t.Errorf("nested context-stroke pixel at %v = %#v, want opaque red", point, got)
		}
	}
}

// Consolidated from nested_use_shared_filter_source_isolation_test.go
func TestSharedFilterKeepsNestedUseSourceGraphicsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			<filter id="shared-offset" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="12">
				<feOffset dx="2" dy="0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="4" height="4" filter="url(#shared-offset)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="2" y="3" fill="red"/>
		<use href="#nested-instance" x="12" y="3" fill="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, tc := range []struct {
		point [2]int
		want  color.NRGBA
	}{
		{[2]int{4, 4}, color.NRGBA{R: 255, A: 255}},
		{[2]int{14, 4}, color.NRGBA{B: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B || got.A < 240 {
			t.Errorf("filtered instance pixel %v = %#v, want %#v with opaque alpha", tc.point, got, tc.want)
		}
	}

	for _, point := range [][2]int{{2, 4}, {12, 4}, {8, 4}, {20, 4}, {4, 9}, {14, 9}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("unfiltered source/gap/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_overlapping_shared_filter_source_alpha_test.go
func TestOverlappingNestedUseInstancesKeepSharedFilterSourceAlphaLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<filter id="shared-alpha-dilate" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="1" height="2" filter="url(#shared-alpha-dilate)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="4" y="3" fill="red" opacity="0.5"/>
		<use href="#nested-instance" x="4" y="3" fill="blue" opacity="0.5"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// SourceAlpha is a black alpha-only image: source RGB must not leak into
	// the dilated result, even when differently colored instances overlap.
	got := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R > 8 || got.G > 8 || got.B > 8 {
		t.Fatalf("overlap SourceAlpha pixel = %#v, want black with ~191 alpha", got)
	}
	for _, point := range [][2]int{{2, 3}, {3, 3}, {5, 3}, {6, 3}, {4, 6}, {10, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("SourceAlpha dilation outside expected region at %v = %#v, want transparent", point, pixel)
		}
	}
}

// Consolidated from nested_use_filter_mask_clip_test.go
func TestNestedUseInstancesComposeFilterMaskAndClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="2" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" x="2" y="3"/>
		<use href="#effect-wrapper" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{5, 7}, {25, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested-use effect pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{8, 7}, {28, 7}, {17, 7}, {37, 7}, {3, 7}, {23, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_effect_group_opacity_test.go
func TestNestedUseFilterMaskClipComposeGroupOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="16">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red" opacity="0.5"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper" opacity="0.5"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" x="4" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(6, 7)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("composited pixel = %#v, want red", got)
	}
	if got.A < 55 || got.A > 75 {
		t.Errorf("composited alpha = %d, want approximately 64 (element opacity 0.5 composed with group opacity 0.5)", got.A)
	}
	for _, point := range [][2]int{{10, 7}, {3, 7}, {15, 7}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}

// Consolidated from nested_use_overlapping_shared_filter_source_test.go
func TestOverlappingNestedUseInstancesKeepSharedFilterSourceGraphicLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<filter id="shared-offset" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="12">
				<feOffset dx="2" dy="0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="6" height="6" filter="url(#shared-offset)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="2" y="2" fill="red" opacity="0.5"/>
		<use href="#nested-instance" x="2" y="2" fill="blue" opacity="0.5"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Two independent 50%-opaque filtered instances overlap. The second
	// (blue) is composited over the first (red), giving alpha 0.75 and a
	// premultiplied red:blue contribution ratio of 1:2.
	got := color.NRGBAModel.Convert(img.At(5, 4)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R < 75 || got.R > 95 ||
		got.G > 20 || got.B < 155 || got.B > 180 {
		t.Fatalf("overlap pixel = %#v, want source-over red/blue blend near (85,0,170,191)", got)
	}

	// Both instances are shifted by the Filter; no source pixels may remain
	// at their unfiltered positions or escape the target geometry.
	for _, point := range [][2]int{{2, 4}, {3, 4}, {10, 4}, {5, 9}, {14, 4}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("unfiltered/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}

// Consolidated from nested_use_rotation_effects_test.go
func TestNestedUseRotationKeepsFilterMaskClipAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="16">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(20 2) rotate(90)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Rotation maps the target's local left half to the upper half of
	// its vertical device-space footprint.
	for _, point := range [][2]int{{15, 4}, {15, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("rotated nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{15, 9}, {15, 12}, {9, 4}, {21, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_nonuniform_scale_effects_test.go
func TestNestedUseNonUniformScaleKeepsFilterMaskClipInInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="32" height="16">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(5 2) scale(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The outer instance doubles the target width. The normalized mask and
	// clip each retain only its left half in the transformed instance bounds.
	for _, point := range [][2]int{{7, 7}, {12, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("scaled nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{17, 7}, {24, 7}, {4, 7}, {7, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("scaled nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_nested_group_opacity_test.go
func TestNestedUseFilterMaskClipComposeNestedGroupOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="18" viewBox="0 0 28 18">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="28" height="18">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red" opacity="0.5"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="inner-wrapper" opacity="0.5"><use href="#effect-shape"/></g>
			<g id="middle-wrapper" opacity="0.5"><use href="#inner-wrapper"/></g>
			<g id="outer-wrapper" opacity="0.5"><use href="#middle-wrapper"/></g>
		</defs>
		<use href="#outer-wrapper" x="5" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 18
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Element opacity 0.5 and three nested group opacities 0.5
	// compose once each: 255 * 0.5^4 is approximately 16.
	got := color.NRGBAModel.Convert(img.At(7, 7)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("composited pixel = %#v, want red", got)
	}
	if got.A < 12 || got.A > 20 {
		t.Errorf("composited alpha = %d, want approximately 16 (element plus three nested group opacity factors)", got.A)
	}
	for _, point := range [][2]int{{12, 7}, {3, 7}, {20, 7}, {7, 15}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}
