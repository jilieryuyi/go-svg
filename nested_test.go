package svg2image

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Consolidated from nested_test.go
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

// Consolidated from nested_svg_test.go
func TestNestedSVGPercentageOriginDoesNotAddParentViewBoxMinimum(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="10 20 100 80">
		<svg x="50%" y="25%" width="20" height="20">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	blue := color.RGBA{B: 255, A: 255}
	// Percentages resolve to x=50 and y=20 user units. The root viewBox
	// then maps those coordinates by subtracting its (10,20) minimum,
	// placing the nested viewport at device-space (40,0).
	if got := img.RGBAAt(41, 1); got != blue {
		t.Fatalf("nested SVG percentage origin pixel = %#v, want %#v", got, blue)
	}
	// Adding the parent viewBox minimum a second time would incorrectly
	// place the nested viewport at device-space (50,20).
	if got := img.RGBAAt(51, 21); got != (color.RGBA{}) {
		t.Fatalf("pixel at double-offset viewport = %#v, want transparent", got)
	}
}


func TestNestedSVGPercentageSizeUsesParentViewBoxDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="10 20 100 80">
		<svg x="50%" y="25%" width="50%" height="50%">
			<rect width="100%" height="100%" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	blue := color.RGBA{B: 255, A: 255}
	for _, point := range []struct{ x, y int }{{41, 1}, {89, 39}} {
		if got := img.RGBAAt(point.x, point.y); got != blue {
			t.Errorf("pixel (%d,%d) = %#v, want %#v inside percentage-sized nested viewport", point.x, point.y, got, blue)
		}
	}
	for _, point := range []struct{ x, y int }{{90, 1}, {41, 40}} {
		if got := img.RGBAAt(point.x, point.y); got != (color.RGBA{}) {
			t.Errorf("pixel (%d,%d) = %#v, want transparent outside percentage-sized nested viewport", point.x, point.y, got)
		}
	}
}

