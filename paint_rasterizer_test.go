package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestRasterizeFloatPaintFillsInterior(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	red := color.RGBA{R: 255, A: 255}

	rasterizeFloatPaint(dst, [][]pathPoint{{
		{x: 1, y: 1},
		{x: 3, y: 1},
		{x: 3, y: 3},
		{x: 1, y: 3},
	}}, "nonzero", func(_, _ float64) color.Color {
		return red
	})

	if got := dst.RGBAAt(1, 1); got != red {
		t.Fatalf("interior pixel = %#v, want %#v", got, red)
	}
	if got := dst.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("exterior pixel alpha = %d, want 0", got.A)
	}
}

func TestRasterizeFloatPaintHonorsEvenOddHoles(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 6, 6))
	blue := color.RGBA{B: 255, A: 255}
	paths := [][]pathPoint{
		{{x: 0, y: 0}, {x: 6, y: 0}, {x: 6, y: 6}, {x: 0, y: 6}},
		{{x: 2, y: 2}, {x: 4, y: 2}, {x: 4, y: 4}, {x: 2, y: 4}},
	}

	rasterizeFloatPaint(dst, paths, "evenodd", func(_, _ float64) color.Color {
		return blue
	})

	if got := dst.RGBAAt(1, 1); got != blue {
		t.Fatalf("outer region pixel = %#v, want %#v", got, blue)
	}
	if got := dst.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("hole pixel alpha = %d, want 0", got.A)
	}
}

func TestRasterizeFloatPaintClipsToDestinationBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(2, 2, 4, 4))
	green := color.RGBA{G: 255, A: 255}
	paths := [][]pathPoint{{
		{x: -10, y: -10},
		{x: 10, y: -10},
		{x: 10, y: 10},
		{x: -10, y: 10},
	}}

	rasterizeFloatPaint(dst, paths, "nonzero", func(_, _ float64) color.Color {
		return green
	})

	if got := dst.RGBAAt(2, 2); got != green {
		t.Fatalf("clipped interior pixel = %#v, want %#v", got, green)
	}
}

func TestRasterizeFloatPaintHandlesExtremeAndNonFiniteBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	calls := 0
	sample := func(_, _ float64) color.Color {
		calls++
		return color.White
	}
	for _, points := range [][]pathPoint{
		{{x: 1e300, y: 1e300}, {x: 1e300 + 1e290, y: 1e300}, {x: 1e300, y: 1e300 + 1e290}},
		{{x: 0, y: 0}, {x: 2, y: 0}, {x: math.NaN(), y: 2}},
		{{x: 0, y: 0}, {x: 2, y: 0}, {x: math.Inf(1), y: 2}},
	} {
		rasterizeFloatPaint(dst, [][]pathPoint{points}, "nonzero", sample)
	}
	if calls != 0 {
		t.Fatalf("sample called %d times for invalid or off-canvas geometry, want 0", calls)
	}
}

func TestRasterizeFloatPaintHandlesExtremeCrossingEdges(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	paths := [][]pathPoint{{
		{x: -1e300, y: -1e300},
		{x: 1e300, y: -1e300},
		{x: 1e300, y: 1e300},
		{x: -1e300, y: 1e300},
	}}
	rasterizeFloatPaint(dst, paths, "nonzero", func(_, _ float64) color.Color {
		return white
	})
	if got := dst.RGBAAt(1, 1); got != white {
		t.Fatalf("interior pixel with extreme crossing edges = %#v, want %#v", got, white)
	}
}
