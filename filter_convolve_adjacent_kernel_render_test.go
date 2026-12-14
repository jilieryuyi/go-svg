package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGConvolveMatrixRendersAdjacentSignedKernelNumbers(t *testing.T) {
	render := func(kernel string) []byte {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<defs><filter id="f"><feConvolveMatrix order="2 1" kernelMatrix="` + kernel + `" targetX="0" targetY="0" edgeMode="duplicate"/></filter></defs>
			<g filter="url(#f)">
				<rect width="1" height="1" fill="#808080"/>
				<rect x="1" width="1" height="1" fill="#404040"/>
				<rect x="2" width="1" height="1" fill="#202020"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(kernelMatrix=%q): %v", kernel, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	adjacent := render("1-1")
	separated := render("1 -1")
	if !bytes.Equal(adjacent, separated) {
		t.Fatalf("adjacent signed kernel values render differently: adjacent=%v separated=%v", adjacent, separated)
	}
}