// Exercise the public renderer for every preserveAspectRatio edge/center
// alignment. A small off-center rectangle makes the alignment offset visible:
// meet exposes horizontal letterboxing, while slice exposes vertical cropping.
func TestNestedSVGPreserveAspectRatioEdgeAlignmentsRender(t *testing.T) {
	alignments := []string{
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	red := color.RGBA{R: 255, A: 255}

	for _, mode := range []string{"meet", "slice"} {
		for _, alignment := range alignments {
			t.Run(fmt.Sprintf("%s/%s", mode, alignment), func(t *testing.T) {
				src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
					<svg x="10" y="10" width="30" height="20"
						viewBox="10 20 10 10" preserveAspectRatio="%s %s">
						<rect x="10" y="20" width="5" height="5" fill="red"/>
					</svg>
				</svg>`, alignment, mode))
				img, err := Render(src, Options{Width: 50, Height: 40})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}

				if mode == "meet" {
					xStart := map[string]int{"xMin": 10, "xMid": 15, "xMax": 20}[alignment[:4]]
					inside := img.RGBAAt(xStart+1, 11)
					if inside != red {
						t.Fatalf("meet aligned interior pixel = %#v, want %#v", inside, red)
					}
					for _, p := range [][2]int{{xStart - 1, 11}, {xStart + 10, 11}, {xStart + 1, 9}, {xStart + 1, 20}} {
						if got := img.RGBAAt(p[0], p[1]); got != (color.RGBA{}) {
							t.Errorf("meet boundary pixel (%d,%d) = %#v, want transparent", p[0], p[1], got)
						}
					}
					return
				}

				// slice uses negative spare-space offsets: the scaled viewBox is taller than the viewport.
				yStart := map[string]int{"YMin": 0, "YMid": -5, "YMax": -10}[alignment[4:]]
				visibleBottom := 10 + yStart + 15
				insideY := visibleBottom - 1
				if got := img.RGBAAt(11, insideY); got != red {
					t.Fatalf("slice aligned interior pixel (%d,%d) = %#v, want %#v", 11, insideY, got, red)
				}
				if got := img.RGBAAt(11, visibleBottom); got != (color.RGBA{}) {
					t.Errorf("slice aligned crop boundary pixel (%d,%d) = %#v, want transparent", 11, visibleBottom, got)
				}
				if got := img.RGBAAt(25, 11); got != (color.RGBA{}) {
					t.Errorf("slice rectangle right edge = %#v, want transparent", got)
				}
			})
		}
	}
}


func TestNestedSVGDefaultPreserveAspectRatioMatchesExplicitMeet(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10">
			<rect x="10" y="20" width="5" height="5" fill="red"/>
		</svg>
	</svg>`
	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="xMidYMid meet">
			<rect x="10" y="20" width="5" height="5" fill="red"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, base, explicit)
}

func TestNestedSVGPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	none := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	noneMeet := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none meet">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	noneSlice := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none slice">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, none, noneMeet)
	assertNestedSVGRenderEquivalent(t, none, noneSlice)
}

func TestNestedSVGPreserveAspectRatioIgnoredWithoutViewBox(t *testing.T) {
	without := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20">
			<rect x="0" y="0" width="5" height="5" fill="green"/>
		</svg>
	</svg>`
	with := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" preserveAspectRatio="xMaxYMax slice">
			<rect x="0" y="0" width="5" height="5" fill="green"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, without, with)
}

func TestNestedSVGZeroViewportDimensionDoesNotRender(t *testing.T) {
	for _, nested := range []string{
		`<svg x="10" y="10" width="0" height="20"><rect width="20" height="20" fill="red"/></svg>`,
		`<svg x="10" y="10" width="20" height="0"><rect width="20" height="20" fill="red"/></svg>`,
	} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">` + nested + `</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 40})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		for y := 0; y < 40; y++ {
			for x := 0; x < 40; x++ {
				if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("zero-sized nested viewport painted pixel (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

func assertNestedSVGRenderEquivalent(t *testing.T, first, second string) {
	t.Helper()
	a, err := Render([]byte(first), Options{Width: 50, Height: 40})
	if err != nil {
		t.Fatalf("Render(first) error = %v", err)
	}
	b, err := Render([]byte(second), Options{Width: 50, Height: 40})
	if err != nil {
		t.Fatalf("Render(second) error = %v", err)
	}
	if a.Bounds() != b.Bounds() {
		t.Fatalf("bounds differ: %v != %v", a.Bounds(), b.Bounds())
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if got, want := a.RGBAAt(x, y), b.RGBAAt(x, y); got != want {
				t.Fatalf("render mismatch at (%d,%d): %#v != %#v", x, y, got, want)
			}
		}
	}
}


func TestNestedSVGNegativeViewBoxDimensionFallsBackToNoViewBox(t *testing.T) {
	for _, viewBox := range []string{"0 0 -10 10", "0 0 10 -10"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
				<svg x="10" y="10" width="20" height="20" viewBox="` + viewBox + `">
					<rect x="0" y="0" width="5" height="5" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v; a negative viewBox extent must be ignored, not invalidate the SVG element", err)
			}
			if got := img.RGBAAt(11, 11); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("fallback child pixel = %#v, want opaque red", got)
			}
		})
	}
}

func TestNestedSVGZeroViewBoxDimensionDisablesRendering(t *testing.T) {
	for _, viewBox := range []string{"0 0 0 10", "0 0 10 0"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
				<svg x="10" y="10" width="20" height="20" viewBox="` + viewBox + `">
					<rect width="20" height="20" fill="blue"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 40; y++ {
				for x := 0; x < 40; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("zero viewBox dimension painted pixel (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

func TestNestedSVGViewBoxAppliesViewportAndAspectRatio(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{35,35,red}, {45,35,red}, {35,45,red}, {25,35,color.RGBA{}}, {55,35,color.RGBA{}}, {35,55,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGWithoutViewBoxTranslatesChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="12" y="14" width="20" height="20"><rect width="5" height="5" fill="blue"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(13, 15); got != (color.RGBA{B:255,A:255}) {
		t.Fatalf("translated child pixel = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(2, 2); got != (color.RGBA{}) {
		t.Fatalf("untranslated pixel = %#v, want transparent", got)
	}
}

func TestNestedSVGClipsOverflowingChildrenToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="10" y="10" width="10" height="10"><rect x="-5" y="-5" width="20" height="20" fill="red"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside viewport = %#v, want %#v",got,red) }
	for _,p:=range [][2]int{{7,12},{20,12},{12,7},{12,20}} {
		if got:=img.RGBAAt(p[0],p[1]); got!=(color.RGBA{}) { t.Errorf("pixel outside viewport (%d,%d) = %#v, want transparent",p[0],p[1],got) }
	}
}

func TestNestedSVGOverflowVisibleDoesNotClipChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="10" height="10" overflow="visible"><rect x="-5" y="-5" width="20" height="20" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(7, 12); got != (color.RGBA{B:255,A:255}) { t.Fatalf("overflow-visible pixel = %#v, want opaque blue", got) }
}

func TestNestedSVGViewBoxWithoutExplicitSizeStillClipsOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" viewBox="0 0 10 10"><rect x="-5" y="-5" width="20" height="20" fill="green"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	green := color.RGBA{G:128,A:255}
	if got:=img.RGBAAt(12,12); got!=green { t.Fatalf("inside viewBox viewport = %#v, want %#v",got,green) }
	if got:=img.RGBAAt(7,12); got!=(color.RGBA{}) { t.Fatalf("outside viewBox viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageDimensionsUseParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="50%" height="50%"><rect x="-5" y="-5" width="40" height="40" fill="red"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside percentage viewport = %#v, want %#v",got,red) }
	if got:=img.RGBAAt(36,20); got!=(color.RGBA{}) { t.Fatalf("outside 50%% viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageOriginUsesParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect width="10" height="10" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	if got := img.RGBAAt(51, 21); got != blue { t.Fatalf("percentage-origin child = %#v, want %#v", got, blue) }
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) { t.Fatalf("untranslated pixel = %#v, want transparent", got) }
}

func TestNestedSVGPercentageOriginClipsAtTranslatedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect x="-5" y="-5" width="30" height="30" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{51,21,blue}, {69,39,blue},
		{49,21,color.RGBA{}}, {70,21,color.RGBA{}},
		{51,19,color.RGBA{}}, {51,40,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestCompositeNestedSVGViewportClipsAfterRotation(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 50, 50))
	layer := image.NewRGBA(dst.Bounds())
	blue := color.RGBA{B: 255, A: 255}
	for y := 0; y < 50; y++ {
		for x := 0; x < 50; x++ { layer.SetRGBA(x, y, blue) }
	}
	angle := math.Pi / 4
	transform := matrix{a: math.Cos(angle), b: math.Sin(angle), c: -math.Sin(angle), d: math.Cos(angle), e: 20, f: 20}
	if err := compositeNestedSVGViewport(dst, layer, transform, 0, 0, 10, 10, 1); err != nil { t.Fatal(err) }
	if got := dst.RGBAAt(20, 27); got != blue {
		t.Fatalf("pixel inside rotated viewport = %#v, want %#v", got, blue)
	}
	if got := dst.RGBAAt(20, 34); got != (color.RGBA{}) {
		t.Fatalf("pixel outside rotated viewport = %#v, want transparent", got)
	}
}

func TestCompositeNestedSVGViewportClipsAfterNonUniformScale(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 50, 20))
	layer := image.NewRGBA(dst.Bounds())
	red := color.RGBA{R: 255, A: 255}
	for y := 0; y < 20; y++ {
		for x := 0; x < 50; x++ { layer.SetRGBA(x, y, red) }
	}
	transform := matrix{a: 2, d: 1, e: 10, f: 0}
	if err := compositeNestedSVGViewport(dst, layer, transform, 0, 0, 10, 10, 1); err != nil { t.Fatal(err) }
	if got := dst.RGBAAt(29, 5); got != red {
		t.Fatalf("pixel inside scaled viewport = %#v, want %#v", got, red)
	}
	if got := dst.RGBAAt(30, 5); got != (color.RGBA{}) {
		t.Fatalf("pixel outside scaled viewport = %#v, want transparent", got)
	}
}

func TestNestedSVGViewBoxPreserveAspectRatioSlice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{21,40,red}, {25,40,red}, {59,40,red},
		{19,40,color.RGBA{}}, {60,40,color.RGBA{}},
		{40,29,color.RGBA{}}, {40,50,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("slice pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGViewBoxPreserveAspectRatioNoneStretches(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="none">
			<rect width="10" height="10" fill="green"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	green := color.RGBA{G:128, A:255}
	for _, point := range [][2]int{{21,31},{59,49}} {
		if got := img.RGBAAt(point[0],point[1]); got != green {
			t.Errorf("stretched viewport pixel (%d,%d) = %#v, want %#v",point[0],point[1],got,green)
		}
	}
	for _, point := range [][2]int{{19,31},{60,31},{21,50}} {
		if got := img.RGBAAt(point[0],point[1]); got != (color.RGBA{}) {
			t.Errorf("outside stretched viewport pixel (%d,%d) = %#v, want transparent",point[0],point[1],got)
		}
	}
}

func TestNestedSVGPercentageOriginUsesImmediateParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="50%" y="50%" width="10" height="10">
				<rect width="5" height="5" fill="red"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	if got := img.RGBAAt(36, 31); got != red {
		t.Fatalf("nested percentage origin pixel = %#v, want %#v", got, red)
	}
	if got := img.RGBAAt(51, 41); got != (color.RGBA{}) {
		t.Fatalf("pixel based on root rather than immediate parent viewport = %#v, want transparent", got)
	}
}

func TestNestedSVGPercentageDimensionsUseImmediateParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="50%" y="50%" width="50%" height="50%">
				<rect width="100" height="100" fill="blue"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != blue {
			t.Errorf("pixel inside percentage-sized nested viewport (%d,%d) = %#v, want %#v", point[0], point[1], got, blue)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside percentage-sized nested viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGDefaultsToContainingViewportSize(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="5" y="5">
				<rect width="100" height="100" fill="purple"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	purple := color.RGBA{R:128, B:128, A:255}
	for _, point := range [][2]int{{16,16},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != purple {
			t.Errorf("pixel inside default-sized nested viewport (%d,%d) = %#v, want %#v", point[0], point[1], got, purple)
		}
	}
	for _, point := range [][2]int{{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside default-sized nested viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGViewportContextIsPreservedThroughUseReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<g id="referenced-content">
				<svg x="50%" y="50%" width="50%" height="50%">
					<rect width="100" height="100" fill="orange"/>
				</svg>
			</g>
		</defs>
		<svg x="10" y="10" width="50" height="40">
			<use href="#referenced-content"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	orange := color.RGBA{R:255, G:165, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != orange {
			t.Errorf("referenced nested SVG pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, orange)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("referenced nested SVG overflow pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestUseOfNestedSVGResolvesPercentagesInCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<svg id="nested-shape" x="50%" y="50%" width="50%" height="50%">
				<rect width="100" height="100" fill="cyan"/>
			</svg>
		</defs>
		<svg x="10" y="10" width="50" height="40">
			<use href="#nested-shape"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	cyan := color.RGBA{G:255, B:255, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != cyan {
			t.Errorf("used nested SVG pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, cyan)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("used nested SVG overflow pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGViewBoxXMaxYMaxMeetUnderParentTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<g transform="translate(5 3)">
			<svg x="10" y="10" width="60" height="40" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet">
				<rect width="10" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	for _, point := range [][2]int{{35,13},{50,30},{74,52}} {
		if got := img.RGBAAt(point[0], point[1]); got != red {
			t.Errorf("aligned viewport pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, red)
		}
	}
	for _, point := range [][2]int{{34,30},{75,30},{50,12},{50,53}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside aligned viewport pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestUseCircularReferencesAreSkippedWithoutBlockingSiblings(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<defs>
			<g id="a"><use href="#b"/></g>
			<g id="b"><use href="#a"/></g>
		</defs>
		<use href="#a"/>
		<rect x="10" width="10" height="10" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("circular use reference should be safely skipped: %v", err) }
	if got := img.RGBAAt(15, 5); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("unrelated sibling was not rendered after circular reference: %#v", got)
	}
	if got := img.RGBAAt(5, 5); got != (color.RGBA{}) {
		t.Fatalf("circular reference unexpectedly rendered pixels: %#v", got)
	}
}

func TestUseReferenceDepthLimitReturnsDocumentTooComplex(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		b.WriteString(`<g id="ref`)
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`"><use href="#ref`)
		b.WriteString(strconv.Itoa(i+1))
		b.WriteString(`"/></g>`)
	}
	b.WriteString(`<g id="ref`)
	b.WriteString(strconv.Itoa(maxSVGReferenceDepth+1))
	b.WriteString(`"><rect width="10" height="10" fill="red"/></g></defs><use href="#ref0"/></svg>`)
	_, err := Render([]byte(b.String()), Options{Width: 10, Height: 10})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render error = %v, want ErrDocumentTooComplex", err)
	}
}

