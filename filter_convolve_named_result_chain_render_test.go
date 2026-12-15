package svg2image

import "testing"

func TestSVGConvolveMatrixNamedResultSurvivesInterveningPrimitive(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feConvolveMatrix order="1" kernelMatrix="1" result="convolved"/>
			<feFlood flood-color="blue" result="intervening"/>
			<feConvolveMatrix in="convolved" order="1" kernelMatrix="1"/>
		</filter></defs>
		<rect width="5" height="5" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 5})
	if err != nil { t.Fatalf("Render(): %v", err) }
	got := img.RGBAAt(2, 2)
	if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
		t.Fatalf("named convolve result chain pixel = %#v, want opaque red from earlier named result", got)
	}
}
