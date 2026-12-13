package svg2image

import (
	"image"
	"testing"
)

// FuzzMorphologyLineMatchesNaiveWindow checks the optimized monotonic-deque
// implementation against a straightforward sliding-window reference.
func FuzzMorphologyLineMatchesNaiveWindow(f *testing.F) {
	f.Add([]byte{0, 10, 255, 40, 80}, 1, false)
	f.Add([]byte{255, 0, 20, 200, 30}, 2, true)
	f.Add([]byte{7}, 8, false)
	f.Add([]byte{}, 0, true)

	f.Fuzz(func(t *testing.T, src []byte, radius int, dilate bool) {
		if len(src) > 256 {
			return
		}
		radius = int(uint(radius) % uint(len(src)+1))

		got := make([]uint8, len(src))
		morphologyLine(got, src, radius, dilate)

		want := make([]uint8, len(src))
		for i := range src {
			left, right := i-radius, i+radius
			if !dilate && (left < 0 || right >= len(src)) {
				// Erosion treats samples outside the source surface as zero.
				want[i] = 0
				continue
			}
			if left < 0 {
				left = 0
			}
			if right >= len(src) {
				right = len(src) - 1
			}
			value := src[left]
			for j := left + 1; j <= right; j++ {
				if (dilate && src[j] > value) || (!dilate && src[j] < value) {
					value = src[j]
				}
			}
			want[i] = value
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("morphology mismatch at %d: src=%v radius=%d dilate=%t got=%d want=%d", i, src, radius, dilate, got[i], want[i])
			}
		}
	})
}

// FuzzRenderFilterPrimitives exercises filter parsing, primitive dispatch,
// intermediate-result handling, and bounded rendering with small inputs.
func FuzzRenderFilterPrimitives(f *testing.F) {
	seeds := []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feGaussianBlur stdDeviation="1"/></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feMorphology operator="dilate" radius="1 2"/></filter></defs><circle cx="4" cy="4" r="2" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feFlood flood-color="red" result="a"/><feComposite in="a" in2="SourceGraphic" operator="in"/></filter></defs><rect width="8" height="8" fill="blue" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feTurbulence baseFrequency=".2" numOctaves="2" stitchTiles="stitch"/></filter></defs><rect width="8" height="8" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feTile in="SourceGraphic"/></filter></defs><rect x="2" y="2" width="2" height="2" filter="url(#f)"/></svg>`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			return
		}
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		_, _ = Render([]byte(source), opts)
	})
}


// FuzzRenderTurbulenceBounded checks that accepted turbulence configurations
// render safely on non-zero image bounds and preserve premultiplied RGBA.
func FuzzRenderTurbulenceBounded(f *testing.F) {
	for _, seed := range []struct {
		frequency, octaves, noiseSeed, kind, stitch string
	}{
		{".1 .2", "2", "7", "turbulence", "noStitch"},
		{".17", "4", "-12", "fractalNoise", "stitch"},
		{"0", "1", "0", "fractalNoise", "noStitch"},
		{"4 4", "8", "100", "turbulence", "stitch"},
	} {
		f.Add(seed.frequency, seed.octaves, seed.noiseSeed, seed.kind, seed.stitch)
	}
	f.Fuzz(func(t *testing.T, frequency, octaves, noiseSeed, kind, stitch string) {
		if len(frequency) > 64 || len(octaves) > 16 || len(noiseSeed) > 32 || len(kind) > 32 || len(stitch) > 32 {
			return
		}
		bounds := image.Rect(-3, 2, 13, 18)
		node := &svgNode{name: "feTurbulence", attrs: map[string]string{
			"baseFrequency": frequency,
			"numOctaves":   octaves,
			"seed":         noiseSeed,
			"type":         kind,
			"stitchTiles":  stitch,
		}}
		cfg, err := parseTurbulence(node, bounds)
		if err != nil {
			return
		}
		cfg.stitch = stitch == "stitch"
		cfg.tile = bounds
		dst := image.NewRGBA(bounds)
		renderTurbulence(dst, cfg)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("non-premultiplied turbulence pixel at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}
