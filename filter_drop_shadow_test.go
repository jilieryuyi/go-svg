package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterDropShadowOffsetsAndCompositesSource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	source := img.RGBAAt(3, 3)
	if source.R < 240 || source.G > 10 || source.B > 10 || source.A < 240 {
		t.Fatalf("source graphic pixel = %#v, want opaque red over the shadow", source)
	}

	shadow := img.RGBAAt(7, 3)
	if shadow.B < 110 || shadow.R > 10 || shadow.G > 10 || shadow.A < 120 || shadow.A > 136 {
		t.Fatalf("drop shadow pixel = %#v, want half-alpha blue at the offset location", shadow)
	}

	if original := img.RGBAAt(7, 6); original.A != 0 {
		t.Fatalf("pixel outside source and shadow = %#v, want transparent", original)
	}
}

func TestSVGFilterDropShadowBlurProducesSoftAlphaEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16">
				<feDropShadow dx="3" dy="0" stdDeviation="1" flood-color="lime"/>
			</filter>
		</defs>
		<rect x="5" y="5" width="4" height="4" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 16

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	center := img.RGBAAt(10, 6)
	edge := img.RGBAAt(12, 6)
	if center.G < 200 || center.A < 200 {
		t.Fatalf("drop shadow center = %#v, want visible lime shadow", center)
	}
	if edge.A == 0 || edge.A >= center.A {
		t.Fatalf("drop shadow edge alpha = %d, center alpha = %d; want a partially transparent soft edge", edge.A, center.A)
	}
}

func TestSVGFilterDropShadowHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) (uint8, uint8, uint8, uint8) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="shadow" ` + colorInterpolation + `>
				<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#shadow)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatal(err)
		}
		got := img.RGBAAt(4, 4)
		return got.R, got.G, got.B, got.A
	}

	linearR, linearG, linearB, linearA := render("")
	srgbR, srgbG, srgbB, srgbA := render(`color-interpolation-filters="sRGB"`)
	if linearA != srgbA {
		t.Fatalf("drop-shadow alpha differs by color space: linearRGB=%d sRGB=%d", linearA, srgbA)
	}
	if linearR <= srgbR || linearB <= srgbB {
		t.Fatalf("default linearRGB drop-shadow composite = (%d,%d,%d,%d), sRGB = (%d,%d,%d,%d); want brighter linear-light channels", linearR, linearG, linearB, linearA, srgbR, srgbG, srgbB, srgbA)
	}
	if linearG != 0 || srgbG != 0 {
		t.Fatalf("unexpected green channel: linearRGB=%d sRGB=%d", linearG, srgbG)
	}
}

// Consolidated related test coverage.
func TestSVGDropShadowCompositesSourceAndShadowInSelectedColorSpace(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
				color-interpolation-filters="` + colorSpace + `">
				<feDropShadow dx="2" dy="1" stdDeviation="0"
					flood-color="#00ff00" flood-opacity=".5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="#ff0000" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 8})
		if err != nil {
			t.Fatalf("Render(%s): %v", colorSpace, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	sRGB := render("sRGB")
	linearRGB := render("linearRGB")
	if len(sRGB) != len(linearRGB) {
		t.Fatalf("rendered buffers differ in length: sRGB=%d linearRGB=%d", len(sRGB), len(linearRGB))
	}
	different := false
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("feDropShadow source/shadow compositing should differ between sRGB and linearRGB")
	}
}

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
