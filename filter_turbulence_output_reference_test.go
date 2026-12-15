package svg2image

import (
	"image"
	"math"
	"testing"
)

func turbulenceReferenceByte(value float64) uint8 {
	if math.IsNaN(value) || value <= 0 { return 0 }
	if math.IsInf(value, 1) || value >= 255 { return 255 }
	return uint8(math.Floor(value + 0.5))
}

func renderTurbulenceReferencePixel(x, y int, cfg turbulenceConfig, table *turbulenceReferenceTable) [4]uint8 {
	var channels [4]uint8
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		amplitude, frequencyX, frequencyY := 1.0, cfg.frequencyX, cfg.frequencyY
		for octave := 0; octave < cfg.octaves; octave++ {
			noise := turbulenceReferenceNoise(float64(x)*frequencyX, float64(y)*frequencyY, table, channel)
			if !cfg.fractal { noise = math.Abs(noise) }
			sum += noise * amplitude
			amplitude *= 0.5
			frequencyX *= 2
			frequencyY *= 2
		}
		value := sum
		if cfg.fractal { value = sum*0.5 + 0.5 }
		channels[channel] = turbulenceReferenceByte(value * 255)
	}
	alpha := uint16(channels[3])
	return [4]uint8{
		uint8(uint16(channels[0])*alpha/255),
		uint8(uint16(channels[1])*alpha/255),
		uint8(uint16(channels[2])*alpha/255),
		channels[3],
	}
}

func TestRenderTurbulenceMatchesIndependentW3COutputMapping(t *testing.T) {
	for _, fractal := range []bool{false, true} {
		name := "turbulence"
		if fractal { name = "fractalNoise" }
		t.Run(name, func(t *testing.T) {
			bounds := image.Rect(2, 3, 11, 10)
			cfg := turbulenceConfig{
				frequencyX: 0.173,
				frequencyY: 0.119,
				octaves: 5,
				seed: 73,
				fractal: fractal,
				tile: bounds,
			}
			got := image.NewRGBA(bounds)
			renderTurbulence(got, cfg)
			reference := newTurbulenceReferenceTable(cfg.seed)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					want := renderTurbulenceReferencePixel(x, y, cfg, &reference)
					actual := got.RGBAAt(x, y)
					gotPixel := [4]uint8{actual.R, actual.G, actual.B, actual.A}
					if gotPixel != want {
						t.Fatalf("pixel (%d,%d) = %v, independent W3C output = %v", x, y, gotPixel, want)
					}
				}
			}
		})
	}
}
