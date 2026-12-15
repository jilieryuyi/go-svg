package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterTurbulencePublicRenderIntersectsFilterAndPrimitiveRegions(t *testing.T) {
	const width, height = 13, 9
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="4" y="3" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feTurbulence x="1" y="1" width="8" height="5" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: width, Height: height})
	if err != nil { t.Fatalf("Render: %v", err) }

	// The primitive rectangle [1,9)×[1,6) intersects the filter rectangle
	// [4,10)×[3,7) in [4,9)×[3,6).
	cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: true, tile: image.Rect(4, 3, 9, 6)}
	reference := newTurbulenceReferenceTable(cfg.seed)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var want [4]uint8
			if x >= 4 && x < 9 && y >= 3 && y < 6 {
				want = renderTurbulenceReferencePixel(x, y, cfg, &reference)
			}
			r, g, b, a := img.At(x, y).RGBA()
			actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
			if actual != want { t.Fatalf("pixel (%d,%d) = %v, want filter/primitive intersection %v", x, y, actual, want) }
		}
	}
}

func TestSVGFilterTurbulencePublicRenderEmptyFilterPrimitiveIntersectionIsTransparent(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse">
			<feTurbulence x="7" y="5" width="4" height="3" type="turbulence" baseFrequency="0.173 0.119" numOctaves="2" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil { t.Fatalf("Render: %v", err) }
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty filter/primitive intersection produced pixel (%d,%d) = %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}
