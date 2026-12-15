package svg2image

import (
	"reflect"
	"testing"
)

func TestFilterPrimitiveInputSlotDispatchMatrix(t *testing.T) {
	tests := []struct {
		name       string
		primary    bool
		inputCount int
	}{
		{name: "feBlend", primary: true, inputCount: 2},
		{name: "feColorMatrix", primary: true, inputCount: 1},
		{name: "feComponentTransfer", primary: true, inputCount: 1},
		{name: "feComposite", primary: true, inputCount: 2},
		{name: "feConvolveMatrix", primary: true, inputCount: 1},
		{name: "feDiffuseLighting", primary: true, inputCount: 1},
		{name: "feDisplacementMap", primary: true, inputCount: 2},
		{name: "feDropShadow", primary: true, inputCount: 1},
		{name: "feFlood", primary: false, inputCount: 0},
		{name: "feGaussianBlur", primary: true, inputCount: 1},
		{name: "feImage", primary: false, inputCount: 0},
		{name: "feMerge", primary: false, inputCount: 0},
		{name: "feMorphology", primary: true, inputCount: 1},
		{name: "feOffset", primary: true, inputCount: 1},
		{name: "feSpecularLighting", primary: true, inputCount: 1},
		{name: "feTile", primary: true, inputCount: 1},
		{name: "feTurbulence", primary: false, inputCount: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			primitive := &svgNode{name: tc.name, attrs: map[string]string{
				"in": "primary-input", "in2": "secondary-input",
			}}
			if got := filterPrimitiveUsesPrimaryInput(primitive); got != tc.primary {
				t.Fatalf("filterPrimitiveUsesPrimaryInput() = %v, want %v", got, tc.primary)
			}
			got := filterPrimitiveInputValues(primitive)
			if len(got) != tc.inputCount {
				t.Fatalf("filterPrimitiveInputValues() = %#v (len %d), want %d slots", got, len(got), tc.inputCount)
			}
			switch tc.inputCount {
			case 0:
				if len(got) != 0 {
					t.Fatalf("input-independent primitive returned inputs %#v", got)
				}
			case 1:
				if !reflect.DeepEqual(got, []string{"primary-input"}) {
					t.Fatalf("single-input slots = %#v, want primary only", got)
				}
			case 2:
				if !reflect.DeepEqual(got, []string{"primary-input", "secondary-input"}) {
					t.Fatalf("dual-input slots = %#v, want primary and secondary", got)
				}
			}
		})
	}
}

func TestFilterPrimitiveInputSlotDispatchNilAndMergeChildren(t *testing.T) {
	if filterPrimitiveInputValues(nil) != nil {
		t.Fatal("nil primitive must not expose input slots")
	}
	if filterPrimitiveUsesPrimaryInput(nil) {
		t.Fatal("nil primitive must not consume a primary input")
	}
	merge := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "title"},
		{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
	}}
	if got, want := filterPrimitiveInputValues(merge), []string{"first", "second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("feMerge input slots = %#v, want %#v", got, want)
	}
}
