package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

// Source: filter_dropshadow_blur_scratch_budget_test.go
func TestSVGFilterDropShadowBlurScratchReleasesBeforeNextPrimitive(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0.25", "dy": "-0.25", "stdDeviation": "1",
				"color-interpolation-filters": "sRGB",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"mode": "normal", "color-interpolation-filters": "linearRGB",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// The first primitive peaks at 16 pixels: SourceGraphic, its initial
	// output, the alpha surface promoted to the final DropShadow output, and a
	// blur scratch surface. The next linearRGB blend needs two converted inputs
	// and an output in addition to SourceGraphic and the retained DropShadow
	// output (20 pixels total). Leave exactly 16 pixels available.
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	ids := map[string]*svgNode{"shadow": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB blend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after rejected chain = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after rejected chain = %v, want empty", budget.filterStack)
	}

	// Switching the blend to sRGB avoids its two converted input surfaces.
	// The same budget must permit a retry after every transient and promoted
	// surface from the failed invocation has been released.
	filter.children[1].attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("sRGB blend retry after budget rejection = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
	}
}

// Source: filter_dropshadow_default_input_render_test.go
func TestSVGFilterDropShadowFirstPrimitiveOmittedInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("first feDropShadow with omitted in differs from explicit SourceGraphic")
	}
}

func TestSVGFilterDropShadowAfterPrimitiveOmittedInputMatchesCurrent(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feFlood flood-color="red" x="2" y="2" width="3" height="3" result="paint"/>
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="16" height="8" fill="white" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("paint")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("feDropShadow after a prior primitive with omitted in differs from explicit previous result")
	}
}

// Source: filter_dropshadow_linear_rgb_input_allocation_failure_test.go
func TestSVGFilterDropShadowReleasesPromotedOutputWhenLinearInputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDropShadow",
			attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "0",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 59, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, the initial primitive output, and the promoted alpha
	// output fit; the final linearRGB source conversion must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"drop-shadow-linear-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "drop-shadow-linear-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDropShadow source conversion error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed drop-shadow conversion = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed drop-shadow conversion = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB drop-shadow conversion allocation failure")
	}

	// The sRGB retry uses no conversion scratch and must succeed with the
	// same remaining budget after the promoted output has been released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "drop-shadow-linear-input"); err != nil {
		t.Fatalf("sRGB feDropShadow retry after conversion allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB drop-shadow retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after drop-shadow retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB drop-shadow retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_dropshadow_one_axis_budget_test.go
func TestSVGFilterDropShadowOneAxisBlurFitsWithoutScratchSurface(t *testing.T) {
	for _, tc := range []struct {
		name, deviation string
	}{
		{name: "horizontal", deviation: "1 0"},
		{name: "vertical", deviation: "0 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
				},
				children: []*svgNode{
					{name: "feDropShadow", attrs: map[string]string{
						"dx": "0.25", "dy": "-0.25", "stdDeviation": tc.deviation,
						"color-interpolation-filters": "sRGB",
					}},
				},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}

			// A one-axis blur writes directly into the primitive output. Only
			// SourceGraphic, the initial output, and the alpha surface are live
			// at peak; unlike a two-axis blur, it must not allocate scratch.
			baseline := maxTemporarySurfacePixels - 12
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			ref := "one-axis-shadow-" + tc.name
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{ref: filter}, make(map[string]bool),
				make(map[string]bool), budget, ref); err != nil {
				t.Fatalf("one-axis feDropShadow at exact surface budget: %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after one-axis blur = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after one-axis blur = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("one-axis DropShadow produced a transparent output for an opaque source")
			}
		})
	}
}

// Source: filter_dropshadow_partial_allocation_cleanup_test.go
func TestSVGFilterDropShadowReleasesSurfacesWhenBlurAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "1",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"shadow": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("blurred feDropShadow error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed drop-shadow blur = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed drop shadow = %v, want empty", budget.filterStack)
	}

	// A zero-radius sRGB shadow does not need the extra blur or conversion
	// surfaces, so it can reuse the exact budget after the failed attempt.
	filter.children[0].attrs["stdDeviation"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("zero-radius feDropShadow retry = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after drop-shadow retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after drop-shadow retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("drop-shadow retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_dropshadow_promoted_surface_budget_test.go
func TestSVGFilterDropShadowPromotedAlphaSurfaceRemainsBudgeted(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "0",
			}},
			{name: "feOffset", attrs: map[string]string{
				"dx": "0.5", "dy": "0",
				"color-interpolation-filters": "linearRGB",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic + the promoted DropShadow alpha output + the fractional
	// linearRGB Offset input and output require 16 pixels at peak. Leave only
	// 15 available: the second primitive must fail rather than undercount the
	// still-live promoted output surface.
	baseline := maxTemporarySurfacePixels - 15
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	ids := map[string]*svgNode{"shadow": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("fractional linearRGB Offset error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after rejected chain = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after rejected chain = %v, want empty", budget.filterStack)
	}

	// Integer offsets do not need the extra linearRGB input surface. The same
	// budget must therefore permit a retry once the failed chain is unwound.
	filter.children[1].attrs["dx"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("integer Offset retry after budget rejection = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
	}
}
