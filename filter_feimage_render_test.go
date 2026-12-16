package svg2image

import (
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"strconv"
	"strings"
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

// Consolidated feImage embedded SVG, nested SVG, and fragment reference coverage.
func TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#00cc00"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURI() error = %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("decoded image=%T release=%v, want image and release callback", img, release != nil)
	}
	got := color.NRGBAModel.Convert(img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2)).(color.NRGBA)
	if got.G < 190 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("embedded SVG pixel = %#v, want opaque green", got)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 {
		t.Fatalf("source accounting after decode: bytes=%d depth=%d", budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth)
	}
	if budget.usedPixels == 0 {
		t.Fatal("embedded SVG raster did not reserve temporary pixels")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestValidateFilterImageDataURIAcceptsEmbeddedSVGDocument(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1" fill="red"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	if err := validateFilterImageDataURI(uri); err != nil {
		t.Fatalf("validateFilterImageDataURI() rejected embedded SVG: %v", err)
	}
}

func TestValidateFilterImageDataURIRejectsNestedImageInEmbeddedSVG(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,AA==" width="1" height="1"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	err := validateFilterImageDataURI(uri)
	if err == nil || !strings.Contains(err.Error(), "nested image references are disabled") {
		t.Fatalf("validateFilterImageDataURI() error = %v, want nested image rejection", err)
	}
}

func TestRenderFeImageWithEmbeddedSVGDataURI(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#0066ff"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><filter id="f" x="0" y="0" width="4" height="4" filterUnits="userSpaceOnUse">
			<feImage href="` + uri + `" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
		</filter></defs>
		<rect width="4" height="4" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() with embedded SVG feImage: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 20 || got.G > 120 || got.A < 240 {
		t.Fatalf("rendered feImage pixel = %#v, want opaque blue", got)
	}
}

func TestDecodeFilterImageDataURIUsesPrimitiveRegionForSVGWithoutIntrinsicRatio(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="purple"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURIForRegion(uri, budget, 8, 4)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURIForRegion() error = %v", err)
	}
	defer release()
	bounds := img.Bounds()
	if bounds.Dx() != 1024 || bounds.Dy() != 512 {
		t.Fatalf("embedded SVG raster bounds = %v, want 1024x512 from 8x4 primitive region", bounds)
	}
}

func TestDecodeFilterImageDataURIKeepsIntrinsicSVGAspectRatio(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 3 2"><rect width="100%" height="100%" fill="orange"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	img, release, err := decodeFilterImageDataURIForRegion(uri, &temporarySurfaceBudget{}, 8, 4)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURIForRegion() error = %v", err)
	}
	defer release()
	if got := img.Bounds(); got.Dx() != 1024 || got.Dy() != 683 {
		t.Fatalf("intrinsic SVG raster bounds = %v, want approximately 3:2 (1024x683)", got)
	}
}

func TestRenderFeImageWithoutIntrinsicRatioUsesPrimitiveRegion(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#0066ff"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><filter id="f" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
			<feImage href="` + uri + `" x="0" y="0" width="8" height="4" preserveAspectRatio="none"/>
		</filter></defs>
		<rect width="8" height="4" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() with intrinsic-ratio-free feImage SVG: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 20 || got.G > 120 || got.A < 240 {
		t.Fatalf("rendered feImage pixel = %#v, want opaque blue", got)
	}
}

