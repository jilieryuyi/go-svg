package svg2image

import (
	"math"
	"testing"
)

func TestPatternViewBoxTransformAllPreserveAspectRatioAlignments(t *testing.T) {
	tests := []struct {
		align string
		wantX, wantY float64
	}{
		{align: "xMinYMin", wantX: 0, wantY: 0},
		{align: "xMidYMin", wantX: 0, wantY: 0},
		{align: "xMaxYMin", wantX: 0, wantY: 0},
		{align: "xMinYMid", wantX: 0, wantY: 2},
		{align: "xMidYMid", wantX: 0, wantY: 2},
		{align: "xMaxYMid", wantX: 0, wantY: 2},
		{align: "xMinYMax", wantX: 0, wantY: 4},
		{align: "xMidYMax", wantX: 0, wantY: 4},
		{align: "xMaxYMax", wantX: 0, wantY: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 4 2", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != tt.wantY {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,%v)", got, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestPatternViewBoxTransformSliceAndNoneGeometry(t *testing.T) {
	t.Run("slice alignment", func(t *testing.T) {
		got, ok := patternViewBoxTransform("0 0 4 2", "xMaxYMid slice", 8, 8)
		if !ok {
			t.Fatal("valid slice alignment rejected")
		}
		if got.a != 4 || got.d != 4 || got.e != -8 || got.f != 0 {
			t.Fatalf("slice transform = %#v, want scale 4 and horizontal crop offset -8", got)
		}
	})
	t.Run("none uses independent axis scales", func(t *testing.T) {
		got, ok := patternViewBoxTransform("1 2 4 2", "none", 8, 8)
		if !ok {
			t.Fatal("valid none alignment rejected")
		}
		if got.a != 2 || got.d != 4 || got.e != -2 || got.f != -8 {
			t.Fatalf("none transform = %#v, want scales (2,4) and offsets (-2,-8)", got)
		}
	})
}

func TestPatternViewBoxRejectsMalformedCommaSeparators(t *testing.T) {
	for _, raw := range []string{
		",0 0 4 4", "0 0 4 4,", "0,,0 4 4", "0, ,0 4 4",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); ok {
				t.Fatalf("malformed viewBox %q accepted", raw)
			}
		})
	}
	for _, raw := range []string{"0 0 4 4", "0,0 4 4", "0 0,4 4", "0, 0, 4, 4"} {
		t.Run("valid_"+raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); !ok {
				t.Fatalf("valid viewBox number list %q rejected", raw)
			}
		})
	}
}

func TestPatternViewBoxTransformRejectsNonFiniteResults(t *testing.T) {
	got, ok := patternViewBoxTransform("1e308 0 1e-308 1", "xMinYMin meet", 8, 8)
	if ok && (math.IsInf(got.e, 0) || math.IsNaN(got.e)) {
		t.Fatalf("non-finite transform returned as valid: %#v", got)
	}
}

func TestPatternViewBoxTransformHorizontalAlignmentOffsets(t *testing.T) {
	tests := []struct {
		align string
		wantX float64
	}{
		{align: "xMinYMin", wantX: 0},
		{align: "xMidYMid", wantX: 2},
		{align: "xMaxYMax", wantX: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 2 4", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != 0 {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,0)", got, tt.wantX)
			}
		})
	}
}


func TestPatternViewBoxTransformAccountsForNonZeroViewBoxOrigin(t *testing.T) {
	tests := []struct {
		name string
		viewBox string
		preserve string
		width, height int
		want matrix
	}{
		{
			name: "meet with vertical alignment",
			viewBox: "10 20 4 2",
			preserve: "xMinYMid meet",
			width: 8, height: 8,
			want: matrix{a: 2, d: 2, e: -20, f: -38},
		},
		{
			name: "slice with right bottom alignment",
			viewBox: "10 20 4 2",
			preserve: "xMaxYMax slice",
			width: 8, height: 8,
			want: matrix{a: 4, d: 4, e: -48, f: -80},
		},
		{
			name: "none with independent scales",
			viewBox: "10 20 4 2",
			preserve: "none",
			width: 8, height: 8,
			want: matrix{a: 2, d: 4, e: -20, f: -80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternViewBoxTransform(tt.viewBox, tt.preserve, tt.width, tt.height)
			if !ok {
				t.Fatal("valid non-zero-origin viewBox rejected")
			}
			if got != tt.want {
				t.Fatalf("transform = %#v, want %#v", got, tt.want)
			}
			// The source viewBox origin must map to the alignment offset,
			// independently of the source-space origin values.
			x, y := got.point(10, 20)
			if x != tt.want.e+10*tt.want.a || y != tt.want.f+20*tt.want.d {
				t.Fatalf("mapped viewBox origin = (%v,%v), unexpected transform", x, y)
			}
		})
	}
}
