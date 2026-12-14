package svg2image

import "testing"

func TestSVGConvolveMatrixUsesTargetAndNoneEdgeMode(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="shift">
				<feConvolveMatrix order="3 1" kernelMatrix="1 0 0"
					targetX="1" targetY="0" edgeMode="none"/>
			</filter>
		</defs>
		<g filter="url(#shift)">
			<rect x="0" y="0" width="1" height="1" fill="#0a0a0a"/>
			<rect x="1" y="0" width="1" height="1" fill="#141414"/>
			<rect x="2" y="0" width="1" height="1" fill="#1e1e1e"/>
		</g>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x, want := range []uint8{0, 10, 20} {
		got := img.RGBAAt(x, 0)
		if got.R != want || got.G != want || got.B != want {
			t.Errorf("pixel at x=%d = %#v, want grayscale %d", x, got, want)
		}
	}
}
