package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterTurbulencePublicRenderClipsNonOriginPrimitiveSubregion(t *testing.T) {
	const width, height = 13, 9
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feTurbulence x="3" y="2" width="7" height="5" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: width, Height: height})
	if err != nil { t.Fatalf("Render: %v", err) }

	cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: true, tile: image.Rect(3, 2, 10, 7)}
	reference := newTurbulenceReferenceTable(cfg.seed)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
			var want [4]uint8
			if x >= 3 && x < 10 && y >= 2 && y < 7 {
				want = renderTurbulenceReferencePixel(x, y, cfg, &reference)
			}
			if actual != want { t.Fatalf("pixel (%d,%d) = %v, want clipped independent reference %v", x, y, actual, want) }
		}
	}
}

func TestSVGFilterTurbulencePublicRenderNamedResultSurvivesDownstreamComposite(t *testing.T) {
	const width, height = 13, 9
	render := func(chain bool) []byte {
		t.Helper()
		primitive := `<feTurbulence result="noise" type="turbulence" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>`
		if chain { primitive += `<feComposite in="noise" in2="SourceGraphic" operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>` }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" color-interpolation-filters="sRGB">`+primitive+`</filter></defs>
			<rect width="13" height="9" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render(chain=%v): %v", chain, err) }
		return append([]byte(nil), img.Pix...)
	}
	baseline, chained := render(false), render(true)
	if len(baseline) != len(chained) { t.Fatalf("pixel buffer lengths differ: %d != %d", len(baseline), len(chained)) }
	for i := range baseline {
		if baseline[i] != chained[i] { t.Fatalf("identity arithmetic composite changed turbulence output at byte %d: got %d, want %d", i, chained[i], baseline[i]) }
	}
}
