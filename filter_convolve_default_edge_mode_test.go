package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGConvolveMatrixDefaultsToDuplicateEdgeMode(t *testing.T) {
	render := func(edgeMode string) []byte {
		edgeAttribute := ""
		if edgeMode != "" {
			edgeAttribute = ` edgeMode="` + edgeMode + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
			<defs>
				<filter id="convolve" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="3 1" kernelMatrix="1 0 0"
						targetX="1" targetY="0"` + edgeAttribute + `/>
				</filter>
			</defs>
			<g filter="url(#convolve)">
				<rect width="1" height="1" fill="#202020"/>
				<rect x="1" width="1" height="1" fill="#404040"/>
				<rect x="2" width="1" height="1" fill="#606060"/>
				<rect x="3" width="1" height="1" fill="#808080"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(edgeMode=%q): %v", edgeMode, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("duplicate")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feConvolveMatrix without edgeMode must behave like edgeMode=\"duplicate\"")
	}
}
