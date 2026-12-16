package svg2image

import (
	"image/color"
	"testing"
)

// Consolidated from url_reference_tokenizer_test.go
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
		{"other.svg#shape", ""},
		{"#bad%2", ""},
		{"#bad%C3%28", ""},
		{"# ", ""},
		{"'#shape'", ""},
		{"url(#shape)", ""},
	}
	for _, tt := range tests {
		if got := parseSVGLocalFragmentReference(tt.raw); got != tt.want {
			t.Errorf("parseSVGLocalFragmentReference(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

// Consolidated from url_reference_paint_none_fallback_render_test.go
func TestSVG2PaintServerNoneFallbackRendersNoPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<rect width="4" height="4" fill="url(#missing) none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("none fallback pixel = %#v, want transparent", got)
	}
}

// Consolidated from url_reference_percent_encoded_gradient_render_test.go
func TestPercentEncodedGradientFragmentRenders(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="paint-gradient"><stop offset="0" stop-color="#ff0000"/></linearGradient></defs>
		<rect width="4" height="4" fill="url(#paint%2Dgradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A == 0 {
		t.Fatalf("percent-encoded gradient pixel = %#v, want opaque red", got)
	}
}

// Consolidated from url_reference_filter_render_test.go
func TestFilterReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="blue" filter="URL( '#f' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("filtered pixel = %#v, want visible red flood output", got)
	}
}

// Consolidated from url_reference_mask_render_test.go
func TestMaskReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="red" mask="URL( '#m' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
		t.Fatalf("inside mask pixel = %#v, want visible red", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside mask pixel = %#v, want transparent", outside)
	}
}

// Consolidated from url_reference_gradient_render_test.go
func TestGradientPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#g" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\67 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
				<defs><linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
				<rect width="16" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 16, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			left := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			right := color.NRGBAModel.Convert(img.At(14, 2)).(color.NRGBA)
			if left.R <= left.B || right.B <= right.R {
				t.Fatalf("gradient endpoints = left %#v, right %#v; want red-to-blue gradient", left, right)
			}
		})
	}
}

// Consolidated from url_reference_marker_render_test.go
func TestMarkerReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#tip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#t\69 p)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
						<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
			if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("marker pixel = %#v, want visible red marker", got)
			}
		})
	}
}

// Consolidated from url_reference_clip_render_test.go
func TestClipPathReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#clip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#c\6c ip)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<clipPath id="clip"><rect x="0" y="0" width="4" height="4"/></clipPath>
				</defs>
				<rect x="0" y="0" width="8" height="4" fill="red" clip-path="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
				t.Fatalf("inside clip pixel = %#v, want visible red", inside)
			}
			if outside.A != 0 {
				t.Fatalf("outside clip pixel = %#v, want transparent", outside)
			}
		})
	}
}

// Consolidated from url_reference_paint_fallback_render_test.go
func TestSVG2PaintServerFallbackRendersWhenReferenceIsUnresolved(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "missing local paint server", paint: `url(#missing) red`},
		{name: "unsupported external paint server", paint: `url(other.svg#paint) red`},
		{name: "quoted URL with fallback", paint: `URL( "#missing" ) #00ff00`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<rect width="4" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 4, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if got.A < 240 {
				t.Fatalf("fallback pixel = %#v, want opaque fallback paint", got)
			}
			if tt.name == "quoted URL with fallback" {
				if got.G < 240 || got.R > 10 || got.B > 10 {
					t.Fatalf("fallback pixel = %#v, want green", got)
				}
			} else if got.R < 240 || got.G > 10 || got.B > 10 {
				t.Fatalf("fallback pixel = %#v, want red", got)
			}
		})
	}
}

// Consolidated from url_reference_css_unicode_escape_test.go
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
			raw:  `url(#shape\25 2D)`,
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

// Consolidated from url_reference_pattern_render_test.go
func TestPatternPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#p" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\70 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs>
				<rect width="8" height="4" fill="` + tt.paint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			red := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
			gap := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
			repeat := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			if red.R < 180 || red.A < 100 {
				t.Fatalf("pattern tile pixel = %#v, want visible red", red)
			}
			if gap.A != 0 {
				t.Fatalf("pattern gap pixel = %#v, want transparent", gap)
			}
			if repeat.R < 180 || repeat.A < 100 {
				t.Fatalf("repeated pattern pixel = %#v, want visible red", repeat)
			}
		})
	}
}
