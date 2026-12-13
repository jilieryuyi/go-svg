package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestFloatStrokePolygonUnionsRejectNonFiniteVertices(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	invalid := [][]pathPoint{{
		{x: 0, y: 0}, {x: 4, y: 0}, {x: 4, y: 4},
		{x: math.NaN(), y: 4}, {x: 0, y: 4},
	}}
	calls := 0
	sample := func(_, _ float64) color.Color {
		calls++
		return color.White
	}

	fillFloatPolygonUnion(dst, invalid, color.White)
	fillFloatPolygonUnionPaint(dst, invalid, sample)
	if calls != 0 {
		t.Fatalf("paint sampler called %d times for polygon with NaN vertex, want 0", calls)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if got := dst.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("invalid polygon painted pixel (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func TestFloatStrokePolygonUnionsHandleExtremeCoordinates(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	extreme := [][]pathPoint{{
		{x: -1e300, y: -1e300},
		{x: 1e300, y: -1e300},
		{x: 1e300, y: 1e300},
		{x: -1e300, y: 1e300},
	}}
	fillFloatPolygonUnion(dst, extreme, color.White)
	if got := dst.RGBAAt(1, 1); got.A == 0 {
		t.Fatalf("extreme polygon should cover destination interior, got %#v", got)
	}
}
