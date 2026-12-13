package svg2image

import "testing"

func TestFilterColorInterpolationResolution(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		filter    *svgNode
		want      string
		wantErr   bool
	}{
		{
			name:      "default is linearRGB",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter"},
			want:      "linearRGB",
		},
		{
			name:      "filter presentation attribute",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "sRGB",
		},
		{
			name:      "primitive overrides filter",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "linearRGB",
		},
		{
			name:      "style declaration",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"style": "color-interpolation-filters: sRGB"}},
			filter:    &svgNode{name: "filter"},
			want:      "sRGB",
		},
		{
			name:      "invalid value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "display-p3"}},
			filter:    &svgNode{name: "filter"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := filterColorInterpolation(tt.primitive, tt.filter)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected invalid color-interpolation-filters value to fail")
				}
				return
			}
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("filterColorInterpolation() = %q, want %q", got, tt.want)
			}
		})
	}
}
