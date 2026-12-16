package svg2image

import (
	"testing"
)

func TestInvalidMarkerReferencesAreIgnored(t *testing.T) {
	tests := []struct {
		name string
		defs string
		ref  string
	}{
		{
			name: "missing marker",
			ref:  "url(#missing)",
		},
		{
			name: "reference to non-marker element",
			defs: `<linearGradient id="not-a-marker"><stop offset="0" stop-color="red"/></linearGradient>`,
			ref:  "url(#not-a-marker)",
		},
		{
			name: "external document reference is not resolved",
			ref:  "url(other.svg#external-marker)",
		},
		{
			name: "empty fragment reference",
			ref:  "url(#)",
		},
		{
			name: "unterminated URL function",
			ref:  "url(#missing",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>` + tt.defs + `</defs>
				<path d="M1 2 L6 2" fill="none" stroke="black" marker-end="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			if _, err := Render(src, opts); err != nil {
				t.Fatalf("Render() error = %v, want invalid marker reference to be ignored", err)
			}
		})
	}
}
