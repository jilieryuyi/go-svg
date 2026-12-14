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
					A: data[(i+3)%len(data)],
				}
				src.SetNRGBA(originX+x, originY+y, pixel)
			}
		}

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				got := color.NRGBAModel.Convert(bilinearImageColor(src, float64(x), float64(y))).(color.NRGBA)
				want := src.NRGBAAt(originX+x, originY+y)
				if got != want {
					t.Fatalf("sample at (%d,%d) with bounds %v = %#v, want %#v", x, y, src.Bounds(), got, want)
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
			got := bilinearImageColor(src, point[0], point[1])
			if got == nil {
				t.Fatalf("sampler returned nil at (%v,%v)", point[0], point[1])
			}
			r, g, b, a := got.RGBA()
			if r > 0xffff || g > 0xffff || b > 0xffff || a > 0xffff {
				t.Fatalf("sampler returned out-of-range channel at (%v,%v)", point[0], point[1])
			}
		}
	})
}
