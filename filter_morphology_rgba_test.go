package svg2image

import (
	"image"
	"testing"
)

func TestMorphologyRGBAWithOffsetBoundsMatchesReference(t *testing.T) {
	bounds := image.Rect(-3, 2, 5, 8)
	for _, dilate := range []bool{false, true} {
		for _, radii := range [][2]int{{0, 0}, {1, 0}, {0, 2}, {1, 2}, {4, 5}} {
			src := morphologyTestSubImage(bounds, 3)
			tmp := morphologyTestSubImage(bounds, 7)
			dst := morphologyTestSubImage(bounds, 5)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					i := src.PixOffset(x, y)
					for ch := 0; ch < 4; ch++ {
						src.Pix[i+ch] = uint8((x*37 + y*61 + ch*83 + 511) & 255)
					}
				}
			}

			morphologyRGBA(dst, tmp, src, radii[0], radii[1], dilate)
			want := morphologyRGBAReference(src, radii[0], radii[1], dilate)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					gotIndex, wantIndex := dst.PixOffset(x, y), want.PixOffset(x, y)
					for ch := 0; ch < 4; ch++ {
						if got, expected := dst.Pix[gotIndex+ch], want.Pix[wantIndex+ch]; got != expected {
							t.Fatalf("dilate=%t radius=(%d,%d) pixel=(%d,%d) channel=%d: got %d, want %d",
								dilate, radii[0], radii[1], x, y, ch, got, expected)
						}
					}
				}
			}
		}
	}
}

func morphologyTestSubImage(bounds image.Rectangle, padding int) *image.RGBA {
	parentBounds := image.Rect(bounds.Min.X-padding, bounds.Min.Y-padding,
		bounds.Max.X+padding, bounds.Max.Y+padding)
	return image.NewRGBA(parentBounds).SubImage(bounds).(*image.RGBA)
}

func morphologyRGBAReference(src *image.RGBA, radiusX, radiusY int, dilate bool) *image.RGBA {
	bounds := src.Bounds()
	tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	width, height := bounds.Dx(), bounds.Dy()
	input, output := make([]uint8, max(width, height)), make([]uint8, max(width, height))

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ {
				input[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch]
			}
			line := morphologyLineReference(input[:width], radiusX, dilate)
			for x := 0; x < width; x++ {
				tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = line[x]
			}
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ {
				input[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			line := morphologyLineReference(input[:height], radiusY, dilate)
			for y := 0; y < height; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = line[y]
			}
		}
	}
	_ = output
	return dst
}
