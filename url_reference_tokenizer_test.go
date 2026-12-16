package svg2image

import (
	"image/color"
	"testing"
)

func TestParseGradientReferenceCSSURLTokens(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "plain fragment", raw: "url(#marker)", want: "marker"},
		{name: "case insensitive function", raw: "URL(#marker)", want: "marker"},
		{name: "whitespace around target", raw: "url(  #marker  )", want: "marker"},
		{name: "quoted double string", raw: `url("#marker")`, want: "marker"},
		{name: "quoted single string", raw: `url( '#marker' )`, want: "marker"},
		{name: "hex escape", raw: `url(#marker\2d tip)`, want: "marker-tip"},
		{name: "quoted escaped LF continuation", raw: "url(\"#mar\\\nker\")", want: "marker"},
		{name: "quoted escaped CRLF continuation", raw: "url(\"#mar\\\r\nker\")", want: "marker"},
		{name: "hex escape with CRLF terminator", raw: "url(#marker\\2d\r\n tip)", want: "marker-tip"},
		{name: "escaped close parenthesis", raw: `url(#marker\)tip)`, want: "marker)tip"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientReference(tt.raw); got != tt.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseGradientReferenceRejectsMalformedAndExternalURLs(t *testing.T) {
	for _, raw := range []string{
		"url(other.svg#marker)",
		"url(#)",
		"url(#marker",
		"url(#marker) trailing",
		"url(#marker other)",
		`url("#marker)`,
		"url (#marker)",
		"url(#marker\\",
	} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientReference(raw); got != "" {
				t.Fatalf("parseGradientReference(%q) = %q, want empty", raw, got)
			}
		})
	}
}

func TestParseSVGPaintReferenceUsesCSSURLTokenizer(t *testing.T) {
	fallback := parseColor("red")
	for _, raw := range []string{
		`URL( "#missing" ) red`,
		`url( #missing ) red`,
	} {
		ref, gotFallback, ok := parseSVGPaintReference(raw, color.Black)
		if !ok || ref != "missing" || gotFallback == nil || gotFallback != fallback {
			t.Fatalf("parseSVGPaintReference(%q) = (%q, %#v, %v), want missing/red/true", raw, ref, gotFallback, ok)
		}
	}
	ref, gotFallback, ok := parseSVGPaintReference("url(other.svg#missing) blue", color.Black)
	if !ok || ref != "other.svg#missing" || gotFallback == nil {
		t.Fatalf("external paint fallback = (%q, %#v, %v), want unresolved reference with fallback", ref, gotFallback, ok)
	}
}
