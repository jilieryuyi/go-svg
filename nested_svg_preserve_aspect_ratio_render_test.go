package svg2image

import (
	"fmt"
	"image/color"
	"testing"
)

// Exercise the public renderer for every preserveAspectRatio edge/center
// alignment. A small off-center rectangle makes the alignment offset visible:
// meet exposes horizontal letterboxing, while slice exposes vertical cropping.
func TestNestedSVGPreserveAspectRatioEdgeAlignmentsRender(t *testing.T) {
	alignments := []string{
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	red := color.RGBA{R: 255, A: 255}

	for _, mode := range []string{"meet", "slice"} {
		for _, alignment := range alignments {
			t.Run(fmt.Sprintf("%s/%s", mode, alignment), func(t *testing.T) {
				src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
					<svg x="10" y="10" width="30" height="20"
						viewBox="10 20 10 10" preserveAspectRatio="%s %s">
						<rect x="10" y="20" width="5" height="5" fill="red"/>
					</svg>
				</svg>`, alignment, mode))
				img, err := Render(src, Options{Width: 50, Height: 40})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}

				if mode == "meet" {
					xStart := map[string]int{"xMin": 10, "xMid": 15, "xMax": 20}[alignment[:4]]
					inside := img.RGBAAt(xStart+1, 11)
					if inside != red {
						t.Fatalf("meet aligned interior pixel = %#v, want %#v", inside, red)
					}
					for _, p := range [][2]int{{xStart - 1, 11}, {xStart + 10, 11}, {xStart + 1, 9}, {xStart + 1, 20}} {
						if got := img.RGBAAt(p[0], p[1]); got != (color.RGBA{}) {
							t.Errorf("meet boundary pixel (%d,%d) = %#v, want transparent", p[0], p[1], got)
						}
					}
					return
				}

				yStart := map[string]int{"YMin": 10, "YMid": 5, "YMax": 0}[alignment[4:]]
				visibleBottom := 10 + yStart + 15
				insideY := visibleBottom - 1
				if got := img.RGBAAt(11, insideY); got != red {
					t.Fatalf("slice aligned interior pixel (%d,%d) = %#v, want %#v", 11, insideY, got, red)
				}
				if got := img.RGBAAt(11, visibleBottom); got != (color.RGBA{}) {
					t.Errorf("slice aligned crop boundary pixel (%d,%d) = %#v, want transparent", 11, visibleBottom, got)
				}
				if got := img.RGBAAt(25, 11); got != (color.RGBA{}) {
					t.Errorf("slice rectangle right edge = %#v, want transparent", got)
				}
			})
		}
	}
}
