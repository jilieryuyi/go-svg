package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestMorphologyDilationAndErosionAtImageEdges(t *testing.T) {
	for _, horizontal := range []bool{true, false} {
		axis := "vertical"
		if horizontal {
			axis = "horizontal"
		}
		t.Run(axis, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, 5, 5))
			for y := 0; y < 5; y++ {
				for x := 0; x < 5; x++ {
					src.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
				}
			}

			dilated := image.NewRGBA(src.Bounds())
			morphologyRGBAOneAxis(dilated, src, 1, horizontal, true)
			eroded := image.NewRGBA(src.Bounds())
			morphologyRGBAOneAxis(eroded, src, 1, horizontal, false)

			for y := 0; y < 5; y++ {
				for x := 0; x < 5; x++ {
					edge := x == 0 || x == 4
					if !horizontal {
						edge = y == 0 || y == 4
					}
					if got := dilated.RGBAAt(x, y); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
						t.Fatalf("dilate pixel (%d,%d) = %#v, want opaque white", x, y, got)
					}
					wantEroded := color.RGBA{R: 255, G: 255, B: 255, A: 255}
					if edge {
						wantEroded = color.RGBA{}
					}
					if got := eroded.RGBAAt(x, y); got != wantEroded {
						t.Fatalf("erode pixel (%d,%d) = %#v, want %#v", x, y, got, wantEroded)
					}
				}
			}
		})
	}
}

func TestMorphologyZeroRadiusCopiesInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
	dst := image.NewRGBA(src.Bounds())
	copyFilterSurface(dst, src)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, want := dst.RGBAAt(x, y), src.RGBAAt(x, y); got != want {
				t.Fatalf("copy pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}
