package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestGaussianBlurRGBAAnisotropicTwoAxisImpulseMatchesSeparableKernel(t *testing.T) {
	bounds := image.Rect(-4, 7, 5, 16)
	src := image.NewRGBA(bounds)
	centerX, centerY := 0, 11
	src.SetRGBA(centerX, centerY, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	const sigmaX, sigmaY = 1.25, 0.75
	gaussianBlurRGBA(dst, tmp, src, sigmaX, sigmaY)
	kx, ky := gaussianKernel(sigmaX), gaussianKernel(sigmaY)
	rx, ry := len(kx)/2, len(ky)/2
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ix, iy := x-centerX+rx, y-centerY+ry
			want := 0.0
			if ix >= 0 && ix < len(kx) && iy >= 0 && iy < len(ky) {
				want = 255 * kx[ix] * ky[iy]
			}
			got := dst.RGBAAt(x, y)
			wantByte := uint8(math.Round(want))
			difference := int(got.R) - int(wantByte)\n\t\t\tif difference < 0 { difference = -difference }\n\t\t\tif difference > 1 || got.R != got.G || got.G != got.B || got.R != got.A {
				t.Fatalf("pixel (%d,%d) = %#v, expected near separable impulse value %d", x, y, got, wantByte)
			}
		}
	}
}
