package svg2image

import "testing"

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
				deque := make([]int, length)
				morphologyLineWithDeque(got, src, radius, dilate, deque)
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
