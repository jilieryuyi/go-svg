package svg2image

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestNestedSVGPercentageOriginDoesNotAddParentViewBoxMinimum(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="10 20 100 80">
		<svg x="50%" y="25%" width="20" height="20">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	blue := color.RGBA{B: 255, A: 255}
	// Percentages resolve to x=50 and y=20 user units. The root viewBox
	// then maps those coordinates by subtracting its (10,20) minimum,
	// placing the nested viewport at device-space (40,0).
	if got := img.RGBAAt(41, 1); got != blue {
		t.Fatalf("nested SVG percentage origin pixel = %#v, want %#v", got, blue)
	}
	// Adding the parent viewBox minimum a second time would incorrectly
	// place the nested viewport at device-space (50,20).
	if got := img.RGBAAt(51, 21); got != (color.RGBA{}) {
		t.Fatalf("pixel at double-offset viewport = %#v, want transparent", got)
	}
}


func TestNestedSVGPercentageSizeUsesParentViewBoxDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="10 20 100 80">
		<svg x="50%" y="25%" width="50%" height="50%">
			<rect width="100%" height="100%" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	blue := color.RGBA{B: 255, A: 255}
	for _, point := range []struct{ x, y int }{{41, 1}, {89, 39}} {
		if got := img.RGBAAt(point.x, point.y); got != blue {
			t.Errorf("pixel (%d,%d) = %#v, want %#v inside percentage-sized nested viewport", point.x, point.y, got, blue)
		}
	}
	for _, point := range []struct{ x, y int }{{90, 1}, {41, 40}} {
		if got := img.RGBAAt(point.x, point.y); got != (color.RGBA{}) {
			t.Errorf("pixel (%d,%d) = %#v, want transparent outside percentage-sized nested viewport", point.x, point.y, got)
		}
	}
}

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

func TestNestedSVGViewBoxAppliesViewportAndAspectRatio(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{35,35,red}, {45,35,red}, {35,45,red}, {25,35,color.RGBA{}}, {55,35,color.RGBA{}}, {35,55,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGWithoutViewBoxTranslatesChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="12" y="14" width="20" height="20"><rect width="5" height="5" fill="blue"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(13, 15); got != (color.RGBA{B:255,A:255}) {
		t.Fatalf("translated child pixel = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(2, 2); got != (color.RGBA{}) {
		t.Fatalf("untranslated pixel = %#v, want transparent", got)
	}
}

func TestNestedSVGClipsOverflowingChildrenToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
		<svg x="10" y="10" width="10" height="10"><rect x="-5" y="-5" width="20" height="20" fill="red"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside viewport = %#v, want %#v",got,red) }
	for _,p:=range [][2]int{{7,12},{20,12},{12,7},{12,20}} {
		if got:=img.RGBAAt(p[0],p[1]); got!=(color.RGBA{}) { t.Errorf("pixel outside viewport (%d,%d) = %#v, want transparent",p[0],p[1],got) }
	}
}

func TestNestedSVGOverflowVisibleDoesNotClipChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="10" height="10" overflow="visible"><rect x="-5" y="-5" width="20" height="20" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(7, 12); got != (color.RGBA{B:255,A:255}) { t.Fatalf("overflow-visible pixel = %#v, want opaque blue", got) }
}

func TestNestedSVGViewBoxWithoutExplicitSizeStillClipsOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" viewBox="0 0 10 10"><rect x="-5" y="-5" width="20" height="20" fill="green"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	green := color.RGBA{G:128,A:255}
	if got:=img.RGBAAt(12,12); got!=green { t.Fatalf("inside viewBox viewport = %#v, want %#v",got,green) }
	if got:=img.RGBAAt(7,12); got!=(color.RGBA{}) { t.Fatalf("outside viewBox viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageDimensionsUseParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="10" y="10" width="50%" height="50%"><rect x="-5" y="-5" width="40" height="40" fill="red"/></svg></svg>`)
	img, err := Render(src, Options{Width: 50, Height: 50})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255,A:255}
	if got:=img.RGBAAt(12,12); got!=red { t.Fatalf("inside percentage viewport = %#v, want %#v",got,red) }
	if got:=img.RGBAAt(36,20); got!=(color.RGBA{}) { t.Fatalf("outside 50%% viewport = %#v, want transparent",got) }
}

func TestNestedSVGPercentageOriginUsesParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect width="10" height="10" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	if got := img.RGBAAt(51, 21); got != blue { t.Fatalf("percentage-origin child = %#v, want %#v", got, blue) }
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) { t.Fatalf("untranslated pixel = %#v, want transparent", got) }
}

func TestNestedSVGPercentageOriginClipsAtTranslatedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="50%" y="25%" width="20" height="20"><rect x="-5" y="-5" width="30" height="30" fill="blue"/></svg></svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255,A:255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{51,21,blue}, {69,39,blue},
		{49,21,color.RGBA{}}, {70,21,color.RGBA{}},
		{51,19,color.RGBA{}}, {51,40,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestCompositeNestedSVGViewportClipsAfterRotation(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 50, 50))
	layer := image.NewRGBA(dst.Bounds())
	blue := color.RGBA{B: 255, A: 255}
	for y := 0; y < 50; y++ {
		for x := 0; x < 50; x++ { layer.SetRGBA(x, y, blue) }
	}
	angle := math.Pi / 4
	transform := matrix{a: math.Cos(angle), b: math.Sin(angle), c: -math.Sin(angle), d: math.Cos(angle), e: 20, f: 20}
	if err := compositeNestedSVGViewport(dst, layer, transform, 0, 0, 10, 10, 1); err != nil { t.Fatal(err) }
	if got := dst.RGBAAt(20, 27); got != blue {
		t.Fatalf("pixel inside rotated viewport = %#v, want %#v", got, blue)
	}
	if got := dst.RGBAAt(20, 34); got != (color.RGBA{}) {
		t.Fatalf("pixel outside rotated viewport = %#v, want transparent", got)
	}
}

func TestCompositeNestedSVGViewportClipsAfterNonUniformScale(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 50, 20))
	layer := image.NewRGBA(dst.Bounds())
	red := color.RGBA{R: 255, A: 255}
	for y := 0; y < 20; y++ {
		for x := 0; x < 50; x++ { layer.SetRGBA(x, y, red) }
	}
	transform := matrix{a: 2, d: 1, e: 10, f: 0}
	if err := compositeNestedSVGViewport(dst, layer, transform, 0, 0, 10, 10, 1); err != nil { t.Fatal(err) }
	if got := dst.RGBAAt(29, 5); got != red {
		t.Fatalf("pixel inside scaled viewport = %#v, want %#v", got, red)
	}
	if got := dst.RGBAAt(30, 5); got != (color.RGBA{}) {
		t.Fatalf("pixel outside scaled viewport = %#v, want transparent", got)
	}
}