// Extreme uniform scales must not overflow or underflow the determinant
// while testing whether a device-space pixel belongs to a nested viewport.
func TestNestedSVGViewportContainsExtremeUniformScales(t *testing.T) {
	for _, tt := range []struct {
		name string
		transform matrix
		px, py float64
	}{
		{name: "large", transform: matrix{a: 1e200, d: 1e200}, px: 5e199, py: 5e199},
		{name: "small", transform: matrix{a: 1e-200, d: 1e-200}, px: 5e-201, py: 5e-201},
		{name: "anisotropic", transform: matrix{a: 1e308, d: 1e-308}, px: 5e307, py: 5e-309},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !nestedSVGViewportContains(tt.transform, 0, 0, 1, 1, tt.px, tt.py) {
				t.Fatal("point inside transformed viewport was rejected")
			}
			if nestedSVGViewportContains(tt.transform, 0, 0, 1, 1, tt.px*3, tt.py*3) {
				t.Fatal("point outside transformed viewport was accepted")
			}
		})
	}
}


func TestCompositorsHandlePartiallyOverlappingImageBounds(t *testing.T) {
	t.Run("nested viewport", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		for y := 0; y < 2; y++ {
			for x := 1; x < 4; x++ {
				layer.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
			}
		}
		if err := compositeNestedSVGViewport(dst, layer, identity(), 0, 0, 10, 10, 1); err != nil {
			t.Fatal(err)
		}
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside layer bounds = %#v, want transparent", got)
		}
		for _, x := range []int{1, 2} {
			if got := dst.RGBAAt(x, 0); got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("overlapping pixel %d = %#v, want opaque green", x, got)
			}
		}
	})

	t.Run("opacity", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		layer.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
		compositeOpacity(dst, layer, 1)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside layer bounds = %#v, want transparent", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 255, A: 255}) {
			t.Fatalf("overlapping pixel = %#v, want opaque red", got)
		}
	})

	t.Run("mask", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		mask := image.NewRGBA(image.Rect(2, 0, 4, 2))
		layer.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})
		mask.SetRGBA(2, 0, color.RGBA{A: 255})
		compositeMasked(dst, layer, mask)
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside mask bounds = %#v, want transparent", got)
		}
		if got := dst.RGBAAt(2, 0); got != (color.RGBA{B: 255, A: 255}) {
			t.Fatalf("overlapping masked pixel = %#v, want opaque blue", got)
		}
	})
}

