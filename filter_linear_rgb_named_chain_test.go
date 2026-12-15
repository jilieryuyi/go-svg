package svg2image

import "testing"

func TestSVGFilterLinearRGBNamedResultChainConvertsBetweenPrimitives(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="linearRGB">
			<feComponentTransfer result="halfLinear">
				<feFuncR type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
			<feComponentTransfer in="halfLinear">
				<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render chained linearRGB component transfers: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// #808080 is decoded to linear light before the first primitive.
	// Halving linear red and then squaring it produces ~0.0117 linear,
	// which encodes to ~28 sRGB. Green and blue pass through unchanged.
	if got.R < 24 || got.R > 32 || got.G < 123 || got.G > 133 || got.B < 123 || got.B > 133 || got.A < 240 {
		t.Fatalf("chained linearRGB named-result pixel = %#v, want approximately (28,128,128,255)", got)
	}
}
