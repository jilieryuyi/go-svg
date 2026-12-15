package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGLightingPatternPaintAlphaHolesMatchSourceGraphic(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-pattern-alpha-holes",
			input: "FillPaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#e04020"/></pattern></defs><rect x="2" y="2" width="10" height="7" fill="url(#p)" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-pattern-alpha-holes",
			input: "StrokePaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#20c080"/></pattern></defs><path d="M2 5H12" fill="none" stroke="url(#p)" stroke-width="5" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-pattern-with-element-opacity",
			input: "FillPaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#e04020" fill-opacity="0.5"/></pattern></defs><rect x="2" y="2" width="10" height="7" fill="url(#p)" opacity="0.6" stroke="none" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting pattern alpha differs from SourceGraphic; transparent pattern cells must remain height-field holes", tc.input)
				}
			})
		}
	}
}

func TestSVGLightingNonePaintInputsAreTransparent(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-none",
			input: "FillPaint",
			target: `<rect x="2" y="2" width="10" height="7" fill="none" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-none",
			input: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="none" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				pixels := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				for i := 3; i < len(pixels); i += 4 {
					if pixels[i] != 0 {
						t.Fatalf("%s with %s produced non-zero alpha at pixel %d: %d", primitive, tc.input, (i-3)/4, pixels[i])
					}
				}
			})
		}
	}
}

func TestSVGLightingUnresolvedPaintServerUsesFallbackAlpha(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-fallback",
			input: "FillPaint",
			target: `<rect x="2" y="2" width="10" height="7" fill="url(#missing-fill) #e04020" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-fallback",
			input: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="url(#missing-stroke) #20c080" stroke-width="5" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting fallback paint alpha differs from SourceGraphic", tc.input)
				}
			})
		}
	}
}
