package svg2image

import (
	"image"
	"testing"
)

func TestFilterTileInputRegionSelection(t *testing.T) {
	current := image.Rect(2, 2, 4, 4)
	filter := image.Rect(0, 0, 12, 10)
	named := image.Rect(3, 1, 7, 5)
	results := map[string]image.Rectangle{"named": named}

	tests := []struct {
		name string
		input string
		want image.Rectangle
	}{
		{name: "omitted input uses current result", input: "", want: current},
		{name: "whitespace input uses current result", input: "  ", want: current},
		{name: "SourceGraphic uses filter region", input: "SourceGraphic", want: filter},
		{name: "SourceAlpha uses filter region", input: "SourceAlpha", want: filter},
		{name: "BackgroundImage uses filter region", input: "BackgroundImage", want: filter},
		{name: "BackgroundAlpha uses filter region", input: "BackgroundAlpha", want: filter},
		{name: "FillPaint uses filter region", input: "FillPaint", want: filter},
		{name: "StrokePaint uses filter region", input: "StrokePaint", want: filter},
		{name: "named result preserves primitive subregion", input: "named", want: named},
		{name: "named result trims input name", input: " named ", want: named},
		{name: "unresolved name falls back to current region", input: "missing", want: current},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterTileInputRegion(tt.input, current, filter, results); got != tt.want {
				t.Fatalf("filterTileInputRegion(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
