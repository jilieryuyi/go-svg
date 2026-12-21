package svg2image

import (
	"image"
	"math"
	"image/color"
	"testing"
)

func TestConvolveSampleRGBAEdgeModesCoverEveryBoundary(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{
				R: uint8(20 + (x-bounds.Min.X)*30),
				G: uint8(40 + (y-bounds.Min.Y)*50),
				B: uint8(10 + (x-bounds.Min.X)*10 + (y-bounds.Min.Y)*5),
				A: 255,
			})
		}
	}

	tests := []struct {
		name string
		x, y float64
		mode string
		want color.RGBA
	}{
		{name: "none left", x: -3, y: 4, mode: "none", want: color.RGBA{}},
		{name: "duplicate left", x: -3, y: 4, mode: "duplicate", want: color.RGBA{R: 20, G: 90, B: 15, A: 255}},
		{name: "wrap left", x: -3, y: 4, mode: "wrap", want: color.RGBA{R: 80, G: 90, B: 35, A: 255}},
		{name: "mirror left", x: -3, y: 4, mode: "mirror", want: color.RGBA{R: 20, G: 90, B: 15, A: 255}},
		{name: "none right", x: 1, y: 4, mode: "none", want: color.RGBA{}},
		{name: "duplicate right", x: 1, y: 4, mode: "duplicate", want: color.RGBA{R: 80, G: 90, B: 35, A: 255}},
		{name: "wrap right", x: 1, y: 4, mode: "wrap", want: color.RGBA{R: 20, G: 90, B: 15, A: 255}},
		{name: "mirror right", x: 1, y: 4, mode: "mirror", want: color.RGBA{R: 80, G: 90, B: 35, A: 255}},
		{name: "none top", x: -1, y: 2, mode: "none", want: color.RGBA{}},
		{name: "duplicate top", x: -1, y: 2, mode: "duplicate", want: color.RGBA{R: 50, G: 40, B: 20, A: 255}},
		{name: "wrap top", x: -1, y: 2, mode: "wrap", want: color.RGBA{R: 50, G: 90, B: 25, A: 255}},
		{name: "mirror top", x: -1, y: 2, mode: "mirror", want: color.RGBA{R: 50, G: 40, B: 20, A: 255}},
		{name: "none bottom", x: -1, y: 5, mode: "none", want: color.RGBA{}},
		{name: "duplicate bottom", x: -1, y: 5, mode: "duplicate", want: color.RGBA{R: 50, G: 90, B: 25, A: 255}},
		{name: "wrap bottom", x: -1, y: 5, mode: "wrap", want: color.RGBA{R: 50, G: 40, B: 20, A: 255}},
		{name: "mirror bottom", x: -1, y: 5, mode: "mirror", want: color.RGBA{R: 50, G: 90, B: 25, A: 255}},
		{name: "none corner", x: -3, y: 2, mode: "none", want: color.RGBA{}},
		{name: "duplicate corner", x: -3, y: 2, mode: "duplicate", want: color.RGBA{R: 20, G: 40, B: 10, A: 255}},
		{name: "wrap corner", x: -3, y: 2, mode: "wrap", want: color.RGBA{R: 80, G: 90, B: 35, A: 255}},
		{name: "mirror corner", x: -3, y: 2, mode: "mirror", want: color.RGBA{R: 20, G: 40, B: 10, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convolveSampleRGBA(src, tt.x, tt.y, tt.mode, false)
			want := [4]float64{float64(tt.want.R), float64(tt.want.G), float64(tt.want.B), float64(tt.want.A)}
			if got != want {
				t.Fatalf("convolveSampleRGBA(%v, %v, %q) = %v, want %v", tt.x, tt.y, tt.mode, got, want)
			}
		})
	}
}

func TestConvolveSampleRGBAEdgeModesOnSinglePixelAxis(t *testing.T) {
	bounds := image.Rect(-4, 7, -3, 9)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-4, 7, color.RGBA{R: 30, G: 60, B: 90, A: 120})
	src.SetRGBA(-4, 8, color.RGBA{R: 50, G: 80, B: 110, A: 160})

	for _, mode := range []string{"duplicate", "wrap", "mirror"} {
		t.Run(mode, func(t *testing.T) {
			got := convolveSampleRGBA(src, -100, 7, mode, false)
			want := [4]float64{30, 60, 90, 120}
			if got != want {
				t.Fatalf("single-pixel X axis sample with %q = %v, want %v", mode, got, want)
			}
		})
	}
}


