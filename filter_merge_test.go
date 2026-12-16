package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Source: filter_merge_budget_test.go
func TestSVGFilterReleasesMergeSurfaceWhenChildIsInvalid(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode"}, {name: "feOffset"}},
		}},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("filter error = %v, want ErrUnsupportedElement", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after invalid feMerge child", budget.usedPixels)
	}
}

func TestSVGFilterReleasesMergeSurfaceWhenNodeLimitIsExceeded(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	nodes := make([]*svgNode, 33)
	for i := range nodes {
		nodes[i] = &svgNode{name: "feMergeNode"}
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feMerge", children: nodes}},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("filter error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after merge node limit", budget.usedPixels)
	}
}

func TestSVGFilterReleasesMergeSurfaceWhenInputCannotBeResolved(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "MissingResult"}}},
		}},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if err == nil {
		t.Fatal("expected unresolved feMerge input error")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after unresolved merge input", budget.usedPixels)
	}
}

func TestSVGFilterReleasesMergeSurfaceWhenThereAreNoNodes(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feMerge"}},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if err == nil {
		t.Fatal("expected empty feMerge error")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after empty feMerge", budget.usedPixels)
	}
}

func TestSVGFilterReleasesEarlierSurfacesWhenLaterPrimitiveFails(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{
			{name: "feColorMatrix", attrs: map[string]string{
				"in": "SourceAlpha", "type": "saturate", "values": "0", "result": "alpha",
			}},
			{name: "feUnsupportedPrimitive"},
		},
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, node, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("filter error = %v, want ErrUnsupportedElement", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary budget leaked %d pixels after later primitive failed", budget.usedPixels)
	}
}

// Source: filter_merge_color_interpolation_test.go
func TestSVGFilterFeMergeDefaultsToLinearRGBAndHonorsSRGBOverride(t *testing.T) {
	render := func(t *testing.T, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-color-space" ` + filterAttrs + `>
					<feFlood flood-color="red" flood-opacity="0.5" result="bottom"/>
					<feFlood flood-color="blue" flood-opacity="0.5" result="top"/>
					<feMerge>
						<feMergeNode in="bottom"/>
						<feMergeNode in="top"/>
					</feMerge>
				</filter>
			</defs>
			<rect width="2" height="2" fill="white" filter="url(#merge-color-space)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge with filter attributes %q: %v", filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	defaultOutput := render(t, "")
	explicitLinear := render(t, `color-interpolation-filters="linearRGB"`)
	explicitSRGB := render(t, `color-interpolation-filters="sRGB"`)
	if defaultOutput != explicitLinear {
		t.Fatalf("default feMerge output = %v, explicit linearRGB = %v; default must be linearRGB", defaultOutput, explicitLinear)
	}
	if defaultOutput == explicitSRGB {
		t.Fatalf("default feMerge output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", defaultOutput)
	}
}

func TestSVGFilterFeMergeValidatesColorInterpolationForEmptyRegion(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "0", "height": "0",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "display-p3"},
			children: []*svgNode{{name: "feMergeNode"}},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool),
		&temporarySurfaceBudget{}, "filter",
	)
	if err == nil {
		t.Fatal("applySVGFilter() accepted invalid feMerge color interpolation in an empty region")
	}
}

// Source: filter_merge_color_space_inputs_test.go
func TestSVGFilterMergeConvertsEachInputInSelectedColorSpace(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3"
				color-interpolation-filters="` + colorSpace + `">
				<feFlood flood-color="#ff0000" flood-opacity=".5"
					x="0" y="0" width="4" height="3" result="red"/>
				<feFlood flood-color="#0000ff" flood-opacity=".5"
					x="0" y="0" width="4" height="3" result="blue"/>
				<feMerge>
					<feMergeNode in="red"/>
					<feMergeNode in="blue"/>
				</feMerge>
			</filter></defs>
			<rect x="0" y="0" width="4" height="3" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 3})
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
		t.Fatal("feMerge of overlapping translucent red and blue inputs should differ between sRGB and linearRGB")
	}
}

