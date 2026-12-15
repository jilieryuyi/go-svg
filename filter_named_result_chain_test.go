package svg2image

import "testing"

func TestSVGFilterColorMatrixCanReadEarlierNamedComponentTransferResult(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feComponentTransfer result="adjusted">
				<feFuncR type="gamma" exponent="2"/>
			</feComponentTransfer>
			<feFlood flood-color="white" result="intermediate"/>
			<feColorMatrix in="adjusted" type="saturate" values="0"/>
		</filter></defs>
		<rect width="8" height="8" fill="#804020" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render named-result filter chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Gamma transforms only red: (128,64,32) -> approximately (64,64,32).
	// The subsequent zero-saturation matrix reads that named result, not the
	// intervening white flood, and produces an opaque gray near 62.
	if got.R < 59 || got.R > 65 || got.G != got.R || got.B != got.R || got.A != 255 {
		t.Fatalf("named-result color-matrix output = %#v, want opaque neutral gray near 62", got)
	}
}
