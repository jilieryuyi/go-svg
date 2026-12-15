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


func TestFilterTileRepeatsOnlyItsResolvedInputRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 2))
	src.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
	src.SetRGBA(2, 1, color.RGBA{R: 255, G: 255, A: 255})
	src.SetRGBA(0, 0, color.RGBA{A: 255})
	src.SetRGBA(4, 1, color.RGBA{A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 7, 4))
	tileFilterSurface(dst, src, image.Rect(1, 0, 3, 2))
	for y := 0; y < 4; y++ {
		for x := 0; x < 7; x++ {
			want := src.RGBAAt(1+x%2, y%2)
			if got := dst.RGBAAt(x, y); got != want {
				t.Fatalf("tile pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestFilterTileEmptyInputRegionClearsDestination(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			dst.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	tileFilterSurface(dst, src, image.Rectangle{})
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			if got := dst.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("empty tile pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
