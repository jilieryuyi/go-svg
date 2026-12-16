package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

// Source: filter_morphology_color_space_test.go
func TestSVGFilterMorphologyUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		filterAttrs := ""
		if interpolation != "" {
			filterAttrs = ` color-interpolation-filters="` + interpolation + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<defs><filter id="f"` + filterAttrs + `>
				<feMorphology operator="erode" radius="1 0"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect width="1" height="1" fill="#333333"/>
				<rect x="1" width="2" height="1" fill="#cccccc" fill-opacity="0.1"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%q): %v", interpolation, err)
		}
		return img.RGBAAt(1, 0)
	}

	linear := render("")
	srgb := render("sRGB")
	if linear.R+3 >= srgb.R {
		t.Fatalf("default linearRGB morphology red = %d, sRGB = %d; expected distinct extrema after linear-light conversion", linear.R, srgb.R)
	}
	if linear.A == 0 || srgb.A == 0 {
		t.Fatalf("morphology unexpectedly cleared alpha: linearRGB=%d sRGB=%d", linear.A, srgb.A)
	}
}

// Source: filter_morphology_deque_test.go
func TestMorphologyLineWithDequeMatchesReference(t *testing.T) {
	for length := 0; length <= 64; length++ {
		src := make([]uint8, length)
		for i := range src {
			// Include plateaus, alternating extrema, and non-monotonic runs.
			src[i] = uint8((i*i*37 + i*61 + length*13) % 256)
		}

		for radius := 0; radius <= length+2; radius++ {
			for _, dilate := range []bool{false, true} {
				got := make([]uint8, length)
				morphologyLine(got, src, radius, dilate)
				want := morphologyLineReference(src, radius, dilate)
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("dilate=%t length=%d radius=%d output[%d]=%d, want %d (src=%v)",
							dilate, length, radius, i, got[i], want[i], src)
					}
				}
			}
		}
	}
}

func morphologyLineReference(src []uint8, radius int, dilate bool) []uint8 {
	dst := make([]uint8, len(src))
	for i := range dst {
		left, right := i-radius, i+radius
		if left < 0 {
			left = 0
		}
		if right >= len(src) {
			right = len(src)-1
		}
		if !dilate && (i-radius < 0 || i+radius >= len(src)) {
			dst[i] = 0
			continue
		}
		if left > right {
			continue
		}
		value := src[left]
		for j := left+1; j <= right; j++ {
			if (dilate && src[j] > value) || (!dilate && src[j] < value) {
				value = src[j]
			}
		}
		dst[i] = value
	}
	return dst
}


func TestMorphologyRGBAOneAxisMatchesTwoPassReference(t *testing.T) {
	bounds := image.Rect(-3, 5, 6, 12)
	src := image.NewRGBA(bounds)
	for i := range src.Pix {
		src.Pix[i] = uint8((i*47 + i/3*19 + 23) % 256)
	}
	for _, test := range []struct {
		name                 string
		radiusX, radiusY     int
	}{
		{name: "zero radii", radiusX: 0, radiusY: 0},
		{name: "vertical only", radiusX: 0, radiusY: 2},
		{name: "horizontal only", radiusX: 3, radiusY: 0},
	} {
		for _, dilate := range []bool{false, true} {
			t.Run(test.name, func(t *testing.T) {
				want, tmp := image.NewRGBA(bounds), image.NewRGBA(bounds)
				morphologyRGBA(want, tmp, src, test.radiusX, test.radiusY, dilate)

				got := image.NewRGBA(bounds)
				switch {
				case test.radiusX == 0 && test.radiusY == 0:
					copyFilterSurface(got, src)
				case test.radiusX == 0 || test.radiusY == 0:
					morphologyRGBAOneAxis(got, src, max(test.radiusX, test.radiusY), test.radiusX != 0, dilate)
				}
				if !bytes.Equal(got.Pix, want.Pix) {
					t.Fatalf("optimized morphology differs from two-pass reference (radii=%d,%d dilate=%v)", test.radiusX, test.radiusY, dilate)
				}
			})
		}
	}
}

// Source: filter_morphology_edge_behavior_test.go
func TestMorphologyDilationAndErosionAtImageEdges(t *testing.T) {
	for _, horizontal := range []bool{true, false} {
		axis := "vertical"
		if horizontal {
			axis = "horizontal"
		}
		t.Run(axis, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, 5, 5))
			for y := 0; y < 5; y++ {
				for x := 0; x < 5; x++ {
					src.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
				}
			}

			dilated := image.NewRGBA(src.Bounds())
			morphologyRGBAOneAxis(dilated, src, 1, horizontal, true)
			eroded := image.NewRGBA(src.Bounds())
			morphologyRGBAOneAxis(eroded, src, 1, horizontal, false)

			for y := 0; y < 5; y++ {
				for x := 0; x < 5; x++ {
					edge := x == 0 || x == 4
					if !horizontal {
						edge = y == 0 || y == 4
					}
					if got := dilated.RGBAAt(x, y); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
						t.Fatalf("dilate pixel (%d,%d) = %#v, want opaque white", x, y, got)
					}
					wantEroded := color.RGBA{R: 255, G: 255, B: 255, A: 255}
					if edge {
						wantEroded = color.RGBA{}
					}
					if got := eroded.RGBAAt(x, y); got != wantEroded {
						t.Fatalf("erode pixel (%d,%d) = %#v, want %#v", x, y, got, wantEroded)
					}
				}
			}
		})
	}
}

