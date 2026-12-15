package svg2image

import "testing"

func TestSVGFilterMergePreservesAlphaAcrossNamedTransparentLayers(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="0.5" result="redLayer"/>
			<feFlood flood-color="blue" flood-opacity="0.5" result="blueLayer"/>
			<feFlood flood-color="lime" flood-opacity="0" result="transparentLayer"/>
			<feMerge>
				<feMergeNode in="redLayer"/>
				<feMergeNode in="blueLayer"/>
				<feMergeNode in="transparentLayer"/>
			</feMerge>
		</filter></defs>
		<rect width="8" height="8" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render transparent named merge layers: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// feMerge composites each node over the preceding result. Half-alpha
	// blue over half-alpha red yields premultiplied (64, 0, 128, 191).
	// A fully transparent final node must leave those channels unchanged.
	if got.R < 61 || got.R > 67 || got.G != 0 || got.B < 125 || got.B > 131 || got.A < 188 || got.A > 194 {
		t.Fatalf("transparent named merge output = %#v, want premultiplied RGBA near (64,0,128,191)", got)
	}
}
