package svg2image

import (
	"image/color"
	"testing"
)

func TestParseCSSColorFunctions(t *testing.T) {
	tests:=[]struct{name,input string;want color.NRGBA}{
		{"rgb comma","rgb(12, 34, 56)",color.NRGBA{R:12,G:34,B:56,A:255}},
		{"rgba comma","rgba(12, 34, 56, 0.5)",color.NRGBA{R:12,G:34,B:56,A:128}},
		{"rgb percentages","rgb(100% 0% 50%)",color.NRGBA{R:255,G:0,B:128,A:255}},
		{"rgb slash alpha","rgb(255 0 0 / 25%)",color.NRGBA{R:255,G:0,B:0,A:64}},
		{"hsl red","hsl(0, 100%, 50%)",color.NRGBA{R:255,G:0,B:0,A:255}},
		{"hsla blue","hsla(240, 100%, 50%, 0.5)",color.NRGBA{R:0,G:0,B:255,A:128}},
		{"hsl turn","hsl(0.5turn 100% 50%)",color.NRGBA{R:0,G:255,B:255,A:255}},
		{"hsl radians","hsl(4.1887902047863905rad 100% 50%)",color.NRGBA{R:0,G:0,B:255,A:255}},
		{"hsl grads","hsl(100grad 100% 50%)",color.NRGBA{R:0,G:255,B:0,A:255}},
		{"rebecca purple","rebeccapurple",color.NRGBA{R:102,G:51,B:153,A:255}},
	}
	for _,tt:=range tests {t.Run(tt.name,func(t *testing.T){got:=parseColor(tt.input);if got==nil{t.Fatalf("parseColor(%q) returned nil",tt.input)};actual:=color.NRGBAModel.Convert(got).(color.NRGBA);if actual!=tt.want{t.Fatalf("parseColor(%q)=%#v want %#v",tt.input,actual,tt.want)}})}
}

func TestParseCSSColorRejectsMalformedFunctions(t *testing.T) {
	for _,input:=range []string{"rgb(1,2)","hsl(0, 50, 50%)","rgba(1,2,3,wat)","rgba(1 2 3 / NaN%)","rgb(NaN 0 0)","#12xz"} {if got:=parseColor(input);got!=nil{t.Errorf("parseColor(%q)=%#v, want nil",input,got)}}
}

func TestParseCSSColorClampsOutOfRangeChannels(t *testing.T) {
	got:=color.NRGBAModel.Convert(parseColor("rgb(300 -10 20)")).(color.NRGBA)
	want:=color.NRGBA{R:255,G:0,B:20,A:255};if got!=want{t.Fatalf("got %#v want %#v",got,want)}
}
func TestParseHexColorPreservesAlpha(t *testing.T) {
	for _,tt:=range []struct{input string;want color.NRGBA}{{"#ff000080",color.NRGBA{R:255,A:128}},{"#f008",color.NRGBA{R:255,A:0x88}}} {
		got:=color.NRGBAModel.Convert(parseColor(tt.input)).(color.NRGBA);if got!=tt.want{t.Errorf("parseColor(%q)=%#v want %#v",tt.input,got,tt.want)}
	}
}
func TestParseExtendedCSSNamedColors(t *testing.T) {
	tests:=map[string]color.NRGBA{
		"aliceblue":{R:240,G:248,B:255,A:255},
		"brown":{R:165,G:42,B:42,A:255},
		"cornflowerblue":{R:100,G:149,B:237,A:255},
		"darkslategray":{R:47,G:79,B:79,A:255},
		"goldenrod":{R:218,G:165,B:32,A:255},
		"hotpink":{R:255,G:105,B:180,A:255},
		"rebeccapurple":{R:102,G:51,B:153,A:255},
		"whitesmoke":{R:245,G:245,B:245,A:255},
	}
	for input,want:=range tests {t.Run(input,func(t *testing.T){got:=color.NRGBAModel.Convert(parseColor(input)).(color.NRGBA);if got!=want{t.Fatalf("parseColor(%q)=%#v want %#v",input,got,want)}})}
}

