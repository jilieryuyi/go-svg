package svg2image

import (
	"image"
	"reflect"
	"testing"
)

func TestSVGFilterDependencyPlanNamedAndDefaultInputs(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "2", "result": "blurred"}},
		{name: "feOffset", attrs: map[string]string{"in": "blurred", "dx": "3", "result": "shifted"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "SourceGraphic", "result": "combined"}},
		{name: "feColorMatrix", attrs: map[string]string{"result": "final"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "shifted", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: -1, InputName: "SourceGraphic", InputSlot: "in2"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanForwardAndUnresolvedReferencesFallback(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"in": "future", "result": "first"}},
		{name: "feOffset", attrs: map[string]string{"in": "missing", "result": "second"}},
		{name: "feBlend", attrs: map[string]string{"in": "first", "in2": "future"}},
		{name: "feColorMatrix", attrs: map[string]string{"result": "future"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 0, InputName: "first", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT", InputSlot: "in2"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanMergeInputsAndDisplayNone(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"result": "paint"}},
		{name: "feOffset", attrs: map[string]string{"result": "hidden", "display": "none"}},
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "paint"}},
			{name: "feMergeNode", attrs: map[string]string{"in": ""}},
			{name: "feMergeNode", attrs: map[string]string{"in": "later"}},
		}, attrs: map[string]string{"result": "merged"}},
		{name: "feOffset", attrs: map[string]string{"result": "later"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "paint", InputSlot: "merge"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "merge"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "merge"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanRejectsInvalidFilter(t *testing.T) {
	if _, err := svgFilterDependencyPlan(&svgNode{name: "svg"}); err == nil {
		t.Fatal("expected non-filter node to be rejected")
	}
}

func TestSVGFilterRequiredPrimitiveDependenciesWalksBackwards(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"result": "blurred"}},
		{name: "feOffset", attrs: map[string]string{"in": "blurred", "result": "shifted"}},
		{name: "feFlood", attrs: map[string]string{"result": "independent"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "independent"}},
	}}
	got, err := svgFilterRequiredPrimitiveDependencies(filter, 3)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 3, SourceIndex: 1, InputName: "shifted", InputSlot: "in"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "independent", InputSlot: "in2"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred", InputSlot: "in"},
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("reverse dependencies = %#v; want %#v", got, want) }
}

func TestSVGFilterRequiredPrimitiveDependenciesRejectsInvalidIndex(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feFlood"}}}
	for _, index := range []int{-1, 1} {
		if _, err := svgFilterRequiredPrimitiveDependencies(filter, index); err == nil {
			t.Fatalf("expected output primitive index %d to fail", index)
		}
	}
}

func TestSVGFilterDependencyPlanOmittedSecondaryInputUsesSourceGraphic(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood"},
		{name: "feBlend"},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: -1, InputName: "SourceGraphic", InputSlot: "in2"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsPropagatesOffsetAndBlur(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "1", "result": "soft"}},
		{name: "feOffset", attrs: map[string]string{"in": "soft", "dx": "3", "dy": "-2", "result": "shifted"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "SourceGraphic"}},
	}}
	output := image.Rect(10, 10, 20, 20)
	got, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 2, output, identity())
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("expected all input dependencies to have finite local bounds") }
	if got[2] != output { t.Fatalf("output primitive region = %v; want %v", got[2], output) }
	if got[1] != output { t.Fatalf("blend input region = %v; want %v", got[1], output) }
	wantOffsetInput := image.Rect(7, 12, 17, 22)
	if got[0] != wantOffsetInput { t.Fatalf("offset input region = %v; want %v", got[0], wantOffsetInput) }
	wantSource := image.Rect(4, 9, 20, 25)
	if got[-1] != wantSource { t.Fatalf("SourceGraphic required region = %v; want %v", got[-1], wantSource) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsFallsBackForUnknownPrimitive(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feTile"},
	}}
	_, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 0, image.Rect(0, 0, 8, 8), identity())
	if err != nil { t.Fatal(err) }
	if ok { t.Fatal("unsupported primitive must request conservative full-region fallback") }
}

