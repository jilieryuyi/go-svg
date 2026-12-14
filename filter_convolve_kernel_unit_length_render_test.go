package svg2image

import (
	"image"
	"testing"
)

func TestSVGConvolveMatrixKernelUnitLengthChangesRenderedSampling(t *testing.T) {
	render := func(kernelUnitLength string) *image.RGBA {
		unit := ""
		if kernelUnitLength != "" {
			unit = ` kernelUnitLength="` + kernelUnitLength + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
			<defs><filter id="f">
				<feConvolveMatrix order="2 1" kernelMatrix="1 0" targetX="0" targetY="0" edgeMode="none"` + unit + `/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" width="1" height="1" fill="#101010"/>
				<rect x="1" width="1" height="1" fill="#202020"/>
				<rect x="2" width="1" height="1" fill="#303030"/>
				<rect x="3" width="1" height="1" fill="#404040"/>
				<rect x="4" width="1" height="1" fill="#505050"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 1
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(kernelUnitLength=%q): %v", kernelUnitLength, err) }
		return img
	}

	ordinary := render("")
	spaced := render("2")
	if got, want := ordinary.RGBAAt(1, 0), ordinary.RGBAAt(2, 0); got != want {
		t.Fatalf("test fixture ordinary pixel = %#v, expected source x=2 %#v", got, want)
	}
	if got, want := spaced.RGBAAt(1, 0), ordinary.RGBAAt(3, 0); got != want {
		t.Fatalf("kernelUnitLength=2 output at x=1 = %#v, want source pixel x=3 %#v", got, want)
	}
}
