package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"
)

func TestGaussianBlurClippedTapRangesMatchReference(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {2, 7}, {9, 3}, {17, 13}} {
		bounds := image.Rect(-4, 6, -4+size[0], 6+size[1])
		src := image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := src.PixOffset(x, y)
				a := uint8((x*31 + y*17 + 256) % 256)
				src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = a/2, a/3, a/4, a
			}
		}
		for _, deviation := range [][2]float64{{0.7, 0}, {0, 1.3}, {0.8, 1.7}} {
			got, tmp := image.NewRGBA(bounds), image.NewRGBA(bounds)
			gaussianBlurRGBA(got, tmp, src, deviation[0], deviation[1])
			want := gaussianBlurReference(src, deviation[0], deviation[1])
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("optimized blur differs from reference for size %v and deviation %v", size, deviation)
			}
		}
	}
}

func gaussianBlurReference(src *image.RGBA, sx, sy float64) *image.RGBA {
	bounds := src.Bounds()
	tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	horizontal, vertical := gaussianKernel(sx), gaussianKernel(sy)
	rx, ry := len(horizontal)/2, len(vertical)/2
	for y := 0; y < bounds.Dy(); y++ {
		sr, dr := src.PixOffset(bounds.Min.X, bounds.Min.Y+y), tmp.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		for x := 0; x < bounds.Dx(); x++ {
			var sums [4]float64
			for k, weight := range horizontal {
				sx := x+k-rx
				if sx < 0 || sx >= bounds.Dx() { continue }
				i := sr+sx*4
				for c := 0; c < 4; c++ { sums[c] += float64(src.Pix[i+c])*weight }
			}
			writeBlurPixel(tmp.Pix, dr+x*4, sums)
		}
	}
	for y := 0; y < bounds.Dy(); y++ {
		dr := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		for x := 0; x < bounds.Dx(); x++ {
			var sums [4]float64
			for k, weight := range vertical {
				sy := y+k-ry
				if sy < 0 || sy >= bounds.Dy() { continue }
				i := tmp.PixOffset(bounds.Min.X+x, bounds.Min.Y+sy)
				for c := 0; c < 4; c++ { sums[c] += float64(tmp.Pix[i+c])*weight }
			}
			writeBlurPixel(dst.Pix, dr+x*4, sums)
		}
	}
	return dst
}

func BenchmarkGaussianBlurRGBA(b *testing.B) {
	for _, size := range []int{128, 512} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			bounds := image.Rect(0, 0, size, size)
			src, tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
			for i := 3; i < len(src.Pix); i += 4 {
				src.Pix[i] = 255
				src.Pix[i-3], src.Pix[i-2], src.Pix[i-1] = 80, 140, 220
			}
			b.SetBytes(int64(size * size * 4))
			b.ResetTimer()
			for i := 0; i < b.N; i++ { gaussianBlurRGBA(dst, tmp, src, 2.5, 1.75) }
		})
	}
}


func TestOffsetRGBAHandlesPartiallyOverlappingBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	src := image.NewRGBA(image.Rect(1, 0, 4, 2))
	src.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{G: 255, A: 255})

	offsetRGBA(dst, src, 0, 0)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside source bounds = %#v, want transparent", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first overlapping pixel = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(2, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("second overlapping pixel = %#v, want opaque green", got)
	}
}


func TestOffsetRGBAUsesDestinationBoundsAfterTranslation(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src := image.NewRGBA(image.Rect(1, 0, 3, 2))
	src.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{R: 255, A: 255})

	// A positive X offset moves source pixels into destination coordinates
	// that are outside the source's original bounds.
	offsetRGBA(dst, src, 1, 0)

	if got := dst.RGBAAt(2, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("translated first pixel = %#v, want opaque blue", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("translated second pixel = %#v, want opaque red", got)
	}
}


func TestOffsetRGBARejectsExtremeIntegerOffsetsWithoutWrapping(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i-3], src.Pix[i] = 255, 255
	}
	for _, offset := range [][2]int{{minInt, 0}, {maxInt, 0}, {0, minInt}, {0, maxInt}} {
		clear(dst.Pix)
		offsetRGBA(dst, src, offset[0], offset[1])
		for i, value := range dst.Pix {
			if value != 0 {
				t.Fatalf("offset %v wrote destination byte %d = %d; expected transparent output", offset, i, value)
			}
		}
	}
}


