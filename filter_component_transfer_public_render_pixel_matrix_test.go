package svg2image

import (
	"testing"
)

// Fixed sRGB output bytes cover every supported feComponentTransfer function
// through Render, rather than relying only on the function-level evaluator.
func TestSVGFeComponentTransferFunctionTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name     string
		function string
		want     uint8
	}{
		{"identity", `<feFuncR type="identity"/>`, 128},
		{"table interpolation", `<feFuncR type="table" tableValues="0 0.25 1"/>`, 65},
		{"discrete threshold", `<feFuncR type="discrete" tableValues="0 1"/>`, 255},
		{"linear", `<feFuncR type="linear" slope="0.5" intercept="0.25"/>`, 128},
		{"gamma", `<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>`, 64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := renderComponentTransferFixture(t, `<feComponentTransfer>`+tc.function+`</feComponentTransfer>`, "#800000")
			if got.R != tc.want || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("rendered %s transfer = %#v, want RGBA(%d,0,0,255)", tc.name, got, tc.want)
			}
		})
	}
}

func TestSVGFeComponentTransferPublicRenderAlphaPremultiplication(t *testing.T) {
	got := renderComponentTransferFixture(t,
		`<feComponentTransfer><feFuncA type="linear" slope="0" intercept="0.5"/></feComponentTransfer>`,
		"#804020")
	if got.R != 64 || got.G != 32 || got.B != 16 || got.A != 128 {
		t.Fatalf("alpha transfer output = %#v, want premultiplied RGBA(64,32,16,128)", got)
	}
}
