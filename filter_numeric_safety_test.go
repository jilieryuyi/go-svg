package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterRegionRejectsTransformCompositionOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "10", "height": "10",
			"transform": "scale(2)",
		},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"filterUnits": "userSpaceOnUse"}}
	_, err := svgFilterRegion(image.Rect(0, 0, 100, 100), target, filter,
		matrix{a: math.MaxFloat64, d: 1}, nil)
	if err == nil {
		t.Fatal("svgFilterRegion accepted an overflowing transform composition")
	}
}

func TestSVGFilterPrimitiveRegionRejectsTransformCompositionOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "10", "height": "10",
			"transform": "scale(2)",
		},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100),
		target, filter, primitive, matrix{a: math.MaxFloat64, d: 1}, nil)
	if err == nil {
		t.Fatal("svgFilterPrimitiveRegion accepted an overflowing transform composition")
	}
}

func TestSVGFilterRegionRejectsOverflowedCornerCoordinates(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "1e308", "y": "0", "width": "1e308", "height": "1",
	}}
	if _, err := svgFilterRegion(image.Rect(0, 0, 100, 100), target, filter, identity(), nil); err == nil {
		t.Fatal("svgFilterRegion accepted overflowing x + width")
	}
}

func TestSVGFilterPrimitiveRegionRejectsOverflowedCornerCoordinates(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": "1e308", "y": "0", "width": "1e308", "height": "1",
	}}
	if _, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100),
		target, filter, primitive, identity(), nil); err == nil {
		t.Fatal("svgFilterPrimitiveRegion accepted overflowing x + width")
	}
}


func TestSVGFilterPrimitiveRegionTreatsWhitespaceAttributesAsUnspecified(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": " ", "y": "\t", "width": "\n", "height": " ",
	}}
	filterRegion := image.Rect(20, 30, 40, 50)
	got, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 100, 100), filterRegion,
		target, filter, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != filterRegion {
		t.Fatalf("whitespace-only primitive region = %v, want unchanged filter region %v", got, filterRegion)
	}
}


func TestSVGFilterPrimitiveRegionClipsDefaultRegionToViewport(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	filterRegion := image.Rect(-1<<30, -1<<30, 1<<30, 1<<30)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": " ", "y": "\t", "width": "\n", "height": " ",
	}}
	got, err := svgFilterPrimitiveRegion(viewport, filterRegion, target, filter, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != viewport {
		t.Fatalf("default primitive region = %v, want viewport-clipped region %v", got, viewport)
	}
}

func TestSVGFilterPrimitiveRegionReturnsEmptyForDisjointFilterRegion(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	filterRegion := image.Rect(200, 200, 300, 300)
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{}}
	got, err := svgFilterPrimitiveRegion(viewport, filterRegion, nil, nil, primitive, identity(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Empty() {
		t.Fatalf("disjoint filter region = %v, want empty", got)
	}
}


func TestSVGFilterPrimitiveRegionRejectsNilNodes(t *testing.T) {
	viewport := image.Rect(0, 0, 100, 80)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{}}
	tests := []struct {
		name string
		target, filter, primitive *svgNode
	}{
		{name: "target", target: nil, filter: filter, primitive: primitive},
		{name: "filter", target: target, filter: nil, primitive: primitive},
		{name: "primitive", target: target, filter: filter, primitive: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svgFilterPrimitiveRegion(viewport, viewport, tt.target, tt.filter, tt.primitive, identity(), nil); err == nil {
				t.Fatalf("nil %s node was accepted", tt.name)
			}
		})
	}
}

// Numeric parsing and conversion boundary coverage.
func TestFilterByteHandlesNonFiniteAndOutOfRangeValues(t *testing.T) {
	tests := []struct {
		name string
		value float64
		want uint8
	}{
		{name: "nan", value: math.NaN(), want: 0},
		{name: "positive infinity", value: math.Inf(1), want: 255},
		{name: "negative infinity", value: math.Inf(-1), want: 0},
		{name: "negative", value: -12, want: 0},
		{name: "zero", value: 0, want: 0},
		{name: "round down", value: 12.49, want: 12},
		{name: "round up", value: 12.5, want: 13},
		{name: "upper endpoint", value: 255, want: 255},
		{name: "above endpoint", value: 300, want: 255},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterByte(tt.value); got != tt.want {
				t.Fatalf("filterByte(%v) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}


func TestParseFilterNumberRejectsNonFiniteNumbers(t *testing.T) {
	for _, raw := range []string{"NaN", "+Inf", "-Inf", "Infinity", "-Infinity", "1e9999", "-1e9999"} {
		t.Run(raw, func(t *testing.T) {
			if value, err := parseFilterNumber(raw, 7); err == nil {
				t.Fatalf("parseFilterNumber(%q) = %v, want an error", raw, value)
			}
		})
	}
}

func TestParseFilterNumberUsesFallbackOnlyForEmptyInput(t *testing.T) {
	if got, err := parseFilterNumber("  ", 3.5); err != nil || got != 3.5 {
		t.Fatalf("empty input = %v, %v; want 3.5, nil", got, err)
	}
	if _, err := parseFilterNumber("not-a-number", 3.5); err == nil {
		t.Fatal("malformed input unexpectedly used fallback")
	}
}

func TestParseFilterDeviationUsesSVGNumberAndWhitespaceGrammar(t *testing.T) {
	valid := []struct {
		input string
		x, y  float64
	}{
		{"", 0, 0},
		{" \t\r\n", 0, 0},
		{"1", 1, 1},
		{"+1.25", 1.25, 1.25},
		{".5 2.", .5, 2},
		{"1e-2, +3E+1", .01, 30},
		{"1 , 2", 1, 2},
		{"1\t2", 1, 2},
	}
	for _, tc := range valid {
		t.Run(tc.input, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tc.input)
			if err != nil {
				t.Fatalf("parseFilterDeviation(%q): %v", tc.input, err)
			}
			if x != tc.x || y != tc.y {
				t.Fatalf("parseFilterDeviation(%q) = (%v, %v), want (%v, %v)", tc.input, x, y, tc.x, tc.y)
			}
		})
	}

	invalid := []string{
		"1\v2", "1\f2", "1\u00a02", "\u00a01",
		"0x1p2", "NaN", "+Inf", "1e", ".", "1,,2",
		"1, ,2", "1,", ",1", "1 2 3", "1-2",
		"-1", "1 -2", "1e999",
	}
	for _, input := range invalid {
		t.Run("reject_"+input, func(t *testing.T) {
			if x, y, err := parseFilterDeviation(input); err == nil {
				t.Fatalf("parseFilterDeviation(%q) = (%v, %v), want an error", input, x, y)
			}
		})
	}
}

func FuzzParseFilterDeviation(f *testing.F) {
	for _, seed := range []string{
		"", "0", "1 2", "1,2", "1 , 2", "1e-3 4E+2",
		"1,,2", "1\v2", "0x1p2", "NaN", "-1",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		x, y, err := parseFilterDeviation(input)
		if err != nil {
			return
		}
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			t.Fatalf("successful parse returned non-finite values: (%v, %v)", x, y)
		}
		if x < 0 || y < 0 {
			t.Fatalf("successful parse returned negative values: (%v, %v)", x, y)
		}
	})
}