// Source: filter_merge_empty_named_node_region_render_test.go
func TestSVGFeMergeEmptyNamedNodeDoesNotWidenNonEmptyNodeRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="0" y="0" width="0" height="4" result="empty"/>
			<feFlood flood-color="blue" x="5" y="0" width="3" height="4" result="right"/>
			<feMerge>
				<feMergeNode in="empty"/>
				<feMergeNode in="right"/>
			</feMerge>
		</filter></defs>
		<rect width="8" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x < 5 {
				if got.A != 0 {
					t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the non-empty merge-node region", x, y, got)
				}
				continue
			}
			if got.B < 240 || got.A < 240 || got.R > 8 || got.G > 8 {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque blue from the non-empty merge node", x, y, got)
			}
		}
	}
}

// Source: filter_merge_fractional_negative_subregion_render_test.go
func TestSVGFeMergeFractionalNegativePrimitiveRegionIntersectsFilterClip(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
		<defs>
			<filter id="fractional-negative-merge" filterUnits="userSpaceOnUse"
				x="0.5" y="0.5" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" result="red-layer"/>
				<feMerge x="-0.75" y="1.25" width="3.5" height="2.5">
					<feMergeNode in="red-layer"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="8" height="7" fill="black" filter="url(#fractional-negative-merge)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 7))
	_, _, err := renderDocument(strings.NewReader(source), dst)
	if err != nil {
		t.Fatalf("render feMerge with fractional negative primitive region: %v", err)
	}

	visible := false
	for y := 0; y < 7; y++ {
		for x := 0; x < 8; x++ {
			got := dst.RGBAAt(x, y)
			// Primitive [-0.75, 2.75)×[1.25, 3.75) intersects
			// filter [0.5, 3.5)×[0.5, 3.5). Raster bounds are
			// conservatively x=[0,3), y=[1,4).
			inside := x >= 0 && x < 3 && y >= 1 && y < 4
			if inside && got.A != 0 {
				visible = true
				if got.R < 240 || got.G > 15 || got.B > 15 {
					t.Errorf("pixel inside clipped feMerge region at (%d,%d) = %#v, want red", x, y, got)
				}
			}
			if !inside && got.A != 0 {
				t.Errorf("pixel outside clipped feMerge region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if !visible {
		t.Fatal("expected visible feMerge output within fractional primitive/filter intersection")
	}
}

// Source: filter_merge_input_region_matrix_test.go
func TestFilterMergeInputRegionUsesOnlyMergeNodes(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	current := image.Rect(2, 3, 7, 9)
	first := image.Rect(10, 4, 14, 8)
	second := image.Rect(20, 13, 25, 18)
	named := map[string]image.Rectangle{
		"first": first,
		"second": second,
		"empty": {},
	}
	tests := []struct {
		name string
		children []*svgNode
		want image.Rectangle
	}{
		{
			name: "union named nodes",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
				{name: "title"},
				{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
			},
			want: first.Union(second),
		},
		{
			name: "omitted node input defaults to current",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
				{name: "feMergeNode"},
			},
			want: first.Union(current),
		},
		{
			name: "unresolved and forward node inputs default to current",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "not-yet-defined"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "defined-later"}},
			},
			want: current,
		},
		{
			name: "defined empty node remains empty",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
			},
			want: image.Rectangle{},
		},
		{
			name: "empty named node plus nonempty node unions only nonempty bounds",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
			},
			want: second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			primitive := &svgNode{name: "feMerge", children: tc.children}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
			if got != tc.want {
				t.Fatalf("feMerge input region = %v, want %v", got, tc.want)
			}
		})
	}
}

// Source: filter_merge_input_resolution_render_test.go
func TestSVGFilterFeMergeUnresolvedAndForwardInputsFallBackToCurrent(t *testing.T) {
	tests := []struct {
		name string
		filter string
		want [3]uint8
	}{
		{
			name: "unresolved first merge input falls back to source graphic",
			filter: `<feMerge><feMergeNode in="not-produced"/></feMerge>`,
			want: [3]uint8{255, 0, 0},
		},
		{
			name: "forward reference falls back to previous primitive result",
			filter: `<feFlood flood-color="lime"/><feMerge result="merge-result"><feMergeNode in="defined-later"/></feMerge><feFlood flood-color="blue" result="defined-later"/><feMerge><feMergeNode in="merge-result"/></feMerge>`,
			want: [3]uint8{0, 255, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs><filter id="f" color-interpolation-filters="sRGB">` + tt.filter + `</filter></defs>
				<rect width="3" height="3" fill="red" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			if got.R != tt.want[0] || got.G != tt.want[1] || got.B != tt.want[2] || got.A != 255 {
				t.Fatalf("center pixel = %#v, want opaque RGB %v", got, tt.want)
			}
		})
	}
}

