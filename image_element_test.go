package svg2image

import (
	"bytes"
	"encoding/base64"
	"errors"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/url"
	"strings"
	"testing"
)

// Consolidated from image_element_test.go
func embeddedPNG(t *testing.T) string {
	return embeddedPNGWithDimensions(t, 2, 2)
}

func embeddedPNGWithDimensions(t *testing.T, width, height int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.NRGBA{R:220, G:30, B:40, A:255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil { t.Fatal(err) }
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestRenderEmbeddedImageDataURI(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10"><image x="0" y="0" width="10" height="10" href="`+embeddedPNG(t)+`" /></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=10,10
	img,err:=Render(svg,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.R<200 || got.G>60 || got.B>70 || got.A<240 { t.Fatalf("unexpected embedded image pixel: %#v",got) }
}

func TestRejectExternalImageReference(t *testing.T) {
	svg:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><image href="https://example.invalid/image.png" width="4" height="4"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=4,4
	_,err:=Render(svg,opts)
	if err==nil || !strings.Contains(err.Error(),"external SVG image references are not supported") { t.Fatalf("expected explicit external-reference error, got %v",err) }
}


func TestEmbeddedImagesShareTemporaryPixelBudget(t *testing.T) {
	uri := embeddedPNG(t)
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 3}
	_, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if err == nil {
		release()
		t.Fatal("expected aggregate temporary pixel budget to reject embedded image")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("used pixels after rejected decode = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-3)
	}
}

func TestEmbeddedImageDecodeReleasesTemporaryPixelBudget(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(embeddedPNG(t), budget, 1, 1)
	if err != nil { t.Fatal(err) }
	if img == nil { t.Fatal("decoded image is nil") }
	if budget.usedPixels != 4 { t.Fatalf("reserved pixels = %d, want 4", budget.usedPixels) }
	release()
	if budget.usedPixels != 0 { t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels) }
}

func TestDrawSVGImageClampsHugeFiniteBoundsBeforeIntegerConversion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	n := &svgNode{attrs: map[string]string{
		"href": embeddedPNG(t),
		"width": "2",
		"height": "2",
	}}
	m := matrix{a: 1e200, d: 1e200}
	if err := drawSVGImage(dst, n, m, 1, &temporarySurfaceBudget{}); err != nil {
		t.Fatalf("drawSVGImage with large finite transform: %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
	if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
		t.Fatalf("large finite transform did not cover destination: %#v", got)
	}
}

func TestDrawSVGImageRejectsNonFiniteTransformedBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	n := &svgNode{attrs: map[string]string{
		"href": embeddedPNG(t),
		"x": "1e308",
		"width": "1e308",
		"height": "2",
		"preserveAspectRatio": "none",
	}}
	err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{})
	if err == nil || !strings.Contains(err.Error(), "non-finite bounds") {
		t.Fatalf("drawSVGImage error = %v, want non-finite bounds error", err)
	}
}

func TestDrawSVGImageRejectsInvalidPreserveAspectRatio(t *testing.T) {
	for _, value := range []string{
		"", "   ", "middle", "xMidYCenter", "xMidYMid stretch",
		"xMidYMid meet slice", "defer", "defer none meet", "defer xMidYMid meet",
	} {
		t.Run(value, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			n := &svgNode{attrs: map[string]string{
				"href": embeddedPNG(t),
				"width": "2",
				"height": "2",
				"preserveAspectRatio": value,
			}}
			if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err == nil {
				t.Fatalf("drawSVGImage accepted invalid preserveAspectRatio %q", value)
			}
		})
	}
}

func TestDrawSVGImagePreserveAspectRatioHorizontalAlignment(t *testing.T) {
	tests := []struct {
		name string
		align string
		start int
	}{
		{name: "xMin", align: "xMinYMid", start: 0},
		{name: "xMid", align: "xMidYMid", start: 1},
		{name: "xMax", align: "xMaxYMid", start: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
			n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
				"href": embeddedPNG(t),
				"width": "4",
				"height": "2",
				"preserveAspectRatio": tt.align + " meet",
			}}
			if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
				t.Fatalf("drawSVGImage: %v", err)
			}
			for x := 0; x < 4; x++ {
				got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
				if x >= tt.start && x < tt.start+2 {
					if got.A == 0 {
						t.Errorf("pixel (%d,0) is transparent inside aligned image", x)
					}
				} else if got.A != 0 {
					t.Errorf("pixel (%d,0) = %#v, want transparent outside aligned image", x, got)
				}
			}
		})
	}
}

func TestDrawSVGImagePreserveAspectRatioNoneStretchesToViewport(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"href": embeddedPNG(t),
		"width": "4",
		"height": "2",
		"preserveAspectRatio": "none",
	}}
	if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
		t.Fatalf("drawSVGImage: %v", err)
	}
	for x := 0; x < 4; x++ {
		if got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA); got.A == 0 {
			t.Errorf("pixel (%d,0) is transparent; none should stretch across viewport", x)
		}
	}
}

func TestDrawSVGImagePreserveAspectRatioVerticalAlignment(t *testing.T) {
	tests := []struct {
		name string
		align string
		start int
	}{
		{name: "YMin", align: "xMidYMin", start: 0},
		{name: "YMid", align: "xMidYMid", start: 1},
		{name: "YMax", align: "xMidYMax", start: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 4))
			n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
				"href": embeddedPNG(t),
				"width": "2",
				"height": "4",
				"preserveAspectRatio": tt.align + " meet",
			}}
			if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
				t.Fatalf("drawSVGImage: %v", err)
			}
			for y := 0; y < 4; y++ {
				got := color.NRGBAModel.Convert(dst.At(0, y)).(color.NRGBA)
				if y >= tt.start && y < tt.start+2 {
					if got.A == 0 {
						t.Errorf("pixel (0,%d) is transparent inside aligned image", y)
					}
				} else if got.A != 0 {
					t.Errorf("pixel (0,%d) = %#v, want transparent outside aligned image", y, got)
				}
			}
		})
	}
}

func TestDrawSVGImagePreserveAspectRatioSliceCropsSourceCenter(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	src.Set(0, 0, color.NRGBA{R: 255, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	src.SetNRGBA(0, 1, color.NRGBA{B: 255, A: 255})
	src.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"href": uri, "width": "4", "height": "2",
		"preserveAspectRatio": "xMidYMid slice",
	}}
	if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
		t.Fatalf("drawSVGImage: %v", err)
	}

	// The square source is scaled to 4x4 and vertically cropped to its
	// center 4x2 viewport. At the left and right edges, horizontal sampling
	// clamps to the corresponding source edge while blending both rows.
	tests := []struct {
		x    int
		want color.NRGBA
	}{
		{x: 0, want: color.NRGBA{R: 191, B: 64, A: 255}},
		{x: 3, want: color.NRGBA{R: 64, G: 255, A: 255}},
	}
	for _, tt := range tests {
		got := color.NRGBAModel.Convert(dst.At(tt.x, 0)).(color.NRGBA)
		if got != tt.want {
			t.Errorf("pixel (%d,0) = %#v, want %#v", tt.x, got, tt.want)
		}
	}
}

func TestDrawSVGImagePreserveAspectRatioSliceCoversViewport(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"href": embeddedPNG(t),
		"width": "4",
		"height": "2",
		"preserveAspectRatio": "xMidYMid slice",
	}}
	if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
		t.Fatalf("drawSVGImage: %v", err)
	}
	for x := 0; x < 4; x++ {
		if got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA); got.A == 0 {
			t.Errorf("pixel (%d,0) is transparent; slice should cover viewport", x)
		}
	}
}


func TestBilinearImageColorRespectsNonZeroSourceBounds(t *testing.T) {
	src := image.NewNRGBA(image.Rect(5, 7, 7, 9))
	src.SetNRGBA(5, 7, color.NRGBA{R: 240, G: 10, B: 20, A: 255})
	src.SetNRGBA(6, 7, color.NRGBA{R: 20, G: 240, B: 30, A: 255})
	src.SetNRGBA(5, 8, color.NRGBA{R: 30, G: 40, B: 240, A: 255})
	src.SetNRGBA(6, 8, color.NRGBA{R: 230, G: 220, B: 10, A: 255})

	tests := []struct {
		name string
		x, y float64
		want color.NRGBA
	}{
		{name: "top-left pixel center", x: 5, y: 7, want: color.NRGBA{R: 240, G: 10, B: 20, A: 255}},
		{name: "top-right pixel center", x: 6, y: 7, want: color.NRGBA{R: 20, G: 240, B: 30, A: 255}},
		{name: "bottom-left pixel center", x: 5, y: 8, want: color.NRGBA{R: 30, G: 40, B: 240, A: 255}},
		{name: "bottom-right pixel center", x: 6, y: 8, want: color.NRGBA{R: 230, G: 220, B: 10, A: 255}},
		{name: "clamped before source", x: -100, y: -100, want: color.NRGBA{R: 240, G: 10, B: 20, A: 255}},
		{name: "clamped after source", x: 100, y: 100, want: color.NRGBA{R: 230, G: 220, B: 10, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(bilinearImageColor(src, tt.x, tt.y)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("bilinearImageColor(%v, %v) = %#v, want %#v", tt.x, tt.y, got, tt.want)
			}
		})
	}
}


func TestBilinearImageColorUsesNegativeBoundsOrigin(t *testing.T) {
	src := image.NewNRGBA(image.Rect(-13, -12, -10, -8))
	want := []color.NRGBA{
		{R: 5, G: 7, B: 11, A: 255},
		{R: 17, G: 19, B: 2, A: 255},
		{R: 23, G: 29, B: 31, A: 255},
		{R: 37, G: 41, B: 43, A: 255},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.SetNRGBA(-13+x, -12+y, want[y*2+x])
		}
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := color.NRGBAModel.Convert(bilinearImageColor(src, float64(-13+x), float64(-12+y))).(color.NRGBA)
			if got != want[y*2+x] {
				t.Errorf("bilinearImageColor at absolute coordinate (%d,%d), bounds %v = %#v, want %#v", -13+x, -12+y, src.Bounds(), got, want[y*2+x])
			}
		}
	}
}

func TestBilinearImageColorInterpolatesPremultipliedAlpha(t *testing.T) {
	src := image.NewNRGBA(image.Rect(4, 9, 6, 10))
	src.SetNRGBA(4, 9, color.NRGBA{R: 255, A: 255})
	src.SetNRGBA(5, 9, color.NRGBA{B: 255, A: 0})

	got := color.NRGBAModel.Convert(bilinearImageColor(src, 4.5, 9)).(color.NRGBA)
	want := color.NRGBA{R: 255, A: 128}
	if got != want {
		t.Fatalf("midpoint interpolation = %#v, want %#v (transparent RGB must not bleed)", got, want)
	}
}


func TestBilinearImageColorClampsExtremeCoordinatesSafely(t *testing.T) {
	src := image.NewNRGBA(image.Rect(5, 7, 7, 9))
	src.SetNRGBA(5, 7, color.NRGBA{R: 10, A: 255})
	src.SetNRGBA(6, 7, color.NRGBA{R: 20, A: 255})
	src.SetNRGBA(5, 8, color.NRGBA{R: 30, A: 255})
	src.SetNRGBA(6, 8, color.NRGBA{R: 40, A: 255})

	for _, tt := range []struct {
		name string
		x, y float64
		want color.NRGBA
	}{
		{name: "large negative", x: -1e300, y: -1e300, want: color.NRGBA{R: 10, A: 255}},
		{name: "large positive", x: 1e300, y: 1e300, want: color.NRGBA{R: 40, A: 255}},
		{name: "negative infinity x", x: math.Inf(-1), y: 7, want: color.NRGBA{R: 10, A: 255}},
		{name: "positive infinity x", x: math.Inf(1), y: 8, want: color.NRGBA{R: 40, A: 255}},
		{name: "negative infinity y", x: 6, y: math.Inf(-1), want: color.NRGBA{R: 20, A: 255}},
		{name: "positive infinity y", x: 5, y: math.Inf(1), want: color.NRGBA{R: 30, A: 255}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(bilinearImageColor(src, tt.x, tt.y)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("bilinearImageColor(%v, %v) = %#v, want %#v", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestBilinearImageColorHandlesEmptyBoundsAndNaN(t *testing.T) {
	empty := image.NewNRGBA(image.Rectangle{})
	if got := bilinearImageColor(empty, 0, 0); got != (color.RGBA{}) {
		t.Fatalf("empty image sample = %#v, want transparent", got)
	}

	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	for _, point := range [][2]float64{{math.NaN(), 0}, {0, math.NaN()}} {
		if got := bilinearImageColor(src, point[0], point[1]); got != (color.RGBA{}) {
			t.Fatalf("NaN sample at (%v,%v) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


func TestBilinearImageColorInterpolatesFourPixelNeighborhood(t *testing.T) {
	src := image.NewNRGBA(image.Rect(-3, 11, -1, 13))
	src.SetNRGBA(-3, 11, color.NRGBA{R: 0, G: 40, B: 80, A: 255})
	src.SetNRGBA(-2, 11, color.NRGBA{R: 80, G: 80, B: 80, A: 255})
	src.SetNRGBA(-3, 12, color.NRGBA{R: 160, G: 120, B: 80, A: 255})
	src.SetNRGBA(-2, 12, color.NRGBA{R: 240, G: 160, B: 80, A: 255})

	got := color.NRGBAModel.Convert(bilinearImageColor(src, -2.5, 11.5)).(color.NRGBA)
	want := color.NRGBA{R: 120, G: 100, B: 80, A: 255}
	if got != want {
		t.Fatalf("center interpolation = %#v, want %#v", got, want)
	}
}

func TestDrawSVGImageAppliesElementOpacityDuringCompositing(t *testing.T) {
	tests := []struct {
		name    string
		opacity float64
		want    color.NRGBA
	}{
		{name: "negative opacity clamps to transparent", opacity: -1, want: color.NRGBA{B: 255, A: 255}},
		{name: "transparent", opacity: 0, want: color.NRGBA{B: 255, A: 255}},
		{name: "half opacity", opacity: 0.5, want: color.NRGBA{R: 110, G: 15, B: 148, A: 255}},
		{name: "opaque", opacity: 1, want: color.NRGBA{R: 220, G: 30, B: 40, A: 255}},
		{name: "opacity above one clamps to opaque", opacity: 2, want: color.NRGBA{R: 220, G: 30, B: 40, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					dst.Set(x, y, color.NRGBA{B: 255, A: 255})
				}
			}
			n := &svgNode{attrs: map[string]string{
				"href":   embeddedPNG(t),
				"width":  "2",
				"height": "2",
			}}
			if err := drawSVGImage(dst, n, identity(), tt.opacity, &temporarySurfaceBudget{}); err != nil {
				t.Fatalf("drawSVGImage: %v", err)
			}
			got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("composited pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDrawSVGImageRejectsNaNOpacity(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	n := &svgNode{attrs: map[string]string{
		"href": embeddedPNG(t), "width": "2", "height": "2",
	}}
	if err := drawSVGImage(dst, n, identity(), math.NaN(), &temporarySurfaceBudget{}); err == nil {
		t.Fatal("drawSVGImage accepted NaN opacity")
	}
}


func TestEmbeddedImageDecodeValidatesTrailingBase64WithoutAllocatingPixels(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	uri := embeddedPNG(t) + "!"
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if release != nil {
		release()
	}
	if err == nil {
		t.Fatalf("decodeEmbeddedSVGImage accepted invalid trailing base64 data (image %v)", img)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
	}
}


func TestEmbeddedImageDecodeRejectsOversizedHeaderBeforePixelReservation(t *testing.T) {
	// A valid PNG IHDR is sufficient for DecodeConfig; no large pixel buffer
	// is needed to exercise the dimension guard.
	var pngHeader bytes.Buffer
	pngHeader.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	chunk := make([]byte, 4+4+13+4)
	binary.BigEndian.PutUint32(chunk[:4], 13)
	copy(chunk[4:8], "IHDR")
	binary.BigEndian.PutUint32(chunk[8:12], 8193)
	binary.BigEndian.PutUint32(chunk[12:16], 8192)
	chunk[16] = 8  // bit depth
	chunk[17] = 6  // RGBA
	chunk[18] = 0  // compression
	chunk[19] = 0  // filter
	chunk[20] = 0  // interlace
	binary.BigEndian.PutUint32(chunk[21:25], crc32.ChecksumIEEE(chunk[4:21]))
	pngHeader.Write(chunk)

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngHeader.Bytes())
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if release != nil {
		release()
	}
	if err == nil {
		t.Fatalf("oversized PNG dimensions accepted (image %v)", img)
	}
	if !strings.Contains(err.Error(), "64-megapixel decode limit") {
		t.Fatalf("error = %v, want 64-megapixel decode limit", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
	}
}


func TestEmbeddedImageDecodeReleasesPixelsWhenImageDataIsTruncated(t *testing.T) {
	var pngHeader bytes.Buffer
	pngHeader.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	chunk := make([]byte, 4+4+13+4)
	binary.BigEndian.PutUint32(chunk[:4], 13)
	copy(chunk[4:8], "IHDR")
	binary.BigEndian.PutUint32(chunk[8:12], 1)
	binary.BigEndian.PutUint32(chunk[12:16], 1)
	chunk[16] = 8 // bit depth
	chunk[17] = 6 // RGBA
	binary.BigEndian.PutUint32(chunk[21:25], crc32.ChecksumIEEE(chunk[4:21]))
	pngHeader.Write(chunk)

	// DecodeConfig can inspect IHDR, but Decode must reject the missing IDAT.
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngHeader.Bytes())
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if release != nil {
		release()
	}
	if err == nil {
		t.Fatalf("truncated PNG accepted (image %v)", img)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after failed decode = %d, want 0", budget.usedPixels)
	}
}


func TestEmbeddedImageDecodePassesDimensionLimitButExceedsTemporaryBudget(t *testing.T) {
	// A PNG header advertising exactly 64 megapixels. The dimensions are
	// within the per-image limit, but exceed the 16-megapixel temporary budget.
	var pngHeader bytes.Buffer
	pngHeader.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	chunk := make([]byte, 4+4+13+4)
	binary.BigEndian.PutUint32(chunk[:4], 13)
	copy(chunk[4:8], "IHDR")
	binary.BigEndian.PutUint32(chunk[8:12], 8192)
	binary.BigEndian.PutUint32(chunk[12:16], 8192)
	chunk[16] = 8 // bit depth
	chunk[17] = 6 // RGBA
	binary.BigEndian.PutUint32(chunk[21:25], crc32.ChecksumIEEE(chunk[4:21]))
	pngHeader.Write(chunk)

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngHeader.Bytes())
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if release != nil {
		release()
	}
	if err == nil {
		t.Fatalf("PNG without image data accepted (image %v)", img)
	}
	if strings.Contains(err.Error(), "64-megapixel decode limit") {
		t.Fatalf("exactly 64-megapixel image was rejected by dimension limit: %v", err)
	}
	if !strings.Contains(err.Error(), "temporary pixel budget") {
		t.Fatalf("error = %v, want temporary pixel budget exhaustion", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after rejected reservation = %d, want 0", budget.usedPixels)
	}
}

func TestEmbeddedImageDecodeRejectsNilTemporaryPixelBudget(t *testing.T) {
	img, release, err := decodeEmbeddedSVGImage(embeddedPNG(t), nil, 1, 1)
	if err == nil || !strings.Contains(err.Error(), "nil temporary surface budget") {
		t.Fatalf("decodeEmbeddedSVGImage error = %v, want nil budget error", err)
	}
	if img != nil {
		t.Fatalf("decodeEmbeddedSVGImage returned image %v with nil budget", img)
	}
	if release != nil {
		t.Fatal("decodeEmbeddedSVGImage returned a release callback with nil budget")
	}
}

func TestEmbeddedImageDecodeRejectsUnsupportedOrMismatchedMIME(t *testing.T) {
	uri := embeddedPNG(t)
	for _, tt := range []struct {
		name string
		uri  string
	}{
		{name: "unsupported MIME", uri: strings.Replace(uri, "data:image/png", "data:text/html", 1)},
		{name: "mismatched MIME", uri: strings.Replace(uri, "data:image/png", "data:image/jpeg", 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGImage(tt.uri, budget, 1, 1)
			if release != nil {
				release()
			}
			if err == nil {
				t.Fatalf("accepted MIME mismatch (image %v)", img)
			}
			if img != nil || budget.usedPixels != 0 {
				t.Fatalf("image = %v, reserved pixels = %d after rejection", img, budget.usedPixels)
			}
		})
	}
}


func TestEmbeddedImageDecodeAcceptsSecureEmbeddedSVG(t *testing.T) {
	markup := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"10\" viewBox=\"0 0 10 10\" preserveAspectRatio=\"xMidYMid meet\"><rect width=\"10\" height=\"10\" fill=\"#ff0000\"/></svg>"
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 20, 10)
	if err != nil { t.Fatalf("decodeEmbeddedSVGImage rejected secure SVG data URI: %v", err) }
	if img == nil || release == nil { t.Fatalf("decodeEmbeddedSVGImage returned image nil=%v and release nil=%v", img == nil, release == nil) }
	if img.Bounds().Dx() != 40 || img.Bounds().Dy() != 20 { t.Fatalf("embedded SVG raster bounds = %v, want 2x oversampled 2:1 40x20 working raster", img.Bounds()) }
	if got := color.RGBAModel.Convert(img.At(20, 10)).(color.RGBA); got.R != 255 || got.G != 0 || got.B != 0 || got.A == 0 { t.Fatalf("embedded SVG center pixel = %#v, want opaque red", got) }
	if got := color.RGBAModel.Convert(img.At(5, 10)).(color.RGBA); got.R != 255 || got.G != 0 || got.B != 0 || got.A == 0 { t.Fatalf("embedded SVG root preserveAspectRatio was not ignored: pixel = %#v, want opaque red", got) }
	release()
	if budget.usedEmbeddedSVGBytes != 0 || budget.usedPixels != 0 { t.Fatalf("resource budget leaked: bytes=%d pixels=%d", budget.usedEmbeddedSVGBytes, budget.usedPixels) }
}


func TestSVGIntrinsicAspectRatio(t *testing.T) {
	for _, tt := range []struct {
		name string
		attrs map[string]string
		want float64
		ok bool
	}{
		{name: "absolute dimensions take precedence", attrs: map[string]string{"width":"10cm", "height":"36pt", "viewBox":"0 0 100 100"}, want: (10*96/2.54)/(36*96/72), ok:true},
		{name: "viewBox supplies ratio when dimensions are percentages", attrs: map[string]string{"width":"100%", "height":"50%", "viewBox":"0 0 200 100"}, want:2, ok:true},
		{name: "viewBox supplies ratio when one dimension is missing", attrs: map[string]string{"width":"320", "viewBox":"0 0 4 3"}, want:4.0/3.0, ok:true},
		{name: "viewBox supplies ratio when dimension is auto", attrs: map[string]string{"width":"auto", "height":"80", "viewBox":"0 0 3 2"}, want:1.5, ok:true},
		{name: "zero intrinsic width falls back to viewBox ratio", attrs: map[string]string{"width":"0", "height":"80", "viewBox":"0 0 5 4"}, want:1.25, ok:true},
		{name: "zero intrinsic height falls back to viewBox ratio", attrs: map[string]string{"width":"80", "height":"0", "viewBox":"0 0 5 4"}, want:1.25, ok:true},
		{name: "negative intrinsic width falls back to viewBox ratio", attrs: map[string]string{"width":"-10", "height":"80", "viewBox":"0 0 5 4"}, want:1.25, ok:true},
		{name: "negative intrinsic height falls back to viewBox ratio", attrs: map[string]string{"width":"80", "height":"-10", "viewBox":"0 0 5 4"}, want:1.25, ok:true},
		{name: "invalid intrinsic dimensions fall back to viewBox ratio", attrs: map[string]string{"width":"not-a-length", "height":"80", "viewBox":"0 0 5 4"}, want:1.25, ok:true},
		{name: "invalid intrinsic dimensions without viewBox have no ratio", attrs: map[string]string{"width":"not-a-length", "height":"80"}, ok:false},
		{name: "zero intrinsic dimensions without viewBox have no ratio", attrs: map[string]string{"width":"0", "height":"80"}, ok:false},
		{name: "no intrinsic ratio without dimensions or viewBox", attrs: map[string]string{"width":"100%", "height":"50%"}, ok:false},
		{name: "zero viewBox extent has no ratio", attrs: map[string]string{"viewBox":"0 0 0 10"}, ok:false},
		{name: "negative viewBox extent has no ratio", attrs: map[string]string{"viewBox":"0 0 10 -1"}, ok:false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name:"svg", attrs:tt.attrs}
			got, ok := svgIntrinsicAspectRatio(root)
			if ok != tt.ok { t.Fatalf("svgIntrinsicAspectRatio ok = %v, want %v (ratio %v)", ok, tt.ok, got) }
			if tt.ok && math.Abs(got-tt.want) > 1e-12 { t.Fatalf("intrinsic aspect ratio = %.15g, want %.15g", got, tt.want) }
		})
	}
}

func TestSVGIntrinsicAspectRatioRejectsNilRoot(t *testing.T) {
	if ratio, ok := svgIntrinsicAspectRatio(nil); ok || ratio != 0 {
		t.Fatalf("svgIntrinsicAspectRatio(nil) = (%v, %v), want (0, false)", ratio, ok)
	}
}

func TestEmbeddedImageDecodeAcceptsMIMEParameters(t *testing.T) {
	uri := strings.Replace(embeddedPNG(t), "data:image/png;", "data:image/png;name=sample.png;", 1)
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if err != nil {
		t.Fatalf("decodeEmbeddedSVGImage rejected a valid MIME parameter: %v", err)
	}
	if img == nil {
		t.Fatal("decoded image is nil")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels)
	}
}

func TestEmbeddedImageDecodeAcceptsCaseInsensitiveDataURIComponents(t *testing.T) {
	uri := strings.Replace(embeddedPNG(t), "data:image/png;base64,", "DATA:IMAGE/PNG;name=sample.png;BASE64,", 1)
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if err != nil {
		t.Fatalf("decodeEmbeddedSVGImage rejected case-insensitive metadata: %v", err)
	}
	if img == nil {
		t.Fatal("decoded image is nil")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels)
	}
}

func TestEmbeddedImageDecodeRejectsMIMEFormatMismatchBeforeReservation(t *testing.T) {
	uri := embeddedPNG(t)
	for _, tt := range []struct {
		name string
		mime string
	}{
		{name: "PNG declared as JPEG", mime: "image/jpeg"},
		{name: "PNG declared as GIF", mime: "image/gif"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mismatchedURI := strings.Replace(uri, "image/png", tt.mime, 1)
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGImage(mismatchedURI, budget, 1, 1)
			if release != nil {
				release()
			}
			if err == nil || !strings.Contains(err.Error(), "does not match decoded format") {
				t.Fatalf("decodeEmbeddedSVGImage error = %v, want MIME/format mismatch", err)
			}
			if img != nil {
				t.Fatalf("decodeEmbeddedSVGImage returned image %v for mismatched MIME", img)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d after MIME mismatch, want 0", budget.usedPixels)
			}
		})
	}
}

func TestEmbeddedImageDecodeAcceptsJPEGAndGIFFormats(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.Set(x, y, color.NRGBA{R: 80, G: 120, B: 160, A: 255})
		}
	}

	for _, tt := range []struct {
		name      string
		mediaType string
		encode    func(*bytes.Buffer) error
	}{
		{
			name: "JPEG", mediaType: "image/jpeg",
			encode: func(buf *bytes.Buffer) error { return jpeg.Encode(buf, src, nil) },
		},
		{
			name: "GIF", mediaType: "image/gif",
			encode: func(buf *bytes.Buffer) error { return gif.Encode(buf, src, nil) },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var encoded bytes.Buffer
			if err := tt.encode(&encoded); err != nil {
				t.Fatalf("encode %s: %v", tt.name, err)
			}
			uri := "data:" + tt.mediaType + ";base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
			if err != nil {
				t.Fatalf("decodeEmbeddedSVGImage rejected valid %s: %v", tt.name, err)
			}
			if img == nil {
				t.Fatalf("decodeEmbeddedSVGImage returned nil image for %s", tt.name)
			}
			if budget.usedPixels != 4 {
				t.Fatalf("temporary pixel budget = %d, want 4", budget.usedPixels)
			}
			release()
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestSVGImageXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	uri := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="2" height="2" viewBox="0 0 2 2"><image legacy:href="` + uri + `" width="2" height="2"/></svg>`)
	img, err := Render(svg, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
		t.Fatalf("alternate-prefix XLink image pixel = %#v, want opaque red", got)
	}
}

func TestSVGImageForeignHrefCannotOverrideSVGHref(t *testing.T) {
	redURI := embeddedPNG(t)
	blue := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			blue.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, blue); err != nil {
		t.Fatalf("encode blue PNG: %v", err)
	}
	blueURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2" viewBox="0 0 2 2"><image href="` + blueURI + `" foreign:href="` + redURI + `" width="2" height="2"/></svg>`)
	img, err := Render(svg, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	if got.B < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("foreign href replaced SVG image source: %#v, want opaque blue", got)
	}
}


func TestDrawSVGImageNoneIgnoresMeetOrSlice(t *testing.T) {
	render := func(value string) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		n := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"href": embeddedPNG(t),
			"width": "4",
			"height": "2",
			"preserveAspectRatio": value,
		}}
		if err := drawSVGImage(dst, n, identity(), 1, &temporarySurfaceBudget{}); err != nil {
			t.Fatalf("drawSVGImage(%q) error = %v", value, err)
		}
		return dst
	}
	want := render("none")
	for _, value := range []string{"none meet", "none slice"} {
		got := render(value)
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("preserveAspectRatio=%q differs from none", value)
		}
	}
}


func TestDecodeEmbeddedSVGDocumentRejectsNestedImages(t *testing.T) {
	markup := "<svg xmlns=\"http://www.w3.org/2000/svg\"><image href=\"data:image/png;base64,AA==\" width=\"1\" height=\"1\"/></svg>"
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	img, release, err := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 10, 10)
	if err == nil || !strings.Contains(err.Error(), "nested image references are disabled") { t.Fatalf("error = %v, want nested image rejection", err) }
	if img != nil || release != nil { t.Fatalf("image/release nil flags = %v/%v, want true/true", img == nil, release == nil) }
}

func TestDecodeEmbeddedSVGDocumentRejectsInvalidXMLAndBudgetOverflow(t *testing.T) {
	for _, tc := range []struct{name, markup string; budget int64; want string}{
		{name:"invalid XML", markup:"<svg><rect></svg>", budget:maxEmbeddedSVGResourceBytes, want:"parse embedded SVG"},
		{name:"byte budget", markup:"<svg/>", budget:0, want:"resource budget"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(tc.markup))
			budget := &temporarySurfaceBudget{usedEmbeddedSVGBytes: maxEmbeddedSVGResourceBytes-tc.budget}
			img, release, err := decodeEmbeddedSVGImage(uri, budget, 10, 10)
			if err == nil || !strings.Contains(err.Error(), tc.want) { t.Fatalf("error = %v, want %q", err, tc.want) }
			if img != nil || release != nil { t.Fatalf("image/release nil flags = %v/%v, want true/true", img == nil, release == nil) }
		})
	}
}


func TestDrawSVGImageRendersEmbeddedSVGDataURI(t *testing.T) {
	markup := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"10\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\" fill=\"#00ff00\"/></svg>"
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	node := &svgNode{name:"image", attrs:map[string]string{"href":uri,"width":"20","height":"10","preserveAspectRatio":"none"}}
	dst := image.NewRGBA(image.Rect(0,0,20,10))
	budget := &temporarySurfaceBudget{}
	if err := drawSVGImage(dst,node,identity(),1,budget); err != nil { t.Fatalf("drawSVGImage: %v",err) }
	if got := color.RGBAModel.Convert(dst.At(10,5)).(color.RGBA); got.G != 255 || got.R != 0 || got.B != 0 || got.A == 0 { t.Fatalf("drawn embedded SVG pixel = %#v, want opaque green",got) }
	if budget.usedPixels != 0 || budget.usedEmbeddedSVGBytes != 0 { t.Fatalf("resource budget leaked after draw: pixels=%d bytes=%d",budget.usedPixels,budget.usedEmbeddedSVGBytes) }
}



// SVG documents used as image resources have no independent preserveAspectRatio
// viewport: their intrinsic aspect ratio controls image sizing, while the image
// element's own preserveAspectRatio controls the outer positioning rectangle.
func TestSVGImageSampleCoordinatesPreserveExpandedRasterOrigin(t *testing.T) {
	for _, tc := range []struct {
		name string
		bounds image.Rectangle
		wantX, wantY float64
	}{
		{name: "origin raster", bounds: image.Rect(0, 0, 20, 10), wantX: 4.5, wantY: 2.5},
		{name: "negative expanded origin", bounds: image.Rect(-12, -7, 20, 10), wantX: -7.5, wantY: -4.5},
		{name: "positive offset origin", bounds: image.Rect(8, 5, 40, 25), wantX: 12.5, wantY: 7.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y := svgImageSampleCoordinates(tc.bounds, 4.5, 2.5)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("sample coordinates = (%v, %v), want (%v, %v)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestSVGImageRasterViewportRectAvoidsIntegerOriginOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	sourceBounds := image.Rect(-maxInt/2, -maxInt/2, maxInt/2, maxInt/2)
	viewportBounds := image.Rect(-1, -1, 1, 1)
	x, y, width, height := svgImageRasterViewportRect(sourceBounds, viewportBounds, 0, 0, 2, 2)
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) ||
		math.IsNaN(width) || math.IsInf(width, 0) || math.IsNaN(height) || math.IsInf(height, 0) {
		t.Fatalf("extreme-origin mapping produced non-finite bounds: (%g,%g,%g,%g)", x, y, width, height)
	}
	if width <= 0 || height <= 0 {
		t.Fatalf("extreme-origin mapping lost a valid raster extent: (%g,%g)", width, height)
	}
}

func TestSVGImageRasterViewportRectRejectsNonFinitePositioningSize(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	for _, size := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		x, y, width, height := svgImageRasterViewportRect(bounds, bounds, 0, 0, size, 4)
		if width != 0 || height != 0 {
			t.Fatalf("non-finite width %g produced mapped extent (%g,%g)", size, width, height)
		}
		if math.IsNaN(x) || math.IsNaN(y) {
			t.Fatalf("non-finite width %g contaminated mapped origin (%g,%g)", size, x, y)
		}
	}
}


func TestEmbeddedSVGRasterSeparatesIntrinsicViewportFromPaintedBounds(t *testing.T) {
	painted := image.Rect(-6, -4, 18, 15)
	viewport := image.Rect(0, 0, 12, 8)
	raster := &embeddedSVGRaster{
		Image: image.NewRGBA(painted),
		viewportBounds: viewport,
	}
	if got := raster.Bounds(); got != painted {
		t.Fatalf("painted raster bounds = %v, want %v", got, painted)
	}
	if got := svgImageIntrinsicBounds(raster); got != viewport {
		t.Fatalf("intrinsic viewport bounds = %v, want %v", got, viewport)
	}
	emptyViewport := &embeddedSVGRaster{
		Image: image.NewRGBA(painted),
		viewportBounds: image.Rectangle{},
	}
	if got := svgImageIntrinsicBounds(emptyViewport); !got.Empty() {
		t.Fatalf("empty embedded intrinsic viewport = %v, want empty bounds", got)
	}
	if got := svgImageIntrinsicBounds(image.NewRGBA(image.Rect(-2, 3, 8, 13))); got != image.Rect(-2, 3, 8, 13) {
		t.Fatalf("ordinary image intrinsic bounds = %v, want source bounds", got)
	}
}

func TestBilinearImageColorUsesAbsoluteBoundsCoordinates(t *testing.T) {
	for _, origin := range []image.Point{{X: 0, Y: 0}, {X: -8, Y: -3}, {X: 11, Y: 7}} {
		bounds := image.Rect(origin.X, origin.Y, origin.X+2, origin.Y+2)
		src := image.NewRGBA(bounds)
		src.Set(bounds.Min.X, bounds.Min.Y, color.RGBA{R: 255, A: 255})
		src.Set(bounds.Min.X+1, bounds.Min.Y, color.RGBA{G: 255, A: 255})
		src.Set(bounds.Min.X, bounds.Min.Y+1, color.RGBA{B: 255, A: 255})
		src.Set(bounds.Min.X+1, bounds.Min.Y+1, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		got := color.NRGBAModel.Convert(bilinearImageColor(src, float64(bounds.Min.X), float64(bounds.Min.Y))).(color.NRGBA)
		if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
			t.Fatalf("origin %v sampled %#v, want opaque red", origin, got)
		}
	}
}


func TestEmbeddedSVGImageIgnoresDocumentPreserveAspectRatio(t *testing.T) {
	markup := func(preserve string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 10 10" preserveAspectRatio="` + preserve + `"><rect width="10" height="10" fill="#00ff00"/></svg>`
	}
	var baseline []color.NRGBA
	for _, value := range []string{"none", "xMidYMid meet", "xMaxYMax slice"} {
		t.Run(value, func(t *testing.T) {
			uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup(value)))
			img, release, err := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 20, 10)
			if err != nil { t.Fatalf("decode embedded SVG: %v", err) }
			defer release()
			if img.Bounds().Dx() != 40 || img.Bounds().Dy() != 20 {
				t.Fatalf("raster bounds = %v, want 40x20 (2x target-size working raster)", img.Bounds())
			}
			if got := color.NRGBAModel.Convert(img.At(16, 10)).(color.NRGBA); got.G < 240 || got.A < 240 {
				t.Fatalf("right-side pixel = %#v, want opaque green (document preserveAspectRatio must not letterbox)", got)
			}
			pixels := make([]color.NRGBA, 0, img.Bounds().Dx()*img.Bounds().Dy())
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
				}
			}
			if baseline == nil { baseline = pixels; return }
			if len(pixels) != len(baseline) {
				t.Fatalf("embedded raster pixel count = %d, want %d", len(pixels), len(baseline))
			}
			for i := range pixels {
				if pixels[i] != baseline[i] {
					t.Fatalf("document-level preserveAspectRatio changed embedded raster at pixel index %d: got %#v, want %#v", i, pixels[i], baseline[i])
				}
			}
		})
	}
}

func TestEmbeddedSVGImageUsesTargetRatioWhenIntrinsicRatioIsMissing(t *testing.T) {
	for _, tc := range []struct{name, markup string; wantWidth, wantHeight int}{
		{name:"missing dimensions and viewBox", markup:"<svg xmlns=\"http://www.w3.org/2000/svg\"><rect width=\"100%\" height=\"100%\"/></svg>", wantWidth:40, wantHeight:20},
		{name:"percentage dimensions with viewBox", markup:"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100%\" height=\"100%\" viewBox=\"0 0 4 3\"><rect width=\"4\" height=\"3\"/></svg>", wantWidth:40, wantHeight:30},
	} {
		t.Run(tc.name,func(t *testing.T){
			uri:="data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(tc.markup))
			img,release,err:=decodeEmbeddedSVGImage(uri,&temporarySurfaceBudget{},20,10)
			if err!=nil { t.Fatalf("decode embedded SVG: %v",err) }
			defer release()
			if img.Bounds().Dx()!=tc.wantWidth||img.Bounds().Dy()!=tc.wantHeight { t.Fatalf("raster bounds=%v, want %dx%d (2x target-size working raster preserving intrinsic ratio)",img.Bounds(),tc.wantWidth,tc.wantHeight) }
		})
	}
}

func TestDecodeEmbeddedSVGDocumentRejectsNestedFeImage(t *testing.T) {
	markup := "<svg xmlns=\"http://www.w3.org/2000/svg\"><filter id=\"f\"><feImage href=\"data:image/png;base64,AA==\"/></filter><rect width=\"1\" height=\"1\" filter=\"url(#f)\"/></svg>"
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	img,release,err:=decodeEmbeddedSVGImage(uri,&temporarySurfaceBudget{},10,10)
	if err==nil||!strings.Contains(err.Error(),"nested image references are disabled") { t.Fatalf("error=%v, want nested feImage rejection",err) }
	if img!=nil||release!=nil { t.Fatalf("image/release nil flags=%v/%v, want true/true",img==nil,release==nil) }
}

func TestSVGImagePresentEmptyHrefDoesNotUseXLinkFallback(t *testing.T) {
	uri := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="2" height="2"><image href="" xlink:href="` + uri + `" width="auto" height="auto"/></svg>`)
	img, err := Render(svg, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("present empty href must render as an empty image without falling back to xlink:href; Render() error = %v", err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent; present empty href used xlink:href", x, y, got)
			}
		}
	}
}


func TestEmbeddedSVGImageRejectsNonCanonicalBase64(t *testing.T) {
	for _, tc := range []struct {
		name, mediaType, payload string
	}{
		{name: "image line feed", mediaType: "image/png", payload: "AA==\n"},
		{name: "image non-zero pad bits", mediaType: "image/png", payload: "AB=="},
		{name: "SVG line feed", mediaType: "image/svg+xml", payload: "AA==\n"},
		{name: "SVG non-zero pad bits", mediaType: "image/svg+xml", payload: "AB=="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uri := "data:" + tc.mediaType + ";base64," + tc.payload
			img, release, err := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 2, 2)
			if err == nil {
				if release != nil { release() }
				t.Fatalf("accepted non-canonical embedded image payload (image %T)", img)
			}
			if img != nil || release != nil {
				t.Fatalf("rejected URI returned image=%T release=%v", img, release != nil)
			}
		})
	}
}


// TestDrawSVGImageDecodesPercentEncodedDataURIPayload verifies RFC 2397
// non-Base64 payload decoding using URI percent-escape semantics.
func TestDrawSVGImageDecodesPercentEncodedDataURIPayload(t *testing.T) {
	uri := embeddedPNG(t)
	encoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode fixture PNG: %v", err)
	}
	percentURI := "data:image/png," + url.PathEscape(string(encoded))
	node := &svgNode{name: "image", attrs: map[string]string{
		"href": percentURI, "width": "2", "height": "2",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget := &temporarySurfaceBudget{}
	if err := drawSVGImage(dst, node, identity(), 1, budget); err != nil {
		t.Fatalf("drawSVGImage() with percent-encoded data URI: %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
		t.Fatalf("decoded pixel = %#v, want opaque red", got)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after render = %d, want 0", budget.usedPixels)
	}
}

func TestDecodeEmbeddedSVGImageRejectsMalformedPercentEncoding(t *testing.T) {
	for _, payload := range []string{"%", "%0", "%GG"} {
		t.Run(payload, func(t *testing.T) {
			img, release, err := decodeEmbeddedSVGImage("data:image/png,"+payload, &temporarySurfaceBudget{}, 2, 2)
			if err == nil || !strings.Contains(err.Error(), "percent-encoding") {
				t.Fatalf("decodeEmbeddedSVGImage() error = %v, want malformed percent-encoding error", err)
			}
			if img != nil || release != nil {
				t.Fatalf("rejected URI returned image=%T release=%v", img, release != nil)
			}
		})
	}
}


func TestDrawSVGImageDecodesPercentEncodedEmbeddedSVGDocument(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="#00ff00"/></svg>`
	uri := "data:image/svg+xml," + url.PathEscape(markup)
	node := &svgNode{name: "image", attrs: map[string]string{
		"href": uri, "width": "2", "height": "2", "preserveAspectRatio": "none",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget := &temporarySurfaceBudget{}
	if err := drawSVGImage(dst, node, identity(), 1, budget); err != nil {
		t.Fatalf("drawSVGImage() with percent-encoded SVG document: %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("decoded embedded SVG pixel = %#v, want opaque green", got)
	}
	if budget.usedPixels != 0 || budget.usedEmbeddedSVGBytes != 0 {
		t.Fatalf("resource budget leaked after render: pixels=%d bytes=%d", budget.usedPixels, budget.usedEmbeddedSVGBytes)
	}
}

func TestDecodeEmbeddedSVGDocumentRejectsMalformedPercentEncodingAndBudgetOverflow(t *testing.T) {
	for _, tc := range []struct {
		name, payload, want string
		budget int64
	}{
		{name: "malformed escape", payload: "%GG", budget: maxEmbeddedSVGResourceBytes, want: "percent-encoding"},
		{name: "decoded byte budget", payload: url.PathEscape("<svg/>"), budget: 1, want: "resource budget"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{usedEmbeddedSVGBytes: maxEmbeddedSVGResourceBytes - tc.budget}
			img, release, err := decodeEmbeddedSVGDocument(tc.payload, false, budget, 2, 2)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("decodeEmbeddedSVGDocument() error = %v, want %q", err, tc.want)
			}
			if img != nil || release != nil {
				t.Fatalf("rejected document returned image=%T release=%v", img, release != nil)
			}
		})
	}
}


func TestDecodeEmbeddedSVGImageAcceptsMIMEParametersAndCaseVariants(t *testing.T) {
	pngURI := embeddedPNG(t)
	payload := strings.TrimPrefix(pngURI, "data:image/png;base64,")
	for _, tc := range []struct{name, uri string}{
		{name: "PNG MIME parameters", uri: "data:IMAGE/PNG;name=fixture;base64," + payload},
		{name: "Base64 marker casing", uri: "data:image/png;BASE64," + payload},
		{name: "SVG charset parameter", uri: "data:image/svg+xml;charset=utf-8," + url.PathEscape(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="red"/></svg>`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, release, err := decodeEmbeddedSVGImage(tc.uri, &temporarySurfaceBudget{}, 2, 2)
			if err != nil {
				t.Fatalf("decodeEmbeddedSVGImage() error = %v", err)
			}
			if img == nil || release == nil {
				t.Fatalf("decodeEmbeddedSVGImage() returned image=%T release=%v, want image and release", img, release != nil)
			}
			release()
		})
	}
}

func TestDecodeEmbeddedSVGImageRejectsMissingAndNonImageMediaTypes(t *testing.T) {
	for _, uri := range []string{
		"data:," + url.PathEscape("plain text"),
		"data:text/plain;charset=US-ASCII,hello",
	} {
		t.Run(uri, func(t *testing.T) {
			img, release, err := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 2, 2)
			if err == nil {
				if release != nil { release() }
				t.Fatalf("accepted unsupported Data URI media type (image %T)", img)
			}
			if img != nil || release != nil {
				t.Fatalf("rejected URI returned image=%T release=%v", img, release != nil)
			}
		})
	}
}


// --- Consolidated from image_element_dimensions_test.go ---
func TestDrawSVGImageZeroDimensionsSkipImageDecoding(t *testing.T) {
	for _, dimensions := range []struct {
		name, width, height string
	}{
		{name: "zero width", width: "0", height: "10"},
		{name: "zero height", width: "10", height: "0"},
		{name: "both zero", width: "0", height: "0"},
	} {
		t.Run(dimensions.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			n := &svgNode{name: "image", attrs: map[string]string{
				"href": "not-a-valid-data-uri",
				"width": dimensions.width,
				"height": dimensions.height,
			}}
			if err := drawSVGImage(dst, n, identity(), 1, budget); err != nil {
				t.Fatalf("zero-sized image should be ignored without decoding href: %v", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestDrawSVGImageRejectsNegativeDimensionsBeforeImageDecoding(t *testing.T) {
	for _, dimensions := range []struct {
		name, width, height string
	}{
		{name: "negative width", width: "-1", height: "10"},
		{name: "negative height", width: "10", height: "-1"},
	} {
		t.Run(dimensions.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			n := &svgNode{attrs: map[string]string{
				"href": "not-a-valid-data-uri",
				"width": dimensions.width,
				"height": dimensions.height,
			}}
			err := drawSVGImage(dst, n, identity(), 1, budget)
			if err == nil || !strings.Contains(err.Error(), "negative SVG image dimensions") {
				t.Fatalf("error = %v, want negative dimensions error", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}


// Negative CSS geometry dimensions, including computed length expressions,
// must be rejected before an unsupported href can mask the geometry error.
func TestDrawSVGImageRejectsNegativeCSSDimensionsBeforeImageDecoding(t *testing.T) {
	for _, tc := range []struct {
		name, style string
	}{
		{name: "negative width", style: "width:-1px"},
		{name: "negative height", style: "height:calc(-1px)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			n := &svgNode{
				name: "image", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion2,
				attrs: map[string]string{
					"href": "not-a-valid-data-uri", "width": "10", "height": "10",
					"style": tc.style,
				},
			}
			err := drawSVGImage(dst, n, identity(), 1, budget)
			if err == nil || !strings.Contains(err.Error(), "negative SVG image dimensions") {
				t.Fatalf("error = %v, want negative dimensions error", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func TestDrawSVGImageRejectsNaNOpacityBeforeImageDecoding(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget := &temporarySurfaceBudget{}
	n := &svgNode{attrs: map[string]string{
		"href": "not-a-valid-data-uri",
		"width": "2",
		"height": "2",
	}}
	err := drawSVGImage(dst, n, identity(), math.NaN(), budget)
	if err == nil || !strings.Contains(err.Error(), "non-finite opacity") {
		t.Fatalf("error = %v, want non-finite opacity error", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
	}
}

func TestDrawSVGImageRejectsInfiniteOpacityBeforeImageDecoding(t *testing.T) {
	for _, opacity := range []float64{math.Inf(1), math.Inf(-1)} {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		budget := &temporarySurfaceBudget{}
		n := &svgNode{attrs: map[string]string{
			"href": "not-a-valid-data-uri",
			"width": "2",
			"height": "2",
		}}
		err := drawSVGImage(dst, n, identity(), opacity, budget)
		if err == nil || !strings.Contains(err.Error(), "non-finite opacity") {
			t.Errorf("opacity %v: error = %v, want non-finite opacity error", opacity, err)
		}
		if budget.usedPixels != 0 {
			t.Errorf("opacity %v: temporary pixel budget = %d, want 0", opacity, budget.usedPixels)
		}
	}
}

// --- Consolidated from image_element_validation_order_test.go ---
func TestDrawSVGImageValidatesViewportAndTransformBeforeDecoding(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		want string
	}{
		{
			name: "invalid preserveAspectRatio",
			attrs: map[string]string{
				"href": "not-a-data-uri", "width": "2", "height": "2",
				"preserveAspectRatio": "xMidYMid stretch",
			},
			want: "unsupported preserveAspectRatio mode",
		},
		{
			name: "singular transform",
			attrs: map[string]string{
				"href": "not-a-data-uri", "width": "2", "height": "2",
			},
			want: "singular transform",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			m := identity()
			if tt.name == "singular transform" {
				m = matrix{}
			}
			err := drawSVGImage(dst, &svgNode{attrs: tt.attrs}, m, 1, budget)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}

// Consolidated from image_opacity_infinity_test.go
func TestDrawSVGImageClampsInfiniteOpacity(t *testing.T) {
	var encoded bytes.Buffer
	source := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	source.SetNRGBA(0, 0, color.NRGBA{R: 220, G: 30, B: 40, A: 255})
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	tests := []struct {
		name    string
		opacity float64
		want    color.NRGBA
	}{
		{
			name:    "positive infinity clamps to opaque",
			opacity: math.Inf(1),
			want:    color.NRGBA{R: 220, G: 30, B: 40, A: 255},
		},
		{
			name:    "negative infinity clamps to transparent",
			opacity: math.Inf(-1),
			want:    color.NRGBA{B: 180, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.Set(0, 0, color.NRGBA{B: 180, A: 255})
			node := &svgNode{attrs: map[string]string{
				"href": uri, "width": "1", "height": "1",
			}}
			if err := drawSVGImage(dst, node, identity(), tt.opacity, &temporarySurfaceBudget{}); err != nil {
				t.Fatalf("drawSVGImage: %v", err)
			}
			got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
			if got != tt.want {
				t.Errorf("pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestNearestNeighborImageColorUsesLocalCoordinatesWithNonZeroBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(-3, 7, -1, 8))
	src.SetRGBA(-3, 7, color.RGBA{R: 255, A: 255})
	src.SetRGBA(-2, 7, color.RGBA{G: 255, A: 255})
	cases := []struct {
		x float64
		want color.RGBA
	}{
		{0, color.RGBA{R: 255, A: 255}},
		{1, color.RGBA{G: 255, A: 255}},
		{-100, color.RGBA{R: 255, A: 255}},
		{100, color.RGBA{G: 255, A: 255}},
	}
	for _, tc := range cases {
		got := color.RGBAModel.Convert(nearestNeighborImageColor(src, tc.x, 0)).(color.RGBA)
		if got != tc.want {
			t.Errorf("nearestNeighborImageColor(%v,0) = %#v, want %#v", tc.x, got, tc.want)
		}
	}
}

func TestBilinearImageColorPreservesRGBA64PrecisionAndNonZeroBounds(t *testing.T) {
	src := image.NewRGBA64(image.Rect(-7, 11, -5, 13))
	want := color.RGBA64{R: 1285, G: 1799, B: 2827, A: 65535}
	src.SetRGBA64(-7, 11, want)
	got := bilinearImageColor(src, -7, 11)
	gr, gg, gb, ga := got.RGBA()
	wr, wg, wb, wa := src.At(-7, 11).RGBA()
	if gr != wr || gg != wg || gb != wb || ga != wa {
		t.Fatalf("bilinear sample at absolute origin (-7,11) = %#v / RGBA(%d,%d,%d,%d), want source RGBA(%d,%d,%d,%d)",
			got, gr, gg, gb, ga, wr, wg, wb, wa)
	}
}

// Consolidated from image_sampling_fuzz_test.go
// FuzzBilinearImageColorNonZeroBounds checks absolute source-image sample
// coordinates across negative and non-zero Bounds.Min origins.
func FuzzBilinearImageColorNonZeroBounds(f *testing.F) {
	f.Add([]byte{2, 3, 5, 7, 11, 13, 17, 19})
	f.Add([]byte{1, 1, 255, 0, 128, 64})
	f.Add([]byte{8, 7, 0, 255, 32, 192})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			t.Skip()
		}

		width := int(data[0]%8) + 1
		height := int(data[1]%8) + 1
		originX := int(data[0]%31) - 15
		originY := int(data[1]%31) - 15
		src := image.NewNRGBA(image.Rect(originX, originY, originX+width, originY+height))

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				i := (2 + (y*width+x)*4) % len(data)
				pixel := color.NRGBA{
					R: data[i],
					G: data[(i+1)%len(data)],
					B: data[(i+2)%len(data)],
					A: 255,
				}
				src.SetNRGBA(originX+x, originY+y, pixel)
			}
		}

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				got := bilinearImageColor(src, float64(originX+x), float64(originY+y))
				gr, gg, gb, ga := got.RGBA()
				wr, wg, wb, wa := src.At(originX+x, originY+y).RGBA()
				// Integer-coordinate sampling must preserve the source's full
				// premultiplied 16-bit channel precision.
				for _, channel := range [][2]uint32{{gr, wr}, {gg, wg}, {gb, wb}, {ga, wa}} {
					diff := int64(channel[0]) - int64(channel[1])
					if diff < 0 {
						diff = -diff
					}
					if diff > 257 {
						t.Fatalf("sample at local (%d,%d), absolute (%d,%d), with bounds %v differs by %d: got %#v, want RGBA(%d,%d,%d,%d)", x, y, originX+x, originY+y, src.Bounds(), diff, got, wr, wg, wb, wa)
					}
				}
			}
		}

		// Exercise interpolation and edge clamping between and beyond pixels.
		for _, point := range [][2]float64{
			{float64(originX)-0.75, float64(originY)-0.25},
			{float64(originX)+0.25, float64(originY)+0.75},
			{float64(originX)+float64(width)-0.5, float64(originY)+float64(height)-0.5},
			{float64(originX)+float64(width)+2.5, float64(originY)+float64(height)+1.5},
		} {
			if got := bilinearImageColor(src, point[0], point[1]); got == nil {
				t.Fatalf("sampler returned nil at (%v,%v)", point[0], point[1])
			}
		}
	})
}



// L641: image positioning and sizing percentages share the active viewport
// basis with geometry measurement, including a non-square viewBox.
func TestImagePercentageLengthsUseActiveViewportForGeometryAndRaster(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<image x="10%" y="10%" width="50%" height="50%"
			preserveAspectRatio="none" href="` + embeddedPNG(t) + `"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 6 || bounds.maxX != 60 || bounds.maxY != 36 {
		t.Fatalf("percentage image bounds = %#v, want [10,6]-[60,36]", bounds)
	}

	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{20, 15}, {50, 30}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("percentage image interior %v = %#v, want opaque embedded image color", point, got)
		}
	}
	for _, point := range [][2]int{{5, 15}, {65, 15}, {20, 40}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("percentage image exterior %v = %#v, want transparent", point, got)
		}
	}
}



func TestImagePercentageLengthsUseNestedViewBoxViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10" preserveAspectRatio="none">
			<image x="10%" y="20%" width="50%" height="50%"
				preserveAspectRatio="none" href="` + embeddedPNG(t) + `"/>
		</svg>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	nested := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(nested.children[0], nil, make(map[string]bool), 10, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 2 || bounds.maxX != 6 || bounds.maxY != 7 {
		t.Fatalf("nested viewBox image bounds = %#v, want [1,2]-[6,7]", bounds)
	}

	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{14, 10}, {20, 11}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("nested percentage image interior %v = %#v, want opaque image color", point, got)
		}
	}
	for _, point := range [][2]int{{9, 10}, {23, 10}, {14, 15}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested percentage image exterior %v = %#v, want transparent", point, got)
		}
	}
}



// SVG 2: image width/height auto use the referenced image's intrinsic size
// and preserve its intrinsic aspect ratio when only one dimension is explicit.
func TestImageAutoDimensionsUseIntrinsicRasterSize(t *testing.T) {
	href := embeddedPNG(t)
	tests := []struct {
		name, width, height string
		wantWidth, wantHeight float64
	}{
		{name: "both omitted", wantWidth: 2, wantHeight: 2},
		{name: "both auto", width: "auto", height: "auto", wantWidth: 2, wantHeight: 2},
		{name: "fixed width", width: "4", height: "auto", wantWidth: 4, wantHeight: 4},
		{name: "fixed height", width: "auto", height: "3", wantWidth: 3, wantHeight: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attrs := ""
			if tt.width != "" { attrs += ` width="` + tt.width + `"` }
			if tt.height != "" { attrs += ` height="` + tt.height + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
				<image x="1" y="1"` + attrs + ` href="` + href + `"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 12, 12, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
				bounds.maxX != 1+tt.wantWidth || bounds.maxY != 1+tt.wantHeight {
				t.Fatalf("auto image bounds = %#v, want [1,1]-[%g,%g]", bounds, 1+tt.wantWidth, 1+tt.wantHeight)
			}
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			insideX := int(math.Ceil(1 + tt.wantWidth/2))
			insideY := int(math.Ceil(1 + tt.wantHeight/2))
			got := color.NRGBAModel.Convert(img.At(insideX, insideY)).(color.NRGBA)
			if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
				t.Fatalf("auto image interior pixel (%d,%d) = %#v, want opaque image color", insideX, insideY, got)
			}
			outsideX := int(math.Ceil(1 + tt.wantWidth))
			if outsideX < 12 {
				if outside := color.NRGBAModel.Convert(img.At(outsideX, insideY)).(color.NRGBA); outside.A != 0 {
					t.Fatalf("pixel outside auto image = %#v, want transparent", outside)
				}
			}
		})
	}
}


// CSS geometry properties participate in the cascade and override the
// corresponding SVG presentation attributes for both bounds and painting.
func TestImageCSSGeometryPropertiesOverridePresentationAttributes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<image x="0" y="0" width="80" height="50"
			style="x:25%; y:25%; width:25%; height:25%;"
			href="` + embeddedPNG(t) + `" preserveAspectRatio="none"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	if !bounds.valid || bounds.minX != 25 || bounds.minY != 15 || bounds.maxX != 50 || bounds.maxY != 30 {
		t.Fatalf("CSS image bounds = %#v, want [25,15]-[50,30]", bounds)
	}
	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{30,20},{45,25}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("CSS image interior %v = %#v, want opaque image color",point,got)
		}
	}
	for _, point := range [][2]int{{10,10},{55,20},{30,35}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("CSS image exterior %v = %#v, want transparent",point,got) }
	}
}


// SVG 2 CSS geometry properties on image elements accept inherited custom
// properties and nested var() fallbacks for their viewport lengths.
func TestImageCSSGeometryPropertiesResolveCustomProperties(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<g style="--image-x:20%; --image-y:25%; --image-width:25%">
			<image x="0" y="0" width="80" height="50"
				style="x:var(--image-x); y:var(--image-y); width:var(--missing-width, var(--image-width)); height:var(--missing-height, 25%)"
				href="` + embeddedPNG(t) + `" preserveAspectRatio="none"/>
		</g>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	imageNode := root.children[0].children[0]
	bounds, err := nodeGeometryBoundsWithViewport(imageNode, nil, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	if !bounds.valid || bounds.minX != 20 || bounds.minY != 15 || bounds.maxX != 45 || bounds.maxY != 30 {
		t.Fatalf("custom-property image bounds = %#v, want [20,15]-[45,30]", bounds)
	}
	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{25, 20}, {40, 25}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("custom-property image interior %v = %#v, want opaque image color", point, got)
		}
	}
	for _, point := range [][2]int{{19, 20}, {46, 20}, {25, 31}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("custom-property image exterior %v = %#v, want transparent", point, got)
		}
	}
}


func TestEmbeddedImageMinMaxSizingMatchesGeometryBounds(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<style>
			#photo { x: 10px; y: 10px; width: 20px; height: 20px;
				min-width: 30px; max-height: 10px; min-height: 15px; }
		</style>
		<image id="photo" href="`+embeddedPNG(t)+`"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(svg)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var photo *svgNode
	for _, child := range root.children {
		if child.attrs["id"] == "photo" { photo = child; break }
	}
	if photo == nil { t.Fatal("missing image element") }
	bounds, err := nodeGeometryBoundsWithViewport(photo, nil, nil, 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 10 || bounds.maxX != 40 || bounds.maxY != 25 {
		t.Fatalf("constrained image positioning bounds = %#v, want (10,10)-(40,25)", bounds)
	}
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 60
	img, err := Render(svg, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(25, 17)).(color.NRGBA)
	if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
		t.Fatalf("pixel inside constrained embedded image = %#v, want opaque image color", inside)
	}
}


// SVG 2 image auto sizing uses the CSS replaced-element constraint table:
// min/max constraints transfer through the intrinsic ratio when both axes
// are auto, so independent per-axis clamping would be incorrect.
func TestImageAutoDimensionsTransferMinMaxConstraintsThroughIntrinsicRatio(t *testing.T) {
	tests := []struct {
		name, style, preserve string
		wantWidth, wantHeight float64
		wantLeftEdgePainted bool
	}{
		{name:"min width transfers to auto height", style:"min-width:8px", wantWidth:8, wantHeight:4},
		{name:"max width transfers to auto height", style:"max-width:2px", wantWidth:2, wantHeight:1},
		{name:"max height transfers to auto width", style:"max-height:1px", wantWidth:2, wantHeight:1},
		{name:"opposing width minimum and height maximum", style:"min-width:8px; max-height:3px", wantWidth:8, wantHeight:3},
		{name:"preserveAspectRatio none fills constrained rectangle", style:"min-width:8px; max-height:3px", preserve:"none", wantWidth:8, wantHeight:3, wantLeftEdgePainted:true},
		{name:"both minimum constraints", style:"min-width:8px; min-height:3px", wantWidth:8, wantHeight:4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			preserveAttr := ""
			if tt.preserve != "" { preserveAttr = ` preserveAspectRatio="` + tt.preserve + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
				<image x="1" y="1" style="`+tt.style+`"`+preserveAttr+` href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			node := root.children[0]
			bounds, err := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 12, 12, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
				bounds.maxX != 1+tt.wantWidth || bounds.maxY != 1+tt.wantHeight {
				t.Fatalf("auto image bounds = %#v, want [1,1]-[%g,%g]", bounds, 1+tt.wantWidth, 1+tt.wantHeight)
			}
			img, err := Render(src, Options{Width:12, Height:12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			insideX := int(math.Floor(1 + tt.wantWidth/2))
			insideY := int(math.Floor(1 + tt.wantHeight/2))
			inside := color.NRGBAModel.Convert(img.At(insideX, insideY)).(color.NRGBA)
			if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
				t.Fatalf("constrained image interior (%d,%d) = %#v, want opaque image color", insideX, insideY, inside)
			}
			outsideX := int(math.Ceil(1 + tt.wantWidth))
			outsideY := int(math.Floor(1 + tt.wantHeight/2))
			if outsideX < 12 {
				outside := color.NRGBAModel.Convert(img.At(outsideX, outsideY)).(color.NRGBA)
				if outside.A != 0 {
					t.Fatalf("pixel outside constrained image = %#v, want transparent", outside)
				}
			}
			leftEdge := color.NRGBAModel.Convert(img.At(1, insideY)).(color.NRGBA)
			if tt.wantLeftEdgePainted && leftEdge.A < 240 {
				t.Fatalf("preserveAspectRatio=none edge pixel = %#v, want painted", leftEdge)
			}
			if !tt.wantLeftEdgePainted && tt.style == "min-width:8px; max-height:3px" && leftEdge.A != 0 {
				t.Fatalf("default preserveAspectRatio meet edge pixel = %#v, want letterbox transparency", leftEdge)
			}
		})
	}
}


func TestImageAutoMinMaxPercentagesUseNestedViewportForRatioTransfer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10" preserveAspectRatio="none">
			<image x="0" y="0" style="min-width:50%" href="`+embeddedPNGWithDimensions(t, 2, 2)+`"/>
		</svg>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	nestedImage := root.children[0].children[0]
	bounds, err := nodeGeometryBoundsWithViewport(nestedImage, nil, make(map[string]bool), 10, 10, 16, 16, nil)
	if err != nil { t.Fatalf("nested image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 5 || bounds.maxY != 5 {
		t.Fatalf("nested percentage-constrained image bounds = %#v, want [0,0]-[5,5]", bounds)
	}
	img, err := Render(src, Options{Width:40, Height:24})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(15, 7)).(color.NRGBA)
	if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
		t.Fatalf("nested viewport constrained image interior = %#v, want opaque image color", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(21, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside nested viewport constrained image = %#v, want transparent", outside)
	}
}


func TestImageOneExplicitDimensionKeepsIndependentMinMaxConstraint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<image x="1" y="1" width="4" height="auto" style="min-height:4px"
			href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	node := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 12, 12, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 5 || bounds.maxY != 5 {
		t.Fatalf("one-explicit-dimension bounds = %#v, want [1,1]-[5,5]", bounds)
	}
	img, err := Render(src, Options{Width:12, Height:12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
		t.Fatalf("one-explicit-dimension constrained pixel = %#v, want opaque image color", inside)
	}
}
// SVG 2: every preserveAspectRatio alignment is exercised against both
// meet and slice using a non-square, two-color source. The source colors make
// horizontal slice positioning observable, while alpha checks verify meet bars.
func TestDrawSVGImageNineAlignmentsMeetAndSlicePixels(t *testing.T) {
	var encoded bytes.Buffer
	source := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 { source.SetNRGBA(x, y, color.NRGBA{R: 240, A: 255}) } else { source.SetNRGBA(x, y, color.NRGBA{B: 240, A: 255}) }
		}
	}
	if err := png.Encode(&encoded, source); err != nil { t.Fatalf("png.Encode() error = %v", err) }
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	alignments := []struct { name, value string; yOffset int }{
		{"xMinYMin", "xMinYMin", 0}, {"xMidYMin", "xMidYMin", 0}, {"xMaxYMin", "xMaxYMin", 0},
		{"xMinYMid", "xMinYMid", 1}, {"xMidYMid", "xMidYMid", 1}, {"xMaxYMid", "xMaxYMid", 1},
		{"xMinYMax", "xMinYMax", 2}, {"xMidYMax", "xMidYMax", 2}, {"xMaxYMax", "xMaxYMax", 2},
	}
	for _, alignment := range alignments {
		for _, mode := range []string{"meet", "slice"} {
			t.Run(alignment.name+"/"+mode, func(t *testing.T) {
				dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
				node := &svgNode{name: "image", namespaceURI: svgNamespaceURI, attrs: map[string]string{"href": href, "width": "4", "height": "4", "preserveAspectRatio": alignment.value+" "+mode}}
				if err := drawSVGImage(dst, node, identity(), 1, &temporarySurfaceBudget{}); err != nil { t.Fatalf("drawSVGImage() error = %v", err) }
				if mode == "meet" {
					for y := 0; y < 4; y++ {
						for x := 0; x < 4; x++ {
							got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
							if y >= alignment.yOffset && y < alignment.yOffset+2 {
								if got.A < 240 { t.Errorf("meet pixel (%d,%d) = %#v, want painted", x, y, got) }
							} else if got.A != 0 { t.Errorf("meet letterbox pixel (%d,%d) = %#v, want transparent", x, y, got) }
						}
					}
				} else {
					for y := 0; y < 4; y++ {
						for x := 0; x < 4; x++ {
							got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
							if got.A < 240 { t.Errorf("slice pixel (%d,%d) = %#v, want painted", x, y, got) }
						}
					}
					// With a 2x scale, xMin exposes the red half, xMax the blue half,
					// and xMid spans the center seam.
					left := color.NRGBAModel.Convert(dst.At(0, 1)).(color.NRGBA)
					right := color.NRGBAModel.Convert(dst.At(3, 1)).(color.NRGBA)
					if alignment.name[:4] == "xMin" && (left.R <= left.B || right.R <= right.B) { t.Errorf("xMin slice edge colors = %#v / %#v, want red-dominant", left, right) }
					if alignment.name[:4] == "xMax" && (left.B <= left.R || right.B <= right.R) { t.Errorf("xMax slice edge colors = %#v / %#v, want blue-dominant", left, right) }
					if alignment.name[:4] == "xMid" && (left.R <= left.B || right.B <= right.R) { t.Errorf("xMid slice edge colors = %#v / %#v, want red-left and blue-right", left, right) }
				}
			})
		}
	}
}
// SVG 2: the referenced SVG root's preserveAspectRatio is ignored when
// embedded by image; the referencing image's value defines the SVG viewport.
func TestDrawEmbeddedSVGImagePreserveAspectRatioViewportSemantics(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="xMaxYMax"><rect x="0" y="0" width="1" height="2" fill="#ff0000"/><rect x="1" y="0" width="1" height="2" fill="#0000ff"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	for _, tc := range []struct { name, preserve string; startY int }{
		{name: "referencing image aligns top", preserve: "xMinYMin meet", startY: 0},
		{name: "referencing image aligns bottom", preserve: "xMaxYMax meet", startY: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><image x="0" y="0" width="4" height="4" preserveAspectRatio="` + tc.preserve + `" href="` + href + `"/></svg>`
			img, err := Render([]byte(svg), Options{Width: 4, Height: 4})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for y := 0; y < 4; y++ {
				left := color.NRGBAModel.Convert(img.At(0, y)).(color.NRGBA)
				right := color.NRGBAModel.Convert(img.At(3, y)).(color.NRGBA)
				if y >= tc.startY && y < tc.startY+2 {
					if left.R < 220 || left.B > 35 || left.A < 240 { t.Errorf("left embedded SVG pixel at y=%d = %#v, want opaque red", y, left) }
					if right.B < 220 || right.R > 35 || right.A < 240 { t.Errorf("right embedded SVG pixel at y=%d = %#v, want opaque blue", y, right) }
				} else if left.A != 0 || right.A != 0 {
					t.Errorf("meet letterbox row %d = %#v / %#v, want transparent", y, left, right)
				}
			}
		})
	}
}

 
// SVG 2: image overflow:hidden clips slice to its positioning rectangle by
// default; overflow:visible permits the image-rendering rectangle to extend.
func TestDrawSVGImageSliceOverflowVisibility(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 { pixels.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else { pixels.SetRGBA(x, y, color.RGBA{B: 255, A: 255}) }
		}
	}
	var payload bytes.Buffer
	if err := png.Encode(&payload, pixels); err != nil { t.Fatalf("png.Encode() error = %v", err) }
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(payload.Bytes())
	for _, tc := range []struct {
		name, attribute, style, stylesheet string
		visible bool
	}{
		{name: "user agent default clips", visible: false},
		{name: "explicit hidden clips", attribute: `overflow="hidden"`, visible: false},
		{name: "explicit scroll clips", attribute: `overflow="scroll"`, visible: false},
		{name: "explicit clip clips", attribute: `overflow="clip"`, visible: false},
		{name: "presentation attribute visible", attribute: `overflow="visible"`, visible: true},
		{name: "explicit auto uses visible behavior", attribute: `overflow="auto"`, visible: true},
		{name: "inline style visible", style: `style="overflow: visible"`, visible: true},
		{name: "stylesheet visible", stylesheet: `<style>image { overflow: visible; }</style>`, visible: true},
		{name: "stylesheet overrides presentation hint", attribute: `overflow="visible"`, stylesheet: `<style>image { overflow: hidden; }</style>`, visible: false},
		{name: "stylesheet overrides hidden presentation hint", attribute: `overflow="hidden"`, stylesheet: `<style>image { overflow: visible; }</style>`, visible: true},
		{name: "inline declaration overrides stylesheet", style: `style="overflow: hidden"`, stylesheet: `<style>image { overflow: visible; }</style>`, visible: false},
		{name: "important stylesheet overrides normal inline", style: `style="overflow: visible"`, stylesheet: `<style>image { overflow: hidden !important; }</style>`, visible: false},
		{name: "initial resets to auto", style: `style="overflow: initial"`, visible: true},
		{name: "unset resets non-inherited property to auto", style: `style="overflow: unset"`, visible: true},
		{name: "inline revert exposes user agent default", style: `style="overflow: revert"`, visible: false},
		{name: "inline revert-layer exposes user agent default", style: `style="overflow: revert-layer"`, visible: false},
		{name: "stylesheet revert exposes user agent default", stylesheet: `<style>image { overflow: revert; }</style>`, visible: false},
		{name: "custom property supplies visible", style: `style="--image-overflow: visible; overflow: var(--image-overflow)"`, visible: true},
		{name: "unresolved custom property falls back to initial auto", style: `style="overflow: var(--missing-overflow)"`, visible: true},
		{name: "invalid computed value falls back to initial auto", attribute: `overflow="not-a-value"`, visible: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">` + tc.stylesheet + `<image x="1" y="0" width="4" height="4" preserveAspectRatio="xMinYMid slice" ` + tc.attribute + ` ` + tc.style + ` href="` + href + `"/></svg>`
			img, err := Render([]byte(svg), Options{Width: 10, Height: 4})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
			if inside.R < 220 || inside.A < 240 { t.Errorf("inside positioning rectangle pixel = %#v, want opaque red", inside) }
			outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if tc.visible {
				if outside.B < 220 || outside.A < 240 { t.Errorf("overflow pixel = %#v, want opaque blue", outside) }
			} else if outside.A != 0 {
				t.Errorf("clipped overflow pixel = %#v, want transparent", outside)
			}
		})
	}
}

 
func TestDrawSVGImageSliceOverflowInheritance(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 { pixels.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else { pixels.SetRGBA(x, y, color.RGBA{B: 255, A: 255}) }
		}
	}
	var payload bytes.Buffer
	if err := png.Encode(&payload, pixels); err != nil { t.Fatalf("png.Encode() error = %v", err) }
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(payload.Bytes())
	for _, tc := range []struct {
		name, parentAttribute, parentStyle, stylesheet string
		wantVisible bool
	}{
		{name: "inherits root initial auto", wantVisible: true},
		{name: "inherits root hidden attribute", parentAttribute: `overflow="hidden"`, wantVisible: false},
		{name: "inherits root visible attribute", parentAttribute: `overflow="visible"`, wantVisible: true},
		{name: "inherits root hidden inline style", parentStyle: `style="overflow:hidden"`, wantVisible: false},
		{name: "inherits root hidden stylesheet", stylesheet: `<style>svg { overflow:hidden; }</style>`, wantVisible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4" ` + tc.parentAttribute + ` ` + tc.parentStyle + `>` + tc.stylesheet + `<image x="1" y="0" width="4" height="4" preserveAspectRatio="xMinYMid slice" overflow="inherit" href="` + href + `"/></svg>`
			img, err := Render([]byte(svg), Options{Width: 10, Height: 4})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if tc.wantVisible {
				if outside.B < 220 || outside.A < 240 { t.Errorf("inherited overflow pixel = %#v, want opaque blue", outside) }
			} else if outside.A != 0 {
				t.Errorf("inherited hidden overflow pixel = %#v, want transparent", outside)
			}
		})
	}
}


func TestDrawEmbeddedSVGImageOverflowVisibleRasterExpansion(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="8" y="2" width="5" height="6" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="15" height="10" viewBox="0 0 15 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 15, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(12, 5)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("embedded SVG overflow pixel = %#v, want opaque red beyond intrinsic viewport", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(14, 5)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel beyond expanded painted bounds = %#v, want transparent", outside)
	}
}


func TestDrawEmbeddedSVGOverflowPreservesIntrinsicRatioWhenViewBoxDiffers(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="8" y="1" width="4" height="4" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="25" height="10" viewBox="0 0 25 10"><image x="0" y="0" width="20" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 25, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(22, 3)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("overflow pixel = %#v, want opaque red at intrinsic-ratio aligned position", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(24, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel beyond expanded viewBox = %#v, want transparent", outside)
	}
}

func TestDrawEmbeddedSVGOverflowVisibleSupportsNegativeCoordinates(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="-4" y="-2" width="6" height="5" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="-5 -5 15 15"><image x="5" y="5" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 15, Height: 15})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(7, 9)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("negative-coordinate overflow pixel = %#v, want opaque red", inside)
	}
}


func TestDrawEmbeddedSVGOverflowVisibleIncludesTransformedUse(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><rect id="tile" x="0" y="0" width="2" height="2" fill="#ff0000"/></defs><use href="#tile" x="8" y="3" transform="translate(1,0)"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 12, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(10, 4)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("transformed use overflow pixel = %#v, want opaque red", inside)
	}
}


func TestDrawEmbeddedSVGOverflowVisibleMapsSymbolUseViewport(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4"><rect x="3" y="1" width="2" height="2" fill="#ff0000"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="8"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="10" viewBox="0 0 18 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 18, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(15, 4)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("symbol use overflow pixel = %#v, want opaque red", inside)
	}
}


func TestDrawEmbeddedSVGOverflowVisibleHonorsSymbolPreserveAspectRatio(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4" preserveAspectRatio="xMinYMin"><rect x="3" y="1" width="2" height="2" fill="#ff0000"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="4"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 16, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(12, 2)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("symbol preserveAspectRatio pixel = %#v, want opaque red", inside)
	}
}


func TestDrawEmbeddedSVGOverflowVisibleMapsPercentageSymbolUseViewport(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4"><rect x="3" y="1" width="2" height="2" fill="#ff0000"/></symbol></defs><use href="#icon" x="8" y="0" width="80%" height="40%"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="10" viewBox="0 0 18 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 18, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(14, 2)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("percentage symbol viewport pixel = %#v, want opaque red", inside)
	}
}


func TestDrawEmbeddedSVGOverflowVisibleClipsTransformedNestedSVG(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><svg x="2" y="0" width="4" height="4" viewBox="0 0 4 4" overflow="hidden" transform="translate(3 0)"><rect x="3" y="1" width="2" height="2" fill="#ff0000"/></svg></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10"><image x="0" y="0" width="10" height="10" overflow="visible" href="` + href + `"/></svg>`
	img, err := Render([]byte(svg), Options{Width: 12, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
	if inside.R < 220 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("transformed nested SVG visible pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside transformed nested SVG clip = %#v, want transparent", outside)
	}
}


// L795: image XML geometry attributes and CSS geometry properties share the
// same computed custom-property length grammar in bounds and rasterization.
func TestImageGeometryCustomPropertiesAbsoluteLengthsMatchExplicitGeometry(t *testing.T) {
	variableSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100">
		<image href="` + embeddedPNG(t) + `"
			x="var(--image-x)" y="var(--image-y)"
			width="var(--image-width)" height="var(--image-height)"
			style="--image-x:0.25in; --image-y:6pt; --image-width:2.54cm; --image-height:48"/>
	</svg>`)
	explicitSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100">
		<image href="` + embeddedPNG(t) + `" x="24" y="8" width="96" height="48"/>
	</svg>`)

	root, err := parseSVG(bytes.NewReader(variableSVG))
	if err != nil { t.Fatalf("parseSVG(variable): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 160, 100, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(variable): %v", err) }
	wantBounds := floatBounds{minX: 24, minY: 8, maxX: 120, maxY: 56, valid: true}
	if bounds != wantBounds { t.Fatalf("variable image bounds = %#v, want %#v", bounds, wantBounds) }

	got, err := Render(variableSVG, Options{Width: 160, Height: 100})
	if err != nil { t.Fatalf("Render(variable): %v", err) }
	want, err := Render(explicitSVG, Options{Width: 160, Height: 100})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("custom-property image geometry differs from explicit absolute-length geometry")
	}
	for _, point := range [][2]int{{24, 8}, {119, 55}} {
		pixel := color.NRGBAModel.Convert(got.At(point[0], point[1])).(color.NRGBA)
		if pixel.R < 200 || pixel.G > 60 || pixel.B > 70 || pixel.A < 240 {
			t.Errorf("image interior pixel %v = %#v, want opaque embedded image color", point, pixel)
		}
	}
	for _, point := range [][2]int{{23, 8}, {120, 20}, {24, 56}} {
		if pixel := color.NRGBAModel.Convert(got.At(point[0], point[1])).(color.NRGBA); pixel.A != 0 {
			t.Errorf("image exterior pixel %v = %#v, want transparent", point, pixel)
		}
	}
}

// L795: a cyclic custom-property substitution invalidates the winning image
// geometry declaration at computed-value time; width then uses its auto value.
func TestImageInvalidCustomPropertyDimensionUsesAutoIntrinsicSizing(t *testing.T) {
	variableSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<image href="` + embeddedPNG(t) + `" x="1" y="1" width="var(--cycle)" height="4"
			style="--cycle:var(--cycle)"/>
	</svg>`)
	explicitSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<image href="` + embeddedPNG(t) + `" x="1" y="1" width="auto" height="4"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(variableSVG))
	if err != nil { t.Fatalf("parseSVG(variable): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 12, 10, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(variable): %v", err) }
	wantBounds := floatBounds{minX: 1, minY: 1, maxX: 5, maxY: 5, valid: true}
	if bounds != wantBounds { t.Fatalf("invalid-var image bounds = %#v, want %#v", bounds, wantBounds) }

	got, err := Render(variableSVG, Options{Width: 12, Height: 10})
	if err != nil { t.Fatalf("Render(variable): %v", err) }
	want, err := Render(explicitSVG, Options{Width: 12, Height: 10})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("invalid custom-property image width does not use auto intrinsic sizing")
	}
}

// L795: foreignObject x/y/width/height geometry properties accept computed
// custom-property values and use the same absolute-length conversion as image.
func TestForeignObjectGeometryCustomPropertiesAbsoluteLengthsMatchExplicitBounds(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100">
		<foreignObject x="var(--foreign-x)" y="var(--foreign-y)"
			width="var(--foreign-width)" height="var(--foreign-height)"
			style="--foreign-x:0.25in; --foreign-y:6pt; --foreign-width:2.54cm; --foreign-height:48"/>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100">
		<foreignObject x="24" y="8" width="96" height="48"/>
	</svg>`
	parseBounds := func(source string) floatBounds {
		root, err := parseSVG(strings.NewReader(source))
		if err != nil { t.Fatalf("parseSVG(): %v", err) }
		bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 160, 100, 16, 16, nil)
		if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
		return bounds
	}
	got, want := parseBounds(variableSVG), parseBounds(explicitSVG)
	if got != want {
		t.Fatalf("foreignObject custom-property bounds = %#v, want explicit bounds %#v", got, want)
	}
	wantBounds := floatBounds{minX: 24, minY: 8, maxX: 120, maxY: 56, valid: true}
	if got != wantBounds { t.Fatalf("foreignObject bounds = %#v, want %#v", got, wantBounds) }
}


// L796: image CSS geometry percentages use independent viewport axes for
// x/width and y/height, matching the explicit used-value rectangle.
func TestImageCSSGeometryPercentagesUseViewportAxisBases(t *testing.T) {
	dataURI := embeddedPNG(t)
	variableSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<image href="` + dataURI + `" style="x:10%; y:20%; width:50%; height:25%"/>
	</svg>`)
	explicitSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<image href="` + dataURI + `" x="20" y="20" width="100" height="25"/>
	</svg>`)

	root, err := parseSVG(bytes.NewReader(variableSVG))
	if err != nil { t.Fatalf("parseSVG(variable): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 200, 100, 16, 16, nil)
	if err != nil { t.Fatalf("image percentage bounds: %v", err) }
	wantBounds := floatBounds{minX: 20, minY: 20, maxX: 120, maxY: 45, valid: true}
	if bounds != wantBounds { t.Fatalf("image percentage bounds = %#v, want %#v", bounds, wantBounds) }

	got, err := Render(variableSVG, Options{Width: 200, Height: 100})
	if err != nil { t.Fatalf("Render(variable): %v", err) }
	want, err := Render(explicitSVG, Options{Width: 200, Height: 100})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("image CSS percentage geometry differs from explicit viewport-axis lengths")
	}
}

// L796: foreignObject CSS geometry percentages use the containing viewport's
// horizontal and vertical axes rather than the normalized diagonal.
func TestForeignObjectCSSGeometryPercentagesUseViewportAxisBases(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<foreignObject style="x:10%; y:20%; width:50%; height:25%"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 200, 100, 16, 16, nil)
	if err != nil { t.Fatalf("foreignObject percentage bounds: %v", err) }
	want := floatBounds{minX: 20, minY: 20, maxX: 120, maxY: 45, valid: true}
	if bounds != want {
		t.Fatalf("foreignObject percentage bounds = %#v, want %#v", bounds, want)
	}
}


// L798: intrinsic aspect-ratio transfer is exercised with both dimensions
// auto and custom-property min/max constraints, including min > max conflict.
func TestImageBothAutoDimensionsResolveCustomPropertyMinMaxConflicts(t *testing.T) {
	tests := []struct {
		name, style string
		wantWidth, wantHeight float64
	}{
		{
			name: "minimum wins when minimum exceeds maximum",
			style: "--min:8px; --max:2px; min-width:var(--min); max-width:var(--max)",
			wantWidth: 8, wantHeight: 4,
		},
		{
			name: "minimum height transfers through intrinsic ratio",
			style: "--min-height:6px; min-height:var(--min-height)",
			wantWidth: 12, wantHeight: 6,
		},
		{
			name: "maximum height transfers through intrinsic ratio",
			style: "--max-height:1px; max-height:var(--max-height)",
			wantWidth: 2, wantHeight: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<image x="1" y="1" width="auto" height="auto" style="`+tt.style+`"
					href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			node := root.children[0]
			bounds, err := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 20, 12, 16, 16, nil)
			if err != nil { t.Fatalf("image bounds error = %v", err) }
			if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
				bounds.maxX != 1+tt.wantWidth || bounds.maxY != 1+tt.wantHeight {
				t.Fatalf("both-auto constrained bounds = %#v, want [1,1]-[%g,%g]",
					bounds, 1+tt.wantWidth, 1+tt.wantHeight)
			}
			rendered, err := Render(src, Options{Width:20, Height:12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(rendered.At(int(1+tt.wantWidth/2), int(1+tt.wantHeight/2))).(color.NRGBA)
			if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
				t.Fatalf("constrained image interior = %#v, want opaque intrinsic image pixel", inside)
			}
			outsideX := int(math.Ceil(1 + tt.wantWidth))
			if outsideX < 20 {
				outside := color.NRGBAModel.Convert(rendered.At(outsideX, int(1+tt.wantHeight/2))).(color.NRGBA)
				if outside.A != 0 { t.Fatalf("pixel outside constrained image = %#v, want transparent", outside) }
			}
		})
	}
}

// L798: a CSS percentage min-height transferred to an auto width is resolved
// against the active viewport height before applying the intrinsic ratio.
func TestImageAutoWidthTransfersCustomPropertyPercentageMinHeight(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="40">
		<image x="2" y="2" width="auto" height="auto"
			style="--minimum:25%; min-height:var(--minimum)"
			href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 40, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	want := floatBounds{minX:2, minY:2, maxX:22, maxY:12, valid:true}
	if bounds != want { t.Fatalf("percentage min-height bounds = %#v, want %#v", bounds, want) }
}


// L799: when one image dimension is explicit, min/max constraints are
// resolved independently on each axis rather than transferred through ratio.
func TestImageOneAutoDimensionAppliesBothAxisMinMaxConstraints(t *testing.T) {
	tests := []struct {
		name, style string
		width, height float64
	}{
		{
			name: "minimum overrides conflicting maximum on both axes",
			style: "--min-w:8px; --max-w:6px; --min-h:5px; --max-h:3px; min-width:var(--min-w); max-width:var(--max-w); min-height:var(--min-h); max-height:var(--max-h)",
			width:8, height:5,
		},
		{
			name: "auto height uses intrinsic ratio before independent min constraint",
			style: "min-width:6px; max-width:9px; min-height:3px; max-height:4px",
			width:6, height:3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<image x="1" y="1" width="4" height="auto" style="`+tt.style+`"
					href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 20, 12, 16, 16, nil)
			if err != nil { t.Fatalf("image bounds error = %v", err) }
			if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
				bounds.maxX != 1+tt.width || bounds.maxY != 1+tt.height {
				t.Fatalf("one-auto-dimension bounds = %#v, want [1,1]-[%g,%g]",
					bounds, 1+tt.width, 1+tt.height)
			}
			rendered, err := Render(src, Options{Width:20, Height:12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(rendered.At(int(1+tt.width/2), int(1+tt.height/2))).(color.NRGBA)
			if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
				t.Fatalf("constrained image interior = %#v, want opaque intrinsic image pixel", inside)
			}
		})
	}
}

// L799: a CSS-wide min-width reset and a custom-property max-height are
// computed independently when the other image dimension is explicitly sized.
func TestImageOneExplicitDimensionResolvesCSSWideAndCustomMinMax(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<image x="1" y="1" width="8" height="auto"
			style="min-width:initial; --limit:3px; max-height:var(--limit)"
			href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 20, 12, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 9 || bounds.maxY != 4 {
		t.Fatalf("CSS-wide/custom-property constrained bounds = %#v, want [1,1]-[9,4]", bounds)
	}
	rendered, err := Render(src, Options{Width:20, Height:12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(rendered.At(4, 2)).(color.NRGBA)
	if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
		t.Fatalf("CSS-wide/custom-property image interior = %#v, want opaque image pixel", inside)
	}
}


// L800: percentage min-height for an image with explicit width is resolved
// against the nested SVG viewport's height, not the outer viewport.
func TestImageExplicitWidthAutoHeightPercentageMinHeightUsesNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<svg x="10" y="5" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="none">
			<image x="1" y="1" width="4" height="auto" style="--limit:50%; min-height:var(--limit)"
				href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
		</svg>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	nestedImage := root.children[0].children[0]
	bounds, err := nodeGeometryBoundsWithViewport(nestedImage, nil, make(map[string]bool), 10, 10, 16, 16, nil)
	if err != nil { t.Fatalf("nested image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 5 || bounds.maxY != 6 {
		t.Fatalf("nested explicit-width image bounds = %#v, want [1,1]-[5,6]", bounds)
	}
}

// L800: percentage min-width for an image with explicit height uses the
// nested viewport width, then constrains the independently auto-sized width.
func TestImageExplicitHeightAutoWidthPercentageMinWidthUsesNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<svg x="10" y="5" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="none">
			<image x="1" y="1" width="auto" height="4" style="--limit:90%; min-width:var(--limit)"
				href="`+embeddedPNGWithDimensions(t, 4, 2)+`"/>
		</svg>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	nestedImage := root.children[0].children[0]
	bounds, err := nodeGeometryBoundsWithViewport(nestedImage, nil, make(map[string]bool), 10, 10, 16, 16, nil)
	if err != nil { t.Fatalf("nested image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 10 || bounds.maxY != 5 {
		t.Fatalf("nested explicit-height image bounds = %#v, want [1,1]-[10,5]", bounds)
	}
}

// L800: embedded SVG's intrinsic dimensions and viewBox ratio feed the same
// image sizing path as raster intrinsic dimensions.
func TestEmbeddedSVGImageAutoDimensionsUseIntrinsicViewBoxRatio(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 4"><rect width="8" height="4" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<image x="1" y="1" width="auto" height="auto" href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 20, 12, 16, 16, nil)
	if err != nil { t.Fatalf("embedded SVG image bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 301 || bounds.maxY != 151 {
		t.Fatalf("embedded SVG intrinsic bounds = %#v, want default object size [1,1]-[301,151]", bounds)
	}
	rendered, err := Render(src, Options{Width:20, Height:12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(rendered.At(4, 3)).(color.NRGBA)
	if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
		t.Fatalf("embedded SVG intrinsic pixel = %#v, want opaque red", inside)
	}
}


// L801: embedded SVG intrinsic aspect ratio follows absolute root dimensions
// when both are present; otherwise a valid viewBox supplies the ratio.
func TestEmbeddedSVGIntrinsicAspectRatioDimensionPrecedence(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		want float64
		wantOK bool
	}{
		{
			name: "absolute dimensions take precedence over viewBox",
			attrs: map[string]string{"width":"2in", "height":"1in", "viewBox":"0 0 8 2"},
			want: 2, wantOK:true,
		},
		{
			name: "viewBox supplies ratio when only one absolute dimension exists",
			attrs: map[string]string{"width":"100px", "viewBox":"0 0 8 4"},
			want: 2, wantOK:true,
		},
		{
			name: "viewBox supplies ratio when root dimensions are percentages",
			attrs: map[string]string{"width":"100%", "height":"50%", "viewBox":"0 0 3 2"},
			want: 1.5, wantOK:true,
		},
		{
			name: "viewBox supplies ratio when root dimensions are auto",
			attrs: map[string]string{"width":"auto", "height":"auto", "viewBox":"0 0 5 4"},
			want: 1.25, wantOK:true,
		},
		{
			name: "viewBox supplies ratio when only one root dimension is absolute",
			attrs: map[string]string{"height":"25px", "viewBox":"0 0 9 3"},
			want: 3, wantOK:true,
		},
		{
			name: "no intrinsic ratio without dimensions or viewBox",
			attrs: map[string]string{"width":"100%", "height":"50%"},
			want: 0, wantOK:false,
		},
		{
			name: "invalid viewBox does not create an intrinsic ratio",
			attrs: map[string]string{"width":"100px", "viewBox":"0 0 -1 4"},
			want: 0, wantOK:false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name:"svg", attrs:tt.attrs}
			got, ok := svgIntrinsicAspectRatio(root)
			if ok != tt.wantOK {
				t.Fatalf("svgIntrinsicAspectRatio() ok = %v, want %v (ratio %g)", ok, tt.wantOK, got)
			}
			if ok && math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("svgIntrinsicAspectRatio() = %g, want %g", got, tt.want)
			}
		})
	}
}

// L801: absolute physical root dimensions are converted to CSS pixels before
// computing the intrinsic ratio, while percentage dimensions are not intrinsic.
func TestEmbeddedSVGIntrinsicAspectRatioConvertsAbsoluteUnits(t *testing.T) {
	for _, tc := range []struct{ name, width, height string }{
		{name:"centimeters and points", width:"2.54cm", height:"72pt"},
		{name:"inches and pixels", width:"1in", height:"96px"},
		{name:"millimeters and picas", width:"25.4mm", height:"6pc"},
		{name:"quarter millimeters", width:"101.6Q", height:"96px"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name:"svg", attrs:map[string]string{
				"width":tc.width, "height":tc.height, "viewBox":"0 0 4 3",
			}}
			got, ok := svgIntrinsicAspectRatio(root)
			if !ok { t.Fatal("svgIntrinsicAspectRatio() reported no intrinsic ratio") }
			if math.Abs(got-1) > 1e-9 {
				t.Fatalf("physical-unit intrinsic ratio = %g, want 1", got)
			}
		})
	}
}


// L802: SVG image intrinsic dimensions come from document metadata, not the
// implementation's bounded raster resolution.
func TestEmbeddedSVGIntrinsicDimensionsUseDefaultObjectSize(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		ratio float64
		hasRatio bool
		wantWidth, wantHeight float64
	}{
		{name:"viewBox ratio 2 fits default object size", attrs:map[string]string{"viewBox":"0 0 8 4"}, ratio:2, hasRatio:true, wantWidth:300, wantHeight:150},
		{name:"square viewBox constrains default object size", attrs:map[string]string{"viewBox":"0 0 4 4"}, ratio:1, hasRatio:true, wantWidth:150, wantHeight:150},
		{name:"wide viewBox constrains default object size", attrs:map[string]string{"viewBox":"0 0 8 1"}, ratio:8, hasRatio:true, wantWidth:300, wantHeight:37.5},
		{name:"missing ratio uses default object size", attrs:map[string]string{}, wantWidth:300, wantHeight:150},
		{name:"absolute dimensions override default object size", attrs:map[string]string{"width":"40", "height":"20"}, ratio:2, hasRatio:true, wantWidth:40, wantHeight:20},
		{name:"one absolute dimension derives other from ratio", attrs:map[string]string{"width":"40", "viewBox":"0 0 4 2"}, ratio:2, hasRatio:true, wantWidth:40, wantHeight:20},
		{name:"percentage dimensions are not intrinsic", attrs:map[string]string{"width":"100%", "height":"100%", "viewBox":"0 0 1 1"}, ratio:1, hasRatio:true, wantWidth:150, wantHeight:150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name:"svg", attrs:tt.attrs}
			w, h := svgEmbeddedIntrinsicDimensions(root, tt.ratio, tt.hasRatio)
			if math.Abs(w-tt.wantWidth)>1e-9 || math.Abs(h-tt.wantHeight)>1e-9 {
				t.Fatalf("intrinsic dimensions = %gx%g, want %gx%g",w,h,tt.wantWidth,tt.wantHeight)
			}
		})
	}
}

// L802: the rendered SVG image's auto geometry uses CSS intrinsic dimensions,
// while the backing raster remains an internal high-resolution sampling surface.
func TestEmbeddedSVGImageAutoDimensionsUseCSSIntrinsicDefaultObjectSize(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 4"><rect width="8" height="4" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<image x="1" y="1" width="auto" height="auto" href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG(): %v",err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0],nil,make(map[string]bool),20,12,16,16, nil)
	if err != nil { t.Fatalf("image bounds: %v",err) }
	want := floatBounds{minX:1,minY:1,maxX:301,maxY:151,valid:true}
	if bounds != want { t.Fatalf("embedded SVG auto bounds = %#v, want %#v",bounds,want) }
	rendered, err := Render(src,Options{Width:20,Height:12})
	if err != nil { t.Fatalf("Render(): %v",err) }
	inside := color.NRGBAModel.Convert(rendered.At(10,6)).(color.NRGBA)
	if inside.A<240 || inside.R<200 || inside.G>60 || inside.B>70 {
		t.Fatalf("embedded SVG rendered pixel = %#v, want opaque red",inside)
	}
}


// L807: embedded SVG intrinsic dimensions and ratio are based on the
// computed root sizing properties, including author CSS and custom properties.
func TestEmbeddedSVGIntrinsicSizingUsesComputedRootCSS(t *testing.T) {
	tests := []struct {
		name, markup string
		wantRatio float64
		wantRatioOK bool
		wantWidth, wantHeight float64
	}{
		{
			name: "stylesheet absolute dimensions override XML attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><style>svg { width: 60px; height: 20px; }</style></svg>`,
			wantRatio: 3, wantRatioOK: true, wantWidth: 60, wantHeight: 20,
		},
		{
			name: "inline dimensions override stylesheet",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" style="width:90px;height:30px"><style>svg { width: 60px; height: 20px; }</style></svg>`,
			wantRatio: 3, wantRatioOK: true, wantWidth: 90, wantHeight: 30,
		},
		{
			name: "custom properties supply absolute intrinsic dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1" style="--intrinsic-width:120px;--intrinsic-height:40px;width:var(--intrinsic-width);height:var(--intrinsic-height)"/>`,
			wantRatio: 3, wantRatioOK: true, wantWidth: 120, wantHeight: 40,
		},
		{
			name: "CSS width with auto height combines with viewBox ratio",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" height="auto" viewBox="0 0 4 2"><style>svg { width: 80px; }</style></svg>`,
			wantRatio: 2, wantRatioOK: true, wantWidth: 80, wantHeight: 40,
		},
		{
			name: "CSS percentage dimensions remain non-intrinsic",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 4" style="width:100%;height:50%"/>`,
			wantRatio: 2, wantRatioOK: true, wantWidth: 300, wantHeight: 150,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			ratio, ok := svgIntrinsicAspectRatio(root)
			if ok != tt.wantRatioOK || ok && math.Abs(ratio-tt.wantRatio) > 1e-12 {
				t.Fatalf("svgIntrinsicAspectRatio() = (%g,%v), want (%g,%v)", ratio, ok, tt.wantRatio, tt.wantRatioOK)
			}
			width, height := svgEmbeddedIntrinsicDimensions(root, ratio, ok)
			if math.Abs(width-tt.wantWidth) > 1e-9 || math.Abs(height-tt.wantHeight) > 1e-9 {
				t.Fatalf("svgEmbeddedIntrinsicDimensions() = (%g,%g), want (%g,%g)", width, height, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}


// L808: CSS-wide rollback, cascade priority, and invalid custom-property
// substitutions must be reflected by embedded SVG intrinsic sizing.
func TestEmbeddedSVGIntrinsicSizingCSSCascadeKeywords(t *testing.T) {
	tests := []struct {
		name, markup string
		wantRatio float64
		wantWidth, wantHeight float64
	}{
		{
			name: "initial does not revive presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 4 2" style="width:initial"/>`,
			wantRatio: 2, wantWidth: 20, wantHeight: 10,
		},
		{
			name: "unset does not revive presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 4 2" style="width:unset"/>`,
			wantRatio: 2, wantWidth: 20, wantHeight: 10,
		},
		{
			name: "inline revert rolls back stylesheet and presentation hint",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 4 2" style="width:revert"><style>svg { width:60px }</style></svg>`,
			wantRatio: 2, wantWidth: 20, wantHeight: 10,
		},
		{
			name: "stylesheet revert rolls back presentation hint",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="20" viewBox="0 0 4 2"><style>svg { width:revert }</style></svg>`,
			wantRatio: 2, wantWidth: 40, wantHeight: 20,
		},
		{
			name: "stylesheet revert-layer exposes lower named layer",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><style>@layer base { svg { width:40px; height:20px } } @layer override { svg { width:revert-layer } }</style></svg>`,
			wantRatio: 2, wantWidth: 40, wantHeight: 20,
		},
		{
			name: "important declaration outranks higher specificity normal declaration",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" id="target" width="10" height="10"><style>#target { width:70px !important; height:35px } svg { width:90px; height:30px }</style></svg>`,
			wantRatio: 2, wantWidth: 70, wantHeight: 35,
		},
		{
			name: "important named layer outranks inline important declaration",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" style="width:90px !important;height:45px !important"><style>@layer base { svg { width:60px !important; height:30px !important } }</style></svg>`,
			wantRatio: 2, wantWidth: 60, wantHeight: 30,
		},
		{
			name: "cyclic custom property uses var fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 2" style="--cycle:var(--cycle);width:var(--cycle, 80px);height:40px"/>`,
			wantRatio: 2, wantWidth: 80, wantHeight: 40,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			ratio, ok := svgIntrinsicAspectRatio(root)
			if !ok || math.Abs(ratio-tt.wantRatio) > 1e-12 {
				t.Fatalf("svgIntrinsicAspectRatio() = (%g,%v), want (%g,true)", ratio, ok, tt.wantRatio)
			}
			width, height := svgEmbeddedIntrinsicDimensions(root, ratio, ok)
			if math.Abs(width-tt.wantWidth) > 1e-9 || math.Abs(height-tt.wantHeight) > 1e-9 {
				t.Fatalf("intrinsic dimensions = (%g,%g), want (%g,%g)", width, height, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

// L808: CSS-computed embedded SVG intrinsic dimensions propagate through the
// actual image element sizing and rendering path, not only the metadata helpers.
func TestEmbeddedSVGImageUsesComputedCSSIntrinsicDimensionsEndToEnd(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><style>svg { width:60px; height:20px }</style><rect width="100%" height="100%" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
		<image x="2" y="2" width="auto" height="auto" href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 80, 40, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	want := floatBounds{minX:2, minY:2, maxX:62, maxY:22, valid:true}
	if bounds != want { t.Fatalf("computed CSS intrinsic bounds = %#v, want %#v", bounds, want) }
	rendered, err := Render(src, Options{Width:80, Height:40})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	pixel := color.NRGBAModel.Convert(rendered.At(30, 10)).(color.NRGBA)
	if pixel.A < 240 || pixel.R < 200 || pixel.G > 60 || pixel.B > 70 {
		t.Fatalf("computed CSS intrinsic rendered pixel = %#v, want opaque red", pixel)
	}
}


// L809: the 300x150 default object size is a fallback, not an intrinsic
// aspect ratio. With no natural ratio, a single specified image axis must use
// the other natural dimension when present, otherwise the corresponding
// default-object dimension.
func TestEmbeddedSVGWithoutIntrinsicRatioUsesDefaultObjectSizing(t *testing.T) {
	tests := []struct {
		name, child, width, height string
		wantWidth, wantHeight float64
	}{
		{
			name: "no natural dimensions and width specified",
			child: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "100", height: "auto", wantWidth: 100, wantHeight: 150,
		},
		{
			name: "no natural dimensions and height specified",
			child: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "100", wantWidth: 300, wantHeight: 100,
		},
		{
			name: "both dimensions auto use default object size",
			child: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "auto", wantWidth: 300, wantHeight: 150,
		},
		{
			name: "natural width only does not invent a ratio",
			child: `<svg xmlns="http://www.w3.org/2000/svg" width="40"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "auto", wantWidth: 40, wantHeight: 150,
		},
		{
			name: "natural width supplies auto width without ratio",
			child: `<svg xmlns="http://www.w3.org/2000/svg" width="40"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "30", wantWidth: 40, wantHeight: 30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(tt.child))
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="250" viewBox="0 0 400 250">
				<image x="10" y="10" width="`+tt.width+`" height="`+tt.height+`" preserveAspectRatio="xMaxYMax meet" href="`+href+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 400, 250, 16, 16, nil)
			if err != nil { t.Fatalf("image bounds error = %v", err) }
			want := floatBounds{minX:10, minY:10, maxX:10+tt.wantWidth, maxY:10+tt.wantHeight, valid:true}
			if bounds != want { t.Fatalf("image bounds = %#v, want %#v", bounds, want) }
			rendered, err := Render(src, Options{Width:400, Height:250})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			pixel := color.NRGBAModel.Convert(rendered.At(int(10+tt.wantWidth/2), int(10+tt.wantHeight/2))).(color.NRGBA)
			if pixel.A < 240 || pixel.R < 200 || pixel.G > 60 || pixel.B > 70 {
				t.Fatalf("interior pixel = %#v, want opaque red", pixel)
			}
		})
	}
}


// L810: a viewBox supplies the intrinsic ratio, not intrinsic user-unit
// dimensions. The CSS default object size is contain-fitted to that ratio.
func TestEmbeddedSVGViewBoxOnlyRatioUsesDefaultObjectSize(t *testing.T) {
	tests := []struct {
		name, viewBox string
		wantWidth, wantHeight float64
	}{
		{name: "wide ratio", viewBox: "0 0 4 1", wantWidth: 300, wantHeight: 75},
		{name: "square ratio", viewBox: "0 0 1 1", wantWidth: 150, wantHeight: 150},
		{name: "tall ratio", viewBox: "0 0 1 4", wantWidth: 37.5, wantHeight: 150},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			child := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + tt.viewBox + `"><rect width="100%" height="100%" fill="#ff0000"/></svg>`
			href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="250" viewBox="0 0 400 250">
				<image x="10" y="10" width="auto" height="auto" href="` + href + `"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 400, 250, 16, 16, nil)
			if err != nil { t.Fatalf("image bounds error = %v", err) }
			want := floatBounds{minX: 10, minY: 10, maxX: 10 + tt.wantWidth, maxY: 10 + tt.wantHeight, valid: true}
			if !bounds.valid || math.Abs(bounds.minX-want.minX) > 1e-9 ||
				math.Abs(bounds.minY-want.minY) > 1e-9 ||
				math.Abs(bounds.maxX-want.maxX) > 1e-9 ||
				math.Abs(bounds.maxY-want.maxY) > 1e-9 {
				t.Fatalf("viewBox-only intrinsic bounds = %#v, want %#v", bounds, want)
			}
			rendered, err := Render(src, Options{Width: 400, Height: 250})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			pixel := color.NRGBAModel.Convert(rendered.At(int(10+tt.wantWidth/2), int(10+tt.wantHeight/2))).(color.NRGBA)
			if pixel.A < 240 || pixel.R < 200 || pixel.G > 60 || pixel.B > 70 {
				t.Fatalf("interior pixel = %#v, want opaque red", pixel)
			}
		})
	}
}

// SVG 2 uses absolute root width/height for the intrinsic ratio before the
// viewBox ratio. The viewBox still controls child-coordinate mapping only.
func TestEmbeddedSVGAbsoluteRootDimensionsOverrideViewBoxRatio(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 1 1"><rect width="1" height="1" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<image x="5" y="5" width="auto" height="auto" href="` + href + `"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 100, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	want := floatBounds{minX: 5, minY: 5, maxX: 45, maxY: 25, valid: true}
	if bounds != want { t.Fatalf("absolute-dimension ratio bounds = %#v, want %#v", bounds, want) }
}


// L811: embedded SVG root min/max constraints affect its used viewport, but
// must not be confused with the natural dimensions/ratio metadata consumed by
// the referencing image's default sizing algorithm.
func TestEmbeddedSVGIntrinsicSizingKeepsRootMinMaxSeparate(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"
		width="40" height="20" viewBox="0 0 4 2"
		style="min-width:100px;max-width:30px;min-height:40px;max-height:10px"/>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	ratio, ok := svgIntrinsicAspectRatio(root)
	if !ok || math.Abs(ratio-2) > 1e-12 {
		t.Fatalf("intrinsic ratio = (%g,%v), want (2,true)", ratio, ok)
	}
	width, height, hasWidth, hasHeight, hasRatio := svgEmbeddedIntrinsicSizing(root, ratio, ok)
	if !hasWidth || !hasHeight || !hasRatio || width != 40 || height != 20 {
		t.Fatalf("intrinsic sizing = (%g,%g,%v,%v,%v), want (40,20,true,true,true)",
			width, height, hasWidth, hasHeight, hasRatio)
	}
	if got := rootSVGConstrainDimension(root, "width", width, 300); got != 100 {
		t.Fatalf("used root width after min/max = %g, want 100 (minimum wins)", got)
	}
	if got := rootSVGConstrainDimension(root, "height", height, 150); got != 40 {
		t.Fatalf("used root height after min/max = %g, want 40 (minimum wins)", got)
	}
}

// L811: the referencing image's min/max constraints are applied to its
// concrete object dimensions independently of the embedded SVG's natural
// dimensions and natural aspect ratio.
func TestEmbeddedSVGImageMinMaxConstrainConcreteSizeIndependently(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 2"><rect width="4" height="2" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50">
		<image x="2" y="2" width="auto" height="auto"
			style="min-width:60px;max-width:70px;min-height:8px;max-height:10px"
			href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 50, 16, 16, nil)
	if err != nil { t.Fatalf("image bounds error = %v", err) }
	want := floatBounds{minX:2, minY:2, maxX:62, maxY:12, valid:true}
	if bounds != want { t.Fatalf("constrained embedded SVG bounds = %#v, want %#v", bounds, want) }
	rendered, err := Render(src, Options{Width:100, Height:50})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	pixel := color.NRGBAModel.Convert(rendered.At(30, 7)).(color.NRGBA)
	if pixel.A < 240 || pixel.R < 200 || pixel.G > 60 || pixel.B > 70 {
		t.Fatalf("constrained embedded SVG pixel = %#v, want opaque red", pixel)
	}
}

// L811: non-square embedded SVG content exercises meet/slice/none and the
// image element's alignment choices. The embedded root's own preserveAspectRatio
// is deliberately different; only the referencing image controls the fit.
func TestEmbeddedSVGImagePreserveAspectRatioNonSquareAlignmentMatrix(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 2"
		preserveAspectRatio="xMaxYMax meet"><rect width="4" height="2" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	tests := []struct {
		name, par string
		top, bottom int
		fullViewport bool
	}{
		{name:"meet xMinYMin", par:"xMinYMin meet", top:2, bottom:6},
		{name:"meet xMidYMid", par:"xMidYMid meet", top:4, bottom:8},
		{name:"meet xMaxYMax", par:"xMaxYMax meet", top:6, bottom:10},
		{name:"slice xMinYMin", par:"xMinYMin slice", top:2, bottom:10, fullViewport:true},
		{name:"slice xMidYMid", par:"xMidYMid slice", top:2, bottom:10, fullViewport:true},
		{name:"slice xMaxYMax", par:"xMaxYMax slice", top:2, bottom:10, fullViewport:true},
		{name:"none", par:"none", top:2, bottom:10, fullViewport:true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<image x="2" y="2" width="8" height="8" preserveAspectRatio="`+tt.par+`" href="`+href+`"/>
			</svg>`)
			rendered, err := Render(src, Options{Width:12, Height:12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(rendered.At(x, y)).(color.NRGBA)
					inside := x >= 2 && x < 10 && y >= tt.top && y < tt.bottom
					if tt.fullViewport {
						inside = x >= 2 && x < 10 && y >= 2 && y < 10
					}
					if inside && got.A == 0 {
						t.Errorf("pixel (%d,%d) transparent inside %s", x, y, tt.par)
					}
					if !inside && got.A != 0 {
						t.Errorf("pixel (%d,%d) = %#v outside %s fit", x, y, got, tt.par)
					}
				}
			}
		})
	}
}


// L812: overflow on the embedded SVG document and overflow on the referencing
// image are independent clipping decisions. The embedded root may expand its
// painted raster, but the outer image still clips that paint by default.
func TestEmbeddedSVGRootOverflowAndReferencingImageClipMatrix(t *testing.T) {
	tests := []struct {
		name, rootOverflow, imageOverflow string
		wantBeyondRoot, wantBeyondImage bool
	}{
		{name:"root default, image default"},
		{name:"root hidden, image visible", rootOverflow:`overflow="hidden"`, imageOverflow:`overflow="visible"`},
		{name:"root visible, image default", rootOverflow:`overflow="visible"`, wantBeyondRoot:true},
		{name:"root visible, image hidden", rootOverflow:`overflow="visible"`, imageOverflow:`overflow="hidden"`, wantBeyondRoot:true},
		{name:"root visible, image visible", rootOverflow:`overflow="visible"`, imageOverflow:`overflow="visible"`, wantBeyondRoot:true, wantBeyondImage:true},
		{name:"root visible stylesheet, image visible", rootOverflow:`style="overflow:visible"`, imageOverflow:`overflow="visible"`, wantBeyondRoot:true, wantBeyondImage:true},
		{name:"root hidden stylesheet, image visible", rootOverflow:`style="overflow:hidden"`, imageOverflow:`overflow="visible"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			child := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"
				viewBox="0 0 10 10" `+tc.rootOverflow+`>
				<rect x="8" y="2" width="5" height="6" fill="#ff0000"/>
			</svg>`
			href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
			outer := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
				<image x="0" y="0" width="14" height="10" preserveAspectRatio="none" `+tc.imageOverflow+` href="`+href+`"/>
			</svg>`
			img, err := Render([]byte(outer), Options{Width:20, Height:10})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			insideViewport := color.NRGBAModel.Convert(img.At(13, 5)).(color.NRGBA)
			if tc.wantBeyondRoot {
				if insideViewport.R < 220 || insideViewport.G > 40 || insideViewport.B > 40 || insideViewport.A < 240 {
					t.Errorf("pixel beyond embedded root viewport = %#v, want overflow paint inside image positioning rect", insideViewport)
				}
			} else if insideViewport.A != 0 {
				t.Errorf("pixel beyond embedded root viewport = %#v, want transparent", insideViewport)
			}
			beyondImage := color.NRGBAModel.Convert(img.At(17, 5)).(color.NRGBA)
			if tc.wantBeyondImage {
				if beyondImage.R < 220 || beyondImage.G > 40 || beyondImage.B > 40 || beyondImage.A < 240 {
					t.Errorf("pixel beyond image positioning rectangle = %#v, want visible overflow", beyondImage)
				}
			} else if beyondImage.A != 0 {
				t.Errorf("pixel beyond image positioning rectangle = %#v, want clipped/transparent", beyondImage)
			}
		})
	}
}


// L812: embedded root min/max constraints are resolved from the normal CSS
// cascade, custom properties, and the supplied percentage reference. They
// remain a used-size constraint and do not rewrite intrinsic metadata.
func TestEmbeddedSVGRootMinMaxConstraintCascadeMatrix(t *testing.T) {
	tests := []struct {
		name, markup, axis string
		used, reference, want float64
	}{
		{name:"stylesheet minimum", markup:`<svg xmlns="http://www.w3.org/2000/svg"><style>svg { min-width:80px; }</style></svg>`, axis:"width", used:60, reference:200, want:80},
		{name:"inline overrides stylesheet", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="min-width:90px"><style>svg { min-width:80px; }</style><g/></svg>`, axis:"width", used:60, reference:200, want:90},
		{name:"custom property minimum", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="--minimum:110px; min-width:var(--minimum)"/>`, axis:"width", used:60, reference:200, want:110},
		{name:"percentage minimum", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="min-width:50%"/>`, axis:"width", used:60, reference:200, want:100},
		{name:"percentage maximum", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="max-width:50%"/>`, axis:"width", used:150, reference:200, want:100},
		{name:"minimum wins conflicting maximum", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="min-width:120px;max-width:80px"/>`, axis:"width", used:100, reference:200, want:120},
		{name:"height percentage minimum", markup:`<svg xmlns="http://www.w3.org/2000/svg" style="min-height:25%"/>`, axis:"height", used:10, reference:160, want:40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tc.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			got := rootSVGConstrainDimension(root, tc.axis, tc.used, tc.reference)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("rootSVGConstrainDimension(%s, %g, %g) = %g, want %g",
					tc.axis, tc.used, tc.reference, got, tc.want)
			}
		})
	}
}


// L813: exercise both alignment axes with wide and tall intrinsic ratios.
// A single wide source cannot expose horizontal meet alignment or vertical
// slice alignment, so the portrait cases are deliberately paired here.
func TestParseImagePreserveAspectRatioDeferPrefix(t *testing.T) {
	for _, tc := range []struct {
		value, wantAlign, wantMode string
		wantError bool
	}{
		{value: "defer xMinYMin meet", wantAlign: "xMinYMin", wantMode: "meet"},
		{value: "defer xMaxYMax slice", wantAlign: "xMaxYMax", wantMode: "slice"},
		{value: "defer none", wantAlign: "none", wantMode: "meet"},
		{value: "defer", wantError: true},
		{value: "defer xMinYMin meet slice", wantError: true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			align, mode, err := parseImagePreserveAspectRatio(tc.value)
			if (err != nil) != tc.wantError {
				t.Fatalf("parseImagePreserveAspectRatio(%q) error = %v, wantError=%v", tc.value, err, tc.wantError)
			}
			if err == nil && (align != tc.wantAlign || mode != tc.wantMode) {
				t.Fatalf("parseImagePreserveAspectRatio(%q) = (%q,%q), want (%q,%q)", tc.value, align, mode, tc.wantAlign, tc.wantMode)
			}
		})
	}
}

func TestEmbeddedSVGImagePreserveAspectRatioNineWayAlignment(t *testing.T) {
	tests := []struct {
		name, viewBox, par string
		want image.Rectangle
	}{
		{name:"wide meet xMinYMin", viewBox:"0 0 4 2", par:"xMinYMin meet", want:image.Rect(4,3,8,5)},
		{name:"wide meet xMidYMin", viewBox:"0 0 4 2", par:"xMidYMin meet", want:image.Rect(4,3,8,5)},
		{name:"wide meet xMaxYMin", viewBox:"0 0 4 2", par:"xMaxYMin meet", want:image.Rect(4,3,8,5)},
		{name:"wide meet xMinYMid", viewBox:"0 0 4 2", par:"xMinYMid meet", want:image.Rect(4,5,8,7)},
		{name:"wide meet xMidYMid", viewBox:"0 0 4 2", par:"xMidYMid meet", want:image.Rect(4,5,8,7)},
		{name:"wide meet xMaxYMid", viewBox:"0 0 4 2", par:"xMaxYMid meet", want:image.Rect(4,5,8,7)},
		{name:"wide meet xMinYMax", viewBox:"0 0 4 2", par:"xMinYMax meet", want:image.Rect(4,7,8,9)},
		{name:"wide meet xMidYMax", viewBox:"0 0 4 2", par:"xMidYMax meet", want:image.Rect(4,7,8,9)},
		{name:"wide meet xMaxYMax", viewBox:"0 0 4 2", par:"xMaxYMax meet", want:image.Rect(4,7,8,9)},
		{name:"wide slice xMinYMin", viewBox:"0 0 4 2", par:"xMinYMin slice", want:image.Rect(6,4,10,8)},
		{name:"wide slice xMidYMid", viewBox:"0 0 4 2", par:"xMidYMid slice", want:image.Rect(2,4,10,8)},
		{name:"wide slice xMaxYMax", viewBox:"0 0 4 2", par:"xMaxYMax slice", want:image.Rect(2,4,6,8)},
		{name:"tall meet xMinYMin", viewBox:"0 0 2 4", par:"xMinYMin meet", want:image.Rect(3,4,5,8)},
		{name:"tall meet xMidYMid", viewBox:"0 0 2 4", par:"xMidYMid meet", want:image.Rect(5,4,7,8)},
		{name:"tall meet xMaxYMax", viewBox:"0 0 2 4", par:"xMaxYMax meet", want:image.Rect(7,4,9,8)},
		{name:"tall slice xMinYMin", viewBox:"0 0 2 4", par:"xMinYMin slice", want:image.Rect(4,6,8,10)},
		{name:"tall slice xMidYMid", viewBox:"0 0 2 4", par:"xMidYMid slice", want:image.Rect(4,2,8,10)},
		{name:"tall slice xMaxYMax", viewBox:"0 0 2 4", par:"xMaxYMax slice", want:image.Rect(4,2,8,6)},
		{name:"defer matches meet alignment", viewBox:"0 0 4 2", par:"defer xMinYMin meet", want:image.Rect(4,3,8,5)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var child string
			if strings.Contains(tc.name, "wide") || strings.Contains(tc.name, "defer") {
				child = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="`+tc.viewBox+`"><rect x="1" y="0.5" width="2" height="1" fill="#ff0000"/></svg>`
			} else {
				child = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="`+tc.viewBox+`"><rect x="0.5" y="1" width="1" height="2" fill="#ff0000"/></svg>`
			}
			href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<image x="2" y="2" width="8" height="8" preserveAspectRatio="`+tc.par+`" href="`+href+`"/>
			</svg>`)
			rendered, err := Render(src, Options{Width:12, Height:12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for y:=0; y<12; y++ { for x:=0; x<12; x++ {
				got := color.NRGBAModel.Convert(rendered.At(x,y)).(color.NRGBA)
				inside := x>=tc.want.Min.X && x<tc.want.Max.X && y>=tc.want.Min.Y && y<tc.want.Max.Y
				if inside && got.A==0 { t.Errorf("pixel (%d,%d) transparent inside expected fit %v",x,y,tc.want) }
				if !inside && got.A!=0 { t.Errorf("pixel (%d,%d)=%#v outside expected fit %v",x,y,got,tc.want) }
			} }
		})
	}
}

// L813: fractional positioning dimensions must remain exact in geometry
// bounds instead of being rounded to the embedded raster's pixel grid.
func TestEmbeddedSVGImageFractionalPositioningBounds(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 2"><rect width="4" height="2" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<image x="2.25" y="1.5" width="8.5" height="8.25" preserveAspectRatio="none" href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	got, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 20, 16, 16, 16, nil)
	if err != nil { t.Fatalf("image geometry bounds error = %v", err) }
	want := floatBounds{minX:2.25, minY:1.5, maxX:10.75, maxY:9.75, valid:true}
	if got != want { t.Fatalf("fractional embedded image bounds = %#v, want %#v", got, want) }
	rendered, err := Render(src, Options{Width:20, Height:16})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(rendered.At(6,5)).(color.NRGBA)
	if inside.A < 240 || inside.R < 220 || inside.G > 40 || inside.B > 40 {
		t.Fatalf("fractional image interior pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(rendered.At(12,5)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("pixel beyond fractional image bounds = %#v, want transparent", outside) }
}


// L814: image geometry properties use the CSS cascade over presentation
// attributes consistently for geometry queries and raster placement.
func TestImageCSSGeometryCascadeAgainstPresentationAttributes(t *testing.T) {
	tests := []struct {
		name, stylesheet, inline string
		want floatBounds
	}{
		{name:"stylesheet overrides all presentation hints", stylesheet:`<style>image { x:10px; y:5px; width:40px; height:20px }</style>`, want:floatBounds{minX:10,minY:5,maxX:50,maxY:25,valid:true}},
		{name:"more specific selector wins", stylesheet:`<style>image { width:30px } image#target { width:40px }</style>`, want:floatBounds{minX:0,minY:0,maxX:40,maxY:50,valid:true}},
		{name:"later equal-specificity rule wins", stylesheet:`<style>image { width:30px } image { width:40px }</style>`, want:floatBounds{minX:0,minY:0,maxX:40,maxY:50,valid:true}},
		{name:"inline style wins normal stylesheet", stylesheet:`<style>image { width:40px }</style>`, inline:`style="width:50px"`, want:floatBounds{minX:0,minY:0,maxX:50,maxY:50,valid:true}},
		{name:"important stylesheet wins normal inline", stylesheet:`<style>image { width:35px !important }</style>`, inline:`style="width:50px"`, want:floatBounds{minX:0,minY:0,maxX:35,maxY:50,valid:true}},
		{name:"important inline wins important stylesheet", stylesheet:`<style>image { width:35px !important }</style>`, inline:`style="width:45px !important"`, want:floatBounds{minX:0,minY:0,maxX:45,maxY:50,valid:true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">`+tc.stylesheet+`
				<image id="target" x="0" y="0" width="80" height="50" `+tc.inline+` href="`+embeddedPNG(t)+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var node *svgNode
			for _, child := range root.children { if child.name == "image" { node = child; break } }
			if node == nil { t.Fatal("image node not found") }
			got, err := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 100, 60, 16, 16, nil)
			if err != nil { t.Fatalf("image geometry bounds error = %v", err) }
			if got != tc.want { t.Fatalf("image CSS cascade bounds = %#v, want %#v", got, tc.want) }
			rendered, err := Render(src, Options{Width:100, Height:60})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			insideX := int((tc.want.minX+tc.want.maxX)/2)
			insideY := int((tc.want.minY+tc.want.maxY)/2)
			inside := color.NRGBAModel.Convert(rendered.At(insideX,insideY)).(color.NRGBA)
			if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
				t.Errorf("pixel inside cascaded image bounds = %#v, want opaque image color", inside)
			}
			outsideX := int(tc.want.maxX)
			if outsideX < 100 {
				outside := color.NRGBAModel.Convert(rendered.At(outsideX,insideY)).(color.NRGBA)
				if outside.A != 0 { t.Errorf("pixel at right edge (%d,%d) = %#v, want transparent", outsideX,insideY,outside) }
			}
		})
	}
}


// L815: CSS-wide geometry keywords and invalid var() substitutions are
// computed before the image's used geometry; they must not revive lower
// priority XML presentation attributes after a reset or computed-value error.
func TestImageGeometryCSSWideAndInvalidComputedValues(t *testing.T) {
	tests := []struct {
		name, styles string
		wantX, wantY, wantWidth, wantHeight string
		checkBounds bool
	}{
		{
			name:"inline initial and unset reset presentation hints",
			styles:`style="x:initial;y:unset;width:initial;height:unset"`,
		},
		{
			name:"inline revert resets author geometry without reviving hints",
			styles:`style="x:revert;y:revert;width:revert;height:revert"`,
		},
		{
			name:"stylesheet revert resets author geometry without reviving hints",
			styles:`<style>image { x:revert; y:revert; width:revert; height:revert }</style>`,
		},
		{
			name:"stylesheet revert-layer exposes lower named layer",
			styles:`<style>@layer base { image { x:3px; y:4px; width:30px; height:20px } } @layer override { image { x:revert-layer; y:revert-layer; width:revert-layer; height:revert-layer } }</style>`,
			wantX:"3px", wantY:"4px", wantWidth:"30px", wantHeight:"20px", checkBounds:true,
		},
		{
			name:"inline revert-layer exposes named author layer",
			styles:`<style>@layer base { image { x:5px; y:6px; width:35px; height:25px } }</style> style="x:revert-layer;y:revert-layer;width:revert-layer;height:revert-layer"`,
			wantX:"5px", wantY:"6px", wantWidth:"35px", wantHeight:"25px", checkBounds:true,
		},
		{
			name:"var fallback and cyclic fallback are substituted",
			styles:`style="--cycle:var(--cycle);x:var(--missing, 7px);y:var(--cycle, 8px);width:var(--missing, 40px);height:var(--cycle, 20px)"`,
			wantX:"7px", wantY:"8px", wantWidth:"40px", wantHeight:"20px", checkBounds:true,
		},
		{
			name:"unresolved and cyclic variables use initial geometry",
			styles:`style="--cycle:var(--cycle);x:var(--missing);y:var(--cycle);width:var(--missing);height:var(--cycle)"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			styleMarkup := tc.styles
			var styleAttr string
			if strings.HasPrefix(styleMarkup, "style=") {
				styleAttr = styleMarkup
				styleMarkup = ""
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">`+styleMarkup+`
				<image x="11" y="12" width="70" height="40" `+styleAttr+` href="`+embeddedPNG(t)+`"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var node *svgNode
			for _, child := range root.children { if child.name == "image" { node = child; break } }
			if node == nil { t.Fatal("image node not found") }
			got := []string{
				svgGeometryProperty(node, "x"),
				svgGeometryProperty(node, "y"),
				svgGeometryProperty(node, "width"),
				svgGeometryProperty(node, "height"),
			}
			want := []string{tc.wantX, tc.wantY, tc.wantWidth, tc.wantHeight}
			for i, property := range []string{"x", "y", "width", "height"} {
				if got[i] != want[i] {
					t.Errorf("svgGeometryProperty(%q) = %q, want %q", property, got[i], want[i])
				}
			}
			if tc.checkBounds {
				bounds, boundsErr := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 100, 60, 16, 16, nil)
				if boundsErr != nil { t.Fatalf("image geometry bounds error = %v", boundsErr) }
				wantBounds := floatBounds{minX:number(tc.wantX,0), minY:number(tc.wantY,0), maxX:number(tc.wantX,0)+number(tc.wantWidth,0), maxY:number(tc.wantY,0)+number(tc.wantHeight,0), valid:true}
				if bounds != wantBounds { t.Errorf("image geometry bounds = %#v, want %#v", bounds, wantBounds) }
			}
		})
	}
}


// L815: stylesheet rules apply regardless of whether their style element
// appears before or after the target image; later style sheets still win
// equal-specificity declarations by document order.
func TestImageCSSGeometryStylesheetAfterTargetElement(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<image id="target" x="1" y="2" width="70" height="40" href="`+embeddedPNG(t)+`"/>
		<style>image { x:8px; y:9px; width:30px; height:20px }</style>
		<style>image#target { x:12px; width:40px }</style>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var node *svgNode
	for _, child := range root.children { if child.name == "image" { node = child; break } }
	if node == nil { t.Fatal("image node not found") }
	want := []string{"12px", "9px", "40px", "20px"}
	for i, property := range []string{"x", "y", "width", "height"} {
		if got := svgGeometryProperty(node, property); got != want[i] {
			t.Errorf("svgGeometryProperty(%q) = %q, want %q", property, got, want[i])
		}
	}
	bounds, err := nodeGeometryBoundsWithViewport(node, nil, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("image geometry bounds error = %v", err) }
	wantBounds := floatBounds{minX:12, minY:9, maxX:52, maxY:29, valid:true}
	if bounds != wantBounds { t.Errorf("image geometry bounds = %#v, want %#v", bounds, wantBounds) }
}


// L816: keep the SVG 2 geometry-property host matrix distinct from XML
// presentation-attribute mapping. In particular, nested svg, use, symbol,
// and non-SVG namespace elements must not accidentally accept CSS geometry
// properties just because similarly named XML attributes exist.
func TestSVGGeometryCSSPropertyApplicabilityMatrix(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		element string
		namespace string
		property string
		applies bool
	}{
		{"svg", svgNS, "x", true}, {"svg", svgNS, "y", true},
		{"svg", svgNS, "width", true}, {"svg", svgNS, "height", true},
		{"circle", svgNS, "cx", true}, {"circle", svgNS, "cy", true}, {"circle", svgNS, "r", true},
		{"circle", svgNS, "rx", false}, {"circle", svgNS, "ry", false},
		{"ellipse", svgNS, "cx", true}, {"ellipse", svgNS, "cy", true},
		{"ellipse", svgNS, "r", false}, {"ellipse", svgNS, "rx", true}, {"ellipse", svgNS, "ry", true},
		{"rect", svgNS, "rx", true}, {"rect", svgNS, "ry", true},
		{"rect", svgNS, "x", true}, {"rect", svgNS, "y", true},
		{"rect", svgNS, "width", true}, {"rect", svgNS, "height", true},
		{"image", svgNS, "x", true}, {"image", svgNS, "y", true},
		{"image", svgNS, "width", true}, {"image", svgNS, "height", true},
		{"foreignObject", svgNS, "x", true}, {"foreignObject", svgNS, "y", true},
		{"foreignObject", svgNS, "width", true}, {"foreignObject", svgNS, "height", true},
		{"use", svgNS, "x", false}, {"use", svgNS, "y", false},
		{"use", svgNS, "width", false}, {"use", svgNS, "height", false},
		{"symbol", svgNS, "x", false}, {"symbol", svgNS, "y", false},
		{"symbol", svgNS, "width", false}, {"symbol", svgNS, "height", false},
		{"g", svgNS, "x", false}, {"g", svgNS, "y", false},
		{"g", svgNS, "width", false}, {"g", svgNS, "height", false},
		{"rect", "http://www.w3.org/1999/xhtml", "x", false},
		{"rect", "http://www.w3.org/1999/xhtml", "width", false},
	}
	for _, tc := range tests {
		t.Run(tc.element+"/"+tc.property+"/"+tc.namespace, func(t *testing.T) {
			node := &svgNode{
				name: tc.element,
				namespaceURI: tc.namespace,
				attrs: map[string]string{
					tc.property: "9",
					"style": tc.property + ":17px",
				},
			}
			if got := svgGeometryCSSPropertyApplies(node, tc.property); got != tc.applies {
				t.Fatalf("svgGeometryCSSPropertyApplies(%s) = %v, want %v", tc.property, got, tc.applies)
			}
			got := svgGeometryProperty(node, tc.property)
			want := ""
			if tc.applies {
				want = "17px"
			} else if svgGeometryPresentationAttributeApplies(node, tc.property) {
				want = "9"
			}
			if got != want {
				t.Errorf("svgGeometryProperty(%s) = %q, want %q", tc.property, got, want)
			}
		})
	}

	// The outermost svg is the only SVG host that accepts CSS width/height.
	root := &svgNode{name:"svg", namespaceURI:svgNS, attrs:map[string]string{"style":"width:70px;height:40px"}}
	nested := &svgNode{name:"svg", namespaceURI:svgNS, parent:root, attrs:map[string]string{"style":"width:70px;height:40px"}}
	want := map[string]string{"width": "70px", "height": "40px"}
	for _, property := range []string{"width", "height"} {
		if got := svgGeometryProperty(root, property); got != want[property] {
			t.Errorf("outermost svg %s = %q, want %s", property, got, want[property])
		}
		if got := svgGeometryProperty(nested, property); got != "" {
			t.Errorf("nested svg %s = %q, want ignored CSS property", property, got)
		}
	}
}


// L817: negative geometry values have property-specific semantics. Position
// coordinates remain signed; negative size/radius values are not rendered.
func TestSVGGeometryNegativeValueSemantics(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		name, element, property, attribute, css string
		wantCSS string
		wantPresentation string
	}{
		{"negative cx remains valid", "circle", "cx", "-3", "", "-3", "-3"},
		{"negative cy remains valid", "ellipse", "cy", "-4", "", "-4", "-4"},
		{"negative x remains valid", "rect", "x", "-5", "", "-5", "-5"},
		{"negative y remains valid", "image", "y", "-6", "", "-6", "-6"},
		{"negative circle radius computes to initial zero", "circle", "r", "", "r:-7px", "", ""},
		{"negative rect rx computes to initial auto", "rect", "rx", "", "rx:-8px", "", ""},
		{"negative ellipse ry computes to initial auto", "ellipse", "ry", "", "ry:-9px", "", ""},
		{"negative CSS width computes to initial auto", "rect", "width", "", "width:-10px", "", ""},
		{"negative CSS height computes to initial auto", "rect", "height", "", "height:-11px", "", ""},
		{"negative CSS width from var() computes to initial auto", "rect", "width", "24", "--negative:-16px;width:var(--negative)", "", ""},
		{"negative CSS height overrides positive presentation hint", "rect", "height", "25", "height:-17px", "", ""},
		{"negative presentation width is invalid", "rect", "width", "-12", "", "", ""},
		{"negative presentation height is invalid", "image", "height", "-13", "", "", ""},
		{"negative presentation radius is invalid", "circle", "r", "-14", "", "", ""},
		{"negative presentation rx is invalid", "rect", "rx", "-15", "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{}
			if tc.attribute != "" { attrs[tc.property] = tc.attribute }
			if tc.css != "" { attrs["style"] = tc.css }
			node := &svgNode{name:tc.element, namespaceURI:svgNS, attrs:attrs}
			if got := svgGeometryProperty(node, tc.property); got != tc.wantCSS {
				t.Fatalf("svgGeometryProperty(%q) = %q, want %q", tc.property, got, tc.wantCSS)
			}
			if tc.wantPresentation != "" {
				if got, ok := styleProperty(node, tc.property); !ok || got != tc.wantPresentation {
					t.Errorf("presentation styleProperty(%q) = (%q,%v), want (%q,true)", tc.property, got, ok, tc.wantPresentation)
				}
			}
			if tc.css != "" && (tc.property == "width" || tc.property == "height") {
				// The negative declaration must stay the cascade winner even
				// though its computed geometry value resolves to auto/initial.
				if raw, ok := styleProperty(node, tc.property); !ok || strings.TrimSpace(raw) == "" {
					t.Errorf("negative CSS %s did not remain the cascade winner: (%q,%v)", tc.property, raw, ok)
				}
			}
		})
	}

	if got := svgCircleRadius("-7px", 100, 100, 16, 16); got != 0 {
		t.Errorf("negative circle radius used value = %v, want 0", got)
	}
	if rx, ry := svgRectCornerRadii("-8px", "4px", 100, 100, 40, 30, 16, 16); rx != 4 || ry != 4 {
		t.Errorf("rect corner radii with negative rx = (%v,%v), want (4,4) via auto counterpart", rx, ry)
	}
	if rx, ry := svgEllipseRadii("3px", "-9px", 100, 100, 16, 16); rx != 3 || ry != 3 {
		t.Errorf("ellipse radii with negative ry = (%v,%v), want (3,3) via auto counterpart", rx, ry)
	}
}


// L818: exercise negative geometry values through parsing, layout and rasterization.
func TestSVGNegativeGeometryValuesRenderWithPropertySpecificUsedValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="-10 -5 20 10">
		<rect x="-8" y="-3" width="5" height="4" fill="red"/>
		<circle cx="0" cy="0" r="-3" fill="blue"/>
		<rect x="1" y="-3" style="width:-5px;height:4px" fill="green"/>
		<ellipse cx="5" cy="0" rx="-2" ry="2" fill="lime"/>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	pixel := func(x, y int) color.NRGBA {
		t.Helper()
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	red := pixel(2, 2)
	if red.R < 200 || red.G > 60 || red.B > 60 || red.A < 240 {
		t.Errorf("negative-coordinate rect pixel = %#v, want opaque red", red)
	}
	for _, point := range []struct{x,y int; name string}{
		{10, 5, "negative-radius circle"},
		{11, 2, "negative-width rectangle"},
	} {
		got := pixel(point.x, point.y)
		if got.A != 0 {
			t.Errorf("%s pixel = %#v, want transparent", point.name, got)
		}
	}
	ellipse := pixel(15, 5)
	if ellipse.G < 180 || ellipse.R > 80 || ellipse.B > 80 || ellipse.A < 240 {
		t.Errorf("ellipse with negative rx and positive ry pixel = %#v, want opaque lime", ellipse)
	}
}


// L818: min/max sizing constraints apply to SVG rect and foreignObject geometry
// independently on each axis; unlike auto-sized images, they do not transfer
// through an intrinsic aspect ratio.
func TestSVGGeometryMinMaxConstraintsOnRectAndForeignObject(t *testing.T) {
	tests := []struct {
		name, element, style string
		width, height, viewportWidth, viewportHeight float64
		wantWidth, wantHeight float64
	}{
		{
			name:"rect minimum wins over smaller maximum on both axes",
			element:"rect",
			style:"min-width:8px;max-width:6px;min-height:5px;max-height:3px",
			width:4, height:2, viewportWidth:20, viewportHeight:12,
			wantWidth:8, wantHeight:5,
		},
		{
			name:"rect percentage constraints use corresponding viewport axes",
			element:"rect",
			style:"min-width:50%;max-height:25%",
			width:4, height:8, viewportWidth:20, viewportHeight:12,
			wantWidth:10, wantHeight:3,
		},
		{
			name:"foreignObject receives independent axis constraints",
			element:"foreignObject",
			style:"min-width:9px;max-height:4px",
			width:4, height:8, viewportWidth:20, viewportHeight:12,
			wantWidth:9, wantHeight:4,
		},
		{
			name:"CSS-wide initial and unset remove constraints",
			element:"rect",
			style:"min-width:initial;max-height:unset",
			width:4, height:8, viewportWidth:20, viewportHeight:12,
			wantWidth:4, wantHeight:8,
		},
		{
			name:"unresolved custom property constraint is ignored",
			element:"rect",
			style:"min-width:var(--missing);max-height:var(--missing)",
			width:4, height:8, viewportWidth:20, viewportHeight:12,
			wantWidth:4, wantHeight:8,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			markup := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g">
				<%s width="%g" height="%g" style="%s"/>
			</svg>`, tc.viewportWidth, tc.viewportHeight, tc.element, tc.width, tc.height, tc.style)
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil,
				tc.viewportWidth, tc.viewportHeight, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 ||
				bounds.maxX != tc.wantWidth || bounds.maxY != tc.wantHeight {
				t.Fatalf("constrained bounds = %#v, want [0,0]-[%g,%g]",
					bounds, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}


// L827: CSS stylesheet cascade and inherited custom properties feed the
// SVG geometry min/max used-value path, rather than only helper-level var() tests.
func TestSVGGeometryMinMaxStylesheetCustomPropertyIntegration(t *testing.T) {
	tests := []struct {
		name, markup string
		want float64
	}{
		{
			name: "stylesheet custom property supplies geometry constraint",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --limit: 80px; min-width: var(--limit); }</style><rect width="20" height="10"/></svg>`,
			want: 80,
		},
		{
			name: "custom property inherits from ancestor inline style",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--limit: 70px"><rect width="20" height="10" style="min-width:var(--limit)"/></svg>`,
			want: 70,
		},
		{
			name: "inline custom property overrides stylesheet custom property",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --limit: 40px; min-width: var(--limit); }</style><rect width="20" height="10" style="--limit: 65px"/></svg>`,
			want: 65,
		},
		{
			name: "important stylesheet custom property beats normal inline",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --limit: 85px !important; min-width: var(--limit); }</style><rect width="20" height="10" style="--limit: 55px"/></svg>`,
			want: 85,
		},
		{
			name: "important inline custom property beats important stylesheet",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --limit: 45px !important; min-width: var(--limit); }</style><rect width="20" height="10" style="--limit: 75px !important"/></svg>`,
			want: 75,
		},
		{
			name: "nested custom property fallback chain",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --outer: var(--missing, var(--inner)); --inner: 35px; min-width: var(--outer); }</style><rect width="20" height="10"/></svg>`,
			want: 35,
		},
		{
			name: "cyclic stylesheet custom property uses fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>rect { --a: var(--b); --b: var(--a); min-width: var(--a, 95px); }</style><rect width="20" height="10"/></svg>`,
			want: 95,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tc.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var target *svgNode
			var walk func(*svgNode)
			walk = func(n *svgNode) {
				if n == nil { return }
				if n.name == "rect" { target = n; return }
				for _, child := range n.children { walk(child); if target != nil { return } }
			}
			walk(root)
			if target == nil { t.Fatal("rect target not found") }
			minimum, _, hasMinimum, _ := svgGeometrySizeConstraintValues(target, "width", 200, 16, 16)
			if !hasMinimum || math.Abs(minimum-tc.want) > 1e-9 {
				t.Fatalf("stylesheet min-width = (%g, %v), want (%g, true)", minimum, hasMinimum, tc.want)
			}
			bounds, err := nodeGeometryBoundsWithViewport(target, nil, make(map[string]bool), 200, 100, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || math.Abs(bounds.maxX-tc.want) > 1e-9 || math.Abs(bounds.maxY-10) > 1e-9 {
				t.Fatalf("render geometry bounds = %#v, want width %g and height 10", bounds, tc.want)
			}
		})
	}
}

// L828: custom properties inherit through the SVG element tree, while
// initial produces the guaranteed-invalid value and var() fallback is selected
// only when substitution itself is missing or invalid.
func TestSVGGeometryMinMaxCustomPropertyInheritanceAndInvalidValue(t *testing.T) {
	tests := []struct {
		name, markup string
		want float64
		has bool
	}{
		{
			name: "stylesheet custom property inherits through multiple ancestors",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>svg { --limit: 66px; }</style><g><g><rect width="20" height="10" style="min-width:var(--limit)"/></g></g></svg>`,
			want: 66, has: true,
		},
		{
			name: "child custom property overrides inherited parent",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--limit: 70px"><g><rect width="20" height="10" style="--limit:45px;min-width:var(--limit)"/></g></svg>`,
			want: 45, has: true,
		},
		{
			name: "explicit inherit uses parent custom property",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--limit: 72px"><rect width="20" height="10" style="--limit:inherit;min-width:var(--limit)"/></svg>`,
			want: 72, has: true,
		},
		{
			name: "unset custom property inherits parent value",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--limit: 74px"><rect width="20" height="10" style="--limit:unset;min-width:var(--limit)"/></svg>`,
			want: 74, has: true,
		},
		{
			name: "initial custom property activates var fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--limit: 74px"><rect width="20" height="10" style="--limit:initial;min-width:var(--limit, 31px)"/></svg>`,
			want: 31, has: true,
		},
		{
			name: "existing invalid custom property does not activate var fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="20" height="10" style="--limit:red;min-width:var(--limit, 31px)"/></svg>`,
			has: false,
		},
		{
			name: "invalid custom property caused by missing nested reference activates outer fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="20" height="10" style="--limit:var(--missing);min-width:var(--limit, 32px)"/></svg>`,
			want: 32, has: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tc.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var target *svgNode
			var walk func(*svgNode)
			walk = func(n *svgNode) {
				if n == nil { return }
				if n.name == "rect" { target = n; return }
				for _, child := range n.children { walk(child); if target != nil { return } }
			}
			walk(root)
			if target == nil { t.Fatal("rect target not found") }
			minimum, _, hasMinimum, _ := svgGeometrySizeConstraintValues(target, "width", 200, 16, 16)
			if hasMinimum != tc.has {
				t.Fatalf("minimum presence = %v, want %v (value %g)", hasMinimum, tc.has, minimum)
			}
			if tc.has && math.Abs(minimum-tc.want) > 1e-9 {
				t.Fatalf("minimum = %g, want %g", minimum, tc.want)
			}
		})
	}
}

// L819: min/max geometry constraints reject negative or unresolved computed
// values while retaining supported absolute, percentage, and var()-resolved
// lengths. Keep the matrix beside the existing geometry constraint tests.
func TestSVGGeometryMinMaxConstraintValueResolutionMatrix(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		name, style string
		viewport float64
		wantMin, wantMax float64
		hasMin, hasMax bool
	}{
		{name: "negative minimum is invalid", style: "min-width:-1px;max-width:40px", viewport: 100, wantMax: 40, hasMax: true},
		{name: "negative maximum is invalid", style: "min-width:10px;max-width:-1px", viewport: 100, wantMin: 10, hasMin: true},
		{name: "negative variable substitution is invalid", style: "--limit:-12px;min-width:var(--limit);max-width:60px", viewport: 100, wantMax: 60, hasMax: true},
		{name: "positive variable substitution is accepted", style: "--limit:18px;min-width:var(--limit)", viewport: 100, wantMin: 18, hasMin: true},
		{name: "variable fallback is accepted", style: "min-width:var(--missing, 22px)", viewport: 100, wantMin: 22, hasMin: true},
		{name: "percentage uses the matching viewport axis", style: "min-width:25%;max-width:75%", viewport: 200, wantMin: 50, wantMax: 150, hasMin: true, hasMax: true},
		{name: "min above max normalizes maximum to minimum", style: "min-width:80px;max-width:20px", viewport: 100, wantMin: 80, wantMax: 80, hasMin: true, hasMax: true},
		{name: "CSS-wide initial removes both constraints", style: "min-width:initial;max-width:unset", viewport: 100},
		{name: "auto and none do not create constraints", style: "min-width:auto;max-width:none", viewport: 100},
		{name: "unresolved variable does not create a constraint", style: "min-width:var(--missing);max-width:var(--missing)", viewport: 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "rect", namespaceURI: svgNS, attrs: map[string]string{"style": tc.style}}
			minimum, maximum, hasMinimum, hasMaximum := svgGeometrySizeConstraintValues(n, "width", tc.viewport, 16, 16)
			if hasMinimum != tc.hasMin || hasMaximum != tc.hasMax {
				t.Fatalf("constraint presence = (%v,%v), want (%v,%v); values=(%v,%v)",
					hasMinimum, hasMaximum, tc.hasMin, tc.hasMax, minimum, maximum)
			}
			if tc.hasMin && math.Abs(minimum-tc.wantMin) > 1e-9 {
				t.Errorf("minimum = %v, want %v", minimum, tc.wantMin)
			}
			if tc.hasMax && math.Abs(maximum-tc.wantMax) > 1e-9 {
				t.Errorf("maximum = %v, want %v", maximum, tc.wantMax)
			}
		})
	}
}


// L820: CSS Values math functions are resolved in SVG min/max geometry
// constraints; invalid dimensional arithmetic must not become a used value.
func TestSVGGeometryMinMaxCSSMathFunctionMatrix(t *testing.T) {
	tests := []struct {
		name, style string
		viewport float64
		wantMin, wantMax float64
		hasMin, hasMax bool
	}{
		{name: "calc addition", style: "min-width:calc(10px + 5px)", viewport: 100, wantMin: 15, hasMin: true},
		{name: "calc subtraction", style: "min-width:calc(20px - 5px)", viewport: 100, wantMin: 15, hasMin: true},
		{name: "calc comment whitespace", style: "min-width:calc(10px /* gap */ + 5px)", viewport: 100, wantMin: 15, hasMin: true},
		{name: "calc missing whitespace before plus is invalid", style: "min-width:calc(10px+ 5px)", viewport: 100},
		{name: "calc missing whitespace after minus is invalid", style: "min-width:calc(10px -5px)", viewport: 100},
		{name: "calc missing whitespace on both sides is invalid", style: "min-width:calc(10px+5px)", viewport: 100},
		{name: "comment does not create whitespace before plus", style: "min-width:calc(10px/**/+ 5px)", viewport: 100},
		{name: "unterminated CSS comment is invalid", style: "min-width:calc(10px /* gap + 5px)", viewport: 100},
		{name: "whitespace before function parenthesis is invalid", style: "min-width:calc (10px + 5px)", viewport: 100},
		{name: "comment between function name and parenthesis is removed", style: "min-width:calc/**/(10px + 5px)", viewport: 100, wantMin: 15, hasMin: true},
		{name: "unary negative number", style: "min-width:calc(-5px + 10px)", viewport: 100, wantMin: 5, hasMin: true},
		{name: "whitespace after unary sign is invalid", style: "min-width:calc(- 5px + 10px)", viewport: 100},
		{name: "calc multiplication and division", style: "min-width:calc(10px * 3 / 2)", viewport: 100, wantMin: 15, hasMin: true},
		{name: "mixed percentage and absolute length", style: "min-width:calc(10% + 5px)", viewport: 200, wantMin: 25, hasMin: true},
		{name: "percentage remains additive until basis", style: "min-width:calc(10% + 5%)", viewport: 200, wantMin: 30, hasMin: true},
		{name: "zero percentage preserves percentage compatibility", style: "min-width:calc(0% + 5px)", viewport: 200, wantMin: 5, hasMin: true},
		{name: "percentage and nonzero number are incompatible", style: "min-width:calc(10% + 2)", viewport: 200},
		{name: "zero number and percentage remain incompatible", style: "min-width:calc(0 + 10%)", viewport: 200},
		{name: "twenty percentage terms", style: "min-width:calc(1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1% + 1%)", viewport: 200, wantMin: 40, hasMin: true},
		{name: "nested min negative intermediate is not clamped early", style: "min-width:calc(min(calc(2px - 8px), 4px) + 10px)", viewport: 100, wantMin: 4, hasMin: true},
		{name: "negative percentage component", style: "min-width:calc(-10% + 30px)", viewport: 200, wantMin: 10, hasMin: true},
		{name: "percentage unary sign is preserved", style: "min-width:calc(+10% + 5px)", viewport: 200, wantMin: 25, hasMin: true},
		{name: "percentage result clamps after basis resolution", style: "min-width:calc(10% - 30px)", viewport: 200, wantMin: 0, hasMin: true},
		{name: "percentage multiplication scales deferred component", style: "min-width:calc(10% * 3)", viewport: 200, wantMin: 60, hasMin: true},
		{name: "mixed length percentage subtraction", style: "min-width:calc(50% - 10px)", viewport: 200, wantMin: 90, hasMin: true},
		{name: "mixed length percentage multiplication", style: "min-width:calc((10% + 5px) * 2)", viewport: 200, wantMin: 50, hasMin: true},
		{name: "mixed length percentage division", style: "min-width:calc((20% + 10px) / 2)", viewport: 200, wantMin: 25, hasMin: true},
		{name: "min compares mixed values after basis resolution", style: "min-width:min(30%, 50px)", viewport: 200, wantMin: 50, hasMin: true},
		{name: "max compares mixed values after basis resolution", style: "min-width:max(30%, 50px)", viewport: 200, wantMin: 60, hasMin: true},
		{name: "clamp compares mixed values after basis resolution", style: "min-width:clamp(20%, 40px, 60%)", viewport: 200, wantMin: 40, hasMin: true},
		{name: "nested calc", style: "min-width:calc(2 * calc(5px + 3px))", viewport: 100, wantMin: 16, hasMin: true},
		{name: "min function", style: "min-width:min(30px, 20px, 25px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "max function", style: "min-width:max(10px, 20px, 15px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "clamp function", style: "min-width:clamp(10px, 30px, 20px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "clamp preserves minimum when maximum is smaller", style: "min-width:clamp(30px, 20px, 10px)", viewport: 100, wantMin: 30, hasMin: true},
		{name: "clamp none lower endpoint", style: "min-width:clamp(none, 20px, 30px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "clamp none upper endpoint", style: "min-width:clamp(10px, 20px, none)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "clamp both endpoints none", style: "min-width:clamp(none, 20px, none)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "font relative unit", style: "min-width:calc(1em + 2rem)", viewport: 100, wantMin: 48, hasMin: true},
		{name: "CSS variable inside calc", style: "--gap:7px;min-width:calc(var(--gap) + 5px)", viewport: 100, wantMin: 12, hasMin: true},
		{name: "CSS variable fallback inside calc", style: "min-width:calc(var(--missing, 8px) + 4px)", viewport: 100, wantMin: 12, hasMin: true},
		{name: "division by zero is invalid", style: "min-width:calc(10px / 0)", viewport: 100},
		{name: "length multiplied by length is invalid", style: "min-width:calc(10px * 2px)", viewport: 100},
		{name: "length plus nonzero number is invalid", style: "min-width:calc(10px + 2)", viewport: 100},
		{name: "unitless zero plus length is invalid in calc", style: "min-width:calc(0 + 10px)", viewport: 100},
		{name: "length plus unitless zero is invalid in calc", style: "min-width:calc(10px + 0)", viewport: 100},
		{name: "negative result clamps to zero", style: "min-width:calc(2px - 5px)", viewport: 100, wantMin: 0, hasMin: true},
		{name: "negative min function result clamps to zero", style: "min-width:min(-5px, -2px)", viewport: 100, wantMin: 0, hasMin: true},
		{name: "negative max function result clamps to zero", style: "min-width:max(-5px, -2px)", viewport: 100, wantMin: 0, hasMin: true},
		{name: "negative clamp result clamps to zero", style: "min-width:clamp(-10px, -5px, -1px)", viewport: 100, wantMin: 0, hasMin: true},
		{name: "unresolved variable remains invalid", style: "min-width:calc(var(--missing) + 2px)", viewport: 100},
		{name: "positive scientific exponent", style: "min-width:calc(1.25e2px)", viewport: 100, wantMin: 125, hasMin: true},
		{name: "negative scientific exponent", style: "min-width:calc(1e-2px)", viewport: 100, wantMin: 0.01, hasMin: true},
		{name: "uppercase scientific exponent", style: "min-width:calc(2E+1px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "leading decimal point", style: "min-width:calc(.5px)", viewport: 100, wantMin: 0.5, hasMin: true},
		{name: "trailing decimal point", style: "min-width:calc(2.px)", viewport: 100, wantMin: 2, hasMin: true},
		{name: "missing exponent digits is invalid", style: "min-width:calc(1epx)", viewport: 100},
		{name: "missing exponent sign digits is invalid", style: "min-width:calc(1e+px)", viewport: 100},
		{name: "multiple decimal points is invalid", style: "min-width:calc(1.2.3px)", viewport: 100},
		{name: "integer dimension token", style: "min-width:calc(12px)", viewport: 100, wantMin: 12, hasMin: true},
		{name: "signed positive dimension token", style: "min-width:calc(+12px)", viewport: 100, wantMin: 12, hasMin: true},
		{name: "signed negative dimension token", style: "min-width:calc(-12px)", viewport: 100, wantMin: 0, hasMin: true},
		{name: "lowercase exponent without sign", style: "min-width:calc(1e3px)", viewport: 100, wantMin: 1000, hasMin: true},
		{name: "uppercase exponent without sign", style: "min-width:calc(1E3px)", viewport: 100, wantMin: 1000, hasMin: true},
		{name: "positive exponent with explicit sign", style: "min-width:calc(1e+2px)", viewport: 100, wantMin: 100, hasMin: true},
		{name: "fractional mantissa with exponent", style: "min-width:calc(.5e2px)", viewport: 100, wantMin: 50, hasMin: true},
		{name: "uppercase dimension unit", style: "min-width:calc(12PX)", viewport: 100, wantMin: 12, hasMin: true},
		{name: "unknown dimension unit is invalid", style: "min-width:calc(12pxt)", viewport: 100},
		{name: "dimension unit suffix cannot split", style: "min-width:calc(12pxfoo)", viewport: 100},
		{name: "whitespace separates number and unit", style: "min-width:calc(12 px)", viewport: 100},
		{name: "unitless integer is invalid for length", style: "min-width:calc(12)", viewport: 100},
		{name: "unitless exponent is invalid for length", style: "min-width:calc(1e2)", viewport: 100},
		{name: "incomplete exponent is invalid", style: "min-width:calc(1e)", viewport: 100},
		{name: "incomplete negative exponent is invalid", style: "min-width:calc(1e-)", viewport: 100},
		{name: "incomplete positive exponent is invalid", style: "min-width:calc(1e+)", viewport: 100},
		{name: "decimal point without digits is invalid", style: "min-width:calc(.px)", viewport: 100},
		{name: "bare decimal point is invalid", style: "min-width:calc(.)", viewport: 100},
		{name: "exponent followed by decimal is invalid", style: "min-width:calc(1e2.3px)", viewport: 100},
		{name: "multiple decimal points after integer is invalid", style: "min-width:calc(1.0.0px)", viewport: 100},
		{name: "repeated exponent marker is invalid", style: "min-width:calc(1e2e3px)", viewport: 100},
		{name: "CSS variable cycle uses fallback", style: "--a:var(--b);--b:var(--a);min-width:calc(var(--a, 5px) + 2px)", viewport: 100, wantMin: 7, hasMin: true},
		{name: "CSS variable cycle without fallback is invalid", style: "--a:var(--b);--b:var(--a);min-width:calc(var(--a) + 2px)", viewport: 100},
		{name: "CSS variable fallback for missing property", style: "min-width:calc(var(--not-defined, 1.5e1px) + 5px)", viewport: 100, wantMin: 20, hasMin: true},
		{name: "overflow is invalid", style: "min-width:calc(1e308px * 1e308)", viewport: 100},
		{name: "max expression is evaluated", style: "max-width:max(40px, calc(20% + 5px))", viewport: 200, wantMax: 45, hasMax: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "rect", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{"style": tc.style}}
			minimum, maximum, hasMinimum, hasMaximum := svgGeometrySizeConstraintValues(n, "width", tc.viewport, 16, 16)
			if hasMinimum != tc.hasMin || hasMaximum != tc.hasMax {
				t.Fatalf("constraint presence = (%v,%v), want (%v,%v); values=(%v,%v)",
					hasMinimum, hasMaximum, tc.hasMin, tc.hasMax, minimum, maximum)
			}
			if tc.hasMin && math.Abs(minimum-tc.wantMin) > 1e-9 { t.Errorf("minimum = %v, want %v", minimum, tc.wantMin) }
			if tc.hasMax && math.Abs(maximum-tc.wantMax) > 1e-9 { t.Errorf("maximum = %v, want %v", maximum, tc.wantMax) }
		})
	}
}


// L822: math expressions are range-checked at computed/used-value time.
// Negative calc results in non-negative geometry constraints clamp to zero,
// unlike a negative literal length which is rejected as an invalid value.
func TestSVGGeometryMinMaxCSSMathRangeClamping(t *testing.T) {
	tests := []struct {
		name, style string
		wantMin, wantMax float64
		hasMin, hasMax bool
	}{
		{name: "negative calculated minimum clamps to zero", style: "min-width:calc(3px - 8px)", wantMin: 0, hasMin: true},
		{name: "negative calculated maximum clamps to zero", style: "max-width:calc(3px - 8px)", wantMax: 0, hasMax: true},
		{name: "negative literal minimum remains invalid", style: "min-width:-5px"},
		{name: "negative literal maximum remains invalid", style: "max-width:-5px"},
		{name: "negative intermediate in max function", style: "min-width:max(calc(2px - 8px), 4px)", wantMin: 4, hasMin: true},
		{name: "negative intermediate in min function", style: "min-width:min(calc(2px - 8px), 4px)", wantMin: 0, hasMin: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "rect", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{"style": tc.style}}
			minimum, maximum, hasMinimum, hasMaximum := svgGeometrySizeConstraintValues(n, "width", 100, 16, 16)
			if hasMinimum != tc.hasMin || hasMaximum != tc.hasMax {
				t.Fatalf("constraint presence=(%v,%v), want (%v,%v)", hasMinimum, hasMaximum, tc.hasMin, tc.hasMax)
			}
			if tc.hasMin && math.Abs(minimum-tc.wantMin) > 1e-9 { t.Errorf("minimum=%v, want %v", minimum, tc.wantMin) }
			if tc.hasMax && math.Abs(maximum-tc.wantMax) > 1e-9 { t.Errorf("maximum=%v, want %v", maximum, tc.wantMax) }
		})
	}
}

func TestSVGGeometryMinMaxCSSMathRangeClampingRenderedBounds(t *testing.T) {
	tests := []struct {
		name, element, style string
		width, height float64
		wantWidth, wantHeight float64
	}{
		{name:"rect negative calculated min leaves intrinsic geometry", element:"rect", style:"min-width:calc(2px - 8px)", width:6, height:4, wantWidth:6, wantHeight:4},
		{name:"rect negative calculated max clamps used width to zero", element:"rect", style:"max-width:calc(2px - 8px)", width:6, height:4, wantWidth:0, wantHeight:4},
		{name:"foreignObject negative calculated min leaves geometry", element:"foreignObject", style:"min-width:calc(1px - 5px)", width:7, height:3, wantWidth:7, wantHeight:3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			markup := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12"><%s width="%g" height="%g" style="%s"/></svg>`,
				tc.element, tc.width, tc.height, tc.style)
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil, 20, 12, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if tc.wantWidth == 0 {
				if bounds.valid { t.Fatalf("bounds=%#v, want no painted geometry", bounds) }
				return
			}
			if !bounds.valid || math.Abs(bounds.maxX-bounds.minX-tc.wantWidth) > 1e-9 ||
				math.Abs(bounds.maxY-bounds.minY-tc.wantHeight) > 1e-9 {
				t.Fatalf("bounds=%#v, want size %gx%g", bounds, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}


// L829: percentage min/max geometry constraints use the active SVG viewport
// axis for rect, image, and foreignObject, including nested SVG viewports.
func TestSVGGeometryMinMaxPercentagesUseElementViewportAxis(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120">`
	tests := []struct {
		name, markup, target string
		viewportWidth, viewportHeight float64
		wantWidth, wantHeight float64
	}{
		{
			name: "rect in nested non-square viewport",
			markup: prefix + `<svg id="target" x="10" y="5" width="120" height="60" viewBox="0 0 120 60"><rect width="10" height="10" style="min-width:50%;min-height:25%"/></svg></svg>`,
			target: "target", viewportWidth: 240, viewportHeight: 120, wantWidth: 60, wantHeight: 15,
		},
		{
			name: "foreignObject uses containing viewport axes",
			markup: prefix + `<foreignObject id="target" width="10" height="10" style="min-width:50%;min-height:25%"/></svg>`,
			target: "target", viewportWidth: 240, viewportHeight: 120, wantWidth: 120, wantHeight: 30,
		},
		{
			name: "image uses containing viewport axes",
			markup: prefix + `<image id="target" width="10" height="10" style="min-width:50%;min-height:25%"/></svg>`,
			target: "target", viewportWidth: 240, viewportHeight: 120, wantWidth: 120, wantHeight: 30,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tc.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var target *svgNode
			var walk func(*svgNode)
			walk = func(n *svgNode) {
				if n == nil || target != nil { return }
				if n.attrs["id"] == tc.target { target = n; return }
				for _, child := range n.children { walk(child) }
			}
			walk(root)
			if target == nil { t.Fatal("target element not found") }
			bounds, err := nodeGeometryBoundsWithViewport(target, nil, nil,
				tc.viewportWidth, tc.viewportHeight, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid {
				t.Fatalf("geometry bounds are invalid; want %gx%g", tc.wantWidth, tc.wantHeight)
			}
			if gotWidth, gotHeight := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY;
				math.Abs(gotWidth-tc.wantWidth) > 1e-9 || math.Abs(gotHeight-tc.wantHeight) > 1e-9 {
				t.Fatalf("geometry size = %gx%g, want %gx%g", gotWidth, gotHeight, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}


// L830: max constraints and percentage-bearing CSS math share the same
// containing-viewport axis rules as min constraints for SVG geometry hosts.
func TestSVGGeometryMaxPercentagesAndCSSMathRenderedBounds(t *testing.T) {
	tests := []struct {
		name, element, style string
		viewportWidth, viewportHeight float64
		width, height, wantWidth, wantHeight float64
	}{
		{name: "rect max percentages", element: "rect", style: "max-width:50%;max-height:25%", viewportWidth: 240, viewportHeight: 120, width: 200, height: 100, wantWidth: 120, wantHeight: 30},
		{name: "image max percentages", element: "image", style: "max-width:50%;max-height:25%", viewportWidth: 240, viewportHeight: 120, width: 200, height: 100, wantWidth: 120, wantHeight: 30},
		{name: "foreignObject max percentages", element: "foreignObject", style: "max-width:50%;max-height:25%", viewportWidth: 240, viewportHeight: 120, width: 200, height: 100, wantWidth: 120, wantHeight: 30},
		{name: "rect CSS math percentages", element: "rect", style: "max-width:calc(50% - 10px);max-height:clamp(10px, 25%, 40px)", viewportWidth: 240, viewportHeight: 120, width: 200, height: 100, wantWidth: 110, wantHeight: 30},
		{name: "rect max percentages in smaller viewport", element: "rect", style: "max-width:50%;max-height:25%", viewportWidth: 120, viewportHeight: 60, width: 100, height: 50, wantWidth: 60, wantHeight: 15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			markup := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g"><%s width="%g" height="%g" style="%s"/></svg>`,
				tc.viewportWidth, tc.viewportHeight, tc.element, tc.width, tc.height, tc.style)
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil,
				tc.viewportWidth, tc.viewportHeight, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid { t.Fatal("geometry bounds are invalid") }
			gotWidth, gotHeight := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
			if math.Abs(gotWidth-tc.wantWidth) > 1e-9 || math.Abs(gotHeight-tc.wantHeight) > 1e-9 {
				t.Fatalf("geometry size = %gx%g, want %gx%g", gotWidth, gotHeight, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}


// L831: nested viewport traversal must resolve max constraints and coordinate
// percentages in the inner SVG coordinate system, independently per axis.
func TestSVGNestedViewportMaxConstraintsAndXYPercentageBases(t *testing.T) {
	t.Run("nested max constraints use inner viewport", func(t *testing.T) {
		markup := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120">
			<svg id="target" x="10" y="5" width="120" height="60" viewBox="0 0 120 60">
				<rect width="100" height="50" style="max-width:50%;max-height:25%"/>
			</svg>
		</svg>`
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil { t.Fatalf("parseSVG() error = %v", err) }
		nested := root.children[0]
		bounds, err := nodeGeometryBoundsWithViewport(nested, nil, nil, 240, 120, 16, 16, nil)
		if err != nil { t.Fatalf("nested SVG geometry error = %v", err) }
		if !bounds.valid { t.Fatal("nested SVG geometry bounds are invalid") }
		gotWidth, gotHeight := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
		if math.Abs(gotWidth-60) > 1e-9 || math.Abs(gotHeight-15) > 1e-9 {
			t.Fatalf("nested geometry size = %gx%g, want 60x15", gotWidth, gotHeight)
		}
	})

	t.Run("nested x and y percentages use independent outer and inner axes", func(t *testing.T) {
		markup := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120">
			<svg id="target" x="10%" y="20%" width="120" height="60" viewBox="0 0 120 60">
				<rect x="10%" y="20%" width="10" height="10"/>
			</svg>
		</svg>`
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil { t.Fatalf("parseSVG() error = %v", err) }
		nested := root.children[0]
		bounds, err := nodeGeometryBoundsWithViewport(nested, nil, nil, 240, 120, 16, 16, nil)
		if err != nil { t.Fatalf("nested SVG geometry error = %v", err) }
		if !bounds.valid { t.Fatal("nested SVG geometry bounds are invalid") }
		if math.Abs(bounds.minX-36) > 1e-9 || math.Abs(bounds.minY-36) > 1e-9 ||
			math.Abs(bounds.maxX-46) > 1e-9 || math.Abs(bounds.maxY-46) > 1e-9 {
			t.Fatalf("nested geometry bounds = %#v, want [36,36]-[46,46]", bounds)
		}
	})
}


// L832: a non-zero viewBox origin offsets descendant geometry after
// percentage coordinates have been resolved in the inner viewBox axes.
func TestSVGNestedViewBoxOriginWithPercentageCoordinates(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120">
		<svg id="target" x="10%" y="20%" width="120" height="60"
			viewBox="10 20 120 60" preserveAspectRatio="none">
			<rect x="10%" y="50%" width="10" height="10"/>
		</svg>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil, 240, 120, 16, 16, nil)
	if err != nil { t.Fatalf("nested SVG geometry error = %v", err) }
	if !bounds.valid { t.Fatal("nested SVG geometry bounds are invalid") }
	if math.Abs(bounds.minX-26) > 1e-9 || math.Abs(bounds.minY-34) > 1e-9 ||
		math.Abs(bounds.maxX-36) > 1e-9 || math.Abs(bounds.maxY-44) > 1e-9 {
		t.Fatalf("nested geometry bounds = %#v, want [26,34]-[36,44]", bounds)
	}
}


// L833: nested SVG preserveAspectRatio meet/slice mapping is applied inside
// its viewport, and overflow clipping is evaluated in the mapped viewport.
func TestNestedSVGPreserveAspectRatioMeetSliceAndViewportClip(t *testing.T) {
	tests := []struct {
		name, preserve string
		inside, transparent, clipped [2]int
	}{
		{
			name: "meet fits width and letterboxes vertically",
			preserve: "xMidYMid meet",
			inside: [2]int{5, 3}, transparent: [2]int{5, 1}, clipped: [2]int{1, 3},
		},
		{
			name: "slice fills viewport and crops horizontally",
			preserve: "xMidYMid slice",
			inside: [2]int{5, 3}, transparent: [2]int{5, 0}, clipped: [2]int{1, 3},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 2"
					preserveAspectRatio="` + tc.preserve + `" overflow="hidden">
					<rect width="4" height="2" fill="#ff0000"/>
				</svg>
			</svg>`)
			rendered, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			assertRed := func(point [2]int) {
				t.Helper()
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40 {
					t.Errorf("pixel %v = %#v, want opaque red", point, got)
				}
			}
			assertTransparent := func(point [2]int) {
				t.Helper()
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 { t.Errorf("pixel %v = %#v, want transparent", point, got) }
			}
			assertRed(tc.inside)
			assertTransparent(tc.transparent)
			assertTransparent(tc.clipped)
		})
	}
}

// L834: asymmetric content makes nested SVG meet alignment offsets observable
// on both axes; samples avoid antialiased edges of the mapped rectangle.
func TestNestedSVGPreserveAspectRatioMeetAlignmentOffsets(t *testing.T) {
	tests := []struct {
		name, preserve string
		sample [2]int
	}{
		{name: "xMinYMin", preserve: "xMinYMin meet", sample: [2]int{3, 2}},
		{name: "xMidYMid", preserve: "xMidYMid meet", sample: [2]int{3, 3}},
		{name: "xMaxYMax", preserve: "xMaxYMax meet", sample: [2]int{3, 4}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 2"
					preserveAspectRatio="` + tc.preserve + `" overflow="hidden">
					<rect x="0.2" y="0.2" width="1" height="1" fill="#ff0000"/>
				</svg>
			</svg>`)
			rendered, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := color.NRGBAModel.Convert(rendered.At(tc.sample[0], tc.sample[1])).(color.NRGBA)
			if got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40 {
				t.Fatalf("alignment sample pixel %v = %#v, want opaque red", tc.sample, got)
			}
		})
	}
}


// L834: asymmetric descendant geometry makes preserveAspectRatio alignment
// offsets observable for nested SVG meet and slice mappings.
func TestNestedSVGPreserveAspectRatioAlignmentOffsets(t *testing.T) {
	tests := []struct {
		name, preserve string
		markupRect string
		probes [][3]int // x, y, expected alpha (0 transparent, 1 painted)
	}{
		{
			name: "meet yMin", preserve: "xMidYMin meet",
			markupRect: `<rect x="0" y="0" width="4" height="0.5" fill="#ff0000"/>`,
			probes: [][3]int{{5, 1, 1}, {5, 2, 0}, {5, 3, 0}},
		},
		{
			name: "meet yMid", preserve: "xMidYMid meet",
			markupRect: `<rect x="0" y="0" width="4" height="0.5" fill="#ff0000"/>`,
			probes: [][3]int{{5, 1, 0}, {5, 2, 1}, {5, 3, 0}},
		},
		{
			name: "meet yMax", preserve: "xMidYMax meet",
			markupRect: `<rect x="0" y="0" width="4" height="0.5" fill="#ff0000"/>`,
			probes: [][3]int{{5, 2, 0}, {5, 3, 1}, {5, 4, 0}},
		},
		{
			name: "slice xMin", preserve: "xMinYMid slice",
			markupRect: `<rect x="0" y="0" width="2" height="2" fill="#ff0000"/>`,
			probes: [][3]int{{3, 4, 1}, {5, 4, 1}, {7, 4, 1}},
		},
		{
			name: "slice xMid", preserve: "xMidYMid slice",
			markupRect: `<rect x="0" y="0" width="2" height="2" fill="#ff0000"/>`,
			probes: [][3]int{{3, 4, 1}, {5, 4, 1}, {7, 4, 0}},
		},
		{
			name: "slice xMax", preserve: "xMaxYMid slice",
			markupRect: `<rect x="0" y="0" width="2" height="2" fill="#ff0000"/>`,
			probes: [][3]int{{3, 4, 1}, {5, 4, 0}, {7, 4, 0}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 2"
					preserveAspectRatio="` + tc.preserve + `" overflow="hidden">` + tc.markupRect + `</svg>
			</svg>`)
			rendered, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for _, probe := range tc.probes {
				got := color.NRGBAModel.Convert(rendered.At(probe[0], probe[1])).(color.NRGBA)
				if probe[2] == 1 && (got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40) {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red", probe[0], probe[1], got)
				}
				if probe[2] == 0 && got.A != 0 {
					t.Errorf("pixel (%d,%d) = %#v, want transparent", probe[0], probe[1], got)
				}
			}
		})
	}
}


// L835: the nested viewport clip must follow the SVG element transform, not
// remain at the untransformed x/y location in the parent coordinate system.
func TestNestedSVGViewportClipFollowsTranslateTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 2"
			preserveAspectRatio="xMidYMid meet" overflow="hidden" transform="translate(3 2)">
			<rect width="4" height="2" fill="#ff0000"/>
		</svg>
	</svg>`)
	rendered, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	assertRed := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(rendered.At(x, y)).(color.NRGBA)
		if got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40 {
			t.Errorf("pixel (%d,%d) = %#v, want opaque red", x, y, got)
		}
	}
	assertTransparent := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(rendered.At(x, y)).(color.NRGBA)
		if got.A != 0 { t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got) }
	}
	// The transformed viewport is x=[5,13), y=[3,9); meet content is
	// letterboxed to y=[4,8) because the viewBox is wider than the viewport.
	assertRed(6, 5)
	assertRed(12, 7)
	assertTransparent(4, 5)  // old, untransformed viewport
	assertTransparent(13, 5) // immediately beyond transformed right edge
	assertTransparent(6, 3)  // meet letterbox inside transformed viewport
}


// L836: nested SVG viewport clipping follows scale and rotate transforms.
func TestNestedSVGViewportClipFollowsScaleAndRotateTransforms(t *testing.T) {
	tests := []struct {
		name, transform string
		painted, transparent [][2]int
	}{
		{
			name: "scale",
			transform: "scale(2)",
			painted: [][2]int{{9, 5}, {19, 5}},
			transparent: [][2]int{{3, 5}, {5, 1}},
		},
		{
			name: "rotate around viewport center",
			transform: "rotate(90 6 4)",
			painted: [][2]int{{6, 4}, {6, 7}},
			transparent: [][2]int{{2, 4}, {10, 4}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">
				<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 2"
					preserveAspectRatio="xMidYMid meet" overflow="hidden"
					transform="` + tc.transform + `">
					<rect width="4" height="2" fill="#ff0000"/>
				</svg>
			</svg>`)
			rendered, err := Render(src, Options{Width: 24, Height: 16})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for _, point := range tc.painted {
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40 {
					t.Errorf("pixel %v = %#v, want opaque red", point, got)
				}
			}
			for _, point := range tc.transparent {
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 { t.Errorf("pixel %v = %#v, want transparent", point, got) }
			}
		})
	}
}


// L950: the legacy SVG clip property is evaluated in the image positioning
// viewport and follows the image element's affine transform.
func TestImageSVG11ClipRectMasksImageViewport(t *testing.T) {
	const href = "data:image/svg+xml,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20width%3D%228%22%20height%3D%228%22%3E%3Crect%20width%3D%228%22%20height%3D%228%22%20fill%3D%22red%22%2F%3E%3C%2Fsvg%3E"
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<image x="2" y="1" width="8" height="8" href="` + href + `"
			preserveAspectRatio="none" style="clip: rect(0, 4, 8, 0); transform: translate(3px, 1px)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(image clip:rect): %v", err)
	}
	for _, point := range [][2]int{{6, 4}, {8, 8}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 || got.R < 220 || got.G > 40 || got.B > 40 {
			t.Errorf("image clip interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{10, 4}, {10, 8}, {4, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("image clip exterior %v = %#v, want transparent", point, got)
		}
	}
}

// clip:auto clips an image to its positioning viewport, independently of
// whether the embedded SVG source itself paints beyond its intrinsic bounds.
func TestImageSVG11ClipAutoUsesPositioningViewport(t *testing.T) {
	const href = "data:image/svg+xml,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20width%3D%228%22%20height%3D%228%22%20overflow%3D%22visible%22%3E%3Crect%20x%3D%22-2%22%20width%3D%2212%22%20height%3D%228%22%20fill%3D%22blue%22%2F%3E%3C%2Fsvg%3E"
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10">
		<image x="3" y="1" width="6" height="6" href="` + href + `"
			preserveAspectRatio="none" clip="auto" overflow="visible"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 10})
	if err != nil {
		t.Fatalf("Render(image clip:auto): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.B < 200 || inside.A < 240 {
		t.Fatalf("image viewport interior = %#v, want opaque blue", inside)
	}
	for _, point := range [][2]int{{2, 3}, {9, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("image viewport exterior %v = %#v, want transparent", point, got)
		}
	}
}


func TestImageSVG11ClipExplicitInheritUsesParentComputedValue(t *testing.T) {
	const href = "data:image/svg+xml,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%20width%3D%228%22%20height%3D%228%22%3E%3Crect%20width%3D%228%22%20height%3D%228%22%20fill%3D%22green%22%2F%3E%3C%2Fsvg%3E"
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<g clip="rect(0, 4, 8, 0)">
			<image x="1" y="1" width="8" height="8" href="` + href + `"
				preserveAspectRatio="none" style="clip: inherit"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(image clip:inherit): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	if inside.G < 100 || inside.A < 240 {
		t.Fatalf("inherited image clip interior = %#v, want opaque green", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(7, 4)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("inherited image clip exterior = %#v, want transparent", outside)
	}
}

 
// L1041: negative foreignObject dimensions compute to auto (zero) consistently
// in the rendering viewport and analytical geometry bounds.
func TestForeignObjectNegativeDimensionsUseZeroUsedValue(t *testing.T) {
	tests := []struct {
		name, width, height string
		wantWidth, wantHeight float64
	}{
		{name:"negative width", width:"-4", height:"6", wantWidth:0, wantHeight:6},
		{name:"negative height", width:"8", height:"-3", wantWidth:8, wantHeight:0},
		{name:"both negative", width:"-4", height:"-3", wantWidth:0, wantHeight:0},
		{name:"calculated negative width", width:"calc(2px - 8px)", height:"6", wantWidth:0, wantHeight:6},
		{name:"calculated negative height", width:"8", height:"calc(1px - 5px)", wantWidth:8, wantHeight:0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<foreignObject x="2" y="1" width="`+tt.width+`" height="`+tt.height+`"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			node := root.children[0]
			geometry, err := foreignObjectViewportGeometry(node, 20, 12, 16, 16)
			if err != nil { t.Fatalf("foreignObjectViewportGeometry(): %v", err) }
			if geometry.width != tt.wantWidth || geometry.height != tt.wantHeight {
				t.Fatalf("foreignObject used size = %gx%g, want %gx%g",
					geometry.width, geometry.height, tt.wantWidth, tt.wantHeight)
			}
			bounds, err := nodeGeometryBoundsWithViewport(node, nil, nil, 20, 12, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
			if tt.wantWidth == 0 || tt.wantHeight == 0 {
				if bounds.valid { t.Fatalf("bounds = %#v, want empty geometry", bounds) }
			} else if !bounds.valid || bounds.maxX-bounds.minX != tt.wantWidth ||
				bounds.maxY-bounds.minY != tt.wantHeight {
				t.Fatalf("bounds = %#v, want %gx%g", bounds, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}


// L1042: one-axis auto sizing distinguishes a real intrinsic ratio from a
// lone intrinsic dimension and from the 300x150 default object-size fallback.
func TestEmbeddedSVGImageSingleAutoAxisIntrinsicMetadataMatrix(t *testing.T) {
	tests := []struct {
		name, child, width, height string
		wantWidth, wantHeight float64
	}{
		{
			name: "ratio-only wide source derives auto height",
			child: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 1"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "80", height: "auto", wantWidth: 80, wantHeight: 20,
		},
		{
			name: "ratio-only tall source derives auto width",
			child: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 4"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "40", wantWidth: 10, wantHeight: 40,
		},
		{
			name: "only intrinsic width does not invent a ratio",
			child: `<svg xmlns="http://www.w3.org/2000/svg" width="120"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "auto", height: "40", wantWidth: 120, wantHeight: 40,
		},
		{
			name: "missing intrinsic height uses default object height",
			child: `<svg xmlns="http://www.w3.org/2000/svg" width="120"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "80", height: "auto", wantWidth: 80, wantHeight: 150,
		},
		{
			name: "no intrinsic metadata uses default object height",
			child: `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#ff0000"/></svg>`,
			width: "80", height: "auto", wantWidth: 80, wantHeight: 150,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(tt.child))
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="180">
				<image x="3" y="4" width="`+tt.width+`" height="`+tt.height+`" href="`+href+`"/>
			</svg>`)
			root, err := parseSVG(bytes.NewReader(src))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil, 200, 180, 16, 16, nil)
			if err != nil { t.Fatalf("image geometry bounds: %v", err) }
			want := floatBounds{minX:3, minY:4, maxX:3+tt.wantWidth, maxY:4+tt.wantHeight, valid:true}
			if !bounds.valid || math.Abs(bounds.minX-want.minX)>1e-9 ||
				math.Abs(bounds.minY-want.minY)>1e-9 || math.Abs(bounds.maxX-want.maxX)>1e-9 ||
				math.Abs(bounds.maxY-want.maxY)>1e-9 {
				t.Fatalf("image bounds = %#v, want %#v", bounds, want)
			}
			rendered, err := Render(src, Options{Width:200, Height:180})
			if err != nil { t.Fatalf("Render(): %v", err) }
			pixel := color.NRGBAModel.Convert(rendered.At(int(3+tt.wantWidth/2), int(4+tt.wantHeight/2))).(color.NRGBA)
			if pixel.A < 240 || pixel.R < 200 || pixel.G > 60 || pixel.B > 70 {
				t.Fatalf("image interior pixel = %#v, want opaque red", pixel)
			}
		})
	}
}


// L1043: unusable root dimensions are treated as unavailable metadata; a
// valid viewBox ratio remains eligible to size the missing intrinsic axis.
func TestEmbeddedSVGIntrinsicSizingInvalidDimensionsFallBackToViewBox(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		wantWidth, wantHeight float64
		wantHasWidth, wantHasHeight, wantRatio bool
	}{
		{
			name: "zero width with positive height and viewBox",
			attrs: map[string]string{"width":"0", "height":"20", "viewBox":"0 0 4 2"},
			wantWidth:40, wantHeight:20, wantHasWidth:true, wantHasHeight:true, wantRatio:true,
		},
		{
			name: "negative width with positive height and viewBox",
			attrs: map[string]string{"width":"-10", "height":"20", "viewBox":"0 0 4 2"},
			wantWidth:40, wantHeight:20, wantHasWidth:true, wantHasHeight:true, wantRatio:true,
		},
		{
			name: "zero height with positive width and viewBox",
			attrs: map[string]string{"width":"20", "height":"0", "viewBox":"0 0 2 1"},
			wantWidth:20, wantHeight:10, wantHasWidth:true, wantHasHeight:true, wantRatio:true,
		},
		{
			name: "both dimensions zero with tall viewBox",
			attrs: map[string]string{"width":"0", "height":"0", "viewBox":"0 0 1 4"},
			wantWidth:37.5, wantHeight:150, wantRatio:true,
		},
		{
			name: "negative dimensions without viewBox use default object size",
			attrs: map[string]string{"width":"-1", "height":"-2"},
			wantWidth:300, wantHeight:150,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name:"svg", attrs:tt.attrs}
			ratio, hasRatio := svgIntrinsicAspectRatio(root)
			if hasRatio != tt.wantRatio {
				t.Fatalf("intrinsic ratio availability = %v (ratio %g), want %v", hasRatio, ratio, tt.wantRatio)
			}
			if tt.wantRatio && ratio <= 0 {
				t.Fatalf("intrinsic ratio = %g, want positive ratio", ratio)
			}
			width, height, hasWidth, hasHeight, hasIntrinsicRatio :=
				svgEmbeddedIntrinsicSizing(root, ratio, hasRatio)
			if math.Abs(width-tt.wantWidth)>1e-9 || math.Abs(height-tt.wantHeight)>1e-9 ||
				hasWidth!=tt.wantHasWidth || hasHeight!=tt.wantHasHeight || hasIntrinsicRatio!=tt.wantRatio {
				t.Fatalf("intrinsic sizing = (%g, %g, width=%v, height=%v, ratio=%v), want (%g, %g, width=%v, height=%v, ratio=%v)",
					width,height,hasWidth,hasHeight,hasIntrinsicRatio,
					tt.wantWidth,tt.wantHeight,tt.wantHasWidth,tt.wantHasHeight,tt.wantRatio)
			}
		})
	}
}


// L1044: raster Bounds dimensions and embedded-SVG document metadata are
// distinct intrinsic-size sources; working raster resolution must not leak
// into replaced-element sizing.
func TestSVGImageIntrinsicSizingRasterAndEmbeddedMetadataParity(t *testing.T) {
	tests := []struct {
		name string
		src image.Image
		wantWidth, wantHeight float64
		wantHasWidth, wantHasHeight, wantRatio bool
		wantBounds image.Rectangle
	}{
		{
			name: "ordinary raster with nonzero bounds origin",
			src: image.NewRGBA(image.Rect(5, 7, 11, 10)),
			wantWidth: 6, wantHeight: 3,
			wantHasWidth: true, wantHasHeight: true, wantRatio: true,
			wantBounds: image.Rect(5, 7, 11, 10),
		},
		{
			name: "zero raster width preserves available height only",
			src: image.NewRGBA(image.Rect(4, 8, 4, 13)),
			wantWidth: 0, wantHeight: 5,
			wantHasHeight: true,
			wantBounds: image.Rect(4, 8, 4, 13),
		},
		{
			name: "zero raster height preserves available width only",
			src: image.NewRGBA(image.Rect(2, 3, 9, 3)),
			wantWidth: 7, wantHeight: 0,
			wantHasWidth: true,
			wantBounds: image.Rect(2, 3, 9, 3),
		},
		{
			name: "embedded SVG uses document metadata not working raster",
			src: &embeddedSVGRaster{
				Image: image.NewRGBA(image.Rect(0, 0, 120, 60)),
				viewportBounds: image.Rect(0, 0, 12, 6),
				intrinsicWidth: 12, intrinsicHeight: 6,
				hasIntrinsicWidth: true, hasIntrinsicHeight: true, hasIntrinsicRatio: true,
			},
			wantWidth: 12, wantHeight: 6,
			wantHasWidth: true, wantHasHeight: true, wantRatio: true,
			wantBounds: image.Rect(0, 0, 12, 6),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height, hasWidth, hasHeight, hasRatio := svgImageIntrinsicSizing(tt.src)
			if width != tt.wantWidth || height != tt.wantHeight ||
				hasWidth != tt.wantHasWidth || hasHeight != tt.wantHasHeight || hasRatio != tt.wantRatio {
				t.Fatalf("intrinsic sizing = (%g, %g, width=%v, height=%v, ratio=%v), want (%g, %g, width=%v, height=%v, ratio=%v)",
					width, height, hasWidth, hasHeight, hasRatio,
					tt.wantWidth, tt.wantHeight, tt.wantHasWidth, tt.wantHasHeight, tt.wantRatio)
			}
			if got := svgImageIntrinsicBounds(tt.src); got != tt.wantBounds {
				t.Fatalf("intrinsic bounds = %v, want %v", got, tt.wantBounds)
			}
		})
	}

	// The embedded resource's 120x60 working raster must still size as 12x6.
	src := tests[3].src
	width, height, hasWidth, hasHeight, hasRatio := svgImageIntrinsicSizing(src)
	for _, tc := range []struct {
		name, rawWidth, rawHeight string
		wantWidth, wantHeight float64
	}{
		{name: "both auto", rawWidth: "auto", rawHeight: "auto", wantWidth: 12, wantHeight: 6},
		{name: "explicit width transfers ratio", rawWidth: "24", rawHeight: "auto", wantWidth: 24, wantHeight: 12},
		{name: "explicit height transfers ratio", rawWidth: "auto", rawHeight: "3", wantWidth: 6, wantHeight: 3},
	} {
		t.Run("embedded metadata concrete size/"+tc.name, func(t *testing.T) {
			gotWidth, gotHeight, err := svgImageConcreteSize(tc.rawWidth, tc.rawHeight, 100, 100, 16, 16,
				width, height, hasWidth, hasHeight, hasRatio)
			if err != nil { t.Fatalf("svgImageConcreteSize(): %v", err) }
			if gotWidth != tc.wantWidth || gotHeight != tc.wantHeight {
				t.Fatalf("concrete size = %gx%g, want %gx%g", gotWidth, gotHeight, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}


// L1045: a raster source with one empty axis has only one usable natural
// dimension. Auto sizing preserves that axis and falls back on the default
// object size for the unavailable axis instead of rejecting the resource.
func TestImageAutoSizingUsesDefaultForUnavailableRasterIntrinsicAxis(t *testing.T) {
	tests := []struct {
		name, rawWidth, rawHeight string
		intrinsicWidth, intrinsicHeight float64
		hasWidth, hasHeight, hasRatio bool
		wantWidth, wantHeight float64
	}{
		{
			name: "both auto preserve intrinsic height",
			rawWidth: "auto", rawHeight: "auto",
			intrinsicWidth: 0, intrinsicHeight: 5,
			hasHeight: true, wantWidth: 300, wantHeight: 5,
		},
		{
			name: "both auto preserve intrinsic width",
			rawWidth: "auto", rawHeight: "auto",
			intrinsicWidth: 7, intrinsicHeight: 0,
			hasWidth: true, wantWidth: 7, wantHeight: 150,
		},
		{
			name: "explicit width with auto height",
			rawWidth: "20", rawHeight: "auto",
			intrinsicWidth: 0, intrinsicHeight: 5,
			hasHeight: true, wantWidth: 20, wantHeight: 5,
		},
		{
			name: "auto width with explicit height",
			rawWidth: "auto", rawHeight: "7",
			intrinsicWidth: 7, intrinsicHeight: 0,
			hasWidth: true, wantWidth: 7, wantHeight: 7,
		},
		{
			name: "neither axis available uses default object size",
			rawWidth: "auto", rawHeight: "auto",
			wantWidth: 300, wantHeight: 150,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height, err := svgImageConcreteSize(
				tt.rawWidth, tt.rawHeight, 100, 80, 16, 16,
				tt.intrinsicWidth, tt.intrinsicHeight,
				tt.hasWidth, tt.hasHeight, tt.hasRatio,
			)
			if err != nil {
				t.Fatalf("svgImageConcreteSize() error = %v", err)
			}
			if width != tt.wantWidth || height != tt.wantHeight {
				t.Fatalf("concrete size = %gx%g, want %gx%g", width, height, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}


// L1046: min/max constraints must not transfer between axes when an image
// has no intrinsic aspect ratio. The 300x150 fallback size is not itself an
// intrinsic ratio.
func TestImageMinMaxWithoutIntrinsicRatioConstrainAxesIndependently(t *testing.T) {
	tests := []struct { name, style string; wantWidth, wantHeight float64 }{
		{name: "min width does not enlarge height", style: "min-width:400px", wantWidth:400, wantHeight:5},
		{name: "max width does not shrink height", style: "max-width:200px", wantWidth:200, wantHeight:5},
		{name: "min height does not enlarge width", style: "min-height:10px", wantWidth:300, wantHeight:10},
		{name: "max height does not shrink width", style: "max-height:2px", wantWidth:300, wantHeight:2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100\" height=\"100\"><image style=\""+tt.style+"\"/></svg>")
			root, err := parseSVG(bytes.NewReader(doc))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			gotWidth, gotHeight := svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 300, 5, 100, 100, 16, 16, false)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Fatalf("constrained size = %gx%g, want %gx%g", gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}


// L1047: partial intrinsic metadata without a ratio keeps min/max constraints
// independent even when both axes have competing minimum and maximum values.
func TestImagePartialIntrinsicMetadataMinMaxConstraintMatrix(t *testing.T) {
	tests := []struct { name, style string; wantWidth, wantHeight float64 }{
		{name: "both minimums", style: "min-width:350px;min-height:20px", wantWidth:350, wantHeight:20},
		{name: "both maximums", style: "max-width:250px;max-height:100px", wantWidth:250, wantHeight:5},
		{name: "width min and height max", style: "min-width:350px;max-height:3px", wantWidth:350, wantHeight:3},
		{name: "width max and height min", style: "max-width:250px;min-height:20px", wantWidth:250, wantHeight:20},
		{name: "min wins conflicting width bounds", style: "min-width:350px;max-width:200px", wantWidth:350, wantHeight:5},
		{name: "min wins conflicting height bounds", style: "min-height:20px;max-height:3px", wantWidth:300, wantHeight:20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"200\" height=\"100\"><image style=\""+tt.style+"\"/></svg>")
			root, err := parseSVG(bytes.NewReader(doc))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			gotWidth, gotHeight := svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 300, 5, 200, 100, 16, 16, false)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Fatalf("constrained size = %gx%g, want %gx%g", gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

// Percentage min/max values resolve against their corresponding viewport axis
// when there is no intrinsic ratio to transfer the constraint across axes.
func TestImagePartialIntrinsicMetadataPercentageMinMaxUseAxisViewport(t *testing.T) {
	doc := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"200\" height=\"100\"><image style=\"min-width:50%;max-height:25%\"/></svg>")
	root, err := parseSVG(bytes.NewReader(doc))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	gotWidth, gotHeight := svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 80, 80, 200, 100, 16, 16, false)
	if gotWidth != 100 || gotHeight != 25 {
		t.Fatalf("percentage constrained size = %gx%g, want 100x25", gotWidth, gotHeight)
	}
	doc = []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"200\" height=\"100\"><image style=\"min-height:25%;max-width:50%\"/></svg>")
	root, err = parseSVG(bytes.NewReader(doc))
	if err != nil { t.Fatalf("parseSVG() second case: %v", err) }
	gotWidth, gotHeight = svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 300, 5, 200, 100, 16, 16, false)
	if gotWidth != 100 || gotHeight != 25 {
		t.Fatalf("reversed percentage constrained size = %gx%g, want 100x25", gotWidth, gotHeight)
	}
}


// L1048: nested SVG viewport percentages use the nested viewBox dimensions
// consistently for image min/max sizing, geometry bounds, and raster paint.
func TestImageNestedViewportMinMaxGeometryAndRasterParity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10" preserveAspectRatio="none">
			<image style="min-width:50%;max-height:50%" preserveAspectRatio="none" href="` + embeddedPNG(t) + `"/>
		</svg>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	nested := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(nested.children[0], nil, make(map[string]bool), 10, 10, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
	if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 5 || bounds.maxY != 5 {
		t.Fatalf("nested constrained image bounds = %#v, want [0,0]-[5,5]", bounds)
	}
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil { t.Fatalf("Render(): %v", err) }
	for _, point := range [][2]int{{12, 7}, {18, 9}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 { t.Errorf("nested constrained image interior %v = %#v, want opaque paint", point, got) }
	}
	for _, point := range [][2]int{{21, 7}, {15, 11}, {9, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("nested constrained image exterior %v = %#v, want transparent", point, got) }
	}
}


// CSS 2.1 §10.4's replaced-element table preserves the intrinsic ratio for
// same-direction violations, but explicitly resolves mixed min/max violations
// to the corresponding min/max corner (which may not preserve that ratio).
func TestImageIntrinsicRatioMinMaxConstraintCornerCases(t *testing.T) {
	tests := []struct { name, style string; wantWidth, wantHeight float64; wantRatioPreserved bool }{
		{name: "too wide and too tall chooses limiting maximum", style: "max-width:2px;max-height:1px", wantWidth:2, wantHeight:1, wantRatioPreserved:true},
		{name: "too narrow and too short chooses limiting minimum", style: "min-width:8px;min-height:4px", wantWidth:8, wantHeight:4, wantRatioPreserved:true},
		{name: "too narrow and too tall uses mixed min max corner", style: "min-width:8px;max-height:1px", wantWidth:8, wantHeight:1},
		{name: "too wide and too short uses mixed max min corner", style: "max-width:2px;min-height:3px", wantWidth:2, wantHeight:3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><image style="`+tt.style+`"/></svg>`)
			root, err := parseSVG(bytes.NewReader(doc))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			gotWidth, gotHeight := svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 4, 2, 20, 20, 16, 16, true)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Fatalf("constrained size = %gx%g, want %gx%g", gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
			if tt.wantRatioPreserved && math.Abs(gotWidth/gotHeight-2) > 1e-9 {
				t.Errorf("intrinsic ratio changed: got %g, want 2", gotWidth/gotHeight)
			}
			if !tt.wantRatioPreserved && gotWidth/gotHeight == 2 {
				t.Errorf("mixed min/max corner unexpectedly preserved ratio: %gx%g", gotWidth, gotHeight)
			}
		})
	}
}


// L1050: SVG 2 image geometry sizing honors CSS cascade and min/max constraints.
func TestImageSizingCascadeAndConstraintRendering(t *testing.T) {
	href := embeddedPNG(t)
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"24\" height=\"16\"><style>image { width: 6px; height: 4px; min-width: 8px; max-height: 3px; }</style><image x=\"2\" y=\"2\" width=\"2\" height=\"2\" preserveAspectRatio=\"none\" href=\"" + href + "\"/></svg>")
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	if len(root.children) < 2 || root.children[1].name != "image" { t.Fatalf("parsed image node missing after style element") }
	node := root.children[1]
	if got := svgGeometryProperty(node, "width"); got != "6px" { t.Fatalf("stylesheet width = %q, want 6px", got) }
	if got := svgGeometryProperty(node, "height"); got != "4px" { t.Fatalf("stylesheet height = %q, want 4px", got) }
	width, height, err := svgImageConcreteSize(svgGeometryProperty(node, "width"), svgGeometryProperty(node, "height"), 24, 16, 16, 16, 0, 0, false, false, false)
	if err != nil { t.Fatalf("svgImageConcreteSize(): %v", err) }
	width, height = svgImageConstrainConcreteSize(node, svgGeometryProperty(node, "width"), svgGeometryProperty(node, "height"), width, height, 24, 16, 16, 16, true)
	if width != 8 || height != 3 { t.Fatalf("constrained size = %gx%g, want 8x3", width, height) }
	bounds, err := nodeGeometryBoundsWithViewport(node, nil, nil, 24, 16, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
	if !bounds.valid || bounds.minX != 2 || bounds.minY != 2 || bounds.maxX != 10 || bounds.maxY != 5 { t.Fatalf("image bounds = %#v, want [2,2]-[10,5]", bounds) }
	rendered, err := Render(src, Options{Width:24, Height:16})
	if err != nil { t.Fatalf("Render(): %v", err) }
	for _, point := range [][2]int{{3,3},{9,4}} {
		pixel := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if pixel.A < 240 { t.Errorf("interior %v = %#v, want opaque", point, pixel) }
	}
	for _, point := range [][2]int{{10,3},{9,5},{1,3}} {
		pixel := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 { t.Errorf("exterior %v = %#v, want transparent", point, pixel) }
	}
}

func TestImageInlineCascadeInheritedConstraintsAndVariables(t *testing.T) {
	doc := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"30\" height=\"20\"><style>image { width:3px; height:3px; min-width:1px; max-width:20px; }</style><g style=\"--image-width:9px; min-width:10px\"><image width=\"2\" height=\"2\" style=\"width:var(--image-width);height:6px;min-width:inherit;max-width:initial;min-height:unset;max-height:4px\"/></g></svg>")
	root, err := parseSVG(bytes.NewReader(doc))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	if len(root.children) < 2 || root.children[1].name != "g" || len(root.children[1].children) == 0 || root.children[1].children[0].name != "image" { t.Fatalf("parsed image node missing under group after style element") }
	node := root.children[1].children[0]
	if got := svgGeometryProperty(node, "width"); got != "9px" { t.Fatalf("inline variable width = %q, want 9px", got) }
	if got := svgGeometryProperty(node, "height"); got != "6px" { t.Fatalf("inline height = %q, want 6px", got) }
	width, height, err := svgImageConcreteSize(svgGeometryProperty(node, "width"), svgGeometryProperty(node, "height"), 30, 20, 16, 16, 0, 0, false, false, false)
	if err != nil { t.Fatalf("svgImageConcreteSize(): %v", err) }
	width, height = svgImageConstrainConcreteSize(node, svgGeometryProperty(node, "width"), svgGeometryProperty(node, "height"), width, height, 30, 20, 16, 16, false)
	if width != 10 || height != 4 { t.Fatalf("constrained size = %gx%g, want 10x4", width, height) }
	invalid := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"><image width=\"7\" style=\"width:var(--missing)\"/></svg>")
	invalidRoot, err := parseSVG(bytes.NewReader(invalid))
	if err != nil { t.Fatalf("parseSVG(invalid variable): %v", err) }
	if got := svgGeometryProperty(invalidRoot.children[0], "width"); got != "" { t.Fatalf("invalid computed width = %q, want initial value, not XML fallback", got) }
}

func TestImageInvalidAndNegativeMinMaxConstraints(t *testing.T) {
	tests := []struct { name, style string; hasRatio bool; wantWidth, wantHeight float64 }{
		{name:"invalid constraints without ratio", style:"min-width:-1px;max-width:-2px;min-height:var(--missing);max-height:var(--missing, 7px)", wantWidth:10, wantHeight:5},
		{name:"invalid constraints with ratio", style:"min-width:-1px;max-width:-2px;min-height:var(--missing);max-height:var(--missing, 7px)", hasRatio:true, wantWidth:10, wantHeight:5},
		{name:"valid fallback constrains ratio pair", style:"max-height:var(--missing, 4px)", hasRatio:true, wantWidth:8, wantHeight:4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"><image style=\"" + tt.style + "\"/></svg>")
			root, err := parseSVG(bytes.NewReader(doc))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			gotWidth, gotHeight := svgImageConstrainConcreteSize(root.children[0], "auto", "auto", 10, 5, 100, 80, 16, 16, tt.hasRatio)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight { t.Fatalf("constrained size = %gx%g, want %gx%g", gotWidth, gotHeight, tt.wantWidth, tt.wantHeight) }
		})
	}
}


// L1051: min/max-constrained auto images retain identical geometry and paint
// through nested non-zero-origin viewBoxes, non-uniform viewport mapping, and
// an affine ancestor transform for each preserveAspectRatio mode.
func TestImageNestedTransformedViewportMinMaxRasterParity(t *testing.T) {
	href := embeddedPNG(t)
	modes := []string{"xMidYMid meet", "xMaxYMax slice", "none"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			renderFixture := func(constrainedAuto bool) []byte {
				var imageElement string
				if constrainedAuto {
					imageElement = "<image x=\"5\" y=\"7\" width=\"auto\" height=\"auto\" style=\"min-width:50%;max-height:50%\" preserveAspectRatio=\"none\" href=\"" + href + "\"/>"
				} else {
					imageElement = "<image x=\"5\" y=\"7\" width=\"5\" height=\"5\" preserveAspectRatio=\"none\" href=\"" + href + "\"/>"
				}
				return []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"64\" height=\"48\"><g transform=\"translate(4 3) rotate(13) skewX(9)\"><svg x=\"12\" y=\"8\" width=\"20\" height=\"10\" viewBox=\"5 7 10 10\" preserveAspectRatio=\"" + mode + "\">" + imageElement + "</svg></g></svg>")
			}
			autoSource := renderFixture(true)
			root, err := parseSVG(bytes.NewReader(autoSource))
			if err != nil { t.Fatalf("parseSVG(auto): %v", err) }
			imageNode := root.children[0].children[0].children[0]
			bounds, err := nodeGeometryBoundsWithViewport(imageNode, nil, nil, 10, 10, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
			if !bounds.valid || bounds.minX != 5 || bounds.minY != 7 || bounds.maxX != 10 || bounds.maxY != 12 {
				t.Fatalf("nested image bounds = %#v, want [5,7]-[10,12]", bounds)
			}
			actual, err := Render(autoSource, Options{Width:64, Height:48})
			if err != nil { t.Fatalf("Render(auto): %v", err) }
			expected, err := Render(renderFixture(false), Options{Width:64, Height:48})
			if err != nil { t.Fatalf("Render(explicit sizing): %v", err) }
			for y := 0; y < 48; y++ {
				for x := 0; x < 64; x++ {
					got := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(expected.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("raster mismatch at (%d,%d) for preserveAspectRatio=%q: got %#v, want %#v", x, y, mode, got, want)
					}
				}
			}
		})
	}
}


// L1051: SVG 2 intrinsic dimensions and intrinsic aspect ratio are separate
// inputs. Absolute root dimensions determine intrinsic dimensions; otherwise
// percentages/auto/CSS-wide keywords do not become intrinsic dimensions, while
// a valid viewBox may still provide the intrinsic aspect ratio.
func TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight, wantRatio float64
		wantHasWidth, wantHasHeight, wantHasRatio bool
	}{
		{
			name: "presentation absolute dimensions take precedence over viewBox ratio",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1"/>`,
			wantWidth: 40, wantHeight: 20, wantRatio: 2,
			wantHasWidth: true, wantHasHeight: true, wantHasRatio: true,
		},
		{
			name: "absolute CSS dimensions override presentation attributes and viewBox ratio",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:80px;height:10px"/>`,
			wantWidth: 80, wantHeight: 10, wantRatio: 8,
			wantHasWidth: true, wantHasHeight: true, wantHasRatio: true,
		},
		{
			name: "one absolute CSS dimension combines with viewBox ratio",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 1" style="width:80px;height:auto"/>`,
			wantWidth: 80, wantHeight: 20, wantRatio: 4,
			wantHasWidth: true, wantHasHeight: true, wantHasRatio: true,
		},
		{
			name: "percentage dimensions are not intrinsic dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="80%" height="40%" viewBox="0 0 4 1"/>`,
			wantWidth: 300, wantHeight: 75, wantRatio: 4,
			wantHasRatio: true,
		},
		{
			name: "CSS percentage dimensions override absolute presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="20" viewBox="0 0 4 1" style="width:80%;height:40%"/>`,
			wantWidth: 300, wantHeight: 75, wantRatio: 4,
			wantHasRatio: true,
		},
		{
			name: "auto dimensions use viewBox ratio but not intrinsic dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 4" style="width:auto;height:auto"/>`,
			wantWidth: 37.5, wantHeight: 150, wantRatio: 0.25,
			wantHasRatio: true,
		},
		{
			name: "initial and unset override presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:initial;height:unset"/>`,
			wantWidth: 300, wantHeight: 75, wantRatio: 4,
			wantHasRatio: true,
		},
		{
			name: "custom property absolute dimensions are intrinsic",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 1" style="--iw:90px;--ih:30px;width:var(--iw);height:var(--ih)"/>`,
			wantWidth: 90, wantHeight: 30, wantRatio: 3,
			wantHasWidth: true, wantHasHeight: true, wantHasRatio: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			ratio, hasRatio := svgIntrinsicAspectRatio(root)
			if hasRatio != tt.wantHasRatio || hasRatio && math.Abs(ratio-tt.wantRatio) > 1e-9 {
				t.Fatalf("intrinsic ratio = (%g,%v), want (%g,%v)", ratio, hasRatio, tt.wantRatio, tt.wantHasRatio)
			}
			width, height, hasWidth, hasHeight, gotHasRatio := svgEmbeddedIntrinsicSizing(root, ratio, hasRatio)
			if math.Abs(width-tt.wantWidth) > 1e-9 || math.Abs(height-tt.wantHeight) > 1e-9 ||
				hasWidth != tt.wantHasWidth || hasHeight != tt.wantHasHeight || gotHasRatio != tt.wantHasRatio {
				t.Fatalf("intrinsic sizing = (%g,%g,width=%v,height=%v,ratio=%v), want (%g,%g,width=%v,height=%v,ratio=%v)",
					width, height, hasWidth, hasHeight, gotHasRatio,
					tt.wantWidth, tt.wantHeight, tt.wantHasWidth, tt.wantHasHeight, tt.wantHasRatio)
			}
		})
	}
}

// L1051: percentage width/height on an embedded SVG root are not intrinsic
// dimensions. Its viewBox still supplies the ratio used by an auto-sized image.
func TestEmbeddedSVGImagePercentageRootDimensionsUseViewBoxRatioNotPercentages(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="80%" height="40%" viewBox="0 0 4 1"><rect width="100%" height="100%" fill="#ff0000"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="100">
		<image x="2" y="3" width="auto" height="auto" href="`+href+`"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(src))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, nil, 400, 100, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err) }
	want := floatBounds{minX:2, minY:3, maxX:302, maxY:78, valid:true}
	if !bounds.valid || math.Abs(bounds.minX-want.minX)>1e-9 || math.Abs(bounds.minY-want.minY)>1e-9 ||
		math.Abs(bounds.maxX-want.maxX)>1e-9 || math.Abs(bounds.maxY-want.maxY)>1e-9 {
		t.Fatalf("percentage-root embedded image bounds = %#v, want %#v", bounds, want)
	}
	rendered, err := Render(src, Options{Width:400, Height:100})
	if err != nil { t.Fatalf("Render(): %v", err) }
	inside := color.NRGBAModel.Convert(rendered.At(150, 40)).(color.NRGBA)
	if inside.A < 240 || inside.R < 200 || inside.G > 60 || inside.B > 70 {
		t.Fatalf("embedded image interior = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(rendered.At(310, 40)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("pixel beyond intrinsic 300x75 object = %#v, want transparent", outside) }
}


// L1051: embedded SVG intrinsic metadata observes the complete root CSS
// cascade. Stylesheet absolute values override XML dimensions, percentage
// values stay non-intrinsic, and an invalid winning var() does not revive the
// lower-priority XML presentation attribute.
func TestEmbeddedSVGIntrinsicSizingStylesheetAndInvalidVariables(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight, wantRatio float64
		wantHasWidth, wantHasHeight, wantHasRatio bool
	}{
		{
			name: "stylesheet absolute dimensions override presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1"><style>svg { width:96px; height:24px; }</style></svg>`,
			wantWidth:96, wantHeight:24, wantRatio:4,
			wantHasWidth:true, wantHasHeight:true, wantHasRatio:true,
		},
		{
			name: "stylesheet percentages override absolute attributes but remain non-intrinsic",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1"><style>svg { width:80%; height:40%; }</style></svg>`,
			wantWidth:300, wantHeight:75, wantRatio:4, wantHasRatio:true,
		},
		{
			name: "invalid winning custom property does not revive XML dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:var(--missing);height:var(--missing)"/>`,
			wantWidth:300, wantHeight:75, wantRatio:4, wantHasRatio:true,
		},
		{
			name: "initial sizing keywords use viewBox ratio instead of XML dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:initial;height:unset"/>`,
			wantWidth:300, wantHeight:75, wantRatio:4, wantHasRatio:true,
		},
		{
			name: "inline revert does not resurrect presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:revert;height:revert"/>`,
			wantWidth:300, wantHeight:75, wantRatio:4, wantHasRatio:true,
		},
		{
			name: "stylesheet revert does not resurrect presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1"><style>svg { width:revert; height:revert; }</style></svg>`,
			wantWidth:300, wantHeight:75, wantRatio:4, wantHasRatio:true,
		},
		{
			name: "negative CSS dimensions are discarded in favor of presentation attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 4 1" style="width:-10px;height:-5px"/>`,
			wantWidth:40, wantHeight:20, wantRatio:2,
			wantHasWidth:true, wantHasHeight:true, wantHasRatio:true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG(): %v", err) }
			ratio, hasRatio := svgIntrinsicAspectRatio(root)
			if hasRatio != tt.wantHasRatio || hasRatio && math.Abs(ratio-tt.wantRatio)>1e-9 {
				t.Fatalf("intrinsic ratio = (%g,%v), want (%g,%v)",ratio,hasRatio,tt.wantRatio,tt.wantHasRatio)
			}
			width,height,hasWidth,hasHeight,gotRatio := svgEmbeddedIntrinsicSizing(root,ratio,hasRatio)
			if math.Abs(width-tt.wantWidth)>1e-9 || math.Abs(height-tt.wantHeight)>1e-9 ||
				hasWidth!=tt.wantHasWidth || hasHeight!=tt.wantHasHeight || gotRatio!=tt.wantHasRatio {
				t.Fatalf("intrinsic metadata = (%g,%g,%v,%v,%v), want (%g,%g,%v,%v,%v)",
					width,height,hasWidth,hasHeight,gotRatio,
					tt.wantWidth,tt.wantHeight,tt.wantHasWidth,tt.wantHasHeight,tt.wantHasRatio)
			}
		})
	}
}


// L1051: finite intrinsic ratios can still overflow or underflow when deriving
// the missing intrinsic axis. Never expose zero/Inf dimensions to the image
// sizing and raster-allocation path; retain the known axis and use the
// corresponding default-object dimension for the unrepresentable axis.
func TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		ratio float64
		wantWidth, wantHeight float64
		wantHasWidth, wantHasHeight, wantHasRatio bool
	}{
		{
			name:"width divided by tiny ratio overflows",
			attrs:map[string]string{"width":"2"},
			ratio:1e-308,
			wantWidth:2, wantHeight:150, wantHasWidth:true,
		},
		{
			name:"width divided by huge ratio underflows",
			attrs:map[string]string{"width":"1e-308"},
			ratio:1e308,
			wantWidth:1e-308, wantHeight:150, wantHasWidth:true,
		},
		{
			name:"height multiplied by huge ratio overflows",
			attrs:map[string]string{"height":"2"},
			ratio:1e308,
			wantWidth:300, wantHeight:2, wantHasHeight:true,
		},
		{
			name:"height multiplied by tiny ratio underflows",
			attrs:map[string]string{"height":"1e-308"},
			ratio:1e-308,
			wantWidth:300, wantHeight:1e-308, wantHasHeight:true,
		},
		{
			name:"representable extreme derived height remains intrinsic",
			attrs:map[string]string{"width":"1e-200"},
			ratio:1e100,
			wantWidth:1e-200, wantHeight:1e-300,
			wantHasWidth:true, wantHasHeight:true, wantHasRatio:true,
		},
		{
			name:"representable extreme derived width remains intrinsic",
			attrs:map[string]string{"height":"1e-200"},
			ratio:1e100,
			wantWidth:1e-100, wantHeight:1e-200,
			wantHasWidth:true, wantHasHeight:true, wantHasRatio:true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root:=&svgNode{name:"svg",attrs:tt.attrs}
			width,height,hasWidth,hasHeight,hasRatio:=svgEmbeddedIntrinsicSizing(root,tt.ratio,true)
			if !finiteMatrixValue(width) || !finiteMatrixValue(height) || width<=0 || height<=0 {
				t.Fatalf("intrinsic dimensions must be positive and finite, got (%g,%g)",width,height)
			}
			if width!=tt.wantWidth || height!=tt.wantHeight ||
				hasWidth!=tt.wantHasWidth || hasHeight!=tt.wantHasHeight || hasRatio!=tt.wantHasRatio {
				t.Fatalf("intrinsic sizing = (%g,%g,width=%v,height=%v,ratio=%v), want (%g,%g,width=%v,height=%v,ratio=%v)",
					width,height,hasWidth,hasHeight,hasRatio,
					tt.wantWidth,tt.wantHeight,tt.wantHasWidth,tt.wantHasHeight,tt.wantHasRatio)
			}
		})
	}
}


// L1052: CSS min/max constraints affect the embedded SVG's used root size,
// not its intrinsic width, height, or aspect-ratio metadata. Keep the
// replaced-element intrinsic inputs separate from the child viewport sizing.
func TestEmbeddedSVGIntrinsicMetadataExcludesRootMinMaxConstraints(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight, wantRatio float64
		wantHasWidth, wantHasHeight, wantHasRatio bool
	}{
		{
			name: "stylesheet min and max do not rewrite absolute intrinsic dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 4 1"><style>svg { min-width:120px; max-width:60px; min-height:90px; max-height:20px; }</style></svg>`,
			wantWidth: 80, wantHeight: 40, wantRatio: 2,
			wantHasWidth: true, wantHasHeight: true, wantHasRatio: true,
		},
		{
			name: "custom property min and max do not create intrinsic dimensions",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 1" style="--limit:120px; min-width:var(--limit); max-height:var(--limit)"/>`,
			wantWidth: 300, wantHeight: 75, wantRatio: 4,
			wantHasRatio: true,
		},
		{
			name: "percentage root dimensions stay non-intrinsic under min and max",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="80%" height="40%" viewBox="0 0 4 1" style="min-width:120px;max-height:20px"/>`,
			wantWidth: 300, wantHeight: 75, wantRatio: 4,
			wantHasRatio: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			ratio, hasRatio := svgIntrinsicAspectRatio(root)
			if hasRatio != tt.wantHasRatio || hasRatio && math.Abs(ratio-tt.wantRatio) > 1e-9 {
				t.Fatalf("intrinsic ratio = (%g,%v), want (%g,%v)", ratio, hasRatio, tt.wantRatio, tt.wantHasRatio)
			}
			width, height, hasWidth, hasHeight, gotHasRatio := svgEmbeddedIntrinsicSizing(root, ratio, hasRatio)
			if math.Abs(width-tt.wantWidth) > 1e-9 || math.Abs(height-tt.wantHeight) > 1e-9 ||
				hasWidth != tt.wantHasWidth || hasHeight != tt.wantHasHeight || gotHasRatio != tt.wantHasRatio {
				t.Fatalf("intrinsic metadata = (%g,%g,width=%v,height=%v,ratio=%v), want (%g,%g,width=%v,height=%v,ratio=%v)",
					width, height, hasWidth, hasHeight, gotHasRatio,
					tt.wantWidth, tt.wantHeight, tt.wantHasWidth, tt.wantHasHeight, tt.wantHasRatio)
			}
		})
	}
}


// L1055: intrinsic aspect-ratio derivation must distinguish representable
// subnormal ratios from ratios that overflow or underflow to zero. In
// particular, a valid viewBox must not manufacture an infinite ratio.
func TestEmbeddedSVGIntrinsicAspectRatioExtremeViewBoxExtents(t *testing.T) {
	tests := []struct {
		name, markup string
		wantRatio float64
		want bool
	}{
		{
			name: "smallest positive subnormal ratio remains available",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 5e-324 1"/>`,
			wantRatio: math.SmallestNonzeroFloat64,
			want: true,
		},
		{
			name: "overflowing viewBox ratio is unavailable",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1e308 1e-308"/>`,
		},
		{
			name: "underflowing viewBox ratio is unavailable",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1e-308 1e308"/>`,
		},
		{
			name: "overflowing absolute dimension ratio falls back to viewBox",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="1e308" height="1e-308" viewBox="0 0 8 4"/>`,
			wantRatio: 2,
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, ok := svgIntrinsicAspectRatio(root)
			if ok != tt.want || ok && got != tt.wantRatio {
				t.Fatalf("svgIntrinsicAspectRatio() = (%g,%v), want (%g,%v)", got, ok, tt.wantRatio, tt.want)
			}
		})
	}
}


func TestEmbeddedSVGViewBoxPixelCoordinateBoundsAndExtremes(t *testing.T) {
	tests := []struct {
		name string
		coordinate, minimum, extent float64
		pixels int
		want int
		wantOK bool
	}{
		{name: "minimum edge", coordinate: -10, minimum: -10, extent: 20, pixels: 1024, want: 0, wantOK: true},
		{name: "maximum edge", coordinate: 10, minimum: -10, extent: 20, pixels: 1024, want: 1024, wantOK: true},
		{name: "outside maximum clamps", coordinate: 20, minimum: -10, extent: 20, pixels: 1024, want: 1024, wantOK: true},
		{name: "outside minimum clamps", coordinate: -20, minimum: -10, extent: 20, pixels: 1024, want: 0, wantOK: true},
		{name: "extreme finite span", coordinate: 0, minimum: -math.MaxFloat64, extent: math.MaxFloat64, pixels: 1024, want: 1024, wantOK: true},
		{name: "subnormal offset rounds to zero", coordinate: math.SmallestNonzeroFloat64, minimum: 0, extent: 1, pixels: 1024, want: 0, wantOK: true},
		{name: "non-finite coordinate rejected", coordinate: math.Inf(1), minimum: 0, extent: 1, pixels: 1024},
		{name: "non-positive extent rejected", coordinate: 0, minimum: 0, extent: 0, pixels: 1024},
		{name: "non-positive raster rejected", coordinate: 0, minimum: 0, extent: 1, pixels: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := embeddedSVGViewBoxPixelCoordinate(tt.coordinate, tt.minimum, tt.extent, tt.pixels)
			if ok != tt.wantOK || ok && (got != tt.want || got < 0 || got > tt.pixels) {
				t.Fatalf("embeddedSVGViewBoxPixelCoordinate() = (%d,%v), want (%d,%v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}


// L1071: embedded SVG byte-budget and nesting-depth failures are exercised
// through the same data-URI decode path used by SVG image elements.
func TestDecodeEmbeddedSVGImageUnwindsBudgetOnByteAndDepthFailures(t *testing.T) {
	child := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="red"/></svg>`
	href := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(child))

	t.Run("source byte budget exhausted", func(t *testing.T) {
		budget := &temporarySurfaceBudget{usedEmbeddedSVGBytes: maxEmbeddedSVGResourceBytes}
		_, release, err := decodeEmbeddedSVGImage(href, budget, 2, 2)
		if err == nil {
			if release != nil { release() }
			t.Fatal("expected embedded SVG source-byte budget failure")
		}
		if budget.usedEmbeddedSVGBytes != maxEmbeddedSVGResourceBytes ||
			budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 ||
			budget.usedPixels != 0 {
			t.Fatalf("budget after source-byte failure: bytes=%d depth=%d stack=%v pixels=%d",
				budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack, budget.usedPixels)
		}
	})

	t.Run("nesting depth exhausted after byte reservation", func(t *testing.T) {
		budget := &temporarySurfaceBudget{embeddedSVGDepth: maxEmbeddedSVGReferenceDepth}
		_, release, err := decodeEmbeddedSVGImage(href, budget, 2, 2)
		if err == nil {
			if release != nil { release() }
			t.Fatal("expected embedded SVG nesting-depth failure")
		}
		if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != maxEmbeddedSVGReferenceDepth ||
			len(budget.embeddedSVGStack) != 0 || budget.usedPixels != 0 {
			t.Fatalf("budget after nesting-depth failure: bytes=%d depth=%d stack=%v pixels=%d",
				budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack, budget.usedPixels)
		}
	})
}


// L1079: embedded SVG data URIs enforce the decoded source-byte ceiling
// inclusively for both Base64 and percent-encoded RFC 2397 payloads.
func TestDecodeEmbeddedSVGDocumentEnforcesExactDecodedByteLimit(t *testing.T) {
	prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`
	limit := int(maxEmbeddedSVGResourceBytes)
	makeDocument := func(size int) string {
		t.Helper()
		if size < len(prefix) {
			t.Fatalf("requested source size %d is smaller than SVG fixture prefix %d", size, len(prefix))
		}
		return prefix + strings.Repeat(" ", size-len(prefix))
	}
	for _, encoding := range []struct {
		name string
		encode func(string) string
	}{
		{name: "base64", encode: func(raw string) string {
			return base64.StdEncoding.EncodeToString([]byte(raw))
		}},
		{name: "percent-encoded", encode: url.PathEscape},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			for _, boundary := range []struct {
				name string
				size int
				wantErr bool
			}{
				{name: "exact limit accepted", size: limit},
					{name: "one byte over rejected", size: limit + 1, wantErr: true},
			} {
				t.Run(boundary.name, func(t *testing.T) {
					raw := makeDocument(boundary.size)
					_, release, err := decodeEmbeddedSVGDocument(
						encoding.encode(raw), encoding.name == "base64",
						&temporarySurfaceBudget{}, 1, 1)
					if boundary.wantErr {
						if err == nil {
							if release != nil { release() }
							t.Fatal("embedded SVG source one byte over the limit was accepted")
						}
						return
					}
					if err != nil {
						t.Fatalf("embedded SVG source exactly at the limit was rejected: %v", err)
					}
					if release == nil {
						t.Fatal("accepted embedded SVG did not return a pixel-budget release function")
					}
					release()
				})
			}
		})
	}
}


func TestDecodeEmbeddedSVGDocumentRejectsBase64PaddingThatWouldUnderflowDecodedSize(t *testing.T) {
	for _, payload := range []string{"=", "==", "===", "A=", "A==", "AA==="} {
		t.Run(payload, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGDocument(payload, true, budget, 1, 1)
			if err == nil {
				if release != nil { release() }
				t.Fatal("malformed Base64 padding was accepted")
			}
			if img != nil || release != nil {
				t.Fatalf("rejected Base64 returned image=%T release=%v", img, release != nil)
			}
			if budget.usedEmbeddedSVGBytes != 0 || budget.usedPixels != 0 {
				t.Fatalf("resource budget after malformed Base64 = bytes:%d pixels:%d, want both zero",
					budget.usedEmbeddedSVGBytes, budget.usedPixels)
			}
		})
	}
}


// L1080: parsing and rendering failures inside an embedded SVG document must
// unwind only the resources acquired by that decode, preserving any enclosing
// document's byte, pixel, and reference-stack reservations.
func TestDecodeEmbeddedSVGDocumentUnwindsAccountingOnParseAndRenderFailures(t *testing.T) {
	tests := []struct {
		name, markup, wantError string
	}{
		{
			name: "malformed XML releases source bytes and reference entry",
			markup: "<svg><rect></svg>",
			wantError: "parse embedded SVG document",
		},
		{
			name: "render-node failure releases source bytes pixels and reference entry",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><defs><clipPath id="c" clipPathUnits="invalid"><rect width="2" height="2"/></clipPath></defs><rect width="2" height="2" clip-path="url(#c)"/></svg>`,
			wantError: "unsupported clipPathUnits",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{
				usedEmbeddedSVGBytes: 23,
				usedPixels: 17,
				embeddedSVGDepth: 1,
				embeddedSVGStack: map[string]bool{"data-svg:outer-document": true},
			}
			initialBytes, initialPixels := budget.usedEmbeddedSVGBytes, budget.usedPixels
			initialDepth := budget.embeddedSVGDepth
			initialStack := map[string]bool{"data-svg:outer-document": budget.embeddedSVGStack["data-svg:outer-document"]}
			_, release, err := decodeEmbeddedSVGDocument(tt.markup, false, budget, 2, 2)
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("decodeEmbeddedSVGDocument() error = %v, want substring %q", err, tt.wantError)
			}
			if release != nil {
				t.Fatal("failed embedded SVG decode returned a release callback")
			}
			if budget.usedEmbeddedSVGBytes != initialBytes || budget.usedPixels != initialPixels {
				t.Fatalf("resource accounting after failure = bytes:%d pixels:%d, want bytes:%d pixels:%d",
					budget.usedEmbeddedSVGBytes, budget.usedPixels, initialBytes, initialPixels)
			}
			if budget.embeddedSVGDepth != initialDepth || len(budget.embeddedSVGStack) != len(initialStack) ||
				budget.embeddedSVGStack["data-svg:outer-document"] != initialStack["data-svg:outer-document"] {
				t.Fatalf("reference accounting after failure = depth:%d stack:%v, want depth:%d stack:%v",
					budget.embeddedSVGDepth, budget.embeddedSVGStack, initialDepth, initialStack)
			}
		})
	}
}


// L1081: sibling embedded SVG image references share the render-scoped pixel
// budget, while each completed/failed decode releases only its own resources.
func TestDecodeEmbeddedSVGDocumentSharesAggregatePixelBudgetAcrossSiblings(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="red"/></svg>`
	payload := base64.StdEncoding.EncodeToString([]byte(markup))
	// A 512×512 requested target is oversampled 2× to the 1024px maxSide,
	// producing a 1024×1024 raster for this square intrinsic document.
	const rasterPixels int64 = 1024 * 1024

	t.Run("simultaneous siblings accumulate and release pixels", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		first, releaseFirst, err := decodeEmbeddedSVGDocument(payload, true, budget, 512, 512)
		if err != nil {
			t.Fatalf("decode first sibling: %v", err)
		}
		if first == nil || budget.usedPixels != rasterPixels {
			t.Fatalf("after first sibling: image=%T pixels=%d, want non-nil and %d", first, budget.usedPixels, rasterPixels)
		}
		second, releaseSecond, err := decodeEmbeddedSVGDocument(payload, true, budget, 512, 512)
		if err != nil {
			releaseFirst()
			t.Fatalf("decode second sibling: %v", err)
		}
		if second == nil || budget.usedPixels != 2*rasterPixels {
			releaseSecond()
			releaseFirst()
			t.Fatalf("after second sibling: image=%T pixels=%d, want non-nil and %d", second, budget.usedPixels, 2*rasterPixels)
		}
		if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
			releaseSecond()
			releaseFirst()
			t.Fatalf("source/reference accounting after sibling decodes: bytes=%d depth=%d stack=%v",
				budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack)
		}
		releaseFirst()
		if budget.usedPixels != rasterPixels {
			releaseSecond()
			t.Fatalf("releasing first sibling left %d pixels, want %d", budget.usedPixels, rasterPixels)
		}
		releaseSecond()
		releaseSecond()
		if budget.usedPixels != 0 {
			t.Fatalf("releasing siblings left %d pixels, want 0", budget.usedPixels)
		}
		third, releaseThird, err := decodeEmbeddedSVGDocument(payload, true, budget, 512, 512)
		if err != nil {
			t.Fatalf("decode after sibling releases: %v", err)
		}
		if third == nil || budget.usedPixels != rasterPixels {
			t.Fatalf("after post-release decode: image=%T pixels=%d, want non-nil and %d", third, budget.usedPixels, rasterPixels)
		}
		releaseThird()
	})

	t.Run("pixel aggregate overflow releases source bytes and reference", func(t *testing.T) {
		budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - rasterPixels + 1}
		_, release, err := decodeEmbeddedSVGDocument(payload, true, budget, 512, 512)
		if err == nil {
			if release != nil { release() }
			t.Fatal("embedded SVG decode unexpectedly exceeded the aggregate pixel budget")
		}
		if release != nil {
			t.Fatal("failed pixel reservation returned a release callback")
		}
		if budget.usedPixels != maxTemporarySurfacePixels-rasterPixels+1 ||
			budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
			t.Fatalf("accounting after pixel overflow: pixels=%d bytes=%d depth=%d stack=%v",
				budget.usedPixels, budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack)
		}
	})

	t.Run("aggregate source byte overflow rejects before raster allocation", func(t *testing.T) {
		budget := &temporarySurfaceBudget{usedEmbeddedSVGBytes: maxEmbeddedSVGResourceBytes - int64(len(markup)) + 1}
		_, release, err := decodeEmbeddedSVGDocument(payload, true, budget, 512, 512)
		if err == nil {
			if release != nil { release() }
			t.Fatal("embedded SVG decode unexpectedly exceeded the aggregate source-byte budget")
		}
		if release != nil {
			t.Fatal("failed source-byte reservation returned a release callback")
		}
		if budget.usedEmbeddedSVGBytes != maxEmbeddedSVGResourceBytes-int64(len(markup))+1 ||
			budget.usedPixels != 0 || budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
			t.Fatalf("accounting after source-byte overflow: bytes=%d pixels=%d depth=%d stack=%v",
				budget.usedEmbeddedSVGBytes, budget.usedPixels, budget.embeddedSVGDepth, budget.embeddedSVGStack)
		}
	})
}


// L1082: raster image data URIs must decode identically across the supported
// PNG/JPEG/GIF media types and Base64/percent-encoded RFC 2397 payload forms.
func TestEmbeddedRasterImageDataURIMIMEAndEncodingMatrix(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 210, G: 35, B: 45, A: 255})
		}
	}
	formats := []struct {
		name, mediaType string
		encode func(*bytes.Buffer) error
	}{
		{name: "png", mediaType: "image/png", encode: func(dst *bytes.Buffer) error { return png.Encode(dst, src) }},
		{name: "jpeg", mediaType: "image/jpeg", encode: func(dst *bytes.Buffer) error { return jpeg.Encode(dst, src, &jpeg.Options{Quality: 90}) }},
		{name: "gif", mediaType: "image/gif", encode: func(dst *bytes.Buffer) error { return gif.Encode(dst, src, nil) }},
	}
	encodings := []struct {
		name string
		encode func([]byte) string
	}{
		{name: "base64", encode: func(raw []byte) string { return base64.StdEncoding.EncodeToString(raw) }},
		{name: "percent", encode: func(raw []byte) string { return url.PathEscape(string(raw)) }},
	}
	for _, format := range formats {
		format := format
		var encoded bytes.Buffer
		if err := format.encode(&encoded); err != nil {
			t.Fatalf("encode %s fixture: %v", format.name, err)
		}
		for _, encoding := range encodings {
			encoding := encoding
			t.Run(format.name+"/"+encoding.name, func(t *testing.T) {
				uri := "data:" + format.mediaType
				if encoding.name == "base64" {
					uri += ";base64"
				}
				uri += "," + encoding.encode(encoded.Bytes())
				budget := &temporarySurfaceBudget{}
				decoded, release, err := decodeEmbeddedSVGImage(uri, budget, 2, 2)
				if err != nil {
					t.Fatalf("decodeEmbeddedSVGImage(): %v", err)
				}
				if decoded == nil || decoded.Bounds().Dx() != 2 || decoded.Bounds().Dy() != 2 {
					t.Fatalf("decoded image = %v, want 2x2", decoded)
				}
				if release == nil {
					t.Fatal("successful decode returned no release callback")
				}
				release()
				if budget.usedPixels != 0 || budget.usedEmbeddedSVGBytes != 0 {
					t.Fatalf("budget after release = pixels:%d bytes:%d, want zero", budget.usedPixels, budget.usedEmbeddedSVGBytes)
				}
			})
		}
	}
}

// L1082: malformed percent escapes and MIME/decoder mismatches are rejected
// before retaining raster or embedded-document resource reservations.
func TestEmbeddedImageDataURIRejectsMalformedEscapesAndMIMEMismatch(t *testing.T) {
	validPNG := embeddedPNG(t)
	payload := strings.TrimPrefix(validPNG, "data:image/png;base64,")
	tests := []struct {
		name, uri string
	}{
		{name: "bare percent escape", uri: "data:image/png,%"},
		{name: "short percent escape", uri: "data:image/png,%2"},
		{name: "non-hex percent escape", uri: "data:image/png,%GG"},
		{name: "invalid second escape after valid byte", uri: "data:image/png,%41%XZ"},
		{name: "MIME does not match decoded format", uri: "data:image/jpeg;base64," + payload},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{usedPixels: 7, usedEmbeddedSVGBytes: 11}
			_, release, err := decodeEmbeddedSVGImage(tt.uri, budget, 2, 2)
			if err == nil {
				if release != nil {
					release()
				}
				t.Fatal("invalid data URI was accepted")
			}
			if release != nil {
				t.Fatal("rejected data URI returned a release callback")
			}
			if budget.usedPixels != 7 || budget.usedEmbeddedSVGBytes != 11 {
				t.Fatalf("budget after rejection = pixels:%d bytes:%d, want pixels:7 bytes:11",
					budget.usedPixels, budget.usedEmbeddedSVGBytes)
			}
		})
	}

	for _, malformed := range []string{"%", "%2", "%GG", "%41%XZ"} {
		t.Run("embedded SVG/"+malformed, func(t *testing.T) {
			budget := &temporarySurfaceBudget{usedPixels: 5, usedEmbeddedSVGBytes: 13}
			_, release, err := decodeEmbeddedSVGDocument("<svg/>"+malformed, false, budget, 1, 1)
			if err == nil {
				if release != nil {
					release()
				}
				t.Fatal("malformed embedded SVG percent encoding was accepted")
			}
			if release != nil {
				t.Fatal("rejected embedded SVG returned a release callback")
			}
			if budget.usedPixels != 5 || budget.usedEmbeddedSVGBytes != 13 ||
				budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
				t.Fatalf("budget after malformed escape = pixels:%d bytes:%d depth:%d stack:%v",
					budget.usedPixels, budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack)
			}
		})
	}
}

func embeddedPNGPercentEncoded(t *testing.T) string {
	t.Helper()
	dataURI := embeddedPNG(t)
	payload := strings.TrimPrefix(dataURI, "data:image/png;base64,")
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode PNG fixture: %v", err)
	}
	return "data:image/png," + url.PathEscape(string(raw))
}


// L1083: RFC 2397 media-type parameters are metadata, not part of the image
// payload; MIME type and the terminal Base64 marker are case-insensitive.
func TestEmbeddedImageDataURIMediaTypeParameterMatrix(t *testing.T) {
	validPNG := embeddedPNG(t)
	payload := strings.TrimPrefix(validPNG, "data:image/png;base64,")
	percentPayload := strings.TrimPrefix(embeddedPNGPercentEncoded(t), "data:image/png,")
	tests := []struct {
		name, uri, wantMediaType, wantPayload string
		wantBase64 bool
	}{
		{name: "uppercase media type and base64 marker", uri: "data:IMAGE/PNG;BASE64," + payload, wantMediaType: "image/png", wantPayload: payload, wantBase64: true},
		{name: "charset before base64 marker", uri: "data:image/png;charset=binary;BASE64," + payload, wantMediaType: "image/png", wantPayload: payload, wantBase64: true},
		{name: "quoted parameter before base64 marker", uri: `data:IMAGE/PNG;name="embedded fixture";charset=binary;base64,` + payload, wantMediaType: "image/png", wantPayload: payload, wantBase64: true},
		{name: "parameterized percent encoded payload", uri: "data:IMAGE/PNG;charset=binary;name=fixture," + percentPayload, wantMediaType: "image/png", wantPayload: percentPayload, wantBase64: false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			mediaType, gotPayload, base64Encoded, err := parseSVGDataURIHeader(tt.uri)
			if err != nil { t.Fatalf("parseSVGDataURIHeader(): %v", err) }
			if mediaType != tt.wantMediaType || gotPayload != tt.wantPayload || base64Encoded != tt.wantBase64 {
				t.Fatalf("parse result = (%q, payload length %d, base64 %v), want (%q, payload length %d, base64 %v)",
					mediaType, len(gotPayload), base64Encoded, tt.wantMediaType, len(tt.wantPayload), tt.wantBase64)
			}
			budget := &temporarySurfaceBudget{}
			decoded, release, err := decodeEmbeddedSVGImage(tt.uri, budget, 2, 2)
			if err != nil { t.Fatalf("decode parameterized image data URI: %v", err) }
			if decoded == nil || decoded.Bounds().Dx() != 2 || decoded.Bounds().Dy() != 2 {
				t.Fatalf("decoded image bounds = %v, want 2x2", decoded)
			}
			if release == nil { t.Fatal("successful decode returned no release callback") }
			release()
			if budget.usedPixels != 0 { t.Fatalf("pixel budget after release = %d, want 0", budget.usedPixels) }
		})
	}
}

func TestParseSVGDataURIHeaderRejectsMisplacedBase64Marker(t *testing.T) {
	invalid := []string{
		"data:image/png;base64;charset=binary,AAAA",
		"data:image/png;name=fixture;base64;version=1,AAAA",
	}
	for _, uri := range invalid {
		if _, _, _, err := parseSVGDataURIHeader(uri); err == nil {
			t.Errorf("parseSVGDataURIHeader(%q) unexpectedly succeeded", uri)
		}
	}
	// Ordinary MIME parameters followed by the terminal marker are valid.
	if _, _, encoded, err := parseSVGDataURIHeader("data:image/png;name=fixture;base64,AAAA"); err != nil || !encoded {
		t.Errorf("terminal Base64 marker after MIME parameters: encoded=%v err=%v", encoded, err)
	}
	// A parameter named "base64" with a value is an ordinary MIME parameter,
	// not the RFC 2397 transfer-encoding flag.
	if _, _, encoded, err := parseSVGDataURIHeader("data:image/png;base64=1,AAAA"); err != nil || encoded {
		t.Errorf("base64=1 MIME parameter: encoded=%v err=%v, want false and nil", encoded, err)
	}
}


// L1084: when a raster header is valid but pixel decoding fails after the
// temporary pixel reservation, the reservation must be released exactly once.
func TestEmbeddedRasterDecodeFailureReleasesPixelReservation(t *testing.T) {
	validURI := embeddedPNG(t)
	payload := strings.TrimPrefix(validURI, "data:image/png;base64,")
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode PNG fixture: %v", err)
	}
	if len(raw) < 32 {
		t.Fatalf("PNG fixture unexpectedly short: %d bytes", len(raw))
	}

	// Keep the signature and IHDR intact so DecodeConfig succeeds, but cut
	// through the compressed image stream so the full Decode must fail.
	truncated := raw[:len(raw)-16]
	if _, format, err := image.DecodeConfig(bytes.NewReader(truncated)); err != nil || format != "png" {
		t.Fatalf("truncated fixture DecodeConfig = format %q, err %v; want PNG header accepted", format, err)
	}
	if _, _, err := image.Decode(bytes.NewReader(truncated)); err == nil {
		t.Fatal("truncated fixture unexpectedly decoded as a complete PNG")
	}

	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(truncated)
	const initialPixels int64 = 5
	const initialBytes int64 = 17
	budget := &temporarySurfaceBudget{
		usedPixels: initialPixels,
		usedEmbeddedSVGBytes: initialBytes,
	}
	decoded, release, err := decodeEmbeddedSVGImage(uri, budget, 2, 2)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatal("truncated PNG unexpectedly decoded")
	}
	if decoded != nil {
		t.Fatalf("failed decode returned image %T", decoded)
	}
	if release != nil {
		t.Fatal("failed decode returned a release callback")
	}
	if budget.usedPixels != initialPixels || budget.usedEmbeddedSVGBytes != initialBytes {
		t.Fatalf("budget after decode failure = pixels:%d bytes:%d, want pixels:%d bytes:%d",
			budget.usedPixels, budget.usedEmbeddedSVGBytes, initialPixels, initialBytes)
	}
}


// L1085: JPEG and GIF decoder failures must unwind the same temporary pixel
// reservation as PNG failures, even when their headers remain inspectable.
func TestEmbeddedJPEGAndGIFDecodeFailuresReleasePixelReservation(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.Set(x, y, color.NRGBA{R: 40, G: 150, B: 210, A: 255})
		}
	}
	var jpegBuffer bytes.Buffer
	if err := jpeg.Encode(&jpegBuffer, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode JPEG fixture: %v", err)
	}
	var gifBuffer bytes.Buffer
	if err := gif.Encode(&gifBuffer, img, nil); err != nil {
		t.Fatalf("encode GIF fixture: %v", err)
	}

	fixtures := []struct {
		name, mediaType, format string
		data []byte
	}{
		{name: "JPEG", mediaType: "image/jpeg", format: "jpeg", data: jpegBuffer.Bytes()},
		{name: "GIF", mediaType: "image/gif", format: "gif", data: gifBuffer.Bytes()},
	}
	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(fixture.name, func(t *testing.T) {
			var truncated []byte
			// Find a deterministic truncation that retains a readable image
			// header while making the full decoder reject the payload.
			for cut := len(fixture.data) - 1; cut >= 16; cut-- {
				candidate := fixture.data[:cut]
				_, format, configErr := image.DecodeConfig(bytes.NewReader(candidate))
				if configErr != nil || format != fixture.format {
					continue
				}
				if _, _, decodeErr := image.Decode(bytes.NewReader(candidate)); decodeErr != nil {
					truncated = candidate
					break
				}
			}
			if truncated == nil {
				t.Fatal("could not construct truncated payload with valid DecodeConfig and failing Decode")
			}

			uri := "data:" + fixture.mediaType + ";base64," + base64.StdEncoding.EncodeToString(truncated)
			const initialPixels int64 = 9
			const initialBytes int64 = 23
			budget := &temporarySurfaceBudget{usedPixels: initialPixels, usedEmbeddedSVGBytes: initialBytes}
			decoded, release, err := decodeEmbeddedSVGImage(uri, budget, 2, 2)
			if err == nil {
				if release != nil {
					release()
				}
				t.Fatal("truncated raster payload unexpectedly decoded")
			}
			if decoded != nil {
				t.Fatalf("failed decode returned image %T", decoded)
			}
			if release != nil {
				t.Fatal("failed decode returned a release callback")
			}
			if budget.usedPixels != initialPixels || budget.usedEmbeddedSVGBytes != initialBytes {
				t.Fatalf("budget after failed %s decode = pixels:%d bytes:%d, want pixels:%d bytes:%d",
					fixture.name, budget.usedPixels, budget.usedEmbeddedSVGBytes, initialPixels, initialBytes)
			}
		})
	}
}


// L1086: data-URI size limits apply to decoded bytes, while Base64 padding
// and percent-escape syntax must be validated independently.
func TestEmbeddedRasterDataURIPayloadSizeAndBase64PaddingBoundaries(t *testing.T) {
	const limit = int(maxEmbeddedSVGResourceBytes)
	if limit <= 0 {
		t.Fatalf("test requires a positive resource limit, got %d", limit)
	}
	validPNG := embeddedPNG(t)
	pngPayload := strings.TrimPrefix(validPNG, "data:image/png;base64,")
	pngBytes, err := base64.StdEncoding.DecodeString(pngPayload)
	if err != nil {
		t.Fatalf("decode PNG fixture: %v", err)
	}
	if len(pngBytes) >= limit {
		t.Fatalf("PNG fixture length %d is not below resource limit %d", len(pngBytes), limit)
	}

	// A valid image remains accepted when its payload is padded to the
	// configured decoded-byte limit using legal trailing PNG ancillary data
	// is not practical here; instead test exact decoder input size with a
	// percent-encoded opaque suffix is intentionally rejected by the image
	// decoder, while the resource gate must distinguish the byte boundary.
	exactSize := strings.Repeat("A", limit)
	overSize := strings.Repeat("A", limit+1)
	for _, tc := range []struct {
		name, payload string
		wantTooLarge bool
	}{
		{name: "exact decoded size", payload: exactSize},
		{name: "one byte over decoded size", payload: overSize, wantTooLarge: true},
	} {
		t.Run("percent/"+tc.name, func(t *testing.T) {
			uri := "data:image/png," + url.PathEscape(tc.payload)
			_, _, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
			if tc.wantTooLarge {
				if !errors.Is(decodeErr, ErrInputTooLarge) {
					t.Fatalf("error = %v, want ErrInputTooLarge", decodeErr)
				}
			} else if errors.Is(decodeErr, ErrInputTooLarge) {
				t.Fatalf("exact-limit payload unexpectedly rejected as too large: %v", decodeErr)
			}
		})
	}

	// Oversized Base64 input is rejected by the encoded-length preflight
	// before the streaming decoder or image parser needs to consume it.
	tooLongBase64 := strings.Repeat("A", base64.StdEncoding.EncodedLen(limit)+5)
	_, _, preflightErr := decodeEmbeddedSVGImage("data:image/png;base64,"+tooLongBase64, &temporarySurfaceBudget{}, 1, 1)
	if !errors.Is(preflightErr, ErrInputTooLarge) {
		t.Fatalf("oversized Base64 preflight error = %v, want ErrInputTooLarge", preflightErr)
	}

	// Strict Base64 accepts canonical padding and rejects excess padding,
	// impossible remainder lengths, and non-alphabet suffixes.
	for _, tc := range []struct {
		name, suffix string
		wantInvalid bool
	}{
		{name: "canonical one-byte padding", suffix: "YQ=="},
		{name: "canonical two-byte padding", suffix: "YWI="},
		{name: "excess padding", suffix: "YQ===", wantInvalid: true},
		{name: "impossible remainder", suffix: "Y", wantInvalid: true},
		{name: "non-alphabet suffix", suffix: "YQ==$", wantInvalid: true},
	} {
		t.Run("base64/"+tc.name, func(t *testing.T) {
			_, err := io.Copy(io.Discard, base64.NewDecoder(base64.StdEncoding.Strict(), strings.NewReader(tc.suffix)))
			if tc.wantInvalid && err == nil {
				t.Fatal("invalid Base64 suffix was accepted")
			}
			if !tc.wantInvalid && err != nil {
				t.Fatalf("canonical Base64 suffix rejected: %v", err)
			}
		})
	}

	// Exercise the public data-URI path with malformed padding and ensure
	// rejection does not consume caller-owned resource counters.
	for _, suffix := range []string{"YQ===", "YQ==$", "Y"} {
		budget := &temporarySurfaceBudget{usedPixels: 3, usedEmbeddedSVGBytes: 7}
		_, release, decodeErr := decodeEmbeddedSVGImage("data:image/png;base64,"+suffix, budget, 1, 1)
		if decodeErr == nil {
			if release != nil { release() }
			t.Errorf("malformed Base64 payload %q was accepted", suffix)
		}
		if release != nil {
			t.Errorf("malformed Base64 payload %q returned a release callback", suffix)
		}
		if budget.usedPixels != 3 || budget.usedEmbeddedSVGBytes != 7 {
			t.Errorf("budget changed for malformed Base64 %q: pixels=%d bytes=%d", suffix, budget.usedPixels, budget.usedEmbeddedSVGBytes)
		}
	}
}


// L1087: image and feImage embedded resources share exact Base64 decoded-size
// accounting and preserve arbitrary percent-decoded octets without bypasses.
func TestEmbeddedSVGBase64DecodedSizeAndPercentEncodedOctets(t *testing.T) {
	for _, tc := range []struct {
		encoded string
		want int64
		wantErr bool
	}{
		{encoded: "", want: 0},
		{encoded: "YQ==", want: 1},
		{encoded: "YWI=", want: 2},
		{encoded: "YWJj", want: 3},
		{encoded: "YQ===", wantErr: true},
		{encoded: "YQ=A", wantErr: true},
		{encoded: "Y", wantErr: true},
		{encoded: "YQ-$", wantErr: true},
	} {
		got, err := embeddedSVGBase64DecodedSize(tc.encoded)
		if tc.wantErr {
			if err == nil { t.Errorf("size(%q) = %d, want invalid encoding", tc.encoded, got) }
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("size(%q) = %d, %v; want %d, nil", tc.encoded, got, err, tc.want)
		}
	}

	for _, rawSize := range []int{int(maxEmbeddedSVGResourceBytes), int(maxEmbeddedSVGResourceBytes)+1} {
		payload := base64.StdEncoding.EncodeToString(make([]byte, rawSize))
		got, err := embeddedSVGBase64DecodedSize(payload)
		if err != nil { t.Fatalf("size for %d-byte payload: %v", rawSize, err) }
		if got != int64(rawSize) { t.Fatalf("decoded size = %d, want %d", got, rawSize) }
		if (got > maxEmbeddedSVGResourceBytes) != (rawSize > int(maxEmbeddedSVGResourceBytes)) {
			t.Fatalf("resource-limit classification mismatch for %d-byte payload: %d", rawSize, got)
		}
	}

	validURI := embeddedPNG(t)
	payload := strings.TrimPrefix(validURI, "data:image/png;base64,")
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil { t.Fatalf("decode PNG fixture: %v", err) }
	for _, suffix := range [][]byte{{0}, {0xc3, 0xa9}} {
		encoded := append(append([]byte(nil), raw...), suffix...)
		uri := "data:image/png," + url.PathEscape(string(encoded))
		_, _, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
		if decodeErr == nil {
			t.Errorf("percent-encoded PNG with suffix %x unexpectedly decoded", suffix)
		}
	}
}


// L1088/L1089: valid raster payloads at the exact decoded-source byte
// ceiling are accepted by the complete embedded-image decode path for both
// Base64 and URI percent-encoded RFC 2397 payloads.
func TestDecodeEmbeddedRasterAcceptsValidPNGAtExactDecodedByteLimit(t *testing.T) {
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatalf("encode PNG fixture: %v", err)
	}
	base := original.Bytes()
	if len(base) < 12 || string(base[len(base)-8:len(base)-4]) != "IEND" {
		t.Fatalf("unexpected PNG fixture ending: %x", base[max(0, len(base)-16):])
	}
	limit := int(maxEmbeddedSVGResourceBytes)
	chunkDataSize := limit - len(base) - 12
	if chunkDataSize < 2 {
		t.Fatalf("resource limit %d is too small for PNG fixture", limit)
	}
	chunk := make([]byte, 12+chunkDataSize)
	binary.BigEndian.PutUint32(chunk[:4], uint32(chunkDataSize))
	copy(chunk[4:8], "tEXt")
	chunk[8], chunk[9] = 'k', 0
	copy(chunk[10:8+chunkDataSize], bytes.Repeat([]byte{'x'}, chunkDataSize-2))
	binary.BigEndian.PutUint32(chunk[len(chunk)-4:], crc32.ChecksumIEEE(chunk[4:len(chunk)-4]))
	insertAt := len(base) - 12
	payload := make([]byte, 0, limit)
	payload = append(payload, base[:insertAt]...)
	payload = append(payload, chunk...)
	payload = append(payload, base[insertAt:]...)
	if len(payload) != limit {
		t.Fatalf("PNG payload size = %d, want exact limit %d", len(payload), limit)
	}

	var escaped strings.Builder
	escaped.Grow(len(payload) * 3)
	for _, b := range payload {
		fmt.Fprintf(&escaped, "%%%02X", b)
	}
	for _, tc := range []struct {
		name, uri string
	}{
		{name: "base64", uri: "data:image/png;base64," + base64.StdEncoding.EncodeToString(payload)},
		{name: "percent-encoded", uri: "data:image/png," + escaped.String()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGImage(tc.uri, budget, 1, 1)
			if err != nil {
				t.Fatalf("decode exact-limit valid PNG: %v", err)
			}
			if img == nil || img.Bounds().Dx() != 1 || img.Bounds().Dy() != 1 {
				t.Fatalf("decoded image = %#v, want 1x1 image", img)
			}
			if release == nil {
				t.Fatal("successful decode returned no release callback")
			}
			release()
			if budget.usedPixels != 0 || budget.usedEmbeddedSVGBytes != 0 {
				t.Fatalf("budget after release = pixels:%d bytes:%d, want zero",
					budget.usedPixels, budget.usedEmbeddedSVGBytes)
			}
		})
	}
}


// L1090: overflow:visible permits slice overflow, but meet must retain its
// letterboxed transparent bands because the source has no pixels there.
func TestDrawSVGImageMeetOverflowVisibleKeepsLetterboxTransparent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				src.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
			}
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<image x="2" y="2" width="4" height="4" preserveAspectRatio="xMidYMid meet"
			overflow="visible" href="` + href + `"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(meet with overflow:visible): %v", err)
	}

	for _, point := range [][2]int{{3, 2}, {3, 5}, {3, 6}, {3, 1}, {3, 0}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("letterbox/outside pixel %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {3, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.A < 240 {
			t.Errorf("left source pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {5, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.B < 240 || got.A < 240 {
			t.Errorf("right source pixel %v = %#v, want opaque blue", point, got)
		}
	}
}


// L1091: preserveAspectRatio=none fills the complete positioning viewport;
// overflow:visible must not extend the paint outside that viewport.
func TestDrawSVGImageNoneOverflowVisibleFillsOnlyPositioningViewport(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 40, G: 180, B: 90, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<image x="2" y="2" width="4" height="4" preserveAspectRatio="none"
			overflow="visible" href="` + href + `"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(none with overflow:visible): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			inside := x >= 2 && x < 6 && y >= 2 && y < 6
			if inside {
				if got.R < 35 || got.G < 170 || got.B < 80 || got.A < 240 {
					t.Errorf("viewport pixel (%d,%d) = %#v, want opaque source color", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("outside pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


// L1092: image meet alignment is evaluated in the element's local viewport,
// then the complete image geometry follows the element transform.
func TestDrawSVGImageMeetLetterboxFollowsTranslatedNonUniformTransform(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				src.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
			}
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<image x="1" y="1" width="4" height="4"
			preserveAspectRatio="xMidYMid meet"
			transform="translate(2 1) scale(2 1)" href="` + href + `"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render(transformed image meet): %v", err)
	}

	for _, point := range [][2]int{{5, 2}, {5, 5}, {3, 3}, {12, 3}, {8, 1}, {8, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed image content %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {6, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.A < 240 {
			t.Errorf("transformed left source pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{9, 3}, {10, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.B < 240 || got.A < 240 {
			t.Errorf("transformed right source pixel %v = %#v, want opaque blue", point, got)
		}
	}
}


// L1093: a rotated image is sampled through inverse mapping; the rotated
// viewport's bounding-box corners must not be filled by the axis-aligned box.
func TestDrawSVGImageMeetRotatedViewportDoesNotPaintBoundingBoxCorners(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				src.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
			}
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<image x="1" y="1" width="4" height="4"
			preserveAspectRatio="xMidYMid meet"
			transform="translate(8 0) rotate(90)" href="` + href + `"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(rotated image meet): %v", err)
	}

	for _, point := range [][2]int{{3, 1}, {7, 1}, {3, 4}, {7, 4}, {5, 0}, {5, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated viewport corner/outside %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{5, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.A < 240 {
			t.Errorf("rotated red source pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {5, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.B < 240 || got.A < 240 {
			t.Errorf("rotated blue source pixel %v = %#v, want opaque blue", point, got)
		}
	}
}


// L1094: an ancestor clipPath intersects the rotated image paint; it must
// neither expand to the image bounds nor be transformed with the image.
func TestDrawSVGImageRotatedViewportIntersectsAncestorClipPath(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				src.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
			}
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs>
			<clipPath id="ancestor-clip">
				<rect x="4" y="0" width="1" height="8"/>
			</clipPath>
		</defs>
		<g clip-path="url(#ancestor-clip)">
			<image x="1" y="1" width="4" height="4"
				preserveAspectRatio="xMidYMid meet"
				transform="translate(8 0) rotate(90)" href="` + href + `"/>
		</g>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(rotated image with ancestor clipPath): %v", err)
	}

	for _, point := range [][2]int{{4, 2}, {4, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 {
			t.Errorf("clipped image interior %v = %#v, want opaque source pixel", point, got)
		}
	}
	for _, point := range [][2]int{{5, 2}, {5, 4}, {4, 6}, {3, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("clip/image intersection exterior %v = %#v, want transparent", point, got)
		}
	}
}


// L1095: nested ancestor clipPaths remain in user space while the image's
// translated/scaled geometry is transformed independently.
func TestDrawSVGImageTranslatedScaledNestedAncestorClipPaths(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{G: 220, B: 80, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<clipPath id="outer-clip"><rect x="4" y="1" width="5" height="5"/></clipPath>
			<clipPath id="inner-clip"><rect x="5" y="2" width="2" height="3"/></clipPath>
		</defs>
		<g clip-path="url(#outer-clip)">
			<g clip-path="url(#inner-clip)">
				<image x="1" y="1" width="4" height="2"
					preserveAspectRatio="none"
					transform="translate(2 1) scale(1.5 1)" href="` + href + `"/>
			</g>
		</g>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(transformed image with nested clipPaths): %v", err)
	}
	for _, point := range [][2]int{{5, 2}, {6, 2}, {5, 3}, {6, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 || got.G < 200 || got.B < 60 {
			t.Errorf("nested clip intersection %v = %#v, want opaque source color", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {7, 3}, {5, 4}, {8, 3}, {5, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested clip/image exterior %v = %#v, want transparent", point, got)
		}
	}
}


// L1096: a clipPath attached directly to an image element must produce the
// same device-space intersection as the equivalent ancestor clipPath. The
// image transform is independent of the clip's user-space coordinate system.
func TestDrawSVGImageDirectClipPathMatchesAncestorClipPath(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{G: 220, B: 80, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	const definitions = `<defs>
		<clipPath id="image-local-clip" clipPathUnits="userSpaceOnUse">
			<rect x="2" y="1" width="1.3333333333333333" height="3"/>
		</clipPath>
		<clipPath id="ancestor-clip" clipPathUnits="userSpaceOnUse">
			<rect x="5" y="2" width="2" height="3"/>
		</clipPath>
	</defs>`
	const imageElement = `<image x="1" y="1" width="4" height="2"
		preserveAspectRatio="none" transform="translate(2 1) scale(1.5 1)"
		href="`
	directSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">` +
		definitions + imageElement + href + `" clip-path="url(#image-local-clip)"/></svg>`)
	ancestorSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">` +
		definitions + `<g clip-path="url(#ancestor-clip)">` + imageElement + href + `"/></g></svg>`)

	direct, err := Render(directSVG, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(image with direct clipPath): %v", err)
	}
	ancestor, err := Render(ancestorSVG, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(image with ancestor clipPath): %v", err)
	}
	if !bytes.Equal(direct.Pix, ancestor.Pix) {
		t.Fatal("direct image clipPath output differs from equivalent ancestor clipPath output")
	}

	for _, point := range [][2]int{{5, 2}, {6, 2}, {5, 3}, {6, 3}} {
		got := color.NRGBAModel.Convert(direct.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 || got.G < 200 || got.B < 60 {
			t.Errorf("direct clip intersection %v = %#v, want opaque source color", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {7, 3}, {5, 4}, {8, 3}, {5, 1}} {
		got := color.NRGBAModel.Convert(direct.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("direct clip/image exterior %v = %#v, want transparent", point, got)
		}
	}
}


// L1097: objectBoundingBox clipping on an image is resolved from the
// image's local, pre-transform bounds, then follows the image CTM exactly
// once. Compare it with the equivalent parent-space userSpaceOnUse clip.
func TestDrawSVGImageObjectBoundingBoxClipPathMatchesParentSpaceClip(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{G: 220, B: 80, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	const definitions = `<defs>
		<clipPath id="object-clip" clipPathUnits="objectBoundingBox">
			<rect x="0.25" y="0" width="0.5" height="1"/>
		</clipPath>
		<clipPath id="parent-clip" clipPathUnits="userSpaceOnUse">
			<rect x="5" y="2" width="3" height="2"/>
		</clipPath>
	</defs>`
	const imageElement = `<image x="1" y="1" width="4" height="2"
		preserveAspectRatio="none" transform="translate(2 1) scale(1.5 1)"
		href="`
	objectSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">` +
		definitions + imageElement + href + `" clip-path="url(#object-clip)"/></svg>`)
	parentSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">` +
		definitions + `<g clip-path="url(#parent-clip)">` + imageElement + href + `"/></g></svg>`)

	objectRendered, err := Render(objectSVG, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(image with objectBoundingBox clipPath): %v", err)
	}
	parentRendered, err := Render(parentSVG, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(image with equivalent parent-space clipPath): %v", err)
	}
	if !bytes.Equal(objectRendered.Pix, parentRendered.Pix) {
		t.Fatal("objectBoundingBox image clipPath differs from equivalent parent-space clipping")
	}

	for _, point := range [][2]int{{5, 2}, {6, 2}, {7, 2}, {5, 3}, {6, 3}, {7, 3}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 || got.G < 200 || got.B < 60 {
			t.Errorf("objectBoundingBox clip interior %v = %#v, want opaque source color", point, got)
		}
	}
	for _, point := range [][2]int{{4, 2}, {8, 2}, {5, 1}, {5, 4}, {9, 3}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("objectBoundingBox clip exterior %v = %#v, want transparent", point, got)
		}
	}
}


// L1098: objectBoundingBox clip normalization uses fractional image geometry
// before nested group transforms. Compare against a parent-space clip so
// rounded device bounds cannot accidentally define the clip rectangle.
func TestDrawSVGImageFractionalObjectBoundsClipPathWithNestedTransforms(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{G: 220, B: 80, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	const definitions = `<defs>
		<clipPath id="fractional-object-clip" clipPathUnits="objectBoundingBox">
			<rect x="0.25" y="0.2" width="0.5" height="0.6"/>
		</clipPath>
		<clipPath id="parent-space-clip" clipPathUnits="userSpaceOnUse">
			<rect x="5.5625" y="3.5" width="3.375" height="1.875"/>
		</clipPath>
	</defs>`
	const imageElement = `<image x="1.25" y="1.5" width="4.5" height="2.5"
		preserveAspectRatio="none" href="`
	objectSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="9">` +
		definitions + `<g transform="translate(2 1) scale(1.5 1.25)">` +
		imageElement + href + `" clip-path="url(#fractional-object-clip)"/></g></svg>`)
	parentSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="9">` +
		definitions + `<g clip-path="url(#parent-space-clip)">` +
		`<g transform="translate(2 1) scale(1.5 1.25)">` +
		imageElement + href + `"/></g></g></svg>`)

	objectRendered, err := Render(objectSVG, Options{Width: 14, Height: 9})
	if err != nil {
		t.Fatalf("Render(fractional objectBoundingBox image clip): %v", err)
	}
	parentRendered, err := Render(parentSVG, Options{Width: 14, Height: 9})
	if err != nil {
		t.Fatalf("Render(equivalent nested parent-space clip): %v", err)
	}
	if !bytes.Equal(objectRendered.Pix, parentRendered.Pix) {
		t.Fatal("fractional objectBoundingBox clip differs from equivalent nested parent-space clip")
	}

	// Pixels fully inside the transformed clip must retain the opaque source.
	for _, point := range [][2]int{{6, 4}, {7, 4}, {8, 4}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 || got.G < 200 || got.B < 60 {
			t.Errorf("fractional object clip interior %v = %#v, want opaque source color", point, got)
		}
	}
	// These samples are wholly outside the fractional clip bounds.
	for _, point := range [][2]int{{4, 4}, {9, 4}, {6, 2}, {6, 6}, {10, 5}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("fractional object clip exterior %v = %#v, want transparent", point, got)
		}
	}
	// The transformed clip has fractional edges at x=5.5625, x=8.9375,
	// y=3.5 and y=5.375. Edge pixels must therefore retain partial coverage.
	for _, point := range [][2]int{{5, 4}, {6, 3}, {6, 5}, {8, 5}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A == 0 || got.A >= 240 {
			t.Errorf("fractional object clip edge %v = %#v, want partial coverage", point, got)
		}
	}
}


// L1099: an image objectBoundingBox clip inside a nested SVG is normalized
// against the image's local bounds, while the nested viewBox mapping is
// applied once. A following percentage-sized sibling must use the restored
// outer viewport rather than the nested viewBox dimensions.
func TestDrawSVGImageObjectBoundingBoxClipInNestedSVGRestoresOuterViewport(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<clipPath id="nested-image-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.25" width="0.5" height="0.5"/>
			</clipPath>
		</defs>
		<svg x="2" y="1" width="12" height="9" viewBox="10 20 4 3"
			preserveAspectRatio="none">
			<image x="10" y="20" width="4" height="3"
				preserveAspectRatio="none" href="` + href + `"
				clip-path="url(#nested-image-clip)"/>
		</svg>
		<rect x="80%" y="0" width="10%" height="10%" fill="#0000ff"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render(image objectBoundingBox clip in nested SVG): %v", err)
	}

	// Keep opaque-interior samples away from the fractional top/bottom
	// edges of the objectBoundingBox clip after nested viewport mapping.
	for _, point := range [][2]int{{6, 4}, {7, 5}, {10, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.A < 240 {
			t.Errorf("nested image clip interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{4, 5}, {11, 5}, {8, 2}, {8, 8}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested image clip exterior %v = %#v, want transparent", point, got)
		}
	}

	outerSibling := color.NRGBAModel.Convert(img.At(16, 0)).(color.NRGBA)
	if outerSibling.B < 240 || outerSibling.R > 10 || outerSibling.A < 240 {
		t.Errorf("outer percentage sibling = %#v, want opaque blue at outer viewport position", outerSibling)
	}
	leakedViewport := color.NRGBAModel.Convert(img.At(3, 0)).(color.NRGBA)
	if leakedViewport.B > 10 {
		t.Errorf("nested viewBox viewport leaked into outer sibling percentages: %#v", leakedViewport)
	}
}


// L1100: objectBoundingBox and equivalent userSpaceOnUse clips on an image
// remain identical through nested SVG meet/slice/none viewport mapping.
func TestDrawSVGImageClipUnitsMatchInsideNestedSVGPreserveAspectRatioModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 20, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	cases := []struct {
		name string
		preserve string
	}{
		{name: "meet", preserve: "xMidYMid meet"},
		{name: "slice", preserve: "xMidYMid slice"},
		{name: "none", preserve: "none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const definitions = `<defs>
				<clipPath id="image-object-clip" clipPathUnits="objectBoundingBox">
					<rect x="0.25" y="0.25" width="0.5" height="0.5"/>
				</clipPath>
				<clipPath id="image-user-clip" clipPathUnits="userSpaceOnUse">
					<rect x="11" y="20.75" width="2" height="1.5"/>
				</clipPath>
			</defs>`
			const imageStart = `<image x="10" y="20" width="4" height="3"
				preserveAspectRatio="none" href="`
			prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">` +
				definitions + `<svg x="2" y="1" width="12" height="6"
				viewBox="10 20 4 3" preserveAspectRatio="` + tc.preserve + `">`
			objectSVG := []byte(prefix + imageStart + href +
				`" clip-path="url(#image-object-clip)"/></svg></svg>`)
			userSVG := []byte(prefix + imageStart + href +
				`" clip-path="url(#image-user-clip)"/></svg></svg>`)

			objectRendered, err := Render(objectSVG, Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox clip, %s): %v", tc.name, err)
			}
			userRendered, err := Render(userSVG, Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render(userSpaceOnUse clip, %s): %v", tc.name, err)
			}
			if !bytes.Equal(objectRendered.Pix, userRendered.Pix) {
				t.Fatalf("objectBoundingBox and userSpaceOnUse outputs differ for %s", tc.name)
			}

			painted, transparent := 0, 0
			for y := 0; y < 12; y++ {
				for x := 0; x < 20; x++ {
					got := color.NRGBAModel.Convert(objectRendered.At(x, y)).(color.NRGBA)
					if got.A == 0 {
						transparent++
						continue
					}
					painted++
					if got.R < 200 || got.G > 60 || got.B > 40 {
						// Fractional preserveAspectRatio viewport edges are
						// antialiased; partial alpha is valid coverage, not a
						// change to the clipped source color.
						t.Errorf("unexpected nested image color at (%d,%d) for %s: %#v", x, y, tc.name, got)
					}
				}
			}
			if painted == 0 || transparent == 0 {
				t.Fatalf("nested image %s painted=%d transparent=%d; want both clipped content and transparent exterior", tc.name, painted, transparent)
			}
		})
	}
}


// L1101: an ancestor user-space clip intersects the nested SVG viewport and
// the image-local clip; the ancestor clip must not replace the image's
// object bounds, and its reference scope must not affect a later sibling.
func TestDrawSVGImageNestedObjectClipIntersectsAncestorClipAcrossViewportModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 20, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	cases := []struct {
		name string
		preserve string
	}{
		{name: "meet", preserve: "xMidYMid meet"},
		{name: "slice", preserve: "xMidYMid slice"},
		{name: "none", preserve: "none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const definitions = `<defs>
				<clipPath id="ancestor-clip" clipPathUnits="userSpaceOnUse">
					<rect x="7" y="3" width="2" height="2"/>
				</clipPath>
				<clipPath id="image-object-clip" clipPathUnits="objectBoundingBox">
					<rect x="0.25" y="0.25" width="0.5" height="0.5"/>
				</clipPath>
				<clipPath id="image-user-clip" clipPathUnits="userSpaceOnUse">
					<rect x="11" y="20.75" width="2" height="1.5"/>
				</clipPath>
			</defs>`
			const imageStart = `<image x="10" y="20" width="4" height="3"
				preserveAspectRatio="none" href="`
			prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">` +
				definitions + `<g clip-path="url(#ancestor-clip)">
					<svg x="2" y="1" width="12" height="6" viewBox="10 20 4 3"
						preserveAspectRatio="` + tc.preserve + `">`
			suffix := `</svg></g><rect x="16" y="0" width="2" height="1" fill="#0000ff"/></svg>`
			objectSVG := []byte(prefix + imageStart + href +
				`" clip-path="url(#image-object-clip)"/>` + suffix)
			userSVG := []byte(prefix + imageStart + href +
				`" clip-path="url(#image-user-clip)"/>` + suffix)

			objectRendered, err := Render(objectSVG, Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox clip under ancestor clip, %s): %v", tc.name, err)
			}
			userRendered, err := Render(userSVG, Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render(userSpaceOnUse clip under ancestor clip, %s): %v", tc.name, err)
			}
			if !bytes.Equal(objectRendered.Pix, userRendered.Pix) {
				t.Fatalf("image clip units differ after ancestor clip intersection for %s", tc.name)
			}

			inside := color.NRGBAModel.Convert(objectRendered.At(7, 3)).(color.NRGBA)
			if inside.R < 200 || inside.G > 60 || inside.B > 40 || inside.A < 240 {
				t.Errorf("ancestor/image clip intersection at (7,3) for %s = %#v, want opaque red", tc.name, inside)
			}
			for _, point := range [][2]int{{6, 3}, {9, 3}, {7, 5}} {
				got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("outside ancestor/image clip intersection at %v for %s = %#v, want transparent", point, tc.name, got)
				}
			}
			sibling := color.NRGBAModel.Convert(objectRendered.At(16, 0)).(color.NRGBA)
			if sibling.B < 240 || sibling.R > 10 || sibling.A < 240 {
				t.Errorf("sibling after clipped nested SVG for %s = %#v, want opaque blue", tc.name, sibling)
			}
		})
	}
}


// L1102: the nested SVG viewport clip is independent of the image-local
// objectBoundingBox clip. Explicit overflow:visible exposes the clipped image
// portion outside the nested viewport; hidden must remove it.
func TestDrawSVGImageClipIntersectsNestedViewportOverflowAcrossModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 6, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 20, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	modes := []struct {
		name string
		preserve string
		outsideX int
	}{
		{name: "meet", preserve: "xMidYMid meet", outsideX: 2},
		{name: "slice", preserve: "xMidYMid slice", outsideX: 0},
		{name: "none", preserve: "none", outsideX: 0},
	}
	for _, mode := range modes {
		for _, overflow := range []string{"hidden", "visible"} {
			t.Run(mode.name+"/"+overflow, func(t *testing.T) {
				const definitions = `<defs>
					<clipPath id="image-object-clip" clipPathUnits="objectBoundingBox">
						<rect x="0" y="0" width="0.5" height="1"/>
					</clipPath>
					<clipPath id="image-user-clip" clipPathUnits="userSpaceOnUse">
						<rect x="8" y="20" width="3" height="3"/>
					</clipPath>
				</defs>`
				prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">` +
					definitions + `<svg x="3" y="1" width="9" height="4"
					viewBox="10 20 4 3" preserveAspectRatio="` + mode.preserve +
					`" overflow="` + overflow + `">`
				imageStart := `<image x="8" y="20" width="6" height="3"
					preserveAspectRatio="none" href="` + href
				suffix := `</svg><rect x="12" y="0" width="1" height="1" fill="#0000ff"/></svg>`
				objectSVG := []byte(prefix + imageStart + `" clip-path="url(#image-object-clip)"/>` + suffix)
				userSVG := []byte(prefix + imageStart + `" clip-path="url(#image-user-clip)"/>` + suffix)

				objectRendered, err := Render(objectSVG, Options{Width: 14, Height: 8})
				if err != nil {
					t.Fatalf("Render(objectBoundingBox clip, %s): %v", overflow, err)
				}
				userRendered, err := Render(userSVG, Options{Width: 14, Height: 8})
				if err != nil {
					t.Fatalf("Render(userSpaceOnUse clip, %s): %v", overflow, err)
				}
				if !bytes.Equal(objectRendered.Pix, userRendered.Pix) {
					t.Fatalf("image clip units differ for nested viewport %s/%s", mode.name, overflow)
				}

				inside := color.NRGBAModel.Convert(objectRendered.At(4, 2)).(color.NRGBA)
				if inside.R < 200 || inside.G > 60 || inside.B > 40 || inside.A < 240 {
					t.Errorf("inside nested viewport for %s/%s = %#v, want opaque red", mode.name, overflow, inside)
				}
				outside := color.NRGBAModel.Convert(objectRendered.At(mode.outsideX, 2)).(color.NRGBA)
				if overflow == "hidden" && outside.A != 0 {
					t.Errorf("hidden nested viewport leaked image at x=%d for %s: %#v", mode.outsideX, mode.name, outside)
				}
				if overflow == "visible" && (outside.R < 200 || outside.G > 60 || outside.B > 40 || outside.A < 240) {
					t.Errorf("visible nested viewport lost image overflow at x=%d for %s: %#v", mode.outsideX, mode.name, outside)
				}
				sibling := color.NRGBAModel.Convert(objectRendered.At(12, 0)).(color.NRGBA)
				if sibling.B < 240 || sibling.R > 10 || sibling.A < 240 {
					t.Errorf("following sibling after nested viewport for %s/%s = %#v, want opaque blue", mode.name, overflow, sibling)
				}
			})
		}
	}
}


// L1103: an explicit ancestor clip intersects image-local clipping while
// nested SVG overflow is visible. The image portion outside the nested
// viewport remains subject to the ancestor clip, not to a widened bbox.
func TestDrawSVGImageVisibleNestedOverflowIntersectsAncestorClip(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 6, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 20, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatalf("encode source PNG: %v", err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	modes := []struct {
		name string
		preserve string
		overflowX int
	}{
		{name: "meet", preserve: "xMidYMid meet", overflowX: 2},
		{name: "slice", preserve: "xMidYMid slice", overflowX: 0},
		{name: "none", preserve: "none", overflowX: 0},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			const definitions = `<defs>
				<clipPath id="ancestor-clip" clipPathUnits="userSpaceOnUse">
					<rect x="0.2" y="1.5" width="5" height="3"/>
				</clipPath>
				<clipPath id="image-object-clip" clipPathUnits="objectBoundingBox">
					<rect x="0" y="0" width="0.5" height="1"/>
				</clipPath>
				<clipPath id="image-user-clip" clipPathUnits="userSpaceOnUse">
					<rect x="9" y="20" width="3" height="3"/>
				</clipPath>
			</defs>`
			prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">` +
				definitions + `<g clip-path="url(#ancestor-clip)">
					<svg x="2" y="1" width="8" height="4" viewBox="10 20 4 3"
						preserveAspectRatio="` + mode.preserve + `" overflow="visible">`
			imageStart := `<image x="9" y="20" width="6" height="3"
				preserveAspectRatio="none" href="` + href
			suffix := `</svg></g><rect x="12" y="0" width="1" height="1" fill="#0000ff"/></svg>`
			objectSVG := []byte(prefix + imageStart + `" clip-path="url(#image-object-clip)"/>` + suffix)
			userSVG := []byte(prefix + imageStart + `" clip-path="url(#image-user-clip)"/>` + suffix)

			objectRendered, err := Render(objectSVG, Options{Width: 14, Height: 8})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox clip with ancestor clip): %v", err)
			}
			userRendered, err := Render(userSVG, Options{Width: 14, Height: 8})
			if err != nil {
				t.Fatalf("Render(userSpaceOnUse clip with ancestor clip): %v", err)
			}
			if !bytes.Equal(objectRendered.Pix, userRendered.Pix) {
				t.Fatalf("image clip units differ under visible overflow for %s", mode.name)
			}

			overflow := color.NRGBAModel.Convert(objectRendered.At(mode.overflowX, 2)).(color.NRGBA)
			if overflow.R < 200 || overflow.G > 60 || overflow.B > 40 {
				t.Errorf("ancestor-clipped visible overflow at x=%d for %s = %#v, want red", mode.overflowX, mode.name, overflow)
			}
			if mode.name == "meet" {
				if overflow.A < 240 {
					t.Errorf("interior ancestor-clipped overflow for meet = %#v, want opaque red", overflow)
				}
			} else if overflow.A < 180 || overflow.A >= 240 {
				t.Errorf("fractional ancestor clip edge for %s = %#v, want partially covered red", mode.name, overflow)
			}
			for _, point := range [][2]int{{6, 2}, {4, 5}} {
				got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("outside combined image/ancestor clip at %v for %s = %#v, want transparent", point, mode.name, got)
				}
			}
			sibling := color.NRGBAModel.Convert(objectRendered.At(12, 0)).(color.NRGBA)
			if sibling.B < 240 || sibling.R > 10 || sibling.A < 240 {
				t.Errorf("sibling after ancestor-clipped nested SVG for %s = %#v, want opaque blue", mode.name, sibling)
			}
		})
	}
}


// L1104: nested SVG clipping stages image paint before committing it to the
// destination. A deterministic embedded-image decode failure after the
// nested viewport surface is allocated must leave destination pixels and
// shared temporary-surface accounting unchanged; the same budget must retry.
func TestDrawSVGImageNestedViewportFailureReleasesSurfaceAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 6)
	dst := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.SetRGBA(x, y, color.RGBA{B: 90, A: 255})
		}
	}
	before := append([]byte(nil), dst.Pix...)
	nestedImage := &svgNode{name: "image", attrs: map[string]string{
		"x": "0", "y": "0", "width": "4", "height": "4",
		"href": "data:image/png;base64,%%%invalid%%%",
	}}
	nested := &svgNode{name: "svg", attrs: map[string]string{
		"x": "1", "y": "1", "width": "4", "height": "4",
		"viewBox": "0 0 4 4", "overflow": "hidden",
	}, children: []*svgNode{nestedImage}}
	sibling := &svgNode{name: "rect", attrs: map[string]string{
		"x": "6", "y": "1", "width": "1", "height": "1", "fill": "#0000ff",
	}}
	root := &svgNode{name: "svg", attrs: map[string]string{
		"width": "8", "height": "6",
	}, children: []*svgNode{nested, sibling}}
	budget := &temporarySurfaceBudget{viewportWidth: 37, viewportHeight: 29, viewportOriginX: 3, viewportOriginY: 5}

	_, _, err := renderTreeWithBudget(root, dst, budget)
	if err == nil {
		t.Fatal("render with malformed embedded image succeeded; want decode failure after nested viewport allocation")
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination pixels changed after nested image failed before viewport clip compositing")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after nested image failure = %d, want 0", budget.usedPixels)
	}
	if budget.viewportWidth != 37 || budget.viewportHeight != 29 ||
		budget.viewportOriginX != 3 || budget.viewportOriginY != 5 {
		t.Fatalf("shared viewport context after nested image failure = (%g,%g @ %g,%g), want restored (37,29 @ 3,5)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}

	nestedImage.attrs["href"] = embeddedPNG(t)
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("retry nested image render with same budget: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.viewportWidth != 37 || budget.viewportHeight != 29 ||
		budget.viewportOriginX != 3 || budget.viewportOriginY != 5 {
		t.Fatalf("shared viewport context after retry = (%g,%g @ %g,%g), want restored (37,29 @ 3,5)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	imagePixel := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
	if imagePixel.R < 200 || imagePixel.G > 60 || imagePixel.A < 240 {
		t.Errorf("retried nested image pixel = %#v, want opaque red", imagePixel)
	}
	siblingPixel := color.NRGBAModel.Convert(dst.At(6, 1)).(color.NRGBA)
	if siblingPixel.B < 240 || siblingPixel.R > 10 || siblingPixel.A < 240 {
		t.Errorf("sibling after retried nested image = %#v, want opaque blue", siblingPixel)
	}
}


// L1105: a nested SVG transform failure after its viewport surface is allocated
// must release both nested and ancestor clip staging surfaces. The clip
// reference stack and caller viewport context must be reusable for a retry.
func TestDrawSVGImageNestedTransformFailureRestoresClipStackAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 6)
	dst := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.SetRGBA(x, y, color.RGBA{G: 70, A: 255})
		}
	}
	before := append([]byte(nil), dst.Pix...)
	clip := &svgNode{name: "clipPath", attrs: map[string]string{
		"id": "nested-image-clip", "clipPathUnits": "userSpaceOnUse",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "8", "height": "6",
	}}}}
	nestedImage := &svgNode{name: "image", attrs: map[string]string{
		"x": "0", "y": "0", "width": "4", "height": "4",
		"href": embeddedPNG(t),
		"transform": "matrix(1e308 0 0 1 0 0)",
	}}
	nested := &svgNode{name: "svg", attrs: map[string]string{
		"x": "1", "y": "1", "width": "4", "height": "4",
		"viewBox": "0 0 4 4", "overflow": "hidden",
	}, children: []*svgNode{nestedImage}}
	group := &svgNode{name: "g", attrs: map[string]string{
		"clip-path": "url(#nested-image-clip)",
	}, children: []*svgNode{nested}}
	ids := map[string]*svgNode{"nested-image-clip": clip}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 6,
		viewportOriginX: 2, viewportOriginY: 3,
	}
	clipStack := make(map[string]bool)
	useStack := make(map[string]bool)
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}

	err := renderNode(dst, group, parent, identity(), nil, nil, ids, useStack, clipStack, budget)
	if err == nil || !strings.Contains(err.Error(), "non-finite bounds") {
		t.Fatalf("nested image transform failure = %v, want non-finite transformed image bounds after successful decode", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination pixels changed after nested image transform failure")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after transform failure = %d, want 0", budget.usedPixels)
	}
	if budget.viewportWidth != 8 || budget.viewportHeight != 6 ||
		budget.viewportOriginX != 2 || budget.viewportOriginY != 3 {
		t.Fatalf("viewport context after transform failure = (%g,%g @ %g,%g), want restored (8,6 @ 2,3)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	if len(clipStack) != 0 {
		t.Fatalf("clip reference stack after transform failure = %#v, want empty", clipStack)
	}

	delete(nestedImage.attrs, "transform")
	if err := renderNode(dst, group, parent, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("retry nested image render with corrected transform: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after retry = %d, want 0", budget.usedPixels)
	}
	if len(clipStack) != 0 {
		t.Fatalf("clip reference stack after retry = %#v, want empty", clipStack)
	}
	imagePixel := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
	if imagePixel.R < 200 || imagePixel.G > 60 || imagePixel.A < 240 {
		t.Errorf("retried nested image pixel = %#v, want opaque red", imagePixel)
	}
	sibling := &svgNode{name: "rect", attrs: map[string]string{
		"x": "6", "y": "1", "width": "1", "height": "1", "fill": "#0000ff",
	}}
	if err := renderNode(dst, sibling, parent, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render sibling after nested image retry: %v", err)
	}
	siblingPixel := color.NRGBAModel.Convert(dst.At(6, 1)).(color.NRGBA)
	if siblingPixel.B < 240 || siblingPixel.R > 10 || siblingPixel.A < 240 {
		t.Errorf("sibling after nested image retry = %#v, want opaque blue", siblingPixel)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after sibling render = %d, want 0", budget.usedPixels)
	}
}


// L1106: resource-budget exhaustion at nested viewport and ancestor clip-mask
// allocation must preserve pre-existing reservations and unwind all render state.
func TestDrawSVGImageNestedViewportAndAncestorClipBudgetFailuresRecover(t *testing.T) {
	for _, tc := range []struct {
		name string
		overflow string
	}{
		{name: "nested-viewport-allocation", overflow: "hidden"},
		{name: "ancestor-clip-mask-allocation", overflow: "visible"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 8, 6)
			dst := image.NewRGBA(bounds)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					dst.SetRGBA(x, y, color.RGBA{G: 80, A: 255})
				}
			}
			before := append([]byte(nil), dst.Pix...)
			clip := &svgNode{name: "clipPath", attrs: map[string]string{
				"id": "budget-image-clip", "clipPathUnits": "userSpaceOnUse",
			}, children: []*svgNode{{name: "rect", attrs: map[string]string{
				"x": "0", "y": "0", "width": "8", "height": "6",
			}}}}
			nestedImage := &svgNode{name: "image", attrs: map[string]string{
				"x": "0", "y": "0", "width": "4", "height": "4",
				"href": embeddedPNG(t),
			}}
			nested := &svgNode{name: "svg", attrs: map[string]string{
				"x": "1", "y": "1", "width": "4", "height": "4",
				"viewBox": "0 0 4 4", "overflow": tc.overflow,
			}, children: []*svgNode{nestedImage}}
			sibling := &svgNode{name: "rect", attrs: map[string]string{
				"x": "6", "y": "1", "width": "1", "height": "1", "fill": "#0000ff",
			}}
			group := &svgNode{name: "g", attrs: map[string]string{
				"clip-path": "url(#budget-image-clip)",
			}, children: []*svgNode{nested, sibling}}
			ids := map[string]*svgNode{"budget-image-clip": clip}
			initialPixels := maxTemporarySurfacePixels - int64(bounds.Dx()*bounds.Dy())
			if tc.name == "ancestor-clip-mask-allocation" {
				// The embedded 2x2 PNG briefly reserves four pixels while it
				// decodes. Leave exactly enough room for that decode after the
				// ancestor layer, but not for the subsequent clip mask.
				initialPixels -= 4
			}
			budget := &temporarySurfaceBudget{
				usedPixels: initialPixels,
				viewportWidth: 8, viewportHeight: 6,
				viewportOriginX: 2, viewportOriginY: 3,
			}
			clipStack := make(map[string]bool)
			useStack := make(map[string]bool)
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible",
				strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}

			err := renderNode(dst, group, parent, identity(), nil, nil, ids, useStack, clipStack, budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("render under exhausted temporary pixel budget = %v, want ErrTemporaryPixelLimit", err)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("destination pixels changed after temporary surface allocation failure")
			}
			if budget.usedPixels != initialPixels {
				t.Fatalf("temporary pixel budget after failure = %d, want preserved reservation %d", budget.usedPixels, initialPixels)
			}
			if budget.viewportWidth != 8 || budget.viewportHeight != 6 ||
				budget.viewportOriginX != 2 || budget.viewportOriginY != 3 {
				t.Fatalf("viewport context after failure = (%g,%g @ %g,%g), want restored (8,6 @ 2,3)",
					budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
			}
			if len(clipStack) != 0 {
				t.Fatalf("clip reference stack after failure = %#v, want empty", clipStack)
			}

			// Model the caller releasing its outstanding reservation so the
			// identical node graph can retry with the same budget object.
			budget.usedPixels = 0
			if err := renderNode(dst, group, parent, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
				t.Fatalf("retry after restoring temporary pixel budget: %v", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after retry = %d, want 0", budget.usedPixels)
			}
			if len(clipStack) != 0 {
				t.Fatalf("clip reference stack after retry = %#v, want empty", clipStack)
			}
			imagePixel := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
			if imagePixel.R < 200 || imagePixel.G > 60 || imagePixel.A < 240 {
				t.Errorf("image pixel after retry = %#v, want opaque red", imagePixel)
			}
			siblingPixel := color.NRGBAModel.Convert(dst.At(6, 1)).(color.NRGBA)
			if siblingPixel.B < 240 || siblingPixel.R > 10 || siblingPixel.A < 240 {
				t.Errorf("sibling pixel after retry = %#v, want opaque blue", siblingPixel)
			}
		})
	}
}


// L1107: nested image decode must fit exactly at the aggregate temporary pixel
// boundary, reject a one-pixel-over reservation, and unwind the viewport layer.
func TestDrawSVGImageNestedViewportDecodeExactTemporaryPixelBoundary(t *testing.T) {
	for _, tc := range []struct {
		name string
		headroom int64
		wantErr bool
	}{
		{name: "exact-boundary", headroom: 52},
		{name: "one-pixel-over", headroom: 51, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 8, 6)
			dst := image.NewRGBA(bounds)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					dst.SetRGBA(x, y, color.RGBA{G: 95, A: 255})
				}
			}
			before := append([]byte(nil), dst.Pix...)
			nestedImage := &svgNode{name: "image", attrs: map[string]string{
				"x": "0", "y": "0", "width": "4", "height": "4",
				"href": embeddedPNG(t),
			}}
			nested := &svgNode{name: "svg", attrs: map[string]string{
				"x": "1", "y": "1", "width": "4", "height": "4",
				"viewBox": "0 0 4 4", "overflow": "hidden",
			}, children: []*svgNode{nestedImage}}
			initialPixels := maxTemporarySurfacePixels - tc.headroom
			budget := &temporarySurfaceBudget{
				usedPixels: initialPixels,
				viewportWidth: 8, viewportHeight: 6,
				viewportOriginX: 2, viewportOriginY: 3,
			}
			clipStack := make(map[string]bool)
			useStack := make(map[string]bool)
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible",
				strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}

			err := renderNode(dst, nested, parent, identity(), nil, nil, nil, useStack, clipStack, budget)
			if tc.wantErr {
				if !errors.Is(err, ErrTemporaryPixelLimit) {
					t.Fatalf("one-pixel-over nested image decode error = %v, want ErrTemporaryPixelLimit", err)
				}
				if !bytes.Equal(dst.Pix, before) {
					t.Fatal("destination pixels changed after nested image decode budget failure")
				}
				if budget.usedPixels != initialPixels {
					t.Fatalf("temporary pixel budget after rejected decode = %d, want preserved reservation %d", budget.usedPixels, initialPixels)
				}
				if budget.viewportWidth != 8 || budget.viewportHeight != 6 ||
					budget.viewportOriginX != 2 || budget.viewportOriginY != 3 {
					t.Fatalf("viewport context after rejected decode = (%g,%g @ %g,%g), want restored (8,6 @ 2,3)",
						budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
				}
				if len(clipStack) != 0 {
					t.Fatalf("clip stack after rejected decode = %#v, want empty", clipStack)
				}
				budget.usedPixels = 0
				if err := renderNode(dst, nested, parent, identity(), nil, nil, nil, useStack, clipStack, budget); err != nil {
					t.Fatalf("retry after restoring temporary pixel budget: %v", err)
				}
			} else if err != nil {
				t.Fatalf("exact-boundary nested image render: %v", err)
			}
			if budget.usedPixels != 0 && (tc.wantErr || budget.usedPixels != initialPixels) {
				t.Fatalf("temporary pixel budget after render = %d, want 0 after retry or %d for exact-boundary caller reservation",
					budget.usedPixels, initialPixels)
			}
			if !tc.wantErr && budget.usedPixels != initialPixels {
				t.Fatalf("exact-boundary render changed caller reservation: got %d, want %d", budget.usedPixels, initialPixels)
			}
			if len(clipStack) != 0 {
				t.Fatalf("clip stack after render = %#v, want empty", clipStack)
			}
			imagePixel := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
			if imagePixel.R < 200 || imagePixel.G > 60 || imagePixel.A < 240 {
				t.Errorf("nested image pixel = %#v, want opaque red", imagePixel)
			}
			if tc.wantErr && budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after retry = %d, want 0", budget.usedPixels)
			}
		})
	}
}


// L1108: budget accounting is based on allocated raster dimensions, not
// fractional SVG viewport area, and must work with non-origin destination bounds.
func TestDrawSVGImageFractionalNestedViewportBudgetWithNonOriginBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		headroom int64
		wantErr bool
	}{
		{name: "exact-raster-boundary", headroom: 52},
		{name: "one-pixel-over-raster-boundary", headroom: 51, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds := image.Rect(-3, 5, 5, 11)
			dst := image.NewRGBA(bounds)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					dst.SetRGBA(x, y, color.RGBA{G: 105, A: 255})
				}
			}
			before := append([]byte(nil), dst.Pix...)
			nestedImage := &svgNode{name: "image", attrs: map[string]string{
				"x": "0", "y": "0", "width": "4.5", "height": "3.25",
				"href": embeddedPNG(t),
			}}
			nested := &svgNode{name: "svg", attrs: map[string]string{
				"x": "-2.75", "y": "5.5", "width": "4.5", "height": "3.25",
				"viewBox": "0 0 4.5 3.25", "overflow": "hidden",
			}, children: []*svgNode{nestedImage}}
			initialPixels := maxTemporarySurfacePixels - tc.headroom
			budget := &temporarySurfaceBudget{
				usedPixels: initialPixels,
				viewportWidth: 8, viewportHeight: 6,
				viewportOriginX: -3, viewportOriginY: 5,
			}
			clipStack := make(map[string]bool)
			useStack := make(map[string]bool)
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible",
				strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}

			err := renderNode(dst, nested, parent, identity(), nil, nil, nil, useStack, clipStack, budget)
			if tc.wantErr {
				if !errors.Is(err, ErrTemporaryPixelLimit) {
					t.Fatalf("fractional nested viewport decode error = %v, want ErrTemporaryPixelLimit", err)
				}
				if !bytes.Equal(dst.Pix, before) {
					t.Fatal("destination pixels changed after fractional nested viewport budget failure")
				}
				if budget.usedPixels != initialPixels {
					t.Fatalf("temporary pixel budget after failure = %d, want preserved reservation %d", budget.usedPixels, initialPixels)
				}
				if budget.viewportWidth != 8 || budget.viewportHeight != 6 ||
					budget.viewportOriginX != -3 || budget.viewportOriginY != 5 {
					t.Fatalf("viewport context after failure = (%g,%g @ %g,%g), want restored (8,6 @ -3,5)",
						budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
				}
				budget.usedPixels = 0
				if err := renderNode(dst, nested, parent, identity(), nil, nil, nil, useStack, clipStack, budget); err != nil {
					t.Fatalf("fractional nested viewport retry: %v", err)
				}
			} else if err != nil {
				t.Fatalf("fractional nested viewport exact-boundary render: %v", err)
			}
			wantReservation := int64(0)
			if !tc.wantErr { wantReservation = initialPixels }
			if budget.usedPixels != wantReservation {
				t.Fatalf("temporary pixel budget after render = %d, want %d", budget.usedPixels, wantReservation)
			}
			if budget.viewportWidth != 8 || budget.viewportHeight != 6 ||
				budget.viewportOriginX != -3 || budget.viewportOriginY != 5 {
				t.Fatalf("viewport context after render = (%g,%g @ %g,%g), want restored (8,6 @ -3,5)",
					budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
			}
			if len(clipStack) != 0 {
				t.Fatalf("clip stack after render = %#v, want empty", clipStack)
			}
			pixel := color.NRGBAModel.Convert(dst.At(1, 6)).(color.NRGBA)
			if pixel.R < 200 || pixel.G > 60 || pixel.A < 240 {
				t.Errorf("fractional nested image pixel = %#v, want opaque red", pixel)
			}
			if tc.wantErr && budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after retry = %d, want 0", budget.usedPixels)
			}
		})
	}
}

// L1109: percentage geometry inside a fractional nested viewport resolves
// against that viewport's user-space dimensions, not the containing viewport.
func TestDrawSVGImagePercentagesUseFractionalNestedViewport(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<svg x="0.25" y="0.5" width="4.5" height="3.25"
			viewBox="0 0 4.5 3.25" preserveAspectRatio="none" overflow="hidden">
			<image x="10%" y="20%" width="50%" height="40%"
				preserveAspectRatio="none" href="` + href + `"/>
		</svg>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(fractional nested image percentages): %v", err)
	}
	for _, point := range [][2]int{{1, 1}, {2, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("image pixel %v = %#v, want opaque embedded red", point, got)
		}
	}
	for _, point := range [][2]int{{0, 1}, {3, 1}, {1, 0}, {1, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside percentage-sized image pixel %v = %#v, want transparent", point, got)
		}
	}
}

// L1110: percentage image geometry must use the nested viewBox basis before
// meet/slice alignment maps that user space into the fractional viewport.
func TestDrawSVGImagePercentagesFollowNestedViewBoxMeetSliceMapping(t *testing.T) {
	href := embeddedPNG(t)
	for _, tc := range []struct {
		name string
		mode string
		painted [][2]int
		clear [][2]int
	}{
		{
			name: "meet", mode: "xMidYMid meet",
			painted: [][2]int{{1, 1}, {2, 1}},
			clear: [][2]int{{0, 1}, {3, 1}, {1, 0}, {1, 2}},
		},
		{
			name: "slice", mode: "xMidYMid slice",
			painted: [][2]int{{1, 1}, {2, 1}, {1, 2}, {2, 2}},
			clear: [][2]int{{0, 1}, {3, 1}, {1, 0}, {1, 3}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
				<svg x="0.25" y="0.5" width="4.5" height="3.25"
					viewBox="0 0 3 3" preserveAspectRatio="` + tc.mode + `" overflow="hidden">
					<image x="10%" y="20%" width="50%" height="40%"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</svg>`)
			img, err := Render(svg, Options{Width: 8, Height: 6})
			if err != nil {
				t.Fatalf("Render(nested viewBox %s): %v", tc.mode, err)
			}
			for _, point := range tc.painted {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
					t.Errorf("painted pixel %v = %#v, want opaque red", point, got)
				}
			}
			for _, point := range tc.clear {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("outside pixel %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}

// L1111: ancestor transforms must map a fractional nested viewport and its
// percentage-sized image together, while viewport clipping stays local and
// later siblings render normally.
func TestDrawSVGImagePercentagesUnderTransformedNestedViewportKeepSiblingIsolation(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<g transform="translate(1 0) scale(1.25 0.8)">
			<svg x="0.25" y="0.5" width="4.5" height="3.25"
				viewBox="0 0 3 3" preserveAspectRatio="xMidYMid meet" overflow="hidden">
				<image x="10%" y="20%" width="50%" height="40%"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="6" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(transformed fractional nested viewport): %v", err)
	}
	for _, point := range [][2]int{{3, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("transformed image pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{0, 1}, {5, 1}, {3, 0}, {3, 2}, {3, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed nested image pixel %v = %#v, want transparent", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(6, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after nested viewport", sibling)
	}
}

// L1112: a transformed nested viewport clip intersects its ancestor clipPath
// in the ancestor's user space, without leaking either clip to later siblings.
func TestDrawSVGImageTransformedNestedViewportIntersectsAncestorClipPath(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<clipPath id="ancestorClip" clipPathUnits="userSpaceOnUse">
				<!-- Keep the asserted row y=2 fully inside; the lower edge is y=3. -->
				<rect x="1" y="1" width="2" height="2"/>
			</clipPath>
		</defs>
		<g transform="translate(1 0)" clip-path="url(#ancestorClip)">
			<svg x="0.5" y="0.5" width="4" height="3"
				viewBox="0 0 4 3" preserveAspectRatio="none" overflow="hidden">
				<image x="0%" y="0%" width="100%" height="100%"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="6" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(transformed nested viewport and ancestor clip): %v", err)
	}
	for _, point := range [][2]int{{2, 1}, {2, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("clip intersection pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {4, 1}, {2, 0}, {2, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside clip intersection pixel %v = %#v, want transparent", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(6, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after clipped nested viewport", sibling)
	}
}

// L1113: non-uniform ancestor scaling must preserve fractional clipPath
// edges when intersected with a nested SVG viewport's overflow clip.
func TestDrawSVGImageNonUniformTransformFractionalAncestorClipEdges(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<clipPath id="fractionalClip" clipPathUnits="userSpaceOnUse">
				<rect x="1.25" y="1.25" width="2.5" height="1.5"/>
			</clipPath>
		</defs>
		<g transform="translate(1 0) scale(1.5 1)" clip-path="url(#fractionalClip)">
			<svg x="0.5" y="0.5" width="4" height="3"
				viewBox="0 0 4 3" preserveAspectRatio="none" overflow="hidden">
				<image x="0" y="0" width="4" height="3"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(non-uniform transform with fractional clip): %v", err)
	}
	for _, point := range [][2]int{{3, 2}, {4, 2}, {5, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("fully included fractional clip pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{7, 2}, {4, 0}, {4, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside fractional clip pixel %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{2, 1}, {3, 1}, {4, 1}, {5, 1}, {6, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A == 0 || got.A >= 240 || got.R < 150 || got.G > 80 || got.B > 90 {
			t.Errorf("fractional clip edge pixel %v = %#v, want partially covered red", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after fractional clipping", sibling)
	}
}

// L1114: fractional translation combined with non-uniform scaling must keep
// user-space clipPath edges aligned with the nested SVG viewport.
func TestDrawSVGImageFractionalTranslationAndScalePreserveClipCoverage(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<clipPath id="fractionalTranslatedClip" clipPathUnits="userSpaceOnUse">
				<rect x="1.25" y="1.25" width="2.5" height="1.5"/>
			</clipPath>
		</defs>
		<g transform="translate(0.375 0.25) scale(1.5 1)" clip-path="url(#fractionalTranslatedClip)">
			<svg x="0.5" y="0.5" width="4" height="3"
				viewBox="0 0 4 3" preserveAspectRatio="none" overflow="hidden">
				<image x="0" y="0" width="4" height="3"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(fractional translation and scaled clip): %v", err)
	}
	for _, point := range [][2]int{{3, 2}, {4, 2}, {5, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("fully included clip pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 2}, {6, 2}, {4, 3}, {4, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("fully excluded clip pixel %v = %#v, want transparent", point, got)
		}
	}
	// The transformed clip starts at y=1.5, so row y=1 has half-pixel
	// coverage rather than being fully excluded.
	edge := color.NRGBAModel.Convert(img.At(4, 1)).(color.NRGBA)
	if edge.A == 0 || edge.A >= 240 {
		t.Errorf("fractional top-edge clip pixel [4 1] = %#v, want partial coverage", edge)
	}
	sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after fractional transform", sibling)
	}
}

// L1115: fractional clip edges should preserve partial pixel coverage after
// the clip is transformed by a fractional translation and non-uniform scale.
func TestDrawSVGImageFractionalTransformedClipEdgesRetainPartialCoverage(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<clipPath id="partialCoverageClip" clipPathUnits="userSpaceOnUse">
				<rect x="1.25" y="1.25" width="2.5" height="1.5"/>
			</clipPath>
		</defs>
		<g transform="translate(0.375 0.25) scale(1.5 1)" clip-path="url(#partialCoverageClip)">
			<svg x="0.5" y="0.5" width="4" height="3"
				viewBox="0 0 4 3" preserveAspectRatio="none" overflow="hidden">
				<image x="0" y="0" width="4" height="3"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(partial transformed clip coverage): %v", err)
	}
	for _, point := range [][2]int{{2, 1}, {2, 2}, {3, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A == 0 || got.A == 255 {
			t.Errorf("fractional clip-edge pixel %v = %#v, want partial alpha coverage", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {6, 2}, {3, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed clip pixel %v = %#v, want transparent", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after partial clip coverage", sibling)
	}
}

// L1116: intersecting an ancestor clipPath with a nested SVG viewport clip
// must retain coverage at the effective fractional boundary.
func TestDrawSVGImageFractionalClipIntersectionWithNestedViewport(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<clipPath id="intersectionClip" clipPathUnits="userSpaceOnUse">
				<rect x="1.25" y="1.25" width="2.75" height="1.5"/>
			</clipPath>
		</defs>
		<g transform="translate(0.375 0.25) scale(1.5 1)" clip-path="url(#intersectionClip)">
			<svg x="1.5" y="1.25" width="2.5" height="1.5"
				viewBox="0 0 4 3" preserveAspectRatio="none" overflow="hidden">
				<image x="-1" y="-1" width="6" height="5"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(fractional clip intersection with nested viewport): %v", err)
	}
	for _, point := range [][2]int{{3, 2}, {4, 2}, {5, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
			t.Errorf("clip intersection interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{2, 2}, {6, 2}, {4, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A == 0 || got.A == 255 {
			t.Errorf("effective fractional intersection edge pixel %v = %#v, want partial alpha coverage", point, got)
		}
	}
	for _, point := range [][2]int{{1, 2}, {7, 2}, {4, 0}, {4, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside clip intersection pixel %v = %#v, want transparent", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after nested clip intersection", sibling)
	}
}


// L1117: nested image viewBox meet/slice mapping must remain inside the
// transformed ancestor clip while preserving the expected letterbox/crop.
func TestDrawSVGImageNestedViewBoxMeetSliceRespectAncestorClip(t *testing.T) {
	href := embeddedPNG(t)
	for _, tc := range []struct {
		name          string
		preserve      string
		leftShouldRed bool
	}{
		{name: "meet", preserve: "xMidYMid meet", leftShouldRed: false},
		{name: "slice", preserve: "xMidYMid slice", leftShouldRed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
				<defs>
					<clipPath id="viewportClip" clipPathUnits="userSpaceOnUse">
						<rect x="1" y="1" width="4" height="2"/>
					</clipPath>
				</defs>
				<g transform="translate(0.5 0.25) scale(1.25 1)" clip-path="url(#viewportClip)">
					<svg x="1" y="1" width="4" height="2" viewBox="0 0 4 3"
						preserveAspectRatio="` + tc.preserve + `" overflow="hidden">
						<image x="0" y="0" width="4" height="3"
							preserveAspectRatio="none" href="` + href + `"/>
					</svg>
				</g>
				<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
			</svg>`)
			img, err := Render(svg, Options{Width: 10, Height: 6})
			if err != nil {
				t.Fatalf("Render(nested image %s): %v", tc.preserve, err)
			}

			left := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if tc.leftShouldRed {
				if left.R < 200 || left.G > 60 || left.B > 70 || left.A < 240 {
					t.Errorf("left viewport sample = %#v, want opaque red for slice", left)
				}
			} else if left.A != 0 {
				t.Errorf("left viewport sample = %#v, want meet letterbox transparency", left)
			}

			center := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			if center.R < 200 || center.G > 60 || center.B > 70 || center.A < 240 {
				t.Errorf("center viewport sample = %#v, want opaque red for %s", center, tc.preserve)
			}

			outside := color.NRGBAModel.Convert(img.At(7, 2)).(color.NRGBA)
			if outside.A != 0 {
				t.Errorf("outside ancestor clip = %#v, want transparent", outside)
			}

			sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
				t.Errorf("sibling pixel = %#v, want opaque green", sibling)
			}
		})
	}
}


// L1118: a non-zero nested viewBox origin with preserveAspectRatio=none must
// map image geometry without moving the ancestor/viewport clip intersection.
func TestDrawSVGImageNonZeroViewBoxOriginNonePreservesAncestorClip(t *testing.T) {
	href := embeddedPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="7" viewBox="0 0 10 7">
		<defs>
			<clipPath id="originClip" clipPathUnits="userSpaceOnUse">
				<rect x="1.5" y="1.25" width="3" height="1.5"/>
			</clipPath>
		</defs>
		<g transform="translate(0.5 0.25) scale(1.25 1.5)" clip-path="url(#originClip)">
			<svg x="1" y="1" width="4" height="2"
				viewBox="10 20 2 4" preserveAspectRatio="none" overflow="hidden">
				<image x="10" y="20" width="2" height="4"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 7})
	if err != nil {
		t.Fatalf("Render(non-zero nested viewBox origin with none): %v", err)
	}

	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
		t.Errorf("nested viewBox interior pixel = %#v, want opaque red", inside)
	}
	// Pixel [2,3] intersects the transformed ancestor clip's fractional
	// left edge (device x=2.375), so it must retain partial red coverage.
	edge := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	if edge.R < 200 || edge.G > 60 || edge.B > 70 || edge.A == 0 || edge.A >= 255 {
		t.Errorf("fractional ancestor clip edge pixel [2 3] = %#v, want partially covered red", edge)
	}
	for _, point := range [][2]int{{1, 3}, {7, 3}, {4, 1}, {4, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside effective origin/viewport clip pixel %v = %#v, want transparent", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
		t.Errorf("sibling pixel = %#v, want opaque green after non-zero viewBox origin clip", sibling)
	}
}


// L1119: meet/slice alignment with a non-zero viewBox origin must not leak
// alignment offsets into the ancestor clip coordinate space.
func TestDrawSVGImageNonZeroViewBoxOriginMeetSliceRespectAncestorClip(t *testing.T) {
	href := embeddedPNG(t)
	for _, tc := range []struct {
		name          string
		preserve      string
		sampleX       int
		letterboxX    int
		hasLetterbox  bool
	}{
		{name: "meet", preserve: "xMidYMid meet", sampleX: 4, letterboxX: 5, hasLetterbox: true},
		{name: "slice", preserve: "xMidYMid slice", sampleX: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="7" viewBox="0 0 10 7">
				<defs>
					<clipPath id="alignedOriginClip" clipPathUnits="userSpaceOnUse">
						<rect x="1.5" y="1.25" width="3" height="1.5"/>
					</clipPath>
				</defs>
				<g transform="translate(0.5 0.25) scale(1.25 1.5)" clip-path="url(#alignedOriginClip)">
					<svg x="1" y="1" width="4" height="2"
						viewBox="10 20 2 4" preserveAspectRatio="` + tc.preserve + `" overflow="hidden">
						<image x="10" y="20" width="2" height="4"
							preserveAspectRatio="none" href="` + href + `"/>
					</svg>
				</g>
				<rect x="8" y="1" width="1" height="1" fill="#00cc00"/>
			</svg>`)
			img, err := Render(svg, Options{Width: 10, Height: 7})
			if err != nil {
				t.Fatalf("Render(non-zero viewBox origin %s): %v", tc.preserve, err)
			}

			inside := color.NRGBAModel.Convert(img.At(tc.sampleX, 3)).(color.NRGBA)
			if inside.R < 200 || inside.G > 60 || inside.B > 70 || inside.A < 240 {
				t.Errorf("%s aligned content pixel (%d,3) = %#v, want opaque red", tc.preserve, tc.sampleX, inside)
			}

			if tc.hasLetterbox {
				letterbox := color.NRGBAModel.Convert(img.At(tc.letterboxX, 3)).(color.NRGBA)
				if letterbox.A != 0 {
					t.Errorf("%s letterbox pixel (%d,3) = %#v, want transparent", tc.preserve, tc.letterboxX, letterbox)
				}
			}

			for _, point := range [][2]int{{1, 3}, {7, 3}, {4, 1}, {4, 5}} {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("%s outside effective clip pixel %v = %#v, want transparent", tc.preserve, point, got)
				}
			}

			sibling := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
				t.Errorf("sibling pixel = %#v, want opaque green after %s alignment clip", sibling, tc.preserve)
			}
		})
	}
}


// L1120: fractional viewport placement and viewBox origins must preserve
// antialiased clip intersections for both meet and slice mappings.
func TestDrawSVGImageFractionalNonZeroViewBoxMeetSliceClipEdges(t *testing.T) {
	href := embeddedPNG(t)
	for _, preserve := range []string{"xMidYMid meet", "xMidYMid slice"} {
		t.Run(preserve, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<clipPath id="fractionalOriginClip" clipPathUnits="userSpaceOnUse">
						<rect x="1.375" y="1.125" width="4.25" height="2.625"/>
					</clipPath>
				</defs>
				<g transform="translate(0.375 0.25) scale(1.2 1.1)" clip-path="url(#fractionalOriginClip)">
					<svg x="1.25" y="1.125" width="4.5" height="2.5"
						viewBox="10.25 20.5 2.25 4.5" preserveAspectRatio="` + preserve + `" overflow="hidden">
						<image x="10.25" y="20.5" width="2.25" height="4.5"
							preserveAspectRatio="none" href="` + href + `"/>
					</svg>
				</g>
				<rect x="9" y="1" width="1" height="1" fill="#00cc00"/>
			</svg>`)
			img, err := Render(svg, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(fractional non-zero viewBox %s): %v", preserve, err)
			}

			partial, opaqueRed, transparent := false, false, false
			for y := 0; y < 8; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if got.A > 0 && got.A < 255 {
						partial = true
					}
					if got.R > 200 && got.G < 60 && got.B < 70 && got.A >= 240 {
						opaqueRed = true
					}
					if got.A == 0 {
						transparent = true
					}
				}
			}
			if !partial {
				t.Errorf("%s mapping produced no partially covered clip-edge pixels", preserve)
			}
			if !opaqueRed {
				t.Errorf("%s mapping produced no opaque red image interior", preserve)
			}
			if !transparent {
				t.Errorf("%s mapping produced no transparent pixels outside effective clip", preserve)
			}

			sibling := color.NRGBAModel.Convert(img.At(9, 1)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
				t.Errorf("sibling pixel = %#v, want opaque green after fractional %s clip", sibling, preserve)
			}
		})
	}
}


// L1121: alignment keywords must retain their own meet/slice offsets while
// the effective nested viewport remains intersected with the ancestor clip.
func TestDrawSVGImageFractionalViewBoxAlignmentMeetSliceClip(t *testing.T) {
	href := embeddedPNG(t)
	for _, tc := range []struct {
		name     string
		align    string
		mode     string
	}{
		{name: "min-meet", align: "xMinYMin", mode: "meet"},
		{name: "mid-meet", align: "xMidYMid", mode: "meet"},
		{name: "max-meet", align: "xMaxYMax", mode: "meet"},
		{name: "min-slice", align: "xMinYMin", mode: "slice"},
		{name: "mid-slice", align: "xMidYMid", mode: "slice"},
		{name: "max-slice", align: "xMaxYMax", mode: "slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<clipPath id="alignmentClip" clipPathUnits="userSpaceOnUse">
						<rect x="1.25" y="1.125" width="5.5" height="3.25"/>
					</clipPath>
				</defs>
				<g transform="translate(0.25 0.375) scale(1.1 1.15)" clip-path="url(#alignmentClip)">
					<svg x="1.125" y="1.25" width="5" height="2.75"
						viewBox="10.25 20.5 2.5 5" preserveAspectRatio="` + tc.align + ` ` + tc.mode + `" overflow="hidden">
						<image x="10.25" y="20.5" width="2.5" height="5"
							preserveAspectRatio="none" href="` + href + `"/>
					</svg>
				</g>
				<rect x="9" y="1" width="1" height="1" fill="#00cc00"/>
			</svg>`)
			img, err := Render(svg, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(%s %s fractional alignment): %v", tc.align, tc.mode, err)
			}

			partial, opaqueRed, transparent := false, false, false
			for y := 0; y < 8; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if got.A > 0 && got.A < 255 {
						partial = true
					}
					if got.R > 200 && got.G < 60 && got.B < 70 && got.A >= 240 {
						opaqueRed = true
					}
					if got.A == 0 {
						transparent = true
					}
				}
			}
			// In meet mode, xMid/xMax alignment letterboxes the image
			// horizontally. The transformed image content is inset from the
			// viewport's fractional left/right edges, so those viewport clip
			// edges do not intersect painted pixels. xMin meet and all slice
			// alignments do intersect a fractional viewport edge.
			requiresPartialEdge := tc.mode == "slice" || tc.align == "xMinYMin"
			if requiresPartialEdge && !partial {
				t.Errorf("%s %s produced no fractional effective clip edge", tc.align, tc.mode)
			}
			if !opaqueRed {
				t.Errorf("%s %s produced no opaque embedded-image interior", tc.align, tc.mode)
			}
			if !transparent {
				t.Errorf("%s %s produced no transparent area outside effective clipping", tc.align, tc.mode)
			}

			sibling := color.NRGBAModel.Convert(img.At(9, 1)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 80 || sibling.B > 80 || sibling.A < 240 {
				t.Errorf("sibling pixel = %#v, want opaque green after %s %s clipping", sibling, tc.align, tc.mode)
			}
		})
	}
}


func embeddedAlignmentPatternPNG(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(24 + x*28),
				G: uint8(20 + y*27),
				B: uint8(30 + ((x*3+y*5)%8)*25),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}


// L1122: colored raster bands make meet/slice alignment offsets observable
// instead of merely checking that clipping remains bounded.
func TestDrawSVGImageColoredBandsExposeViewBoxAlignmentOffsets(t *testing.T) {
	href := embeddedAlignmentPatternPNG(t)
	for _, mode := range []string{"meet", "slice"} {
		t.Run(mode, func(t *testing.T) {
			signatures := make(map[string]string)
			for _, align := range []string{"xMinYMin", "xMidYMid", "xMaxYMax"} {
				t.Run(align, func(t *testing.T) {
					svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
						<svg x="1" y="1" width="6" height="3"
							viewBox="10.25 20.5 2.5 5" preserveAspectRatio="` + align + ` ` + mode + `" overflow="hidden">
							<image x="10.25" y="20.5" width="2.5" height="5"
								preserveAspectRatio="none" href="` + href + `"/>
						</svg>
						<rect x="9" y="1" width="1" height="1" fill="#00cc00"/>
					</svg>`)
					img, err := Render(svg, Options{Width: 12, Height: 8})
					if err != nil {
						t.Fatalf("Render(colored bands %s %s): %v", align, mode, err)
					}

					seen := make(map[[3]uint8]bool)
					var signature strings.Builder
					for y := 1; y < 4; y++ {
						for x := 1; x < 7; x++ {
							got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
							if got.A < 240 || got.G > 220 && got.R < 80 {
								continue
							}
							key := [3]uint8{got.R, got.G, got.B}
							seen[key] = true
							signature.WriteByte(got.R)
							signature.WriteByte(got.G)
							signature.WriteByte(got.B)
						}
					}
					if len(seen) < 2 {
						t.Errorf("%s %s exposed only %d distinct opaque image colors, want multiple raster bands", align, mode, len(seen))
					}
					signatures[align] = signature.String()
				})
			}
			if signatures["xMinYMin"] == signatures["xMidYMid"] ||
				signatures["xMidYMid"] == signatures["xMaxYMax"] ||
				signatures["xMinYMin"] == signatures["xMaxYMax"] {
				t.Errorf("%s alignment signatures are not all distinct: min=%d bytes mid=%d bytes max=%d bytes",
					mode, len(signatures["xMinYMin"]), len(signatures["xMidYMid"]), len(signatures["xMaxYMax"]))
			}
		})
	}
}


// L1123: broad vertical bands provide stable, interpretable source colors.
// Samples are taken well inside the nested viewport, away from antialiased edges.
func embeddedVerticalBandsPNG(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 24, 8))
	bands := []color.NRGBA{
		{R: 230, G: 35, B: 35, A: 255},
		{R: 35, G: 210, B: 55, A: 255},
		{R: 35, G: 65, B: 225, A: 255},
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 24; x++ {
			img.SetNRGBA(x, y, bands[x/8])
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestDrawSVGImageVerticalBandsIdentifyMeetSliceAlignment(t *testing.T) {
	href := embeddedVerticalBandsPNG(t)
	for _, mode := range []string{"meet", "slice"} {
		t.Run(mode, func(t *testing.T) {
			viewportWidth, viewportHeight := 6, 4
			sampleX := []int{3, 4}
			expected := map[string][]int{
				"xMin": {1, 2}, // green, blue
				"xMid": {1, 1}, // green, green
				"xMax": {0, 1}, // red, green
			}
			if mode == "slice" {
				// A portrait viewport forces horizontal source cropping in slice mode.
				viewportWidth, viewportHeight = 4, 6
				sampleX = []int{2, 3, 4}
				expected = map[string][]int{
					"xMin": {0, 1, 1}, // red, green, green
					"xMid": {1, 1, 2}, // green, green, blue
					"xMax": {1, 2, 2}, // green, blue, blue
				}
			}
			samples := make(map[string][]int)
			alignments := []string{
				"xMinYMin", "xMinYMid", "xMinYMax",
				"xMidYMin", "xMidYMid", "xMidYMax",
				"xMaxYMin", "xMaxYMid", "xMaxYMax",
			}
			for _, align := range alignments {
				t.Run(align, func(t *testing.T) {
					svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
						<svg x="1" y="1" width="` + fmt.Sprintf("%d", viewportWidth) + `" height="` + fmt.Sprintf("%d", viewportHeight) + `"
							viewBox="10 20 4 4" preserveAspectRatio="` + align + ` ` + mode + `" overflow="hidden">
							<image x="10" y="20" width="4" height="4"
								preserveAspectRatio="none" href="` + href + `"/>
						</svg>
					</svg>`)
					img, err := Render(svg, Options{Width: 10, Height: 8})
					if err != nil {
						t.Fatalf("Render(vertical bands %s %s): %v", align, mode, err)
					}
					row := make([]int, 0, len(sampleX))
					for _, x := range sampleX {
						got := color.NRGBAModel.Convert(img.At(x, 4)).(color.NRGBA)
						band := classifyAlignmentBand(got)
						if band < 0 {
							t.Errorf("sample at (%d,4) = %#v classified as %d; want solid RGB band", x, got, band)
						}
						row = append(row, band)
					}
					samples[align] = row
					xComponent := align[:4]
					if want := expected[xComponent]; !equalBandSequence(row, want) {
						t.Errorf("%s %s band sequence = %v, want %v", mode, align, row, want)
					}
				})
			}
		})
	}
}

func classifyAlignmentBand(c color.NRGBA) int {
	if c.A < 240 {
		return -1
	}
	if c.R > 170 && c.G < 100 && c.B < 100 {
		return 0 // red
	}
	if c.G > 150 && c.R < 100 && c.B < 120 {
		return 1 // green
	}
	if c.B > 150 && c.R < 100 && c.G < 120 {
		return 2 // blue
	}
	return -2 // opaque but not a recognized solid band
}

func embeddedHorizontalBandsPNG(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 24))
	bands := []color.NRGBA{
		{R: 230, G: 35, B: 35, A: 255},
		{R: 35, G: 210, B: 55, A: 255},
		{R: 35, G: 65, B: 225, A: 255},
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, bands[y/8])
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// L1124: classify raster bands with tolerant RGB thresholds and isolate
// vertical alignment from horizontal alignment using xMid* keywords.

func equalBandSequence(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment(t *testing.T) {
	href := embeddedHorizontalBandsPNG(t)
	for _, mode := range []string{"meet", "slice"} {
		t.Run(mode, func(t *testing.T) {
			viewportWidth, viewportHeight := 4, 6
			// The meet content occupies global y=[1,5). Sample rows 3
			// and 4 to stay inside the image while distinguishing the
			// top, middle, and bottom vertical alignments.
			sampleY := []int{3, 4}
			expected := map[string][]int{
				"YMin": {2, 2}, // blue, blue
				"YMid": {1, 2}, // green, blue
				"YMax": {0, 1}, // red, green
			}
			if mode == "slice" {
				viewportWidth, viewportHeight = 6, 4
				sampleY = []int{3, 4}
				expected = map[string][]int{
					"YMin": {1, 1}, // green, green
					"YMid": {1, 2}, // green, blue
					"YMax": {2, 2}, // blue, blue
				}
			}
			gotBands := make(map[string][]int)
			for _, align := range []string{"xMinYMin", "xMinYMid", "xMinYMax", "xMidYMin", "xMidYMid", "xMidYMax", "xMaxYMin", "xMaxYMid", "xMaxYMax"} {
				t.Run(align, func(t *testing.T) {
					svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
						<svg x="1" y="1" width="` + fmt.Sprintf("%d", viewportWidth) + `" height="` + fmt.Sprintf("%d", viewportHeight) + `"
							viewBox="10 20 4 4" preserveAspectRatio="` + align + ` ` + mode + `" overflow="hidden">
							<image x="10" y="20" width="4" height="4"
								preserveAspectRatio="none" href="` + href + `"/>
						</svg>
					</svg>`)
					img, err := Render(svg, Options{Width: 10, Height: 8})
					if err != nil {
						t.Fatalf("Render(horizontal bands %s %s): %v", align, mode, err)
					}
					bands := make([]int, 0, len(sampleY))
					for _, y := range sampleY {
						got := color.NRGBAModel.Convert(img.At(3, y)).(color.NRGBA)
						band := classifyAlignmentBand(got)
						if band < 0 {
							t.Errorf("sample at (3,%d) = %#v classified as %d; want solid RGB band", y, got, band)
						}
						bands = append(bands, band)
					}
					gotBands[align] = bands
					if want := expected[align[4:]]; !equalBandSequence(bands, want) {
						t.Errorf("%s %s band sequence = %v, want %v", mode, align, bands, want)
					}
				})
			}

			if equalBandSequence(gotBands["xMidYMin"], gotBands["xMidYMid"]) ||
				equalBandSequence(gotBands["xMidYMid"], gotBands["xMidYMax"]) ||
				equalBandSequence(gotBands["xMidYMin"], gotBands["xMidYMax"]) {
				t.Errorf("%s vertical alignment band sequences are not distinct: min=%v mid=%v max=%v",
					mode, gotBands["xMidYMin"], gotBands["xMidYMid"], gotBands["xMidYMax"])
			}
		})
	}
}


// L1127: a two-dimensional raster grid identifies the combined source cell,
// while separate viewport geometries isolate horizontal and vertical alignment.
func embeddedAlignmentGridPNG(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	palette := []color.NRGBA{
		{R: 230, G: 35, B: 35, A: 255},
		{R: 35, G: 210, B: 55, A: 255},
		{R: 35, G: 65, B: 225, A: 255},
		{R: 225, G: 210, B: 35, A: 255},
		{R: 220, G: 40, B: 210, A: 255},
		{R: 35, G: 205, B: 215, A: 255},
		{R: 230, G: 120, B: 30, A: 255},
		{R: 115, G: 55, B: 210, A: 255},
		{R: 120, G: 125, B: 130, A: 255},
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			cell := (y/8)*3 + x/8
			img.SetNRGBA(x, y, palette[cell])
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func classifyAlignmentGridCell(c color.NRGBA) int {
	if c.A < 240 {
		return -1
	}
	palette := [...]color.NRGBA{
		{R: 230, G: 35, B: 35, A: 255},
		{R: 35, G: 210, B: 55, A: 255},
		{R: 35, G: 65, B: 225, A: 255},
		{R: 225, G: 210, B: 35, A: 255},
		{R: 220, G: 40, B: 210, A: 255},
		{R: 35, G: 205, B: 215, A: 255},
		{R: 230, G: 120, B: 30, A: 255},
		{R: 115, G: 55, B: 210, A: 255},
		{R: 120, G: 125, B: 130, A: 255},
	}
	for i, want := range palette {
		if alignmentGridAbsChannel(int(c.R)-int(want.R)) <= 24 &&
			alignmentGridAbsChannel(int(c.G)-int(want.G)) <= 24 &&
			alignmentGridAbsChannel(int(c.B)-int(want.B)) <= 24 {
			return i
		}
	}
	return -2
}

func alignmentGridAbsChannel(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestDrawSVGImageAlignmentGridPreservesIndependentAxes(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	alignments := []string{
		"xMinYMin", "xMinYMid", "xMinYMax",
		"xMidYMin", "xMidYMid", "xMidYMax",
		"xMaxYMin", "xMaxYMid", "xMaxYMax",
	}
	for _, axis := range []string{"x", "y"} {
		t.Run(axis, func(t *testing.T) {
			for _, mode := range []string{"meet", "slice"} {
				t.Run(mode, func(t *testing.T) {
					viewportWidth, viewportHeight := 6, 4
					sampleX, sampleY := []int{3, 4}, []int{4}
					expected := map[string][]int{
						"xMin": {1, 2},
						"xMid": {1, 1},
						"xMax": {0, 1},
					}
					if mode == "slice" {
						viewportWidth, viewportHeight = 4, 6
						sampleX = []int{2, 3, 4}
						expected = map[string][]int{
							"xMin": {0, 1, 1},
							"xMid": {1, 1, 2},
							"xMax": {1, 2, 2},
						}
					}
					if axis == "y" {
						viewportWidth, viewportHeight = viewportHeight, viewportWidth
						sampleX = []int{3}
						sampleY = []int{4, 5}
						expected = map[string][]int{
							"YMin": {2},
							"YMid": {1, 2},
							"YMax": {0, 1},
						}
						if mode == "slice" {
							expected = map[string][]int{
								"YMin": {1, 1},
								"YMid": {1, 2},
								"YMax": {2, 2},
							}
						}
					}
					var invariantAxis []int
					for _, align := range alignments {
						t.Run(align, func(t *testing.T) {
							svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
								<svg x="1" y="1" width="` + fmt.Sprintf("%d", viewportWidth) + `" height="` + fmt.Sprintf("%d", viewportHeight) + `"
									viewBox="10 20 4 4" preserveAspectRatio="` + align + " " + mode + `" overflow="hidden">
									<image x="10" y="20" width="4" height="4"
										preserveAspectRatio="none" href="` + href + `"/>
								</svg>
							</svg>`)
							img, err := Render(svg, Options{Width: 10, Height: 8})
							if err != nil {
								t.Fatalf("Render(alignment grid %s %s %s): %v", axis, align, mode, err)
							}
							active, invariant := make([]int, 0), make([]int, 0)
							currentSampleY := sampleY
							if axis == "y" {
								switch align[4:] {
								case "YMin":
									// Only row 4 is fully inside the YMin-aligned
									// content viewport, which ends at device y=5.
									currentSampleY = []int{4}
								case "YMax":
									// Sample the two distinct visible source rows.
									currentSampleY = []int{3, 4}
								}
							}
							if axis == "x" {
								for _, x := range sampleX {
									cell := classifyAlignmentGridCell(color.NRGBAModel.Convert(img.At(x, sampleY[0])).(color.NRGBA))
									if cell < 0 {
										t.Fatalf("sample at (%d,%d) classified as %d; want a solid grid cell", x, sampleY[0], cell)
									}
									active = append(active, cell%3)
									invariant = append(invariant, cell/3)
								}
								if want := expected[align[:4]]; !equalBandSequence(active, want) {
									t.Errorf("%s %s horizontal grid columns = %v, want %v", mode, align, active, want)
								}
							} else {
								for _, y := range currentSampleY {
									cell := classifyAlignmentGridCell(color.NRGBAModel.Convert(img.At(sampleX[0], y)).(color.NRGBA))
									if cell < 0 {
										t.Fatalf("sample at (%d,%d) classified as %d; want a solid grid cell", sampleX[0], y, cell)
									}
									active = append(active, cell/3)
									invariant = append(invariant, cell%3)
								}
								if want := expected[align[4:]]; !equalBandSequence(active, want) {
									t.Errorf("%s %s vertical grid rows = %v, want %v", mode, align, active, want)
								}
							}
							if invariantAxis == nil {
								invariantAxis = append([]int(nil), invariant...)
							} else if !equalBandSequence(invariant, invariantAxis) {
								t.Errorf("%s %s changed the orthogonal grid coordinate: got %v, want %v", mode, align, invariant, invariantAxis)
							}
						})
					}
				})
			}
		})
	}
}


// L1128: a transformed ancestor clip intersects a nested SVG image viewport.
// The grid colors identify the visible source cells, while a sibling outside
// the clipped group proves that clip state does not leak to later elements.
func TestDrawSVGImageAlignmentGridUnderTransformedAncestorClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<clipPath id="grid-ancestor-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="2" height="4"/>
			</clipPath>
		</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#grid-ancestor-clip)">
			<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
				<image x="0" y="0" width="6" height="6"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(two-dimensional grid under transformed ancestor clip): %v", err)
	}

	for _, sample := range []struct {
		point [2]int
		want  int
	}{
		{point: [2]int{5, 2}, want: 1}, // top-middle: green
		{point: [2]int{5, 4}, want: 4}, // middle-middle: magenta
		{point: [2]int{5, 5}, want: 7}, // bottom-middle: purple
		{point: [2]int{6, 3}, want: 4}, // middle-middle, adjacent device pixel
	} {
		got := color.NRGBAModel.Convert(img.At(sample.point[0], sample.point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != sample.want {
			t.Errorf("visible clipped grid sample %v = %#v (cell %d), want cell %d", sample.point, got, cell, sample.want)
		}
	}

	for _, point := range [][2]int{{3, 3}, {7, 3}, {5, 1}, {5, 7}, {8, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed clip intersection %v = %#v, want transparent", point, got)
		}
	}

	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("following sibling at %v = %#v, want opaque red unaffected by ancestor clip", point, got)
		}
	}
}


// L1129: objectBoundingBox clipping on a transformed ancestor must match the
// equivalent userSpaceOnUse rectangle, including fractional clip geometry.
func TestDrawSVGImageAlignmentGridObjectBoundingBoxClipMatchesUserSpace(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	suffix := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#grid-clip)">
			<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
				<image x="0" y="0" width="6" height="6"
					preserveAspectRatio="none" href="` + href + `"/>
			</svg>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	objectBoundingBoxSVG := []byte(prefix + `
			<clipPath id="grid-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.3333333333333333" y="0.1666666666666667"
					width="0.3333333333333333" height="0.6666666666666666"/>
			</clipPath>` + suffix)
	userSpaceSVG := []byte(prefix + `
			<clipPath id="grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="2" height="4"/>
			</clipPath>` + suffix)

	objectRendered, err := Render(objectBoundingBoxSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(grid with objectBoundingBox ancestor clip): %v", err)
	}
	userSpaceRendered, err := Render(userSpaceSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(grid with equivalent userSpaceOnUse ancestor clip): %v", err)
	}
	if !bytes.Equal(objectRendered.Pix, userSpaceRendered.Pix) {
		t.Fatal("objectBoundingBox ancestor clip differs from equivalent fractional parent-space clip")
	}

	for _, sample := range []struct {
		point [2]int
		want  int
	}{
		{point: [2]int{5, 2}, want: 1},
		{point: [2]int{5, 4}, want: 4},
		{point: [2]int{5, 5}, want: 7},
	} {
		got := color.NRGBAModel.Convert(objectRendered.At(sample.point[0], sample.point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != sample.want {
			t.Errorf("objectBoundingBox visible grid sample %v = %#v (cell %d), want cell %d", sample.point, got, cell, sample.want)
		}
	}
	for _, point := range [][2]int{{3, 3}, {7, 3}, {5, 1}, {5, 7}, {8, 4}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("objectBoundingBox clip exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1130: objectBoundingBox conversion remains equivalent to user-space
// clipping when both outer and inner ancestors contribute transforms.
func TestDrawSVGImageAlignmentGridObjectBoundingBoxClipWithNestedTransforms(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)">
			<g transform="translate(0.5 0.25) scale(0.75 1.25)" clip-path="url(#nested-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	objectSVG := []byte(start + `
			<clipPath id="nested-grid-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.25" width="0.5" height="0.5"/>
			</clipPath>` + body)
	userSpaceSVG := []byte(start + `
			<clipPath id="nested-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1.5" y="1.5" width="3" height="3"/>
			</clipPath>` + body)

	objectRendered, err := Render(objectSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested transformed grid with objectBoundingBox clip): %v", err)
	}
	userSpaceRendered, err := Render(userSpaceSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested transformed grid with userSpaceOnUse clip): %v", err)
	}
	if !bytes.Equal(objectRendered.Pix, userSpaceRendered.Pix) {
		t.Fatal("nested objectBoundingBox clip differs from equivalent userSpaceOnUse clip")
	}

	for _, point := range [][2]int{{4, 4}, {5, 4}, {4, 5}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != 4 {
			t.Errorf("nested transformed central grid sample %v = %#v (cell %d), want center cell 4", point, got, cell)
		}
	}
	for _, point := range [][2]int{{2, 5}, {7, 5}, {5, 2}, {5, 7}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested transformed clip exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(objectRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested transformed following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1131: the intersection of nested ancestor clips must equal one clip
// describing the same region, even when the inner clip uses objectBoundingBox.
func TestDrawSVGImageAlignmentGridNestedClipIntersectionMatchesSingleClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-grid-clip)">
			<g clip-path="url(#inner-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	nestedSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="5" height="5"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.3333333333333333" y="0.3333333333333333"
					width="0.5" height="0.5"/>
			</clipPath>` + body)
	singleSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="3" height="3"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="6"/>
			</clipPath>` + body)
	// The single-clip reference uses the exact intersection in the outer
	// user-space coordinate system; the inner clip is deliberately full-size.
	nestedRendered, err := Render(nestedSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested userSpaceOnUse/objectBoundingBox clip intersection): %v", err)
	}
	singleRendered, err := Render(singleSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(single equivalent clip): %v", err)
	}
	if !bytes.Equal(nestedRendered.Pix, singleRendered.Pix) {
		t.Fatal("nested ancestor clip intersection differs from equivalent single clip")
	}

	for _, point := range [][2]int{{4, 3}, {6, 3}, {4, 4}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != 4 {
			t.Errorf("nested clip intersection sample %v = %#v (cell %d), want center cell 4", point, got, cell)
		}
	}
	for _, point := range [][2]int{{3, 3}, {8, 1}, {5, 1}, {5, 6}, {5, 7}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested clip intersection exterior %v = %#v, want transparent", point, got)
		}
	}
	// The transformed objectBoundingBox clip ends at x=8.5, so pixel
	// (8,4) straddles the clip edge and must retain partial antialias coverage.
	boundary := color.NRGBAModel.Convert(nestedRendered.At(8, 4)).(color.NRGBA)
	if boundary.A == 0 || boundary.A == 255 {
		t.Errorf("nested clip intersection boundary = %#v, want partial alpha coverage", boundary)
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested clip following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1132 reverses the clip coordinate-system order used by L1131.
func TestDrawSVGImageAlignmentGridNestedObjectBoundingBoxOuterClipIntersectionMatchesSingleClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-grid-clip)">
			<g clip-path="url(#inner-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	nestedSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.3333333333333333" y="0.3333333333333333"
					width="0.5" height="0.5"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="4" height="4"/>
			</clipPath>` + body)
	singleSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="3" height="3"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="6"/>
			</clipPath>` + body)

	nestedRendered, err := Render(nestedSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested objectBoundingBox/userSpaceOnUse clip intersection): %v", err)
	}
	singleRendered, err := Render(singleSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(single equivalent clip): %v", err)
	}
	if !bytes.Equal(nestedRendered.Pix, singleRendered.Pix) {
		var differences []string
		for y := 0; y < 10 && len(differences) < 16; y++ {
			for x := 0; x < 12 && len(differences) < 16; x++ {
				nested := color.NRGBAModel.Convert(nestedRendered.At(x, y)).(color.NRGBA)
				single := color.NRGBAModel.Convert(singleRendered.At(x, y)).(color.NRGBA)
				if nested != single {
					differences = append(differences, fmt.Sprintf("(%d,%d): nested=%#v single=%#v", x, y, nested, single))
				}
			}
		}
		t.Fatalf("reversed nested ancestor clip intersection differs from equivalent single clip; first differing pixels: %s", strings.Join(differences, "; "))
	}

	for _, point := range [][2]int{{4, 3}, {6, 3}, {4, 4}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != 4 {
			t.Errorf("reversed nested clip intersection sample %v = %#v (cell %d), want center cell 4", point, got, cell)
		}
	}
	for _, point := range [][2]int{{3, 3}, {8, 4}, {5, 1}, {5, 6}, {5, 7}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("reversed nested clip intersection exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("reversed nested clip following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1133 combines non-rectangular nested clip geometry across both clip units.
func TestDrawSVGImageAlignmentGridNestedEllipseClipIntersectionMatchesSingleClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-grid-clip)">
			<g clip-path="url(#inner-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	nestedSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3" cy="3" rx="2.5" ry="2.5"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="objectBoundingBox">
				<ellipse cx="0.5" cy="0.5" rx="0.3333333333333333" ry="0.3333333333333333"/>
			</clipPath>` + body)
	singleSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3" cy="3" rx="2" ry="2"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="6"/>
			</clipPath>` + body)

	nestedRendered, err := Render(nestedSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested ellipse userSpaceOnUse/objectBoundingBox clips): %v", err)
	}
	singleRendered, err := Render(singleSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(single equivalent ellipse clip): %v", err)
	}
	if !bytes.Equal(nestedRendered.Pix, singleRendered.Pix) {
		var differences []string
		for y := 0; y < 10 && len(differences) < 12; y++ {
			for x := 0; x < 12 && len(differences) < 12; x++ {
				nested := color.NRGBAModel.Convert(nestedRendered.At(x, y)).(color.NRGBA)
				single := color.NRGBAModel.Convert(singleRendered.At(x, y)).(color.NRGBA)
				if nested != single {
					differences = append(differences, fmt.Sprintf("(%d,%d): nested=%#v single=%#v", x, y, nested, single))
				}
			}
		}
		t.Fatalf("nested ellipse clip intersection differs from equivalent single ellipse clip; first differing pixels: %s", strings.Join(differences, "; "))
	}

	for _, point := range [][2]int{{5, 4}, {6, 4}, {5, 5}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != 4 {
			t.Errorf("nested ellipse clip center sample %v = %#v (cell %d), want center cell 4", point, got, cell)
		}
	}
	for _, point := range [][2]int{{2, 4}, {8, 4}, {5, 1}, {5, 7}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested ellipse clip exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested ellipse clip following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1134 reverses the clip-unit order for nested ellipse intersections.
func TestDrawSVGImageAlignmentGridNestedObjectBoundingBoxEllipseClipIntersectionMatchesSingleClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-grid-clip)">
			<g clip-path="url(#inner-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	nestedSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="objectBoundingBox">
				<ellipse cx="0.5" cy="0.5" rx="0.3333333333333333" ry="0.3333333333333333"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3" cy="3" rx="2.5" ry="2.5"/>
			</clipPath>` + body)
	singleSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3" cy="3" rx="2" ry="2"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="6"/>
			</clipPath>` + body)

	nestedRendered, err := Render(nestedSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested objectBoundingBox/userSpaceOnUse ellipse clips): %v", err)
	}
	singleRendered, err := Render(singleSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(single equivalent ellipse clip): %v", err)
	}
	if !bytes.Equal(nestedRendered.Pix, singleRendered.Pix) {
		var differences []string
		for y := 0; y < 10 && len(differences) < 16; y++ {
			for x := 0; x < 12 && len(differences) < 16; x++ {
				nested := color.NRGBAModel.Convert(nestedRendered.At(x, y)).(color.NRGBA)
				single := color.NRGBAModel.Convert(singleRendered.At(x, y)).(color.NRGBA)
				if nested != single {
					differences = append(differences, fmt.Sprintf("(%d,%d): nested=%#v single=%#v", x, y, nested, single))
				}
			}
		}
		t.Fatalf("reversed nested ellipse clip intersection differs from equivalent single ellipse clip; first differing pixels: %s", strings.Join(differences, "; "))
	}

	for _, point := range [][2]int{{5, 4}, {6, 4}, {5, 5}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != 4 {
			t.Errorf("reversed nested ellipse clip center sample %v = %#v (cell %d), want center cell 4", point, got, cell)
		}
	}
	for _, point := range [][2]int{{2, 4}, {8, 4}, {5, 1}, {5, 7}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("reversed nested ellipse clip exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("reversed nested ellipse clip following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1135 checks the true overlap of offset ellipses with unequal radii.
func TestDrawSVGImageAlignmentGridNestedOffsetEllipseClipIntersection(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	const start = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>`
	body := `</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-grid-clip)">
			<g clip-path="url(#inner-grid-clip)">
				<svg x="0" y="0" width="6" height="6" viewBox="0 0 6 6" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="9" y="2" width="2" height="2" fill="#ff2020"/>
	</svg>`
	nestedSVG := []byte(start + `
			<clipPath id="outer-grid-clip" clipPathUnits="objectBoundingBox">
				<ellipse cx="0.45" cy="0.5" rx="0.4" ry="0.4"/>
			</clipPath>
			<clipPath id="inner-grid-clip" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3.5" cy="3" rx="2.5" ry="2"/>
			</clipPath>` + body)

	rendered, err := Render(nestedSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested offset objectBoundingBox/userSpaceOnUse ellipses): %v", err)
	}

	// The overlap is intentionally not reduced to a single ellipse: sample
	// points on both sides of the shifted centers and on each excluded edge.
	for _, sample := range []struct {
		point [2]int
		cell  int
	}{
		{[2]int{5, 4}, 4}, // common interior
		{[2]int{3, 4}, 3}, // left overlap
		{[2]int{7, 4}, 5}, // right overlap, away from the antialiased outer edge
	} {
		got := color.NRGBAModel.Convert(rendered.At(sample.point[0], sample.point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != sample.cell {
			t.Errorf("nested offset ellipse overlap at %v = %#v (cell %d), want cell %d", sample.point, got, cell, sample.cell)
		}
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 6}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested offset ellipse excluded point %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested offset ellipse following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1136 intersects nested ellipse clips with a non-zero-origin SVG viewport.
func TestDrawSVGImageAlignmentGridNestedOffsetEllipseClipsRespectNestedViewport(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<clipPath id="outer-viewport-ellipse" clipPathUnits="userSpaceOnUse">
				<ellipse cx="3.5" cy="3" rx="3" ry="2.5"/>
			</clipPath>
			<clipPath id="inner-viewport-ellipse" clipPathUnits="objectBoundingBox">
				<ellipse cx="0.5" cy="0.5" rx="0.45" ry="0.45"/>
			</clipPath>
		</defs>
		<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-viewport-ellipse)">
			<g clip-path="url(#inner-viewport-ellipse)">
				<svg x="1" y="1" width="5" height="4" viewBox="0 0 6 6"
					preserveAspectRatio="xMidYMid meet" overflow="hidden">
					<image x="0" y="0" width="6" height="6"
						preserveAspectRatio="none" href="` + href + `"/>
				</svg>
			</g>
		</g>
		<rect x="10" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`)

	rendered, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(offset nested SVG viewport with nested ellipse clips): %v", err)
	}

	for _, sample := range []struct {
		point [2]int
		cell  int
	}{
		{[2]int{5, 4}, 4}, // viewBox center remains aligned to the center grid cell
		{[2]int{4, 4}, 3}, // left-side source cell after meet alignment
		{[2]int{7, 4}, 5}, // right-side cell survives both clips away from the antialiased edge
	} {
		got := color.NRGBAModel.Convert(rendered.At(sample.point[0], sample.point[1])).(color.NRGBA)
		if cell := classifyAlignmentGridCell(got); cell != sample.cell {
			t.Errorf("nested viewport clipped grid sample %v = %#v (cell %d), want cell %d", sample.point, got, cell, sample.cell)
		}
	}
	for _, point := range [][2]int{{2, 4}, {10, 4}, {5, 1}, {5, 6}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested viewport/ellipse exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{10, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested viewport following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1137 checks viewport overflow clipping with distinct viewBox fitting modes.
func TestDrawSVGImageAlignmentGridViewBoxFittingModesRespectNestedViewportClip(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	for _, mode := range []string{"none", "xMidYMid slice"} {
		t.Run(mode, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs>
					<clipPath id="outer-mode-clip" clipPathUnits="userSpaceOnUse">
						<ellipse cx="3.5" cy="3" rx="3" ry="2.5"/>
					</clipPath>
					<clipPath id="inner-mode-clip" clipPathUnits="objectBoundingBox">
						<ellipse cx="0.5" cy="0.5" rx="0.45" ry="0.45"/>
					</clipPath>
				</defs>
				<g transform="translate(1 1) scale(1.5 1)" clip-path="url(#outer-mode-clip)">
					<g clip-path="url(#inner-mode-clip)">
						<svg x="1" y="1" width="5" height="4" viewBox="0 0 6 6"
							preserveAspectRatio="` + mode + `" overflow="hidden">
							<image x="0" y="0" width="6" height="6"
								preserveAspectRatio="none" href="` + href + `"/>
						</svg>
					</g>
				</g>
				<rect x="10" y="2" width="1" height="2" fill="#ff2020"/>
			</svg>`)

			rendered, err := Render(svg, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(viewBox fitting mode %q with nested viewport clipping): %v", mode, err)
			}
			center := color.NRGBAModel.Convert(rendered.At(5, 4)).(color.NRGBA)
			if center.A == 0 {
				t.Errorf("viewBox fitting mode %q center sample is transparent, want visible raster content", mode)
			}
			for _, point := range [][2]int{{2, 4}, {10, 4}, {5, 1}, {5, 6}} {
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("viewBox fitting mode %q viewport exterior %v = %#v, want transparent", mode, point, got)
				}
			}
			for _, point := range [][2]int{{10, 2}, {10, 3}} {
				got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
				if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
					t.Errorf("viewBox fitting mode %q following sibling at %v = %#v, want opaque red", mode, point, got)
				}
			}
		})
	}
}


// L1138 samples fractional viewport and ellipse boundaries without assuming
// that every renderer represents antialiased coverage with binary alpha.
func TestDrawSVGImageAlignmentGridFractionalViewportEllipseClipAlphaEdges(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<clipPath id="fractional-edge-ellipse" clipPathUnits="userSpaceOnUse">
				<ellipse cx="4.25" cy="3.5" rx="3.1" ry="2.2"/>
			</clipPath>
		</defs>
		<g clip-path="url(#fractional-edge-ellipse)">
			<svg x="1.25" y="1.25" width="5.5" height="4.5"
				viewBox="0 0 6 6" preserveAspectRatio="none" overflow="hidden">
				<rect x="-2" y="-2" width="12" height="12" fill="#20a040"/>
			</svg>
		</g>
		<rect x="9" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`)

	rendered, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(fractional viewport and ellipse clip edges): %v", err)
	}

	interior := color.NRGBAModel.Convert(rendered.At(4, 3)).(color.NRGBA)
	if interior.G < 150 || interior.A < 200 {
		t.Fatalf("fractional clip interior = %#v, want substantially covered green", interior)
	}

	// Boundary samples may be partially covered or fully covered depending on
	// rasterization strategy; the invariant is that coverage cannot exceed
	// the fully interior sample and cannot leak beyond the clip intersection.
	for _, point := range [][2]int{{1, 3}, {2, 1}, {6, 3}, {4, 5}, {7, 3}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.A > interior.A {
			t.Errorf("fractional clip boundary sample %v = %#v exceeds interior coverage %#v", point, got, interior)
		}
	}
	for _, point := range [][2]int{{0, 3}, {8, 3}, {4, 0}, {4, 7}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("fractional viewport/ellipse exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {9, 3}} {
		got := color.NRGBAModel.Convert(rendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("fractional clip following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1139 compares nested SVG overflow clipping with the equivalent explicit
// rectangular clip before intersecting the same fractional ellipse mask.
func TestDrawSVGImageAlignmentGridViewportOverflowMatchesExplicitClipIntersection(t *testing.T) {
	const common = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<clipPath id="ellipse-mask" clipPathUnits="userSpaceOnUse">
				<ellipse cx="4" cy="3.5" rx="3.2" ry="2.4"/>
			</clipPath>
		</defs>
		<g clip-path="url(#ellipse-mask)">`
	const end = `</g>
		<rect x="9" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`
	viewportSVG := []byte(common + `
		<svg x="1.25" y="1.25" width="5.5" height="4.5"
			viewBox="0 0 5.5 4.5" preserveAspectRatio="none" overflow="hidden">
			<rect x="-1" y="-1" width="8" height="7" fill="#20a040"/>
		</svg>` + end)
	explicitSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<clipPath id="ellipse-mask" clipPathUnits="userSpaceOnUse">
				<ellipse cx="4" cy="3.5" rx="3.2" ry="2.4"/>
			</clipPath>
			<clipPath id="viewport-mask" clipPathUnits="userSpaceOnUse">
				<rect x="1.25" y="1.25" width="5.5" height="4.5"/>
			</clipPath>
		</defs>
		<g clip-path="url(#ellipse-mask)">
			<g clip-path="url(#viewport-mask)">
				<rect x="0.25" y="0.25" width="7.5" height="6.5" fill="#20a040"/>
			</g>
		</g>
		<rect x="9" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`)

	viewportRendered, err := Render(viewportSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(nested SVG overflow clip): %v", err)
	}
	explicitRendered, err := Render(explicitSVG, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(explicit viewport rectangle clip): %v", err)
	}
	if !bytes.Equal(viewportRendered.Pix, explicitRendered.Pix) {
		t.Fatal("nested SVG overflow clipping differs from equivalent explicit rectangular clip intersection")
	}

	interior := color.NRGBAModel.Convert(viewportRendered.At(4, 3)).(color.NRGBA)
	if interior.G < 150 || interior.A < 200 {
		t.Fatalf("viewport/ellipse intersection interior = %#v, want covered green", interior)
	}
	for _, point := range [][2]int{{0, 3}, {8, 3}, {4, 0}, {4, 7}} {
		got := color.NRGBAModel.Convert(viewportRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("viewport/ellipse intersection exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{9, 2}, {9, 3}} {
		got := color.NRGBAModel.Convert(viewportRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("viewport/ellipse following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1140 verifies that ancestor transforms accumulate before objectBoundingBox
// clip geometry is mapped, including content inside a nested SVG viewport.
func TestDrawSVGImageAlignmentGridNestedTransformsPreserveObjectBoundingBoxClip(t *testing.T) {
	const defs = `<defs>
		<clipPath id="fractional-object-ellipse" clipPathUnits="objectBoundingBox">
			<ellipse cx="0.5" cy="0.5" rx="0.42" ry="0.38"/>
		</clipPath>
	</defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">` + defs + `
		<g transform="translate(1.25 0.75) scale(1.5 0.75)">
			<g transform="translate(0.5 1.25) scale(0.8 1.2)">
				<svg x="0" y="0" width="5" height="5" viewBox="0 0 5 5"
					preserveAspectRatio="none" overflow="hidden">
					<rect x="0" y="0" width="5" height="5" fill="#20a040"
						clip-path="url(#fractional-object-ellipse)"/>
				</svg>
			</g>
		</g>
		<rect x="10" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`)
	flattened := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">` + defs + `
		<g transform="matrix(1.2 0 0 0.9 2 1.6875)">
			<svg x="0" y="0" width="5" height="5" viewBox="0 0 5 5"
				preserveAspectRatio="none" overflow="hidden">
				<rect x="0" y="0" width="5" height="5" fill="#20a040"
					clip-path="url(#fractional-object-ellipse)"/>
			</svg>
		</g>
		<rect x="10" y="2" width="1" height="2" fill="#ff2020"/>
	</svg>`)

	nestedRendered, err := Render(nested, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(multiple ancestor transforms): %v", err)
	}
	flattenedRendered, err := Render(flattened, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(combined ancestor transform): %v", err)
	}
	if !bytes.Equal(nestedRendered.Pix, flattenedRendered.Pix) {
		t.Fatal("nested ancestor transforms changed objectBoundingBox clip geometry compared with equivalent combined matrix")
	}
	interior := color.NRGBAModel.Convert(nestedRendered.At(4, 3)).(color.NRGBA)
	if interior.G < 150 || interior.A < 200 {
		t.Fatalf("nested transform clip interior = %#v, want covered green", interior)
	}
	for _, point := range [][2]int{{0, 3}, {8, 3}, {4, 0}, {4, 7}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested transform clip exterior %v = %#v, want transparent", point, got)
		}
	}
	for _, point := range [][2]int{{10, 2}, {10, 3}} {
		got := color.NRGBAModel.Convert(nestedRendered.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("nested transform following sibling at %v = %#v, want opaque red", point, got)
		}
	}
}


// L1141 verifies that objectBoundingBox clips are resolved against each
// clipped element's own local reference box, not a shared ancestor box.
func TestDrawSVGImageAlignmentGridObjectBoundingBoxClipUsesEachElementsBounds(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	cases := []struct {
		name, element string
		x, y, width, height float64
	}{
		{"raster-image", `<image x="%g" y="%g" width="%g" height="%g" preserveAspectRatio="none" href="%s"/>`, 1.25, 1, 4.5, 3},
		{"vector-rectangle", `<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040"/>`, 7, 1.25, 3.5, 4.5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := fmt.Sprintf(tc.element, tc.x, tc.y, tc.width, tc.height, href)
			if tc.name == "vector-rectangle" {
				element = fmt.Sprintf(tc.element, tc.x, tc.y, tc.width, tc.height)
			}
			objectBoxSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs><clipPath id="element-box" clipPathUnits="objectBoundingBox">
					<ellipse cx="0.5" cy="0.5" rx="0.4" ry="0.35"/>
				</clipPath></defs>
				<g clip-path="url(#element-box)">` + element + `</g>
			</svg>`)

			cx := tc.x + tc.width*0.5
			cy := tc.y + tc.height*0.5
			rx := tc.width * 0.4
			ry := tc.height * 0.35
			userSpaceSVG := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs><clipPath id="element-box" clipPathUnits="userSpaceOnUse">
					<ellipse cx="%g" cy="%g" rx="%g" ry="%g"/>
				</clipPath></defs>
				<g clip-path="url(#element-box)">%s</g>
			</svg>`, cx, cy, rx, ry, element))

			got, err := Render(objectBoxSVG, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox clip): %v", err)
			}
			want, err := Render(userSpaceSVG, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(equivalent userSpaceOnUse clip): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox clip does not match the equivalent element-local userSpaceOnUse ellipse")
			}
			center := color.NRGBAModel.Convert(got.At(int(cx), int(cy))).(color.NRGBA)
			if center.A == 0 {
				t.Fatalf("element-local clip center (%g,%g) is transparent", cx, cy)
			}
		})
	}
}


// L1142 checks per-element objectBoundingBox resolution after the same
// nested fractional transform and nested SVG viewport mapping.
func TestDrawSVGImageAlignmentGridTransformedObjectBoundingBoxClipUsesEachElementsBounds(t *testing.T) {
	href := embeddedAlignmentGridPNG(t)
	cases := []struct {
		name, element string
		x, y, width, height float64
	}{
		{"raster-image", `<image x="%g" y="%g" width="%g" height="%g" preserveAspectRatio="none" href="%s"/>`, 0.5, 0.75, 3.5, 2.5},
		{"vector-rectangle", `<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040"/>`, 1.25, 0.5, 2.5, 3.5},
	}
	const outer = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<g transform="translate(1.25 0.75) scale(1.2 0.9)">
			<g transform="translate(0.5 0.25) scale(0.8 1.1)">
				<svg x="0" y="0" width="5" height="5" viewBox="0 0 5 5"
					preserveAspectRatio="none" overflow="hidden">`
	const close = `</svg></g></g></svg>`

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := fmt.Sprintf(tc.element, tc.x, tc.y, tc.width, tc.height, href)
			if tc.name == "vector-rectangle" {
				element = fmt.Sprintf(tc.element, tc.x, tc.y, tc.width, tc.height)
			}
			objectBoxSVG := []byte(outer + `
				<defs><clipPath id="transformed-element-box" clipPathUnits="objectBoundingBox">
					<ellipse cx="0.5" cy="0.5" rx="0.4" ry="0.35"/>
				</clipPath></defs>
				<g clip-path="url(#transformed-element-box)">` + element + `</g>` + close)

			cx, cy := tc.x+tc.width*0.5, tc.y+tc.height*0.5
			rx, ry := tc.width*0.4, tc.height*0.35
			userSpaceSVG := []byte(outer + fmt.Sprintf(`
				<defs><clipPath id="transformed-element-box" clipPathUnits="userSpaceOnUse">
					<ellipse cx="%g" cy="%g" rx="%g" ry="%g"/>
				</clipPath></defs>
				<g clip-path="url(#transformed-element-box)">%s</g>`, cx, cy, rx, ry, element) + close)

			got, err := Render(objectBoxSVG, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(transformed objectBoundingBox clip): %v", err)
			}
			want, err := Render(userSpaceSVG, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(transformed userSpaceOnUse equivalent): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("transformed objectBoundingBox clip differs from equivalent element-local userSpaceOnUse clip")
			}
			if color.NRGBAModel.Convert(got.At(3, 3)).(color.NRGBA).A == 0 {
				t.Fatal("transformed element-local clip interior is unexpectedly transparent")
			}
		})
	}
}


// L1143 checks objectBoundingBox clip normalization for zero-origin and
// negative-origin geometry, and confirms stroke width does not enlarge the
// reference box used by the clip.
func TestDrawSVGImageAlignmentGridObjectBoundingBoxClipReferenceBoxEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
		stroke string
	}{
		{"zero-origin", 0, 0, 5, 4, ""},
		{"negative-origin", -1.5, -0.75, 7, 5, ""},
		{"stroke-excluded-from-reference-box", 1, 1, 5, 4, ` stroke="#2020ff" stroke-width="2"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040"%s/>`,
				tc.x, tc.y, tc.width, tc.height, tc.stroke)
			cx, cy := tc.x+tc.width*0.5, tc.y+tc.height*0.5
			rx, ry := tc.width*0.4, tc.height*0.35
			objectBoxSVG := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
				<defs><clipPath id="edge-box" clipPathUnits="objectBoundingBox">
					<ellipse cx="0.5" cy="0.5" rx="0.4" ry="0.35"/>
				</clipPath></defs>
				%s
			</svg>`, strings.Replace(element, "/>", ` clip-path="url(#edge-box)"/>`, 1)))
			userSpaceSVG := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
				<defs><clipPath id="edge-box" clipPathUnits="userSpaceOnUse">
					<ellipse cx="%g" cy="%g" rx="%g" ry="%g"/>
				</clipPath></defs>
				%s
			</svg>`, cx, cy, rx, ry, strings.Replace(element, "/>", ` clip-path="url(#edge-box)"/>`, 1)))

			got, err := Render(objectBoxSVG, Options{Width: 10, Height: 8})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox edge case): %v", err)
			}
			want, err := Render(userSpaceSVG, Options{Width: 10, Height: 8})
			if err != nil {
				t.Fatalf("Render(userSpaceOnUse edge case): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox clip differs from geometry-normalized userSpaceOnUse equivalent")
			}
		})
	}
}


// L1144 verifies that transforms on clipPath children are interpreted in the
// clipPath's declared coordinate system, including non-square object boxes.
func TestDrawSVGImageAlignmentGridObjectBoundingBoxClipChildTransform(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
	}{
		{"wide-reference-box", 1.25, 0.75, 6, 3},
		{"tall-reference-box", 2.5, 0.5, 3, 6},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#child-transform)"/>`,
				tc.x, tc.y, tc.width, tc.height)
			objectBoxSVG := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs><clipPath id="child-transform" clipPathUnits="objectBoundingBox">
					<ellipse cx="0.5" cy="0.5" rx="0.375" ry="0.3" transform="translate(0.1 0.05)"/>
				</clipPath></defs>
				%s
			</svg>`, element))
			userSpaceSVG := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs><clipPath id="child-transform" clipPathUnits="userSpaceOnUse">
					<ellipse cx="%g" cy="%g" rx="%g" ry="%g"/>
				</clipPath></defs>
				%s
			</svg>`,
				tc.x+tc.width*0.6, tc.y+tc.height*0.55,
				tc.width*0.375, tc.height*0.3, element))

			got, err := Render(objectBoxSVG, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(objectBoundingBox child transform): %v", err)
			}
			want, err := Render(userSpaceSVG, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(userSpaceOnUse child transform equivalent): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox child transform differs from equivalent userSpaceOnUse geometry")
			}
		})
	}
}


// L1145 checks transform-list composition on clip geometry in both clip
// coordinate systems by comparing it with explicitly transformed geometry.
func TestDrawSVGImageAlignmentGridClipChildTransformComposition(t *testing.T) {
	cases := []struct {
		name string
		units string
		x, y, width, height float64
	}{
		{"object-bounding-box", "objectBoundingBox", 1.25, 0.75, 6, 3},
		{"user-space", "userSpaceOnUse", 1.25, 0.75, 6, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#composed-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height)
			var transformed, explicit string
			if tc.units == "objectBoundingBox" {
				transformed = `<ellipse cx="0.5" cy="0.5" rx="0.4" ry="0.3" transform="translate(0.1 0.05) scale(0.5 0.75)"/>`
				explicit = `<ellipse cx="0.35" cy="0.425" rx="0.2" ry="0.225"/>`
				// Convert the normalized clip geometry into the element's user space.
				explicit = fmt.Sprintf(`<ellipse cx="%g" cy="%g" rx="%g" ry="%g"/>`,
					tc.x+tc.width*0.35, tc.y+tc.height*0.425,
					tc.width*0.2, tc.height*0.225)
			} else {
				transformed = `<ellipse cx="4.25" cy="2.25" rx="2.4" ry="0.9" transform="translate(0.6 0.3) scale(0.5 0.75)"/>`
				explicit = `<ellipse cx="2.725" cy="1.9875" rx="1.2" ry="0.675"/>`
			}
			build := func(units, shape string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
					<defs><clipPath id="composed-clip" clipPathUnits="%s">%s</clipPath></defs>
					%s
				</svg>`, units, shape, element))
			}
			got, err := Render(build(tc.units, transformed), Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(transformed clip child): %v", err)
			}
			wantUnits := tc.units
			if tc.units == "objectBoundingBox" {
				wantUnits = "userSpaceOnUse"
			}
			want, err := Render(build(wantUnits, explicit), Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(explicit transformed clip child): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("composed clip child transform differs from explicitly transformed geometry")
			}
		})
	}
}


// L1146 compares rotation plus non-uniform scaling on asymmetric clip-child
// geometry with the equivalent affine matrix in both clip coordinate units.
func TestDrawSVGImageAlignmentGridClipChildRotationScaleMatrixEquivalence(t *testing.T) {
	const transformList = "rotate(30) scale(0.6 0.8)"
	const equivalentMatrix = "matrix(0.5196152423 0.3 -0.4 0.6928203230 0 0)"
	cases := []struct {
		name, units string
		path string
	}{
		{"object-bounding-box", "objectBoundingBox", "M0.18 0.22 L0.78 0.3 L0.62 0.82 L0.28 0.68 Z"},
		{"user-space", "userSpaceOnUse", "M2.08 1.41 L5.93 1.65 L4.97 3.81 L2.73 3.39 Z"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := `<rect x="1" y="1" width="6" height="4" fill="#20a040" clip-path="url(#rotated-clip)"/>`
			build := func(transform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
					<defs><clipPath id="rotated-clip" clipPathUnits="%s">
						<path d="%s" transform="%s"/>
					</clipPath></defs>
					%s
				</svg>`, tc.units, tc.path, transform, element))
			}
			got, err := Render(build(transformList), Options{Width: 10, Height: 8})
			if err != nil {
				t.Fatalf("Render(rotation and non-uniform scale list): %v", err)
			}
			want, err := Render(build(equivalentMatrix), Options{Width: 10, Height: 8})
			if err != nil {
				t.Fatalf("Render(equivalent affine matrix): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("rotated non-uniformly scaled clip child differs from equivalent affine matrix")
			}
		})
	}
}


// L1147 compares clip-child rotation around fractional, non-origin pivots with
// the equivalent expanded affine matrix. Both clip coordinate systems are
// covered with non-square reference geometry.
func TestDrawSVGImageAlignmentGridClipChildRotationPivotMatrixEquivalence(t *testing.T) {
	cases := []struct {
		name, units, path string
		x, y, width, height float64
		pivotX, pivotY float64
	}{
		{
			name: "object-bounding-box-wide-fractional-pivot", units: "objectBoundingBox",
			path: "M0.12 0.18 L0.82 0.24 L0.7 0.84 L0.2 0.72 Z",
			x: 1.25, y: 0.75, width: 6, height: 3, pivotX: 0.317, pivotY: 0.623,
		},
		{
			name: "object-bounding-box-tall-fractional-pivot", units: "objectBoundingBox",
			path: "M0.16 0.12 L0.78 0.2 L0.68 0.86 L0.22 0.76 Z",
			x: 2.5, y: 0.5, width: 3, height: 6, pivotX: 0.673, pivotY: 0.287,
		},
		{
			name: "user-space-wide-fractional-pivot", units: "userSpaceOnUse",
			path: "M2.0 1.25 L6.4 1.55 L5.7 3.25 L2.5 2.9 Z",
			x: 1.25, y: 0.75, width: 6, height: 3, pivotX: 3.173, pivotY: 2.413,
		},
		{
			name: "user-space-tall-fractional-pivot", units: "userSpaceOnUse",
			path: "M2.8 1.0 L4.7 1.4 L4.4 5.1 L3.0 4.7 Z",
			x: 2.5, y: 0.5, width: 3, height: 6, pivotX: 3.713, pivotY: 3.287,
		},
	}

	const angle = 37.0
	radians := angle * math.Pi / 180
	c, s := math.Cos(radians), math.Sin(radians)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// T(cx, cy) * R(angle) * T(-cx, -cy), expanded to SVG's
			// six-component affine matrix representation.
			tx := tc.pivotX - c*tc.pivotX + s*tc.pivotY
			ty := tc.pivotY - s*tc.pivotX - c*tc.pivotY
			matrixTransform := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
				c, s, -s, c, tx, ty)
			rotationTransform := fmt.Sprintf("rotate(%.15g %.15g %.15g)",
				angle, tc.pivotX, tc.pivotY)

			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#pivot-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(transform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
					<defs><clipPath id="pivot-clip" clipPathUnits="%s">
						<path d="%s" transform="%s"/>
					</clipPath></defs>
					%s
				</svg>`, tc.units, tc.path, transform, element))
			}

			got, err := Render(build(rotationTransform), Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(rotation about fractional pivot): %v", err)
			}
			want, err := Render(build(matrixTransform), Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(expanded pivot matrix): %v", err)
			}
			painted := 0
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					if color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA).A != 0 {
						painted++
					}
				}
			}
			if painted == 0 {
				t.Fatal("fractional-pivot clip fixture produced no painted pixels")
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("clip-child rotation about a fractional pivot differs from its expanded affine matrix")
			}
		})
	}
}


// L1148 verifies transform-list multiplication order when pivot rotation is
// combined with translation and non-uniform scaling inside nested ancestors.
func TestDrawSVGImageAlignmentGridClipChildPivotTransformComposition(t *testing.T) {
	cases := []struct {
		name, units, path string
		x, y, width, height float64
		pivotX, pivotY float64
	}{
		{
			name: "object-bounding-box-wide", units: "objectBoundingBox",
			path: "M0.12 0.18 L0.82 0.24 L0.7 0.84 L0.2 0.72 Z",
			x: 1.25, y: 0.75, width: 6, height: 3, pivotX: 0.317, pivotY: 0.623,
		},
		{
			name: "user-space-tall", units: "userSpaceOnUse",
			path: "M2.8 1.0 L4.7 1.4 L4.4 5.1 L3.0 4.7 Z",
			x: 2.5, y: 0.5, width: 3, height: 6, pivotX: 3.713, pivotY: 3.287,
		},
	}

	translation, err := makeTransform("translate", []float64{0.12, 0.08})
	if err != nil { t.Fatal(err) }
	scale, err := makeTransform("scale", []float64{0.72, 0.88})
	if err != nil { t.Fatal(err) }

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rotation, err := makeTransform("rotate", []float64{31, tc.pivotX, tc.pivotY})
			if err != nil { t.Fatal(err) }
			combined := translation.mul(rotation).mul(scale)
			matrixTransform := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
				combined.a, combined.b, combined.c, combined.d, combined.e, combined.f)
			transformList := fmt.Sprintf(
				"translate(0.12 0.08) rotate(31 %.15g %.15g) scale(0.72 0.88)",
				tc.pivotX, tc.pivotY,
			)

			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#composed-pivot-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(childTransform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs><clipPath id="composed-pivot-clip" clipPathUnits="%s">
						<path d="%s" transform="%s"/>
					</clipPath></defs>
					<g transform="translate(0.6 0.4)">
						<g transform="scale(1.05 0.9) rotate(7)">
							%s
						</g>
					</g>
					<rect x="11" y="2" width="3" height="3" fill="#2040e0"/>
				</svg>`, tc.units, tc.path, childTransform, element))
			}

			got, err := Render(build(transformList), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(composed pivot transform list): %v", err) }
			want, err := Render(build(matrixTransform), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(combined affine matrix): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("pivot rotation/translation/non-uniform scale list differs from its combined affine matrix")
			}
			sibling := color.NRGBAModel.Convert(got.At(12, 3)).(color.NRGBA)
			if sibling.B < 150 || sibling.A < 200 {
				t.Fatalf("clip/transform scope leaked into following sibling: %#v", sibling)
			}
		})
	}
}


// L1149 compares pivot-composed objectBoundingBox clipping with explicitly
// mapped userSpaceOnUse geometry under a transformed ancestor clip.
func TestDrawSVGImageAlignmentGridPivotClipUnitsMatchUnderAncestorClip(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
		pivotX, pivotY float64
		points [][2]float64
	}{
		{
			name: "wide-reference-box", x: 1.25, y: 1.0, width: 7, height: 3.5,
			pivotX: 0.37, pivotY: 0.61,
			points: [][2]float64{{0.12, 0.18}, {0.82, 0.24}, {0.7, 0.84}, {0.2, 0.72}},
		},
		{
			name: "tall-reference-box", x: 3.0, y: 0.5, width: 3.5, height: 7,
			pivotX: 0.63, pivotY: 0.29,
			points: [][2]float64{{0.16, 0.12}, {0.78, 0.2}, {0.68, 0.86}, {0.22, 0.76}},
		},
	}

	const angle = 33.0
	radians := angle * math.Pi / 180
	cosine, sine := math.Cos(radians), math.Sin(radians)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normalizedPath := strings.Builder{}
			userPath := strings.Builder{}
			for i, point := range tc.points {
				dx, dy := point[0]-tc.pivotX, point[1]-tc.pivotY
				rx := tc.pivotX + cosine*dx - sine*dy
				ry := tc.pivotY + sine*dx + cosine*dy
				command := "L"
				if i == 0 { command = "M" }
				fmt.Fprintf(&normalizedPath, "%s%.12g %.12g ", command, point[0], point[1])
				fmt.Fprintf(&userPath, "%s%.12g %.12g ",
					command, tc.x+rx*tc.width, tc.y+ry*tc.height)
			}
			normalizedPath.WriteString("Z")
			userPath.WriteString("Z")

			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#local-pivot-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(units, path, transform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs>
						<clipPath id="local-pivot-clip" clipPathUnits="%s">
							<path d="%s" transform="%s"/>
						</clipPath>
						<clipPath id="ancestor-clip" clipPathUnits="userSpaceOnUse">
							<path d="M1.4 1.1 L11.8 0.8 L12.4 9.2 L2.1 10.1 Z"/>
						</clipPath>
					</defs>
					<g transform="translate(0.7 0.35) scale(1.08 0.93) rotate(6)"
					   clip-path="url(#ancestor-clip)">
						%s
						<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
					</g>
				</svg>`, units, path, transform, element))
			}

			objectBoxSVG := build("objectBoundingBox", normalizedPath.String(),
				fmt.Sprintf("rotate(%.12g %.12g %.12g)", angle, tc.pivotX, tc.pivotY))
			userSpaceSVG := build("userSpaceOnUse", userPath.String(), "")

			got, err := Render(objectBoxSVG, Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(objectBoundingBox pivot clip): %v", err) }
			want, err := Render(userSpaceSVG, Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(equivalent userSpaceOnUse clip): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox pivot clip differs from mapped userSpaceOnUse clip under transformed ancestor clipping")
			}
			if color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA).B < 150 {
				t.Fatal("following sibling was unexpectedly removed by the local clip")
			}
		})
	}
}


// L1150 checks the reversed nested clip-unit order: an objectBoundingBox
// ancestor clip intersects a userSpaceOnUse local clip on non-origin targets.
func TestDrawSVGImageAlignmentGridObjectAncestorClipIntersectsUserSpaceLocalClip(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
	}{
		{name: "wide-target", x: 1.25, y: 1.5, width: 7, height: 3.5},
		{name: "tall-target", x: 3.0, y: 0.75, width: 3.5, height: 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ancestorObjectPath := "M0.12 0.18 L0.88 0.12 L0.82 0.86 L0.18 0.8 Z"
			ancestorUserPath := fmt.Sprintf(
				"M%g %g L%g %g L%g %g L%g %g Z",
				tc.x+tc.width*0.12, tc.y+tc.height*0.18,
				tc.x+tc.width*0.88, tc.y+tc.height*0.12,
				tc.x+tc.width*0.82, tc.y+tc.height*0.86,
				tc.x+tc.width*0.18, tc.y+tc.height*0.8,
			)
			localUserPath := fmt.Sprintf(
				"M%g %g L%g %g L%g %g L%g %g Z",
				tc.x+tc.width*0.25, tc.y+tc.height*0.2,
				tc.x+tc.width*0.78, tc.y+tc.height*0.28,
				tc.x+tc.width*0.7, tc.y+tc.height*0.78,
				tc.x+tc.width*0.2, tc.y+tc.height*0.7,
			)
			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#local-user-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(ancestorUnits, ancestorPath string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs>
						<clipPath id="ancestor-object-clip" clipPathUnits="%s">
							<path d="%s"/>
						</clipPath>
						<clipPath id="local-user-clip" clipPathUnits="userSpaceOnUse">
							<path d="%s"/>
						</clipPath>
					</defs>
					<g transform="translate(0.55 0.3) scale(1.04 0.94) rotate(5)"
					   clip-path="url(#ancestor-object-clip)">
						%s
					</g>
					<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
				</svg>`, ancestorUnits, ancestorPath, localUserPath, element))
			}
			got, err := Render(build("objectBoundingBox", ancestorObjectPath), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(objectBoundingBox ancestor clip): %v", err) }
			want, err := Render(build("userSpaceOnUse", ancestorUserPath), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(equivalent userSpaceOnUse ancestor clip): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox ancestor clip intersecting a userSpaceOnUse local clip differs from equivalent user-space ancestor geometry")
			}
			sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
			if sibling.B < 150 || sibling.A < 200 {
				t.Fatalf("nested local clip leaked into following sibling: %#v", sibling)
			}
		})
	}
}


// L1151 covers a transformed user-space local clip intersecting a rotated
// non-rectangular objectBoundingBox ancestor clip on fractional target bounds.
func TestDrawSVGImageAlignmentGridEllipseAncestorClipWithTransformedLocalClip(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
	}{
		{name: "fractional-wide", x: 1.35, y: 1.15, width: 7.25, height: 3.65},
		{name: "fractional-tall", x: 3.15, y: 0.65, width: 3.65, height: 7.25},
	}
	const angle = 19.0
	radians := angle * math.Pi / 180
	c, s := math.Cos(radians), math.Sin(radians)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Conjugate normalized-space rotation by the target's
			// non-uniform object-box-to-user-space mapping.
			a, b := c, s*tc.height/tc.width
			cc, d := -s*tc.width/tc.height, c
			cx, cy := tc.x+tc.width*0.5, tc.y+tc.height*0.5
			e, f := cx-a*cx-cc*cy, cy-b*cx-d*cy
			userTransform := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)", a, b, cc, d, e, f)

			objectEllipse := `<ellipse cx="0.5" cy="0.5" rx="0.43" ry="0.34" transform="rotate(19 0.5 0.5)"/>`
			userEllipse := fmt.Sprintf(
				`<ellipse cx="%g" cy="%g" rx="%g" ry="%g" transform="%s"/>`,
				cx, cy, tc.width*0.43, tc.height*0.34, userTransform,
			)
			localPath := fmt.Sprintf(
				"M%g %g L%g %g L%g %g L%g %g Z",
				tc.x+tc.width*0.18, tc.y+tc.height*0.25,
				tc.x+tc.width*0.82, tc.y+tc.height*0.2,
				tc.x+tc.width*0.76, tc.y+tc.height*0.8,
				tc.x+tc.width*0.22, tc.y+tc.height*0.74,
			)
			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#local-transformed-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(ancestorUnits, ancestorGeometry string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs>
						<clipPath id="ellipse-ancestor-clip" clipPathUnits="%s">%s</clipPath>
						<clipPath id="local-transformed-clip" clipPathUnits="userSpaceOnUse">
							<path d="%s" transform="translate(0.17 0.11) scale(0.96 0.91)"/>
						</clipPath>
					</defs>
					<g transform="translate(0.45 0.25) scale(1.03 0.95) rotate(4)"
					   clip-path="url(#ellipse-ancestor-clip)">
						%s
					</g>
					<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
				</svg>`, ancestorUnits, ancestorGeometry, localPath, element))
			}

			got, err := Render(build("objectBoundingBox", objectEllipse), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(objectBoundingBox ellipse ancestor clip): %v", err) }
			want, err := Render(build("userSpaceOnUse", userEllipse), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(mapped userSpaceOnUse ellipse ancestor clip): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("rotated objectBoundingBox ellipse clip differs from mapped userSpaceOnUse ellipse under transformed local clipping")
			}
			partialAlpha := false
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					alpha := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA).A
					if alpha > 0 && alpha < 255 { partialAlpha = true }
				}
			}
			if !partialAlpha { t.Fatal("fractional ellipse clip edges produced no partial-alpha coverage") }
			sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
			if sibling.B < 150 || sibling.A < 200 {
				t.Fatalf("ancestor/local clip scope leaked into following sibling: %#v", sibling)
			}
		})
	}
}


// L1152 checks independently transformed non-rectangular ancestor/local clips,
// comparing transform lists with equivalent affine matrices on fractional bounds.
func TestDrawSVGImageAlignmentGridNestedTransformedNonRectangularClips(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
	}{
		{name: "fractional-wide", x: 1.37, y: 1.13, width: 7.31, height: 3.67},
		{name: "fractional-tall", x: 3.17, y: 0.67, width: 3.67, height: 7.31},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cx, cy := tc.x+tc.width*0.5, tc.y+tc.height*0.5

			ancestorTranslate, err := makeTransform("translate", []float64{0.13, -0.07})
			if err != nil { t.Fatal(err) }
			ancestorRotate, err := makeTransform("rotate", []float64{23, 0.5, 0.5})
			if err != nil { t.Fatal(err) }
			ancestorScale, err := makeTransform("scale", []float64{0.91, 0.87})
			if err != nil { t.Fatal(err) }
			ancestorMatrix := ancestorTranslate.mul(ancestorRotate).mul(ancestorScale)
			ancestorMatrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
				ancestorMatrix.a, ancestorMatrix.b, ancestorMatrix.c, ancestorMatrix.d, ancestorMatrix.e, ancestorMatrix.f)

			localTranslate, err := makeTransform("translate", []float64{0.19, 0.11})
			if err != nil { t.Fatal(err) }
			localRotate, err := makeTransform("rotate", []float64{-17, cx, cy})
			if err != nil { t.Fatal(err) }
			localScale, err := makeTransform("scale", []float64{0.94, 0.89})
			if err != nil { t.Fatal(err) }
			localMatrix := localTranslate.mul(localRotate).mul(localScale)
			localMatrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
				localMatrix.a, localMatrix.b, localMatrix.c, localMatrix.d, localMatrix.e, localMatrix.f)

			ancestorList := "translate(0.13 -0.07) rotate(23 0.5 0.5) scale(0.91 0.87)"
			localList := fmt.Sprintf("translate(0.19 0.11) rotate(-17 %.15g %.15g) scale(0.94 0.89)", cx, cy)
			ancestorShape := `<ellipse cx="0.5" cy="0.5" rx="0.44" ry="0.36"/>`
			localShape := fmt.Sprintf(
				"M%g %g L%g %g L%g %g L%g %g Z",
				tc.x+tc.width*0.16, tc.y+tc.height*0.2,
				tc.x+tc.width*0.84, tc.y+tc.height*0.17,
				tc.x+tc.width*0.78, tc.y+tc.height*0.83,
				tc.x+tc.width*0.21, tc.y+tc.height*0.79,
			)
			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#nested-local-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(ancestorTransform, localTransform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs>
						<clipPath id="nested-ancestor-clip" clipPathUnits="objectBoundingBox">
							<g transform="%s">%s</g>
						</clipPath>
						<clipPath id="nested-local-clip" clipPathUnits="userSpaceOnUse">
							<path d="%s" transform="%s"/>
						</clipPath>
					</defs>
					<g transform="translate(0.37 0.21) scale(1.02 0.96) rotate(3)"
					   clip-path="url(#nested-ancestor-clip)">
						%s
					</g>
					<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
				</svg>`, ancestorTransform, ancestorShape, localShape, localTransform, element))
			}

			got, err := Render(build(ancestorList, localList), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(nested transformed clip lists): %v", err) }
			want, err := Render(build(ancestorMatrixText, localMatrixText), Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(nested transformed clip matrices): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("independently transformed nested clip lists differ from equivalent affine matrices")
			}
			partialAlpha := false
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					alpha := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA).A
					if alpha > 0 && alpha < 255 { partialAlpha = true }
				}
			}
			if !partialAlpha { t.Fatal("nested non-rectangular clips produced no partial-alpha edge coverage") }
			sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
			if sibling.B < 150 || sibling.A < 200 {
				t.Fatalf("nested clip state leaked into following sibling: %#v", sibling)
			}
		})
	}
}


// L1153 reverses the nested clip units: a userSpaceOnUse ancestor clip
// intersects an independently transformed objectBoundingBox local clip.
func TestDrawSVGImageAlignmentGridUserAncestorObjectLocalClip(t *testing.T) {
	cases := []struct {
		name string
		x, y, width, height float64
	}{
		{name: "fractional-wide", x: 1.29, y: 1.17, width: 7.23, height: 3.61},
		{name: "fractional-tall", x: 3.11, y: 0.71, width: 3.61, height: 7.23},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			targetToUser := matrix{a: tc.width, d: tc.height, e: tc.x, f: tc.y}
			userToTarget := matrix{
				a: 1 / tc.width, d: 1 / tc.height,
				e: -tc.x / tc.width, f: -tc.y / tc.height,
			}
			translate, err := makeTransform("translate", []float64{0.07, -0.04})
			if err != nil { t.Fatal(err) }
			rotate, err := makeTransform("rotate", []float64{14, 0.5, 0.5})
			if err != nil { t.Fatal(err) }
			scale, err := makeTransform("scale", []float64{0.9, 0.93})
			if err != nil { t.Fatal(err) }
			localTransform := translate.mul(rotate).mul(scale)
			mappedTransform := targetToUser.mul(localTransform).mul(userToTarget)
			mappedTransformText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
				mappedTransform.a, mappedTransform.b, mappedTransform.c,
				mappedTransform.d, mappedTransform.e, mappedTransform.f)

			normalizedPath := "M0.12 0.18 L0.87 0.13 L0.82 0.84 L0.19 0.79 Z"
			userPath := fmt.Sprintf(
				"M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
				tc.x+tc.width*0.12, tc.y+tc.height*0.18,
				tc.x+tc.width*0.87, tc.y+tc.height*0.13,
				tc.x+tc.width*0.82, tc.y+tc.height*0.84,
				tc.x+tc.width*0.19, tc.y+tc.height*0.79,
			)
			ancestorPath := fmt.Sprintf(
				"M%g %g L%g %g L%g %g L%g %g Z",
				tc.x-0.4, tc.y+tc.height*0.1,
				tc.x+tc.width*0.91, tc.y-0.2,
				tc.x+tc.width+0.35, tc.y+tc.height*0.88,
				tc.x+tc.width*0.08, tc.y+tc.height+0.3,
			)
			element := fmt.Sprintf(
				`<rect x="%g" y="%g" width="%g" height="%g" fill="#20a040" clip-path="url(#local-object-clip)"/>`,
				tc.x, tc.y, tc.width, tc.height,
			)
			build := func(localUnits, path, transform string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
					<defs>
						<clipPath id="user-ancestor-clip" clipPathUnits="userSpaceOnUse">
							<path d="%s" transform="translate(0.21 0.13) rotate(4)"/>
						</clipPath>
						<clipPath id="local-object-clip" clipPathUnits="%s">
							<path d="%s" transform="%s"/>
						</clipPath>
					</defs>
					<g transform="translate(0.31 0.19) scale(1.01 0.97)"
					   clip-path="url(#user-ancestor-clip)">
						%s
					</g>
					<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
				</svg>`, ancestorPath, localUnits, path, transform, element))
			}

			got, err := Render(build("objectBoundingBox", normalizedPath,
				"translate(0.07 -0.04) rotate(14 0.5 0.5) scale(0.9 0.93)"),
				Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(objectBoundingBox local clip): %v", err) }
			want, err := Render(build("userSpaceOnUse", userPath, mappedTransformText),
				Options{Width: 16, Height: 12})
			if err != nil { t.Fatalf("Render(mapped userSpaceOnUse local clip): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox local clip differs from affine-mapped userSpaceOnUse clip beneath user-space ancestor clipping")
			}
			partialAlpha := false
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					alpha := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA).A
					if alpha > 0 && alpha < 255 { partialAlpha = true }
				}
			}
			if !partialAlpha { t.Fatal("nested reversed-unit clips produced no partial-alpha edge coverage") }
			sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
			if sibling.B < 150 || sibling.A < 200 {
				t.Fatalf("nested clip state leaked into following sibling: %#v", sibling)
			}
		})
	}
}


// L1154 verifies objectBoundingBox clip mapping against the actual geometric
// bounds of a non-rectangular path, under an independently clipped ancestor.
func TestDrawSVGImageAlignmentGridObjectClipUsesNonRectangularElementBounds(t *testing.T) {
	const x, y, width, height = 2.23, 1.37, 6.17, 4.29
	targetToUser := matrix{a: width, d: height, e: x, f: y}
	userToTarget := matrix{a: 1 / width, d: 1 / height, e: -x / width, f: -y / height}

	translate, err := makeTransform("translate", []float64{0.08, -0.035})
	if err != nil { t.Fatal(err) }
	rotate, err := makeTransform("rotate", []float64{11, 0.5, 0.5})
	if err != nil { t.Fatal(err) }
	scale, err := makeTransform("scale", []float64{0.92, 0.95})
	if err != nil { t.Fatal(err) }
	localTransform := translate.mul(rotate).mul(scale)
	mappedTransform := targetToUser.mul(localTransform).mul(userToTarget)
	mappedTransformText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		mappedTransform.a, mappedTransform.b, mappedTransform.c,
		mappedTransform.d, mappedTransform.e, mappedTransform.f)

	// The path is deliberately non-rectangular, but its exact geometric bounds
	// are [x,x+width] × [y,y+height], defining the objectBoundingBox mapping.
	shapePath := fmt.Sprintf("M%g %g L%g %g L%g %g L%g %g Z",
		x, y+height*0.22, x+width*0.78, y,
		x+width, y+height*0.71, x+width*0.19, y+height)
	normalizedClip := "M0.13 0.16 L0.86 0.11 L0.79 0.85 L0.2 0.78 Z"
	userClip := fmt.Sprintf("M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
		x+width*0.13, y+height*0.16, x+width*0.86, y+height*0.11,
		x+width*0.79, y+height*0.85, x+width*0.2, y+height*0.78)
	ancestorPath := fmt.Sprintf("M%g %g L%g %g L%g %g L%g %g Z",
		x-0.5, y+0.15, x+width*0.88, y-0.35,
		x+width+0.45, y+height*0.82, x+width*0.07, y+height+0.4)

	build := func(units, clipPath, transform string) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
			<defs>
				<clipPath id="ancestor" clipPathUnits="userSpaceOnUse">
					<path d="%s" transform="translate(0.17 0.09) rotate(3)"/>
				</clipPath>
				<clipPath id="local" clipPathUnits="%s">
					<path d="%s" transform="%s"/>
				</clipPath>
			</defs>
			<g transform="translate(0.29 0.16) scale(1.01 0.98)" clip-path="url(#ancestor)">
				<path d="%s" fill="#20a040" clip-path="url(#local)"/>
			</g>
			<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
		</svg>`, ancestorPath, units, clipPath, transform, shapePath))
	}

	got, err := Render(build("objectBoundingBox", normalizedClip,
		"translate(0.08 -0.035) rotate(11 0.5 0.5) scale(0.92 0.95)"),
		Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(objectBoundingBox clip on nonrectangular path): %v", err) }
	want, err := Render(build("userSpaceOnUse", userClip, mappedTransformText),
		Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(mapped user-space clip on nonrectangular path): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("objectBoundingBox clip based on nonrectangular path bounds differs from equivalent mapped user-space clip")
	}
	partialAlpha := false
	for py := got.Bounds().Min.Y; py < got.Bounds().Max.Y; py++ {
		for px := got.Bounds().Min.X; px < got.Bounds().Max.X; px++ {
			alpha := color.NRGBAModel.Convert(got.At(px, py)).(color.NRGBA).A
			if alpha > 0 && alpha < 255 { partialAlpha = true }
		}
	}
	if !partialAlpha { t.Fatal("nonrectangular object-bounds clip produced no partial-alpha edge coverage") }
	sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
	if sibling.B < 150 || sibling.A < 200 {
		t.Fatalf("nonrectangular object-bounds clip leaked into following sibling: %#v", sibling)
	}
}


// L1155 verifies that objectBoundingBox clip mapping follows Bézier geometric
// extrema, not the larger control-point hull of the clipped path.
func TestDrawSVGImageAlignmentGridObjectClipUsesBezierGeometricBounds(t *testing.T) {
	const x, y, width, height = 2.19, 1.31, 6.23, 4.17
	targetToUser := matrix{a: width, d: height, e: x, f: y}
	userToTarget := matrix{a: 1 / width, d: 1 / height, e: -x / width, f: -y / height}

	translate, err := makeTransform("translate", []float64{0.065, -0.045})
	if err != nil { t.Fatal(err) }
	rotate, err := makeTransform("rotate", []float64{13, 0.5, 0.5})
	if err != nil { t.Fatal(err) }
	scale, err := makeTransform("scale", []float64{0.93, 0.91})
	if err != nil { t.Fatal(err) }
	localTransform := translate.mul(rotate).mul(scale)
	mappedTransform := targetToUser.mul(localTransform).mul(userToTarget)
	mappedTransformText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		mappedTransform.a, mappedTransform.b, mappedTransform.c,
		mappedTransform.d, mappedTransform.e, mappedTransform.f)

	// In normalized coordinates the cubic arch runs from (0,.25) to (1,.25)
	// with controls (0,1.25) and (1,1.25): its true maximum is 1.
	// The quadratic return has control (.5,-.25), with true minimum 0.
	// Thus the actual path bounds are exactly [0,1] × [0,1], while the
	// control-point hull extends beyond the lower vertical bound.
	shapePath := fmt.Sprintf(
		"M%g %g C%g %g %g %g %g %g Q%g %g %g %g Z",
		x, y+height*0.25,
		x, y+height*1.25, x+width, y+height*1.25, x+width, y+height*0.25,
		x+width*0.5, y-height*0.25, x, y+height*0.25,
	)
	normalizedClip := "M0.12 0.14 L0.88 0.1 L0.81 0.86 L0.18 0.8 Z"
	userClip := fmt.Sprintf("M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
		x+width*0.12, y+height*0.14, x+width*0.88, y+height*0.1,
		x+width*0.81, y+height*0.86, x+width*0.18, y+height*0.8)
	ancestorPath := fmt.Sprintf("M%g %g L%g %g L%g %g L%g %g Z",
		x-0.45, y+height*0.12, x+width*0.9, y-0.3,
		x+width+0.4, y+height*0.86, x+width*0.06, y+height+0.35)

	build := func(units, clipPath, transform string) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
			<defs>
				<clipPath id="ancestor" clipPathUnits="userSpaceOnUse">
					<path d="%s" transform="translate(0.16 0.11) rotate(3)"/>
				</clipPath>
				<clipPath id="local" clipPathUnits="%s">
					<path d="%s" transform="%s"/>
				</clipPath>
			</defs>
			<g transform="translate(0.27 0.18) scale(1.01 0.98)" clip-path="url(#ancestor)">
				<path d="%s" fill="#20a040" clip-path="url(#local)"/>
			</g>
			<rect x="12.5" y="2" width="2" height="2" fill="#2040e0"/>
		</svg>`, ancestorPath, units, clipPath, transform, shapePath))
	}
	got, err := Render(build("objectBoundingBox", normalizedClip,
		"translate(0.065 -0.045) rotate(13 0.5 0.5) scale(0.93 0.91)"),
		Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(objectBoundingBox clip on Bezier path): %v", err) }
	want, err := Render(build("userSpaceOnUse", userClip, mappedTransformText),
		Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(mapped user-space clip on Bezier path): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("objectBoundingBox clip does not use the Bezier path's geometric extrema")
	}
	partialAlpha := false
	for py := got.Bounds().Min.Y; py < got.Bounds().Max.Y; py++ {
		for px := got.Bounds().Min.X; px < got.Bounds().Max.X; px++ {
			alpha := color.NRGBAModel.Convert(got.At(px, py)).(color.NRGBA).A
			if alpha > 0 && alpha < 255 { partialAlpha = true }
		}
	}
	if !partialAlpha { t.Fatal("Bezier object-bounds clip produced no partial-alpha edge coverage") }
	sibling := color.NRGBAModel.Convert(got.At(13, 3)).(color.NRGBA)
	if sibling.B < 150 || sibling.A < 200 {
		t.Fatalf("Bezier object-bounds clip leaked into following sibling: %#v", sibling)
	}
}

 
// L1725: SVG 2 href takes precedence over the legacy XLink href, including
// when the SVG 2 attribute is present but empty.
func TestSVGImageHrefPrecedenceOverXLinkHref(t *testing.T) {
	blue := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			blue.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, blue); err != nil {
		t.Fatalf("encode blue PNG: %v", err)
	}
	blueURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	redURI := embeddedPNG(t)

	tests := []struct {
		name, href, xlinkHref string
		want                  color.NRGBA
	}{
		{name: "non-empty href wins", href: blueURI, xlinkHref: redURI, want: color.NRGBA{B: 255, A: 255}},
		{name: "empty href blocks XLink fallback", href: "", xlinkHref: redURI, want: color.NRGBA{}},
		{name: "whitespace href blocks XLink fallback", href: "   ", xlinkHref: redURI, want: color.NRGBA{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markup := "<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"2\" height=\"2\" viewBox=\"0 0 2 2\"><image href=\"" + tt.href + "\" xlink:href=\"" + tt.xlinkHref + "\" width=\"2\" height=\"2\"/></svg>"
			img, err := Render([]byte(markup), Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("image pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}


// TestSVGImageRenderingOptimizeSpeedUsesNearestNeighbor verifies that the SVG
// 1.1 optimizeSpeed hint selects nearest-neighbor rather than bilinear sampling.
func TestSVGImageRenderingOptimizeSpeedUsesNearestNeighbor(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	source.SetRGBA(0, 1, color.RGBA{G: 255, A: 255})
	source.SetRGBA(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil { t.Fatal(err) }
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	render := func(t *testing.T, imageAttrs, wrapper string) *image.RGBA {
		t.Helper()
		markup := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\">" +
			wrapper + "<image x=\"0\" y=\"0\" width=\"4\" height=\"4\" preserveAspectRatio=\"none\" " +
			imageAttrs + " href=\"" + uri + "\"/>"
		if wrapper != "" { markup += "</g>" }
		markup += "</svg>"
		img, err := Render([]byte(markup), Options{Width: 4, Height: 4})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return img
	}
	want := color.NRGBA{R: 255, A: 255}
	cases := []struct { name, imageAttrs, wrapper string }{
		{name: "presentation attribute", imageAttrs: "image-rendering=\"optimizeSpeed\""},
		{name: "inline style", imageAttrs: "style=\"image-rendering: optimizeSpeed\""},
		{name: "inherited from group", wrapper: "<g image-rendering=\"optimizeSpeed\">"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img := render(t, tc.imageAttrs, tc.wrapper)
			got := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
			if got != want { t.Fatalf("optimizeSpeed pixel = %#v, want nearest source pixel %#v", got, want) }
		})
	}
	quality := render(t, "image-rendering=\"optimizeQuality\"", "")
	auto := render(t, "", "")
	for name, img := range map[string]*image.RGBA{"optimizeQuality": quality, "auto": auto} {
		got := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
		if got.R == 255 && got.B == 0 { t.Fatalf("%s unexpectedly used nearest-neighbor sampling: %#v", name, got) }
		if got.R == 0 || got.B == 0 { t.Fatalf("%s did not use bilinear interpolation: %#v", name, got) }
	}
}

// TestNearestNeighborImageColorUsesAbsoluteBoundsAndClampsCoordinates keeps
// nearest-neighbor sampling aligned with expanded SVG raster origins.
func TestNearestNeighborImageColorUsesAbsoluteBoundsAndClampsCoordinates(t *testing.T) {
	src := image.NewRGBA(image.Rect(-2, 3, 0, 5))
	src.SetRGBA(-2, 3, color.RGBA{R: 255, A: 255})
	src.SetRGBA(-1, 3, color.RGBA{B: 255, A: 255})
	src.SetRGBA(-2, 4, color.RGBA{G: 255, A: 255})
	src.SetRGBA(-1, 4, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	cases := []struct { x, y float64; want color.RGBA }{
		{x: -1.6, y: 3.2, want: color.RGBA{R: 255, A: 255}},
		{x: -0.6, y: 3.2, want: color.RGBA{B: 255, A: 255}},
		{x: -100, y: 100, want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	}
	for _, tc := range cases {
		got := color.RGBAModel.Convert(nearestNeighborImageColor(src, tc.x, tc.y)).(color.RGBA)
		if got != tc.want { t.Errorf("nearestNeighborImageColor(%v,%v) = %#v, want %#v", tc.x, tc.y, got, tc.want) }
	}
}
 
func TestSVGImageAutoSizingHonorsPresentEmptyHref(t *testing.T) {
	// The SVG 2 href attribute is authoritative by presence. A malformed
	// legacy XLink value must not be decoded during intrinsic-size preflight.
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="2" height="2"><image href="" xlink:href="data:image/png;base64,AA==" width="auto" height="2"/></svg>`)
	img, err := Render(svg, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("present empty href must remain an empty image without decoding xlink:href; Render() error = %v", err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent; present empty href used xlink:href", x, y, got)
			}
		}
	}
}


// SVG 2 exposes image x/y/width/height as CSS geometry properties. Keep
// these public-render checks beside the embedded-image sizing regressions;
// SVG 1.1 must continue to source the same geometry from XML attributes only.
func TestSVG2ImageGeometryCSSPropertiesOverrideXMLAttributes(t *testing.T) {
	href := embeddedPNG(t)
	render := func(version SVGVersion, imageElement string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">` + imageElement + `</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 10, SVGVersion: version})
		if err != nil {
			t.Fatalf("Render(image geometry, SVG version %v): %v", version, err)
		}
		return img
	}
	assertPixelsEqual := func(name string, got, want *image.RGBA) {
		t.Helper()
		if got.Bounds() != want.Bounds() {
			t.Fatalf("%s bounds = %v, want %v", name, got.Bounds(), want.Bounds())
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("%s raster differs from its equivalent XML geometry", name)
		}
	}

	// All four CSS geometry properties must participate in the cascade and
	// replace their corresponding XML positioning/sizing attributes.
	assertPixelsEqual("SVG 2 inline geometry properties",
		render(SVGVersion2, `<image x="0" y="0" width="2" height="2"
			style="x:4px;y:3px;width:4px;height:4px" href="`+href+`"/>`),
		render(SVGVersion2, `<image x="4" y="3" width="4" height="4" href="`+href+`"/>`))

	// SVG 1.1 does not define CSS geometry properties on image. Invalid for
	// that edition declarations must not displace the XML attributes.
	assertPixelsEqual("SVG 1.1 image XML geometry survives CSS declarations",
		render(SVGVersion11, `<image x="1" y="2" width="6" height="5"
			style="x:4px;y:3px;width:4px;height:4px" href="`+href+`"/>`),
		render(SVGVersion11, `<image x="1" y="2" width="6" height="5" href="`+href+`"/>`))
}
