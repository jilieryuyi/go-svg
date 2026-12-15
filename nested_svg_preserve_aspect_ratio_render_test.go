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


func TestNestedSVGDefaultPreserveAspectRatioMatchesExplicitMeet(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10">
			<rect x="10" y="20" width="5" height="5" fill="red"/>
		</svg>
	</svg>`
	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="xMidYMid meet">
			<rect x="10" y="20" width="5" height="5" fill="red"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, base, explicit)
}

func TestNestedSVGPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	none := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	noneMeet := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none meet">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	noneSlice := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" viewBox="10 20 10 10" preserveAspectRatio="none slice">
			<rect x="10" y="20" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, none, noneMeet)
	assertNestedSVGRenderEquivalent(t, none, noneSlice)
}

func TestNestedSVGPreserveAspectRatioIgnoredWithoutViewBox(t *testing.T) {
	without := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20">
			<rect x="0" y="0" width="5" height="5" fill="green"/>
		</svg>
	</svg>`
	with := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="40">
		<svg x="10" y="10" width="30" height="20" preserveAspectRatio="xMaxYMax slice">
			<rect x="0" y="0" width="5" height="5" fill="green"/>
		</svg>
	</svg>`
	assertNestedSVGRenderEquivalent(t, without, with)
}

func TestNestedSVGZeroViewportDimensionDoesNotRender(t *testing.T) {
	for _, nested := range []string{
		`<svg x="10" y="10" width="0" height="20"><rect width="20" height="20" fill="red"/></svg>`,
		`<svg x="10" y="10" width="20" height="0"><rect width="20" height="20" fill="red"/></svg>`,
	} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">` + nested + `</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 40})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		for y := 0; y < 40; y++ {
			for x := 0; x < 40; x++ {
				if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("zero-sized nested viewport painted pixel (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

func assertNestedSVGRenderEquivalent(t *testing.T, first, second string) {
	t.Helper()
	a, err := Render([]byte(first), Options{Width: 50, Height: 40})
	if err != nil {
		t.Fatalf("Render(first) error = %v", err)
	}
	b, err := Render([]byte(second), Options{Width: 50, Height: 40})
	if err != nil {
		t.Fatalf("Render(second) error = %v", err)
	}
	if a.Bounds() != b.Bounds() {
		t.Fatalf("bounds differ: %v != %v", a.Bounds(), b.Bounds())
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if got, want := a.RGBAAt(x, y), b.RGBAAt(x, y); got != want {
				t.Fatalf("render mismatch at (%d,%d): %#v != %#v", x, y, got, want)
			}
		}
	}
}


func TestNestedSVGNegativeViewBoxDimensionFallsBackToNoViewBox(t *testing.T) {
	for _, viewBox := range []string{"0 0 -10 10", "0 0 10 -10"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
				<svg x="10" y="10" width="20" height="20" viewBox="` + viewBox + `">
					<rect x="0" y="0" width="5" height="5" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v; a negative viewBox extent must be ignored, not invalidate the SVG element", err)
			}
			if got := img.RGBAAt(11, 11); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("fallback child pixel = %#v, want opaque red", got)
			}
		})
	}
}

func TestNestedSVGZeroViewBoxDimensionDisablesRendering(t *testing.T) {
	for _, viewBox := range []string{"0 0 0 10", "0 0 10 0"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
				<svg x="10" y="10" width="20" height="20" viewBox="` + viewBox + `">
					<rect width="20" height="20" fill="blue"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 40; y++ {
				for x := 0; x < 40; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("zero viewBox dimension painted pixel (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
