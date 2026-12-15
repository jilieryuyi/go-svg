package svg2image

import (
	"fmt"
	"image"
	"testing"
)

func TestBlendSeparableChannelW3CFormulas(t *testing.T) {
	tests := []struct {
		mode          string
		backdrop      float64
		source        float64
		want          float64
	}{
		{"color-dodge", 0.25, 0.75, 1},
		{"color-dodge", 0, 0.4, 0},
		{"color-dodge", 0.4, 1, 1},
		{"color-burn", 0.75, 0.25, 0},
		{"color-burn", 1, 0.4, 1},
		{"color-burn", 0.4, 0, 0},
		{"hard-light", 0.4, 0.25, 0.2},
		{"overlay", 0.4, 0.25, 0.2},
		{"overlay", 0.75, 0.25, 0.625},
		{"hard-light", 0.4, 0.75, 0.7},
		{"overlay", 0.4, 0.75, 0.6},
		{"soft-light", 0.25, 0.75, 0.375},
		{"soft-light", 0.5, 0.25, 0.375},
		{"difference", 0.7, 0.2, 0.5},
		{"exclusion", 0.2, 0.3, 0.38},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s/backdrop=%g/source=%g", tc.mode, tc.backdrop, tc.source), func(t *testing.T) {
			if got := blendSeparableChannel(tc.backdrop, tc.source, tc.mode); got < tc.want-1e-12 || got > tc.want+1e-12 {
				t.Fatalf("blendSeparableChannel(%g, %g, %q) = %.12f, want %.12f", tc.backdrop, tc.source, tc.mode, got, tc.want)
			}
		})
	}
}

func TestBlendSeparableChannelReturnsNormalizedResults(t *testing.T) {
	for _, tc := range []struct {
		mode string
		cb   float64
		cs   float64
		want float64
	}{
		{"color-dodge", 0.5, 0.75, 1},
		{"color-burn", 0.5, 0.25, 0},
		{"difference", 0.25, 0.75, 0.5},
		{"exclusion", 1, 1, 0},
	} {
		if got := blendSeparableChannel(tc.cb, tc.cs, tc.mode); got != tc.want {
			t.Errorf("%s(%g,%g) = %g, want %g", tc.mode, tc.cb, tc.cs, got, tc.want)
		}
	}
}

func TestBlendFilterSurfacesNewModesPreservePremultipliedBounds(t *testing.T) {
	modes := []string{"color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay"}
	samples := [][2][4]uint8{
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{0, 0, 0, 0}, {20, 40, 60, 96}},
		{{255, 0, 0, 255}, {0, 0, 0, 0}},
		{{0, 128, 0, 128}, {32, 16, 64, 128}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(a.Pix, sample[0][:])
				copy(b.Pix, sample[1][:])
				blendFilterSurfaces(dst, a, b, mode)
				if dst.Pix[0] > dst.Pix[3] || dst.Pix[1] > dst.Pix[3] || dst.Pix[2] > dst.Pix[3] {
					t.Errorf("sample %d produced invalid premultiplied pixel %v", i, dst.Pix)
				}
			}
		})
	}
}
