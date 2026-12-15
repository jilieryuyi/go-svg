package svg2image

import "testing"

func TestSVGConvolveKernelUnitLengthFractionalSpacingAtViewportEdge(t *testing.T) {
	render := func(edgeMode string) byte {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
			<defs><filter id="f">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1"
					targetX="0" targetY="0" kernelUnitLength="1.5"
					edgeMode="` + edgeMode + `"/>
			</filter></defs>
			<rect width="5" height="1" fill="#646464" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 1
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(edgeMode=%q): %v", edgeMode, err)
		}
		return img.RGBAAt(4, 0).A
	}
	if got := render("duplicate"); got != 255 {
		t.Errorf("duplicate edge alpha = %d, want 255", got)
	}
	if got := render("none"); got != 0 {
		t.Errorf("none edge alpha = %d, want 0", got)
	}
}
