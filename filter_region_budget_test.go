package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterEmptyRegionDoesNotAllocateSourceGraphic(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"width":       "0",
			"height":      "0",
		},
	}
	target := &svgNode{
		name:  "rect",
		attrs: map[string]string{"width": "2", "height": "2"},
	}
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with an empty region failed: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("temporary pixel budget = %d, want unchanged %d", budget.usedPixels, maxTemporarySurfacePixels)
	}
}


func TestSVGFilterFloodDoesNotAllocateUnusedSourceGraphic(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feFlood",
			attrs: map[string]string{"flood-color": "red"},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 4}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with an independent feFlood failed: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-4 {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, maxTemporarySurfacePixels-4)
	}
	if got := dst.RGBAAt(0, 0); got.R == 0 || got.A == 0 {
		t.Fatalf("feFlood output = %#v, want visible red", got)
	}
}



func TestSVGFilterIndependentPrimitiveChainAvoidsSourceGraphic(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{
				name: "feFlood",
				attrs: map[string]string{"flood-color": "red"},
			},
			{
				name: "feOffset",
				attrs: map[string]string{"dx": "0", "dy": "0"},
			},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 8}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with an independent primitive chain failed: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if got := dst.RGBAAt(0, 0); got.R == 0 || got.A == 0 {
		t.Fatalf("filter chain output = %#v, want visible red", got)
	}
}

func TestSVGFilterBlendSecondarySourceGraphicAllocatesSource(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feBlend", attrs: map[string]string{"in": "result", "in2": "SourceGraphic"}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with SourceGraphic as feBlend in2 failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("feBlend output = %#v, want visible output", got)
	}
}

func TestSVGFilterBlendSecondarySourceAlphaAllocatesSource(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feBlend", attrs: map[string]string{"in": "result", "in2": "SourceAlpha"}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with SourceAlpha as feBlend in2 failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("feBlend output = %#v, want visible output", got)
	}
}

func TestSVGFilterMergeNodeSourceAlphaAllocatesSource(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red"}},
			{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
			}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with SourceAlpha in feMergeNode failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("feMerge output = %#v, want visible output", got)
	}
}

func TestSVGFilterCompositeSecondarySourceAlphaAllocatesSource(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feComposite", attrs: map[string]string{"in": "result", "in2": "SourceAlpha", "operator": "in"}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with SourceAlpha as feComposite in2 failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("feComposite output = %#v, want visible output", got)
	}
}

func TestSVGFilterDisplacementMapSecondarySourceAlphaAllocatesSource(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feDisplacementMap", attrs: map[string]string{
				"in": "result", "in2": "SourceAlpha", "scale": "0",
			}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with SourceAlpha as displacement-map in2 failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("feDisplacementMap output = %#v, want visible output", got)
	}
}

func TestSVGFilterBlendLinearRGBReleasesTemporarySurfaces(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feBlend", attrs: map[string]string{"in": "result", "in2": "SourceAlpha"}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	// SourceGraphic, feFlood output, two linearRGB inputs, and blend output
	// coexist at the peak: five 2x2 temporary surfaces.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() in linearRGB mode failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("linearRGB feBlend output = %#v, want visible output", got)
	}
}

func TestSVGFilterCompositeLinearRGBReleasesTemporarySurfaces(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "result"}},
			{name: "feComposite", attrs: map[string]string{
				"in": "result", "in2": "SourceAlpha", "operator": "in",
			}},
		},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"},
	}
	// SourceGraphic, SourceAlpha, feFlood output, two linearRGB inputs,
	// and composite output coexist at the peak: six 2x2 surfaces.
	baseline := maxTemporarySurfacePixels - 24
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() in linearRGB mode failed: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget = %d, want restored baseline %d", budget.usedPixels, baseline)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("linearRGB feComposite output = %#v, want visible output", got)
	}
}

func TestFilterNeedsSourceGraphic(t *testing.T) {
	tests := []struct {
		name   string
		filter *svgNode
		want   bool
	}{
		{
			name: "flood only",
			filter: &svgNode{children: []*svgNode{{name: "feFlood"}}},
			want: false,
		},
		{
			name: "image followed by source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feImage"},
				{name: "feOffset", attrs: map[string]string{"in": "SourceGraphic"}},
			}},
			want: true,
		},
		{
			name: "secondary input references source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feBlend", attrs: map[string]string{"in": "result", "in2": "SourceGraphic"}},
			}},
			want: true,
		},
		{
			name: "merge node references source alpha",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
				}},
			}},
			want: true,
		},
		{
			name: "first primitive consumes current input",
			filter: &svgNode{children: []*svgNode{{name: "feGaussianBlur"}}},
			want: true,
		},
		{
			name: "descriptive children only",
			filter: &svgNode{children: []*svgNode{{name: "title"}, {name: "desc"}}},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tt.filter); got != tt.want {
				t.Fatalf("filterNeedsSourceGraphic() = %t, want %t", got, tt.want)
			}
		})
	}
}

