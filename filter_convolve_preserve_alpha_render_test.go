package svg2image

import "testing"

func TestSVGConvolveMatrixPreserveAlphaThroughFilterPipeline(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="convolve" color-interpolation-filters="sRGB">
				<feConvolveMatrix order="3 1" kernelMatrix="0.5 0.5 0"
					targetX="1" targetY="0" preserveAlpha="true"
					edgeMode="duplicate"/>
			</filter>
		</defs>
		<g filter="url(#convolve)">
			<rect x="0" y="0" width="1" height="1" fill="#ff0000"/>
			<rect x="1" y="0" width="1" height="1" fill="#00ff00"/>
			<rect x="2" y="0" width="1" height="1" fill="#0000ff"/>
		</g>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	got := img.RGBAAt(1, 0)
	want := [4]uint8{128, 128, 0, 255}
	if got.R != want[0] || got.G != want[1] || got.B != want[2] || got.A != want[3] {
		t.Fatalf("preserveAlpha filter pipeline center pixel = %#v, want RGBA%v", got, want)
	}
}