func TestSVGFilterFeMergeUsesClosestPrecedingDuplicateResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="layer"/>
			<feFlood flood-color="blue" result="layer"/>
			<feMerge><feMergeNode in="layer"/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
		t.Fatalf("center pixel = %#v, want opaque blue from closest preceding result", got)
	}
}

// Source: filter_merge_linear_rgb_scratch_allocation_failure_test.go
func TestSVGFilterMergeReleasesOutputWhenLinearInputScratchAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 53, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the feMerge output fit, but the single reusable
	// linearRGB input-conversion scratch surface must fail to allocate.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"merge-linear-scratch": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-linear-scratch")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed feMerge scratch allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed feMerge = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB feMerge scratch allocation failure")
	}

	// The same output allocation fits in sRGB because no conversion scratch
	// is needed. This retry also proves the failed output reservation was
	// released even though scratch allocation failed after output allocation.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-linear-scratch"); err != nil {
		t.Fatalf("sRGB feMerge retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB feMerge retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB feMerge retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_merge_linear_rgb_scratch_budget_test.go
func TestSVGFilterMergeReleasesLinearRGBScratchWhenAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}}},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 91, A: 255})
	before := append([]byte(nil), dst.Pix...)
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"merge-budget": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-budget")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed linearRGB feMerge = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed feMerge = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB feMerge scratch allocation failure")
	}

	// sRGB reuses the same merge output without allocating a converted-input
	// scratch surface, so it must fit the exact same remaining budget.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-budget"); err != nil {
		t.Fatalf("sRGB feMerge retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB feMerge retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 || got.R < 240 {
		t.Fatalf("feMerge retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_merge_named_input_union_subregion_render_test.go
// feMerge's default primitive subregion is the union of every feMergeNode
// input, including independently named results with disjoint bounds.
func TestSVGFilterMergeDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="merge-two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#merge-two-input-union)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left merge pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right merge pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside merge input union (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_merge_omitted_node_current_subregion_render_test.go
func TestFeMergeOmittedNodeInputUsesPreviousResultInsideSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="white" filter="url(#merge-current)"/>
		</g>
		<defs>
			<filter id="merge-current" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue-layer"/>
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode/>
					<feMergeNode in="BackgroundAlpha"/>
				</feMerge>
			</filter>
		</defs>
	</svg>`

	img := image.NewRGBA(image.Rect(0, 0, 6, 4))
	_, _, err := renderDocument(strings.NewReader(source), img)
	if err != nil {
		t.Fatalf("Render feMerge with omitted node input: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 3
			if !inside {
				if got.A < 126 || got.A > 130 || got.R <= got.G || got.R <= got.B {
					t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
				}
				continue
			}
			if got.A < 188 || got.A > 194 || got.B <= got.R || got.B <= got.G {
				t.Errorf("feMerge pixel (%d,%d) = %#v, want previous blue result composited with BackgroundAlpha", x, y, got)
			}
		}
	}
}

// Source: filter_merge_ordered_alpha_subregion_render_test.go
func TestSVGFilterFeMergePreservesOrderedAlphaInsideExplicitSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="ordered-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" result="red-layer"/>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue-layer"/>
				<feFlood flood-color="lime" flood-opacity="0" result="transparent-layer"/>
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode in="red-layer"/>
					<feMergeNode in="blue-layer"/>
					<feMergeNode in="transparent-layer"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="6" height="4" fill="white" filter="url(#ordered-merge)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render ordered feMerge with explicit subregion: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 3
			if !inside {
				if got.A != 0 {
					t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want transparent", x, y, got)
				}
				continue
			}
			if got.R < 61 || got.R > 67 || got.G != 0 || got.B < 125 || got.B > 131 || got.A < 188 || got.A > 194 {
				t.Errorf("ordered feMerge pixel (%d,%d) = %#v, want premultiplied RGBA near (64,0,128,191)", x, y, got)
			}
		}
	}
}

// Source: filter_merge_repeated_input_render_test.go
// feMerge composites merge nodes in document order. Referencing the same
// partially transparent named result twice must composite it twice rather
// than deduplicating inputs or treating the node list as a set.
func TestSVGFilterFeMergeCompositesRepeatedInputTwice(t *testing.T) {
	render := func(nodes string) [4]uint8 {
		t.Helper()
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
			<defs><filter id="f" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" result="half"/>
				<feMerge>` + nodes + `</feMerge>
			</filter></defs>
			<rect width="3" height="3" fill="white" filter="url(#f)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 3, Height: 3})
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		got := img.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	once := render(`<feMergeNode in="half"/>`)
	twice := render(`<feMergeNode in="half"/><feMergeNode in="half"/>`)
	if once[3] < 126 || once[3] > 129 {
		t.Fatalf("single input alpha = %d, want approximately 128", once[3])
	}
	if twice[3] < 190 || twice[3] > 193 {
		t.Fatalf("repeated input alpha = %d, want approximately 192 after source-over twice", twice[3])
	}
	if twice[0] < 190 || twice[0] > 193 || twice[1] != 0 || twice[2] != 0 {
		t.Fatalf("repeated input pixel = %v, want premultiplied opaque-red contribution near [192 0 0 192]", twice)
	}
	if twice[3] <= once[3] {
		t.Fatalf("repeated input alpha %d did not exceed single input alpha %d", twice[3], once[3])
	}
}

// Source: filter_merge_transparency_test.go
func TestSVGFilterMergePreservesAlphaAcrossNamedTransparentLayers(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="0.5" result="redLayer"/>
			<feFlood flood-color="blue" flood-opacity="0.5" result="blueLayer"/>
			<feFlood flood-color="lime" flood-opacity="0" result="transparentLayer"/>
			<feMerge>
				<feMergeNode in="redLayer"/>
				<feMergeNode in="blueLayer"/>
				<feMergeNode in="transparentLayer"/>
			</feMerge>
		</filter></defs>
		<rect width="8" height="8" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render transparent named merge layers: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// feMerge composites each node over the preceding result. Half-alpha
	// blue over half-alpha red yields premultiplied (64, 0, 128, 191).
	// A fully transparent final node must leave those channels unchanged.
	if got.R < 61 || got.R > 67 || got.G != 0 || got.B < 125 || got.B > 131 || got.A < 188 || got.A > 194 {
		t.Fatalf("transparent named merge output = %#v, want premultiplied RGBA near (64,0,128,191)", got)
	}
}

// --- Consolidated from filter_first_merge_implicit_source_background_subregion_render_test.go ---
func TestFirstFeMergeImplicitSourceGraphicAndBackgroundImageRespectSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="blue" filter="url(#first-merge)"/>
		</g>
		<defs>
			<filter id="first-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode/>
					<feMergeNode in="BackgroundImage"/>
				</feMerge>
			</filter>
		</defs>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render first-primitive feMerge fixture: %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 2 && x < 4 && y >= 1 && y < 3 {
				if got.B < 100 || got.R < 100 || got.G > 15 || got.A < 240 {
					t.Errorf("first feMerge output at (%d,%d) = %#v, want opaque blend of SourceGraphic and BackgroundImage", x, y, got)
				}
				continue
			}
			if got.R < 250 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel outside first feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

// Consolidated background-input coverage for the same SVG filter primitive.
// --- Consolidated from background_feMerge_background_inputs_order_test.go ---
func TestFeMergePreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-backdrop">
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#merge-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge inputs %s then %s: %v", first, second, err)
		}
		return dst.RGBAAt(0, 0).R
	}

	// feMergeNode order is painter order: the second input is composited
	// over the first. BackgroundAlpha is transparent black carrying only
	// the backdrop's 128 alpha; BackgroundImage retains the red color.
	imageOverAlpha := render(t, "BackgroundAlpha", "BackgroundImage")
	alphaOverImage := render(t, "BackgroundImage", "BackgroundAlpha")

	if imageOverAlpha < 250 {
		t.Fatalf("BackgroundImage over BackgroundAlpha red channel = %d, want near 255", imageOverAlpha)
	}
	if alphaOverImage < 100 || alphaOverImage > 120 {
		t.Fatalf("BackgroundAlpha over BackgroundImage red channel = %d, want approximately 109", alphaOverImage)
	}
	if imageOverAlpha <= alphaOverImage+100 {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha merge order had insufficient effect: image-over-alpha=%d alpha-over-image=%d", imageOverAlpha, alphaOverImage)
	}
}

// --- Consolidated from background_feMerge_default_source_input_test.go ---
func TestFilterNeedsSourceGraphicForOmittedFirstFeMergeNode(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode"},
		}},
	}}
	if !filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = false, want true for omitted first-primitive feMergeNode input")
	}
}

func TestFilterDoesNotNeedSourceGraphicForBackdropOnlyFirstFeMerge(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = true, want false when first feMerge consumes only backdrop inputs")
	}
}

func TestFeMergeOmittedFirstNodeUsesSourceGraphicAlongsideBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="merge-default-source">
				<feMerge>
					<feMergeNode in="BackgroundAlpha"/>
					<feMergeNode/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#merge-default-source)"/>
		</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feMerge with omitted first-primitive input: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("merged pixel = %#v, want opaque blue SourceGraphic painted after BackgroundAlpha", got)
	}
}

// --- Consolidated from background_feMerge_dual_background_then_default_input_test.go ---
func TestFeMergeDualBackgroundReadsKeepDefaultNodeInputAsPreviousResult(t *testing.T) {
	render := func(t *testing.T, explicitDefault bool) *image.RGBA {
		t.Helper()
		defaultInput := ""
		if explicitDefault {
			defaultInput = ` in="alpha-gated"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-dual-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated"/>
					<feMerge>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode` + defaultInput + `/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-dual-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge with explicitDefault=%t: %v", explicitDefault, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("omitted feMergeNode in did not reuse previous primitive result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
}

// --- Consolidated from background_feMerge_feComposite_feBlend_background_chain_test.go ---
func TestDualBackgroundSnapshotAcrossFeMergeCompositeBlendChain(t *testing.T) {
	render := func(t *testing.T, explicitBlendInput bool) *image.RGBA {
		t.Helper()
		blendInput := ""
		if explicitBlendInput {
			blendInput = ` in="composited-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
			<defs>
				<filter id="dual-background-chain">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite result="composited-backdrop"
						in2="BackgroundAlpha" operator="in"/>
					<feBlend` + blendInput + ` in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="3" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="3" height="2" fill="#2860d0"
					filter="url(#dual-background-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render dual-background feMerge/feComposite/feBlend chain (explicitBlendInput=%t): %v", explicitBlendInput, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feBlend input diverged from previous feComposite result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(1, 0).A == 0 {
		t.Fatal("three-primitive dual-background chain unexpectedly produced transparent output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_mixed_background_lookup_reuse_test.go ---
func TestFeMergeLinearRGBAlternatingBackgroundInputsReuseSnapshotsAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 160, G: 48, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "white"}}
	// Only the merge output, one lazily materialized BackgroundAlpha snapshot,
	// and one reusable linearRGB conversion scratch surface are required.
	// Repeated BackgroundAlpha nodes must share the snapshot; BackgroundImage
	// nodes borrow the immutable backdrop and must not allocate copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with alternating BackgroundImage/BackgroundAlpha inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after mixed backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("mixed backdrop merge mutated or replaced caller backdrop state")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after mixed backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("mixed backdrop merge produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_named_result_backdrop_chain_test.go ---
func TestFeMergeLinearRGBNamedAlphaResultAndBackdropInputsRemainReusable(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{
				"color-interpolation-filters": "linearRGB",
			}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"}}
	// SourceGraphic, the named feComposite result, one lazy BackgroundAlpha
	// snapshot, the feMerge output, and its reusable linearRGB conversion
	// scratch are allocated alongside the two feComposite conversion inputs.
	// The exact seven-surface budget prevents duplicate backdrop snapshots
	// and per-node conversion scratch allocations.
	baseline := maxTemporarySurfacePixels - 28
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with named alpha result and backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after named-result backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("named-result backdrop merge mutated or replaced caller background")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after named-result backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("named-result backdrop merge produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_node_limit_rollback_test.go ---
func TestFeMergeLinearRGBNodeLimitReleasesScratchAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	before := append([]byte(nil), dst.Pix...)
	nodes := make([]*svgNode, 33)
	for i := range nodes {
		nodes[i] = &svgNode{name: "feMergeNode"}
	}
	merge := &svgNode{
		name: "feMerge",
		attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
		children: nodes,
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{merge}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	budget := &temporarySurfaceBudget{filterStack: make(map[string]bool)}
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("linearRGB feMerge with 33 nodes error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after linearRGB node-limit failure = %d, want 0 (including conversion scratch)", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after node-limit failure = %v, want empty", budget.filterStack)
	}
	if string(dst.Pix) != string(before) {
		t.Fatal("linearRGB feMerge node-limit failure partially changed destination")
	}

	merge.children = merge.children[:32]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry with supported node count: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB retry = %d, want 0", budget.usedPixels)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful linearRGB feMerge retry produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_scratch_allocation_rollback_test.go ---
func TestFeMergeLinearRGBScratchAllocationFailureRollsBackInputsAndOutput(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, BackgroundAlpha, and the merge output each reserve four
	// pixels. The linearRGB per-node conversion scratch surface is next and
	// must fail at this limit, rolling back all three earlier allocations.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed linearRGB feMerge partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after linearRGB scratch allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("linearRGB feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed linearRGB feMerge mutated caller backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry after scratch allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful linearRGB feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful linearRGB feMerge retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_named_alpha_result_order_test.go ---
func TestFeMergePreservesNamedBackgroundAlphaResultOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) color.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="named-merge">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#named-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render named BackgroundAlpha result merge %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got
	}

	// The named result contains the BackgroundAlpha-masked blue source.
	// Reversing its position relative to BackgroundImage must reverse which
	// color dominates while retaining the same combined coverage.
	namedOverImage := render(t, "BackgroundImage", "alpha-derived")
	imageOverNamed := render(t, "alpha-derived", "BackgroundImage")

	if namedOverImage.A < 185 || namedOverImage.A > 200 {
		t.Fatalf("named result over BackgroundImage alpha = %d, want approximately 192", namedOverImage.A)
	}
	if imageOverNamed.A < 185 || imageOverNamed.A > 200 {
		t.Fatalf("BackgroundImage over named result alpha = %d, want approximately 192", imageOverNamed.A)
	}
	if namedOverImage.B <= namedOverImage.R {
		t.Fatalf("named result should dominate blue when painted last: RGBA=(%d,%d,%d,%d)", namedOverImage.R, namedOverImage.G, namedOverImage.B, namedOverImage.A)
	}
	if imageOverNamed.R <= imageOverNamed.B {
		t.Fatalf("BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", imageOverNamed.R, imageOverNamed.G, imageOverNamed.B, imageOverNamed.A)
	}
}

// --- Consolidated from background_feMerge_named_alpha_subregion_test.go ---
func TestFeMergeNamedBackgroundAlphaResultRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="merge-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-derived"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="alpha-derived"/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#merge-subregion)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render named BackgroundAlpha result in feMerge subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel inside feMerge subregion = %#v, want opaque blue named result over backdrop", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop", point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_feMerge_named_result_late_allocation_failure_retry_test.go ---
func TestFeMergeNamedResultsAndBackdropSnapshotRollbackAfterLaterAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 40, A: 192})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 30, G: 80, B: 160, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-derived", "in2": "merged-backdrop", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "#2860d0"}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	// Before the final primitive's output allocation, the invocation needs:
	// SourceGraphic (4), the first composite's two conversion inputs and output
	// (12), BackgroundAlpha (4), the merge output and conversion scratch (8),
	// and the final composite's two conversion inputs (8): 36 pixels total.
	// Leave exactly that capacity so the final output allocation must fail.
	baseline := maxTemporarySurfacePixels - 36
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	dstBefore := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil, ids,
			make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later named-result composite allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("late allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after late allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || len(budget.filterStack) != 0 {
		t.Fatalf("late allocation failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late allocation failure mutated caller backdrop")
	}

	// Recover capacity without changing the filter graph; the same named
	// results and backdrop snapshot must be recreated successfully.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after late named-result allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop or leaked filter state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish filter output")
	}
}

// --- Consolidated from background_feMerge_named_results_survive_linear_rgb_followup_test.go ---
func TestFeMergeLinearRGBPreservesEarlierAndMergeNamedResultsForLaterPrimitive(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-result-lifetime">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge color-interpolation-filters="` + colorSpace + `" result="merged-backdrop">
						<feMergeNode in="alpha-derived"/>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite in="alpha-derived" in2="merged-backdrop" operator="over" color-interpolation-filters="` + colorSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="#2860d0" filter="url(#merge-result-lifetime)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render %s feMerge named-result follow-up: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	for name, got := range map[string][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got[3] == 0 {
			t.Fatalf("%s follow-up primitive could not read named results: output=%v", name, got)
		}
		if got[0] == 0 && got[1] == 0 && got[2] == 0 {
			t.Fatalf("%s follow-up primitive produced black from named results: output=%v", name, got)
		}
	}
	if srgb == linear {
		t.Fatalf("linearRGB merge/follow-up did not affect named-result chain: both outputs=%v", srgb)
	}
}

// --- Consolidated from background_feMerge_nested_feimage_failure_retry_test.go ---
func TestNestedFeImageFeMergeFailureRestoresSurfacesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-masked",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0",
				"width": "2", "height": "2", "result": "nested-image",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "nested-image"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
			{name: "feUnsupported"},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	budget := &temporarySurfaceBudget{
		background:  background,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	feImageStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage/feMerge filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("nested feImage/feMerge failure changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after failure: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}

	// Remove only the injected failure. Reuse the same graph, references,
	// recursion maps, and budget to prove the failed evaluation left no stale state.
	outerFilter.children = outerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer"); err != nil {
		t.Fatalf("nested feImage/feMerge retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful nested feImage/feMerge retry changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after retry: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("successful nested feImage/feMerge retry produced no visible output")
	}
}

// --- Consolidated from background_feMerge_nested_feimage_order_test.go ---
func TestFeMergePreservesNestedFeImageAndBackgroundImageOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) color.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="inner-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="outer-merge">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
				<rect id="nested-target" width="2" height="2" fill="lime" filter="url(#inner-alpha)"/>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#outer-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage feMerge inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got
	}

	// The referenced lime element is rendered in an isolated feImage surface.
	// Its inner filter consumes the caller's BackgroundAlpha snapshot, but
	// must not publish its intermediate surface into the caller's backdrop.
	nestedOverBackdrop := render(t, "BackgroundImage", "nested-image")
	backdropOverNested := render(t, "nested-image", "BackgroundImage")

	if nestedOverBackdrop.A < 185 || nestedOverBackdrop.A > 200 {
		t.Fatalf("nested feImage over BackgroundImage alpha = %d, want approximately 192", nestedOverBackdrop.A)
	}
	if backdropOverNested.A < 185 || backdropOverNested.A > 200 {
		t.Fatalf("BackgroundImage over nested feImage alpha = %d, want approximately 192", backdropOverNested.A)
	}
	if nestedOverBackdrop.G <= nestedOverBackdrop.R {
		t.Fatalf("nested lime feImage should dominate green when painted last: RGBA=(%d,%d,%d,%d)", nestedOverBackdrop.R, nestedOverBackdrop.G, nestedOverBackdrop.B, nestedOverBackdrop.A)
	}
	if backdropOverNested.R <= backdropOverNested.G {
		t.Fatalf("red BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", backdropOverNested.R, backdropOverNested.G, backdropOverNested.B, backdropOverNested.A)
	}
}

