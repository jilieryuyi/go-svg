package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixNonSquareKernelExplicitTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 6)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 4, color.RGBA{R: 10, G: 10, B: 10, A: 255})
	src.SetRGBA(0, 4, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 4, color.RGBA{R: 30, G: 30, B: 30, A: 255})
	src.SetRGBA(-1, 5, color.RGBA{R: 40, G: 40, B: 40, A: 255})
	src.SetRGBA(0, 5, color.RGBA{R: 60, G: 60, B: 60, A: 255})
	src.SetRGBA(1, 5, color.RGBA{R: 80, G: 80, B: 80, A: 255})

	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 1.5, 0, 1, 0, "duplicate", false)
	if got, want := dst.RGBAAt(0, 4), (color.RGBA{R: 40, G: 40, B: 40, A: 170}); got != want {
		t.Fatalf("non-square convolution output = %#v, want %#v", got, want)
	}
}

func TestSVGConvolveMatrixNonSquareKernelTargetAndDivisor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="f">
			<feConvolveMatrix order="3 2" kernelMatrix="0 0 0 0 1 0"
				targetX="1" targetY="0" divisor="1.5" edgeMode="duplicate"/>
		</filter></defs>
		<g filter="url(#f)">
			<rect width="1" height="1" fill="#0a0a0a"/>
			<rect x="1" width="1" height="1" fill="#141414"/>
			<rect x="2" width="1" height="1" fill="#1e1e1e"/>
			<rect y="1" width="1" height="1" fill="#282828"/>
			<rect x="1" y="1" width="1" height="1" fill="#3c3c3c"/>
			<rect x="2" y="1" width="1" height="1" fill="#505050"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 2
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if got, want := img.RGBAAt(1, 0), (color.RGBA{R: 20, G: 20, B: 20, A: 170}); got != want {
		t.Fatalf("rendered non-square convolution pixel = %#v, want %#v", got, want)
	}
}
