package svg2image

import (
	"image"
	"testing"
)

func TestApplyColorMatrixRePremultipliesAfterAlphaMatrix(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// 50%-opaque straight RGB (200, 100, 50), stored premultiplied.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	values := []float64{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 0.5, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyColorMatrixDoesNotExposeTransparentRGBOffsets(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	values := []float64{
		1, 0, 0, 0, 0.5,
		0, 1, 0, 0, 0.25,
		0, 0, 1, 0, 0.75,
		0, 0, 0, 1, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}