func TestTemporarySurfaceBudgetNestedViewportContextRestoresParent(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 200, viewportHeight: 100,
		viewportOriginX: -10, viewportOriginY: 5,
	}
	restore := budget.pushViewport(40, 20, 7, -3)
	if budget.viewportWidth != 40 || budget.viewportHeight != 20 || budget.viewportOriginX != 7 || budget.viewportOriginY != -3 {
		t.Fatalf("nested viewport context = (%v, %v, %v, %v), want (40, 20, 7, -3)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	restore()
	if budget.viewportWidth != 200 || budget.viewportHeight != 100 || budget.viewportOriginX != -10 || budget.viewportOriginY != 5 {
		t.Fatalf("restored viewport context = (%v, %v, %v, %v), want (200, 100, -10, 5)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}

func TestTemporarySurfaceBudgetNestedViewportContextSupportsNestedScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 80}
	restoreOuter := budget.pushViewport(50, 40, 3, 4)
	restoreInner := budget.pushViewport(12, 8, -2, 6)
	restoreInner()
	if budget.viewportWidth != 50 || budget.viewportHeight != 40 || budget.viewportOriginX != 3 || budget.viewportOriginY != 4 {
		t.Fatalf("outer viewport context after inner restore = (%v, %v, %v, %v)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	restoreOuter()
	if budget.viewportWidth != 100 || budget.viewportHeight != 80 {
		t.Fatalf("root viewport context after outer restore = (%v, %v)", budget.viewportWidth, budget.viewportHeight)
	}
}


func TestNestedSVGViewportMatrixComposesParentTransformAndNonzeroViewBox(t *testing.T) {
	n := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "10", "y": "20",
			"width": "40", "height": "30",
			"viewBox": "5 6 10 10",
			"preserveAspectRatio": "none",
		},
	}
	parent := matrix{a: 2, d: 3, e: 5, f: 7}
	got, visible, err := nestedSVGViewportMatrix(n, parent, 40, 30, 100, 100, 16, 16)
	if err != nil {
		t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
	}
	if !visible {
		t.Fatal("nestedSVGViewportMatrix() visible = false, want true")
	}
	want := matrix{a: 8, d: 9, e: -15, f: 13}
	if got != want {
		t.Fatalf("nestedSVGViewportMatrix() = %#v, want %#v", got, want)
	}
}


func TestNestedSVGOwnTransformComposesWithNonzeroViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="70">
		<svg x="10" y="20" width="40" height="30" viewBox="5 6 10 10" preserveAspectRatio="none" transform="translate(5 3)">
			<rect x="5" y="6" width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{20, 30, red},
		{50, 50, red},
		{14, 30, color.RGBA{}},
		{55, 30, color.RGBA{}},
		{20, 22, color.RGBA{}},
		{20, 53, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}


func TestNestedSVGOwnTransformComposesWithViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<svg x="20" y="20" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid meet" transform="translate(5 3)">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{36, 24, red},
		{54, 42, red},
		{34, 24, color.RGBA{}},
		{56, 24, color.RGBA{}},
		{36, 22, color.RGBA{}},
		{36, 43, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("meet pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGOwnTransformComposesWithViewBoxSlice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<svg x="20" y="20" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice" transform="translate(5 3)">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.RGBA{B: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{26, 24, blue},
		{64, 42, blue},
		{24, 24, color.RGBA{}},
		{66, 24, color.RGBA{}},
		{26, 22, color.RGBA{}},
		{26, 43, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("slice pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}


func TestNestedSVGViewportMatrixAllPreserveAspectRatioAlignmentsDirectMatrix(t *testing.T) {
	alignments := []string{
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	for _, mode := range []string{"meet", "slice"} {
		for _, align := range alignments {
			t.Run(align+"/"+mode, func(t *testing.T) {
				n := &svgNode{
					namespaceURI: "http://www.w3.org/2000/svg",
					name: "svg",
					attrs: map[string]string{
						"x": "20", "y": "30",
						"width": "40", "height": "20",
						"viewBox": "2 3 10 10",
						"preserveAspectRatio": align + " " + mode,
					},
				}
				got, visible, err := nestedSVGViewportMatrix(n, identity(), 40, 20, 100, 100, 16, 16)
				if err != nil {
					t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
				}
				if !visible {
					t.Fatal("nestedSVGViewportMatrix() visible = false, want true")
				}
				scale, offsetX, offsetY := 2.0, 0.0, 0.0
				if mode == "slice" {
					scale = 4
					if strings.HasSuffix(align, "YMid") {
						offsetY = -10
					} else if strings.HasSuffix(align, "YMax") {
						offsetY = -20
					}
				} else {
					if strings.HasPrefix(align, "xMid") {
						offsetX = 10
					} else if strings.HasPrefix(align, "xMax") {
						offsetX = 20
					}
				}
				want := matrix{
					a: scale, d: scale,
					e: 20 + offsetX - 2*scale,
					f: 30 + offsetY - 3*scale,
				}
				if got != want {
					t.Fatalf("nestedSVGViewportMatrix() = %#v, want %#v", got, want)
				}
			})
		}
	}
}

// Consolidated from nested_use_context_paint_inheritance_test.go
func TestNestedUseInheritsComputedPaintForContextFillAndContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="0.25" width="4" height="3.5" fill="context-fill" stroke="context-stroke" stroke-width="2"/>
			</symbol>
			<use id="inner-context-use" href="#context-symbol"/>
		</defs>
		<use href="#inner-context-use" x="2" y="2" fill="blue" stroke="red" stroke-width="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use context paints): %v", err)
	}

	blue := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 240 {
		t.Errorf("nested use interior = %#v, want opaque blue from inherited context-fill", blue)
	}
	red := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	if red.R < 200 || red.G > 40 || red.B > 40 || red.A < 240 {
		t.Errorf("nested use outline = %#v, want opaque red from inherited context-stroke", red)
	}
	outside := color.NRGBAModel.Convert(img.At(2, 4)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("pixel outside nested use = %#v, want transparent", outside)
	}
}

func TestNestedUseContextPaintUsesNearestExplicitUsePaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="nearest-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="context-fill" stroke="context-stroke" stroke-width="1"/>
			</symbol>
			<use id="inner-explicit-context-use" href="#nearest-context-symbol" fill="green" stroke="yellow" stroke-width="1"/>
		</defs>
		<use href="#inner-explicit-context-use" x="2" y="2" fill="blue" stroke="red" stroke-width="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nearest nested use context paints): %v", err)
	}

	green := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if green.G < 100 || green.R > 30 || green.B > 30 || green.A < 240 {
		t.Errorf("nested use interior = %#v, want opaque green from nearest use context-fill", green)
	}
	yellow := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	if yellow.R < 200 || yellow.G < 200 || yellow.B > 40 || yellow.A < 240 {
		t.Errorf("nested use outline = %#v, want opaque yellow from nearest use context-stroke", yellow)
	}
}

func TestNestedUseContextFillPreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="context-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="gradient-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#gradient-context-symbol" x="2" y="2" fill="url(#context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(context-fill gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
	if left.R <= left.B {
		t.Errorf("left context-gradient sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right context-gradient sample = %#v, want blue-dominant", right)
	}
}

func TestNestedUseContextStrokePreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="context-stroke-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="stroke-gradient-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
			</symbol>
		</defs>
		<use href="#stroke-gradient-symbol" x="2" y="2" stroke="url(#context-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(context-stroke gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if left.A == 0 || right.A == 0 {
		t.Fatalf("context-stroke gradient samples must be painted: left=%#v right=%#v", left, right)
	}
	if left.R <= left.B {
		t.Errorf("left context-stroke gradient sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right context-stroke gradient sample = %#v, want blue-dominant", right)
	}
}