func TestNestedSVGViewBoxPreserveAspectRatioSlice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	for _, point := range []struct{x,y int; want color.RGBA}{
		{21,40,red}, {25,40,red}, {59,40,red},
		{19,40,color.RGBA{}}, {60,40,color.RGBA{}},
		{40,29,color.RGBA{}}, {40,50,color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("slice pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGViewBoxPreserveAspectRatioNoneStretches(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<svg x="20" y="30" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="none">
			<rect width="10" height="10" fill="green"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil { t.Fatal(err) }
	green := color.RGBA{G:128, A:255}
	for _, point := range [][2]int{{21,31},{59,49}} {
		if got := img.RGBAAt(point[0],point[1]); got != green {
			t.Errorf("stretched viewport pixel (%d,%d) = %#v, want %#v",point[0],point[1],got,green)
		}
	}
	for _, point := range [][2]int{{19,31},{60,31},{21,50}} {
		if got := img.RGBAAt(point[0],point[1]); got != (color.RGBA{}) {
			t.Errorf("outside stretched viewport pixel (%d,%d) = %#v, want transparent",point[0],point[1],got)
		}
	}
}

func TestNestedSVGPercentageOriginUsesImmediateParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="50%" y="50%" width="10" height="10">
				<rect width="5" height="5" fill="red"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	if got := img.RGBAAt(36, 31); got != red {
		t.Fatalf("nested percentage origin pixel = %#v, want %#v", got, red)
	}
	if got := img.RGBAAt(51, 41); got != (color.RGBA{}) {
		t.Fatalf("pixel based on root rather than immediate parent viewport = %#v, want transparent", got)
	}
}

func TestNestedSVGPercentageDimensionsUseImmediateParentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="50%" y="50%" width="50%" height="50%">
				<rect width="100" height="100" fill="blue"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	blue := color.RGBA{B:255, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != blue {
			t.Errorf("pixel inside percentage-sized nested viewport (%d,%d) = %#v, want %#v", point[0], point[1], got, blue)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside percentage-sized nested viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGDefaultsToContainingViewportSize(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="50" height="40">
			<svg x="5" y="5">
				<rect width="100" height="100" fill="purple"/>
			</svg>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	purple := color.RGBA{R:128, B:128, A:255}
	for _, point := range [][2]int{{16,16},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != purple {
			t.Errorf("pixel inside default-sized nested viewport (%d,%d) = %#v, want %#v", point[0], point[1], got, purple)
		}
	}
	for _, point := range [][2]int{{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("pixel outside default-sized nested viewport (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGViewportContextIsPreservedThroughUseReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<g id="referenced-content">
				<svg x="50%" y="50%" width="50%" height="50%">
					<rect width="100" height="100" fill="orange"/>
				</svg>
			</g>
		</defs>
		<svg x="10" y="10" width="50" height="40">
			<use href="#referenced-content"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	orange := color.RGBA{R:255, G:165, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != orange {
			t.Errorf("referenced nested SVG pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, orange)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("referenced nested SVG overflow pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestUseOfNestedSVGResolvesPercentagesInCurrentViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<svg id="nested-shape" x="50%" y="50%" width="50%" height="50%">
				<rect width="100" height="100" fill="cyan"/>
			</svg>
		</defs>
		<svg x="10" y="10" width="50" height="40">
			<use href="#nested-shape"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	cyan := color.RGBA{G:255, B:255, A:255}
	for _, point := range [][2]int{{36,31},{59,49}} {
		if got := img.RGBAAt(point[0], point[1]); got != cyan {
			t.Errorf("used nested SVG pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, cyan)
		}
	}
	for _, point := range [][2]int{{34,31},{60,49},{59,50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("used nested SVG overflow pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestNestedSVGViewBoxXMaxYMaxMeetUnderParentTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<g transform="translate(5 3)">
			<svg x="10" y="10" width="60" height="40" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet">
				<rect width="10" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil { t.Fatal(err) }
	red := color.RGBA{R:255, A:255}
	for _, point := range [][2]int{{35,13},{50,30},{74,52}} {
		if got := img.RGBAAt(point[0], point[1]); got != red {
			t.Errorf("aligned viewport pixel (%d,%d) = %#v, want %#v", point[0], point[1], got, red)
		}
	}
	for _, point := range [][2]int{{34,30},{75,30},{50,12},{50,53}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside aligned viewport pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

func TestUseCircularReferencesAreSkippedWithoutBlockingSiblings(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<defs>
			<g id="a"><use href="#b"/></g>
			<g id="b"><use href="#a"/></g>
		</defs>
		<use href="#a"/>
		<rect x="10" width="10" height="10" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("circular use reference should be safely skipped: %v", err) }
	if got := img.RGBAAt(15, 5); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("unrelated sibling was not rendered after circular reference: %#v", got)
	}
	if got := img.RGBAAt(5, 5); got != (color.RGBA{}) {
		t.Fatalf("circular reference unexpectedly rendered pixels: %#v", got)
	}
}

func TestUseReferenceDepthLimitReturnsDocumentTooComplex(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		b.WriteString(`<g id="ref`)
		b.WriteString(strconv.Itoa(i))
		b.WriteString(`"><use href="#ref`)
		b.WriteString(strconv.Itoa(i+1))
		b.WriteString(`"/></g>`)
	}
	b.WriteString(`<g id="ref`)
	b.WriteString(strconv.Itoa(maxSVGReferenceDepth+1))
	b.WriteString(`"><rect width="10" height="10" fill="red"/></g></defs><use href="#ref0"/></svg>`)
	_, err := Render([]byte(b.String()), Options{Width: 10, Height: 10})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render error = %v, want ErrDocumentTooComplex", err)
	}
}

// Extreme uniform scales must not overflow or underflow the determinant
// while testing whether a device-space pixel belongs to a nested viewport.
func TestNestedSVGViewportContainsExtremeUniformScales(t *testing.T) {
	for _, tt := range []struct {
		name string
		transform matrix
		px, py float64
	}{
		{name: "large", transform: matrix{a: 1e200, d: 1e200}, px: 5e199, py: 5e199},
		{name: "small", transform: matrix{a: 1e-200, d: 1e-200}, px: 5e-201, py: 5e-201},
		{name: "anisotropic", transform: matrix{a: 1e308, d: 1e-308}, px: 5e307, py: 5e-309},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !nestedSVGViewportContains(tt.transform, 0, 0, 1, 1, tt.px, tt.py) {
				t.Fatal("point inside transformed viewport was rejected")
			}
			if nestedSVGViewportContains(tt.transform, 0, 0, 1, 1, tt.px*3, tt.py*3) {
				t.Fatal("point outside transformed viewport was accepted")
			}
		})
	}
}


func TestCompositorsHandlePartiallyOverlappingImageBounds(t *testing.T) {
	t.Run("nested viewport", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		for y := 0; y < 2; y++ {
			for x := 1; x < 4; x++ {
				layer.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
			}
		}
		if err := compositeNestedSVGViewport(dst, layer, identity(), 0, 0, 10, 10, 1); err != nil {
			t.Fatal(err)
		}
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside layer bounds = %#v, want transparent", got)
		}
		for _, x := range []int{1, 2} {
			if got := dst.RGBAAt(x, 0); got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("overlapping pixel %d = %#v, want opaque green", x, got)
			}
		}
	})

	t.Run("opacity", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		layer.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
		compositeOpacity(dst, layer, 1)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside layer bounds = %#v, want transparent", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 255, A: 255}) {
			t.Fatalf("overlapping pixel = %#v, want opaque red", got)
		}
	})

	t.Run("mask", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		layer := image.NewRGBA(image.Rect(1, 0, 4, 2))
		mask := image.NewRGBA(image.Rect(2, 0, 4, 2))
		layer.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})
		mask.SetRGBA(2, 0, color.RGBA{A: 255})
		compositeMasked(dst, layer, mask)
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel outside mask bounds = %#v, want transparent", got)
		}
		if got := dst.RGBAAt(2, 0); got != (color.RGBA{B: 255, A: 255}) {
			t.Fatalf("overlapping masked pixel = %#v, want opaque blue", got)
		}
	})
}