func TestOffsetRGBAFloatRejectsNonFiniteAndExtremeCoordinates(t *testing.T) {
	bounds := image.Rect(-2, 3, 2, 7)
	src := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = 80, 40, 20, 255
	}
	for _, offset := range [][2]float64{
		{math.MaxFloat64, 0}, {-math.MaxFloat64, 0},
		{0, math.MaxFloat64}, {0, -math.MaxFloat64},
		{math.Inf(1), 0}, {0, math.Inf(-1)},
		{math.NaN(), 0}, {0, math.NaN()},
	} {
		clear(dst.Pix)
		offsetRGBAFloat(dst, src, offset[0], offset[1])
		for i, value := range dst.Pix {
			if value != 0 {
				t.Fatalf("offset %v wrote destination byte %d = %d; want transparent output", offset, i, value)
			}
		}
	}
}


func TestSampleFilterBilinearRejectsExtremeCoordinates(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i-3], src.Pix[i] = 200, 255
	}
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	coordinates := [][2]float64{
		{math.MaxFloat64, 0}, {-math.MaxFloat64, 0},
		{0, math.MaxFloat64}, {0, -math.MaxFloat64},
		{math.Inf(1), 0}, {0, math.Inf(-1)},
		{math.NaN(), 0}, {0, math.NaN()},
		{float64(maxInt), 0}, {float64(minInt), 0},
	}
	for _, point := range coordinates {
		clear(dst.Pix)
		sampleFilterBilinear(dst, 0, 0, src, point[0], point[1])
		for i, value := range dst.Pix {
			if value != 0 {
				t.Fatalf("sample at %v wrote destination byte %d = %d; want transparent output", point, i, value)
			}
		}
	}
}


func TestSampleFilterBilinearInterpolatesTransparentImageFringe(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))

	tests := []struct {
		name string
		x    float64
		want color.RGBA
	}{
		{name: "left half-pixel fringe", x: -0.5, want: color.RGBA{R: 128, A: 128}},
		{name: "between source pixels", x: 0.5, want: color.RGBA{R: 128, G: 128, A: 255}},
		{name: "right half-pixel fringe", x: 1.5, want: color.RGBA{G: 128, A: 128}},
		{name: "outside left fringe", x: -1, want: color.RGBA{}},
		{name: "outside right fringe", x: 2, want: color.RGBA{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clear(dst.Pix)
			sampleFilterBilinear(dst, 0, 0, src, test.x, 0)
			if got := dst.RGBAAt(0, 0); got != test.want {
				t.Fatalf("sample at x=%v = %#v, want %#v", test.x, got, test.want)
			}
		})
	}
}

func TestSampleFilterBilinearKeepsPremultipliedChannels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 64, A: 64})
	src.SetRGBA(1, 0, color.RGBA{B: 192, A: 192})
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))

	sampleFilterBilinear(dst, 0, 0, src, 0.5, 0)
	got := dst.RGBAAt(0, 0)
	if got != (color.RGBA{R: 32, B: 96, A: 128}) {
		t.Fatalf("interpolated premultiplied pixel = %#v, want {R:32 B:96 A:128}", got)
	}
	if got.R > got.A || got.G > got.A || got.B > got.A {
		t.Fatalf("interpolated pixel is not premultiplied: %#v", got)
	}
}


func TestFilterColorInterpolationResolution(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		filter    *svgNode
		want      string
		wantErr   bool
	}{
		{name: "SVG default is linearRGB", want: "linearRGB"},
		{name: "filter level sRGB", filter: &svgNode{attrs: map[string]string{"color-interpolation-filters": "sRGB"}}, want: "sRGB"},
		{name: "primitive overrides filter", primitive: &svgNode{attrs: map[string]string{"color-interpolation-filters": "linearRGB"}}, filter: &svgNode{attrs: map[string]string{"color-interpolation-filters": "sRGB"}}, want: "linearRGB"},
		{name: "inherit falls back to filter", primitive: &svgNode{attrs: map[string]string{"color-interpolation-filters": "inherit"}}, filter: &svgNode{attrs: map[string]string{"color-interpolation-filters": "sRGB"}}, want: "sRGB"},
		{name: "invalid primitive value", primitive: &svgNode{attrs: map[string]string{"color-interpolation-filters": "display-p3"}}, wantErr: true},
		{name: "invalid filter value", filter: &svgNode{attrs: map[string]string{"color-interpolation-filters": "display-p3"}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := filterColorInterpolation(test.primitive, test.filter)
			if (err != nil) != test.wantErr {
				t.Fatalf("filterColorInterpolation() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("filterColorInterpolation() = %q, want %q", got, test.want)
			}
		})
	}
}
