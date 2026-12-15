package svg2image

import (
	"math"
	"testing"
)

func TestStitchedTurbulenceFrequencyUsesIntegerTilePeriods(t *testing.T) {
	tests := []struct {
		name    string
		freq    float64
		extent  int
		want    float64
	}{
		{name: "round down", freq: 0.21, extent: 10, want: 0.2},
		{name: "relative threshold chooses upper frequency", freq: 0.247, extent: 10, want: 0.3},
		{name: "round up", freq: 0.29, extent: 10, want: 0.3},
		{name: "minimum one cycle", freq: 0.001, extent: 10, want: 0.1},
		{name: "zero frequency", freq: 0, extent: 10, want: 0},
		{name: "empty extent", freq: 0.25, extent: 0, want: 0.25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stitchedTurbulenceFrequency(tt.freq, tt.extent)
			if math.Abs(got-tt.want) > 1e-12 {
				t.Fatalf("stitchedTurbulenceFrequency(%v, %d) = %.15g, want %.15g", tt.freq, tt.extent, got, tt.want)
			}
		})
	}
}

func TestTurbulenceNoiseRepeatsAtStitchedTilePeriod(t *testing.T) {
	const periodX, periodY = 13, 9
	permutation := turbulencePermutation(37)
	points := []struct{ x, y float64 }{
		{0.125, 0.75},
		{2.5, 4.25},
		{-3.75, -1.5},
		{12.875, 8.625},
	}
	for _, point := range points {
		want := turbulenceNoise(point.x, point.y, &permutation, periodX, periodY)
		for _, offset := range [][2]float64{
			{periodX, 0},
			{-periodX, 0},
			{0, periodY},
			{0, -periodY},
			{periodX, periodY},
			{-periodX, -periodY},
		} {
			got := turbulenceNoise(point.x+offset[0], point.y+offset[1], &permutation, periodX, periodY)
			if math.Abs(got-want) > 1e-12 {
				t.Fatalf("noise at (%v,%v) changed after tile offset (%v,%v): got %.15g, want %.15g",
					point.x, point.y, offset[0], offset[1], got, want)
			}
		}
	}
}

func TestStitchedTurbulenceFrequencyKeepsEveryOctavePeriodic(t *testing.T) {
	const extent = 37
	base := stitchedTurbulenceFrequency(0.117, extent)
	permutation := turbulencePermutation(91)
	frequency := base
	for octave := 0; octave < 6; octave++ {
		period := int(math.Round(frequency * extent))
		if period < 1 {
			t.Fatalf("octave %d has invalid period %d", octave, period)
		}
		x, y := 3.375*frequency, -2.125*frequency
		want := turbulenceNoise(x, y, &permutation, period, period)
		got := turbulenceNoise(x+float64(extent)*frequency, y, &permutation, period, period)
		if math.Abs(got-want) > 1e-12 {
			t.Fatalf("octave %d is not periodic: got %.15g, want %.15g (period %d)",
				octave, got, want, period)
		}
		frequency *= 2
	}
}
