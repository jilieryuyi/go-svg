package svg2image

import (
	"math"
	"testing"
)

func TestParseViewBoxValidValues(t *testing.T) {
	cases := []struct {
		input string
		want [4]float64
	}{
		{"0 0 100 50", [4]float64{0, 0, 100, 50}},
		{"-10,-20,200,100", [4]float64{-10, -20, 200, 100}},
		{"1e1 2E1 3e2 4e2", [4]float64{10, 20, 300, 400}},
		{"1-2 30 40", [4]float64{1, -2, 30, 40}},
	}
	for _, tc := range cases {
		x, y, w, h, present, err := parseViewBox(tc.input)
		if err != nil { t.Errorf("parseViewBox(%q): %v", tc.input, err); continue }
		if !present { t.Errorf("parseViewBox(%q) did not report presence", tc.input); continue }
		got := [4]float64{x, y, w, h}
		for i := range got { if math.Abs(got[i]-tc.want[i]) > 1e-12 { t.Errorf("parseViewBox(%q) = %v, want %v", tc.input, got, tc.want); break } }
	}
}

func TestParseViewBoxRejectsMalformedValues(t *testing.T) {
	for _, input := range []string{
		"1 2 3", "1 2 3 4 5", "1,,2 3 4", ",1 2 3 4",
		"1 2 3,", "NaN 0 10 10",
		"0 0 +Inf 10", "0 0 1e999 10",
	} {
		if _, _, _, _, _, err := parseViewBox(input); err == nil {
			t.Errorf("parseViewBox(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseViewBoxAbsent(t *testing.T) {
	_, _, _, _, present, err := parseViewBox("  ")
	if err != nil || present { t.Fatalf("got present=%v err=%v, want absent without error", present, err) }
}

// Consolidated from preserve_aspect_ratio_parser_test.go
func TestParsePreserveAspectRatioDefaults(t *testing.T) {
	align, mode, err := parsePreserveAspectRatio("")
	if err != nil || align != "xMidYMid" || mode != "meet" {
		t.Fatalf("got (%q,%q,%v), want (xMidYMid,meet,nil)", align, mode, err)
	}
}

func TestParsePreserveAspectRatioValidValues(t *testing.T) {
	valid := []string{
		"none", "none meet", "none slice", "xMinYMin", "xMidYMid meet", "xMaxYMax slice",
	}
	for _, input := range valid {
		if _, _, err := parsePreserveAspectRatio(input); err != nil {
			t.Errorf("parsePreserveAspectRatio(%q): %v", input, err)
		}
	}
}

func TestViewboxParserRejectsMalformedPreserveAspectRatioValues(t *testing.T) {
	invalid := []string{
		"defer", "defer xMinYMid", "defer xMaxYMin slice", "xmidYMid", "xMidYMidBogus", "xMidYMid meet extra",
		"xMidYMid stretch", "xMinYMin slice meet",
	}
	for _, input := range invalid {
		if _, _, err := parsePreserveAspectRatio(input); err == nil {
			t.Errorf("parsePreserveAspectRatio(%q) unexpectedly succeeded", input)
		}
	}
}

 
// L408: exercise every SVG preserveAspectRatio alignment against a
// non-square viewport so horizontal and vertical meet offsets are observable.
func TestPreserveAspectRatioIsAnAttributeNotACSSProperty(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
		want  string
	}{
		{
			name: "attribute wins and CSS declaration is ignored",
			attrs: map[string]string{
				"preserveAspectRatio": "xMinYMin meet",
				"style":               "preserveAspectRatio: xMaxYMax slice",
			},
			want: "xMinYMin meet",
		},
		{
			name:  "CSS declaration alone does not override initial value",
			attrs: map[string]string{"style": "preserveAspectRatio: none"},
			want:  "xMidYMid meet",
		},
		{
			name:  "lowercase XML attribute is not the SVG camel-case attribute",
			attrs: map[string]string{"preserveaspectratio": "none"},
			want:  "xMidYMid meet",
		},
		{
			name: "invalid attribute falls back to initial instead of CSS",
			attrs: map[string]string{
				"preserveAspectRatio": "xmidYMid",
				"style":               "preserveAspectRatio: none",
			},
			want: "xMidYMid meet",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := computedPreserveAspectRatio(&svgNode{name: "svg", attrs: tt.attrs})
			if err != nil || got != tt.want {
				t.Fatalf("computedPreserveAspectRatio() = (%q, %v), want (%q, nil)", got, err, tt.want)
			}
		})
	}
}

func TestNestedSVGViewportMatrixPreserveAspectRatioMeetAlignment(t *testing.T) {
	cases := []struct {
		align string
		wantX float64
		wantY float64
	}{
		{"xMinYMin", 0, 0},
		{"xMidYMin", 50, 0},
		{"xMaxYMin", 100, 0},
		{"xMinYMid", 0, 0},
		{"xMidYMid", 50, 0},
		{"xMaxYMid", 100, 0},
		{"xMinYMax", 0, 0},
		{"xMidYMax", 50, 0},
		{"xMaxYMax", 100, 0},
	}
	for _, tc := range cases {
		t.Run(tc.align, func(t *testing.T) {
			n := &svgNode{name: "svg", attrs: map[string]string{
				"width": "200", "height": "100", "viewBox": "0 0 100 100",
				"preserveAspectRatio": tc.align + " meet",
			}}
			got, visible, err := nestedSVGViewportMatrix(n, identity(), 200, 100, 300, 200, 16, 16)
			if err != nil || !visible {
				t.Fatalf("nestedSVGViewportMatrix() visible=%v err=%v", visible, err)
			}
			if got.a != 1 || got.d != 1 || got.e != tc.wantX || got.f != tc.wantY {
				t.Fatalf("matrix = %#v, want scale=(1,1) offset=(%g,%g)", got, tc.wantX, tc.wantY)
			}
		})
	}
}

// Slice uses the larger uniform scale; negative remaining space is aligned
// against the corresponding viewport edge or center.
func TestNestedSVGViewportMatrixPreserveAspectRatioSliceAlignment(t *testing.T) {
	cases := []struct {
		align string
		wantX float64
		wantY float64
	}{
		{"xMinYMin", 0, 0},
		{"xMidYMin", 0, 0},
		{"xMaxYMin", 0, 0},
		{"xMinYMid", 0, -50},
		{"xMidYMid", 0, -50},
		{"xMaxYMid", 0, -50},
		{"xMinYMax", 0, -100},
		{"xMidYMax", 0, -100},
		{"xMaxYMax", 0, -100},
	}
	for _, tc := range cases {
		t.Run(tc.align, func(t *testing.T) {
			n := &svgNode{name: "svg", attrs: map[string]string{
				"width": "200", "height": "100", "viewBox": "0 0 100 100",
				"preserveAspectRatio": tc.align + " slice",
			}}
			got, visible, err := nestedSVGViewportMatrix(n, identity(), 200, 100, 300, 200, 16, 16)
			if err != nil || !visible {
				t.Fatalf("nestedSVGViewportMatrix() visible=%v err=%v", visible, err)
			}
			if got.a != 2 || got.d != 2 || got.e != tc.wantX || got.f != tc.wantY {
				t.Fatalf("matrix = %#v, want scale=(2,2) offset=(%g,%g)", got, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestNestedSVGViewportMatrixPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	for _, value := range []string{"none", "none meet", "none slice"} {
		t.Run(value, func(t *testing.T) {
			n := &svgNode{name: "svg", attrs: map[string]string{
				"width": "200", "height": "100", "viewBox": "10 20 100 100",
				"preserveAspectRatio": value,
			}}
			got, visible, err := nestedSVGViewportMatrix(n, identity(), 200, 100, 300, 200, 16, 16)
			if err != nil || !visible {
				t.Fatalf("nestedSVGViewportMatrix() visible=%v err=%v", visible, err)
			}
			if got.a != 2 || got.d != 1 || got.e != -20 || got.f != -20 {
				t.Fatalf("matrix = %#v, want non-uniform scale=(2,1) offset=(-20,-20)", got)
			}
		})
	}
}

// Negative extents invalidate the viewBox without making the attribute a
// parse error. The caller must continue with the element's ordinary viewport.
func TestParseViewBoxZeroExtentRemainsPresent(t *testing.T) {
	for _, input := range []string{"0 0 0 10", "0 0 10 0"} {
		x, y, width, height, present, err := parseViewBox(input)
		if err != nil || !present {
			t.Fatalf("parseViewBox(%q) = (%g,%g,%g,%g,present=%v,err=%v), want present zero-extent viewBox",
				input, x, y, width, height, present, err)
		}
	}
}

func TestParseViewBoxNegativeExtentIsAbsent(t *testing.T) {
	for _, input := range []string{"0 0 -10 10", "0 0 10 -10"} {
		x, y, width, height, present, err := parseViewBox(input)
		if err != nil {
			t.Errorf("parseViewBox(%q) error = %v, want nil", input, err)
		}
		if present || x != 0 || y != 0 || width != 0 || height != 0 {
			t.Errorf("parseViewBox(%q) = (%g, %g, %g, %g, present=%v), want zero values and absent", input, x, y, width, height, present)
		}
	}
}
