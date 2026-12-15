package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterGaussianBlurReleasesLinearRGBInputAndOutputWhenScratchAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feGaussianBlur",
			attrs: map[string]string{"stdDeviation": "1"},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, the linearRGB conversion input, and the primitive output
	// fit exactly. The additional two-axis blur scratch Surface must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"gaussian": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "gaussian")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB two-axis blur scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed linearRGB blur = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed linearRGB blur = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB blur scratch allocation failure")
	}

	// sRGB removes the conversion Surface. The output and blur scratch now fit
	// in the exact same remaining budget and prove all failed allocations were
	// released during unwind.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "gaussian"); err != nil {
		t.Fatalf("sRGB GaussianBlur retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blur retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blur retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB GaussianBlur retry produced a transparent output pixel")
	}
}

func TestSVGFilterGaussianBlurOneAxisReleasesLinearRGBInputWhenOutputAllocationFails(t *testing.T) {
	for _, deviation := range []string{"1 0", "0 1"} {
		t.Run(deviation, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
					"color-interpolation-filters": "linearRGB",
				},
				children: []*svgNode{{
					name: "feGaussianBlur",
					attrs: map[string]string{"stdDeviation": deviation},
				}},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			dst.SetRGBA(0, 0, color.RGBA{G: 61, A: 255})
			before := append([]byte(nil), dst.Pix...)

			// SourceGraphic and the linearRGB input conversion fit; the
			// primitive output allocation must fail. One-axis blur itself
			// requires no additional Gaussian scratch Surface.
			baseline := maxTemporarySurfacePixels - 8
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			ids := map[string]*svgNode{"one-axis-gaussian": filter}

			err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "one-axis-gaussian")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("linearRGB one-axis blur output allocation error = %v, want ErrTemporaryPixelLimit", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after failed one-axis blur = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after failed one-axis blur = %v, want empty", budget.filterStack)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("destination changed after one-axis blur output allocation failure")
			}

			filter.attrs["color-interpolation-filters"] = "sRGB"
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "one-axis-gaussian"); err != nil {
				t.Fatalf("sRGB one-axis blur retry after allocation failure = %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after one-axis retry = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after one-axis retry = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("sRGB one-axis blur retry produced a transparent output pixel")
			}
		})
	}
}