func TestUseContextFillUserSpaceGradientTracksUseTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="user-space-context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="user-space-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#user-space-context-symbol" x="2" y="2" fill="url(#user-space-context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(userSpaceOnUse context-fill gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
	if left.A == 0 || right.A == 0 {
		t.Fatalf("translated context gradient samples must be painted: left=%#v right=%#v", left, right)
	}
	if left.R <= left.B {
		t.Errorf("left userSpaceOnUse context sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right userSpaceOnUse context sample = %#v, want blue-dominant", right)
	}
}

func TestNestedUseContextFillUserSpaceGradientPreservesOuterTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<linearGradient id="nested-user-space-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="nested-paint-target" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
			<symbol id="nested-use-wrapper" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<use href="#nested-paint-target"/>
			</symbol>
		</defs>
		<use href="#nested-use-wrapper" transform="translate(2 2) scale(1.5 1)" fill="url(#nested-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use userSpaceOnUse context gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	middle := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(10, 3)).(color.NRGBA)
	for label, sample := range map[string]color.NRGBA{"left": left, "middle": middle, "right": right} {
		if sample.A == 0 {
			t.Errorf("%s nested context-gradient sample is transparent: %#v", label, sample)
		}
	}
	if left.R <= left.B {
		t.Errorf("left nested context-gradient sample = %#v, want red-dominant", left)
	}
	if middle.R == 0 || middle.B == 0 {
		t.Errorf("middle nested context-gradient sample = %#v, want both gradient stops to contribute", middle)
	}
	if right.B <= right.R {
		t.Errorf("right nested context-gradient sample = %#v, want blue-dominant", right)
	}
}

func TestUseContextFillUserSpaceGradientFollowsRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<linearGradient id="rotated-user-space-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="rotated-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#rotated-context-symbol" transform="translate(8 1) rotate(90)" fill="url(#rotated-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse context gradient): %v", err)
	}

	top := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(img.At(9, 6)).(color.NRGBA)
	if top.A == 0 || bottom.A == 0 {
		t.Fatalf("rotated context-gradient samples must be painted: top=%#v bottom=%#v", top, bottom)
	}
	if top.R <= top.B {
		t.Errorf("top rotated context-gradient sample = %#v, want red-dominant", top)
	}
	if bottom.B <= bottom.R {
		t.Errorf("bottom rotated context-gradient sample = %#v, want blue-dominant", bottom)
	}
}

func TestUseContextStrokeUserSpaceGradientFollowsRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<linearGradient id="rotated-user-space-stroke-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="rotated-context-stroke-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<path d="M1 2 H5" fill="none" stroke="context-stroke" stroke-width="1"/>
			</symbol>
		</defs>
		<use href="#rotated-context-stroke-symbol" transform="translate(8 1) rotate(90)" stroke="url(#rotated-user-space-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse context-stroke gradient): %v", err)
	}

	top := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if top.A == 0 || bottom.A == 0 {
		t.Fatalf("rotated context-stroke samples must be painted: top=%#v bottom=%#v", top, bottom)
	}
	if top.R <= top.B {
		t.Errorf("top rotated context-stroke sample = %#v, want red-dominant", top)
	}
	if bottom.B <= bottom.R {
		t.Errorf("bottom rotated context-stroke sample = %#v, want blue-dominant", bottom)
	}
}

// --- Consolidated from nested_use_context_fill_paint_server_coordinates_render_test.go ---
// A paint server inherited through context-fill on a nested use remains
// anchored to the outer use context, not the referenced group's transform.
func TestNestedUseContextFillUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<linearGradient id="nested-use-context-fill-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-fill-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-wrapper">
				<use href="#nested-use-context-fill-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-wrapper" fill="url(#nested-use-context-fill-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested context-fill userSpace gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// Pattern phase is likewise inherited from the original context element
// through both nested use levels; the leaf transform must not rebase it.
func TestNestedUseContextFillUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<pattern id="nested-use-context-fill-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-fill-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-pattern-wrapper">
				<use href="#nested-use-context-fill-pattern-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-pattern-wrapper" fill="url(#nested-use-context-fill-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// At device x=5, the outer-use coordinate has Pattern phase 2 (empty).
	// Rebasing through translate(4 0) would incorrectly select the red phase.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-fill userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}

// --- Consolidated from nested_use_context_paint_multilevel_transform_order_render_test.go ---
// The wrapper's skew and the nested use's scale are composed before the
// outer use's rotation. Context paint must keep the outer use's gradient
// frame instead of adopting either descendant transform as its own frame.
func TestNestedUseContextFillPreservesMultilevelTransformOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="16">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper" transform="translate(1 0) skewX(20)">
				<use href="#leaf" transform="scale(1.5 1)" fill="context-fill"/>
			</g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 3)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("multilevel transformed fill start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("multilevel transformed fill end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokePreservesMultilevelTransformOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="16">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper" transform="translate(1 0) skewX(20)">
				<use href="#leaf" transform="scale(1.5 1)" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 3)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 180 {
		t.Fatalf("multilevel transformed stroke start = %#v, want red-dominant", start)
	}
	if end.B <= end.R || end.A < 180 {
		t.Fatalf("multilevel transformed stroke end = %#v, want blue-dominant", end)
	}
}

