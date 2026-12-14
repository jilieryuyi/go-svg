package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// FuzzBilinearImageColorNonZeroBounds checks that sampler coordinates remain
// relative to the source image while image.Image coordinates include Bounds.Min.
func FuzzBilinearImageColorNonZeroBounds(f *testing.F) {
	f.Add([]byte{2, 3, 5, 7, 11, 13, 17, 19})
	f.Add([]byte{1, 1, 255, 0, 128, 64})
	f.Add([]byte{8, 7, 0, 255, 32, 192})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			t.Skip()
		}

		width := int(data[0]%8) + 1
		height := int(data[1]%8) + 1
		originX := int(data[0]%31) - 15
		originY := int(data[1]%31) - 15
		src := image.NewNRGBA(image.Rect(originX, originY, originX+width, originY+height))

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				i := (2 + (y*width+x)*4) % len(data)
				pixel := color.NRGBA{
					R: data[i],
					G: data[(i+1)%len(data)],
					B: data[(i+2)%len(data)],
					A: 255,
				}
				src.SetNRGBA(originX+x, originY+y, pixel)
			}
		}

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				got := bilinearImageColor(src, float64(x), float64(y))
				gr, gg, gb, ga := got.RGBA()
				wr, wg, wb, wa := src.At(originX+x, originY+y).RGBA()
				// The sampler returns 8-bit color.RGBA values, so allow one
				// 8-bit quantization step when comparing 16-bit RGBA channels.
				for _, channel := range [][2]uint32{{gr, wr}, {gg, wg}, {gb, wb}, {ga, wa}} {
					diff := int64(channel[0]) - int64(channel[1])
					if diff < 0 {
						diff = -diff
					}
					if diff > 257 {
						t.Fatalf("sample at (%d,%d) with bounds %v differs by %d: got %#v, want RGBA(%d,%d,%d,%d)", x, y, src.Bounds(), diff, got, wr, wg, wb, wa)
					}
				}
			}
		}

		// Exercise interpolation and edge clamping between and beyond pixels.
		for _, point := range [][2]float64{
			{-0.75, -0.25},
			{0.25, 0.75},
			{float64(width) - 0.5, float64(height) - 0.5},
			{float64(width) + 2.5, float64(height) + 1.5},
		} {
			if got := bilinearImageColor(src, point[0], point[1]); got == nil {
				t.Fatalf("sampler returned nil at (%v,%v)", point[0], point[1])
			}
		}
	})
}
