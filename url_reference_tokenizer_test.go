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

func TestParseSVGPaintReferenceFallbackGrammar(t *testing.T) {
	current := parseColor("#123456")
	tests := []struct {
		name string
		raw string
		wantRef string
		wantFallback color.Color
		wantValid bool
	}{
		{name: "none fallback", raw: "url(#missing) none", wantRef: "missing", wantValid: true},
		{name: "omitted fallback", raw: "url(#missing)", wantRef: "missing", wantValid: true},
		{name: "currentColor fallback", raw: "url(#missing) currentColor", wantRef: "missing", wantFallback: current, wantValid: true},
		{name: "hex color fallback", raw: "url(#missing) #123456", wantRef: "missing", wantFallback: current, wantValid: true},
		{name: "CSS initial is not a fallback paint", raw: "url(#missing) initial"},
		{name: "CSS inherit is not a fallback paint", raw: "url(#missing) inherit"},
		{name: "CSS unset is not a fallback paint", raw: "url(#missing) unset"},
		{name: "two fallback tokens", raw: "url(#missing) red blue"},
		{name: "trailing junk", raw: "url(#missing) red !important"},
		{name: "whitespace-only omitted fallback", raw: "url(#missing)   ", wantRef: "missing", wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, fallback, valid := parseSVGPaintReference(tt.raw, current)
			if ref != tt.wantRef || valid != tt.wantValid {
				t.Fatalf("parseSVGPaintReference(%q) = (%q, %#v, %v), want ref %q valid %v", tt.raw, ref, fallback, valid, tt.wantRef, tt.wantValid)
			}
			if tt.wantFallback == nil {
				if fallback != nil {
					t.Fatalf("fallback = %#v, want nil", fallback)
				}
				return
			}
			got := color.NRGBAModel.Convert(fallback).(color.NRGBA)
			want := color.NRGBAModel.Convert(tt.wantFallback).(color.NRGBA)
			if got != want {
				t.Fatalf("fallback = %#v, want %#v", got, want)
			}
		})
	}
}

func TestParseGradientReferencePercentEncodedFragments(t *testing.T) {
	tests := []struct {
		raw string
		want string
	}{
		{raw: "url(#marker%2Dtip)", want: "marker-tip"},
		{raw: "url(%23marker)", want: ""},
		{raw: "url(#caf%C3%A9)", want: "café"},
		{raw: "url(#a+b)", want: "a+b"},
		{raw: "url(#bad%2)", want: ""},
		{raw: "url(#bad%GG)", want: ""},
		{raw: "url(#bad%C3%28)", want: ""},
	}
	for _, tt := range tests {
		if got := parseGradientReference(tt.raw); got != tt.want {
			t.Errorf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestDecodeSVGFragmentIdentifier(t *testing.T) {
	for _, tt := range []struct{ raw, want string; valid bool }{
		{"space%20name", "space name", true},
		{"plus+sign", "plus+sign", true},
		{"percent%25", "percent%", true},
		{"slash%2Fpart", "slash/part", true},
		{"bad%", "", false},
		{"bad%XZ", "", false},
		{"bad%C0%AF", "", false},
		{"", "", false},
	} {
		got, valid := decodeSVGFragmentIdentifier(tt.raw)
		if got != tt.want || valid != tt.valid {
			t.Errorf("decodeSVGFragmentIdentifier(%q) = (%q, %v), want (%q, %v)", tt.raw, got, valid, tt.want, tt.valid)
		}
	}
}

func TestParseSVGPaintReferencePercentEncodedFragment(t *testing.T) {
	ref, fallback, valid := parseSVGPaintReference("url(#paint%2Dserver) blue", parseColor("red"))
	if !valid || ref != "paint-server" || fallback == nil {
		t.Fatalf("parseSVGPaintReference() = (%q, %#v, %v), want decoded local ref and blue fallback", ref, fallback, valid)
	}
	if got := color.NRGBAModel.Convert(fallback).(color.NRGBA); got.B == 0 {
		t.Fatalf("fallback = %#v, want blue", got)
	}
	for _, raw := range []string{"url(#bad%2) red", "url(#bad%C3%28) red"} {
		if _, _, valid := parseSVGPaintReference(raw, nil); valid {
			t.Errorf("parseSVGPaintReference(%q) unexpectedly accepted malformed fragment encoding", raw)
		}
	}
}

func TestParseSVGLocalFragmentReference(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"#shape%2Done", "shape-one"},
		{"  #shape%20one  ", "shape one"},
		{"#plus+sign", "plus+sign"},
		{"'#quoted%2Did'", "quoted-id"},
		{"other.svg#shape", ""},
		{"#bad%2", ""},
		{"#bad%C3%28", ""},
		{"# ", ""},
		{"\'#shape'", ""},
		{"url(#shape)", ""},
	}
	for _, tt := range tests {
		if got := parseSVGLocalFragmentReference(tt.raw); got != tt.want {
			t.Errorf("parseSVGLocalFragmentReference(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
