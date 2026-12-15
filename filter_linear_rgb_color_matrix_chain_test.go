package svg2image

import "testing"

func TestSVGFilterLinearRGBColorMatrixFeedsNamedComponentTransfer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="linearRGB">
			<feColorMatrix type="saturate" values="0" result="grayLinear"/>
			<feComponentTransfer in="grayLinear">
				<feFuncG type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render linearRGB color-matrix/component-transfer chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Saturation zero maps linear-light red to its Rec.709 luminance
	// (~0.2126) in all RGB channels. Halving only green in linear light
	// then encoding to sRGB yields approximately (127, 91, 127).
	if got.R < 121 || got.R > 133 || got.G < 85 || got.G > 98 || got.B < 121 || got.B > 133 || got.A < 240 {
		t.Fatalf("linearRGB color-matrix chain pixel = %#v, want approximately (127,91,127,255)", got)
	}
}
