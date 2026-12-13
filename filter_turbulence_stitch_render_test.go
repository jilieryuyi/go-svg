package svg2image

import (
	"image"
	"testing"
)

func TestRenderStitchedTurbulenceIsIndependentOfAbsoluteTileOrigin(t *testing.T) {
	const width, height = 32, 24
	firstBounds := image.Rect(0, 0, width, height)
	secondBounds := image.Rect(100, 200, 100+width, 200+height)
	firstTile := image.Rect(5, 3, 27, 20)
	secondTile := firstTile.Add(image.Pt(100, 200))

	first := image.NewRGBA(firstBounds)
	second := image.NewRGBA(secondBounds)
	cfg := turbulenceConfig{
		frequencyX: 0.137,
		frequencyY: 0.193,
		octaves:    5,
		seed:       73,
		fractal:    true,
		stitch:     true,
		tile:       firstTile,
	}
	renderTurbulence(first, cfg)
	cfg.tile = secondTile
	renderTurbulence(second, cfg)

	for y := firstBounds.Min.Y; y < firstBounds.Max.Y; y++ {
		for x := firstBounds.Min.X; x < firstBounds.Max.X; x++ {
			got := second.RGBAAt(x+100, y+200)
			want := first.RGBAAt(x, y)
			if got != want {
				t.Fatalf("translated stitched turbulence differs at (%d,%d): got %#v, want %#v",
					x, y, got, want)
			}
		}
	}
}

func TestRenderStitchedTurbulenceUsesIndependentAxisPeriods(t *testing.T) {
	bounds := image.Rect(0, 0, 29, 17)
	tile := image.Rect(2, 1, 27, 16)
	dst := image.NewRGBA(bounds)
	cfg := turbulenceConfig{
		frequencyX: 0.113,
		frequencyY: 0.217,
		octaves:    4,
		seed:       19,
		stitch:     true,
		tile:       tile,
	}
	renderTurbulence(dst, cfg)

	// The independently rounded X and Y periods must both remain valid
	// throughout octave doubling, including for non-square primitive regions.
	fx := stitchedTurbulenceFrequency(cfg.frequencyX, tile.Dx())
	fy := stitchedTurbulenceFrequency(cfg.frequencyY, tile.Dy())
	for octave := 0; octave < cfg.octaves; octave++ {
		periodX := int(fx * float64(tile.Dx()))
		periodY := int(fy * float64(tile.Dy()))
		if periodX < 1 || periodY < 1 {
			t.Fatalf("octave %d has invalid stitched periods (%d,%d)", octave, periodX, periodY)
		}
		fx *= 2
		fy *= 2
	}
}
