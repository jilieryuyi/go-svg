package svg2image

import (
	"image"
	"math"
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


// FuzzDisplacementMapSamplingPreservesPremultipliedAlpha exercises bilinear
// sampling at fractional and out-of-bounds coordinates on offset surfaces.
func FuzzDisplacementMapSamplingPreservesPremultipliedAlpha(f *testing.F) {
	f.Add([]byte{255, 0, 0, 255, 0, 255, 0, 128}, []byte{128, 128, 128, 255}, 17.0, uint8(3), uint8(0))
	f.Add([]byte{0, 0, 0, 0, 20, 30, 40, 64}, []byte{0, 255, 0, 255}, -8.5, uint8(1), uint8(3))
	f.Fuzz(func(t *testing.T, sourceData, mapData []byte, scale float64, xChannel, yChannel uint8) {
		if len(sourceData) > 4096 || len(mapData) > 4096 || math.IsNaN(scale) || math.IsInf(scale, 0) {
			return
		}
		bounds := image.Rect(-2, 3, 6, 11)
		source, displacement, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := source.PixOffset(x, y)
				if len(sourceData) > 0 {
					alpha := sourceData[(i/4)%len(sourceData)]
					for ch := 0; ch < 3; ch++ {
						source.Pix[i+ch] = uint8(uint16(sourceData[(i+ch)%len(sourceData)]) * uint16(alpha) / 255)
					}
					source.Pix[i+3] = alpha
				}
				j := displacement.PixOffset(x, y)
				if len(mapData) > 0 {
					for ch := 0; ch < 4; ch++ {
						displacement.Pix[j+ch] = mapData[(j+ch)%len(mapData)]
					}
				}
			}
		}
		scale = math.Mod(scale, 64)
		displacementMapRGBA(dst, source, displacement, scale, int(xChannel%4), int(yChannel%4))
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("displacement output is not premultiplied at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}


// FuzzGaussianBlurPreservesPremultipliedAlpha checks separable blur output
// on offset image bounds and verifies the premultiplied RGBA invariant.
func FuzzGaussianBlurPreservesPremultipliedAlpha(f *testing.F) {
	f.Add([]byte{255, 0, 0, 255, 0, 255, 0, 128}, 1.5, 2.25)
	f.Add([]byte{0, 0, 0, 0, 20, 30, 40, 64}, 0.0, 4.0)
	f.Fuzz(func(t *testing.T, data []byte, sigmaX, sigmaY float64) {
		if len(data) == 0 || len(data) > 4096 || math.IsNaN(sigmaX) || math.IsNaN(sigmaY) || math.IsInf(sigmaX, 0) || math.IsInf(sigmaY, 0) {
			return
		}
		sigmaX = math.Mod(math.Abs(sigmaX), 8)
		sigmaY = math.Mod(math.Abs(sigmaY), 8)
		bounds := image.Rect(-3, 2, 9, 14)
		src, tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := src.PixOffset(x, y)
				alpha := data[(i/4)%len(data)]
				for ch := 0; ch < 3; ch++ {
					src.Pix[i+ch] = uint8(uint16(data[(i+ch)%len(data)]) * uint16(alpha) / 255)
				}
				src.Pix[i+3] = alpha
			}
		}
		gaussianBlurRGBA(dst, tmp, src, sigmaX, sigmaY)
		// The production path avoids an intermediate surface for one-axis
		// blur. Keep it bit-for-bit equivalent to the general separable path.
		if sigmaX == 0 || sigmaY == 0 {
			fast := image.NewRGBA(bounds)
			gaussianBlurRGBAOneAxis(fast, src, sigmaX, sigmaY)
			for i, got := range fast.Pix {
				if got != dst.Pix[i] {
					t.Fatalf("one-axis fast path differs at byte %d: got %d, want %d (sigma %g,%g)", i, got, dst.Pix[i], sigmaX, sigmaY)
				}
			}
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("blur output is not premultiplied at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}


// FuzzGaussianKernelIsNormalizedAndSymmetric checks the numerical properties
// required by the separable Gaussian blur implementation.
func FuzzGaussianKernelIsNormalizedAndSymmetric(f *testing.F) {
	f.Add(0.0)
	f.Add(0.125)
	f.Add(1.5)
	f.Add(63.999)
	f.Fuzz(func(t *testing.T, sigma float64) {
		if math.IsNaN(sigma) || math.IsInf(sigma, 0) {
			return
		}
		sigma = math.Mod(math.Abs(sigma), 64)
		kernel := gaussianKernel(sigma)
		if len(kernel) == 0 || len(kernel)%2 == 0 {
			t.Fatalf("kernel length must be positive and odd, got %d", len(kernel))
		}
		sum := 0.0
		for i, weight := range kernel {
			if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
				t.Fatalf("invalid kernel weight at %d: %v", i, weight)
			}
			sum += weight
			if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-12 {
				t.Fatalf("kernel is not symmetric at %d: %g != %g", i, weight, kernel[len(kernel)-1-i])
			}
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Fatalf("kernel weights sum to %.17g, want 1", sum)
		}
	})
}


// FuzzMorphologyRGBAAgainstReference checks the two-pass image implementation
// against a simple per-channel reference on non-zero-origin surfaces.
func FuzzMorphologyRGBAAgainstReference(f *testing.F) {
	f.Add([]byte{10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160}, uint8(1), uint8(1), false)
	f.Add([]byte{255, 0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100}, uint8(3), uint8(2), true)
	f.Fuzz(func(t *testing.T, data []byte, rxByte, ryByte uint8, dilate bool) {
		if len(data) < 4 || len(data) > 4*8*8 { return }
		pixels := len(data) / 4
		width := 1 + pixels%8
		height := pixels / width
		if height < 1 { height = 1 }
		if width*height*4 > len(data) { return }
		bounds := image.Rect(-3, 5, -3+width, 5+height)
		src, tmp, got := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		copy(src.Pix, data[:width*height*4])
		rx, ry := int(rxByte%uint8(width+1)), int(ryByte%uint8(height+1))
		morphologyRGBA(got, tmp, src, rx, ry, dilate)

		first := make([]uint8, width*height*4)
		want := make([]uint8, width*height*4)
		apply := func(input, output []uint8, length, radius, lineCount int, vertical bool) {
			for line := 0; line < lineCount; line++ {
				for ch := 0; ch < 4; ch++ {
					for pos := 0; pos < length; pos++ {
						left, right := pos-radius, pos+radius
						if !dilate && (left < 0 || right >= length) {
							output[(line*length+pos)*4+ch] = 0
							continue
						}
					if left < 0 { left = 0 }; if right >= length { right = length-1 }
					index := func(p int) int { if vertical { return (p*width+line)*4+ch }; return (line*width+p)*4+ch }
					v := input[index(left)]
					for p := left+1; p <= right; p++ {
						n := input[index(p)]
						if (dilate && n > v) || (!dilate && n < v) { v = n }
					}
					if vertical { output[(pos*width+line)*4+ch] = v } else { output[(line*width+pos)*4+ch] = v }
					}
				}
			}
		}
		apply(src.Pix, first, width, rx, height, false)
		apply(first, want, height, ry, width, true)
		for i := range want { if got.Pix[i] != want[i] { t.Fatalf("morphology mismatch at byte %d: got %d want %d", i, got.Pix[i], want[i]) } }
	})
}
