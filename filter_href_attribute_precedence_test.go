package svg2image

import "testing"

func TestFilterImageHrefUsesAttributePresencePrecedence(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
		want  string
	}{
		{
			name:  "SVG2 href wins over XLink",
			attrs: map[string]string{"href": "#svg2", "xlink:href": "#legacy"},
			want:  "#svg2",
		},
		{
			name:  "empty SVG2 href does not fall back",
			attrs: map[string]string{"href": "", "xlink:href": "#legacy"},
			want:  "",
		},
		{
			name:  "whitespace SVG2 href does not fall back",
			attrs: map[string]string{"href": "  ", "xlink:href": "#legacy"},
			want:  "",
		},
		{
			name:  "XLink is used when SVG2 href is absent",
			attrs: map[string]string{"xlink:href": "#legacy"},
			want:  "#legacy",
		},
		{
			name:  "missing both references",
			attrs: map[string]string{},
			want:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterImageHref(tt.attrs); got != tt.want {
				t.Fatalf("filterImageHref(%#v) = %q, want %q", tt.attrs, got, tt.want)
			}
		})
	}
}
