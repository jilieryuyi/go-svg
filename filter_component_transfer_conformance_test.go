package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestComponentTransferTableInterpolationEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "table", values: []float64{0, 0.25, 1}}
	tests := []struct {
		input, want float64
	}{
		{0, 0},
		{0.25, 0.125},
		{0.5, 0.25},
		{0.75, 0.625},
		{1, 1},
	}
	for _, test := range tests {
		if got := fn.apply(test.input); got != test.want {
			t.Errorf("table(%v) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestComponentTransferDiscreteBinsAndEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "discrete", values: []float64{0, 0.25, 0.75, 1}}
	tests := []struct {
		name string
		input, want float64
	}{
		{"lower endpoint", 0, 0},
		{"just below first boundary", math.Nextafter(0.25, 0), 0},
		{"first boundary", 0.25, 0.25},
		{"middle of second bin", 0.375, 0.25},
		{"second boundary", 0.5, 0.75},
		{"third boundary", 0.75, 1},
		{"upper endpoint", 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fn.apply(test.input); got != test.want {
				t.Fatalf("discrete(%v) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestComponentTransferEmptyAndSingleEntryTables(t *testing.T) {
	empty := componentTransferFunction{kind: "table"}
	if got := empty.apply(0.375); got != 0.375 {
		t.Fatalf("empty table(0.375) = %v, want identity 0.375", got)
	}
	single := componentTransferFunction{kind: "table", values: []float64{0.625}}
	for _, input := range []float64{0, 0.375, 1} {
		if got := single.apply(input); got != 0.625 {
			t.Errorf("single-entry table(%v) = %v, want 0.625", input, got)
		}
	}
}

func TestFilterByteRoundsAtHalfByteBoundaries(t *testing.T) {
	tests := []struct {
		input float64
		want uint8
	}{
		{-1, 0},
		{0, 0},
		{0.499999, 0},
		{0.5, 1},
		{1.499999, 1},
		{1.5, 2},
		{127.5, 128},
		{254.499999, 254},
		{254.5, 255},
		{255, 255},
		{256, 255},
		{math.Inf(1), 255},
		{math.Inf(-1), 0},
		{math.NaN(), 0},
	}
	for _, test := range tests {
		if got := filterByte(test.input); got != test.want {
			t.Errorf("filterByte(%v) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestApplyComponentTransferNearTransparentPremultipliedPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(7, 11, 9, 12))
	first := src.PixOffset(7, 11)
	src.Pix[first], src.Pix[first+3] = 1, 1
	second := src.PixOffset(8, 11)
	src.Pix[second], src.Pix[second+3] = 1, 2

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for _, point := range []image.Point{{7, 11}, {8, 11}} {
		got := dst.Pix[dst.PixOffset(point.X, point.Y):]
		want := src.Pix[src.PixOffset(point.X, point.Y):]
		for channel := 0; channel < 4; channel++ {
			if got[channel] != want[channel] {
				t.Errorf("identity transfer at %v channel %d = %d, want %d", point, channel, got[channel], want[channel])
			}
		}
	}

	// A half-alpha transfer must operate on straight RGB, then premultiply
	// once using the transferred alpha. At byte precision 0.5 rounds to 128.
	functions[3] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0.5}
	applyComponentTransfer(dst, src, functions)
	got := dst.Pix[dst.PixOffset(7, 11):]
	if got[0] != 128 || got[3] != 128 {
		t.Fatalf("near-transparent half-alpha pixel = %v, want red=128 alpha=128", got[:4])
	}
	if got[0] > got[3] {
		t.Fatalf("premultiplied invariant violated: %v", got[:4])
	}
}