func TestSVGFilterRequiredPrimitiveInputRegionsHandlesIndependentPrimitive(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood"},
	}}
	output := image.Rect(3, 4, 9, 12)
	got, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 0, output, identity())
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("independent primitive should not require upstream input bounds") }
	if len(got) != 1 || got[0] != output { t.Fatalf("required regions = %#v; want only output region", got) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClipsFilterAndPrimitiveRegions(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "8", "height": "8",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "2", "y": "2", "width": "10", "height": "10"}},
	}}
	requested := image.Rect(0, 0, 20, 20)
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, requested, target, filter, 0, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("independent flood should have a finite clipped region") }
	want := image.Rect(2, 2, 8, 8)
	if got[0] != want { t.Fatalf("clipped primitive output = %v; want %v", got[0], want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClippedEmptyOutput(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "8", "height": "8",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "12", "y": "12", "width": "2", "height": "2"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 0, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("empty clipped output should be a valid no-work result") }
	if !got[0].Empty() { t.Fatalf("clipped output = %v; want empty", got[0]) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClipsNamedProducerSubregion(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "20", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "2", "y": "3", "width": "4", "height": "5", "result": "small"}},
		{name: "feOffset", attrs: map[string]string{"in": "small", "dx": "1", "x": "0", "y": "0", "width": "12", "height": "12"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 20, 20), target, filter, 1, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("named producer chain should have finite region dependencies") }
	want := image.Rect(2, 3, 6, 8)
	if got[0] != want { t.Fatalf("named producer input region = %v; want %v", got[0], want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsUnionsMergeProducerSubregions(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "20", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "30", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "1", "y": "2", "width": "3", "height": "4", "result": "left"}},
		{name: "feFlood", attrs: map[string]string{"x": "10", "y": "5", "width": "4", "height": "3", "result": "right"}},
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "left"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
		}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 30, 20), target, filter, 2, identity(), nil, 30, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("merge producer graph should have finite region dependencies") }
	if got[0] != image.Rect(1, 2, 4, 6) { t.Fatalf("left merge input = %v", got[0]) }
	if got[1] != image.Rect(10, 5, 14, 8) { t.Fatalf("right merge input = %v", got[1]) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsUnionsBlendInputs(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "20", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "30", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "1", "y": "2", "width": "3", "height": "4", "result": "left"}},
		{name: "feFlood", attrs: map[string]string{"x": "10", "y": "5", "width": "4", "height": "3", "result": "right"}},
		{name: "feBlend", attrs: map[string]string{"in": "left", "in2": "right"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 30, 20), target, filter, 2, identity(), nil, 30, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("blend producer graph should have finite region dependencies") }
	if got[0] != image.Rect(1, 2, 4, 6) { t.Fatalf("blend first input = %v", got[0]) }
	if got[1] != image.Rect(10, 5, 14, 8) { t.Fatalf("blend second input = %v", got[1]) }
}

func TestFilterPrimitiveInputRegionBlendOmittedIn2UsesSourceGraphic(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 20)
	current := image.Rect(1, 2, 4, 6)
	named := map[string]image.Rectangle{"left": current}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "left"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != filterRegion {
		t.Fatalf("blend default region with omitted in2 = %v; want SourceGraphic region %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionBlendOmittedInUsesCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 20)
	current := image.Rect(1, 2, 4, 6)
	right := image.Rect(10, 5, 14, 8)
	named := map[string]image.Rectangle{"right": right}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "right"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := current.Union(right)
	if got != want {
		t.Fatalf("blend default region with omitted in = %v; want CURRENT union named in2 %v", got, want)
	}
}


func TestSVGFilterRequiredPrimitiveInputRegionsClippedComposesNestedTargetAndViewportTransforms(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 30)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "10", "height": "10", "transform": "translate(1 2)",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "10", "height": "10",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}},
	}}
	// m represents an enclosing viewport/group/use transform. The target's
	// own translate is composed after it by the region resolvers.
	enclosing := matrix{a: 2, d: 2, e: 5, f: 4}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 0, enclosing, nil, 30, 30,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("finite nested transform should retain a bounded region") }
	want := image.Rect(7, 8, 27, 28)
	if got[0] != want {
		t.Fatalf("nested transformed primitive region = %v; want %v", got[0], want)
	}
}

func TestSVGFilterRequiredPrimitiveInputRegionsClippedFallsBackForUnsupportedUpstreamSecondaryGraph(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "20", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feTile", attrs: map[string]string{"in": "SourceGraphic", "result": "tiled"}},
		{name: "feBlend", attrs: map[string]string{"in": "tiled", "in2": "SourceGraphic"}},
	}}
	_, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 1, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if ok {
		t.Fatal("feTile's global repetition dependency must force conservative full-region fallback")
	}
}
