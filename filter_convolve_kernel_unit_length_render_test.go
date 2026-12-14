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
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none"` + unit + `/>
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
	if got, want := spaced.RGBAAt(1, 0), ordinary.RGBAAt(2, 0); got != want {
		t.Fatalf("kernelUnitLength=2 output at x=1 = %#v, want source pixel x=3 %#v", got, want)
	}
}

func TestSVGConvolveKernelUnitLengthUsesTargetTransformOnce(t *testing.T) {
	render := func(filtered bool) *image.RGBA {
		filter := ""
		groupOpen, groupClose := "", ""
		if filtered {
			filter = `<defs><filter id="f" primitiveUnits="userSpaceOnUse">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none" kernelUnitLength="1"/>
			</filter></defs>`
			groupOpen, groupClose = `<g transform="scale(2)" filter="url(#f)">`, `</g>`
		} else {
			groupOpen, groupClose = `<g transform="scale(2)">`, `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="2" viewBox="0 0 10 2">` + filter + groupOpen + `
			<rect x="0" width="1" height="1" fill="#101010"/>
			<rect x="1" width="1" height="1" fill="#202020"/>
			<rect x="2" width="1" height="1" fill="#303030"/>
			<rect x="3" width="1" height="1" fill="#404040"/>
			<rect x="4" width="1" height="1" fill="#505050"/>
		` + groupClose + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 2
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(filtered=%t): %v", filtered, err) }
		return img
	}

	plain := render(false)
	filtered := render(true)
	// The group transform doubles one user unit to two device pixels. The
	// kernel offset must therefore move two pixels, not four.
	if got, want := filtered.RGBAAt(2, 0), plain.RGBAAt(4, 0); got != want {
		t.Fatalf("transformed convolution sample = %#v, want source pixel at x=4: %#v", got, want)
	}
}