func TestDrawFilterRasterPreserveAspectRatioModes(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.NRGBA{R: 255, A: 255})
	source.Set(1, 0, color.NRGBA{G: 255, A: 255})

	tests := []struct {
		name       string
		preserve   string
		check      func(*testing.T, *image.RGBA)
	}{
		{
			name: "default meet centers and leaves transparent letterbox",
			preserve: "",
			check: func(t *testing.T, got *image.RGBA) {
				assertPixel := func(x, y int, want color.NRGBA) {
					t.Helper()
					pixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					if pixel != want { t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, pixel, want) }
				}
				assertPixel(0, 0, color.NRGBA{})
				assertPixel(0, 1, color.NRGBA{R: 255, A: 255})
				assertPixel(3, 1, color.NRGBA{G: 255, A: 255})
				assertPixel(0, 3, color.NRGBA{})
			},
		},
		{
			name: "slice fills and crops horizontally",
			preserve: "xMidYMid slice",
			check: func(t *testing.T, got *image.RGBA) {
				left := color.NRGBAModel.Convert(got.At(0, 1)).(color.NRGBA)
				right := color.NRGBAModel.Convert(got.At(3, 1)).(color.NRGBA)
				if left.R != 255 || left.A != 255 || right.G != 255 || right.A != 255 {
					t.Fatalf("slice edge pixels = %#v and %#v, want red and green", left, right)
				}
			},
		},
		{
			name: "none stretches independently",
			preserve: "none",
			check: func(t *testing.T, got *image.RGBA) {
				for y := 0; y < 4; y++ {
					left := color.NRGBAModel.Convert(got.At(0, y)).(color.NRGBA)
					right := color.NRGBAModel.Convert(got.At(3, y)).(color.NRGBA)
					if left.R != 255 || right.G != 255 || left.A != 255 || right.A != 255 {
						t.Fatalf("none mode row %d edge pixels = %#v and %#v", y, left, right)
					}
				}
			},
		},
		{
			name: "xMinYMin meet anchors content at region origin",
			preserve: "xMinYMin meet",
			check: func(t *testing.T, got *image.RGBA) {
				top := color.NRGBAModel.Convert(got.At(0, 0)).(color.NRGBA)
				bottom := color.NRGBAModel.Convert(got.At(0, 3)).(color.NRGBA)
				if top.R != 255 || top.A != 255 || bottom.A != 0 {
					t.Fatalf("aligned meet pixels = %#v and %#v, want content at top and transparent bottom", top, bottom)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			if err := drawFilterRaster(dst, source, dst.Bounds(), tt.preserve); err != nil {
				t.Fatalf("drawFilterRaster() error = %v", err)
			}
			tt.check(t, dst)
		})
	}
}

func TestDrawFilterRasterRejectsInvalidPreserveAspectRatio(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	for _, value := range []string{"", "xMidYMid unknown", "xBogusYMid meet", "none meet extra", "defer"} {
		if value == "" { continue } // Empty means the SVG default.
		t.Run(value, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			if err := drawFilterRaster(dst, source, dst.Bounds(), value); err == nil {
				t.Fatalf("drawFilterRaster(..., %q) unexpectedly succeeded", value)
			}
		})
	}
}

func TestDrawFilterRasterOffsetsAndClipsPrimitiveSubregion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 6, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 6; x++ {
			dst.Set(x, y, color.NRGBA{G: 180, A: 255})
		}
	}
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.NRGBA{R: 255, A: 255})
	src.Set(1, 0, color.NRGBA{B: 255, A: 255})

	// The requested subregion extends past the right and bottom of dst.
	// Rendering must be clipped to dst and must not clear pixels outside it.
	region := image.Rect(2, 1, 8, 7)
	if err := drawFilterRaster(dst, src, region, "none"); err != nil {
		t.Fatalf("drawFilterRaster() error = %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want) }
	}
	assert(0, 0, color.NRGBA{G: 180, A: 255})
	assert(1, 2, color.NRGBA{G: 180, A: 255})
	assert(2, 1, color.NRGBA{R: 255, A: 255})
	assert(4, 1, color.NRGBA{B: 255, A: 255})
	assert(5, 4, color.NRGBA{B: 255, A: 255})
}

func TestDrawFilterRasterClearsOnlyOffsetPrimitiveSubregion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 7, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			dst.Set(x, y, color.NRGBA{R: 220, G: 30, A: 255})
		}
	}
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.NRGBA{B: 255, A: 255})
	src.Set(1, 0, color.NRGBA{B: 255, A: 255})
	region := image.Rect(3, 2, 5, 4)
	if err := drawFilterRaster(dst, src, region, "xMidYMid meet"); err != nil {
		t.Fatalf("drawFilterRaster() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(3, 2)).(color.NRGBA)
	if inside.B != 255 || inside.A != 255 {
		t.Fatalf("inside pixel = %#v, want opaque blue", inside)
	}
	for _, point := range []image.Point{{0, 0}, {2, 2}, {5, 2}, {3, 4}, {6, 5}} {
		got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
		if got != (color.NRGBA{R: 220, G: 30, A: 255}) {
			t.Fatalf("outside pixel %v = %#v, want original destination color", point, got)
		}
	}
}

func TestDrawFilterRasterEmptyAndZeroAreaRegionsAreNoOps(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.NRGBA{B: 255, A: 255})
	for _, region := range []image.Rectangle{
		image.Rect(2, 2, 2, 4),
		image.Rect(8, 8, 10, 10),
	} {
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		dst.Set(1, 1, color.NRGBA{R: 200, A: 255})
		if err := drawFilterRaster(dst, src, region, "xMidYMid meet"); err != nil {
			t.Fatalf("drawFilterRaster(%v) error = %v", region, err)
		}
		got := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
		if got != (color.NRGBA{R: 200, A: 255}) {
			t.Fatalf("destination changed for empty region %v: %#v", region, got)
		}
	}
}

