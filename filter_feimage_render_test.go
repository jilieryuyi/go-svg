package svg2image

import (
	"encoding/base64"
	"image"
	"image/color"
	"testing"
)

// --- Consolidated from filter_feimage_context_paint_render_test.go ---
// A feImage fragment rendered from inside a use instance must retain the
// instance's context paint. The referenced fragment's context-fill is not
// resolved against its original defs ancestry.
func TestFeImageFragmentPreservesNestedUseContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<rect id="context-source" x="0" y="0" width="4" height="4" fill="context-fill"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 2), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("feImage context-fill pixel at %v = %#v, want opaque red", point, got)
		}
	}
}

package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// context-stroke must cross both the filter/feImage fragment boundary and a
// nested use instance, just as context-fill does.
func TestFeImageFragmentPreservesNestedUseContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<rect id="context-source" x="1" y="1" width="3" height="3" fill="none"
				stroke="context-stroke" stroke-width="2"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="6" height="5" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" stroke="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 3), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
			t.Errorf("feImage context-stroke pixel at %v = %#v, want opaque blue", point, got)
		}
	}
}

// --- Consolidated from filter_feimage_object_bbox_nonuniform_scale_render_test.go ---
// Non-uniform scaling must transform the object box and its expanded
// feImage primitive region independently on each axis.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnNonUniformlyScaledTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs><filter id="f" x="0" y="0" width="12" height="4"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(2 0 0 0.5 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render() non-uniformly scaled out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Before the target transform the primitive box is [1,7]x[0,5].
	// Scaling by (2, 0.5) maps it to [2,14]x[0,2.5], clipped by
	// the filter region to the output viewport [0,12]x[0,4].
	assert(3, 1, red)
	assert(6, 1, red)
	assert(9, 1, blue)
	assert(11, 1, blue)
	assert(1, 1, color.NRGBA{})
	assert(6, 3, color.NRGBA{})
	assert(11, 3, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_out_of_range_test.go ---
// Object-bounding-box coordinates are fractions, not clamped unit-interval
// values. Negative offsets and extents greater than 100% remain meaningful;
// the resulting primitive region is clipped only by the filter region.
func TestRenderFeImageObjectBoundingBoxPercentagesOutsideUnitInterval(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect x="0" y="0" width="1" height="1" fill="red"/>
		<rect x="1" y="0" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs><filter id="f" x="0" y="0" width="10" height="6"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() with out-of-range objectBoundingBox feImage percentages: %v", err)
	}

	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Target bbox [2,6]x[1,3] maps the primitive to [1,7]x[0,5].
	// The two source halves therefore occupy [1,4) and [4,7).
	assert(1, 0, red)
	assert(3, 2, red)
	assert(4, 2, blue)
	assert(6, 4, blue)
	assert(0, 2, color.NRGBA{})
	assert(7, 2, color.NRGBA{})
	assert(3, 5, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_rotated_render_test.go ---
// Exercise the public renderer with an out-of-range objectBoundingBox
// feImage region on a rotated target. This complements the geometry-only
// affine tests by checking the final source pixels and transparent bounds.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnRotatedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs><filter id="f" x="0" y="0" width="12" height="10"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(0 1 -1 0 10 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render() rotated out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Rotated target bounds are [7,9]x[2,6]. The expanded primitive
	// region is [6.5,9.5]x[0,8], with the source split at x=8.
	assert(7, 1, red)
	assert(7, 7, red)
	assert(8, 4, blue)
	assert(9, 7, blue)
	assert(5, 4, color.NRGBA{})
	assert(10, 4, color.NRGBA{})
	assert(8, 8, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_skew_render_test.go ---
// A skewed target must carry the out-of-range objectBoundingBox primitive
// region through the same affine transform as the target's object box.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnSkewedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs><filter id="f" x="0" y="0" width="12" height="8"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(1 0 0.5 1 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() skewed out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// In user space the expanded primitive box is [1,7]x[0,5].
	// The skew maps (x,y) to (x+0.5*y,y); sample well inside each
	// transformed source half and outside the transformed region.
	assert(2, 1, red)
	assert(4, 1, red)
	assert(6, 1, blue)
	assert(7, 2, blue)
	assert(3, 3, red)
	assert(7, 3, blue)
	assert(0, 2, color.NRGBA{})
	assert(10, 2, color.NRGBA{})
	assert(5, 6, color.NRGBA{})
}