// --- Consolidated from background_feMerge_nested_feimage_subregion_test.go ---
func TestNestedFeImageFeMergeRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feImage href="#nested-target" x="0" y="0" width="4" height="4"
					result="nested-image"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="nested-image"/>
				</feMerge>
			</filter>
			<rect id="nested-target" width="4" height="4" fill="lime"
				filter="url(#inner-alpha)"/>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage merge primitive subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel inside nested feImage feMerge subregion = %#v, want opaque lime", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside nested feImage feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop",
				point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_feMerge_partial_background_input_allocation_rollback_test.go ---
func TestFeMergeSourceAlphaAllocationFailureReleasesEarlierBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 30, B: 10, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
		}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, the feMerge output, and BackgroundAlpha fit. The
	// subsequent SourceAlpha lookup inside the merge-node loop must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("feMerge SourceAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed feMerge filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial feMerge input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed feMerge filter mutated pinned backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("feMerge retry after partial input failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful feMerge retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_repeated_dual_background_late_failure_retry_test.go ---
func TestFeMergeRepeatedDualBackgroundSnapshotReleasedAfterLaterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	beforeBackdrop := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-backdrop", "in2": "SourceGraphic", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue",
	}}
	// SourceGraphic, the merge output, and one shared BackgroundAlpha snapshot\n\t// consume twelve pixels. The following feBlend output must fail.\n\tbaseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	beforeDst := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later primitive allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("later primitive failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after later failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("later failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("later primitive failure mutated the pinned BackgroundImage")
	}

	// The failed invocation must release its cached alpha and merge output.
	// A retry with the same graph and restored capacity must rematerialize the
	// alpha from the still-current caller backdrop and publish the final result.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after repeated dual-background feMerge failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("successful retry mutated caller BackgroundImage")
	}
	if bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("successful retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_repeated_dual_background_snapshot_budget_test.go ---
func TestFeMergeRepeatedDualBackgroundInputsReuseSingleAlphaSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	before := append([]byte(nil), backdrop.Pix...)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// sRGB feMerge needs only its output surface and one lazily materialized
	// BackgroundAlpha snapshot. Repeated nodes must reuse that snapshot, while
	// BackgroundImage nodes borrow the original immutable backdrop.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"merge": filter}, make(map[string]bool),
		make(map[string]bool), budget, "merge"); err != nil {
		t.Fatalf("apply feMerge with repeated dual Background inputs: %v", err)
	}

	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after repeated dual-background feMerge = %d, want restored baseline %d",
			budget.usedPixels, baseline)
	}
	if budget.background == nil || budget.background.surface != backdrop {
		t.Fatal("feMerge replaced the caller's Background snapshot")
	}
	if !bytes.Equal(backdrop.Pix, before) {
		t.Fatal("feMerge mutated the caller's BackgroundImage surface")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("repeated dual-background feMerge produced transparent output")
	}
}

