package svg2image

import (
	"encoding/base64"
	"image"
	"image/color"
	"strings"
	"testing"
)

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

