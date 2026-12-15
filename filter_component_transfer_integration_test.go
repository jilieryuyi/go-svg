package svg2image

import (
	"testing"
)

func TestSVGFilterComponentTransferCombinesFunctionTypesAndAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" color-interpolation-filters="sRGB">
				<feComponentTransfer>
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="linear" slope="0.5" intercept="0.1"/>
					<feFuncB type="table" tableValues="0 0.5 1"/>
					<feFuncA type="discrete" tableValues="0.25 0.75"/>
				</feComponentTransfer>
			</filter>
		</defs>
		<rect width="8" height="8" fill="#804020" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render component-transfer chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Source straight RGB is (128,64,32), with alpha about 0.5.
	// The four independently configured functions produce straight RGB
	// approximately (64,58,32) and alpha 0.75. RGBA storage is premultiplied.
	for channel, tc := range []struct {
		name string
		got, want uint8
	}{
		{name: "red", got: got.R, want: 48},
		{name: "green", got: got.G, want: 43},
		{name: "blue", got: got.B, want: 24},
		{name: "alpha", got: got.A, want: 191},
	} {
		if delta := int(tc.got) - int(tc.want); delta < -2 || delta > 2 {
			t.Errorf("%s channel = %d, want approximately %d (pixel %#v)", tc.name, tc.got, tc.want, got)
		}
		_ = channel
	}
}