// --- Consolidated from background_feMerge_then_feComposite_background_alpha_test.go ---
func TestFeMergeDualBackgroundSnapshotIsSharedWithFollowingFeComposite(t *testing.T) {
	render := func(t *testing.T, explicitPrimary bool) *image.RGBA {
		t.Helper()
		primary := ""
		if explicitPrimary {
			primary = ` in="merged-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-then-composite">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite` + primary + ` in2="BackgroundAlpha"
						operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-then-composite)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge followed by feComposite (explicitPrimary=%t): %v", explicitPrimary, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feComposite input diverged from named feMerge result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(0, 0).A == 0 {
		t.Fatal("feMerge/feComposite pipeline unexpectedly produced a transparent result")
	}
}

// --- Consolidated from background_feMerge_unavailable_fallback_late_failure_retry_test.go ---
func TestUnavailableBackdropFeMergeFallbackReleasedAfterLateFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-fallback"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-fallback", "in2": "MissingMergeResult", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	// The merge output, shared transparent fallback, and final blend output
	// each need four pixels. Keep exactly that capacity for the retry.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if err == nil || errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("late unresolved merge result error = %v, want unresolved-input error", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late feMerge Filter failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after late feMerge failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge failure: %v", budget.filterStack)
	}

	// Repair only the second primitive's input and retry with the same budget.
	filter.children[1].attrs["in2"] = "BackgroundImage"
	if err := apply(); err != nil {
		t.Fatalf("retry after feMerge fallback cleanup: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after successful feMerge retry = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge retry: %v", budget.filterStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish Filter output")
	}
}

// --- Consolidated from background_feMerge_unavailable_linear_rgb_fallback_budget_test.go ---
func TestUnavailableBackdropFeMergeLinearRGBReusesOneFallbackAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}
	dst := image.NewRGBA(bounds)
	// The invocation needs exactly one merge output, one shared transparent
	// fallback for both backdrop keywords, and one reusable linearRGB scratch
	// surface. Repeated nodes must not allocate additional fallback copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with unavailable backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after unavailable linearRGB merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack after merge = %v, want empty", budget.filterStack)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black", x, y, got)
			}
		}
	}
}
