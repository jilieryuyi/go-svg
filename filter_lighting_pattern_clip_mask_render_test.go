package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGLightingPatternPaintHolesComposeWithClipAndMasks(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-pattern-clip",
			input: "FillPaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#d05030"/></pattern><clipPath id="c"><rect x="2" y="2" width="6" height="7"/></clipPath></defs><rect x="2" y="2" width="10" height="7" fill="url(#p)" stroke="none" clip-path="url(#c)" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-pattern-alpha-mask",
			input: "FillPaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#d05030"/></pattern><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="6" height="7" fill="white" fill-opacity="0.5"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="url(#p)" stroke="none" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-pattern-luminance-mask",
			input: "StrokePaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="#30b080"/></pattern><mask id="m" mask-type="luminance" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="6" height="7" fill="#808080"/></mask></defs><path d="M2 5H12" fill="none" stroke="url(#p)" stroke-width="5" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "transformed-pattern-clip-mask",
			input: "FillPaint",
			target: `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="translate(1 0) scale(0.9 1)"><rect width="2" height="4" fill="#d05030"/></pattern><clipPath id="c"><rect x="2" y="2" width="9" height="7"/></clipPath><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="4" y="2" width="5" height="7" fill="white" fill-opacity="0.6"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="url(#p)" stroke="none" clip-path="url(#c)" mask="url(#m)" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting pattern alpha differs from SourceGraphic with clip/mask/transform composition", tc.input)
				}
			})
		}
	}
}