func TestRenderFeImagePrimitiveRegionUsesObjectBoundingBoxPercentages(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect x="0" y="0" width="1" height="1" fill="red"/>
		<rect x="1" y="0" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs><filter id="f" x="0" y="0" width="10" height="6"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="25%" y="0%" width="50%" height="100%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() with objectBoundingBox feImage subregion: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	assert(3, 1, color.NRGBA{R: 255, A: 255})
	assert(4, 1, color.NRGBA{B: 255, A: 255})
	assert(3, 2, color.NRGBA{R: 255, A: 255})
	assert(4, 2, color.NRGBA{B: 255, A: 255})
	assert(2, 1, color.NRGBA{})
	assert(5, 1, color.NRGBA{})
	assert(3, 0, color.NRGBA{})
	assert(3, 3, color.NRGBA{})
}

// --- Consolidated from filter_feimage_nested_svg_omitted_dimensions_render_test.go ---
// When a referenced nested SVG omits width and height, its viewport defaults
// to the containing viewport rather than collapsing to an empty surface.
func TestFeImageReferencedNestedSVGOmittedDimensionsUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" viewBox="0 0 12 10" preserveAspectRatio="none">
				<rect x="0" y="0" width="12" height="10" fill="teal"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="0" y="0" width="12" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	teal := color.NRGBA{G: 128, B: 128, A: 255}
	for _, point := range [][2]int{{0, 0}, {6, 5}, {11, 9}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != teal {
			t.Errorf("omitted-dimension nested SVG pixel at %v = %#v, want %#v", point, got, teal)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_overflow_render_test.go ---
// The referenced SVG fragment's viewport overflow policy must be preserved
// when feImage renders the fragment into its primitive surface.
func TestFeImageReferencedNestedSVGClipsOverflowByDefault(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	for _, point := range [][2]int{{3, 3}, {8, 6}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != red {
			t.Errorf("inside nested SVG viewport at %v = %#v, want %#v", point, got, red)
		}
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("outside nested SVG viewport at %v = %#v, want transparent", point, got)
		}
	}
}

// overflow=visible on the referenced nested SVG must allow its child to paint
// beyond the nested viewport, while remaining inside the feImage surface.
func TestFeImageReferencedNestedSVGOverflowVisible(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4" overflow="visible">
				<rect x="-2" y="-2" width="8" height="8" fill="blue"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.NRGBA{B: 255, A: 255}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != blue {
			t.Errorf("overflow-visible pixel at %v = %#v, want %#v", point, got, blue)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_percentage_viewport_render_test.go ---
// Percentage dimensions on a referenced nested SVG resolve against the
// containing SVG viewport, independently of the feImage primitive's size.
func TestFeImageReferencedNestedSVGPercentageViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="50%" height="50%"
				viewBox="0 0 6 5" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="5" fill="orange"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	orange := color.NRGBA{R: 255, G: 165, A: 255}
	// The nested SVG's 50% dimensions resolve to 6x5 user units. Its
	// viewBox therefore maps the full child rectangle without letterboxing.
	for _, point := range [][2]int{{3, 3}, {6, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != orange {
			t.Errorf("percentage nested viewport pixel at %v = %#v, want %#v", point, got, orange)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_transform_render_test.go ---
// The referenced nested SVG's transform must compose with the feImage
// placement transform rather than being discarded at the fragment boundary.
func TestFeImageReferencedNestedSVGTransformComposesWithPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4"
				transform="translate(1 0)">
				<rect x="0" y="0" width="4" height="4" fill="purple"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	purple := color.NRGBA{R: 128, B: 128, A: 255}
	for _, point := range [][2]int{{4, 4}, {5, 4}, {9, 7}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != purple {
			t.Errorf("transformed nested SVG pixel at %v = %#v, want %#v", point, got, purple)
		}
	}
	// Without the nested translate(1 0), this left-edge pixel would be
	// painted. Its transparency makes the transform observable.
	if got := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA); got.A != 0 {
		t.Fatalf("pixel before translated fragment = %#v, want transparent", got)
	}
}

// --- Consolidated from filter_feimage_nested_svg_viewport_render_test.go ---
// A referenced nested svg keeps its own viewBox and preserveAspectRatio
// mapping when feImage places it into the primitive's viewport.
func TestFeImageReferencedNestedSVGViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<svg id="fragment" x="0" y="0" width="8" height="8"
				viewBox="0 0 16 8" preserveAspectRatio="xMidYMid meet">
				<rect x="0" y="0" width="16" height="8" fill="lime"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="12" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.G < 200 || inside.R > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("nested SVG viewBox content pixel = %#v, want opaque lime", inside)
	}
	// A 2:1 viewBox fitted with meet into an 8x8 viewport leaves
	// two transparent rows above and below the 8x4 painted content.
	for _, point := range []image.Point{image.Pt(5, 2), image.Pt(5, 9)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG letterbox pixel at %v = %#v, want transparent", point, got)
		}
	}
}

// --- Consolidated from filter_feimage_fragment_uri_test.go ---
func TestSVGSameDocumentFragmentIDPercentDecodesUTF8(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#caf%C3%A9")
	if !ok {
		t.Fatal("expected percent-encoded fragment to be accepted")
	}
	if got != "café" {
		t.Fatalf("decoded fragment = %q, want %q", got, "café")
	}
}

func TestSVGSameDocumentFragmentIDPreservesPlus(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#icon+name")
	if !ok {
		t.Fatal("expected literal plus in fragment to be accepted")
	}
	if got != "icon+name" {
		t.Fatalf("decoded fragment = %q, want literal plus", got)
	}
}

func TestSVGSameDocumentFragmentIDRejectsInvalidReferences(t *testing.T) {
	for _, href := range []string{"", "#", "image.svg#icon", "#bad%2", "#bad%GG", "#bad%C3%28"} {
		t.Run(href, func(t *testing.T) {
			if got, ok := svgSameDocumentFragmentID(href); ok {
				t.Fatalf("accepted invalid fragment %q as %q", href, got)
			}
		})
	}
}

func TestValidateFilterImageReferenceCyclesPercentDecodesFragment(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	target := &svgNode{name: "g", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	ids := map[string]*svgNode{"café": target}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil {
		t.Fatal("expected percent-decoded self-reference to be detected as cyclic")
	}
}

func TestSVGDataURISchemeIsCaseInsensitive(t *testing.T) {
	for _, href := range []string{"data:image/png;base64,AA==", "DATA:image/png;base64,AA==", "Data:image/png;base64,AA=="} {
		if !isSVGDataURI(href) {
			t.Errorf("did not recognize data URI scheme in %q", href)
		}
	}
	if isSVGDataURI("datax:image/png;base64,AA==") {
		t.Fatal("recognized non-data URI scheme")
	}
}

// --- Consolidated from filter_feimage_reference_cleanup_test.go ---
func TestRenderFeImageFragmentReleasesSurfaceAndStackOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	wantErr := errors.New("injected nested feImage render failure")
	gotErr := renderFeImageFragment(surface, bounds, stack, "feImage:nested", release, func() error {
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after failed nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAndStackOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "injected nested feImage panic" {
				t.Fatalf("panic = %v, want injected nested feImage panic", got)
			}
		}()
		_ = renderFeImageFragment(surface, bounds, stack, "feImage:panic", release, func() error {
			panic("injected nested feImage panic")
		})
	}()
	if len(stack) != 0 {
		t.Fatalf("reference stack after panicking nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentKeepsSuccessfulSurfaceForFilterPipeline(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	if err := renderFeImageFragment(surface, bounds, stack, "feImage:success", release, func() error {
		return nil
	}); err != nil {
		t.Fatalf("successful nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after successful nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 6 {
		t.Fatalf("temporary pixels after successful nested render = %d, want 6 until pipeline release", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after pipeline release = %d, want 0", budget.usedPixels)
	}
}

// --- Consolidated from filter_feimage_reference_depth_test.go ---
// The preflight walk must apply one combined depth budget to a same-document
// feImage chain, rejecting the first reference beyond the configured limit.
func TestFeImageReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			source.WriteString(`<feImage href="#fragment-`)
			source.WriteString(strconv.Itoa(i + 1))
			source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after %d nested fragment references", err, maxSVGReferenceDepth)
	}
}

 
// feImage and use references share one depth budget during the filter
// preflight walk. Alternating the mechanisms must not reset that budget.
func TestMixedFeImageUseReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="mixed-fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			if i%2 == 0 {
				source.WriteString(`<use href="#mixed-fragment-`)
			} else {
				source.WriteString(`<feImage href="#mixed-fragment-`)
			}
			source.WriteString(strconv.Itoa(i + 1))
			if i%2 == 0 {
				source.WriteString(`"/>`)
			} else {
				source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
			}
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="mixed-depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after mixed reference chain exceeds depth %d", err, maxSVGReferenceDepth)
	}
}


