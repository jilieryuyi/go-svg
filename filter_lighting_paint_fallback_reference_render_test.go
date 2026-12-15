package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGLightingPaintFallbackWithCyclicServersMatchesSourceGraphic(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-cyclic-gradient",
			input: "FillPaint",
			target: `<defs><linearGradient id="a" href="#b"/><linearGradient id="b" href="#a"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#a) #d05030" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-cyclic-gradient",
			input: "StrokePaint",
			target: `<defs><linearGradient id="a" href="#b"/><linearGradient id="b" href="#a"/></defs><path d="M2 5H12" fill="none" stroke="url(#a) #30b080" stroke-width="5" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-cyclic-pattern",
			input: "FillPaint",
			target: `<defs><pattern id="a" href="#b"/><pattern id="b" href="#a"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#a) #d05030" stroke="none" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s fallback paint input differs from SourceGraphic for %s", tc.input, tc.name)
				}
			})
		}
	}
}


func TestSVGLightingResolvedPaintServersOverrideFallback(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-inherited-gradient",
			input: "FillPaint",
			target: `<defs><linearGradient id="base"><stop offset="0" stop-color="#d05030"/><stop offset="1" stop-color="#d05030"/></linearGradient><linearGradient id="paint" href="#base"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#paint) blue" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-inherited-pattern",
			input: "StrokePaint",
			target: `<defs><pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="#30b080"/></pattern><pattern id="paint" href="#base"/></defs><path d="M2 5H12" fill="none" stroke="url(#paint) blue" stroke-width="5" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s resolved server did not preserve its paint over fallback for %s", tc.input, tc.name)
				}
			})
		}
	}
}
