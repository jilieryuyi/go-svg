package svg2image

import (
	"math"
	"testing"
)

// These helpers intentionally implement the W3C reference algorithm with
// direct Park-Miller multiplication, rather than reusing the production
// Schrage generator, table builder, or noise lookup.
type turbulenceReferenceTable struct {
	lattice [514]int
	gradients [4][514]turbulenceGradient
}

func turbulenceReferenceRandom(seed int64) int64 {
	return (16807 * seed) % 2147483647
}

func newTurbulenceReferenceTable(seed int64) turbulenceReferenceTable {
	const modulus int64 = 2147483647
	var table turbulenceReferenceTable
	if seed <= 0 {
		seed = -(seed % (modulus - 1)) + 1
	}
	if seed > modulus-1 {
		seed = modulus-1
	}
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				seed = turbulenceReferenceRandom(seed)
				gx := float64(seed%512-256) / 256
				seed = turbulenceReferenceRandom(seed)
				gy := float64(seed%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Sqrt(gx*gx + gy*gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		seed = turbulenceReferenceRandom(seed)
		j := int(seed % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

func turbulenceReferenceNoise(x, y float64, table *turbulenceReferenceTable, channel int) float64 {
	tx, ty := x+4096, y+4096
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255
	i, j := table.lattice[bx0], table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	dot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	curve := func(v float64) float64 { return v*v*(3-2*v) }
	mix := func(v, a, b float64) float64 { return a+v*(b-a) }
	a := mix(curve(rx0), dot(b00, rx0, ry0), dot(b10, rx1, ry0))
	b := mix(curve(rx0), dot(b01, rx0, ry1), dot(b11, rx1, ry1))
	return mix(curve(ry0), a, b)
}

func TestTurbulenceImplementationMatchesIndependentW3CReference(t *testing.T) {
	for _, seed := range []int64{0, 1, 17, 29, 2147483646} {
		t.Run(string(rune('A'+seed%26)), func(t *testing.T) {
			want := newTurbulenceReferenceTable(seed)
			got := newTurbulenceNoiseTable(seed)
			for i := 0; i < 514; i++ {
				if got.lattice[i] != want.lattice[i] {
					t.Fatalf("seed %d lattice[%d] = %d, reference %d", seed, i, got.lattice[i], want.lattice[i])
				}
				for channel := 0; channel < 4; channel++ {
					g, w := got.gradients[channel][i], want.gradients[channel][i]
					if math.Abs(g.x-w.x) > 1e-14 || math.Abs(g.y-w.y) > 1e-14 {
						t.Fatalf("seed %d gradient[%d][%d] = (%0.17g,%0.17g), reference (%0.17g,%0.17g)", seed, channel, i, g.x, g.y, w.x, w.y)
					}
				}
			}
			for channel := 0; channel < 4; channel++ {
				for _, point := range [][2]float64{{0.25, 0.5}, {-3.75, 8.125}, {17.625, -11.375}, {255.75, 256.125}} {
					gotNoise := turbulenceNoise(point[0], point[1], &got, channel, nil)
					wantNoise := turbulenceReferenceNoise(point[0], point[1], &want, channel)
					if math.Abs(gotNoise-wantNoise) > 1e-13 {
						t.Fatalf("seed %d channel %d noise(%g,%g) = %.17g, reference %.17g", seed, channel, point[0], point[1], gotNoise, wantNoise)
					}
				}
			}
		})
	}
}
