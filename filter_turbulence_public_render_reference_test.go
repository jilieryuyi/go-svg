package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle(t *testing.T) {
	const width, height = 13, 9
	for _, fractal := range []bool{false, true} {
		for _, interpolation := range []string{"sRGB", "linearRGB"} {
			name := "turbulence"
			if fractal { name = "fractalNoise" }
			t.Run(name+"/"+interpolation, func(t *testing.T) {
				typeValue := "turbulence"
				if fractal { typeValue = "fractalNoise" }
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
					<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse" color-interpolation-filters="`+interpolation+`">
						<feTurbulence type="`+typeValue+`" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
					</filter></defs>
					<rect width="13" height="9" fill="white" filter="url(#f)"/>
				</svg>`)
				img, err := Render(source, Options{Width: width, Height: height})
				if err != nil { t.Fatalf("Render: %v", err) }
				cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: fractal, tile: image.Rect(0, 0, width, height)}
				reference := newTurbulenceReferenceTable(cfg.seed)
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						want := renderTurbulenceReferencePixel(x, y, cfg, &reference)
						if interpolation == "linearRGB" { want = turbulenceReferenceConvertPixel(want, false) }
						r, g, b, a := img.At(x, y).RGBA()
						actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
						if actual != want { t.Fatalf("public Render pixel (%d,%d) = %v, independent %s reference = %v", x, y, actual, interpolation, want) }
					}
				}
			})
		}
	}
}
