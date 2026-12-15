package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGLightingPaintFallbackCurrentColorMatchesSourceGraphic(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-currentColor-fallback",
			input: "FillPaint",
			target: `<g color="#8040c0"><rect x="2" y="2" width="10" height="7" fill="url(#missing-fill) currentColor" stroke="none" filter="url(#lighting)"/></g>`,
		},
		{
			name: "stroke-currentColor-fallback",
			input: "StrokePaint",
			target: `<g color="#20a060"><path d="M2 5H12" fill="none" stroke="url('#missing-stroke') currentColor" stroke-width="5" filter="url(#lighting)"/></g>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting %s fallback differs from SourceGraphic", primitive, tc.name)
				}
			})
		}
	}
}
