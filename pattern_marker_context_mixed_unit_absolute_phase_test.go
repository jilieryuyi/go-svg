package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// mixedMarkerPatternPhaseFixture builds the same four-pixel red-band /
// transparent-gap tile used by the absolute sampler tests, with tile scale
// selected for the active Pattern coordinate system.
func mixedMarkerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: -.125, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25},
		opacity: 1, tile: tile,
	}
}

func TestMixedUnitMarkerPatternAbsolutePhaseIsPerHostUnderAffineTransforms(t *testing.T) {
	modes := []struct {
		name, units, contentUnits string
		samples []struct {
			name string
			x float64
			paint bool
		}
	}{
		{
			name: "objectBoundingBox tile / userSpaceOnUse content",
			units: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .125, paint: true},
				{name: "transparent gap", x: .375, paint: false},
			},
		},
		{
			name: "userSpaceOnUse tile / objectBoundingBox content",
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .25, paint: true},
				{name: "transparent gap", x: 1.75, paint: false},
			},
		},
	}
	hosts := []struct {
		name string
		bounds floatBounds
		target matrix
	}{
		{
			name: "first marker host",
			bounds: floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true},
			target: matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9},
		},
		{
			name: "second marker host",
			bounds: floatBounds{minX: 30, minY: 12, maxX: 38, maxY: 16, valid: true},
			target: matrix{a: 1.5, b: -.75, c: .5, d: 2, e: -11, f: 23},
		},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			for _, host := range hosts {
				t.Run(host.name, func(t *testing.T) {
					pattern := mixedMarkerPatternPhaseFixture(mode.units)
					// Keep the content-unit mode explicit in the test matrix:
					// it selects the tile's content transform during raster build;
					// this low-level oracle isolates the subsequent tile placement.
					pattern.contentUnits = mode.contentUnits
					base := host.target
					if mode.units == "objectBoundingBox" {
						b := host.bounds
						base = host.target.mul(matrix{a: b.width(), d: b.height(), e: b.minX, f: b.minY})
					}
					base = base.mul(pattern.transform)
					for _, sample := range mode.samples {
						x, y := base.point(sample.x, .5)
						got := pattern.sampleWithBounds(x, y, host.bounds, host.target)
						assertMarkerPatternPhaseColor(t, got, sample.paint, host.name+"/"+sample.name)
					}
				})
			}
		})
	}
}
