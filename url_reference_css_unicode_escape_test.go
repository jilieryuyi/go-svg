package svg2image

import "testing"

func TestParseGradientReferenceCSSUnicodeAndSimpleEscapes(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "hex escape decodes Latin-1 identifier",
			raw:  `url(#caf\E9 )`,
			want: "café",
		},
		{
			name: "six digit escape decodes supplementary identifier",
			raw:  `url(#icon-\01F600 )`,
			want: "icon-😀",
		},
		{
			name: "simple escape preserves punctuation",
			raw:  `url(#shape\+active)`,
			want: "shape+active",
		},
		{
			name: "CSS escape followed by URI percent escape",
			raw:  `url(#shape\25 32D)`,
			want: "shape-",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientReference(tt.raw); got != tt.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseGradientReferenceRejectsInvalidCSSUnicodeEscapes(t *testing.T) {
	for _, raw := range []string{
		"url(#shape\\)",
		"url(#shape\\\n)",
		"url(#shape\\D800 )",
		"url(#shape\\110000 )",
	} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientReference(raw); got != "" {
				t.Fatalf("parseGradientReference(%q) = %q, want empty", raw, got)
			}
		})
	}
}
