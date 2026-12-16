package svg2image

import (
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
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "shifted"},
		{PrimitiveIndex: 2, SourceIndex: -1, InputName: "SourceGraphic"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "CURRENT"},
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
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT"},
		{PrimitiveIndex: 2, SourceIndex: 0, InputName: "first"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT"},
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
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "paint"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT"},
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
		{PrimitiveIndex: 3, SourceIndex: 1, InputName: "shifted"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "independent"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred"},
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT"},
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
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT"},
		{PrimitiveIndex: 1, SourceIndex: -1, InputName: "SourceGraphic"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}