func TestParseCSSHWBColors(t *testing.T) {
	tests := []struct {
		name string
		input string
		want color.NRGBA
	}{
		{"pure red", "hwb(0 0% 0%)", color.NRGBA{R:255,A:255}},
		{"half white red", "hwb(0 50% 0%)", color.NRGBA{R:255,G:128,B:128,A:255}},
		{"green with white and black", "hwb(120 20% 30% / 50%)", color.NRGBA{R:51,G:179,B:51,A:128}},
		{"normalized gray", "hwb(240 60% 60%)", color.NRGBA{R:128,G:128,B:128,A:255}},
		{"wrapped hue", "hwb(-240deg 0% 0%)", color.NRGBA{R:0,G:255,B:0,A:255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseColor(tt.input)
			if got == nil { t.Fatalf("parseColor(%q) returned nil", tt.input) }
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tt.want { t.Fatalf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want) }
		})
	}
}

func TestParseCSSHWBRejectsMalformedValues(t *testing.T) {
	for _, input := range []string{
		"hwb(0 20 30%)",
		"hwb(0 20% 30% 40%)",
		"hwb(NaN 0% 0%)",
		"hwb(0 0% 0% / NaN)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSHWBRejectsCommaSyntax(t *testing.T) {
	for _, input := range []string{
		"hwb(0, 20%, 30%)",
		"hwb(0 20%, 30%)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSColorFunctionSRGB(t *testing.T) {
 tests:=[]struct{name,input string;want color.NRGBA}{
  {"sRGB primaries","color(srgb 1 0 0)",color.NRGBA{R:255,A:255}},
  {"sRGB percentages","color(srgb 100% 0% 50% / 25%)",color.NRGBA{R:255,B:128,A:64}},
  {"sRGB clamps","color(srgb 2 -1 0.5)",color.NRGBA{R:255,B:128,A:255}},
  {"linear sRGB transfer","color(srgb-linear 0.5 0 0)",color.NRGBA{R:188,A:255}},
  {"Display-P3 red converted to sRGB","color(display-p3 1 0 0)",color.NRGBA{R:255,A:255}},
  {"Display-P3 mixed color","color(display-p3 0.8 0.2 0.1)",color.NRGBA{R:222,G:24,A:255}},
  {"Display-P3 neutral gray","color(display-p3 50% 50% 50% / 40%)",color.NRGBA{R:128,G:128,B:128,A:102}},
  {"Adobe RGB mixed color","color(a98-rgb 0.5 0.25 0.75)",color.NRGBA{R:146,G:62,B:196,A:255}},
  {"Adobe RGB neutral gray","color(a98-rgb 0.5 0.5 0.5)",color.NRGBA{R:129,G:129,B:129,A:255}},
  {"Rec.2020 red primary","color(rec2020 1 0 0)",color.NRGBA{R:255,A:255}},
  {"Rec.2020 mixed color","color(rec2020 0.5 0.25 0.75)",color.NRGBA{R:158,G:64,B:206,A:255}},
  {"Rec.2020 neutral gray","color(rec2020 0.5 0.5 0.5)",color.NRGBA{R:139,G:139,B:139,A:255}},
 }
 for _,tt:=range tests { t.Run(tt.name,func(t *testing.T){
  got:=parseColor(tt.input);if got==nil {t.Fatalf("parseColor(%q) returned nil",tt.input)}
  actual:=color.NRGBAModel.Convert(got).(color.NRGBA)
  if actual!=tt.want {t.Fatalf("parseColor(%q)=%#v want %#v",tt.input,actual,tt.want)}
 })}
}

func TestParseCSSColorFunctionRejectsUnsupportedSpaces(t *testing.T) {
 for _,input:=range []string{"color(xyz-d65 1 0 0)","color(srgb 1 0)","color(srgb 1 0 0 0.5)","color(srgb NaN 0 0)"} {
  if got:=parseColor(input);got!=nil {t.Errorf("parseColor(%q)=%#v, want nil",input,got)}
 }
}

func TestParseCSSColorFunctionRejectsCommaSyntax(t *testing.T) {
 if got:=parseColor("color(srgb 1, 0, 0)");got!=nil {
  t.Errorf("comma-separated color() = %#v, want nil",got)
 }
}