// Source: filter_morphology_linear_rgb_scratch_allocation_failure_test.go
func TestSVGFilterMorphologyReleasesLinearInputAndOutputWhenScratchAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feMorphology",
			attrs: map[string]string{"radius": "1 1", "operator": "dilate"},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 41, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, converted input, and primitive output fit; morphology's
	// additional two-axis scratch surface must fail to allocate.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"morphology-linear-scratch": filter}
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "morphology-linear-scratch")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMorphology scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after morphology scratch failure = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after morphology scratch failure = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB morphology scratch allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "morphology-linear-scratch"); err != nil {
		t.Fatalf("sRGB feMorphology retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB morphology retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after morphology retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB morphology retry produced transparent output")
	}
}

// Source: filter_morphology_rgba_test.go
func TestMorphologyRGBAWithOffsetBoundsMatchesReference(t *testing.T) {
	bounds := image.Rect(-3, 2, 5, 8)
	for _, dilate := range []bool{false, true} {
		for _, radii := range [][2]int{{0, 0}, {1, 0}, {0, 2}, {1, 2}, {4, 5}} {
			src := morphologyTestSubImage(bounds, 3)
			tmp := morphologyTestSubImage(bounds, 7)
			dst := morphologyTestSubImage(bounds, 5)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					i := src.PixOffset(x, y)
					for ch := 0; ch < 4; ch++ {
						src.Pix[i+ch] = uint8((x*37 + y*61 + ch*83 + 511) & 255)
					}
				}
			}

			morphologyRGBA(dst, tmp, src, radii[0], radii[1], dilate)
			want := morphologyRGBAReference(src, radii[0], radii[1], dilate)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					gotIndex, wantIndex := dst.PixOffset(x, y), want.PixOffset(x, y)
					for ch := 0; ch < 4; ch++ {
						if got, expected := dst.Pix[gotIndex+ch], want.Pix[wantIndex+ch]; got != expected {
							t.Fatalf("dilate=%t radius=(%d,%d) pixel=(%d,%d) channel=%d: got %d, want %d",
								dilate, radii[0], radii[1], x, y, ch, got, expected)
						}
					}
				}
			}
		}
	}
}

func morphologyTestSubImage(bounds image.Rectangle, padding int) *image.RGBA {
	parentBounds := image.Rect(bounds.Min.X-padding, bounds.Min.Y-padding,
		bounds.Max.X+padding, bounds.Max.Y+padding)
	return image.NewRGBA(parentBounds).SubImage(bounds).(*image.RGBA)
}

func morphologyRGBAReference(src *image.RGBA, radiusX, radiusY int, dilate bool) *image.RGBA {
	bounds := src.Bounds()
	tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	width, height := bounds.Dx(), bounds.Dy()
	input := make([]uint8, max(width, height))

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ {
				input[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch]
			}
			line := morphologyLineReference(input[:width], radiusX, dilate)
			for x := 0; x < width; x++ {
				tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = line[x]
			}
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ {
				input[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			line := morphologyLineReference(input[:height], radiusY, dilate)
			for y := 0; y < height; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = line[y]
			}
		}
	}
	return dst
}

// Source: filter_morphology_transparent_gap_render_test.go
func TestSVGFilterMorphologyErodeUsesTransparentAlphaInGap(t *testing.T) {
	img := renderMorphologyTransparentGap(t, "erode")
	for x := 0; x < 5; x++ {
		if got := img.RGBAAt(x, 0); got.A != 0 {
			t.Errorf("erode pixel at (%d,0) = %#v, want transparent because the 3-pixel neighborhood includes transparent input", x, got)
		}
	}
}

func TestSVGFilterMorphologyDilateFillsTransparentGap(t *testing.T) {
	img := renderMorphologyTransparentGap(t, "dilate")
	for x := 0; x < 5; x++ {
		if got := img.RGBAAt(x, 0); got.A != 255 {
			t.Errorf("dilate pixel at (%d,0) = %#v, want opaque after the one-pixel gap is filled", x, got)
		}
	}
}

func renderMorphologyTransparentGap(t *testing.T, operator string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="morph" x="0" y="0" width="5" height="1" filterUnits="userSpaceOnUse">
				<feMorphology operator="` + operator + `" radius="1 0"/>
			</filter>
		</defs>
		<g filter="url(#morph)">
			<rect x="0" y="0" width="2" height="1" fill="red"/>
			<rect x="3" y="0" width="2" height="1" fill="red"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 1
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}