// A chain containing exactly the configured number of active references is
// valid. Exercise the preflight walker directly to isolate its boundary from
// subsequent rendering of the referenced content.
func TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		id := "mixed-boundary-" + strconv.Itoa(i)
		fragment := &svgNode{name: "g", attrs: map[string]string{"id": id}}
		if i+1 < maxSVGReferenceDepth {
			nextID := "mixed-boundary-" + strconv.Itoa(i+1)
			if i%2 == 0 {
				fragment.children = []*svgNode{{name: "use", attrs: map[string]string{"href": "#" + nextID}}}
			} else {
				fragment.children = []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#" + nextID}}}
			}
		} else {
			fragment.children = []*svgNode{{name: "rect", attrs: map[string]string{}}}
		}
		ids[id] = fragment
	}

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "mixed-boundary-filter"},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{"href": "#mixed-boundary-0"},
		}},
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("validateFilterImageReferenceCycles() error = %v, want success at exact depth %d", err, maxSVGReferenceDepth)
	}
}


// The exact-boundary chain must also survive the complete public rendering
// path, not merely the preflight validator.
func TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="mixed-render-boundary-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i+1 < maxSVGReferenceDepth {
			if i%2 == 0 {
				source.WriteString(`<use href="#mixed-render-boundary-`)
			} else {
				source.WriteString(`<feImage href="#mixed-render-boundary-`)
			}
			source.WriteString(strconv.Itoa(i + 1))
			if i%2 == 0 {
				source.WriteString(`"/>`)
			} else {
				source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
			}
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="mixed-render-boundary-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-render-boundary-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-render-boundary-filter)"/></svg>`)

	if _, err := Render([]byte(source.String()), Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() error = %v, want success at exact mixed reference depth %d", err, maxSVGReferenceDepth)
	}
}

// --- Consolidated from filter_feimage_reference_stack_test.go ---
func TestRenderWithSVGReferenceStackCleansUpAfterError(t *testing.T) {
	stack := make(map[string]bool)
	wantErr := errors.New("nested fragment render failed")

	err := renderWithSVGReferenceStack(stack, "fragment", func() error {
		if !stack["fragment"] {
			t.Fatal("reference key is not active during nested render")
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderWithSVGReferenceStack() error = %v, want %v", err, wantErr)
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}

func TestRenderWithSVGReferenceStackCleansUpAfterPanic(t *testing.T) {
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "nested fragment panic" {
				t.Fatalf("panic = %v, want nested fragment panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "fragment", func() error {
			panic("nested fragment panic")
		})
	}()
	if stack["fragment"] {
		t.Fatal("reference key remained active after panic")
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAfterRenderError(t *testing.T) {
	stack := make(map[string]bool)
	out := image.NewRGBA(image.Rect(0, 0, 2, 2))
	wantErr := errors.New("nested fragment render failed")
	released := false

	err := renderFeImageFragment(out, out.Bounds(), stack, "fragment", func() {
		released = true
	}, func() error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderFeImageFragment() error = %v, want %v", err, wantErr)
	}
	if !released {
		t.Fatal("temporary surface was not released after render error")
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}


func TestRenderRecoversAfterNestedFeImageRenderError(t *testing.T) {
	broken := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<g id="broken-fragment"><svg width="4" height="4" transform="translate(invalid)"><rect width="4" height="4" fill="red"/></svg></g>
			<filter id="broken-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#broken-fragment" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" filter="url(#broken-filter)"/>
	</svg>`)
	if _, err := Render(broken, Options{Width: 4, Height: 4}); err == nil {
		t.Fatal("Render() error = nil, want nested feImage transform error")
	}

	valid := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect width="4" height="4" fill="red"/></svg>`)
	img, err := Render(valid, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() after nested feImage error failed: %v", err)
	}
	if got, want := img.RGBAAt(2, 2), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("pixel after recovery = %#v, want %#v", got, want)
	}
}

// --- Consolidated from filter_feimage_repeated_fragment_render_test.go ---
// Reusing the same same-document fragment in sibling feImage primitives is
// acyclic. The first fragment render must release its active-reference entry
// before the second primitive resolves the same target.
func TestFeImageAllowsRepeatedAcyclicFragmentReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<rect id="shared-fragment" x="0" y="0" width="4" height="4" fill="lime"/>
			<filter id="repeat-filter" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
				<feImage href="#shared-fragment" x="0" y="0" width="4" height="4" result="left"/>
				<feImage href="#shared-fragment" x="4" y="0" width="4" height="4" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="none" filter="url(#repeat-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	lime := color.NRGBA{G: 255, A: 255}
	for _, point := range [][2]int{{1, 1}, {6, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != lime {
			t.Errorf("repeated feImage fragment pixel at %v = %#v, want %#v", point, got, lime)
		}
	}
}