func TestTemporarySurfaceBudgetNestedViewportContextRestoresParent(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 200, viewportHeight: 100,
		viewportOriginX: -10, viewportOriginY: 5,
	}
	restore := budget.pushViewport(40, 20, 7, -3)
	if budget.viewportWidth != 40 || budget.viewportHeight != 20 || budget.viewportOriginX != 7 || budget.viewportOriginY != -3 {
		t.Fatalf("nested viewport context = (%v, %v, %v, %v), want (40, 20, 7, -3)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	restore()
	if budget.viewportWidth != 200 || budget.viewportHeight != 100 || budget.viewportOriginX != -10 || budget.viewportOriginY != 5 {
		t.Fatalf("restored viewport context = (%v, %v, %v, %v), want (200, 100, -10, 5)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}

func TestTemporarySurfaceBudgetNestedViewportContextSupportsNestedScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 80}
	restoreOuter := budget.pushViewport(50, 40, 3, 4)
	restoreInner := budget.pushViewport(12, 8, -2, 6)
	restoreInner()
	if budget.viewportWidth != 50 || budget.viewportHeight != 40 || budget.viewportOriginX != 3 || budget.viewportOriginY != 4 {
		t.Fatalf("outer viewport context after inner restore = (%v, %v, %v, %v)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	restoreOuter()
	if budget.viewportWidth != 100 || budget.viewportHeight != 80 {
		t.Fatalf("root viewport context after outer restore = (%v, %v)", budget.viewportWidth, budget.viewportHeight)
	}
}


func TestNestedSVGViewportMatrixComposesParentTransformAndNonzeroViewBox(t *testing.T) {
	n := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "10", "y": "20",
			"width": "40", "height": "30",
			"viewBox": "5 6 10 10",
			"preserveAspectRatio": "none",
		},
	}
	parent := matrix{a: 2, d: 3, e: 5, f: 7}
	got, visible, err := nestedSVGViewportMatrix(n, parent, 100, 100, 100, 100)
	if err != nil {
		t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
	}
	if !visible {
		t.Fatal("nestedSVGViewportMatrix() visible = false, want true")
	}
	want := matrix{a: 8, d: 9, e: -15, f: 13}
	if got != want {
		t.Fatalf("nestedSVGViewportMatrix() = %#v, want %#v", got, want)
	}
}


func TestNestedSVGOwnTransformComposesWithNonzeroViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="70">
		<svg x="10" y="20" width="40" height="30" viewBox="5 6 10 10" preserveAspectRatio="none" transform="translate(5 3)">
			<rect x="5" y="6" width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{20, 30, red},
		{50, 50, red},
		{14, 30, color.RGBA{}},
		{55, 30, color.RGBA{}},
		{20, 22, color.RGBA{}},
		{20, 53, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}


func TestNestedSVGOwnTransformComposesWithViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<svg x="20" y="20" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid meet" transform="translate(5 3)">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.RGBA{R: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{36, 24, red},
		{54, 42, red},
		{34, 24, color.RGBA{}},
		{56, 24, color.RGBA{}},
		{36, 22, color.RGBA{}},
		{36, 43, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("meet pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}

func TestNestedSVGOwnTransformComposesWithViewBoxSlice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<svg x="20" y="20" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice" transform="translate(5 3)">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 70})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.RGBA{B: 255, A: 255}
	for _, point := range []struct {
		x, y int
		want color.RGBA
	}{
		{26, 24, blue},
		{64, 42, blue},
		{24, 24, color.RGBA{}},
		{66, 24, color.RGBA{}},
		{26, 22, color.RGBA{}},
		{26, 43, color.RGBA{}},
	} {
		if got := img.RGBAAt(point.x, point.y); got != point.want {
			t.Errorf("slice pixel (%d,%d) = %#v, want %#v", point.x, point.y, got, point.want)
		}
	}
}


func TestNestedSVGViewportMatrixAllPreserveAspectRatioAlignments(t *testing.T) {
	alignments := []string{
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	for _, mode := range []string{"meet", "slice"} {
		for _, align := range alignments {
			t.Run(align+"/"+mode, func(t *testing.T) {
				n := &svgNode{
					name: "svg",
					attrs: map[string]string{
						"x": "20", "y": "30",
						"width": "40", "height": "20",
						"viewBox": "2 3 10 10",
						"preserveAspectRatio": align + " " + mode,
					},
				}
				got, visible, err := nestedSVGViewportMatrix(n, identity(), 100, 100, 100, 100)
				if err != nil {
					t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
				}
				if !visible {
					t.Fatal("nestedSVGViewportMatrix() visible = false, want true")
				}
				scale, offsetX, offsetY := 2.0, 0.0, 0.0
				if mode == "slice" {
					scale = 4
					if strings.HasSuffix(align, "YMid") {
						offsetY = -10
					} else if strings.HasSuffix(align, "YMax") {
						offsetY = -20
					}
				} else {
					if strings.HasPrefix(align, "xMid") {
						offsetX = 10
					} else if strings.HasPrefix(align, "xMax") {
						offsetX = 20
					}
				}
				want := matrix{
					a: scale, d: scale,
					e: 20 + offsetX - 2*scale,
					f: 30 + offsetY - 3*scale,
				}
				if got != want {
					t.Fatalf("nestedSVGViewportMatrix() = %#v, want %#v", got, want)
				}
			})
		}
	}
}
