package svg2image

import (
	"image"
	"math"
	"testing"
)

func turbulenceReferenceSRGBTransfer(value float64, toLinear bool) float64 {
	if toLinear {
		if value <= 0.04045 { return value / 12.92 }
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	if value <= 0.0031308 { return 12.92 * value }
	return 1.055*math.Pow(value, 1.0/2.4)-0.055
}

func turbulenceReferenceConvertPixel(pixel [4]uint8, toLinear bool) [4]uint8 {
	alpha := float64(pixel[3]) / 255
	var result [4]uint8
	for channel := 0; channel < 3; channel++ {
		straight := float64(pixel[channel]) / 255
		if alpha != 0 { straight /= alpha }
		converted := turbulenceReferenceSRGBTransfer(straight, toLinear)
		if alpha != 0 { converted *= alpha }
		result[channel] = turbulenceReferenceByte(converted * 255)
	}
	result[3] = pixel[3]
	return result
}

func TestTurbulenceLinearRGBConversionMatchesIndependentPartialAlphaReference(t *testing.T) {
	for _, fractal := range []bool{false, true} {
		name := "turbulence"
		if fractal { name = "fractalNoise" }
		t.Run(name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 19, 17)
			cfg := turbulenceConfig{frequencyX: 0.19, frequencyY: 0.14, octaves: 4, seed: 41, fractal: fractal, tile: bounds}
			surface := image.NewRGBA(bounds)
			renderTurbulence(surface, cfg)
			reference := newTurbulenceReferenceTable(cfg.seed)
			for y := 0; y < bounds.Max.Y; y++ {
				for x := 0; x < bounds.Max.X; x++ {
					wantLinear := renderTurbulenceReferencePixel(x, y, cfg, &reference)
					wantSRGB := turbulenceReferenceConvertPixel(wantLinear, false)
					got := surface.RGBAAt(x, y)
					actual := [4]uint8{got.R, got.G, got.B, got.A}
					if actual != wantLinear { t.Fatalf("linear primitive pixel (%d,%d) = %v, reference %v", x, y, actual, wantLinear) }
					if wantLinear[3] > 0 && wantLinear[3] < 255 {
						if got.A != wantLinear[3] { t.Fatalf("alpha changed during color conversion at (%d,%d)", x, y) }
						for channel := 0; channel < 3; channel++ {
							if got.A != 0 && got[channel] > got.A { t.Fatalf("unpremultiplied output at (%d,%d): %v", x, y, actual) }
						}
					}
					// Compare the renderer's linear-to-sRGB path against a separately
					// expressed transfer curve and premultiplied-alpha calculation.
					converted := image.NewRGBA(image.Rect(x, y, x+1, y+1))
					converted.Pix = append([]uint8(nil), surface.Pix[surface.PixOffset(x,y):surface.PixOffset(x,y)+4]...)
					convertFilterSurfaceColorSpace(converted, converted, false)
					p := converted.RGBAAt(x,y)
					gotSRGB := [4]uint8{p.R,p.G,p.B,p.A}
					if gotSRGB != wantSRGB { t.Fatalf("sRGB pixel (%d,%d) = %v, independent reference %v", x, y, gotSRGB, wantSRGB) }
				}
			}
		})
	}
}
