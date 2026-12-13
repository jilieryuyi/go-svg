package svg2image

import (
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
				name := "erode"
				if dilate {
					name = "dilate"
				}
				t.Run(name+"/length="+itoaMorphology(length)+"/radius="+itoaMorphology(radius), func(t *testing.T) {
					got := make([]uint8, length)
					deque := make([]int, 0, length)
					morphologyLineWithDeque(got, src, radius, dilate, deque)
					want := morphologyLineReference(src, radius, dilate)
					for i := range want {
						if got[i] != want[i] {
							t.Fatalf("output[%d] = %d, want %d (src=%v radius=%d dilate=%t)", i, got[i], want[i], src, radius, dilate)
						}
					}
				})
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

func itoaMorphology(value int) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for value > 0 {
		i--
		digits[i] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[i:])
}