func TestConvolveSampleRGBAFractionalBilinearAtLeftAndRightEdges(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	values := [][]uint8{{10, 20, 30}, {40, 50, 60}}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: values[y-bounds.Min.Y][x-bounds.Min.X], A: 255})
		}
	}

	tests := []struct {
		name string
		x float64
		mode string
		want float64
	}{
		{name: "left none", x: -2.5, mode: "none", want: 12.5},
		{name: "left duplicate", x: -2.5, mode: "duplicate", want: 25},
		{name: "left wrap", x: -2.5, mode: "wrap", want: 35},
		{name: "left mirror", x: -2.5, mode: "mirror", want: 25},
		{name: "right none", x: 0.5, mode: "none", want: 22.5},
		{name: "right duplicate", x: 0.5, mode: "duplicate", want: 45},
		{name: "right wrap", x: 0.5, mode: "wrap", want: 35},
		{name: "right mirror", x: 0.5, mode: "mirror", want: 45},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convolveSampleRGBA(src, tt.x, 3.5, tt.mode, false)
			if math.Abs(got[0]-tt.want) > 1e-9 || got[3] < 0 || got[3] > 255 {
				t.Fatalf("fractional edge sample at x=%g mode=%q = %v, want red=%g and valid alpha", tt.x, tt.mode, got, tt.want)
			}
		})
	}
}


func TestConvolveSampleRGBAFractionalTopBottomAndCornerEdges(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	values := [][]uint8{{10, 20, 30}, {40, 50, 60}}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: values[y-bounds.Min.Y][x-bounds.Min.X], A: 255})
		}
	}

	tests := []struct {
		name string
		x, y float64
		mode string
		want float64
	}{
		{name: "top none", x: -1.5, y: 2.5, mode: "none", want: 7.5},
		{name: "top duplicate", x: -1.5, y: 2.5, mode: "duplicate", want: 15},
		{name: "top wrap", x: -1.5, y: 2.5, mode: "wrap", want: 30},
		{name: "top mirror", x: -1.5, y: 2.5, mode: "mirror", want: 15},
		{name: "bottom none", x: -1.5, y: 4.5, mode: "none", want: 22.5},
		{name: "bottom duplicate", x: -1.5, y: 4.5, mode: "duplicate", want: 45},
		{name: "bottom wrap", x: -1.5, y: 4.5, mode: "wrap", want: 30},
		{name: "bottom mirror", x: -1.5, y: 4.5, mode: "mirror", want: 45},
		{name: "top-left none", x: -2.5, y: 2.5, mode: "none", want: 2.5},
		{name: "top-left duplicate", x: -2.5, y: 2.5, mode: "duplicate", want: 10},
		{name: "top-left wrap", x: -2.5, y: 2.5, mode: "wrap", want: 35},
		{name: "top-left mirror", x: -2.5, y: 2.5, mode: "mirror", want: 10},
		{name: "bottom-right none", x: 0.5, y: 4.5, mode: "none", want: 15},
		{name: "bottom-right duplicate", x: 0.5, y: 4.5, mode: "duplicate", want: 60},
		{name: "bottom-right wrap", x: 0.5, y: 4.5, mode: "wrap", want: 35},
		{name: "bottom-right mirror", x: 0.5, y: 4.5, mode: "mirror", want: 60},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convolveSampleRGBA(src, tt.x, tt.y, tt.mode, false)
			if math.Abs(got[0]-tt.want) > 1e-9 || got[3] < 0 || got[3] > 255 {
				t.Fatalf("fractional sample at (%g,%g) mode=%q = %v, want red=%g and valid alpha",
					tt.x, tt.y, tt.mode, got, tt.want)
			}
		})
	}
}


func TestConvolveSampleRGBAFractionalInterpolationUsesPremultipliedColor(t *testing.T) {
	bounds := image.Rect(-2, 0, 0, 1)
	src := image.NewRGBA(bounds)
	src.Set(-2, 0, color.NRGBA{R: 255, A: 0})
	src.Set(-1, 0, color.NRGBA{B: 255, A: 128})

	straightSample := convolveSampleRGBA(src, -1.5, 0, "none", true)
	premultipliedSample := convolveSampleRGBA(src, -1.5, 0, "none", false)

	if straightSample != [4]float64{0, 0, 127.5, 64} {
		t.Fatalf("preserveAlpha sample = %v, want straight blue 127.5 and alpha 64", straightSample)
	}
	if premultipliedSample != [4]float64{0, 0, 64, 64} {
		t.Fatalf("premultiplied sample = %v, want premultiplied blue 64 and alpha 64", premultipliedSample)
	}
}


func TestConvolveSampleRGBARejectsInvalidAndUnrepresentableCoordinates(t *testing.T) {
	src := image.NewRGBA(image.Rect(-2, 3, 1, 5))
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 40, B: 60, A: 255})
	invalid := []struct {
		name string
		x, y float64
	}{
		{name: "NaN X", x: math.NaN(), y: 3},
		{name: "positive infinity X", x: math.Inf(1), y: 3},
		{name: "negative infinity Y", x: -2, y: math.Inf(-1)},
		{name: "coordinate above integer range", x: float64(int(^uint(0)>>1)), y: 3},
		{name: "coordinate below integer range", x: float64(-int(^uint(0)>>1)), y: 3},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got := convolveSampleRGBA(src, tc.x, tc.y, "duplicate", false); got != [4]float64{} {
				t.Fatalf("invalid coordinate sample = %v, want transparent zero", got)
			}
		})
	}

	empty := image.NewRGBA(image.Rectangle{})
	if got := convolveSampleRGBA(empty, -2, 3, "wrap", false); got != [4]float64{} {
		t.Fatalf("empty source sample = %v, want transparent zero", got)
	}
}