// --- Consolidated from nested_use_context_paint_noncommuting_affine_render_test.go ---
// A rotation followed by a translation is intentionally non-commuting. The
// userSpaceOnUse Gradient must remain in the outer <use> coordinate frame
// while the nested <use> forwards context paint to the leaf geometry.
func TestNestedUseContextFillGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("rotated gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("rotated gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 180 {
		t.Fatalf("rotated gradient stroke start = %#v, want red-dominant", start)
	}
	if end.B <= end.R || end.A < 180 {
		t.Fatalf("rotated gradient stroke end = %#v, want blue-dominant", end)
	}
}

// --- Consolidated from nested_use_context_paint_object_bounding_box_gradient_render_test.go ---
// A nested use forwarding context-fill must retain the outer instance's
// objectBoundingBox Gradient frame rather than rebasing it to each leaf.
func TestNestedUseContextFillObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<linearGradient id="nested-context-fill-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-fill-gradient-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-gradient-wrapper">
				<use href="#nested-context-fill-gradient-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-gradient-wrapper" fill="url(#nested-context-fill-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient left pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient right pixel = %#v, want opaque blue-dominant", right)
	}
}

// The same nested shared-frame requirement applies to context-stroke paints.
func TestNestedUseContextStrokeObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<linearGradient id="nested-context-stroke-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-stroke-gradient-leaf">
				<rect x="0.25" y="1.25" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6.25" y="1.25" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-gradient-wrapper">
				<use href="#nested-context-stroke-gradient-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-gradient-wrapper" stroke="url(#nested-context-stroke-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient left pixel = %#v, want red-dominant stroke", left)
	}
	if right.B <= right.R || right.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient right pixel = %#v, want blue-dominant stroke", right)
	}
}

// --- Consolidated from nested_use_context_paint_object_bounding_box_render_test.go ---
// objectBoundingBox context-fill must keep the outer use instance bounds
// when the paint is forwarded through an intermediate nested use.
func TestNestedUseContextFillObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<pattern id="nested-context-fill-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-fill-bbox-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-bbox-wrapper">
				<use href="#nested-context-fill-bbox-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-bbox-wrapper" fill="url(#nested-context-fill-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox left pixel = %#v, want opaque red", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-fill objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}

// objectBoundingBox context-stroke must use the outer use's whole-instance
// bounds even when stroke is recursively forwarded by a nested use.
func TestNestedUseContextStrokeObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<pattern id="nested-context-stroke-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-stroke-bbox-leaf">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-bbox-wrapper">
				<use href="#nested-context-stroke-bbox-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-bbox-wrapper" stroke="url(#nested-context-stroke-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 0)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox left pixel = %#v, want red-dominant stroke", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-stroke objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}

// --- Consolidated from nested_use_context_paint_skew_reflection_render_test.go ---
func TestNestedUseContextFillGradientPreservesSkewedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="1" y1="0" x2="9" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(1 1) skewX(30)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("skewed gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("skewed gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesReflectedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) scale(-1 1)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	reflectedStart := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	reflectedEnd := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if reflectedStart.R <= reflectedStart.B || reflectedStart.A < 180 {
		t.Fatalf("reflected gradient start = %#v, want red-dominant", reflectedStart)
	}
	if reflectedEnd.B <= reflectedEnd.R || reflectedEnd.A < 180 {
		t.Fatalf("reflected gradient end = %#v, want blue-dominant", reflectedEnd)
	}
}

// --- Consolidated from nested_use_context_paint_transform_composition_render_test.go ---
// The context paint frame includes the referencing use transform and x/y placement.
func TestNestedUseContextFillGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"4\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" fill=\"context-fill\"/></g></defs>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" fill=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 4
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 { t.Fatalf("left pixel = %#v, want opaque red-dominant", left) }
	if right.B <= right.R || right.A < 240 { t.Fatalf("right pixel = %#v, want opaque blue-dominant", right) }
}

// context-stroke must compose the same transformed instance frame.
func TestNestedUseContextStrokeGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"5\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" stroke=\"context-stroke\"/></g></defs>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" stroke=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 5
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 { t.Fatalf("left stroke pixel = %#v, want red-dominant", left) }
	if right.B <= right.R || right.A < 200 { t.Fatalf("right stroke pixel = %#v, want blue-dominant", right) }
}

