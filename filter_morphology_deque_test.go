package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestMorphologyLineWithDequeMatchesReference(t *testing.T) {
	for length := 0; length <= 64; length++ {
		src := make([]uint8, length)
		for i := range src {
			// Include plateaus, alternating extrema, and non-monotonic runs.
			src[i] = uint8((i*i*37 + i*61 + length*13) % 256)
		}

		for radius := 0; radius <= length+2; radius++ {
			for _, dilate := range []bool{false, true} {
				got := make([]uint8, length)
				morphologyLine(got, src, radius, dilate)
				want := morphologyLineReference(src, radius, dilate)
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("dilate=%t length=%d radius=%d output[%d]=%d, want %d (src=%v)",
							dilate, length, radius, i, got[i], want[i], src)
					}
				}
			}
		}
	}
}

func morphologyLineReference(src []uint8, radius int, dilate bool) []uint8 {
	dst := make([]uint8, len(src))
	for i := range dst {
		left, right := i-radius, i+radius
		if left < 0 {
			left = 0
		}
		if right >= len(src) {
			right = len(src)-1
		}
		if !dilate && (i-radius < 0 || i+radius >= len(src)) {
			dst[i] = 0
			continue
		}
		if left > right {
			continue
		}
		value := src[left]
		for j := left+1; j <= right; j++ {
			if (dilate && src[j] > value) || (!dilate && src[j] < value) {
				value = src[j]
			}
		}
		dst[i] = value
	}
	return dst
}


func TestMorphologyRGBAOneAxisMatchesTwoPassReference(t *testing.T) {
	bounds := image.Rect(-3, 5, 6, 12)
	src := image.NewRGBA(bounds)
	for i := range src.Pix {
		src.Pix[i] = uint8((i*47 + i/3*19 + 23) % 256)
	}
	for _, test := range []struct {
		name                 string
		radiusX, radiusY     int
	}{
		{name: "zero radii", radiusX: 0, radiusY: 0},
		{name: "vertical only", radiusX: 0, radiusY: 2},
		{name: "horizontal only", radiusX: 3, radiusY: 0},
	} {
		for _, dilate := range []bool{false, true} {
			t.Run(test.name, func(t *testing.T) {
				want, tmp := image.NewRGBA(bounds), image.NewRGBA(bounds)
				morphologyRGBA(want, tmp, src, test.radiusX, test.radiusY, dilate)

				got := image.NewRGBA(bounds)
				switch {
				case test.radiusX == 0 && test.radiusY == 0:
					copyFilterSurface(got, src)
				case test.radiusX == 0 || test.radiusY == 0:
					morphologyRGBAOneAxis(got, src, max(test.radiusX, test.radiusY), test.radiusX != 0, dilate)
				}
				if !bytes.Equal(got.Pix, want.Pix) {
					t.Fatalf("optimized morphology differs from two-pass reference (radii=%d,%d dilate=%v)", test.radiusX, test.radiusY, dilate)
				}
			})
		}
	}
}
