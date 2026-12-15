package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGLightingPaintBuiltinsRespectClipAndMaskAlpha(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-clip-path",
			input: "FillPaint",
			target: `<defs><clipPath id="c"><rect x="2" y="2" width="5" height="7"/></clipPath></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" clip-path="url(#c)" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-alpha-mask",
			input: "StrokePaint",
			target: `<defs><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="5" height="7" fill="white" fill-opacity="0.5"/></mask></defs><path d="M2 5H12" fill="none" stroke="#30b080" stroke-width="5" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-luminance-mask",
			input: "FillPaint",
			target: `<defs><mask id="m" mask-type="luminance" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="5" height="7" fill="#808080"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-clip-and-alpha-mask",
			input: "FillPaint",
			target: `<defs><clipPath id="c"><rect x="2" y="2" width="8" height="7"/></clipPath><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="5" y="2" width="5" height="7" fill="white" fill-opacity="0.4"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" clip-path="url(#c)" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "transformed-stroke-alpha-mask",
			input: "StrokePaint",
			target: `<defs><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="7" height="7" fill="white" fill-opacity="0.6"/></mask></defs><g transform="translate(1 0) scale(0.9 1)"><path d="M2 5H12" fill="none" stroke="#30b080" stroke-width="5" mask="url(#m)" filter="url(#lighting)"/></g>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting paint input differs from SourceGraphic after clip/mask composition", tc.input)
				}
			})
		}
	}
}