// Consolidated related SVG filter tests.
func TestSVGFiltersWithDistinctReferencesCanReuseBudget(t *testing.T) {
	makeFilter := func(color string) *svgNode {
		return &svgNode{
			name: "filter",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0", "y": "0", "width": "2", "height": "2",
			},
			children: []*svgNode{
				{name: "feFlood", attrs: map[string]string{"flood-color": color}},
			},
		}
	}
	ids := map[string]*svgNode{
		"first":  makeFilter("red"),
		"second": makeFilter("blue"),
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{filterStack: make(map[string]bool)}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	for _, tc := range []struct {
		ref string
		want color.RGBA
	}{
		{ref: "first", want: color.RGBA{R: 255, A: 255}},
		{ref: "second", want: color.RGBA{B: 255, A: 255}},
	} {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, clipStack, budget, tc.ref); err != nil {
			t.Fatalf("applySVGFilter(%q) = %v", tc.ref, err)
		}
		if got := dst.RGBAAt(0, 0); got != tc.want {
			t.Fatalf("applySVGFilter(%q) pixel = %#v, want %#v", tc.ref, got, tc.want)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixel budget after %q = %d, want 0", tc.ref, budget.usedPixels)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("filter recursion stack after %q = %v, want empty", tc.ref, budget.filterStack)
		}
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after distinct filters = %v, want empty", useStack)
	}
	if len(clipStack) != 0 {
		t.Fatalf("clip reference stack after distinct filters = %v, want empty", clipStack)
	}
}

func TestFilterNeedsSourceGraphicForBuiltinInputKeywordMatrix(t *testing.T) {
	builtins := []string{
		"SourceGraphic",
		"SourceAlpha",
		"BackgroundImage",
		"BackgroundAlpha",
		"FillPaint",
		"StrokePaint",
	}
	for _, input := range builtins {
		t.Run("first single input "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feOffset", attrs: map[string]string{"in": input}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(%q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first dual primary "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feBlend", attrs: map[string]string{"in": input, "in2": "BackgroundAlpha"}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(primary %q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first dual secondary "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feComposite", attrs: map[string]string{"in": "BackgroundImage", "in2": input}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(secondary %q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first merge node "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": input}},
				}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(merge %q) = %v, want %v", input, got, want)
			}
		})
	}
}

func TestFilterNeedsSourceGraphicBuiltinInputsDoNotHideLaterSourceInputs(t *testing.T) {
	for _, input := range []string{"SourceGraphic", "SourceAlpha"} {
		t.Run(input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}},
				{name: "feOffset", attrs: map[string]string{"in": input}},
			}}
			if !filterNeedsSourceGraphic(filter) {
				t.Fatalf("filterNeedsSourceGraphic() = false, want true for later %s input", input)
			}
		})
	}
}

func TestFilterNeedsSourceGraphicTracksActualBuiltInInputs(t *testing.T) {
	tests := []struct {
		name   string
		filter *svgNode
		want   bool
	}{
		{
			name: "flood followed by implicit current input",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feGaussianBlur"},
			}},
			want: false,
		},
		{
			name: "image followed by implicit current input",
			filter: &svgNode{children: []*svgNode{
				{name: "feImage", attrs: map[string]string{"href": "data:image/png;base64,"}},
				{name: "feColorMatrix"},
			}},
			want: false,
		},
		{
			name: "first tile defaults to source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feTile"},
			}},
			want: true,
		},
		{
			name: "explicit source graphic on later primitive",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "previous"}},
			}},
			want: true,
		},
		{
			name: "explicit source alpha on later primitive",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feTile", attrs: map[string]string{"in": "SourceAlpha"}},
			}},
			want: true,
		},
		{
			name: "merge node source alpha",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
				}},
			}},
			want: true,
		},
		{
			name: "first merge node explicitly reads source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}},
				}},
			}},
			want: true,
		},
		{
			name: "later merge node omitted input reads current result",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode"},
				}},
			}},
			want: false,
		},
		{
			name: "empty filter preserves source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "title"},
				{name: "desc"},
			}},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tt.filter); got != tt.want {
				t.Fatalf("filterNeedsSourceGraphic() = %v, want %v", got, tt.want)
			}
		})
	}
}
