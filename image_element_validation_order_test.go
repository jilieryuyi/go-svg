package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestDrawSVGImageValidatesViewportAndTransformBeforeDecoding(t *testing.T) {
	tests := []struct {
		name string
		attrs map[string]string
		want string
	}{
		{
			name: "invalid preserveAspectRatio",
			attrs: map[string]string{
				"href": "not-a-data-uri", "width": "2", "height": "2",
				"preserveAspectRatio": "xMidYMid stretch",
			},
			want: "unsupported preserveAspectRatio mode",
		},
		{
			name: "singular transform",
			attrs: map[string]string{
				"href": "not-a-data-uri", "width": "2", "height": "2",
			},
			want: "singular transform",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			budget := &temporarySurfaceBudget{}
			m := identity()
			if tt.name == "singular transform" {
				m = matrix{}
			}
			err := drawSVGImage(dst, &svgNode{attrs: tt.attrs}, m, 1, budget)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget = %d, want 0", budget.usedPixels)
			}
		})
	}
}