// --- Consolidated from nested_use_context_stroke_paint_server_coordinates_render_test.go ---
// context-stroke forwarded through a nested use must retain the original
// use-element userSpaceOnUse Gradient coordinate frame.
func TestNestedUseContextStrokeUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<linearGradient id="nested-use-context-stroke-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-stroke-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-wrapper">
				<use href="#nested-use-context-stroke-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-wrapper" stroke="url(#nested-use-context-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 200 {
		t.Fatalf("nested context-stroke userSpace Gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// The nested context-stroke Pattern phase is defined by the outer use
// context; the leaf's translation must not shift that phase.
func TestNestedUseContextStrokeUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="nested-use-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-stroke-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-pattern-wrapper">
				<use href="#nested-use-context-stroke-pattern-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-pattern-wrapper" stroke="url(#nested-use-context-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Outer-use x=5 is in the transparent phase; a leaf-relative shift
	// would incorrectly map it to the red stripe.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-stroke userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}

// Consolidated from nested_use_distinct_filter_offsets_test.go
func TestNestedUseInstancesKeepDistinctFilterOffsetsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="shift-right" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="2" dy="0"/>
			</filter>
			<filter id="shift-left" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="-2" dy="0"/>
			</filter>
			<rect id="right-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift-right)"/>
			<rect id="left-shape" width="10" height="10" fill="blue"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift-left)"/>
			<g id="right-wrapper"><use href="#right-shape"/></g>
			<g id="left-wrapper"><use href="#left-shape"/></g>
		</defs>
		<use href="#right-wrapper" x="2" y="3"/>
		<use href="#left-wrapper" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, tc := range []struct {
		point [2]int
		want  color.NRGBA
	}{
		{[2]int{5, 7}, color.NRGBA{R: 255, A: 255}},
		{[2]int{23, 7}, color.NRGBA{B: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B || got.A < 240 {
			t.Errorf("instance pixel %v = %#v, want color %#v with opaque alpha", tc.point, got, tc.want)
		}
	}

	for _, point := range [][2]int{{3, 7}, {9, 7}, {29, 7}, {16, 7}, {5, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("unshifted/masked/clipped/gap pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_mixed_transform_effects_test.go
func TestNestedUseTranslateRotateScaleKeepsEffectsAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="24">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(16 2) rotate(90) scale(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// With the transform list's composed mapping, local (2,4) lands at
	// device (12,6), inside the normalized left-half mask and clip.
	for _, point := range [][2]int{{12, 6}, {10, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("mixed-transform nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	// The local right half is excluded after the complete transform, and
	// samples outside the transformed instance must remain transparent.
	for _, point := range [][2]int{{12, 16}, {12, 20}, {3, 6}, {20, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("mixed-transform nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestNestedUseRotateSkewScaleKeepsEffectsAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24" viewBox="0 0 32 24">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="32" height="24">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(8 2) rotate(90) skewX(20) scale(1.5 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Sample points are chosen within the transformed local left half;
	// the corresponding right-half and exterior samples must be clear.
	for _, point := range [][2]int{{5, 7}, {2, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("rotate/skew/scale nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{-1, 7}, {18, 7}, {5, 20}, {30, 10}} {
		if point[0] < 0 || point[0] >= opts.Width || point[1] < 0 || point[1] >= opts.Height {
			continue
		}
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotate/skew/scale nested-use outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_overlapping_opacity_isolation_test.go
func TestOverlappingNestedUseInstancesIsolateEffectsAndOpacity(t *testing.T) {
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
		<use href="#effect-wrapper" x="4" y="3" opacity="0.5"/>
		<use href="#effect-wrapper" x="6" y="3" opacity="0.25"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checkAlpha := func(point [2]int, min, max uint8) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 {
			t.Errorf("pixel %v = %#v, want red", point, got)
		}
		if got.A < min || got.A > max {
			t.Errorf("pixel %v alpha = %d, want [%d,%d]", point, got.A, min, max)
		}
	}

	// First-only: 0.5; overlap: 0.5 + 0.25*(1-0.5) = 0.625;
	// second-only: 0.25. These distinct values expose cross-instance
	// intermediate-surface or opacity reuse.
	checkAlpha([2]int{5, 7}, 120, 136)
	checkAlpha([2]int{7, 7}, 150, 168)
	checkAlpha([2]int{10, 7}, 55, 72)

	for _, point := range [][2]int{{12, 7}, {16, 7}, {2, 7}, {7, 14}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from nested_use_overlapping_shared_filter_mixed_inputs_test.go
func TestOverlappingNestedUseInstancesKeepMixedFilterInputsLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<filter id="shared-mixed-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0" result="expanded-alpha"/>
				<feComposite in="SourceGraphic" in2="expanded-alpha" operator="in"/>
			</filter>
			<g id="filtered-shape">
				<rect width="1" height="2" filter="url(#shared-mixed-inputs)"/>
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

	// The filter combines each instance's SourceGraphic with its own
	// morphology-derived SourceAlpha. The overlapping result must therefore
	// retain the normal blue-over-red composition without cross-instance RGB
	// or alpha contamination.
	got := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R < 75 || got.R > 95 ||
		got.G > 20 || got.B < 155 || got.B > 180 {
		t.Fatalf("mixed-input overlap pixel = %#v, want near (85,0,170,191)", got)
	}

	// The alpha dilation expands the output by one pixel on each horizontal
	// side, while the source color remains that of each individual instance.
	for _, point := range [][2]int{{3, 3}, {5, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A < 185 || pixel.A > 198 ||
			pixel.R < 75 || pixel.R > 95 || pixel.G > 20 ||
			pixel.B < 155 || pixel.B > 180 {
			t.Errorf("expanded mixed-input pixel %v = %#v, want same overlap blend", point, pixel)
		}
	}
	for _, point := range [][2]int{{2, 3}, {6, 3}, {4, 6}, {10, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("mixed-input output outside expected region at %v = %#v, want transparent", point, pixel)
		}
	}
}

// Consolidated from nested_use_skew_effects_test.go
func TestNestedUseSkewXKeepsFilterMaskClipAligned(t *testing.T) {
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
		<use href="#effect-wrapper" transform="translate(4 1) skewX(45)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device y=6, skewX(45) maps the local left half [0,5]
	// to x=[9,14], while the un-clipped target extends to x=19.
	for _, point := range [][2]int{{10, 6}, {12, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("skewX nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{16, 6}, {20, 6}, {3, 6}, {10, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("skewX nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestNestedUseSkewYKeepsFilterMaskClipAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="20" viewBox="0 0 16 20">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="20">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(1 1) skewY(45)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device x=3, the local left half maps to y=[4,14];
	// the target's un-clipped lower edge reaches y=14.
	for _, point := range [][2]int{{3, 6}, {3, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("skewY nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 15}, {3, 17}, {8, 6}, {3, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("skewY nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}


// L520 — a parent graphics transform, a nested SVG transform, and a
// non-zero-origin viewBox must compose identically when flattened onto the
// nested viewport. Exercise all three preserveAspectRatio modes.
func TestNestedSVGViewportTransformChainMatchesFlattenedTransform(t *testing.T) {
	tests := []struct {
		name, aspect string
	}{
		{name: "none", aspect: "none"},
		{name: "meet", aspect: "xMidYMid meet"},
		{name: "slice", aspect: "xMaxYMin slice"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nested := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="90" viewBox="0 0 100 90">
				<rect width="100" height="90" fill="#eeeeee"/>
				<g transform="translate(12 8) rotate(13)">
					<svg x="10" y="12" width="36" height="24" viewBox="5 7 12 8" preserveAspectRatio="%s" transform="scale(1.1 0.9)">
						<rect x="5" y="7" width="12" height="8" fill="#d02020"/>
						<path d="M5 7 L17 15" fill="none" stroke="#1020d0" stroke-width="0.5"/>
					</svg>
				</g>
			</svg>`, tc.aspect)
			flattened := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="90" viewBox="0 0 100 90">
				<rect width="100" height="90" fill="#eeeeee"/>
				<svg x="10" y="12" width="36" height="24" viewBox="5 7 12 8" preserveAspectRatio="%s" transform="translate(12 8) rotate(13) scale(1.1 0.9)">
					<rect x="5" y="7" width="12" height="8" fill="#d02020"/>
					<path d="M5 7 L17 15" fill="none" stroke="#1020d0" stroke-width="0.5"/>
				</svg>
			</svg>`, tc.aspect)
			opts := DefaultOptions()
			opts.Width, opts.Height = 200, 180
			got, err := Render([]byte(nested), opts)
			if err != nil {
				t.Fatalf("Render(nested): %v", err)
			}
			want, err := Render([]byte(flattened), opts)
			if err != nil {
				t.Fatalf("Render(flattened): %v", err)
			}
			if got.Bounds() != want.Bounds() {
				t.Fatalf("bounds differ: nested=%v flattened=%v", got.Bounds(), want.Bounds())
			}
			painted := 0
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
						t.Fatalf("pixel (%d,%d) differs: nested=%#v flattened=%#v", x, y, a, b)
					}
					if got.RGBAAt(x, y).A != 0 {
						painted++
					}
				}
			}
			if painted == 0 {
				t.Fatal("comparison rendered no visible pixels")
			}
		})
	}
}

// L520 — transforms on a nested viewport must not move or clip a sibling
// graphics element outside that viewport.
func TestNestedSVGViewportTransformDoesNotAffectSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
		<g transform="translate(9 4) rotate(8)">
			<svg x="10" y="10" width="24" height="18" viewBox="3 4 12 9" preserveAspectRatio="none" transform="scale(1.2 0.8)">
				<rect x="3" y="4" width="12" height="9" fill="#d02020"/>
			</svg>
		</g>
		<rect x="60" y="10" width="10" height="10" fill="#1020d0"/>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 60, Background: color.RGBA{R: 238, G: 238, B: 238, A: 255}})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if got := img.RGBAAt(64, 14); got != (color.RGBA{R: 16, G: 32, B: 208, A: 255}) {
		t.Fatalf("untransformed sibling pixel = %#v, want blue sibling", got)
	}
	if got := img.RGBAAt(55, 14); got != (color.RGBA{R: 238, G: 238, B: 238, A: 255}) {
		t.Fatalf("pixel outside sibling and nested viewport = %#v, want unchanged background", got)
	}
}


func TestNestedSVGViewportOverflowComputedClippingValues(t *testing.T) {
	svgNS := "http://www.w3.org/2000/svg"
	tests := []struct {
		name string
		value string
		want bool
	}{
		{"missing nested svg value uses viewport clipping default", "", true},
		{"hidden clips", "hidden", true},
		{"scroll clips without a scrolling UI", "scroll", true},
		{"visible does not clip", "visible", false},
		{"auto is visible without scrolling support", "auto", false},
		{"initial uses visible initial value", "initial", false},
		{"unset uses visible initial value", "unset", false},
		{"invalid value uses visible initial value", "not-a-value", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{}
			if tc.value != "" {
				attrs["overflow"] = tc.value
			}
			node := &svgNode{name: "svg", namespaceURI: svgNS, attrs: attrs}
			if got := nestedSVGViewportClipsOverflow(node); got != tc.want {
				t.Fatalf("nestedSVGViewportClipsOverflow(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}

	t.Run("CSS declaration overrides presentation attribute", func(t *testing.T) {
		node := &svgNode{name: "svg", namespaceURI: svgNS, attrs: map[string]string{
			"overflow": "hidden", "style": "overflow: visible",
		}}
		if got := nestedSVGViewportClipsOverflow(node); got {
			t.Fatal("CSS overflow: visible did not override presentation attribute")
		}
	})
}


// L943: a symbol instantiated through use must retain its own viewport
// overflow clipping after the symbol is promoted to an SVG instance viewport.
func TestSymbolUseInstanceViewportOverflowClipping(t *testing.T) {
	tests := []struct {
		name, overflow string
		wantOverflowPaint bool
	}{
		{name: "symbol hidden clips at its instance viewport", overflow: "hidden", wantOverflowPaint: false},
		{name: "symbol visible permits paint beyond its instance viewport", overflow: "visible", wantOverflowPaint: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<symbol id="icon" viewBox="0 0 4 4" overflow="` + tc.overflow + `">
						<rect x="3" y="1" width="3" height="2" fill="#ff0000"/>
					</symbol>
				</defs>
				<use href="#icon" x="2" y="1" width="4" height="4" transform="translate(1 0)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(symbol use): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if inside.A < 240 || inside.R < 220 || inside.G > 40 || inside.B > 40 {
				t.Fatalf("inside symbol viewport pixel = %#v, want opaque red", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(7, 2)).(color.NRGBA)
			if tc.wantOverflowPaint {
				if outside.A < 240 || outside.R < 220 || outside.G > 40 || outside.B > 40 {
					t.Fatalf("visible overflow pixel = %#v, want opaque red", outside)
				}
			} else if outside.A != 0 {
				t.Fatalf("hidden overflow pixel = %#v, want transparent", outside)
			}
		})
	}
}


// L951: a symbol promoted to an SVG instance viewport must apply its legacy
// clip property after use x/y, use transforms, and viewBox mapping are composed.
func TestSymbolUseInstanceLegacyClipProperty(t *testing.T) {
	tests := []struct {
		name, clip string
		points [][2]int
		wantPaint []bool
	}{
		{
			name: "rect clip is resolved in symbol viewBox coordinates",
			clip: `clip="rect(0, 2, 4, 0)"`,
			points: [][2]int{{5, 2}, {9, 2}, {3, 2}},
			wantPaint: []bool{true, false, false},
		},
		{
			name: "auto clip follows transformed symbol instance viewport",
			clip: `clip="auto"`,
			points: [][2]int{{5, 2}, {3, 2}, {12, 2}},
			wantPaint: []bool{true, false, false},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
				<defs>
					<symbol id="clipped" viewBox="0 0 4 4" overflow="visible" ` + tc.clip + `>
						<rect x="-1" y="0" width="6" height="4" fill="#ff0000"/>
					</symbol>
				</defs>
				<use href="#clipped" x="3" y="1" width="8" height="4" transform="translate(1 0)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 8})
			if err != nil {
				t.Fatalf("Render(symbol clip): %v", err)
			}
			for i, point := range tc.points {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				painted := got.A >= 240 && got.R >= 220 && got.G <= 40 && got.B <= 40
				if painted != tc.wantPaint[i] {
					t.Errorf("pixel %v = %#v, painted=%v, want painted=%v", point, got, painted, tc.wantPaint[i])
				}
			}
		})
	}
}
