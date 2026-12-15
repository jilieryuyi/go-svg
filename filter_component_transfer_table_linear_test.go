package svg2image

import (
	"math"
	"testing"
)

func TestComponentTransferTableInterpolatesAcrossEndpoints(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0 0.25 1"},
	})
	if err != nil {
		t.Fatalf("parse table function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0},
		{input: 0.25, want: 0.125},
		{input: 0.5, want: 0.25},
		{input: 0.75, want: 0.625},
		{input: 1, want: 1},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("table(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferSingleEntryTableIsConstant(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0.35"},
	})
	if err != nil {
		t.Fatalf("parse single-entry table: %v", err)
	}
	for _, input := range []float64{0, 0.25, 0.5, 1} {
		if got := fn.apply(input); got != 0.35 {
			t.Errorf("single-entry table(%v) = %v, want 0.35", input, got)
		}
	}
}

func TestComponentTransferDiscreteSelectsHalfOpenIntervals(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncB",
		attrs: map[string]string{"type": "discrete", "tableValues": "0.1 0.4 0.9"},
	})
	if err != nil {
		t.Fatalf("parse discrete function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.333333333333, want: 0.1},
		{input: 1.0 / 3, want: 0.4},
		{input: 0.5, want: 0.4},
		{input: 2.0 / 3, want: 0.9},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); got != tt.want {
			t.Errorf("discrete(%0.12g) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearUsesSlopeAndIntercept(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "linear", "slope": "0.5", "intercept": "0.2"},
	})
	if err != nil {
		t.Fatalf("parse linear function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.2},
		{input: 0.4, want: 0.4},
		{input: 1, want: 0.7},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("linear(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearDefaultsToIdentity(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "linear"},
	})
	if err != nil {
		t.Fatalf("parse default linear function: %v", err)
	}
	if got := fn.apply(0.37); got != 0.37 {
		t.Fatalf("default linear(0.37) = %v, want 0.37", got)
	}
}
