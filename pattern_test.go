package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestSVGSubtreeContainsPattern(t *testing.T) {
	if svgSubtreeContainsPattern(nil) {
		t.Fatal("nil subtree must not contain a Pattern")
	}
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "defs", children: []*svgNode{{name: "linearGradient"}}},
		{name: "g", children: []*svgNode{{name: "rect"}}},
	}}
	if svgSubtreeContainsPattern(root) {
		t.Fatal("subtree without Pattern definitions was reported as containing one")
	}
	root.children[0].children = append(root.children[0].children, &svgNode{name: "pattern"})
	if !svgSubtreeContainsPattern(root) {
		t.Fatal("nested Pattern definition was not detected")
	}
}

// Consolidated from pattern_test.go
// Consolidated from pattern_test.go
// Consolidated from pattern_test.go
// Consolidated from pattern_test.go
// Consolidated from pattern_test.go
// Consolidated from pattern_test.go
func renderPatternFixture(t *testing.T, patternAttrs string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+patternAttrs+`>
			<rect x="0" y="0" width="2" height="4" fill="#ff0000"/>
		</pattern></defs>
		<rect width="16" height="8" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func TestRenderUserSpacePatternRepeatsTile(t *testing.T) {
	img := renderPatternFixture(t, "")
	red := img.RGBAAt(0, 2)
	gap := img.RGBAAt(3, 2)
	next := img.RGBAAt(4, 2)
	if red.R < 240 || red.A < 240 { t.Fatalf("first tile content missing: %#v", red) }
	if gap.A != 0 { t.Fatalf("transparent half of tile should remain transparent: %#v", gap) }
	if next.R < 240 || next.A < 240 { t.Fatalf("pattern did not repeat: %#v", next) }
}

func TestPatternTransformMovesTile(t *testing.T) {
	img := renderPatternFixture(t, `patternTransform="translate(2 0)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 { t.Fatalf("translated tile should leave initial gap: %#v", got) }
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 { t.Fatalf("translated tile content missing: %#v", got) }
}

func TestUserSpacePatternContentUsesNonZeroTileOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="4" y="2" width="4" height="4">
				<rect x="4" y="2" width="1" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="6" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(non-zero-origin user-space Pattern): %v", err)
	}
	// The content occupies the full tile height, so its repeated copies
	// also cover y=0 (the preceding tile row). Check both the declared tile
	// row and the wrapped row to ensure sampling preserves the lattice phase.
	for _, point := range [][2]int{{0, 2}, {0, 5}, {4, 2}, {4, 5}, {0, 0}, {4, 0}} {
		if got := img.RGBAAt(point[0], point[1]); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("Pattern content missing at (%d,%d): %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 2}, {5, 2}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("Pattern transparent tile area painted at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}

func TestPatternFillOpacityAppliesToTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern></defs>
		<rect width="8" height="8" fill="url(#p)" fill-opacity="0.5"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA)
	if got.A < 120 || got.A > 136 { t.Fatalf("fill opacity not applied to pattern: %#v", got) }
}

func TestDefaultObjectBoundingBoxPatternUsesUserSpaceContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs><pattern id="p" width="1" height="1"><rect width="2" height="2" fill="red"/></pattern></defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(0,0); got.R < 240 || got.A < 240 {
		t.Fatalf("default mixed-unit pattern content missing at its user-space extent: %#v", got)
	}
	if got := img.RGBAAt(4,4); got.A != 0 {
		t.Fatalf("user-space pattern content unexpectedly scaled with object bounds: %#v", got)
	}
}

func TestPatternPaintCanBeUsedForStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="blue"/></pattern></defs>
		<path d="M1 4H15" fill="none" stroke="url(#p)" stroke-width="4"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(1,4); got.B < 200 || got.A < 200 { t.Fatalf("pattern stroke was not painted: %#v", got) }
}

func TestPatternPaintComposesWithGradientInTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="g" x1="0" y1="0" x2="1" y2="0"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#g)"/></pattern>
		</defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	left, right := img.RGBAAt(0,2), img.RGBAAt(3,2)
	if left.R <= left.B || right.B <= right.R { t.Fatalf("gradient inside pattern tile not sampled: left=%#v right=%#v", left, right) }
}

func TestPatternDefinitionsRespectCountAndAggregateBudgets(t *testing.T) {
	root := &svgNode{name:"svg", attrs:map[string]string{}, children:make([]*svgNode,0,70)}
	for i:=0;i<70;i++ {
		root.children=append(root.children,&svgNode{name:"pattern",attrs:map[string]string{
			"id":fmt.Sprintf("p%d",i),"patternUnits":"userSpaceOnUse","width":"1","height":"1",
		},children:[]*svgNode{{name:"rect",attrs:map[string]string{"width":"1","height":"1","fill":"red"}}}})
	}
	ids:=make(map[string]*svgNode)
	for _,n:=range root.children { ids[n.attrs["id"]]=n }
	budget:=&temporarySurfaceBudget{}
	patterns,release:=buildPatterns(root,nil,ids,budget)
	defer release()
	if len(patterns)!=64 { t.Fatalf("pattern count = %d, want 64",len(patterns)) }

	large:=&svgNode{name:"svg",attrs:map[string]string{},children:make([]*svgNode,0,20)}
	largeIDs:=make(map[string]*svgNode)
	for i:=0;i<20;i++ {
		n:=&svgNode{name:"pattern",attrs:map[string]string{
			"id":fmt.Sprintf("large%d",i),"patternUnits":"userSpaceOnUse","width":"128","height":"128",
		}}
		large.children=append(large.children,n);largeIDs[n.attrs["id"]]=n
	}
	largeBudget:=&temporarySurfaceBudget{}
	bounded,releaseLarge:=buildPatterns(large,nil,largeIDs,largeBudget)
	defer releaseLarge()
	if len(bounded)!=16 { t.Fatalf("aggregate tile budget admitted %d patterns, want 16",len(bounded)) }
}

func TestPatternPaintOnPathFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="green"/></pattern></defs>
		<path d="M0 0H8V4H0Z" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	first, gap, repeat := img.RGBAAt(0,2), img.RGBAAt(3,2), img.RGBAAt(4,2)
	if first.G < 100 || first.A < 200 { t.Fatalf("path pattern fill missing: %#v", first) }
	if gap.A != 0 { t.Fatalf("path pattern transparent gap was lost: %#v", gap) }
	if repeat.G < 100 || repeat.A < 200 { t.Fatalf("path pattern did not repeat: %#v", repeat) }
}

func TestPatternHrefInheritsAttributesAndChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	red, gap, repeat := img.RGBAAt(0,2), img.RGBAAt(3,2), img.RGBAAt(4,2)
	if red.R < 240 || red.A < 240 { t.Fatalf("inherited pattern content missing: %#v", red) }
	if gap.A != 0 { t.Fatalf("inherited transparent tile area lost: %#v", gap) }
	if repeat.R < 240 || repeat.A < 240 { t.Fatalf("inherited pattern did not repeat: %#v", repeat) }
}

func TestPatternHrefOwnChildrenOverrideInheritedChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	blue, gap := img.RGBAAt(0,2), img.RGBAAt(3,2)
	if blue.B < 240 || blue.A < 240 { t.Fatalf("derived pattern content missing: %#v", blue) }
	if gap.A != 0 { t.Fatalf("base children were not replaced by derived children: %#v", gap) }
}

func TestPatternHrefCycleDoesNotRecurse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="a" href="#b"/>
			<pattern id="b" href="#a"/>
		</defs>
		<rect width="4" height="4" fill="url(#a)"/>
	</svg>`)
	img, err := Render(src, Options{Width:4, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2,2); got.A != 0 { t.Fatalf("cyclic pattern reference unexpectedly painted: %#v", got) }
}

func TestPatternHrefInheritsThroughDescriptiveOnlyChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"><title>Derived pattern</title></pattern>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(0,2); got.R < 240 || got.A < 240 {
		t.Fatalf("descriptive-only pattern children blocked inherited content: %#v", got)
	}
	if got := img.RGBAAt(3,2); got.A != 0 {
		t.Fatalf("inherited transparent tile area lost: %#v", got)
	}
}

func TestObjectBoundingBoxPatternRepeatsRelativeToTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" x="0" y="0" width="50%" height="100%">
				<!-- Content percentages use the object-bounding-box coordinate
				     system (0..1), not a fraction of the Pattern tile. The tile
				     is 50% wide, so 25% content leaves a half-tile gap. -->
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:12, Height:6})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{2, 6} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("objectBoundingBox pattern tile missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{4, 8} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("objectBoundingBox pattern gap should remain transparent at x=%d: %#v", x, got)
		}
	}
}

func TestObjectBoundingBoxPatternWithUserSpaceContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" width="0.5" height="1">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:12, Height:6})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{2, 6} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("userSpaceOnUse content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{4, 8} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("mixed-unit pattern gap should remain transparent at x=%d: %#v", x, got)
		}
	}
}

func TestUserSpacePatternObjectBoundingBoxContentPercentagesUseUnitViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect x="0" y="0" width="50%" height="100%" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#p)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("objectBoundingBox percentage content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("objectBoundingBox percentage content should leave a half-tile gap at x=%d: %#v", x, got)
		}
	}
}

func TestUserSpacePatternWithObjectBoundingBoxContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect x="0" y="0" width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 4} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("objectBoundingBox content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 6} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("mixed-unit pattern gap should remain transparent at x=%d: %#v", x, got)
		}
	}
}

func TestPatternXLinkHrefInheritsDefinition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(0, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("xlink:href pattern content missing: %#v", got)
	}
	if got := img.RGBAAt(3, 2); got.A != 0 {
		t.Fatalf("xlink:href inherited transparent area lost: %#v", got)
	}
}

func TestPatternViewBoxMapsContentIntoTileViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 2 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("viewBox content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("viewBox transparent region lost at x=%d: %#v", x, got)
		}
	}
}

func TestPatternViewBoxPreserveAspectRatioNone(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 4 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("nonuniform viewBox content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("nonuniform viewBox transparent region lost at x=%d: %#v", x, got)
		}
	}
}

func TestPatternViewBoxOverridesPatternContentUnits(t *testing.T) {
	for _, contentUnits := range []string{"objectBoundingBox", "userSpaceOnUse", "invalid-token"} {
		t.Run(contentUnits, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="`+contentUnits+`" width="4" height="4" viewBox="0 0 2 2">
						<rect width="2" height="2" fill="green"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width:8, Height:4})
			if err != nil { t.Fatal(err) }
			if got := img.RGBAAt(1, 2); got.G < 100 || got.A < 240 {
				t.Fatalf("viewBox should define pattern content coordinates regardless of patternContentUnits=%q: %#v", contentUnits, got)
			}
		})
	}
}

func TestPatternViewBoxSliceHonorsAlignment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect width="3" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:4, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 1} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("slice-aligned viewBox content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("slice alignment should crop content beyond x=2; pixel x=%d: %#v", x, got)
		}
	}
}

func TestPatternInvalidViewBoxDoesNotPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 0 2">
				<rect width="4" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:4, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("invalid pattern viewBox must not paint: %#v", got)
	}
}

func TestNestedPatternPaintServerRendersInsidePatternTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("nested pattern paint missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("nested pattern transparent region lost at x=%d: %#v", x, got)
		}
	}
}

func TestNestedPatternReferenceCycleTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#a)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#a)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatalf("cyclic nested pattern should safely render as transparent: %v", err) }
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("cyclic nested pattern should not produce recursive paint: %#v", got)
	}
}

func TestObjectBoundingBoxPatternIsContextualForDifferentTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="50%">
				<rect width="50%" height="50%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#p)"/>
		<rect x="12" y="0" width="4" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatal(err)
	}

	// The same definition must be sampled in each target's own bounding box.
	for _, point := range []image.Point{{1, 1}, {5, 1}, {12, 1}, {12, 5}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("target-relative tile content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{3, 1}, {1, 3}, {13, 1}, {12, 3}, {13, 5}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("target-relative transparent tile area lost at %v: %#v", point, got)
		}
	}
}

func TestObjectBoundingBoxPatternRespectsTransformedTargetContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="1" y="1" width="4" height="4" fill="url(#p)"/>
		<g transform="translate(11 1) scale(2 1)">
			<rect width="4" height="4" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The untransformed target has a half-bounding-box tile with a quarter-bounding-box red region.
	for _, point := range []image.Point{{1, 2}, {3, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("untransformed target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {4, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("untransformed target pattern gap lost at %v: %#v", point, got)
		}
	}

	// The x-scale doubles both the target-relative tile period and content
	// width in output space; it must not reuse the first target's pixel tile.
	for _, point := range []image.Point{{11, 2}, {15, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("transformed target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{13, 2}, {17, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("transformed target pattern gap lost at %v: %#v", point, got)
		}
	}
}

func TestPatternContentIsClippedToTileBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="3" y="0" width="3" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The child extends beyond the tile, but only its in-tile final column
	// belongs to each repeated tile; overflow must not bleed into its neighbor.
	for _, x := range []int{3, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("tile-edge content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{0, 2, 4, 6} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("content overflow leaked across tile edge at x=%d: %#v", x, got)
		}
	}
}

func TestUserSpacePatternRespectsNestedTargetTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="6" viewBox="0 0 20 6">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 0)">
			<g transform="scale(2 1)">
				<rect width="8" height="4" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	// The nested transforms map the target's user-space tile from 4x4
	// to an 8x4 device-space repeat, with the red half scaled to 4 pixels.
	for _, x := range []int{2, 5, 10, 13} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("transformed pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{6, 9, 14, 17} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("transformed pattern transparent region lost at x=%d: %#v", x, got)
		}
	}
}

func TestObjectBoundingBoxPatternHandlesZeroSizedTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="50%" height="50%">
				<rect width="50%" height="50%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="0" height="4" fill="url(#p)"/>
		<rect x="1" y="0" width="4" height="0" fill="url(#p)"/>
		<rect x="6" y="0" width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("zero-sized pattern targets should be safely ignored: %v", err)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("zero-width target unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(2, 0); got.A != 0 {
		t.Fatalf("zero-height target unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(6, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("valid target after degenerate targets did not paint: %#v", got)
	}
}

func TestMixedUnitPatternBuildsDistinctTilesForDifferentTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="green"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#p)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:12, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 4, 8} {
		if got := img.RGBAAt(x, 2); got.G < 100 || got.A < 200 {
			t.Fatalf("target-specific pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 6, 9, 10, 11} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("target-specific pattern gap should remain transparent at x=%d: %#v", x, got)
		}
	}
}

func TestContextualPatternSelfReferenceTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="recursive" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#recursive)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#recursive)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("recursive contextual pattern reference unexpectedly painted: %#v", got)
	}
}

func TestMixedUnitPatternRespectsTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<g transform="scale(2 1)">
			<rect width="8" height="4" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:4})
	if err != nil { t.Fatal(err) }
	for _, x := range []int{0, 8} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("transformed mixed-unit pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{4, 12} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("transformed mixed-unit pattern gap should remain transparent at x=%d: %#v", x, got)
		}
	}
}

func TestContextualPatternMutualReferenceTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#a)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#a)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("mutually recursive contextual patterns unexpectedly painted: %#v", got)
	}
}

func TestMixedUnitPatternRespectsRotationAndSkew(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14" viewBox="0 0 18 14">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<g transform="matrix(1 0.5 0.25 1 4 2)">
			<rect width="8" height="4" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:14})
	if err != nil {
		t.Fatal(err)
	}
	transform := matrix{a: 1, b: 0.5, c: 0.25, d: 1, e: 4, f: 2}
	inverse, ok := transform.inverse()
	if !ok {
		t.Fatal("test transform unexpectedly singular")
	}
	for y := 0; y < 14; y++ {
		for x := 0; x < 18; x++ {
			localX, localY := inverse.point(float64(x)+0.5, float64(y)+0.5)
			if localX <= 0.5 || localX >= 7.5 || localY <= 0.5 || localY >= 3.5 {
				continue // Avoid raster-edge coverage differences.
			}
			wantPainted := math.Mod(localX, 4) < 2
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("rotated/skewed pattern content missing at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("rotated/skewed pattern gap painted at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
		}
	}
}


func TestUserSpacePatternPercentagesResolveAgainstActiveNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="12" fill="red"/>
			</pattern>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="0 0 12 12">
			<rect x="0" y="0" width="12" height="12" fill="url(#p)"/>
		</svg>
		<rect x="0" y="0" width="16" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:40, Height:12})
	if err != nil { t.Fatal(err) }

	// At the root, x=25% and width=50% resolve to 10 and 20.
	if got := img.RGBAAt(10, 5); got.R < 240 || got.A < 240 {
		t.Fatalf("root viewport pattern origin was not resolved: %#v", got)
	}
	if got := img.RGBAAt(20, 5); got.A != 0 {
		t.Fatalf("root viewport pattern period unexpectedly used nested dimensions: %#v", got)
	}

	// In the nested viewBox, the same definition resolves to x=3 and
	// width=6. The content x percentage resolves to the same origin, so
	// its two-pixel marks appear at device x=23 and 29.
	for _, x := range []int{23, 29} {
		if got := img.RGBAAt(x, 5); got.R < 240 || got.A < 240 {
			t.Fatalf("nested viewport pattern mark missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{26, 32} {
		if got := img.RGBAAt(x, 5); got.A != 0 {
			t.Fatalf("nested viewport pattern period/origin leaked at x=%d: %#v", x, got)
		}
	}
}


func TestPatternContextCacheSeparatesViewportDimensionsAndOrigins(t *testing.T) {
	bounds := floatBounds{minX: 1, minY: 2, maxX: 11, maxY: 12, valid: true}
	target := identity()
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 80}
	keyRoot, ok := newPatternContextKey("shared-pattern", bounds, target, budget, 4, 4)
	if !ok { t.Fatal("root pattern context key was rejected") }

	budget.viewportWidth, budget.viewportHeight = 40, 20
	budget.viewportOriginX, budget.viewportOriginY = 7, -3
	keyNested, ok := newPatternContextKey("shared-pattern", bounds, target, budget, 4, 4)
	if !ok { t.Fatal("nested pattern context key was rejected") }
	if keyRoot == keyNested {
		t.Fatal("pattern context cache key did not include nested viewport dimensions and origin")
	}

	cache := &patternContextCache{}
	rootTile, ok := cache.getOrBuild(keyRoot, image.Rect(0, 0, 4, 4), budget, nil)
	if !ok { t.Fatal("could not allocate root contextual tile") }
	nestedTile, ok := cache.getOrBuild(keyNested, image.Rect(0, 0, 4, 4), budget, nil)
	if !ok { t.Fatal("could not allocate nested contextual tile") }
	if rootTile == nestedTile {
		t.Fatal("different viewport contexts unexpectedly reused the same tile")
	}
	if len(cache.entries) != 2 {
		t.Fatalf("cache contains %d entries, want 2", len(cache.entries))
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("contextual tile reservations after close = %d, want 0", budget.usedPixels)
	}
}



func TestUserSpacePatternPercentagesResolveInsideUseInNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="12" fill="red"/>
			</pattern>
			<g id="shape"><rect x="0" y="0" width="12" height="12" fill="url(#p)"/></g>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="0 0 12 12">
			<use href="#shape"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width:40, Height:12})
	if err != nil { t.Fatal(err) }

	// The referenced group is instantiated in the nested SVG's viewBox.
	// The root viewport would place the first mark outside this expected
	// position; the nested viewport resolves x=3 and tile width=6.
	for _, x := range []int{23, 29} {
		got := img.RGBAAt(x, 5)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("use-instantiated nested Pattern mark missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{26, 32} {
		got := img.RGBAAt(x, 5)
		if got.A != 0 {
			t.Fatalf("use-instantiated nested Pattern period/origin leaked at x=%d: %#v", x, got)
		}
	}
}




// patternContextReleaseCount counts the release callbacks retained by live
// cache entries. The cache no longer maintains a separate releases slice.
func patternContextReleaseCount(cache *patternContextCache) int {
	if cache == nil { return 0 }
	count := 0
	for _, entry := range cache.entries {
		if entry.release != nil { count++ }
	}
	return count
}

func TestPatternContextCacheFailedBuildRollsBackReservation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "rollback"}
	bounds := image.Rect(0, 0, 3, 2)

	if _, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.Set(0, 0, color.White)
		return ErrTemporaryPixelLimit
	}); ok {
		t.Fatal("cache published a tile whose builder failed")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build retained %d reserved pixels, want 0", budget.usedPixels)
	}
	if cache.pixels != 0 || len(cache.entries) != 0 || patternContextReleaseCount(cache) != 0 {
		t.Fatalf("failed build left cache state: pixels=%d entries=%d releases=%d", cache.pixels, len(cache.entries), patternContextReleaseCount(cache))
	}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.Set(1, 1, color.White)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("cache could not retry the same key after a failed build")
	}
	if budget.usedPixels != 6 || cache.pixels != 6 {
		t.Fatalf("successful retry accounting: budget=%d cache=%d, want 6", budget.usedPixels, cache.pixels)
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d reserved pixels, want 0", budget.usedPixels)
	}
}

func TestPatternContextCacheAllocationFailurePreservesConcreteCause(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "allocation-failure"}
	// Exceed the temporary surface cap without allocating backing memory.
	bounds := image.Rect(0, 0, int(maxTemporarySurfacePixels)+1, 1)

	if _, ok := cache.getOrBuild(key, bounds, budget, nil); ok {
		t.Fatal("cache unexpectedly allocated an over-budget Pattern tile")
	}
	if !errors.Is(budget.patternContextFailureErr, ErrTemporaryPixelLimit) {
		t.Fatalf("allocation failure cause = %v, want ErrTemporaryPixelLimit", budget.patternContextFailureErr)
	}
	if budget.patternContextFailureErrGeneration != budget.patternContextFailureGeneration+1 {
		t.Fatalf("allocation failure generation = %d, current=%d; want next generation",
			budget.patternContextFailureErrGeneration, budget.patternContextFailureGeneration)
	}
	budget.notePatternContextFailure()
	if budget.patternContextFailureErrGeneration != budget.patternContextFailureGeneration {
		t.Fatalf("cause generation=%d, failure generation=%d after notification",
			budget.patternContextFailureErrGeneration, budget.patternContextFailureGeneration)
	}
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("allocation failure retained resources: budget=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

func TestPatternContextCacheEnforcesEntryLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 1, 1)
	for i := 0; i < maxPatternContextCacheEntries; i++ {
		key := patternContextKey{definitionID: fmt.Sprintf("%d", i)}
		if _, ok := cache.getOrBuild(key, bounds, budget, nil); !ok {
			t.Fatalf("cache rejected entry %d before reaching its limit", i)
		}
	}
	if len(cache.entries) != maxPatternContextCacheEntries {
		t.Fatalf("cache entries=%d, want %d", len(cache.entries), maxPatternContextCacheEntries)
	}
	overflowKey := patternContextKey{definitionID: "over-limit"}
	if _, ok := cache.getOrBuild(overflowKey, bounds, budget, nil); ok {
		t.Fatal("cache accepted an entry beyond its configured limit")
	}
	if len(cache.entries) != maxPatternContextCacheEntries {
		t.Fatalf("overflow attempt changed entry count to %d", len(cache.entries))
	}
	if budget.usedPixels != maxPatternContextCacheEntries {
		t.Fatalf("overflow attempt changed reservation count to %d", budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestPatternContextCacheEnforcesAggregatePixelLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	large := image.Rect(0, 0, 2048, 1024) // 2 Mi pixels per tile.

	for i := 0; i < 2; i++ {
		key := patternContextKey{definitionID: fmt.Sprintf("large-%d", i)}
		if _, ok := cache.getOrBuild(key, large, budget, nil); !ok {
			t.Fatalf("cache rejected large tile %d within aggregate limit", i)
		}
	}
	if cache.pixels != maxPatternContextCachePixels || budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("aggregate accounting cache=%d budget=%d, want %d",
			cache.pixels, budget.usedPixels, maxPatternContextCachePixels)
	}

	overflowKey := patternContextKey{definitionID: "aggregate-overflow"}
	if _, ok := cache.getOrBuild(overflowKey, image.Rect(0, 0, 1, 1), budget, nil); ok {
		t.Fatal("cache accepted a tile beyond its aggregate pixel limit")
	}
	if len(cache.entries) != 2 || cache.pixels != maxPatternContextCachePixels ||
		budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("aggregate overflow changed cache state: entries=%d cache=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestPatternHrefReferenceDepthLimit(t *testing.T) {
	buildChain := func(length int) (map[string]*svgNode, *svgNode) {
		ids := make(map[string]*svgNode, length)
		for i := 0; i < length; i++ {
			attrs := map[string]string{"id": fmt.Sprintf("pattern-%d", i)}
			if i+1 < length {
				attrs["href"] = fmt.Sprintf("#pattern-%d", i+1)
			} else {
				attrs["patternUnits"] = "userSpaceOnUse"
				attrs["width"] = "4"
				attrs["height"] = "4"
			}
			ids[attrs["id"]] = &svgNode{name: "pattern", attrs: attrs}
		}
		return ids, ids["pattern-0"]
	}

	withinLimitIDs, withinLimitRoot := buildChain(maxSVGReferenceDepth)
	resolved, ok := resolvePatternDefinition(withinLimitRoot, withinLimitIDs, make(map[string]bool))
	if !ok {
		t.Fatalf("reference chain at maximum supported depth %d was rejected", maxSVGReferenceDepth)
	}
	if resolved.attrs["patternUnits"] != "userSpaceOnUse" ||
		resolved.attrs["width"] != "4" || resolved.attrs["height"] != "4" {
		t.Fatalf("terminal pattern attributes were not inherited through maximum-depth chain: %#v", resolved.attrs)
	}

	overLimitIDs, overLimitRoot := buildChain(maxSVGReferenceDepth + 1)
	if _, ok := resolvePatternDefinition(overLimitRoot, overLimitIDs, make(map[string]bool)); ok {
		t.Fatalf("reference chain beyond maximum depth %d was accepted", maxSVGReferenceDepth)
	}
}


func TestPatternViewBoxPreserveAspectRatioAlignmentMatrix(t *testing.T) {
	tests := []struct {
		name string
		par string
		want matrix
	}{
		{"meet-min-min", "xMinYMin meet", matrix{a: 1, d: 1, e: -10, f: -20}},
		{"meet-mid-min", "xMidYMin meet", matrix{a: 1, d: 1, e: 40, f: -20}},
		{"meet-max-min", "xMaxYMin meet", matrix{a: 1, d: 1, e: 90, f: -20}},
		{"meet-min-mid", "xMinYMid meet", matrix{a: 1, d: 1, e: -10, f: -20}},
		{"meet-mid-mid", "xMidYMid meet", matrix{a: 1, d: 1, e: 40, f: -20}},
		{"meet-max-mid", "xMaxYMid meet", matrix{a: 1, d: 1, e: 90, f: -20}},
		{"meet-min-max", "xMinYMax meet", matrix{a: 1, d: 1, e: -10, f: -20}},
		{"meet-mid-max", "xMidYMax meet", matrix{a: 1, d: 1, e: 40, f: -20}},
		{"meet-max-max", "xMaxYMax meet", matrix{a: 1, d: 1, e: 90, f: -20}},
		{"slice-min-min", "xMinYMin slice", matrix{a: 2, d: 2, e: -20, f: -40}},
		{"slice-mid-min", "xMidYMin slice", matrix{a: 2, d: 2, e: -20, f: -40}},
		{"slice-max-min", "xMaxYMin slice", matrix{a: 2, d: 2, e: -20, f: -40}},
		{"slice-min-mid", "xMinYMid slice", matrix{a: 2, d: 2, e: -20, f: -90}},
		{"slice-mid-mid", "xMidYMid slice", matrix{a: 2, d: 2, e: -20, f: -90}},
		{"slice-max-mid", "xMaxYMid slice", matrix{a: 2, d: 2, e: -20, f: -90}},
		{"slice-min-max", "xMinYMax slice", matrix{a: 2, d: 2, e: -20, f: -140}},
		{"slice-mid-max", "xMidYMax slice", matrix{a: 2, d: 2, e: -20, f: -140}},
		{"slice-max-max", "xMaxYMax slice", matrix{a: 2, d: 2, e: -20, f: -140}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternViewBoxTransform("10 20 100 100", tt.par, 200, 100)
			if !ok {
				t.Fatalf("patternViewBoxTransform rejected %q", tt.par)
			}
			if got != tt.want {
				t.Fatalf("transform = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestPatternViewBoxPreserveAspectRatioRejectsMalformedValues(t *testing.T) {
	for i, par := range []string{
		"defer", "xMiddleYMid meet", "xMidYMid stretch", "none meet",
		"xMidYMid meet slice", "xMidYMid unknown",
	} {
		t.Run(fmt.Sprintf("malformed-%d", i), func(t *testing.T) {
			if _, ok := patternViewBoxTransform("0 0 10 10", par, 20, 10); ok {
				t.Fatalf("malformed preserveAspectRatio %q was accepted", par)
			}
		})
	}
}

func TestPatternFillComposesWithClipPathAndGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<clipPath id="left"><rect x="1" y="1" width="4" height="6"/></clipPath>
		</defs>
		<g opacity="0.5" clip-path="url(#left)">
			<rect width="12" height="8" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	inside := img.RGBAAt(2, 3)
	outsideClip := img.RGBAAt(6, 3)
	outsideGeometry := img.RGBAAt(11, 7)
	if inside.R < 240 || inside.A < 120 || inside.A > 136 {
		t.Fatalf("Pattern inside clip should retain group opacity: %#v", inside)
	}
	if outsideClip.A != 0 {
		t.Fatalf("Pattern paint escaped the clip path: %#v", outsideClip)
	}
	if outsideGeometry.A != 0 {
		t.Fatalf("Pattern painted outside the clipped group: %#v", outsideGeometry)
	}
}

func TestPatternFillComposesWithAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<mask id="left" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="8">
				<rect width="6" height="8" fill="white"/>
			</mask>
		</defs>
		<rect width="12" height="8" fill="url(#p)" mask="url(#left)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	inside := img.RGBAAt(2, 3)
	outside := img.RGBAAt(8, 3)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("Pattern fill inside alpha mask should remain opaque red: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("alpha mask should hide Pattern fill outside its region: %#v", outside)
	}
}

func TestPatternFillComposesWithGaussianFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<filter id="blur"><feGaussianBlur stdDeviation="0.5"/></filter>
		</defs>
		<rect x="1" y="1" width="8" height="6" fill="url(#p)" filter="url(#blur)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// A repeated Pattern has the same phase two user units apart. The
	// filter must process the rendered Pattern paint rather than discard it.
	for _, x := range []int{1, 3, 5, 7} {
		got := img.RGBAAt(x, 3)
		if got.R < 100 || got.A < 100 {
			t.Fatalf("filtered Pattern sample at x=%d is not visible red: %#v", x, got)
		}
	}
	if got := img.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("filtered Pattern escaped the element/filter region: %#v", got)
	}
}

func TestPatternFillComposesWithAlphaMaskAndClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<mask id="left" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="8">
				<rect width="6" height="8" fill="white"/>
			</mask>
			<clipPath id="clip"><rect x="2" y="1" width="6" height="6"/></clipPath>
		</defs>
		<rect width="12" height="8" fill="url(#p)"
			mask="url(#left)" clip-path="url(#clip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	visible := img.RGBAAt(3, 3)
	if visible.R < 240 || visible.G > 20 || visible.B > 20 || visible.A < 240 {
		t.Fatalf("Pattern should remain opaque red in the mask/clip intersection: %#v", visible)
	}
	for _, point := range []image.Point{{1, 3}, {7, 3}, {9, 3}, {3, 0}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.A != 0 {
			t.Fatalf("Pattern should be transparent outside mask/clip intersection at %v: %#v", point, got)
		}
	}
}

func TestPatternOpacityIsAppliedAtEachCompositionLevel(t *testing.T) {
	tests := []struct {
		name string
		svg string
		patternID string
		wantAlpha int
	}{
		{
			name: "pattern element opacity",
			svg: `<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5"><rect width="4" height="4" fill="red"/></pattern>`,
			wantAlpha: 128,
		},
		{
			name: "pattern child opacity",
			svg: `<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red" opacity="0.5"/></pattern>`,
			wantAlpha: 128,
		},
		{
			name: "nested pattern opacity",
			svg: `<pattern id="inner" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5"><rect width="4" height="4" fill="red"/></pattern><pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5"><rect width="4" height="4" fill="url(#inner)"/></pattern>`,
			patternID: "outer",
			wantAlpha: 64,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patternID := "p"
			if tt.patternID != "" { patternID = tt.patternID }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4"><defs>`+tt.svg+`</defs><rect width="4" height="4" fill="url(#`+patternID+`)"/></svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil { t.Fatal(err) }
			got := img.RGBAAt(2, 2)
			if got.R < 240 || got.G > 20 || got.B > 20 {
				t.Fatalf("expected red Pattern sample, got %#v", got)
			}
			if int(got.A) < tt.wantAlpha-8 || int(got.A) > tt.wantAlpha+8 {
				t.Fatalf("Pattern opacity alpha=%d, want approximately %d: %#v", got.A, tt.wantAlpha, got)
			}
		})
	}
}


func TestPatternOpacityComposesWithAncestorGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5"><rect width="4" height="4" fill="red"/></pattern></defs>
		<g opacity="0.5"><rect width="4" height="4" fill="url(#p)"/></g>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(2, 2)
	if got.R < 240 || got.G > 20 || got.B > 20 {
		t.Fatalf("expected red Pattern sample, got %#v", got)
	}
	if got.A < 56 || got.A > 72 {
		t.Fatalf("Pattern opacity and ancestor Group opacity should compose to alpha 64, got %#v", got)
	}
}

func TestPatternHrefInheritsAndOverridesOpacity(t *testing.T) {
	tests := []struct {
		name string
		derivedOpacity string
		wantAlpha int
	}{
		{name: "inherits base opacity", wantAlpha: 128},
		{name: "derived opacity overrides base", derivedOpacity: "0.25", wantAlpha: 64},
		{name: "derived opacity can restore full opacity", derivedOpacity: "1", wantAlpha: 255},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opacity := ""
			if tt.derivedOpacity != "" { opacity = ` opacity="` + tt.derivedOpacity + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5"><rect width="4" height="4" fill="red"/></pattern>
					<pattern id="derived" href="#base"`+opacity+`/>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil { t.Fatal(err) }
			got := img.RGBAAt(2, 2)
			if got.R < 240 || got.G > 20 || got.B > 20 {
				t.Fatalf("expected red inherited Pattern content, got %#v", got)
			}
			if int(got.A) < tt.wantAlpha-8 || int(got.A) > tt.wantAlpha+8 {
				t.Fatalf("derived Pattern alpha=%d, want approximately %d: %#v", got.A, tt.wantAlpha, got)
			}
		})
	}
}

func TestPatternHrefInheritsAndOverridesViewBox(t *testing.T) {
	tests := []struct {
		name string
		derivedViewBox string
		wantRedX1 bool
	}{
		{name: "inherits base viewBox", wantRedX1: true},
		{name: "derived viewBox overrides base", derivedViewBox: "0 0 4 4", wantRedX1: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viewBox := ""
			if tt.derivedViewBox != "" { viewBox = ` viewBox="` + tt.derivedViewBox + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
						<rect width="1" height="2" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"`+viewBox+`/>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil { t.Fatal(err) }
			first := img.RGBAAt(0, 2)
			if first.R < 240 || first.A < 240 { t.Fatalf("inherited Pattern viewBox content missing: %#v", first) }
			second := img.RGBAAt(1, 2)
			if tt.wantRedX1 && (second.R < 240 || second.A < 240) {
				t.Fatalf("base viewBox should scale content across x=1: %#v", second)
			}
			if !tt.wantRedX1 && second.A != 0 {
				t.Fatalf("derived viewBox should override base mapping at x=1: %#v", second)
			}
		})
	}
}

func TestPatternHrefInheritsAndOverridesPreserveAspectRatio(t *testing.T) {
	tests := []struct {
		name string
		derivedPreserveAspectRatio string
		wantTopRowPainted bool
	}{
		{name: "inherits base meet alignment", wantTopRowPainted: false},
		{name: "derived none overrides base meet", derivedPreserveAspectRatio: "none", wantTopRowPainted: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			preserve := ""
			if tt.derivedPreserveAspectRatio != "" { preserve = ` preserveAspectRatio="` + tt.derivedPreserveAspectRatio + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="0 0 4 2" preserveAspectRatio="xMidYMid meet">
						<rect width="4" height="2" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"`+preserve+`/>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil { t.Fatal(err) }
			top := img.RGBAAt(2, 0)
			middle := img.RGBAAt(2, 2)
			if tt.wantTopRowPainted && (top.R < 240 || top.A < 240) {
				t.Fatalf("derived preserveAspectRatio=none should stretch content to top row: %#v", top)
			}
			if !tt.wantTopRowPainted && top.A != 0 {
				t.Fatalf("inherited meet should retain vertical letterboxing at top row: %#v", top)
			}
			if middle.R < 240 || middle.A < 240 {
				t.Fatalf("Pattern content missing from tile middle: %#v", middle)
			}
		})
	}
}

func TestPatternContentOverflowRemainsClippedAfterNestedGroupTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<g transform="translate(1 0)">
					<g transform="scale(2 1)">
						<rect x="0.5" y="0" width="2" height="4" fill="red"/>
					</g>
				</g>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The nested transforms place the child over tile-local x=[2,6).
	// Only columns 2 and 3 belong to each 4-pixel tile; columns 4 and 5
	// must remain transparent rather than receiving overflow from its neighbor.
	for _, x := range []int{2, 3, 6, 7, 10, 11} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("transformed tile content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5, 8, 9} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("transformed content overflow leaked across tile edge at x=%d: %#v", x, got)
		}
	}
}

func TestPatternContentNegativeOverflowIsClippedAfterNestedTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<g transform="translate(-2 0)">
					<g transform="rotate(0)">
						<rect x="1" y="0" width="4" height="4" fill="red"/>
					</g>
				</g>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The transformed child spans tile-local x=[-1,3). Its negative
	// portion is clipped; the visible three columns repeat at each tile.
	for _, x := range []int{0, 1, 2, 4, 5, 6, 8, 9, 10} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("in-tile content missing after negative overflow at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{3, 7, 11} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("negative-side overflow leaked into next tile at x=%d: %#v", x, got)
		}
	}
}

func TestPatternMultipleChildrenOverflowPreservesTileIsolationAndGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<g transform="translate(1 0)" opacity="0.5">
					<rect x="-1" y="0" width="2" height="4" fill="red"/>
					<rect x="2" y="0" width="4" height="4" fill="blue"/>
				</g>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// Each transformed group paints red in tile columns 0-1 and blue in
	// column 3. The blue child overflows right, but the overflow must not
	// bleed into columns 0-2 of the next tile. Group opacity is applied once.
	for _, x := range []int{0, 1, 4, 5, 8, 9} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.B > 10 || got.A < 120 || got.A > 136 {
			t.Fatalf("red tile region or group opacity incorrect at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{3, 7, 11} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 10 || got.A < 120 || got.A > 136 {
			t.Fatalf("blue tile edge or group opacity incorrect at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 6, 10} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("multiple-child overflow polluted transparent tile column x=%d: %#v", x, got)
		}
	}
}

func TestPatternRotatedContentOverflowIsClippedBeforeTileSampling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<g transform="translate(2 0) rotate(90)">
					<rect width="2" height="6" fill="red"/>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The 90-degree rotation maps the child to tile-local x=[-4,2),
	// y=[0,2). Only columns 0-1 of each tile and the first two rows
	// should be painted; the negative-x overflow must not wrap around.
	for _, y := range []int{0, 1} {
		for _, x := range []int{0, 1, 4, 5} {
			if got := img.RGBAAt(x, y); got.R < 240 || got.A < 240 {
				t.Fatalf("rotated in-tile content missing at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{0, 1} {
		for _, x := range []int{2, 3, 6, 7} {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("rotated overflow wrapped into transparent tile columns at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{2, 3} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("rotated content escaped tile-local vertical bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func TestPatternSkewedContentOverflowIsClippedBeforeTileSampling(t *testing.T) {
	tests := []struct {
		name      string
		transform string
		rect      string
		inside    [][2]int
		outside   [][2]int
	}{
		{
			name: "skewX",
			transform: "skewX(45)",
			rect: `<rect width="2" height="6" fill="red"/>`,
			inside: [][2]int{{1, 0}, {2, 1}, {3, 2}},
			outside: [][2]int{{0, 3}, {0, 2}, {3, 0}},
		},
		{
			name: "skewY",
			transform: "skewY(45)",
			rect: `<rect width="6" height="2" fill="red"/>`,
			inside: [][2]int{{0, 1}, {1, 2}, {2, 3}},
			outside: [][2]int{{3, 0}, {2, 1}, {0, 3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
						<g transform="` + tt.transform + `">` + tt.rect + `</g>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}

			// The skew pushes content beyond a tile edge. Sample pixel centers
			// strictly inside the transformed rectangles (not on their
			// antialiased diagonal boundaries); those samples must repeat,
			// while points outside the clipped tile remain transparent.
			for _, point := range tt.inside {
				for _, offset := range []int{0, 4} {
					x, y := point[0]+offset, point[1]
					if got := img.RGBAAt(x, y); got.R < 240 || got.A < 240 {
						t.Fatalf("skewed in-tile content missing at (%d,%d): %#v", x, y, got)
					}
				}
			}
			for _, point := range tt.outside {
				for _, offset := range []int{0, 4} {
					x, y := point[0]+offset, point[1]
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("skewed content leaked into transparent tile area at (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}

func TestPatternSkewedContentRespectsNestedSVGViewportClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20" viewBox="0 0 32 20">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10" y="20" width="4" height="4">
				<g transform="skewX(45)">
					<!-- skewX(45) adds y to x; this places the painted mark at
					     the non-zero user-space tile origin (10,20). -->
					<rect x="-10" y="20" width="2" height="6" fill="red"/>
				</g>
			</pattern>
		</defs>
		<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
			<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatal(err)
	}

	// The nested SVG viewport occupies device pixels [8,24) x [2,14).
	// Skewed Pattern content is periodic inside it, but neither the
	// transformed child nor its neighboring tile may paint outside it.
	for y := 2; y < 14; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("nested Pattern escaped viewport to left at (%d,%d): %#v", x, y, got)
			}
		}
		for x := 24; x < 32; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("nested Pattern escaped viewport to right at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 32; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("nested Pattern escaped viewport to top at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 14; y < 20; y++ {
		for x := 0; x < 32; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("nested Pattern escaped viewport to bottom at (%d,%d): %#v", x, y, got)
			}
		}
	}
	// Check that a representative interior sample is painted, so an
	// entirely missing nested viewport render cannot satisfy the clip checks.
	if got := img.RGBAAt(9, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("nested skewed Pattern did not paint its viewport at (9,2): %#v", got)
	}
}


func TestUserSpacePatternPercentagesUseNestedViewBoxBeforeParentTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="20" viewBox="0 0 56 20">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="12" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1) scale(1.5 1)">
			<svg x="20" y="0" width="12" height="12" viewBox="0 0 12 12" overflow="hidden">
				<rect x="0" y="0" width="12" height="12" fill="url(#p)"/>
			</svg>
		</g>
		<rect x="0" y="0" width="16" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 56, Height: 20})
	if err != nil {
		t.Fatal(err)
	}

	// The nested viewBox remains 12x12 for percentage resolution even though
	// its parent later scales the nested viewport to 18x12 device pixels.
	// Its local marks at x=23 and x=29 are therefore transformed to x=36.5
	// and x=45.5, rather than being recomputed from the transformed width.
	for _, x := range []int{37, 46} {
		got := img.RGBAAt(x, 6)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("nested transformed viewport Pattern mark missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{41, 44} {
		if got := img.RGBAAt(x, 6); got.A != 0 {
			t.Fatalf("nested viewport tile gap unexpectedly painted at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{31, 50} {
		if got := img.RGBAAt(x, 6); got.A != 0 {
			t.Fatalf("Pattern escaped transformed nested viewport at x=%d: %#v", x, got)
		}
	}

	// Sampling the same root-defined Pattern after leaving the transformed
	// nested SVG must restore the root viewport's 56x20 percentage basis.
	// Its x=25% content begins at x=14, so sample the painted interval.
	if got := img.RGBAAt(15, 5); got.R < 240 || got.A < 240 {
		t.Fatalf("root viewport Pattern context was not restored: %#v", got)
	}
	if got := img.RGBAAt(20, 5); got.A != 0 {
		t.Fatalf("nested transformed viewport context leaked into root sampling: %#v", got)
	}
}

func TestObjectBoundingBoxPatternTransformMovesTileInTargetCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="1" patternTransform="translate(0.25 0)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	// The target's local bounding box is eight pixels wide. The normalized
	// translation moves the first half-width tile from x=2 to x=4; its
	// quarter-width content then occupies two pixels in each four-pixel period.
	for _, x := range []int{4, 5, 8, 9} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("transformed objectBoundingBox Pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("objectBoundingBox Pattern transform lost expected transparent gap at x=%d: %#v", x, got)
		}
	}
}

func TestObjectBoundingBoxPatternTransformMovesTileOnBothAxes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="1" patternTransform="translate(0.25 0.25)">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Both normalized offsets are applied in the target's bounding-box space:
	// the first painted column begins two pixels to the right and one pixel
	// below the target origin. The pattern still repeats horizontally.
	for _, point := range []image.Point{{4, 2}, {5, 2}, {8, 3}, {9, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.B < 240 || got.A < 240 {
			t.Fatalf("translated objectBoundingBox Pattern content missing at (%d,%d): %#v", point.X, point.Y, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {3, 2}, {6, 3}, {7, 4}, {4, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("objectBoundingBox Pattern transform lost expected transparent region at (%d,%d): %#v", point.X, point.Y, got)
		}
	}
}

func TestUserSpacePatternTransformRotatesTileLattice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="rotate(90)">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Rotating the pattern coordinate system by 90 degrees turns the
	// half-width vertical mark into a half-height horizontal band.
	for _, point := range []image.Point{{1, 0}, {5, 0}, {2, 1}, {6, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("rotated Pattern content missing at (%d,%d): %#v", point.X, point.Y, got)
		}
	}
	for _, point := range []image.Point{{1, 2}, {5, 2}, {2, 3}, {6, 3}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("rotated Pattern transparent band lost at (%d,%d): %#v", point.X, point.Y, got)
		}
	}
}

func TestObjectBoundingBoxPatternTransformScalesTilePeriod(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="1" patternTransform="scale(2 1)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	// Scaling the normalized pattern coordinate system doubles both the
	// tile period and its content width in target-local coordinates.
	for _, x := range []int{2, 3, 4, 5} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("scaled objectBoundingBox Pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{6, 7, 8, 9} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("scaled objectBoundingBox Pattern transparent half lost at x=%d: %#v", x, got)
		}
	}
}

func TestUserSpacePatternTransformAppliesNonUniformScaleToTileLattice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="6" viewBox="0 0 16 6">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="scale(2 0.5)">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="6" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	// The transform doubles the horizontal period and halves the vertical
	// period. The painted half of each tile must follow both scale factors.
	for y := 0; y < 6; y++ {
		for x := 0; x < 16; x++ {
			localX := (float64(x) + 0.5) / 2
			localY := (float64(y) + 0.5) / 0.5
			wantPainted := math.Mod(localX, 4) < 2 && math.Mod(localY, 4) < 2
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("non-uniformly scaled Pattern content missing at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("non-uniformly scaled Pattern gap painted at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
		}
	}
}

func TestUserSpacePatternTransformCombinesRotationAndNonUniformScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				patternTransform="matrix(0 0.5 -2 0 8 0)">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="12" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// This matrix combines a quarter-turn with non-uniform scaling:
	// x'=-2y+8, y'=0.5x. Classify each pixel in the inverse-mapped
	// pattern coordinate system rather than assuming axis-aligned tiles.
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			localX := (float64(y) + 0.5) * 2
			localY := (8 - (float64(x) + 0.5)) / 2
			u := math.Mod(localX, 4)
			v := math.Mod(localY, 4)
			if u < 0 { u += 4 }
			if v < 0 { v += 4 }
			wantPainted := u < 2 && v < 2
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("rotated/non-uniformly scaled Pattern content missing at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("rotated/non-uniformly scaled Pattern gap painted at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
		}
	}
}

func TestUserSpacePatternTransformShearsTileLattice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				patternTransform="matrix(1 0.5 0 1 0 0)">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="12" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The shear maps (x,y) to (x, y+0.5x), so inverse mapping
	// subtracts half the device-space x coordinate from y.
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			localX := float64(x) + 0.5
			localY := float64(y) + 0.5 - 0.5*localX
			u := math.Mod(localX, 4)
			v := math.Mod(localY, 4)
			if u < 0 {
				u += 4
			}
			if v < 0 {
				v += 4
			}
			wantPainted := u < 2 && v < 2
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("sheared Pattern content missing at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("sheared Pattern gap painted at (%d,%d), local=(%.2f,%.2f): %#v", x, y, localX, localY, got)
			}
		}
	}
}

func TestUserSpacePatternNegativeCoordinatesWrapAcrossTileBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="4">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="-2" y="-2" width="12" height="10" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	// The visible target begins before the Pattern origin. Negative
	// remainders must wrap into the final row/column of the tile.
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			localX := float64(x) + 0.5 - 1
			localY := float64(y) + 0.5 - 1
			u := math.Mod(localX, 4)
			v := math.Mod(localY, 4)
			if u < 0 {
				u += 4
			}
			if v < 0 {
				v += 4
			}
			wantPainted := u < 2 && v < 2
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("negative-coordinate Pattern content missing at (%d,%d), tile=(%.2f,%.2f): %#v", x, y, u, v, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("negative-coordinate Pattern gap painted at (%d,%d), tile=(%.2f,%.2f): %#v", x, y, u, v, got)
			}
		}
	}
}

func TestUserSpacePatternExactTileBoundariesAreHalfOpen(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0.5" y="0.5" width="4" height="4">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Pixel centers at 0.5, 2.5, and 4.5 land exactly on the
	// Pattern origin, content end, and next tile origin respectively.
	// The content interval is half-open: [0,2) in each tile axis.
	cases := []struct {
		point image.Point
		paint bool
	}{
		{image.Pt(0, 0), true},
		{image.Pt(1, 1), true},
		{image.Pt(2, 0), false},
		{image.Pt(0, 2), false},
		{image.Pt(4, 0), true},
		{image.Pt(0, 4), true},
		{image.Pt(6, 0), false},
		{image.Pt(4, 2), false},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.point.X, tc.point.Y)
		if tc.paint {
			if got.R < 240 || got.A < 240 {
				t.Fatalf("Pattern boundary should be painted at (%d,%d): %#v", tc.point.X, tc.point.Y, got)
			}
		} else if got.A != 0 {
			t.Fatalf("Pattern boundary should be transparent at (%d,%d): %#v", tc.point.X, tc.point.Y, got)
		}
	}
}

func TestObjectBoundingBoxPatternMapsNonSquareTargetOnBothAxes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="0.5">
				<rect width="0.25" height="0.25" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The target is twice as wide as it is tall. A half-bounds tile
	// therefore spans 4x2 device pixels; its quarter-bounds content
	// spans 2x1 pixels. Check every pixel against normalized target space.
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			wantPainted := false
			if x >= 2 && x < 10 && y >= 1 && y < 5 {
				u := math.Mod((float64(x)+0.5-2)/8, 0.5)
				v := math.Mod((float64(y)+0.5-1)/4, 0.5)
				wantPainted = u < 0.25 && v < 0.25
			}
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("non-square objectBoundingBox Pattern content missing at (%d,%d): %#v", x, y, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("non-square objectBoundingBox Pattern painted outside normalized tile content at (%d,%d): %#v", x, y, got)
			}
		}
	}
}


func TestObjectBoundingBoxPatternMapsTallTargetAndClipsContentToTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="16" viewBox="0 0 12 16">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.25" height="0.5">
				<rect width="0.5" height="0.25" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="2" width="8" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 16})
	if err != nil {
		t.Fatal(err)
	}

	// The 8x12 target maps each tile to 2x6 pixels. Its content is
	// 4x3 pixels in target space, so the tile clips the 2-pixel-wide
	// overflow and leaves a 3-pixel vertical gap in every period.
	for y := 0; y < 16; y++ {
		for x := 0; x < 12; x++ {
			wantPainted := x >= 2 && x < 10 && y >= 2 && y < 14 &&
				math.Mod(float64(y)+0.5-2, 6) < 3
			got := img.RGBAAt(x, y)
			if wantPainted && (got.R < 240 || got.A < 240) {
				t.Fatalf("tall objectBoundingBox Pattern content missing at (%d,%d): %#v", x, y, got)
			}
			if !wantPainted && got.A != 0 {
				t.Fatalf("tall objectBoundingBox Pattern painted outside clipped tile content at (%d,%d): %#v", x, y, got)
			}
		}
	}
}


func TestPatternNonPositiveTileDimensionsDoNotPaint(t *testing.T) {
	cases := []struct {
		name  string
		width string
		height string
	}{
		{name: "zero width", width: "0", height: "4"},
		{name: "zero height", width: "4", height: "0"},
		{name: "negative width", width: "-1", height: "4"},
		{name: "negative height", width: "4", height: "-1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6" viewBox="0 0 6 6">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" width="` + tc.width + `" height="` + tc.height + `">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="6" height="6" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 6, Height: 6})
			if err != nil {
				t.Fatalf("render invalid Pattern dimensions: %v", err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 6; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("non-positive Pattern tile dimensions must not paint; pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}


func TestPatternHrefInheritsAndOverridesPatternTransform(t *testing.T) {
	tests := []struct {
		name string
		derivedTransform string
		wantFirstPixelPainted bool
		wantShiftedPixelPainted bool
	}{
		{name: "inherits base transform", wantFirstPixelPainted: false, wantShiftedPixelPainted: true},
		{name: "derived transform overrides base", derivedTransform: "translate(0 0)", wantFirstPixelPainted: true, wantShiftedPixelPainted: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transform := ""
			if tt.derivedTransform != "" {
				transform = ` patternTransform="` + tt.derivedTransform + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="translate(2 0)">
						<rect width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"` + transform + `/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			first := img.RGBAAt(0, 2)
			shifted := img.RGBAAt(2, 2)
			if tt.wantFirstPixelPainted {
				if first.R < 240 || first.A < 240 {
					t.Fatalf("derived Pattern transform should replace inherited translation: %#v", first)
				}
			} else if first.A != 0 {
				t.Fatalf("base Pattern transform should shift inherited content away from origin: %#v", first)
			}
			if tt.wantShiftedPixelPainted && (shifted.R < 240 || shifted.A < 240) {
				t.Fatalf("inherited Pattern transform should paint at x=2: %#v", shifted)
			}
			if !tt.wantShiftedPixelPainted && shifted.A != 0 {
				t.Fatalf("overridden Pattern transform should leave x=2 transparent: %#v", shifted)
			}
		})
	}
}


func TestPatternHrefOverridesIndividualTileGeometryAttributes(t *testing.T) {
	tests := []struct {
		name string
		attribute string
		value string
		inheritedOrigin image.Point
		derivedOrigin image.Point
	}{
		{name: "x", attribute: "x", value: "3", inheritedOrigin: image.Pt(1, 1), derivedOrigin: image.Pt(3, 1)},
		{name: "y", attribute: "y", value: "3", inheritedOrigin: image.Pt(1, 1), derivedOrigin: image.Pt(1, 3)},
		{name: "width", attribute: "width", value: "2", inheritedOrigin: image.Pt(1, 1), derivedOrigin: image.Pt(3, 1)},
		{name: "height", attribute: "height", value: "2", inheritedOrigin: image.Pt(1, 1), derivedOrigin: image.Pt(1, 3)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="4">
						<rect width="1" height="1" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base" ` + tt.attribute + `="` + tt.value + `"/>
				</defs>
				<rect width="10" height="10" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatal(err)
			}
			inherited := img.RGBAAt(tt.inheritedOrigin.X, tt.inheritedOrigin.Y)
			derived := img.RGBAAt(tt.derivedOrigin.X, tt.derivedOrigin.Y)
			if tt.attribute == "x" || tt.attribute == "y" {
				if inherited.A != 0 {
					t.Fatalf("derived %s should replace inherited tile origin; old origin pixel = %#v", tt.attribute, inherited)
				}
			} else if inherited.R < 240 || inherited.A < 240 {
				t.Fatalf("inherited tile origin should remain painted after %s override: %#v", tt.attribute, inherited)
			}
			if derived.R < 240 || derived.A < 240 {
				t.Fatalf("derived %s should control tile repetition at (%d,%d): %#v", tt.attribute, tt.derivedOrigin.X, tt.derivedOrigin.Y, derived)
			}
		})
	}
}


func TestPatternElementFillInheritsIntoTileContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" fill="#00ff00">
				<rect x="0" y="0" width="2" height="4"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	painted := img.RGBAAt(0, 2)
	if painted.G < 240 || painted.A < 240 {
		t.Fatalf("Pattern element fill was not inherited by its child: %#v", painted)
	}
	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("transparent portion of Pattern tile was unexpectedly painted: %#v", gap)
	}
}


func TestPatternInheritsPaintFromDefinitionAncestorsNotPaintTarget(t *testing.T) {
	tests := []struct {
		name, ancestorStyle, childStyle, want string
	}{
		{
			name: "inherited fill",
			ancestorStyle: `fill="#00cc00" opacity="0.2"`,
			childStyle: "",
			want: "fill",
		},
		{
			name: "inherited currentColor",
			ancestorStyle: `color="#00cc00"`,
			childStyle: `fill="currentColor"`,
			want: "currentColor",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<g ` + tt.ancestorStyle + `>
					<defs>
						<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
							<rect x="0" y="0" width="2" height="4" ` + tt.childStyle + `/>
						</pattern>
					</defs>
				</g>
				<rect width="8" height="4" fill="url(#p)" color="#cc0000"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			painted := img.RGBAAt(0, 2)
			if painted.G < 180 || painted.R > 80 || painted.A < 240 {
				t.Fatalf("%s was not inherited from the Pattern definition ancestor (or target style leaked in): %#v", tt.want, painted)
			}
			if gap := img.RGBAAt(3, 2); gap.A != 0 {
				t.Fatalf("transparent tile gap was unexpectedly painted: %#v", gap)
			}
		})
	}
}


func TestPatternDefinitionUnderDisplayNoneAncestorRemainsReferenceable(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<g display="none">
			<defs>
				<pattern id="hidden" patternUnits="userSpaceOnUse" width="2" height="2">
					<rect width="2" height="2" fill="green"/>
				</pattern>
			</defs>
		</g>
		<rect width="4" height="4" fill="url(#hidden)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, point := range []image.Point{{X: 0, Y: 0}, {X: 3, Y: 3}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("Pattern definition under display:none ancestor must remain referenceable at %v; got %#v", point, got)
		}
	}
}


func TestPatternCSSInlineTransformNoneOverridesPatternTransform(t *testing.T) {
	img := renderPatternFixture(t, `patternTransform="translate(2 0)" style="transform: none"`)
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("CSS transform:none should override patternTransform and restore tile origin at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Fatalf("presentation-attribute translation should be overridden by CSS transform:none at x=%d: %#v", x, got)
		}
	}
}



func TestPatternCSSInlineTransformOverridesPresentationAttribute(t *testing.T) {
	img := renderPatternFixture(t, `patternTransform="translate(6 0)" style="transform: translate(2px, 0px)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("CSS transform should override the presentation attribute at the original tile origin: %#v", got)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("inline CSS transform translation was not applied: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("presentation-attribute transform should not win over inline CSS transform: %#v", got)
	}
}


func TestPatternHrefTakesPrecedenceOverXLinkHrefFourByFour(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="modern" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
			<pattern id="legacy" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
			<pattern id="derived" href="#modern" xlink:href="#legacy"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := img.RGBAAt(2, 2)
	if got.R < 240 || got.B > 20 || got.A < 240 {
		t.Fatalf("unqualified href must take precedence over xlink:href; got %#v", got)
	}
}

func TestInvalidPatternHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="legacy" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
			<pattern id="derived" href="https://example.invalid/pattern.svg#external" xlink:href="#legacy"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("invalid modern href must not fall back to xlink:href; got %#v", got)
	}
}


func TestPatternMultiLevelHrefInheritsAttributesAndContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="4" viewBox="0 0 24 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" width="8"/>
			<pattern id="derived" href="#middle" width="12"/>
		</defs>
		<rect width="24" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, x := range []int{0, 1, 12, 13} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("multi-level Pattern href should inherit base content and derived width at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 7, 8, 11, 14, 23} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Fatalf("multi-level Pattern href produced unexpected paint at x=%d; got %#v", x, got)
		}
	}
}


func TestPatternDescriptiveChildrenDoNotBlockTemplateContentInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base" width="8">
				<title>Derived pattern metadata</title>
				<desc>Descriptive content only</desc>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, point := range [][2]int{{1, 2}, {5, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("title/desc children must not block inherited drawable content at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}

func TestPatternTemplateDoesNotInheritReferencedPresentationStyle(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red">
				<rect width="4" height="4"/>
			</pattern>
			<pattern id="derived" href="#base" fill="blue"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 20 || got.A < 240 {
		t.Fatalf("derived Pattern's presentation style should apply to inherited content; referenced Pattern style must not be copied: %#v", got)
	}
}


func TestPatternMetadataChildDoesNotBlockTemplateContentInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="derived" href="#base" width="8">
				<metadata>Descriptive metadata only</metadata>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, point := range [][2]int{{1, 2}, {5, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("metadata-only child must not block inherited drawable content at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}


func TestPatternPaintServerCycleTerminatesWithoutBlockingIndependentPatterns(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#a)"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#b)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("cyclic Pattern paint servers should terminate without failing the document: %v", err)
	}
	for _, x := range []int{1, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("cyclic Pattern paint unexpectedly produced pixels at x=%d: %#v", x, got)
		}
	}
	if got := img.RGBAAt(9, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("cyclic Pattern dependency prevented independent Pattern rendering: %#v", got)
	}
}

func TestPatternXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="red"/></pattern>
			<pattern id="derived" legacy:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(0, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("alternate-prefix XLink pattern inheritance missing: %#v", got)
	}
	if got := img.RGBAAt(3, 2); got.A != 0 {
		t.Fatalf("inherited pattern tile gap lost: %#v", got)
	}
}

func TestPatternForeignHrefCannotOverrideSVGHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="svg-base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="blue"/></pattern>
			<pattern id="foreign-base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
			<pattern id="derived" href="#svg-base" foreign:href="#foreign-base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(0, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("SVG href target was not inherited: %#v", got)
	}
	if got := img.RGBAAt(3, 2); got.A != 0 {
		t.Fatalf("foreign href target incorrectly replaced SVG template: %#v", got)
	}
}

func TestPatternForeignHrefAloneDoesNotResolveTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
			<pattern id="derived" foreign:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("foreign href unexpectedly supplied pattern template: %#v", got)
	}
}

func TestSharedPatternKeepsTileRenderingIsolatedAcrossTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#shared)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{0, 2}, {8, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("shared Pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range [][2]int{{3, 2}, {11, 2}, {6, 2}, {14, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("shared Pattern tile leaked outside its target at %v: %#v", point, got)
		}
	}
}


// A negative, fractional pattern origin must preserve the tile phase at the
// viewport edge. The first tile begins half a user unit before x=0; its
// two-unit painted half therefore covers pixel centers x=.5 and 1.5, while
// the following two-unit tile gap remains transparent.
func TestUserSpacePatternNegativeFractionalOriginPreservesTilePhase(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4" viewBox="0 0 10 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="-0.5" y="-0.5" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="10" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, x := range []int{0, 1, 4, 5, 8, 9} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("painted tile sample x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("tile-gap sample x=%d = %#v, want transparent", x, got)
		}
	}
}

// The pattern's rightmost partial tile is clipped by the painted viewport;
// content must not wrap or leak beyond the SVG viewport boundary.
func TestUserSpacePatternRightViewportBoundaryClipsPartialTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4" viewBox="0 0 9 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="3" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect width="9" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, x := range []int{0, 1, 2, 4, 5, 6, 8} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("painted tile sample x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{3, 7} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("tile-gap sample x=%d = %#v, want transparent", x, got)
		}
	}
}


// Fractional tile periods must accumulate from the pattern origin rather than
// being rounded to integer pixels independently for each repeated tile.
func TestUserSpacePatternFractionalTilePeriodDoesNotAccumulateRoundingDrift(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4" viewBox="0 0 10 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="2.5" height="4">
				<rect width="1.5" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="10" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Pixel centers are chosen away from fractional tile edges. The expected
	// red/gap sequence verifies that each tile starts at n*2.5 user units.
	for _, x := range []int{0, 2, 5, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("fractional-period painted sample x=%d = %#v, want opaque red", x, got)
		}
	}
	// Pixel x samples cover [x,x+1), so x=3 and x=8 are inside the
	// painted spans [2.5,4) and [7.5,9), respectively. Only x=4 and x=9
	// have centers safely inside the corresponding gaps.
	for _, x := range []int{4, 9} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("fractional-period gap sample x=%d = %#v, want transparent", x, got)
		}
	}
}


// patternTransform scales the complete tile lattice: both the period and the
// painted span scale together. Sampling tile interiors and gaps verifies that
// fractional source periods are not rounded before the transform is applied.
func TestUserSpacePatternTransformScalesFractionalTilePeriod(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="4" viewBox="0 0 15 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2.5" height="4" patternTransform="scale(2 1)">
				<rect width="1.5" height="4" fill="green"/>
			</pattern>
		</defs>
		<rect width="15" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 15, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, x := range []int{0, 1, 2, 5, 6, 7, 10, 11, 12} {
		got := img.RGBAAt(x, 2)
		// SVG's named color green is CSS green (#008000), not lime (#00ff00).
		if got.G < 120 || got.G > 140 || got.R > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("scaled fractional-period painted sample x=%d = %#v, want opaque green", x, got)
		}
	}
	for _, x := range []int{3, 4, 8, 9, 13, 14} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("scaled fractional-period gap sample x=%d = %#v, want transparent", x, got)
		}
	}
}


// A quarter-turn Pattern transform rotates the repeated tile lattice, not
// merely the painted child. The viewport intersects tiles whose transformed
// origins lie outside its left edge, so the expected horizontal bands also
// exercise clipping of transformed, partially intersecting tiles.
func TestUserSpacePatternQuarterTurnClipsTransformedTileLattice(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" patternTransform="rotate(90)">
				<rect width="2" height="4" fill="purple"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{1, 0}, {6, 0}, {1, 1}, {6, 1}, {1, 4}, {6, 4}, {1, 5}, {6, 5}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 100 || got.B < 100 || got.A < 240 {
			t.Errorf("rotated-lattice painted sample at %v = %#v, want opaque purple", point, got)
		}
	}
	for _, point := range [][2]int{{1, 2}, {6, 2}, {1, 3}, {6, 3}, {1, 6}, {6, 6}, {1, 7}, {6, 7}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("rotated-lattice gap sample at %v = %#v, want transparent", point, got)
		}
	}
}


// A shear transforms the complete Pattern lattice into a parallelogram grid.
// With skewX(45), inverse-mapped tile coordinates have u=x-y; checking
// painted and gap samples on several rows catches implementations that shear
// tile content but leave repeat origins axis-aligned (or vice versa).
func TestUserSpacePatternSkewTransformsTileLatticeAndGaps(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" patternTransform="skewX(45)">
				<rect width="2" height="4" fill="purple"/>
			</pattern>
		</defs>
		<rect width="12" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 8; y++ {
		for _, x := range []int{y, y + 1} {
			if x >= 12 {
				continue
			}
			got := img.RGBAAt(x, y)
			if got.R < 100 || got.B < 100 || got.A < 240 {
				t.Errorf("sheared-lattice painted sample (%d,%d) = %#v, want opaque purple", x, y, got)
			}
		}
		for _, x := range []int{y + 2, y + 3} {
			if x >= 12 {
				continue
			}
			got := img.RGBAAt(x, y)
			if got.A != 0 {
				t.Errorf("sheared-lattice gap sample (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


// Fractional periods remain fractional after an affine shear. Pixel centers
// map through skewX(45) to u=x-y; a 2.5-unit period with a 1.5-unit painted
// span therefore paints residues 0, 0.5 and 1, while residue 2 is a stable gap.
func TestUserSpacePatternSkewPreservesFractionalTilePeriod(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="2.5" height="4" patternTransform="skewX(45)">
				<rect width="1.5" height="4" fill="orange"/>
			</pattern>
		</defs>
		<rect width="14" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 8; y++ {
		for _, delta := range []int{0, 1, 3, 5} {
			x := y + delta
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G < 80 || got.B > 15 || got.A < 240 {
				t.Errorf("sheared fractional-period painted sample (%d,%d) = %#v, want opaque orange", x, y, got)
			}
		}
		x := y + 2
		got := img.RGBAAt(x, y)
		if got.A != 0 {
			t.Errorf("sheared fractional-period gap sample (%d,%d) = %#v, want transparent", x, y, got)
		}
	}
}


func TestPatternEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="4" height="4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="" xlink:href="#base"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("empty SVG2 href unexpectedly inherited XLink Pattern content: %#v", got)
	}
}

// Consolidated from pattern_object_bbox_rotation_center_test.go
func TestPatternObjectBoundingBoxRotationAroundCenterMatchesEquivalentMatrix(t *testing.T) {
	got := renderObjectBoundingBoxPatternTransform(t, "rotate(90 0.5 0.5)")
	want := renderObjectBoundingBoxPatternTransform(t, "matrix(0 1 -1 0 1 0)")
	if !bytes.Equal(got, want) {
		t.Fatal("objectBoundingBox Pattern centered rotation differs from its equivalent affine matrix")
	}
}

// Consolidated from pattern_object_bbox_transform_scale_test.go
func TestPatternObjectBoundingBoxScaleTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="scale(2)">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{2, 3} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Fatalf("scaled Pattern content missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("scaled Pattern tile/content should leave x=%d transparent: %#v", x, got)
		}
	}
}

// Consolidated from pattern_stroke_vector_effect_inheritance_test.go
func TestPatternStrokeDoesNotInheritNonScalingVectorEffect(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g vector-effect="non-scaling-stroke" transform="scale(2,3)">
			<path d="M2 4 L10 4" fill="none" stroke="url(#solid-red)" stroke-width="2"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 30})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	insideScaledStroke := img.RGBAAt(10, 10)
	if insideScaledStroke.R < 240 || insideScaledStroke.G > 15 || insideScaledStroke.B > 15 || insideScaledStroke.A < 240 {
		t.Errorf("Pattern stroke should use the ordinary transformed child stroke geometry because vector-effect is not inherited, got %#v", insideScaledStroke)
	}
}

// Consolidated from pattern_marker_paint_server_test.go
func TestMarkerGeometryUsesReferencedPatternFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="marker-paint" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<rect x="0" y="-1" width="3" height="2" fill="url(#marker-paint)"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Sample a fully covered interior pixel of the rectangular Marker geometry.
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("marker geometry Pattern fill pixel = %#v, want opaque red", got)
	}
}

// Consolidated from pattern_marker_context_fill_test.go
func TestPatternFillFlowsIntoMarkerContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="url(#paint)" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("marker context-fill from Pattern-painted host = %#v, want opaque red", got)
	}
}

// Consolidated from pattern_marker_context_stroke_test.go
func TestPatternStrokeFlowsIntoMarkerContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="url(#paint)" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("marker context-stroke from Pattern-painted host = %#v, want opaque red", got)
	}
}

// Consolidated from pattern_object_bbox_transform_test.go
func TestPatternObjectBoundingBoxTransformMovesTileInTargetSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="translate(0.25 0)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{2, 4, 6} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("translated objectBoundingBox Pattern unexpectedly painted x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{3, 5} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("translated objectBoundingBox Pattern tile missing at x=%d: %#v", x, got)
		}
	}
}

// Consolidated from pattern_viewbox_content_units_override_test.go
func TestPatternViewBoxOverridesObjectBoundingBoxContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="2"
				patternContentUnits="objectBoundingBox" viewBox="0 0 4 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="1" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(1, 1); got.R < 240 || got.A < 240 {
		t.Fatalf("viewBox-mapped content missing at first tile pixel: %#v", got)
	}
	if got := img.RGBAAt(2, 1); got.A != 0 {
		t.Fatalf("patternContentUnits unexpectedly scaled content despite viewBox: %#v", got)
	}
	if got := img.RGBAAt(4, 1); got.A != 0 {
		t.Fatalf("viewBox content unexpectedly filled beyond its one-unit width in next tile: %#v", got)
	}
}

// Consolidated from pattern_stroke_vector_effect_test.go
func TestPatternStrokePreservesNonScalingStrokeGeometry(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M2 4 L10 4" transform="scale(2,3)" fill="none"
			stroke="url(#solid-red)" stroke-width="2" vector-effect="non-scaling-stroke"/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 30})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	inside := img.RGBAAt(10, 11)
	if inside.R < 240 || inside.G > 15 || inside.B > 15 || inside.A < 240 {
		t.Errorf("non-scaling Pattern stroke should retain its red paint inside the host-space stroke, got %#v", inside)
	}

	outside := img.RGBAAt(10, 10)
	if outside.A != 0 {
		t.Errorf("non-scaling Pattern stroke should not expand with the parent transform, got %#v outside its host-space width", outside)
	}
}

// Consolidated from pattern_stroke_dash_opacity_test.go
func TestPatternStrokeComposesWithDashArrayAndOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="6" viewBox="0 0 16 6">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M1 3 H15" fill="none" stroke="url(#solid-red)"
			stroke-width="2" stroke-dasharray="4 4" stroke-opacity="0.5"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 6})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{2, 3, 10, 11} {
		got := img.RGBAAt(x, 3)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 110 || got.A > 145 {
			t.Errorf("dashed Pattern stroke should retain red paint with approximately half opacity at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{6, 7, 14, 15} {
		got := img.RGBAAt(x, 3)
		if got.A != 0 {
			t.Errorf("stroke dash gap should remain transparent at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_object_bbox_rotation_scale_test.go
func renderObjectBoundingBoxPatternTransform(t *testing.T, transform string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="` + transform + `">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="2" width="6" height="5" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestPatternObjectBoundingBoxRotationScaleListMatchesEquivalentMatrix(t *testing.T) {
	got := renderObjectBoundingBoxPatternTransform(t, "rotate(90) scale(2)")
	want := renderObjectBoundingBoxPatternTransform(t, "matrix(0 2 -2 0 0 0)")
	if !bytes.Equal(got, want) {
		t.Fatal("objectBoundingBox Pattern rotate(90) scale(2) differs from its equivalent matrix transform")
	}
}

// Consolidated from pattern_tile_overflow_clip_test.go
func TestPatternContentIsClippedToTileByDefault(t *testing.T) {
	for _, overflow := range []string{"", `overflow="hidden"`} {
		name := "default"
		if overflow != "" {
			name = "explicit_hidden"
		}
		t.Run(name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" viewBox="0 0 4 4" ` + overflow + `>
						<rect x="3" y="0" width="2" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range []int{0, 1, 2, 4, 5, 6} {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Fatalf("content outside tile leaked into x=%d: %#v", x, got)
				}
			}
			for _, x := range []int{3, 7} {
				if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
					t.Fatalf("in-tile content missing at x=%d: %#v", x, got)
				}
			}
		})
	}
}

// Consolidated from pattern_stroke_paint_test.go
func TestPatternPaintServerCanBeUsedForStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="stroke-pattern" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M1 4 H7" fill="none" stroke="url(#stroke-pattern)" stroke-width="2"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, point := range [][2]int{{1, 3}, {3, 3}, {5, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("Pattern stroke should paint red stripe at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {4, 3}, {6, 3}, {3, 1}, {3, 6}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("Pattern stroke tile gap or outside stroke should remain transparent at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}

// Consolidated from pattern_object_bbox_rotation_test.go
func TestPatternObjectBoundingBoxRotationTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="rotate(90)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="2" width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Rotation turns the Pattern's fractional x interval into a vertical
	// interval in target space. The content occupies every other row band.
	for _, y := range []int{2, 4} {
		if got := img.RGBAAt(3, y); got.R < 240 || got.A < 240 {
			t.Fatalf("rotated objectBoundingBox Pattern content missing at (%d,%d): %#v", 3, y, got)
		}
	}
	for _, y := range []int{3, 5} {
		if got := img.RGBAAt(3, y); got.A != 0 {
			t.Fatalf("rotated objectBoundingBox Pattern tile/content should leave (%d,%d) transparent: %#v", 3, y, got)
		}
	}
}

// Consolidated from pattern_contextual_nested_pattern_test.go
func TestContextualPatternContentCanUseIndependentNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render contextual Pattern with nested Pattern paint server: %v", err)
	}

	for _, x := range []int{0, 2, 4, 6} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("nested Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 3, 5, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("nested Pattern or outer tile gap should remain transparent at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_marker_opacity_test.go
func TestPatternOpacityComposesWithMarkerOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="half-pattern" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" opacity="0.5">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<marker id="half-marker" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" opacity="0.5">
				<rect x="0" y="0" width="4" height="4" fill="url(#half-pattern)"/>
			</marker>
		</defs>
		<path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#half-marker)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("Pattern-painted marker pixel = %#v, want red", got)
	}
	if got.A < 55 || got.A > 73 {
		t.Fatalf("combined Pattern and Marker opacity alpha = %d, want about 64 (0.5 × 0.5)", got.A)
	}
}

// Consolidated from pattern_sheared_target_context_test.go
func TestObjectBoundingBoxPatternRespectsShearedTargetContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5" viewBox="0 0 10 5">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<g transform="skewX(45)">
			<rect x="0.5" width="4" height="2" fill="url(#p)"/>
		</g>
	</svg>`)
	// Render at 4× so the asserted pixel footprints fit wholly inside either
	// the narrow painted bands or the transparent gaps after the shear.
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatal(err)
	}

	// The local X alternation shifts diagonally in device space under skewX.
	for _, point := range []image.Point{{4, 0}, {12, 0}, {8, 4}, {16, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("sheared target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{8, 0}, {16, 0}, {12, 4}, {20, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("sheared target pattern gap lost at %v: %#v", point, got)
		}
	}
}

// Consolidated from pattern_contextual_nested_context_test.go
func TestContextualPatternContentCanUseNestedContextualPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render nested contextual Patterns: %v", err)
	}

	for _, x := range []int{0, 4} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("nested contextual Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("nested contextual Pattern should preserve target-local content and tile gaps at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_preserve_aspect_ratio_validation_test.go
func TestPatternInvalidPreserveAspectRatioDoesNotPaint(t *testing.T) {
	for _, value := range []string{
		"xMidYMid meet extra",
		"defer",
		"xMidYMid stretch",
	} {
		t.Run(value, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
						viewBox="0 0 4 4" preserveAspectRatio="` + value + `">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("malformed preserveAspectRatio %q must not paint: %#v", value, got)
			}
		})
	}
}

func TestPatternPreserveAspectRatioAcceptsValidForms(t *testing.T) {
	for _, value := range []string{
		"xMidYMid",
		"xMaxYMin slice",
		"none",
		"none meet",
		"none slice",
		"defer xMinYMax meet",
	} {
		t.Run(value, func(t *testing.T) {
			if _, ok := patternViewBoxTransform("0 0 4 4", value, 16, 16); !ok {
				t.Fatalf("valid preserveAspectRatio %q was rejected", value)
			}
		})
	}
}

// Consolidated from pattern_css_transform_none_important_test.go
func TestPatternCSSInlineTransformNoneImportantOverridesPresentationAttribute(t *testing.T) {
	render := func(style string) []color.NRGBA {
		t.Helper()
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"
					patternTransform="translate(0.125 0)" style="STYLE">
					<rect width="1" height="2" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`)
		svg = []byte(strings.ReplaceAll(string(svg), "STYLE", style))
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(svg, opts)
		if err != nil {
			t.Fatalf("Render(style=%q) error = %v", style, err)
		}
		pixels := make([]color.NRGBA, 0, 8*4)
		for y := 0; y < 4; y++ {
			for x := 0; x < 8; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	want := render("transform:none")
	got := render("transform:none ! IMPORTANT")
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pixel %d differs with important transform:none: got %#v, want %#v", i, got[i], want[i])
		}
	}
}

// Consolidated from pattern_marker_viewbox_test.go
func TestPatternPaintInMarkerRespectsMarkerViewBoxTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<pattern id="marker-paint" patternUnits="userSpaceOnUse" width="1" height="1">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 2 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="url(#marker-paint)"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="black" marker-end="url(#box)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("Pattern-painted marker pixel after viewBox mapping = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker viewport overflow pixel = %#v, want transparent", outside)
	}
}

// Consolidated from pattern_stroke_closed_path_test.go
func TestPatternStrokeClosedPathMatchesSolidPaintWithDash(t *testing.T) {
	cases := []struct {
		name string
		dash string
	}{
		{name: "continuous", dash: "100 10"},
		{name: "separated-runs", dash: "12 4"},
		{name: "seam-near-gap", dash: "47.999999999 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stroke string) []byte {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
					<defs><pattern id="solid" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="red"/>
					</pattern></defs>
					<path d="M4 4 H20 V20 H4 Z" fill="none" stroke="` + stroke + `"
						stroke-width="3" stroke-linecap="round" stroke-linejoin="round"
						stroke-dasharray="` + tc.dash + `"/>
				</svg>`)
				img, err := Render(src, Options{Width: 24, Height: 24})
				if err != nil {
					t.Fatalf("Render with stroke %q failed: %v", stroke, err)
				}
				return img.Pix
			}
			patternPixels := render("url(#solid)")
			solidPixels := render("red")
			if string(patternPixels) != string(solidPixels) {
				t.Fatalf("closed-path Pattern stroke differs from solid paint for stroke-dasharray=%q", tc.dash)
			}
		})
	}
}

// Consolidated from pattern_repeated_render_test.go
func TestPatternRepeatedRendersRemainDeterministic(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect x="0" y="0" width="0.25" height="1" fill="#3366cc"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	opts := Options{Width: 8, Height: 4}

	baseline, err := Render(src, opts)
	if err != nil {
		t.Fatalf("baseline render failed: %v", err)
	}
	if got := baseline.RGBAAt(0, 2); got.B < 180 || got.A < 240 {
		t.Fatalf("first contextual tile content missing: %#v", got)
	}
	if got := baseline.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("expected transparent first-tile gap, got %#v", got)
	}
	if got := baseline.RGBAAt(4, 2); got.B < 180 || got.A < 240 {
		t.Fatalf("repeated contextual tile content missing: %#v", got)
	}

	want := append([]byte(nil), baseline.Pix...)
	for i := 0; i < 16; i++ {
		got, err := Render(src, opts)
		if err != nil {
			t.Fatalf("render %d failed: %v", i+2, err)
		}
		if !bytes.Equal(got.Pix, want) {
			t.Fatalf("render %d differs from the baseline pixel buffer", i+2)
		}
	}
}

// Consolidated from pattern_object_bbox_skew_test.go
// A skew changes both the tile basis and its content basis. Sampling at
// points that differ only by the target-local y coordinate catches an
// implementation that applies patternTransform to tile placement but not
// to the objectBoundingBox content mapping (or vice versa).
func TestPatternObjectBoundingBoxSkewTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="skewX(45)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	for _, y := range []int{1, 2} {
		for _, x := range []int{3, 5} {
			if got := img.RGBAAt(x, y); got.R < 240 || got.A < 240 {
				t.Fatalf("skewed objectBoundingBox Pattern content missing at (%d,%d): %#v", x, y, got)
			}
		}
		if got := img.RGBAAt(4, y); got.A != 0 {
			t.Fatalf("skewed objectBoundingBox Pattern tile/content basis mismatch at (%d,%d): %#v", 4, y, got)
		}
	}
}

// Consolidated from pattern_rotated_target_context_test.go
func TestObjectBoundingBoxPatternRespectsRotatedTargetContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(8 1)">
			<g transform="rotate(90)">
				<rect width="4" height="2" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Rotation maps the target's local X axis onto device Y. The pattern's
	// half-width tile and quarter-width content must follow that local axis,
	// rather than being rebuilt from the axis-aligned device-space bounds.
	for _, point := range []image.Point{{7, 1}, {7, 3}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("rotated target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{7, 2}, {7, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("rotated target pattern gap lost at %v: %#v", point, got)
		}
	}
}

// Consolidated from pattern_contextual_nested_pattern_href_test.go
func TestContextualPatternContentCanUseHrefDerivedNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base-inner" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived-inner" href="#base-inner" width="4"/>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#derived-inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render contextual Pattern with href-derived nested Pattern: %v", err)
	}

	for _, x := range []int{0, 4} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("href-derived nested Pattern should inherit opaque blue content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("derived nested Pattern should preserve inherited content width and transparent tile gaps at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_contextual_gradient_href_test.go
func TestContextualPatternResolvesGradientHrefContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="base-gradient" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="red"/>
			</linearGradient>
			<linearGradient id="derived-gradient" href="#base-gradient"/>
			<pattern id="context-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect width="0.25" height="1" fill="url(#derived-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context-gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("contextual Pattern child should paint opaque red through inherited Gradient at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("contextual Pattern tile gap should remain transparent at x=%d; got %#v", x, got)
		}
	}
}

// Consolidated from pattern_shared_definition_same_size_different_origins_test.go
func TestSharedPatternDefinitionSeparatesSameSizeTargetsAtDifferentOrigins(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared-origin" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared-origin)"/>
		<rect x="12" y="0" width="8" height="4" fill="url(#shared-origin)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The targets have identical dimensions but distinct object-bounding-box
	// origins. The shared Pattern must build/use the correct target context
	// for each one rather than treating equal-sized bounds as interchangeable.
	for _, x := range []int{0, 1, 4, 5, 12, 13, 16, 17} {
		if got := img.RGBAAt(x, 1); got.R < 240 || got.A < 240 {
			t.Errorf("expected target-relative Pattern content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 14, 15, 18, 19} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("expected target-relative Pattern gap at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_concurrent_render_test.go
var errPatternConcurrentPixelsDiffer = errors.New("pixel buffer differs from sequential baseline")

func TestPatternConcurrentRendersRemainIsolatedAndDeterministic(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			<pattern id="mixed" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="6" height="6">
				<rect x="0" y="0" width="0.25" height="1" fill="#3366cc"/>
				<circle cx="0.75" cy="0.5" r="0.15" fill="#cc6633"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="url(#mixed)"/>
		<rect x="12" y="0" width="12" height="12" fill="url(#mixed)" transform="scale(1 1)"/>
	</svg>`)

	const workers = 12
	const iterations = 4
	options := make([]Options, workers)
	want := make([][]byte, workers)
	for worker := 0; worker < workers; worker++ {
		options[worker] = Options{Width: 24 + worker, Height: 12 + worker%3}
		baseline, err := Render(src, options[worker])
		if err != nil {
			t.Fatalf("baseline render %d failed: %v", worker, err)
		}
		want[worker] = append([]byte(nil), baseline.Pix...)
	}

	errs := make(chan error, workers*iterations)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			for iteration := 0; iteration < iterations; iteration++ {
				got, err := Render(src, options[index])
				if err != nil {
					errs <- err
					return
				}
				if !bytes.Equal(got.Pix, want[index]) {
					errs <- errPatternConcurrentPixelsDiffer
					return
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent render failed: %v", err)
	}
}

// Consolidated from pattern_context_test.go
// Source: pattern_context_test.go
// Source: pattern_context_test.go
// Source: pattern_context_test.go
// Source: pattern_context_background_generation_test.go
func TestContextualPatternReleasesStaleBackgroundGeneration(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8,
		viewportHeight: 8,
		background: frame,
	}
	pattern := &svgPattern{
		// The expected cache reservation below is one 4×4 tile. A scale of
		// four would instead allocate a 16×16 tile and reserve 256 pixels.
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), // buildPatternTile initializes the SVG default transform to identity.
		contextual: true, definitionID: "background-generation",
		contentStyle: svgStyle{fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.5", "height": "0.5", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 ||
		budget.usedPixels != 16 || !pattern.lastContextValid {
		t.Fatalf("initial cache state: cache=%v reserved=%d fast=%v",
			cache, budget.usedPixels, pattern.lastContextValid)
	}

	// Updating the active Background snapshot advances its generation while
	// preserving the frame identity. The next lookup must retire the old tile.
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)

	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("updated Background generation reused the stale contextual tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("stale generation retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != second ||
		pattern.lastContextBackground != frame ||
		pattern.lastContextBackgroundGeneration != frame.generation {
		t.Fatal("Pattern fast path does not reference the current Background generation")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owners = %d, want exactly one current owner", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextGenerationEvictionIsScopedToFrameAndPreservesCurrentGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true}
	bounds := image.Rect(0, 0, 2, 2)

	keys := []patternContextKey{
		{definitionID: "a-old", background: frameA, backgroundGeneration: 1},
		{definitionID: "a-current", background: frameA, backgroundGeneration: 2},
		{definitionID: "b-old", background: frameB, backgroundGeneration: 1},
		{definitionID: "no-background"},
	}
	cache.entries = make(map[patternContextKey]patternContextEntry, len(keys))
	for _, key := range keys {
		tile, release, err := budget.allocate(bounds)
		if err != nil {
			t.Fatalf("failed to allocate cache entry %q: %v", key.definitionID, err)
		}
		cache.entries[key] = patternContextEntry{tile: tile, bounds: bounds, pixels: 4, release: release}
		cache.pixels += 4
	}

	staleA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	currentA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 2, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	staleB := &svgPattern{lastContextCache: cache, lastContextBackground: frameB, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, staleB: {},
	}

	cache.invalidateBackgroundGeneration(frameA, 2)

	if len(cache.entries) != 3 || cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("frame-scoped eviction state: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if staleA.lastContextValid || staleA.lastContextTile != nil ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil {
		t.Fatal("stale Pattern fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile == nil ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current-generation Pattern fast path was unexpectedly cleared")
	}
	if !staleB.lastContextValid || staleB.lastContextTile == nil ||
		staleB.lastContextCache != cache || staleB.lastContextBackground != frameB {
		t.Fatal("another Background frame's Pattern fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("remaining fast-path owners = %d, want 2", len(cache.fastPatterns))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextFailedBuildStillRetiresStaleBackgroundGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	bounds := image.Rect(0, 0, 3, 2)
	oldKey := patternContextKey{definitionID: "generation-failure", background: frame, backgroundGeneration: 1}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok { t.Fatal("could not allocate old-generation tile") }
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: 1,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	frame.generation = 2
	newKey := oldKey
	newKey.backgroundGeneration = 2
	if tile, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return errors.New("injected new-generation Pattern build failure")
	}); ok || tile != nil {
		t.Fatalf("failed generation build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed replacement retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed replacement left the stale Pattern fast path reachable")
	}
	if len(cache.fastPatterns) != 0 {
		t.Fatalf("stale fast-path owners = %d, want 0", len(cache.fastPatterns))
	}

	retried, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil { t.Fatal("same-generation retry failed after stale-generation eviction") }
	if len(cache.entries) != 1 || cache.pixels != 6 || budget.usedPixels != 6 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d reserved=%d, want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 { t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels) }
}

// Source: pattern_context_cache_accumulate_failure_retry_test.go
func TestPatternCacheRefreshesAccumulatedBackdropAfterFailedBuildRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "accumulate-failure-retry",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build initial-generation contextual Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 180, B: 0, A: 255})
	failedKey := key
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		// Model a nested accumulate contribution published while the
		// contextual tile is being built, followed by a later build failure.
		budget.accumulateBackgroundSurface(contribution, 1)
		return errors.New("injected failure after Background accumulate publication")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation after accumulate = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("published Background pixel = %#v, want accumulated green", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed stale-generation build retained resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed stale-generation build left the old Pattern fast path reachable")
	}
	if !bytes.Equal(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the accumulated Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("retry tile pixel = %#v, want current accumulated Background pixel", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry cache state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_active_frame_transition_test.go
func TestPatternCacheRejectsBuildWhenActiveBackgroundFrameChanges(t *testing.T) {
	owner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: owner}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "active-frame-changes-during-build",
		background: owner, backgroundGeneration: owner.generation,
	}

	ownerTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || ownerTile == nil {
		t.Fatal("initial owner-frame tile build failed")
	}
	if budget.usedPixels != 4 || cache.pixels != 4 {
		t.Fatalf("initial accounting: reserved=%d cache=%d, want 4/4", budget.usedPixels, cache.pixels)
	}

	// A nested new Background scope becomes active while the owner tile is
	// being built. The completed tile must not be published under the owner
	// key, even if the owner generation itself did not change.
	nested := &backgroundContext{
		parent: owner, mode: enableBackgroundNew, available: true, generation: 1,
	}
	if tile, ok := cache.getOrBuild(patternContextKey{
		definitionID: "nested-build-frame-transition",
		background: owner, backgroundGeneration: owner.generation,
	}, bounds, budget, func(dst *image.RGBA) error {
		budget.background = nested
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	}); ok || tile != nil {
		t.Fatalf("cross-frame build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	if budget.background != nested {
		t.Fatal("build callback did not leave the nested Background frame active")
	}
	if len(cache.entries) != 1 || cache.entries[key].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("cross-frame build changed owner cache: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Once the nested scope exits, the exact owner key remains reusable and
	// no second tile allocation is needed.
	budget.background = owner
	if tile, ok := cache.getOrBuild(key, bounds, budget, nil); !ok || tile != ownerTile {
		t.Fatal("owner tile was not reusable after nested Background scope exit")
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_background_generation_allocation_failure_test.go
func TestPatternCacheInvalidatesStaleBackgroundGenerationWhenReplacementAllocationFails(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	oldBounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-replacement-failure",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, oldBounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate initial generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// Keep enough synthetic budget pressure that invalidating the old 2x2
	// tile frees four pixels, but a replacement 3x3 tile still cannot fit.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 8)
	if err != nil {
		t.Fatalf("reserve replacement pressure: %v", err)
	}
	frame.generation++
	newKey := oldKey
	newKey.backgroundGeneration = frame.generation
	newBounds := image.Rect(0, 0, 3, 3)

	if tile, ok := cache.getOrAllocate(newKey, newBounds, budget); ok || tile != nil {
		t.Fatalf("replacement allocation returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if _, exists := cache.entries[oldKey]; exists {
		t.Fatal("stale generation entry survived failed replacement allocation")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("cache retained stale entry after failed replacement: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || len(cache.fastPatterns) != 0 {
		t.Fatal("Pattern fast path retained the invalidated Background generation")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reservation after failed replacement = %d, want pressure baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reservation after releasing synthetic pressure = %d, want 0", budget.usedPixels)
	}
	newTile, ok := cache.getOrAllocate(newKey, newBounds, budget)
	if !ok || newTile == nil {
		t.Fatal("replacement allocation did not recover after pressure was removed")
	}
	if len(cache.entries) != 1 || cache.entries[newKey].tile != newTile ||
		cache.pixels != 9 || budget.usedPixels != 9 {
		t.Fatalf("replacement cache accounting: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_background_scope_invalidation_test.go
func TestPatternContextCacheInvalidatesOnlyExitedBackgroundScope(t *testing.T) {
	parentFrame := &backgroundContext{generation: 3}
	exitedFrame := &backgroundContext{generation: 7}
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 9,
	}

	released := map[string]int{}
	addEntry := func(name string, key patternContextKey) {
		tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
		cache.entries[key] = patternContextEntry{
			tile: tile,
			bounds: tile.Bounds(),
			pixels: 3,
			release: func() { released[name]++ },
		}
	}
	addEntry("exited-background", patternContextKey{
		definitionID: "exited-background",
		background: exitedFrame,
		backgroundGeneration: exitedFrame.generation,
	})
	addEntry("exited-scope-only", patternContextKey{
		definitionID: "exited-scope-only",
		backgroundScope: exitedFrame,
	})
	addEntry("parent", patternContextKey{
		definitionID: "parent",
		background: parentFrame,
		backgroundGeneration: parentFrame.generation,
		backgroundScope: parentFrame,
	})

	newPattern := func(frame, scope *backgroundContext) *svgPattern {
		var generation uint64
		if frame != nil {
			generation = frame.generation
		}
		p := &svgPattern{
			lastContextTile: image.NewRGBA(image.Rect(0, 0, 1, 1)),
			lastContextValid: true,
			lastContextCache: cache,
			lastContextBackground: frame,
			lastContextBackgroundGeneration: generation,
			lastContextBackgroundScope: scope,
		}
		cache.fastPatterns[p] = struct{}{}
		return p
	}
	backgroundFastPath := newPattern(exitedFrame, exitedFrame)
	scopeOnlyFastPath := newPattern(nil, exitedFrame)
	parentFastPath := newPattern(parentFrame, parentFrame)

	cache.invalidateBackgroundFrame(exitedFrame)

	if len(cache.entries) != 1 || cache.pixels != 3 {
		t.Fatalf("scope invalidation retained %d entries and %d pixels, want parent entry and 3 pixels",
			len(cache.entries), cache.pixels)
	}
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 {
		t.Fatalf("scope release counts = %v, want exited entries once and parent untouched", released)
	}
	if backgroundFastPath.lastContextTile != nil || backgroundFastPath.lastContextValid ||
		backgroundFastPath.lastContextCache != nil || backgroundFastPath.lastContextBackground != nil ||
		backgroundFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending on exited Background frame was retained")
	}
	if scopeOnlyFastPath.lastContextTile != nil || scopeOnlyFastPath.lastContextValid ||
		scopeOnlyFastPath.lastContextCache != nil || scopeOnlyFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending only on exited new-scope identity was retained")
	}
	if parentFastPath.lastContextTile == nil || !parentFastPath.lastContextValid ||
		parentFastPath.lastContextCache != cache || parentFastPath.lastContextBackground != parentFrame ||
		parentFastPath.lastContextBackgroundScope != parentFrame {
		t.Fatal("parent-scope fast path was invalidated with its nested child")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("remaining fast-path count = %d, want 1", len(cache.fastPatterns))
	}

	cache.invalidateBackgroundFrame(exitedFrame)
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 || cache.pixels != 3 {
		t.Fatalf("repeated scope invalidation changed surviving ownership: releases=%v pixels=%d",
			released, cache.pixels)
	}
}

// Source: pattern_context_cache_bounds_test.go
func TestPatternContextCacheRejectsBoundsMismatchWithoutDisturbingEntry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "same-key-different-raster-bounds"}
	originalBounds := image.Rect(1, 2, 5, 7)
	originalPixel := color.RGBA{R: 120, G: 60, B: 30, A: 255}

	original, ok := cache.getOrBuild(key, originalBounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 3, originalPixel)
		return nil
	})
	if !ok || original == nil {
		t.Fatal("initial cache entry failed to build")
	}
	if budget.usedPixels != 20 || cache.pixels != 20 {
		t.Fatalf("initial accounting: budget=%d cache=%d, want 20", budget.usedPixels, cache.pixels)
	}

	mismatchedBounds := image.Rect(1, 2, 6, 7)
	if tile, ok := cache.getOrBuild(key, mismatchedBounds, budget, func(*image.RGBA) error {
		t.Fatal("bounds mismatch unexpectedly invoked replacement builder")
		return nil
	}); ok || tile != nil {
		t.Fatalf("same key with incompatible raster bounds returned tile=%v ok=%v", tile, ok)
	}

	if len(cache.entries) != 1 || cache.entries[key].tile != original ||
		cache.entries[key].bounds != originalBounds ||
		cache.pixels != 20 || budget.usedPixels != 20 {
		t.Fatalf("bounds mismatch disturbed published entry: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := original.RGBAAt(2, 3); got != originalPixel {
		t.Fatalf("published tile changed after bounds mismatch: got %#v want %#v", got, originalPixel)
	}

	reused, ok := cache.getOrBuild(key, originalBounds, budget, func(*image.RGBA) error {
		t.Fatal("exact original bounds should reuse the published tile")
		return nil
	})
	if !ok || reused != original {
		t.Fatalf("original bounds could not reuse preserved entry: tile=%v ok=%v", reused, ok)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked state after bounds mismatch: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheRejectsEmptyAndExtremeCoordinateBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	tests := []struct {
		name   string
		bounds image.Rectangle
	}{
		{name: "zero width", bounds: image.Rect(2, 1, 2, 4)},
		{name: "zero height", bounds: image.Rect(1, 3, 4, 3)},
		{name: "negative width", bounds: image.Rectangle{Min: image.Pt(4, 0), Max: image.Pt(3, 1)}},
		{name: "negative height", bounds: image.Rectangle{Min: image.Pt(0, 4), Max: image.Pt(1, 3)}},
		{name: "full signed x span", bounds: image.Rect(minInt, 0, maxInt, 1)},
		{name: "full signed y span", bounds: image.Rect(0, minInt, 1, maxInt)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			cache := &patternContextCache{}
			tile, ok := cache.getOrBuild(
				patternContextKey{definitionID: tt.name},
				tt.bounds,
				budget,
				func(*image.RGBA) error {
					t.Fatal("invalid bounds unexpectedly reached tile builder")
					return nil
				},
			)
			if ok || tile != nil {
				t.Fatalf("invalid bounds %v produced tile=%p ok=%t", tt.bounds, tile, ok)
			}
			if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
				t.Fatalf("invalid bounds changed cache ownership: entries=%d pixels=%d reserved=%d",
					len(cache.entries), cache.pixels, budget.usedPixels)
			}
		})
	}
}

// Source: pattern_context_cache_build_retry_test.go
func TestPatternContextCacheFailedBuildReleasesReservationAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 3, 2)
	key := patternContextKey{definitionID: "retry-after-failed-build"}
	buildErr := errors.New("injected Pattern content failure")

	partial, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return buildErr
	})
	if ok || partial != nil {
		t.Fatalf("failed build returned tile=%p ok=%t, want nil/false", partial, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("failed build published cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build retained %d temporary pixels, want 0", budget.usedPixels)
	}

	var built *image.RGBA
	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		built = dst
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("retry received partially rendered tile pixel %#v", got)
		}
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || tile == nil || tile != built {
		t.Fatalf("successful retry returned tile=%p built=%p ok=%t", tile, built, ok)
	}
	if len(cache.entries) != 1 || cache.pixels != 6 || budget.usedPixels != 6 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d reserved=%d, want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := tile.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("successful retry pixel = %#v, want green", got)
	}

	// A cache hit must return the completed immutable tile without rerunning
	// the builder or changing its reservation.
	hit, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("cache hit unexpectedly reran the Pattern builder")
		return nil
	})
	if !ok || hit != tile || budget.usedPixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("cache hit changed tile ownership: hit=%p ok=%t reserved=%d entries=%d",
			hit, ok, budget.usedPixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_close_before_scope_restore_test.go
func TestPatternCacheCloseThenBackgroundScopeRestoreIsSafe(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: false,
	})
	frame := budget.background
	if frame == nil || frame.available {
		t.Fatal("expected an unavailable new Background scope")
	}
	cache := budget.patternContextCacheForRender()
	key := patternContextKey{
		definitionID: "close-before-scope-restore",
		backgroundScope: frame,
	}
	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("build Pattern tile in unavailable scope")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("render-cache close did not release Pattern ownership before scope restore")
	}

	// The deferred root-scope restore follows cache teardown in renderTree.
	// It must tolerate the cache already being closed and must not double
	// release any Pattern reservation.
	restore()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("scope restore after cache close leaked state: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated cache close changed released accounting: %d", budget.usedPixels)
	}
}

// Source: pattern_context_cache_close_fast_path_lifecycle_test.go
func TestPatternContextCacheCloseReleasesEntriesAndFastPathsOnce(t *testing.T) {
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		buildingDefinitions: map[string]bool{"in-progress": true},
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 6,
	}
	pattern := &svgPattern{
		lastContextTile: image.NewRGBA(image.Rect(0, 0, 2, 3)),
		lastContextValid: true,
		lastContextCache: cache,
		lastContextBackground: &backgroundContext{generation: 4},
		lastContextBackgroundGeneration: 4,
		lastContextBackgroundScope: &backgroundContext{},
	}
	cache.fastPatterns[pattern] = struct{}{}
	releases := 0
	cache.entries[patternContextKey{definitionID: "contextual"}] = patternContextEntry{
		tile: pattern.lastContextTile,
		bounds: image.Rect(0, 0, 2, 3),
		pixels: 6,
		release: func() { releases++ },
	}

	cache.close()
	if releases != 1 {
		t.Fatalf("cache close released entry %d times, want 1", releases)
	}
	if cache.entries != nil || cache.buildingDefinitions != nil ||
		cache.fastPatterns != nil || cache.pixels != 0 {
		t.Fatalf("cache close retained cache state: entries=%v building=%v fast=%v pixels=%d",
			cache.entries, cache.buildingDefinitions, cache.fastPatterns, cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || pattern.lastContextBackgroundScope != nil {
		t.Fatalf("cache close retained a Pattern fast-path reference: %+v", pattern)
	}

	// Render teardown can be reached through more than one cleanup path.
	// Closing an already closed cache must not release the same tile twice.
	cache.close()
	if releases != 1 {
		t.Fatalf("repeated cache close released entry %d times, want exactly 1", releases)
	}
}

// Source: pattern_context_cache_failed_build_generation_transition_test.go
func TestPatternCacheReclaimsStaleGenerationWhenBuildFailsAfterAdvance(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "failed-build-generation-transition-owner",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	failedKey := patternContextKey{
		definitionID: "builder-fails-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		// Model an accumulate publication followed by a later rendering error.
		frame.generation++
		return errors.New("nested Filter failed after publishing Background")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	// The failed build must reclaim both its own unpublished reservation and
	// every cache/fast-path reference tied to the now-obsolete generation.
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed generation transition retained stale resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed generation transition retained stale Pattern fast-path owner")
	}

	currentKey := failedKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry did not recover")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque green", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_failed_generation_frame_scope_test.go
func TestPatternCacheFailedGenerationReplacementEvictsOnlyStaleEntriesForItsFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 7}
	bounds := image.Rect(0, 0, 2, 2)

	staleAKey := patternContextKey{
		definitionID: "frame-a-stale", background: frameA, backgroundGeneration: 1,
	}
	currentAKey := patternContextKey{
		definitionID: "frame-a-current", background: frameA, backgroundGeneration: 2,
	}
	frameBKey := patternContextKey{
		definitionID: "frame-b-current", background: frameB, backgroundGeneration: 7,
	}
	plainKey := patternContextKey{definitionID: "without-background"}
	keys := []patternContextKey{staleAKey, currentAKey, frameBKey, plainKey}
	tiles := make(map[patternContextKey]*image.RGBA, len(keys))
	for _, key := range keys {
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok {
			t.Fatalf("allocate cache entry %q", key.definitionID)
		}
		tiles[key] = tile
	}

	staleA := &svgPattern{
		lastContextTile: tiles[staleAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 1,
	}
	currentA := &svgPattern{
		lastContextTile: tiles[currentAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 2,
	}
	currentB := &svgPattern{
		lastContextTile: tiles[frameBKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameB,
		lastContextBackgroundGeneration: 7,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, currentB: {},
	}

	// Four existing 2x2 entries consume 16 pixels. Leave room for the
	// retained 12 pixels but not for the requested 3x3 replacement after
	// the stale frame-A entry has been evicted.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 20)
	if err != nil {
		t.Fatalf("reserve synthetic pressure: %v", err)
	}
	frameA.generation = 3
	newKey := patternContextKey{
		definitionID: "frame-a-new", background: frameA, backgroundGeneration: 3,
	}
	if tile, ok := cache.getOrAllocate(newKey, image.Rect(0, 0, 3, 3), budget); ok || tile != nil {
		t.Fatalf("replacement returned tile=%p ok=%t, want allocation failure", tile, ok)
	}

	if _, exists := cache.entries[staleAKey]; exists {
		t.Fatal("stale frame-A entry survived generation invalidation")
	}
	for _, key := range []patternContextKey{currentAKey, frameBKey, plainKey} {
		entry, exists := cache.entries[key]
		if !exists || entry.tile != tiles[key] {
			t.Fatalf("unrelated/current cache entry %q was evicted or replaced", key.definitionID)
		}
	}
	if len(cache.entries) != 3 || cache.pixels != 12 {
		t.Fatalf("cache after failed replacement: entries=%d pixels=%d, want 3/12", len(cache.entries), cache.pixels)
	}
	if staleA.lastContextTile != nil || staleA.lastContextValid ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil ||
		staleA.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale frame-A fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile != tiles[currentAKey] ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current frame-A generation fast path was unexpectedly cleared")
	}
	if !currentB.lastContextValid || currentB.lastContextTile != tiles[frameBKey] ||
		currentB.lastContextCache != cache || currentB.lastContextBackground != frameB {
		t.Fatal("frame-B fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("fast-path owners after failed replacement = %d, want 2", len(cache.fastPatterns))
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reserved pixels after failed replacement = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels after pressure release = %d, want retained 12", budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_failed_nested_frame_transition_test.go
func TestPatternCachePreservesAncestorWhenBuildFailsAfterNestedFrameTransition(t *testing.T) {
	owner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
	}
	budget := &temporarySurfaceBudget{background: owner}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	ancestorKey := patternContextKey{
		definitionID: "ancestor-frame-survives-nested-failure",
		background: owner, backgroundGeneration: owner.generation,
	}
	ancestorTile, ok := cache.getOrBuild(ancestorKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || ancestorTile == nil {
		t.Fatal("build ancestor-frame tile")
	}
	pattern := &svgPattern{
		lastContextTile: ancestorTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	ancestorPixels := append([]byte(nil), ancestorTile.Pix...)

	nested := &backgroundContext{
		parent: owner, mode: enableBackgroundNew, available: true, generation: 1,
	}
	failedKey := patternContextKey{
		definitionID: "nested-frame-transition-fails",
		background: owner, backgroundGeneration: owner.generation,
	}
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		// The builder enters a nested Background frame before failing.
		budget.background = nested
		return errors.New("nested Filter failed after entering Background scope")
	}); ok || tile != nil {
		t.Fatalf("nested-frame failed build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	// The failed reservation must be released, but the suspended ancestor
	// snapshot remains valid and must not be invalidated as a stale generation.
	if budget.background != nested {
		t.Fatal("build callback did not leave nested Background frame active")
	}
	if len(cache.entries) != 1 || cache.entries[ancestorKey].tile != ancestorTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("nested-frame failure changed ancestor cache/accounting: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != ancestorTile ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner ||
		pattern.lastContextBackgroundGeneration != owner.generation {
		t.Fatal("nested-frame failure cleared the still-valid ancestor fast path")
	}
	if !bytes.Equal(ancestorTile.Pix, ancestorPixels) {
		t.Fatal("nested-frame failure mutated ancestor tile pixels")
	}

	// Once the nested scope is unwound, the ancestor cache entry remains a
	// hit and does not allocate a replacement tile.
	budget.background = owner
	if tile, ok := cache.getOrBuild(ancestorKey, bounds, budget, nil); !ok || tile != ancestorTile {
		t.Fatal("ancestor tile was not reusable after nested-frame failure unwind")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("ancestor cache hit changed accounting: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_generation_changes_during_build_test.go
func TestPatternCacheRejectsTileWhenBackgroundGenerationChangesDuringBuild(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-mutates-during-build",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	frame.generation++
	mixedKey := oldKey
	mixedKey.backgroundGeneration = frame.generation
	if tile, ok := cache.getOrBuild(mixedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		// Simulate a nested accumulate publication while the Pattern's
		// content is being rasterized.
		frame.generation++
		return nil
	}); ok || tile != nil {
		t.Fatalf("mixed-generation build returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("mixed-generation tile was published or leaked: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale generation fast path survived failed mixed-generation build")
	}

	currentKey := oldKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation Pattern build did not recover")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque green", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("current-generation retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_lifecycle_test.go
func TestPatternContextCacheIsRenderScopedAndCloseIsIdempotent(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	if first == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}
	if reused := budget.patternContextCacheForRender(); reused != first {
		t.Fatal("same render operation did not reuse its Pattern context cache")
	}

	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "render-one"}, image.Rect(0, 0, 4, 3), budget); !ok {
		t.Fatal("failed to allocate render-scoped Pattern tile")
	}
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels = %d, want 12", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("render close retained cache or pixel reservation: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}

	// Cleanup is deliberately safe to call more than once, including when a
	// render exits through multiple deferred cleanup paths.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated render close changed pixel accounting: %d", budget.usedPixels)
	}

	second := budget.patternContextCacheForRender()
	if second == nil || second == first {
		t.Fatal("a subsequent render reused the closed render's Pattern cache")
	}
	if _, ok := second.getOrAllocate(patternContextKey{definitionID: "render-two"}, image.Rect(0, 0, 2, 2), budget); !ok {
		t.Fatal("new render could not allocate a Pattern tile")
	}
	if budget.usedPixels != 4 {
		t.Fatalf("new render reserved pixels = %d, want 4", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestBackgroundScopeRestoreInvalidatesOnlyItsPatternCacheEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := image.Rect(0, 0, 2, 2)
	outerKey := patternContextKey{
		definitionID: "outer-scope-lifecycle",
		background: outer,
		backgroundGeneration: outer.generation,
	}
	outerTile, ok := cache.getOrAllocate(outerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{outerPattern: {}}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	innerSurface, releaseSurface, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	inner.surface = innerSurface
	inner.release = releaseSurface

	innerKey := patternContextKey{
		definitionID: "inner-scope-lifecycle",
		background: inner,
		backgroundGeneration: inner.generation,
	}
	innerTile, ok := cache.getOrAllocate(innerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate inner-scope Pattern tile")
	}
	innerPattern := &svgPattern{
		lastContextTile: innerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns[innerPattern] = struct{}{}

	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels before inner scope exit = %d, want 12", budget.usedPixels)
	}
	restoreInner()

	if budget.background != outer {
		t.Fatal("inner scope restore did not reinstate the exact outer Background frame")
	}
	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope restore did not release only inner resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if inner.surface != nil || inner.release != nil {
		t.Fatal("inner Background surface remained owned after scope restore")
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		innerPattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("inner Pattern retained a fast-path reference after its Background scope exited")
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner scope restore disturbed the outer Pattern fast path")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner scope exit = %d, want 1", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	restoreOuter()
	if budget.usedPixels != 0 || budget.background != nil {
		t.Fatalf("final scope cleanup leaked resources or frame: reserved=%d background=%p",
			budget.usedPixels, budget.background)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("final render cleanup retained the outer Pattern fast path")
	}
}

// Source: pattern_context_cache_lifetime_test.go
func TestContextualPatternFastCacheDoesNotReuseTileAfterRenderCacheClose(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width:        4,
		height:       4,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "render-lifetime",
		// Hand-built Pattern fixtures must carry the computed initial paint
		// opacities that buildPatternTile normally derives from the document.
		contentStyle: svgStyle{fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "0.25",
				"height": "1",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || len(firstCache.entries) != 1 {
		t.Fatal("initial render cache was not populated")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("initial reserved pixels=%d, want 16", budget.usedPixels)
	}
	firstPixels := append([]byte(nil), first.Pix...)

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("render cache close did not release resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || len(firstCache.fastPatterns) != 0 {
		t.Fatal("render cache close retained the Pattern fast-path tile reference")
	}

	// Reuse the same Pattern definition identity with changed content in the
	// next render. A stale fast-cache entry or aliased tile would either return
	// the old pixels or mutate the completed tile retained by the prior render.
	pattern.content[0].attrs["fill"] = "blue"
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("contextual tile was not rebuilt after render cache close")
	}
	if second == first {
		t.Fatal("fast cache reused a tile from the closed render cache")
	}
	if bytes.Equal(second.Pix, firstPixels) {
		t.Fatal("new render reused stale pixels after the Pattern content changed")
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("new render mutated the completed tile from the closed render")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || len(secondCache.entries) != 1 {
		t.Fatal("subsequent render did not create an independent cache entry")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("rebuilt tile reserved pixels=%d, want 16", budget.usedPixels)
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("second render changed the prior render's tile before cache cleanup")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render cache close retained %d reserved pixels", budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		secondCache != nil && len(secondCache.fastPatterns) != 0 {
		t.Fatal("second render cache close retained the Pattern fast-path tile reference")
	}
}


func TestPatternContextCacheCloseClearsEveryFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{
				name: "rect",
				attrs: map[string]string{
					"width": "1", "height": "1", "fill": fill,
				},
			}},
			budget: budget,
		}
	}
	first := newPattern("shared-cache-first", "red")
	second := newPattern("shared-cache-second", "blue")
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if first.contextualTile(bounds, identity()) == nil {
		t.Fatal("first Pattern tile build failed")
	}
	if second.contextualTile(bounds, identity()) == nil {
		t.Fatal("second Pattern tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || len(cache.fastPatterns) != 2 {
		t.Fatalf("shared render cache state: cache=%p entries=%d fast owners=%d, want 2/2",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != 32 {
		t.Fatalf("shared cache reserved pixels=%d, want 32", budget.usedPixels)
	}

	budget.closePatternContextCache()
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Errorf("%s Pattern retained a fast-path reference after shared cache close", name)
		}
	}
	if len(cache.fastPatterns) != 0 || len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("shared cache was not fully cleared: owners=%d entries=%d cachePixels=%d reserved=%d",
			len(cache.fastPatterns), len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Cache close is also used by deferred cleanup paths. Repeating it must
	// not release the same temporary surfaces twice or resurrect references.
	cache.close()
	if budget.usedPixels != 0 || first.lastContextTile != nil ||
		second.lastContextTile != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("repeated cache close changed the fully released state")
	}
}


func TestOlderPatternContextCacheCloseDoesNotClearNewerFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "cache-owner-switch",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	firstTile := pattern.contextualTile(bounds, identity())
	if firstTile == nil {
		t.Fatal("first render tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || pattern.lastContextCache != firstCache {
		t.Fatal("Pattern did not register the first cache as its fast-path owner")
	}

	// Simulate the same long-lived Pattern being sampled by a subsequent
	// render operation before the previous cache's deferred close runs.
	budget.patternContexts = nil
	secondTile := pattern.contextualTile(bounds, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second render did not build an independent tile")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || pattern.lastContextCache != secondCache {
		t.Fatal("Pattern fast path did not transfer to the newer render cache")
	}
	if budget.usedPixels != 32 {
		t.Fatalf("two live render caches reserved %d pixels, want 32", budget.usedPixels)
	}

	firstCache.close()
	if pattern.lastContextTile != secondTile || !pattern.lastContextValid ||
		pattern.lastContextCache != secondCache {
		t.Fatal("closing the older cache cleared or replaced the newer fast-path owner")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("closing older cache left %d reserved pixels, want 16", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || budget.usedPixels != 0 {
		t.Fatal("closing the current cache did not clear its fast path and release all pixels")
	}
}

// Source: pattern_context_cache_multi_pattern_budget_retry_test.go
func TestMultipleContextualPatternsRecoverAfterNestedScopeBudgetFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	first := newPattern("nested-budget-first", "red")
	second := newPattern("nested-budget-second", "blue")
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	firstTile := first.contextualTile(target, identity())
	if firstTile == nil {
		t.Fatal("first contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first Pattern cache state: cache=%p entries=%d owners=%d pixels=%d reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	// Exhaust the shared temporary-surface budget without releasing the
	// completed first tile. The second Pattern must fail transactionally.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic nested Pattern pressure: %v", err)
	}
	if got := second.contextualTile(target, identity()); got != nil {
		t.Fatal("second Pattern unexpectedly built while the temporary-surface budget was exhausted")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("failed second build changed completed cache: cache=%p entries=%d pixels=%d reserved=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if first.lastContextTile != firstTile || !first.lastContextValid ||
		first.lastContextCache != cache || first.lastContextBackground != frame {
		t.Fatal("failed second build invalidated the first Pattern's completed fast path")
	}
	if second.lastContextTile != nil || second.lastContextValid ||
		second.lastContextCache != nil || second.lastContextBackground != nil {
		t.Fatal("failed second build published a partial fast-path reference")
	}
	if _, ok := cache.fastPatterns[first]; !ok {
		t.Fatal("failed second build removed the first Pattern owner")
	}
	if _, ok := cache.fastPatterns[second]; ok {
		t.Fatal("failed second build registered the second Pattern owner")
	}

	releasePressure()
	if budget.usedPixels != int64(cache.pixels) || budget.usedPixels != 4 {
		t.Fatalf("released pressure left incorrect reservations: budget=%d cache=%d",
			budget.usedPixels, cache.pixels)
	}
	secondTile := second.contextualTile(target, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second Pattern did not recover with an independent tile after budget release")
	}
	if len(cache.entries) != 2 || len(cache.fastPatterns) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 8 {
		t.Fatalf("recovered cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if first.contextualTile(target, identity()) != firstTile {
		t.Fatal("first Pattern did not retain its original tile after second Pattern recovery")
	}

	restore()
	if budget.background != nil || frame.surface != nil || frame.release != nil {
		t.Fatal("nested Background scope did not restore and release its frame")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("nested scope exit leaked Pattern cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("%s Pattern retained references after scope exit", name)
		}
	}
	// The render cache remains open after scope invalidation; its final close
	// must remain safe and must not release either tile a second time.
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: pattern_context_cache_nested_failure_test.go
func TestPatternContextCacheNestedBuildFailureRetainsCompletedChildForRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	childKey := patternContextKey{definitionID: "nested-child"}
	parentKey := patternContextKey{definitionID: "nested-parent"}
	childBounds := image.Rect(0, 0, 3, 2)
	parentBounds := image.Rect(0, 0, 4, 3)
	childPixel := color.RGBA{R: 30, G: 90, B: 150, A: 255}

	var firstChild *image.RGBA
	if _, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(tile *image.RGBA) error {
			tile.SetRGBA(1, 1, childPixel)
			return nil
		})
		if !childOK || child == nil {
			t.Fatal("nested child tile failed to build")
		}
		firstChild = child
		parent.SetRGBA(0, 0, color.RGBA{A: 255})
		return ErrDocumentTooComplex
	}); ok {
		t.Fatal("parent tile was published after its builder failed")
	}

	if firstChild == nil || len(cache.entries) != 1 || cache.entries[childKey].tile != firstChild {
		t.Fatal("completed nested child was not retained after parent failure")
	}
	if cache.pixels != 6 || budget.usedPixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("after parent failure: entries=%d cachePixels=%d budget=%d; want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := firstChild.RGBAAt(1, 1); got != childPixel {
		t.Fatalf("nested child changed after parent failure: got %#v want %#v", got, childPixel)
	}

	parentBuilds := 0
	retriedParent, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		parentBuilds++
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(*image.RGBA) error {
			t.Fatal("completed nested child unexpectedly rebuilt during parent retry")
			return nil
		})
		if !childOK || child != firstChild {
			t.Fatal("parent retry did not reuse the completed nested child")
		}
		parent.SetRGBA(2, 1, color.RGBA{G: 220, A: 255})
		return nil
	})
	if !ok || retriedParent == nil || parentBuilds != 1 {
		t.Fatalf("parent retry: tile=%v ok=%v builds=%d", retriedParent, ok, parentBuilds)
	}
	if got := retriedParent.RGBAAt(2, 1); got != (color.RGBA{G: 220, A: 255}) {
		t.Fatalf("retried parent content = %#v, want opaque green", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 18 || budget.usedPixels != 18 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d budget=%d; want 2/18/18",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("nested failure/retry close leaked resources: budget=%d cachePixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_nested_frame_ancestor_generation_failure_test.go
func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActiveAfterBuildFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 8}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-fails-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || oldTile == nil {
		t.Fatal("build initial ancestor Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}

	if tile, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		ancestor.generation++
		budget.background = child
		return errors.New("nested renderer failed after ancestor publication")
	}); ok || tile != nil {
		t.Fatalf("failed build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor entries survived failed nested build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path survived failed nested build")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	if tile, ok := cache.getOrBuild(currentKey, bounds, budget, nil); !ok || tile == nil {
		t.Fatal("ancestor cache retry failed after failed nested build")
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_nested_frame_ancestor_generation_test.go
func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActive(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 4,
	}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-changes-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 90, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build ancestor-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	child := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
		parent: ancestor,
	}
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 180, A: 255})
		// A nested scope becomes active while an ancestor accumulate
		// publication advances the ancestor's snapshot generation.
		ancestor.generation++
		budget.background = child
		return nil
	}); ok || tile != nil {
		t.Fatalf("build under nested frame published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache survived nested generation change: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("ancestor Pattern fast path survived nested generation change")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 220, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("ancestor Pattern retry failed after nested frame unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 220, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if budget.usedPixels != 0 || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d entries=%d fast=%d",
			budget.usedPixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_nested_invalidation_test.go
func TestPatternContextCacheInvalidatesAllEntriesForExitedBackgroundFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
	}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
	}
	inner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 7,
		parent: outer,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	keyFor := func(definition string, frame *backgroundContext) patternContextKey {
		t.Helper()
		budget.background = frame
		key, ok := newPatternContextKey(definition, bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatalf("could not build contextual key %q", definition)
		}
		return key
	}

	outerKey := keyFor("outer-pattern", outer)
	innerKeyA := keyFor("inner-pattern-a", inner)
	innerKeyB := keyFor("inner-pattern-b", inner)

	outerTile, ok := cache.getOrAllocate(outerKey, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	innerTileA, ok := cache.getOrAllocate(innerKeyA, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate first inner-scope Pattern tile")
	}
	innerTileB, ok := cache.getOrAllocate(innerKeyB, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate second inner-scope Pattern tile")
	}

	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	innerPatternA := &svgPattern{
		lastContextTile: innerTileA, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	innerPatternB := &svgPattern{
		lastContextTile: innerTileB, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		outerPattern: {}, innerPatternA: {}, innerPatternB: {},
	}

	if got, want := budget.usedPixels, int64(12); got != want {
		t.Fatalf("reserved pixels before inner exit = %d, want %d", got, want)
	}
	cache.invalidateBackgroundFrame(inner)

	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile {
		t.Fatalf("inner-scope invalidation did not preserve the outer cache entry: entries=%d", len(cache.entries))
	}
	if cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner-scope invalidation retained incorrect pixel reservations: cache=%d budget=%d, want 4",
			cache.pixels, budget.usedPixels)
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner-scope invalidation cleared or changed the outer Pattern fast path")
	}
	for name, pattern := range map[string]*svgPattern{
		"first inner": innerPatternA,
		"second inner": innerPatternB,
	} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Fatalf("%s Pattern retained an exited Background scope or tile", name)
		}
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner exit = %d, want 1", len(cache.fastPatterns))
	}
	if _, ok := cache.fastPatterns[outerPattern]; !ok {
		t.Fatal("outer Pattern fast-path owner was removed with the inner owners")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("render close leaked Pattern cache state: budget=%d cache=%p entries=%d owners=%d pixels=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || outerPattern.lastContextBackground != nil {
		t.Fatal("render close left the outer Pattern fast path retaining a released tile")
	}
}

// Source: pattern_context_cache_panic_generation_transition_test.go
func TestPatternCacheReclaimsStaleGenerationWhenBuildPanicsAfterAdvance(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 5,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	oldKey := patternContextKey{
		definitionID: "panic-generation-owner",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(oldKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 120, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build original-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	panicKey := patternContextKey{
		definitionID: "panic-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	func() {
		defer func() {
			if recovered := recover(); recovered != "injected nested render panic" {
				t.Fatalf("recovered panic = %v, want injected nested render panic", recovered)
			}
		}()
		cache.getOrBuild(panicKey, bounds, budget, func(dst *image.RGBA) error {
			dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
			frame.generation++
			panic("injected nested render panic")
		})
	}()

	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("panic unwind retained stale cache resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("panic unwind retained the obsolete Pattern fast path")
	}

	currentKey := panicKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry failed after panic unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_panic_test.go
func TestPatternContextCacheBuilderPanicReleasesReservationAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 7, 5)

	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("builder panic was unexpectedly swallowed")
			}
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated renderer panic")
		})
	}()

	if budget.usedPixels != 0 {
		t.Fatalf("builder panic leaked %d temporary pixels", budget.usedPixels)
	}
	if cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("builder panic published partial cache state: pixels=%d entries=%d",
			cache.pixels, len(cache.entries))
	}

	want := color.RGBA{R: 17, G: 34, B: 51, A: 255}
	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(3, 2, want)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("same key could not be retried after builder panic")
	}
	if got := tile.RGBAAt(3, 2); got != want {
		t.Fatalf("retry tile pixel = %#v, want %#v", got, want)
	}
	if budget.usedPixels != 35 || cache.pixels != 35 || len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting = budget:%d cache:%d entries:%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels after retry", budget.usedPixels)
	}
}

// Source: pattern_context_cache_reuse_test.go
func TestPatternContextCacheCloseIsIdempotentAndReusable(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	firstKey := patternContextKey{definitionID: "first-cache-generation"}
	secondKey := patternContextKey{definitionID: "second-cache-generation"}
	bounds := image.Rect(0, 0, 3, 2)

	firstPixel := color.RGBA{R: 210, A: 255}
	first, ok := cache.getOrBuild(firstKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(1, 1, firstPixel)
		return nil
	})
	if !ok || first == nil {
		t.Fatal("initial cache generation failed to build")
	}
	if budget.usedPixels != 6 || cache.pixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("initial accounting: budget=%d cache=%d entries=%d; want 6/6/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 ||
		cache.buildingDefinitions != nil {
		t.Fatalf("first close retained cache state: budget=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	// Repeated close must not invoke any old reservation release twice.
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated close changed released pixel budget to %d", budget.usedPixels)
	}

	secondPixel := color.RGBA{G: 190, A: 255}
	second, ok := cache.getOrBuild(secondKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 0, secondPixel)
		return nil
	})
	if !ok || second == nil || second == first {
		t.Fatalf("same cache object did not start an independent generation: tile=%p ok=%v", second, ok)
	}
	if got := second.RGBAAt(2, 0); got != secondPixel {
		t.Fatalf("reused cache content = %#v, want %#v", got, secondPixel)
	}
	if budget.usedPixels != 6 || cache.pixels != 6 ||
		len(cache.entries) != 1 {
		t.Fatalf("reused generation accounting: budget=%d cache=%d entries=%d; want 6/6/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("final close leaked reused generation: budget=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_stale_ancestor_key_child_scope_test.go
func TestPatternCacheRejectsStaleAncestorKeyAndReclaimsItWhileChildIsActive(t *testing.T) {
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 3}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "stale-ancestor-key-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	tile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || tile == nil {
		t.Fatal("build initial ancestor cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	ancestor.generation++
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}
	budget.background = child
	if got, ok := cache.getOrBuild(key, bounds, budget, nil); ok || got != nil {
		t.Fatalf("stale ancestor key under child returned tile=%p ok=%t", got, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache was retained: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path was retained")
	}
	cache.close()
}

// Source: pattern_context_cache_stale_generation_hit_test.go
func TestPatternCacheRejectsCacheHitAfterBackgroundGenerationChanges(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-changes-before-cache-hit",
		background: frame, backgroundGeneration: frame.generation,
	}

	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// The key can become stale after it is created but before the cache is
	// queried. A cache hit must not bypass the generation check performed
	// after a newly built tile.
	frame.generation++
	if tile, ok := cache.getOrBuild(oldKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("stale cache lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale generation survived lookup: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale generation fast path survived cache lookup")
	}

	currentKey := oldKey
	currentKey.backgroundGeneration = frame.generation
	currentTile, ok := cache.getOrAllocate(currentKey, bounds, budget)
	if !ok || currentTile == nil || currentTile == oldTile {
		t.Fatal("current-generation cache allocation did not recover")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("current-generation accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_static_definition_teardown_order_test.go
func TestPatternDefinitionReleasePrecedesCacheAndBackgroundTeardown(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: &backgroundContext{mode: enableBackgroundAccumulate, value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true}},
	}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: false})
	parent := budget.background
	staticNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "static-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}}}
	contextualNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "contextual-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"}}}}
	root := &svgNode{name: "svg", children: []*svgNode{staticNode, contextualNode}}
	ids := map[string]*svgNode{
		"static-release-order": staticNode,
		"contextual-release-order": contextualNode,
	}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	static := patterns["static-release-order"]
	contextual := patterns["contextual-release-order"]
	if static == nil || static.tile == nil || contextual == nil || !contextual.contextual {
		releasePatterns()
		restore()
		t.Fatal("expected one allocated static tile and one contextual Pattern")
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	if tile := contextual.contextualTile(bounds, identity()); tile == nil {
		releasePatterns()
		restore()
		t.Fatal("failed to build contextual Pattern tile")
	}
	cache := budget.patternContextCacheForRender()
	if budget.usedPixels == 0 || len(cache.entries) == 0 {
		releasePatterns()
		budget.closePatternContextCache()
		restore()
		t.Fatal("expected both static and contextual temporary allocations")
	}

	// renderTree's LIFO defers release the static definitions before closing
	// the contextual cache, then restore the root Background scope.
	releasePatterns()
	staticPixels := int64(static.tile.Bounds().Dx() * static.tile.Bounds().Dy())
	contextualPixels := int64(contextual.lastContextTile.Bounds().Dx() * contextual.lastContextTile.Bounds().Dy())
	if static.tile == nil || budget.usedPixels != staticPixels+contextualPixels {
		t.Fatalf("static Pattern ownership/accounting changed unexpectedly: tile=%v reserved=%d want=%d", static.tile != nil, budget.usedPixels, staticPixels+contextualPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != staticPixels ||
		contextual.lastContextTile != nil || contextual.lastContextCache != nil {
		t.Fatalf("cache teardown did not isolate contextual resources: cache=%p reserved=%d want=%d", budget.patternContexts, budget.usedPixels, staticPixels)
	}
	restore()
	if budget.background != parent || budget.usedPixels != staticPixels {
		t.Fatalf("root scope restore released unrelated static tile or leaked frame: frame=%p reserved=%d wantFrame=%p reserved=%d", budget.background, budget.usedPixels, parent, staticPixels)
	}
	// buildPatterns owns static tile reservations; its release closure is safe
	// to invoke again because each allocation release is one-shot.
	releasePatterns()
	if budget.usedPixels != 0 {
		t.Fatalf("releasing static definitions retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_cache_success_generation_transition_test.go
func TestPatternContextCacheRejectsSuccessfulBuildAcrossBackgroundGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 32, G: 16, B: 8, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}

	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial Background-generation tile build failed")
	}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 160, B: 40, A: 255})
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		budget.accumulateBackgroundSurface(contribution, 1)
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	}); ok || tile != nil {
		t.Fatalf("build spanning two Background generations was published: tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("accumulated Background pixel = %#v", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale cache resources survived successful mixed-generation build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !equalBytes(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the current Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("retried tile pixel = %#v, want latest accumulated Background", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_successful_second_generation_transition_test.go
func TestPatternCacheReclaimsPublishedGenerationWhenSuccessfulBuildAdvancesAgain(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 2,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-build-second-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 20, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial generation-two Pattern tile build failed")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	secondKey := key
	secondKey.definitionID = "builder-advances-generation"
	if tile, ok := cache.getOrBuild(secondKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
		frame.generation++
		return nil
	}); ok || tile != nil {
		t.Fatalf("cross-generation successful build published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("generation-two entries survived generation-three transition: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("generation-two Pattern fast path survived generation-three transition")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry with current Background generation failed")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked cache resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_suspended_ancestor_test.go
func TestPatternCacheRejectsSuspendedAncestorKeyWithoutEviction(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	ownerKey := patternContextKey{
		definitionID: "suspended-ancestor-frame",
		background: owner, backgroundGeneration: owner.generation,
	}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: ownerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	restoreNested := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	nested := budget.background
	if nested == owner || activeBackgroundFrame(budget) != nested {
		t.Fatal("nested Background scope did not become the active frame")
	}

	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("suspended ancestor lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 1 || cache.entries[ownerKey].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatal("rejecting a suspended ancestor key evicted its still-live cache entry")
	}
	if pattern.lastContextTile != ownerTile || !pattern.lastContextValid ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner ||
		pattern.lastContextBackgroundGeneration != owner.generation ||
		len(cache.fastPatterns) != 1 {
		t.Fatal("rejecting a suspended ancestor key cleared its reusable fast path")
	}

	restoreNested()
	if budget.background != owner || activeBackgroundFrame(budget) != owner {
		t.Fatal("nested Background scope did not restore the owner frame")
	}
	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); !ok || tile != ownerTile {
		t.Fatal("owner Pattern tile was not reusable after nested scope exit")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d fast=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: pattern_context_cache_test.go
func TestPatternContextKeyPreservesExactTargetContext(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportOriginX: 1.25, viewportOriginY: -2.5,
		viewportWidth: 320, viewportHeight: 240,
	}
	bounds := floatBounds{minX: 10.125, minY: 20.25, maxX: 40.5, maxY: 60.75, valid: true}
	transform := matrix{a: 2, b: .25, c: -.5, d: 3, e: 4, f: 5}
	key, ok := newPatternContextKey("pattern-a", bounds, transform, budget, 1.5, 1.5)
	if !ok {
		t.Fatal("valid target context rejected")
	}
	same, ok := newPatternContextKey("pattern-a", bounds, transform, budget, 1.5, 1.5)
	if !ok || same != key {
		t.Fatal("identical target context did not produce a stable key")
	}
	changed := bounds
	changed.minX += .0001
	other, ok := newPatternContextKey("pattern-a", changed, transform, budget, 1.5, 1.5)
	if !ok || other == key {
		t.Fatal("fractional target-bound change aliased the cache key")
	}
	other, ok = newPatternContextKey("pattern-b", bounds, transform, budget, 1.5, 1.5)
	if !ok || other == key {
		t.Fatal("different pattern definition aliased the cache key")
	}
}

func TestPatternContextCacheReusesAndReleasesTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "pattern-a"}
	first, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 4), budget)
	if !ok || first == nil {
		t.Fatal("failed to allocate contextual tile")
	}
	first.Set(2, 1, color.Black)
	second, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 4), budget)
	if !ok || second != first || color.RGBAModel.Convert(second.At(2, 1)) != (color.RGBA{A: 255}) {
		t.Fatal("cache did not reuse the original tile")
	}
	if budget.usedPixels != 32 || cache.pixels != 32 {
		t.Fatalf("allocated pixels = budget:%d cache:%d, want 32 each", budget.usedPixels, cache.pixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close did not release resources: budget=%d cache=%d entries=%d", budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

func TestPatternContextCacheEnforcesEntryAndPixelBudgets(t *testing.T) {
	t.Run("aggregate pixels", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := &patternContextCache{}
		if _, ok := cache.getOrAllocate(patternContextKey{definitionID: "one"}, image.Rect(0, 0, maxPatternContextCachePixels, 1), budget); !ok {
			t.Fatal("allocation at exact pixel limit rejected")
		}
		if _, ok := cache.getOrAllocate(patternContextKey{definitionID: "two"}, image.Rect(0, 0, 1, 1), budget); ok {
			t.Fatal("allocation beyond aggregate pixel limit accepted")
		}
		cache.close()
		if budget.usedPixels != 0 {
			t.Fatalf("budget after close = %d, want 0", budget.usedPixels)
		}
	})
	t.Run("entry count", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := &patternContextCache{}
		for i := 0; i < maxPatternContextCacheEntries; i++ {
			key := patternContextKey{values: [16]uint64{uint64(i + 1)}}
			if _, ok := cache.getOrAllocate(key, image.Rect(0, 0, 1, 1), budget); !ok {
				t.Fatalf("entry %d unexpectedly rejected", i)
			}
		}
		if _, ok := cache.getOrAllocate(patternContextKey{values: [16]uint64{999}}, image.Rect(0, 0, 1, 1), budget); ok {
			t.Fatal("entry beyond cache limit accepted")
		}
		cache.close()
	})
	t.Run("invalid rectangle", func(t *testing.T) {
		cache := &patternContextCache{}
		if _, ok := cache.getOrAllocate(patternContextKey{}, image.Rectangle{Min: image.Pt(4, 0), Max: image.Pt(3, 1)}, &temporarySurfaceBudget{}); ok {
			t.Fatal("negative-width rectangle accepted")
		}
	})
}

func TestPatternContextCacheRejectsMismatchedBoundsForSameKey(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "same-key"}
	first, ok := cache.getOrAllocate(key, image.Rect(0, 0, 4, 4), budget)
	if !ok || first == nil {
		t.Fatal("initial allocation failed")
	}
	if tile, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 2), budget); ok || tile != nil {
		t.Fatal("same key with different dimensions reused an incompatible tile")
	}
	if budget.usedPixels != 16 || cache.pixels != 16 {
		t.Fatalf("mismatched lookup changed allocation: budget=%d cache=%d", budget.usedPixels, cache.pixels)
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after close = %d, want 0", budget.usedPixels)
	}
}

func TestPatternContextKeyIncludesEveryTargetInput(t *testing.T) {
	baseBudget := &temporarySurfaceBudget{
		viewportOriginX: 2.5, viewportOriginY: -3.25,
		viewportWidth: 320, viewportHeight: 240,
	}
	baseBounds := floatBounds{minX: 1.25, minY: 2.5, maxX: 30.75, maxY: 40.125, valid: true}
	baseTransform := matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7, f: -9}
	base, ok := newPatternContextKey("pattern", baseBounds, baseTransform, baseBudget, 1.25, 2.5)
	if !ok {
		t.Fatal("base target context rejected")
	}

	tests := []struct {
		name string
		bounds floatBounds
		transform matrix
		budget *temporarySurfaceBudget
		scaleX, scaleY float64
	}{
		{name: "min x", bounds: floatBounds{minX: 1.5, minY: 2.5, maxX: 30.75, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "min y", bounds: floatBounds{minX: 1.25, minY: 2.75, maxX: 30.75, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "max x", bounds: floatBounds{minX: 1.25, minY: 2.5, maxX: 31, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "max y", bounds: floatBounds{minX: 1.25, minY: 2.5, maxX: 30.75, maxY: 40.5, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix a", bounds: baseBounds, transform: matrix{a: 1.75, b: 0.25, c: -0.5, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix b", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.5, c: -0.5, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix c", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.75, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix d", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2.25, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix e", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7.5, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix f", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7, f: -9.5}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport origin x", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.75, viewportOriginY: -3.25, viewportWidth: 320, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport origin y", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.5, viewportWidth: 320, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport width", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.25, viewportWidth: 321, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport height", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.25, viewportWidth: 320, viewportHeight: 241}, scaleX: 1.25, scaleY: 2.5},
		{name: "scale x", bounds: baseBounds, transform: baseTransform, budget: baseBudget, scaleX: 1.5, scaleY: 2.5},
		{name: "scale y", bounds: baseBounds, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("pattern", tt.bounds, tt.transform, tt.budget, tt.scaleX, tt.scaleY)
			if !ok {
				t.Fatal("modified target context rejected")
			}
			if got == base {
				t.Fatal("changed target input did not change cache key")
			}
		})
	}
}

func TestPatternContextKeyRejectsOverflowingTargetDimensions(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 100}
	transform := identity()
	tests := []struct {
		name string
		bounds floatBounds
	}{
		{
			name: "width overflow",
			bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true},
		},
		{
			name: "height overflow",
			bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if _, ok := newPatternContextKey("pattern", tt.bounds, transform, budget, 1, 1); ok {
				t.Fatal("overflowing target dimension accepted into cache key")
			}
		})
	}
}

func TestPatternContentTransformRejectsOverflowingTargetDimensions(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	tests := []struct {
		name   string
		bounds floatBounds
	}{
		{
			name:   "width overflow",
			bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true},
		},
		{
			name:   "height overflow",
			bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if _, ok := pattern.contentTransformForTarget(tt.bounds, identity()); ok {
				t.Fatal("overflowing target dimension accepted for objectBoundingBox content")
			}
		})
	}
}

func TestPatternContextCacheBuildPublishesOnlyCompletedTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "transactional"}
	bounds := image.Rect(0, 0, 6, 5)

	t.Run("failed builder releases reservation and remains retryable", func(t *testing.T) {
		calls := 0
		if tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			tile.Set(1, 1, color.RGBA{R: 255, A: 255})
			return ErrDocumentTooComplex
		}); ok || tile != nil {
			t.Fatal("failed contextual build was published")
		}
		if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
			t.Fatalf("failed build leaked cache state: budget=%d pixels=%d entries=%d", budget.usedPixels, cache.pixels, len(cache.entries))
		}
		tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			tile.Set(2, 2, color.RGBA{G: 255, A: 255})
			return nil
		})
		if !ok || tile == nil || calls != 2 {
			t.Fatalf("retry after failed build: tile=%v ok=%v calls=%d", tile, ok, calls)
		}
		if got := tile.RGBAAt(2, 2); got.G != 255 || got.A != 255 {
			t.Fatalf("completed tile content missing: %#v", got)
		}
		// The failed builder wrote an opaque red pixel before returning an
		// error. That unpublished partial content must not survive into the
		// successful retry, even if the allocator reuses the same storage.
		if got := tile.RGBAAt(1, 1); got != (color.RGBA{}) {
			t.Fatalf("failed builder's partial pixel leaked into retried tile: %#v", got)
		}
	})

	t.Run("cached tile is not rebuilt", func(t *testing.T) {
		calls := 0
		first, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			return nil
		})
		if !ok {
			t.Fatal("initial cache lookup failed")
		}
		second, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			calls++
			return nil
		})
		if !ok || second != first || calls != 0 {
			t.Fatalf("cache hit rebuilt tile: same=%v calls=%d", second == first, calls)
		}
	})
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}

func TestPatternContextCacheRejectsFailedBuilderWithoutConsumingEntryLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	for i := 0; i < maxPatternContextCacheEntries; i++ {
		key := patternContextKey{definitionID: "failed"}
		key.values[0] = uint64(i + 1)
		if _, ok := cache.getOrBuild(key, image.Rect(0, 0, 1, 1), budget, func(*image.RGBA) error {
			return ErrDocumentTooComplex
		}); ok {
			t.Fatalf("failed builder %d unexpectedly published", i)
		}
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed builds consumed bounded resources: entries=%d pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}
	key := patternContextKey{definitionID: "success"}
	if _, ok := cache.getOrBuild(key, image.Rect(0, 0, 1, 1), budget, func(*image.RGBA) error { return nil }); !ok {
		t.Fatal("failed builds consumed cache entry capacity")
	}
	cache.close()
}

func TestTemporarySurfaceBudgetOwnsPatternContextCacheLifecycle(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	second := budget.patternContextCacheForRender()
	if first == nil || second != first {
		t.Fatal("render operation did not reuse its Pattern context cache")
	}
	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "lifetime"}, image.Rect(0, 0, 3, 7), budget); !ok {
		t.Fatal("failed to allocate render-scoped contextual tile")
	}
	if budget.usedPixels != 21 {
		t.Fatalf("temporary pixel reservation = %d, want 21", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("render-scoped cache was not released: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
	// Closing is intentionally idempotent so all render exit paths can defer it.
	budget.closePatternContextCache()
}

func TestPatternContextRasterBoundsTransformsAndClipsTarget(t *testing.T) {
	clip := image.Rect(0, 0, 100, 80)
	bounds := floatBounds{minX: 10, minY: 20, maxX: 30, maxY: 40, valid: true}
	tests := []struct {
		name string
		transform matrix
		want image.Rectangle
	}{
		{name: "identity", transform: identity(), want: image.Rect(10, 20, 30, 40)},
		{name: "translation", transform: matrix{a: 1, d: 1, e: 5, f: -3}, want: image.Rect(15, 17, 35, 37)},
		{name: "rotation", transform: matrix{a: 0, b: 1, c: -1, d: 0, e: 60}, want: image.Rect(20, 10, 40, 30)},
		{name: "skew", transform: matrix{a: 1, b: .5, c: .25, d: 1}, want: image.Rect(15, 25, 40, 55)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternContextRasterBounds(bounds, tt.transform, clip)
			if tt.want.Empty() {
				if ok {
					t.Fatalf("unexpected visible region %v", got)
				}
				return
			}
			if !ok || got != tt.want {
				t.Fatalf("raster bounds = %v, %v; want %v", got, ok, tt.want)
			}
		})
	}
}

func TestPatternContextRasterBoundsRejectsInvalidAndOffCanvasTargets(t *testing.T) {
	clip := image.Rect(0, 0, 64, 64)
	valid := floatBounds{minX: 1, minY: 2, maxX: 8, maxY: 9, valid: true}
	if got, ok := patternContextRasterBounds(valid, matrix{a: math.NaN(), d: 1}, clip); ok {
		t.Fatalf("non-finite transform produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(valid, matrix{a: 1, d: 1, e: 1e300, f: 1e300}, clip); ok {
		t.Fatalf("off-canvas target produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(floatBounds{}, identity(), clip); ok {
		t.Fatalf("invalid geometry produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(valid, identity(), image.Rectangle{}); ok {
		t.Fatalf("empty clip produced bounds %v", got)
	}
}

func TestPatternContextRasterBoundsClampsBeforeIntegerConversion(t *testing.T) {
	clip := image.Rect(-20, -10, 30, 40)
	bounds := floatBounds{minX: -1e300, minY: -1e300, maxX: 1e300, maxY: 1e300, valid: true}
	got, ok := patternContextRasterBounds(bounds, identity(), clip)
	if !ok || got != clip {
		t.Fatalf("clamped raster bounds = %v, %v; want %v", got, ok, clip)
	}
}

func TestPatternContextRasterBoundsPreservesNonZeroClipOrigin(t *testing.T) {
	clip := image.Rect(40, -30, 140, 70)
	bounds := floatBounds{minX: 1.25, minY: 2.5, maxX: 8.75, maxY: 9.125, valid: true}
	target := matrix{a: 2, b: .25, c: -.5, d: 1.5, e: 38, f: -35}
	want := image.Rect(40, -31, 55, -19)
	got, ok := patternContextRasterBounds(bounds, target, clip)
	if !ok || got != want {
		t.Fatalf("raster bounds = %v, %v; want %v", got, ok, want)
	}
}

func TestContextualPatternTileIsMemoizedForActiveTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(),
		contextual: true, definitionID: "contextual",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatalf("contextual tile build failed: error=%v errorGeneration=%d failureGeneration=%d viewport=(%g,%g @ %g,%g) usedPixels=%d",
			budget.patternContextFailureErr, budget.patternContextFailureErrGeneration,
			budget.patternContextFailureGeneration, budget.viewportWidth, budget.viewportHeight,
			budget.viewportOriginX, budget.viewportOriginY, budget.usedPixels)
	}
	second := pattern.contextualTile(bounds, identity())
	if second != first {
		t.Fatal("identical active target did not reuse the memoized tile")
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 {
		t.Fatalf("context cache entries = %v, want exactly one", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after cache close = %d, want 0", budget.usedPixels)
	}
}

func TestContextualPatternRenderFailureReleasesReservation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(),
		contextual: true, definitionID: "broken",
		// A namespace-less synthetic foreignObject is rejected by renderNode,
		// producing a real child-render error rather than a valid, non-painted
		// rectangle (negative SVG dimensions are simply not rendered).
		content: []*svgNode{{name: "foreignObject", attrs: map[string]string{}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("invalid child geometry unexpectedly produced a contextual tile")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build leaked %d temporary pixels", budget.usedPixels)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("failed build polluted cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	budget.closePatternContextCache()
}

func TestContextualPatternBudgetExhaustionDoesNotCachePartialTile(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 8}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(),
		contextual: true, definitionID: "over-budget",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("budget failure polluted cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	budget.usedPixels = 0
	budget.closePatternContextCache()
}


func TestContextualPatternBudgetExhaustionCanRetrySameTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 8}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), // SVG Pattern transform defaults to the identity matrix.
		contextual: true, definitionID: "retry-after-budget",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("budget failure published a partial cache entry: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextValid || pattern.lastContextTile != nil {
		t.Fatal("budget failure was memoized as a successful active context")
	}

	// Simulate another temporary surface being released within the same render.
	budget.usedPixels = 0
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		cache := budget.patternContexts
		cacheEntries, cachePixels := 0, 0
		if cache != nil {
			cacheEntries, cachePixels = len(cache.entries), cache.pixels
		}
		t.Fatalf("same target could not be retried after temporary capacity became available: transform=%#v, failure=%v, failureGeneration=%d, errorGeneration=%d, usedPixels=%d, cacheEntries=%d, cachePixels=%d",
			pattern.transform, budget.patternContextFailureErr,
			budget.patternContextFailureGeneration, budget.patternContextFailureErrGeneration,
			budget.usedPixels, cacheEntries, cachePixels)
	}
	if got := tile.RGBAAt(0, 0); got.R != 255 || got.A != 255 {
		t.Fatalf("retried contextual tile has unexpected content: %#v", got)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful retry was not published exactly once: cache=%v", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels after retry", budget.usedPixels)
	}
}


func TestPatternContextCachePreservesNonZeroRasterOrigin(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "offset-raster"}
	bounds := image.Rect(40, -30, 44, -27)

	first, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		if tile.Bounds() != bounds {
			t.Fatalf("builder bounds = %v, want %v", tile.Bounds(), bounds)
		}
		tile.Set(bounds.Min.X, bounds.Min.Y, color.RGBA{R: 255, A: 255})
		tile.Set(bounds.Max.X-1, bounds.Max.Y-1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || first == nil {
		t.Fatal("failed to build tile with a non-zero raster origin")
	}
	if first.Bounds() != bounds {
		t.Fatalf("cached tile bounds = %v, want %v", first.Bounds(), bounds)
	}
	if got := first.RGBAAt(bounds.Min.X, bounds.Min.Y); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("top-left offset pixel = %#v", got)
	}
	if got := first.RGBAAt(bounds.Max.X-1, bounds.Max.Y-1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("bottom-right offset pixel = %#v", got)
	}

	second, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("cache hit unexpectedly rebuilt the offset tile")
		return nil
	})
	if !ok || second != first {
		t.Fatal("identical offset raster context did not reuse its tile")
	}

	mismatchedOrigin := image.Rect(41, -30, 45, -27)
	if tile, ok := cache.getOrBuild(key, mismatchedOrigin, budget, nil); ok || tile != nil {
		t.Fatal("same-sized raster with a different origin reused an incompatible tile")
	}
	if cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("offset cache lookup changed accounting: entries=%d cache pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing offset cache leaked resources: entries=%d cache pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}
}


func TestPatternContentTransformForRasterAccountsForOffsetOrigin(t *testing.T) {
	target := matrix{a: 2, b: 0.5, c: -0.25, d: 3, e: 100, f: -40}
	raster := image.Rect(30, -12, 80, 48)
	bounds := floatBounds{minX: 4, minY: 5, maxX: 14, maxY: 15, valid: true}

	tests := []struct {
		name         string
		contentUnits string
		point        [2]float64
		want         [2]float64
	}{
		{
			name:         "user space content",
			contentUnits: "userSpaceOnUse",
			point:        [2]float64{4, 5},
			// target*(4,5) = (106.75,-23); subtract raster.Min.
			want: [2]float64{76.75, -11},
		},
		{
			name:         "object bounding box content",
			contentUnits: "objectBoundingBox",
			point:        [2]float64{0.5, 0.5},
			// bounds maps (0.5,0.5) to (9,10), then target to
			// (115.5,-5.5); subtract raster.Min.
			want: [2]float64{85.5, 6.5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := &svgPattern{contentUnits: tt.contentUnits}
			transform, ok := pattern.contentTransformForRaster(bounds, target, raster)
			if !ok {
				t.Fatal("content transform rejected valid offset raster")
			}
			gotX, gotY := transform.point(tt.point[0], tt.point[1])
			if math.Abs(gotX-tt.want[0]) > 1e-9 || math.Abs(gotY-tt.want[1]) > 1e-9 {
				t.Fatalf("offset raster mapping = (%g,%g), want (%g,%g)", gotX, gotY, tt.want[0], tt.want[1])
			}
		})
	}
}

func TestPatternContentTransformForRasterRejectsEmptyRasterAndOverflow(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 3, valid: true}
	pattern := &svgPattern{contentUnits: "userSpaceOnUse"}
	if _, ok := pattern.contentTransformForRaster(bounds, identity(), image.Rectangle{}); ok {
		t.Fatal("empty raster bounds accepted")
	}
	overflowingPattern := &svgPattern{contentUnits: "objectBoundingBox"}
	if _, ok := overflowingPattern.contentTransformForRaster(bounds, matrix{a: math.MaxFloat64, d: 1}, image.Rect(-1, 0, 2, 3)); ok {
		t.Fatal("overflowing object-bounds transform accepted")
	}
}


func TestContextualPatternAffineBudgetFailureCanRetrySameTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 32, viewportHeight: 24,
		usedPixels: maxTemporarySurfacePixels - 8,
	}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), // SVG Pattern transform defaults to the identity matrix.
		contextual: true, definitionID: "affine-retry",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.5", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 2, minY: 3, maxX: 10, maxY: 7, valid: true}
	target := matrix{a: 1, b: 0.25, c: 0.5, d: 1, e: 6, f: 9}

	if tile := pattern.contextualTile(bounds, target); tile != nil {
		t.Fatal("affine contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected affine allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("failed affine build left published cache state: %#v", cache)
	}
	if pattern.lastContextValid || pattern.lastContextTile != nil {
		t.Fatal("failed affine build was memoized as a completed contextual tile")
	}

	// Release the competing temporary surface, then retry with exactly the
	// same target bounds and affine matrix in the same render scope.
	budget.usedPixels = 0
	tile := pattern.contextualTile(bounds, target)
	if tile == nil {
		t.Fatal("same affine target could not be retried after budget became available")
	}
	if got := tile.RGBAAt(8, 12); got.R < 240 || got.A < 240 {
		t.Fatalf("retried affine tile has unexpected content at mapped content origin: %#v", got)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful affine retry was not published exactly once: %#v", cache)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != tile {
		t.Fatal("successful affine retry did not publish its fast-path context")
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing affine retry cache leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternCacheSeparatesTargetBoundsAndCTM(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 64, viewportHeight: 64}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), // Match the SVG initial value for patternTransform.
		contextual: true, definitionID: "same-definition-different-targets",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	boundsA := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	boundsB := floatBounds{minX: 0, minY: 0, maxX: 12, maxY: 4, valid: true}

	first := pattern.contextualTile(boundsA, identity())
	if first == nil {
		t.Fatal("initial target context failed to build")
	}
	if got := first.RGBAAt(7, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("first target content missing at expected pixel: %#v", got)
	}
	if got := first.RGBAAt(9, 2); got.A != 0 {
		t.Fatalf("first target content unexpectedly exceeded its mapped width: %#v", got)
	}

	// Same Pattern definition and CTM, but different object bounds must
	// rasterize the objectBoundingBox content at a different tile extent.
	second := pattern.contextualTile(boundsB, identity())
	if second == nil || second == first {
		t.Fatal("different target bounds reused the first contextual tile")
	}
	if got := second.RGBAAt(9, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("second target content did not reflect its wider object bounds: %#v", got)
	}

	// Keep the geometry bounds fixed while changing the target CTM. Even
	// though this fixture's tile-local content is unchanged, its exact render
	// context must not alias the prior cache entry.
	third := pattern.contextualTile(boundsB, matrix{a: 1, d: 1, e: 3, f: -2})
	if third == nil || third == second {
		t.Fatal("different target CTM reused an incompatible contextual cache entry")
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 3 {
		t.Fatalf("context cache entries = %v, want three distinct target contexts", cache)
	}

	// Repeating each exact context must hit its own entry, not the most recent
	// tile merely because the Pattern object has a single-entry fast path.
	if got := pattern.contextualTile(boundsA, identity()); got != first {
		t.Fatal("returning to first target context did not reuse its own cached tile")
	}
	if got := pattern.contextualTile(boundsB, identity()); got != second {
		t.Fatal("returning to second target context did not reuse its own cached tile")
	}
	if got := pattern.contextualTile(boundsB, matrix{a: 1, d: 1, e: 3, f: -2}); got != third {
		t.Fatal("returning to transformed target context did not reuse its own cached tile")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing target-context cache leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextCacheFailurePreservesOtherCompletedEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	goodKey := patternContextKey{definitionID: "completed-before-failure"}
	failedKey := patternContextKey{definitionID: "independent-failure"}
	bounds := image.Rect(0, 0, 4, 3)
	want := color.RGBA{R: 90, G: 40, B: 10, A: 255}

	completed, ok := cache.getOrBuild(goodKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(1, 1, want)
		return nil
	})
	if !ok || completed == nil {
		t.Fatal("initial completed entry failed to build")
	}
	if budget.usedPixels != 12 || cache.pixels != 12 {
		t.Fatalf("initial accounting: budget=%d cache=%d, want 12 each", budget.usedPixels, cache.pixels)
	}

	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 1, color.RGBA{B: 255, A: 255})
		return ErrDocumentTooComplex
	}); ok || tile != nil {
		t.Fatal("independent failed entry was published")
	}
	if len(cache.entries) != 1 || cache.entries[goodKey].tile != completed ||
		cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("failed build disturbed completed entry or accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := completed.RGBAAt(1, 1); got != want {
		t.Fatalf("previous completed tile changed after independent failure: got %#v want %#v", got, want)
	}

	calls := 0
	retried, ok := cache.getOrBuild(failedKey, bounds, budget, func(tile *image.RGBA) error {
		calls++
		tile.SetRGBA(2, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil || calls != 1 {
		t.Fatalf("independent failed key retry: tile=%v ok=%v calls=%d", retried, ok, calls)
	}
	if got := retried.RGBAAt(2, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retried tile pixel = %#v", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 24 || budget.usedPixels != 24 {
		t.Fatalf("post-retry accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close failed to release mixed success/failure lifecycle: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheBuilderPanicReleasesReservationAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-then-retry"}
	bounds := image.Rect(0, 0, 5, 4)

	func() {
		defer func() {
			if recovered := recover(); recovered != "pattern builder panic" {
				t.Fatalf("builder panic = %v, want %q", recovered, "pattern builder panic")
			}
		}()
		cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			tile.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
			panic("pattern builder panic")
		})
	}()

	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("panic leaked cache reservation or publication: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	retried, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 2, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("cache could not retry same key after builder panic")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("panicking builder's partial pixel leaked into retry: %#v", got)
	}
	if got := retried.RGBAAt(2, 2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retried tile content = %#v, want opaque green", got)
	}
	if budget.usedPixels != 20 || cache.pixels != 20 ||
		len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("cache close after panic/retry leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheEntryLimitPreservesCompletedTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	keys := make([]patternContextKey, maxPatternContextCacheEntries)

	for i := range keys {
		keys[i] = patternContextKey{values: [16]uint64{uint64(i + 1)}}
		want := color.RGBA{R: uint8(i + 1), G: 40, B: 80, A: 255}
		tile, ok := cache.getOrBuild(keys[i], bounds, budget, func(dst *image.RGBA) error {
			dst.SetRGBA(0, 0, want)
			return nil
		})
		if !ok || tile == nil {
			t.Fatalf("entry %d failed before reaching configured limit", i)
		}
	}

	if len(cache.entries) != maxPatternContextCacheEntries ||
		cache.pixels != maxPatternContextCacheEntries*4 ||
		budget.usedPixels != maxPatternContextCacheEntries*4 {
		t.Fatalf("full-cache accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	extraKey := patternContextKey{values: [16]uint64{uint64(maxPatternContextCacheEntries + 1)}}
	if tile, ok := cache.getOrBuild(extraKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{A: 255})
		return nil
	}); ok || tile != nil {
		t.Fatal("cache admitted an entry beyond its configured limit")
	}

	for i, key := range keys {
		tile, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			t.Fatal("completed cache entry unexpectedly rebuilt")
			return nil
		})
		want := color.RGBA{R: uint8(i + 1), G: 40, B: 80, A: 255}
		if !ok || tile == nil || tile.RGBAAt(0, 0) != want {
			t.Fatalf("completed entry %d was evicted or modified: tile=%v ok=%v", i, tile, ok)
		}
	}

	if len(cache.entries) != maxPatternContextCacheEntries ||
		cache.pixels != maxPatternContextCacheEntries*4 ||
		budget.usedPixels != maxPatternContextCacheEntries*4 {
		t.Fatalf("rejected overflow changed cache ownership: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing saturated cache leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCachePixelLimitPreservesCompletedTile(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "pixel-budget-complete"}
	bounds := image.Rect(0, 0, maxPatternContextCachePixels, 1)
	want := color.RGBA{R: 25, G: 100, B: 175, A: 255}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, want)
		dst.SetRGBA(dst.Bounds().Max.X-1, 0, want)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("allocation at exact aggregate pixel limit rejected")
	}
	if cache.pixels != maxPatternContextCachePixels || budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("exact-limit accounting: cache=%d budget=%d", cache.pixels, budget.usedPixels)
	}

	extraKey := patternContextKey{definitionID: "pixel-budget-overflow"}
	if extra, ok := cache.getOrBuild(extraKey, image.Rect(0, 0, 1, 1), budget, nil); ok || extra != nil {
		t.Fatal("allocation beyond aggregate pixel limit accepted")
	}

	reused, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("completed tile unexpectedly rebuilt after pixel-budget rejection")
		return nil
	})
	if !ok || reused != tile || reused.RGBAAt(0, 0) != want ||
		reused.RGBAAt(bounds.Max.X-1, 0) != want {
		t.Fatalf("pixel-budget rejection disturbed completed tile: tile=%p reused=%p ok=%v", tile, reused, ok)
	}
	if len(cache.entries) != 1 || cache.pixels != maxPatternContextCachePixels ||
		budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("rejected allocation changed ownership: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing pixel-saturated cache leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextKeyIsolatesBackgroundSnapshotIdentityAndGeneration(t *testing.T) {
	bounds := floatBounds{minX: 1, minY: 2, maxX: 5, maxY: 6, valid: true}
	transform := identity()
	firstFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: firstFrame,
	}
	base, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok {
		t.Fatal("valid background snapshot context rejected")
	}

	otherFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget.background = otherFrame
	other, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || other == base {
		t.Fatal("distinct Background snapshot frame reused a contextual Pattern key")
	}

	budget.background = firstFrame
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(2, 2, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	updated, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || updated == base {
		t.Fatal("updated pixels in the same Background frame reused a stale contextual Pattern key")
	}

	// A disabled or unavailable nearest new scope must not inherit a more
	// distant ancestor's snapshot identity.
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true}
	unavailable := &backgroundContext{parent: ancestor, mode: enableBackgroundNew, available: false}
	budget.background = unavailable
	withoutBackground, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || withoutBackground.background != nil {
		t.Fatal("unavailable nearest Background scope exposed an ancestor snapshot in the cache key")
	}
}

// Source: pattern_context_cache_unavailable_scope_lifecycle_test.go
func TestPatternCacheReleasesUnavailableBackgroundScopeOnExit(t *testing.T) {
	frame := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	floatBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-lifecycle", floatBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != frame {
		t.Fatal("key did not retain unavailable Background scope identity")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("cache unavailable-scope Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("initial cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.invalidateBackgroundFrame(frame)
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("unavailable-scope exit retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable-scope exit retained a Pattern fast-path reference")
	}
	cache.close()
}

func TestPatternCacheCloseClearsFastPathBeforeUnavailableScopeUnwinds(t *testing.T) {
	frame := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "unavailable-scope-close-order",
		backgroundScope: frame,
	}
	tile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || tile == nil {
		t.Fatal("build Pattern tile in unavailable Background scope")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// Render teardown closes the render-scoped cache before deferred root
	// Background-scope restoration runs. The Pattern must not retain the
	// released tile during that interval.
	cache.close()
	if budget.background != frame {
		t.Fatal("closing Pattern cache unexpectedly changed the active Background scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("cache close left a Pattern fast path pointing at the released tile")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked unavailable-scope resources: entries=%d fast=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_unavailable_scope_transition_test.go
func TestPatternCacheRejectsBuildWhenUnavailableBackgroundScopeChanges(t *testing.T) {
	first := &backgroundContext{mode: enableBackgroundNew, available: false}
	second := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: first}
	cache := &patternContextCache{}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-transition", targetBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != first {
		t.Fatal("key did not capture the unavailable nearest Background scope")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, func(*image.RGBA) error {
		// Switch to another unavailable new scope. The active Background
		// snapshot remains nil, so only scope-identity validation detects it.
		budget.background = second
		return nil
	})
	if ok || tile != nil {
		t.Fatalf("cross-scope build returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cross-scope build leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
}

// Source: pattern_context_cycle_recovery_test.go
func TestContextualPatternCycleDoesNotBlockIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#a)"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("cyclic and independent contextual patterns should render safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("mutually recursive pattern unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern was blocked after recursive build: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent Pattern gap unexpectedly painted: %#v", got)
	}
}


func TestContextualPatternCycleGuardRejectsDifferentTargetBoundsAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		transform: identity(),
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "recursive-definition",
		// A parsed Pattern carries a fully computed content style. Keep the
		// hand-built fixture equivalent to that state: zero-value
		// fillOpacity/strokeOpacity mean transparent paint, not SVG defaults.
		contentStyle: svgStyle{fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render-scoped Pattern cache was not initialized")
	}
	if cache.buildingDefinitions == nil {
		cache.buildingDefinitions = make(map[string]bool)
	}
	// A recursive paint-server traversal can arrive with different object
	// bounds, so the guard must be keyed by definition rather than exact tile
	// context. Simulate the outer invocation already building this definition.
	cache.buildingDefinitions[pattern.definitionID] = true
	outerBounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	nestedBounds := floatBounds{minX: 10, minY: 0, maxX: 14, maxY: 4, valid: true}
	failureGeneration := budget.patternContextFailureGeneration
	if tile := pattern.contextualTile(nestedBounds, identity()); tile != nil {
		t.Fatal("same recursive definition with different target bounds bypassed the cycle guard")
	}
	if budget.patternContextFailureGeneration != failureGeneration {
		t.Fatal("transparent recursive paint sample changed the render-wide failure generation")
	}
	if !cache.buildingDefinitions[pattern.definitionID] {
		t.Fatal("rejected nested lookup cleared the outer invocation's cycle marker")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cycle rejection allocated or published a tile: entries=%d cachePixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Once the outer invocation unwinds, the same definition must be usable
	// again. Remove the simulated outer marker and retry a valid target.
	delete(cache.buildingDefinitions, pattern.definitionID)
	tile := pattern.contextualTile(outerBounds, identity())
	if tile == nil {
		t.Fatal("valid Pattern build remained blocked after recursive invocation unwound")
	}
	if got := tile.RGBAAt(0, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("retried Pattern tile content = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d budget=%d, want 1/16/16",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_deep_chain_recovery_test.go
func TestContextualPatternDeepAcyclicChainDoesNotBlockIndependentPattern(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 2
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4"><defs>`)
	for i := 0; i < chainLength; i++ {
		fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="url(#deep%d)"/></pattern>`, i, i+1)
	}
	fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="blue"/></pattern>`, chainLength)
	src.WriteString(`<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="0.25" height="1" fill="blue"/></pattern></defs>`)
	src.WriteString(`<rect x="0" y="0" width="4" height="4" fill="url(#deep0)"/><rect x="4" y="0" width="4" height="4" fill="url(#independent)"/></svg>`)

	img, err := Render([]byte(src.String()), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("deep acyclic contextual Pattern chain should fail closed without aborting the document: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("over-depth contextual Pattern chain unexpectedly painted at x=1: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent contextual Pattern was blocked by deep chain: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent contextual Pattern gap unexpectedly painted: %#v", got)
	}
}

// Source: pattern_context_depth_limit_test.go
func TestContextualPatternBuildDepthIsBounded(t *testing.T) {
	newPattern := func(budget *temporarySurfaceBudget) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), // SVG Pattern transform defaults to the identity matrix.
			contextual: true, definitionID: "depth-limit-pattern",
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "0.25", "height": "1", "fill": "blue",
			}}},
			budget: budget,
		}
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	t.Run("last permitted level", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		if cache.buildingDefinitions == nil {
			cache.buildingDefinitions = make(map[string]bool)
		}
		for i := 0; i < maxSVGReferenceDepth-1; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		tile := newPattern(budget).contextualTile(bounds, identity())
		if tile == nil {
			t.Fatal("Pattern at the final permitted nested level was rejected")
		}
		if cache.buildingDefinitions["depth-limit-pattern"] {
			t.Fatal("completed Pattern retained its active-build marker")
		}
		if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
			t.Fatalf("permitted-level accounting: entries=%d cachePixels=%d budget=%d",
				len(cache.entries), cache.pixels, budget.usedPixels)
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})

	t.Run("one beyond limit", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		if cache.buildingDefinitions == nil {
			cache.buildingDefinitions = make(map[string]bool)
		}
		for i := 0; i < maxSVGReferenceDepth; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		if tile := newPattern(budget).contextualTile(bounds, identity()); tile != nil {
			t.Fatal("Pattern beyond the nested build-depth limit was accepted")
		}
		if len(cache.buildingDefinitions) != maxSVGReferenceDepth {
			t.Fatalf("rejected build changed active ancestors: got %d, want %d",
				len(cache.buildingDefinitions), maxSVGReferenceDepth)
		}
		if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 || patternContextReleaseCount(cache) != 0 {
			t.Fatalf("depth rejection allocated or published resources: entries=%d cachePixels=%d budget=%d releases=%d",
				len(cache.entries), cache.pixels, budget.usedPixels, patternContextReleaseCount(cache))
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})

	t.Run("caller resource scopes at last permitted level", func(t *testing.T) {
		budget := &temporarySurfaceBudget{activeReferenceScopes: maxSVGReferenceDepth - 1}
		tile := newPattern(budget).contextualTile(bounds, identity())
		if tile == nil {
			t.Fatal("contextual Pattern was rejected with one reference slot remaining")
		}
		if budget.activeReferenceScopes != maxSVGReferenceDepth-1 {
			t.Fatalf("caller-owned reference scope count changed: got %d, want %d",
				budget.activeReferenceScopes, maxSVGReferenceDepth-1)
		}
		if cache := budget.patternContexts; cache == nil ||
			len(cache.buildingDefinitions) != 0 || len(cache.entries) != 1 {
			t.Fatalf("last-slot build did not cleanly publish its tile: cache=%+v", cache)
		}
		budget.closePatternContextCache()
		if budget.activeReferenceScopes != maxSVGReferenceDepth-1 || budget.usedPixels != 0 {
			t.Fatalf("cache close changed caller scope or retained pixels: scopes=%d pixels=%d",
				budget.activeReferenceScopes, budget.usedPixels)
		}
	})

	t.Run("caller resource scopes already at limit", func(t *testing.T) {
		budget := &temporarySurfaceBudget{activeReferenceScopes: maxSVGReferenceDepth}
		if tile := newPattern(budget).contextualTile(bounds, identity()); tile != nil {
			t.Fatal("contextual Pattern bypassed the caller's active reference-depth limit")
		}
		if budget.activeReferenceScopes != maxSVGReferenceDepth {
			t.Fatalf("rejected build changed caller-owned reference scopes: got %d, want %d",
				budget.activeReferenceScopes, maxSVGReferenceDepth)
		}
		if cache := budget.patternContexts; cache != nil &&
			(len(cache.buildingDefinitions) != 0 || len(cache.entries) != 0 || cache.pixels != 0 || patternContextReleaseCount(cache) != 0) {
			t.Fatalf("over-limit build retained Pattern cache state: definitions=%d entries=%d pixels=%d releases=%d",
				len(cache.buildingDefinitions), len(cache.entries), cache.pixels, patternContextReleaseCount(cache))
		}
		if budget.usedPixels != 0 {
			t.Fatalf("over-limit build reserved %d temporary pixels", budget.usedPixels)
		}
	})
}

// Source: pattern_context_failure_generation_retry_isolation_test.go
func TestPatternContextFailureGenerationDoesNotPoisonLaterBuilds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	broken := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-broken",
		content: []*svgNode{{name: "foreignObject"}},
		budget: budget,
	}
	if tile := broken.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("unsupported child unexpectedly produced a Pattern tile")
	}
	failedGeneration := budget.patternContextFailureGeneration
	if failedGeneration == 0 {
		t.Fatal("failed Pattern build did not advance the failure generation")
	}
	failedCache := budget.patternContextCacheForRender()
	if len(failedCache.entries) != 0 || failedCache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed Pattern tile was published or retained its reservation: entries=%d cachePixels=%d reserved=%d",
			len(failedCache.entries), failedCache.pixels, budget.usedPixels)
	}
	if len(failedCache.buildingDefinitions) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("failed Pattern tile retained active build scopes: definitions=%v referenceScopes=%d",
			failedCache.buildingDefinitions, budget.activeReferenceScopes)
	}

	// The counter is a snapshot token, not a sticky error flag. An unrelated
	// successful Pattern build must compare against its own starting value.
	healthy := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-healthy",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	healthyTile := healthy.contextualTile(bounds, identity())
	if healthyTile == nil {
		t.Fatal("an earlier unrelated failure poisoned a healthy Pattern build")
	}
	if got := color.NRGBAModel.Convert(healthyTile.At(0, 0)).(color.NRGBA); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("independent healthy Pattern tile pixel = %#v, want opaque green", got)
	}
	if len(failedCache.buildingDefinitions) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("healthy sibling build retained active scopes: definitions=%v referenceScopes=%d",
			failedCache.buildingDefinitions, budget.activeReferenceScopes)
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("healthy build changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	// Repair the original definition and retry it in the same render budget.
	// The non-zero historical counter must not make this retry fail either.
	cache := budget.patternContextCacheForRender()
	broken.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	retriedTile := broken.contextualTile(bounds, identity())
	if retriedTile == nil {
		t.Fatal("Pattern did not recover after repairing its failed content")
	}
	if got := color.NRGBAModel.Convert(retriedTile.At(0, 0)).(color.NRGBA); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("repaired Pattern retry pixel = %#v, want opaque blue", got)
	}
	if len(cache.buildingDefinitions) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("repaired Pattern retry retained active scopes: definitions=%v referenceScopes=%d",
			cache.buildingDefinitions, budget.activeReferenceScopes)
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("successful retry changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("post-retry cache accounting: entries=%d cache=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_key_test.go
func TestPatternContextKeyPreservesFractionalGeometryAndViewportInputs(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportOriginX: 3.25,
		viewportOriginY: -1.5,
		viewportWidth:   80.5,
		viewportHeight:  60.25,
	}
	bounds := floatBounds{
		minX: 0.125, minY: 0.25,
		maxX: 12.875, maxY: 9.75,
		valid: true,
	}
	target := matrix{a: 1.25, b: 0.125, c: -0.25, d: 0.875, e: 2.5, f: -3.75}

	base, ok := newPatternContextKey("fractional-pattern", bounds, target, budget, 2.5, 3.25)
	if !ok {
		t.Fatal("valid fractional Pattern context was rejected")
	}

	tests := []struct {
		name   string
		bounds floatBounds
		target matrix
		budget *temporarySurfaceBudget
		scaleX float64
		scaleY float64
	}{
		{
			name: "fractional minimum x",
			bounds: floatBounds{minX: math.Nextafter(bounds.minX, math.Inf(1)), minY: bounds.minY, maxX: bounds.maxX, maxY: bounds.maxY, valid: true},
			target: target, budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "fractional maximum y",
			bounds: floatBounds{minX: bounds.minX, minY: bounds.minY, maxX: bounds.maxX, maxY: math.Nextafter(bounds.maxY, math.Inf(1)), valid: true},
			target: target, budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "fractional target translation",
			bounds: bounds,
			target: matrix{a: target.a, b: target.b, c: target.c, d: target.d, e: math.Nextafter(target.e, math.Inf(1)), f: target.f},
			budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "viewport origin",
			bounds: bounds, target: target,
			budget: &temporarySurfaceBudget{viewportOriginX: math.Nextafter(budget.viewportOriginX, math.Inf(1)), viewportOriginY: budget.viewportOriginY, viewportWidth: budget.viewportWidth, viewportHeight: budget.viewportHeight},
			scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "viewport dimensions",
			bounds: bounds, target: target,
			budget: &temporarySurfaceBudget{viewportOriginX: budget.viewportOriginX, viewportOriginY: budget.viewportOriginY, viewportWidth: math.Nextafter(budget.viewportWidth, math.Inf(1)), viewportHeight: budget.viewportHeight},
			scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "raster scale x",
			bounds: bounds, target: target, budget: budget,
			scaleX: math.Nextafter(2.5, math.Inf(1)), scaleY: 3.25,
		},
		{
			name: "raster scale y",
			bounds: bounds, target: target, budget: budget,
			scaleX: 2.5, scaleY: math.Nextafter(3.25, math.Inf(1)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("fractional-pattern", tt.bounds, tt.target, tt.budget, tt.scaleX, tt.scaleY)
			if !ok {
				t.Fatal("valid changed Pattern context was rejected")
			}
			if got == base {
				t.Fatal("distinct fractional Pattern context aliased the base cache key")
			}
		})
	}
}

func TestPatternContextKeyRejectsInvalidInputs(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 10, viewportHeight: 10}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	target := identity()

	tests := []struct {
		name string
		id string
		bounds floatBounds
		target matrix
		budget *temporarySurfaceBudget
		scaleX, scaleY float64
	}{
		{name: "missing definition", id: "", bounds: bounds, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "nil budget", id: "pattern", bounds: bounds, target: target, scaleX: 1, scaleY: 1},
		{name: "invalid bounds", id: "pattern", bounds: floatBounds{}, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite bound", id: "pattern", bounds: floatBounds{minX: 0, minY: 0, maxX: math.Inf(1), maxY: 4, valid: true}, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite transform", id: "pattern", bounds: bounds, target: matrix{a: math.NaN(), d: 1}, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite viewport", id: "pattern", bounds: bounds, target: target, budget: &temporarySurfaceBudget{viewportWidth: math.Inf(1), viewportHeight: 10}, scaleX: 1, scaleY: 1},
		{name: "zero scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: 0, scaleY: 1},
		{name: "negative scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: 1, scaleY: -1},
		{name: "non-finite scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: math.NaN(), scaleY: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if key, ok := newPatternContextKey(tt.id, tt.bounds, tt.target, tt.budget, tt.scaleX, tt.scaleY); ok {
				t.Fatalf("invalid Pattern context unexpectedly produced key: %#v", key)
			}
		})
	}
}


func TestPatternContextKeyTracksNestedBackgroundFrameRestorationAndGeneration(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	target := identity()
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 7,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4, background: outer,
	}

	outerKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("outer Background frame did not produce a Pattern cache key")
	}

	inner := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: true,
		generation: outer.generation,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = inner
	innerKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("nested Background frame did not produce a Pattern cache key")
	}
	if innerKey == outerKey {
		t.Fatal("nested Background frame aliased its ancestor Pattern cache key")
	}

	// Leaving the nested SVG must restore the exact outer frame. Its key is
	// reusable until the outer backdrop itself receives another contribution.
	budget.background = outer
	restoredKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("restored outer Background frame did not produce a Pattern cache key")
	}
	if restoredKey != outerKey {
		t.Fatal("restoring the outer Background frame did not restore its cache identity")
	}

	outer.generation++
	updatedOuterKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("updated outer Background generation did not produce a Pattern cache key")
	}
	if updatedOuterKey == outerKey {
		t.Fatal("outer Background mutation reused a stale Pattern cache key")
	}
}

func TestPatternContextKeyDoesNotFallThroughUnavailableNestedBackgroundFrame(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	inner := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: false,
		generation: 9,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4, background: inner,
	}
	key, ok := newPatternContextKey("unavailable-inner-background", bounds, identity(), budget, 1, 1)
	if !ok {
		t.Fatal("valid geometry with unavailable nested Background frame was rejected")
	}
	if key.background != nil || key.backgroundGeneration != 0 {
		t.Fatalf("unavailable nearest Background frame fell through to ancestor: frame=%p generation=%d", key.background, key.backgroundGeneration)
	}
}

// Source: pattern_context_key_transform_components_test.go
func TestPatternContextKeyTracksEveryTargetTransformComponent(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 6, valid: true}
	budget := &temporarySurfaceBudget{
		viewportOriginX: 2, viewportOriginY: 3,
		viewportWidth: 40, viewportHeight: 30,
	}
	baseTransform := matrix{a: 1.25, b: 0.125, c: -0.25, d: 0.875, e: 4.5, f: -6.75}
	base, ok := newPatternContextKey("transform-components", bounds, baseTransform, budget, 1, 1)
	if !ok {
		t.Fatal("valid base Pattern context was rejected")
	}

	tests := []struct {
		name string
		transform matrix
	}{
		{name: "scale x", transform: matrix{a: math.Nextafter(baseTransform.a, math.Inf(1)), b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "shear y", transform: matrix{a: baseTransform.a, b: math.Nextafter(baseTransform.b, math.Inf(1)), c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "shear x", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: math.Nextafter(baseTransform.c, math.Inf(1)), d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "scale y", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: math.Nextafter(baseTransform.d, math.Inf(1)), e: baseTransform.e, f: baseTransform.f}},
		{name: "translate x", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: math.Nextafter(baseTransform.e, math.Inf(1)), f: baseTransform.f}},
		{name: "translate y", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: math.Nextafter(baseTransform.f, math.Inf(1))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("transform-components", bounds, tt.transform, budget, 1, 1)
			if !ok {
				t.Fatal("valid changed target transform was rejected")
			}
			if got == base {
				t.Fatal("target transform component change aliased the base Pattern cache key")
			}
		})
	}
}

// Source: pattern_context_mixed_availability_sibling_scopes_test.go
func TestContextualPatternSeparatesAvailableAndUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "mixed-availability-sibling-scopes",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	restoreAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	available := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate available sibling Background surface: %v", err)
	}
	availableTile := pattern.contextualTile(target, identity())
	if availableTile == nil || pattern.lastContextBackground != available ||
		pattern.lastContextBackgroundScope != available {
		t.Fatal("failed to build Pattern tile in available sibling scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("available sibling cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}
	restoreAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("available sibling teardown retained its Pattern tile or fast path")
	}

	restoreUnavailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	unavailable := budget.background
	if unavailable == available || unavailable.available ||
		activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != unavailable {
		t.Fatal("fixture did not establish an unavailable sibling Background scope")
	}
	unavailableTile := pattern.contextualTile(target, identity())
	if unavailableTile == nil || unavailableTile == availableTile ||
		pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != unavailable {
		t.Fatal("unavailable sibling reused or misidentified the available sibling tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("unavailable sibling cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	restoreUnavailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable sibling teardown retained its Pattern tile or fast path")
	}

	restoreSecondAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	secondAvailable := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate second available sibling Background surface: %v", err)
	}
	secondAvailableTile := pattern.contextualTile(target, identity())
	if secondAvailableTile == nil || secondAvailableTile == availableTile ||
		secondAvailableTile == unavailableTile ||
		pattern.lastContextBackground != secondAvailable ||
		pattern.lastContextBackgroundScope != secondAvailable {
		t.Fatal("second available sibling reused a tile from another scope")
	}
	restoreSecondAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("second available sibling teardown leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("final render-cache close retained Pattern state")
	}
}

// Source: pattern_context_nested_failure_propagation_test.go
func TestContextualPatternParentDoesNotPublishAfterNestedCycleFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	child := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "recoverable-child",
		contentStyle: svgStyle{fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		budget: budget,
	}
	child.patterns = map[string]*svgPattern{"recoverable-child": child}
	parent := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "parent-with-failing-child",
		contentStyle: svgStyle{fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		patterns: map[string]*svgPattern{"recoverable-child": child},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent published a tile after its nested Pattern hit a cycle")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || patternContextReleaseCount(cache) != 0 {
		t.Fatalf("nested cycle left partial cache state: entries=%d cachePixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, patternContextReleaseCount(cache))
	}

	// Repair the nested definition and retry without replacing the render cache.
	child.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("parent did not recover after the nested Pattern definition was repaired")
	}
	if got := retried.RGBAAt(1, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("recovered parent pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 32 ||
		budget.usedPixels != 32 || patternContextReleaseCount(cache) != 2 {
		t.Fatalf("recovered cache accounting: entries=%d cachePixels=%d budget=%d releases=%d; want 2/32/32/2",
			len(cache.entries), cache.pixels, budget.usedPixels, patternContextReleaseCount(cache))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing recovered cache retained %d pixels", budget.usedPixels)
	}
}

// Source: pattern_context_nested_unavailable_background_scopes_test.go
func TestContextualPatternSeparatesNestedUnavailableBackgroundScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	outerScope := budget.background
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-unavailable-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("failed to build tile in outer unavailable Background scope")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	innerScope := budget.background
	if innerScope == outerScope || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != innerScope {
		t.Fatal("fixture did not establish a nearer unavailable Background scope")
	}
	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil || innerTile == outerTile ||
		pattern.lastContextBackgroundScope != innerScope {
		t.Fatal("nested unavailable scope reused the outer scope's Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested scope cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outerScope || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope teardown did not retain only outer tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != outerTile ||
		pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("outer unavailable-scope tile was not reusable after inner scope exit")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final nested-scope cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}

// Source: pattern_context_raster_bounds_test.go
func TestPatternContextRasterBoundsUsesAllTransformedCorners(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 2, valid: true}
	// The shear makes the lower-left corner determine minX and the
	// upper-right corner determine maxX; all four corners are required.
	target := matrix{a: 1, b: 0.5, c: -0.25, d: 1, e: 3, f: -2}
	clip := image.Rect(0, 0, 8, 8)

	got, ok := patternContextRasterBounds(bounds, target, clip)
	if !ok {
		t.Fatal("valid sheared target produced no raster bounds")
	}
	want := image.Rect(2, 0, 7, 2)
	if got != want {
		t.Fatalf("sheared raster bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRoundsOutwardAndClips(t *testing.T) {
	bounds := floatBounds{minX: -1.25, minY: 2.5, maxX: 4.1, maxY: 7.2, valid: true}
	got, ok := patternContextRasterBounds(bounds, identity(), image.Rect(0, 0, 5, 6))
	if !ok {
		t.Fatal("partially clipped target produced no raster bounds")
	}
	want := image.Rect(0, 2, 5, 6)
	if got != want {
		t.Fatalf("outward-rounded clipped bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRejectsInvalidOrInvisibleTargets(t *testing.T) {
	clip := image.Rect(0, 0, 10, 10)
	valid := floatBounds{minX: 1, minY: 1, maxX: 3, maxY: 3, valid: true}
	tests := []struct {
		name string
		bounds floatBounds
		target matrix
		clip image.Rectangle
	}{
		{name: "invalid bounds", bounds: floatBounds{}, target: identity(), clip: clip},
		{name: "non-finite transform", bounds: valid, target: matrix{a: 1, d: 1, e: math.NaN()}, clip: clip},
		{name: "empty clip", bounds: valid, target: identity(), clip: image.Rectangle{}},
		{name: "outside clip", bounds: floatBounds{minX: 20, minY: 20, maxX: 30, maxY: 30, valid: true}, target: identity(), clip: clip},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternContextRasterBounds(tt.bounds, tt.target, tt.clip); ok {
				t.Fatalf("invalid/invisible target unexpectedly produced bounds %v", got)
			}
		})
	}
}

// Source: pattern_context_retry_test.go
func TestContextualPatternCacheCanRetryAfterContentRenderError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	contentStyle, _ := patternContentBaseStyle(&svgNode{
		name: "pattern", attrs: map[string]string{},
	}, svgStyle{})
	pattern := &svgPattern{
		x:             0,
		y:             0,
		width:         2,
		height:        2,
		scaleX:        1,
		scaleY:        1,
		units:         "userSpaceOnUse",
		contentUnits:  "objectBoundingBox",
		transform:     identity(),
		opacity:       1,
		contextual:    true,
		definitionID:  "retry-pattern",
		content:       []*svgNode{{name: "foreignObject"}},
		contentStyle:  contentStyle,
		budget:        budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile was published after an unsupported child failed to render")
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("failed contextual build did not initialize its render cache")
	}
	if cache.buildingDefinitions["retry-pattern"] {
		t.Fatal("failed contextual build left its definition marked as building")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed contextual build leaked cache resources: entries=%d cachePixels=%d reservedPixels=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	pattern.content = []*svgNode{{
		name: "rect",
		attrs: map[string]string{
			"width":  "2",
			"height": "2",
			"fill":   "red",
		},
	}}
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("contextual tile could not be retried after the failed build")
	}
	got := color.RGBAModel.Convert(tile.At(0, 0)).(color.RGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("retried contextual tile sample = %#v, want opaque red", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d reservedPixels=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestPatternContextCacheReleasesReservationWhenBuilderPanics(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 4, 4)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated Pattern content panic")
		})
	}()
	if recovered == nil {
		t.Fatal("builder panic was not propagated")
	}
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || patternContextReleaseCount(cache) != 0 {
		t.Fatalf("builder panic leaked cache resources: reserved=%d cachePixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), patternContextReleaseCount(cache))
	}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.Set(1, 1, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("cache could not retry after a builder panic")
	}
	if budget.usedPixels != 16 || cache.pixels != 16 || len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting: reserved=%d cachePixels=%d entries=%d, want 16/16/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d pixels after retry", budget.usedPixels)
	}
}

// Source: pattern_context_tile_bounds_test.go
func TestPatternContextTileBoundsValidatesRasterDimensions(t *testing.T) {
	tests := []struct {
		name          string
		width, height float64
		scaleX, scaleY float64
		want          image.Rectangle
		ok            bool
	}{
		{
			name: "fractional dimensions round outward",
			width: 3.1, height: 2.01, scaleX: 2, scaleY: 1.5,
			want: image.Rect(0, 0, 7, 4), ok: true,
		},
		{
			name: "exact aggregate pixel limit",
			width: maxPatternContextCachePixels, height: 1, scaleX: 1, scaleY: 1,
			want: image.Rect(0, 0, maxPatternContextCachePixels, 1), ok: true,
		},
		{name: "aggregate pixel overflow", width: maxPatternContextCachePixels, height: 2, scaleX: 1, scaleY: 1},
		{name: "multiplication overflow", width: math.MaxFloat64, height: 1, scaleX: 2, scaleY: 1},
		{name: "infinite width", width: math.Inf(1), height: 1, scaleX: 1, scaleY: 1},
		{name: "NaN scale", width: 4, height: 4, scaleX: math.NaN(), scaleY: 1},
		{name: "zero width", width: 0, height: 4, scaleX: 1, scaleY: 1},
		{name: "negative scale", width: 4, height: 4, scaleX: -1, scaleY: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternContextTileBounds(tt.width, tt.height, tt.scaleX, tt.scaleY)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("patternContextTileBounds(%g, %g, %g, %g) = %v, %v; want %v, %v",
					tt.width, tt.height, tt.scaleX, tt.scaleY, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestContextualPatternRejectsOverflowingRasterBeforeCacheAllocation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: math.MaxFloat64, height: 4, scaleX: 2, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "overflowing-raster",
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("overflowing contextual Pattern raster unexpectedly produced a tile")
	}
	if budget.patternContexts == nil {
		t.Fatal("render cache should be initialized for the attempted contextual build")
	}
	if len(budget.patternContexts.entries) != 0 || budget.patternContexts.pixels != 0 ||
		budget.usedPixels != 0 || patternContextReleaseCount(budget.patternContexts) != 0 {
		t.Fatalf("invalid raster dimensions reached cache allocation: entries=%d cachePixels=%d budget=%d releases=%d",
			len(budget.patternContexts.entries), budget.patternContexts.pixels,
			budget.usedPixels, patternContextReleaseCount(budget.patternContexts))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing rejected raster cache retained %d pixels", budget.usedPixels)
	}
}

// Source: pattern_context_transform_test.go
func TestPatternContentTransformForTargetObjectBoundingBox(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	bounds := floatBounds{minX: 10.25, minY: 20.5, maxX: 14.5, maxY: 26.75, valid: true}
	target := matrix{a: 2, b: 0.5, c: -0.25, d: 3, e: 5, f: 7}

	got, ok := pattern.contentTransformForTarget(bounds, target)
	if !ok {
		t.Fatal("contentTransformForTarget rejected a finite target")
	}
	// Content origin maps to the target's exact local bounding-box origin.
	x, y := got.point(0, 0)
	wantX, wantY := target.point(bounds.minX, bounds.minY)
	if math.Abs(x-wantX) > 1e-12 || math.Abs(y-wantY) > 1e-12 {
		t.Fatalf("mapped origin = (%v, %v), want (%v, %v)", x, y, wantX, wantY)
	}
	// Unit content extents map to the exact target width and height, including
	// the target's shear/non-uniform scale.
	x, y = got.point(1, 1)
	wantX, wantY = target.point(bounds.maxX, bounds.maxY)
	if math.Abs(x-wantX) > 1e-12 || math.Abs(y-wantY) > 1e-12 {
		t.Fatalf("mapped far corner = (%v, %v), want (%v, %v)", x, y, wantX, wantY)
	}
}

func TestPatternContentTransformForTargetUserSpace(t *testing.T) {
	pattern := &svgPattern{contentUnits: "userSpaceOnUse"}
	target := matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 8, f: -3}
	got, ok := pattern.contentTransformForTarget(floatBounds{}, target)
	if !ok || got != target {
		t.Fatalf("user-space content transform = %#v, %v; want target %#v, true", got, ok, target)
	}
}

func TestPatternContentTransformForTargetRejectsInvalidContext(t *testing.T) {
	tests := []struct {
		name string
		pattern *svgPattern
		bounds floatBounds
		target matrix
	}{
		{name: "missing pattern", target: identity()},
		{name: "unknown content units", pattern: &svgPattern{contentUnits: "invalid"}, target: identity()},
		{name: "degenerate object box", pattern: &svgPattern{contentUnits: "objectBoundingBox"}, bounds: floatBounds{minX: 1, minY: 2, maxX: 1, maxY: 4, valid: true}, target: identity()},
		{name: "non-finite target", pattern: &svgPattern{contentUnits: "userSpaceOnUse"}, target: matrix{a: math.NaN(), d: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tt.pattern.contentTransformForTarget(tt.bounds, tt.target); ok {
				t.Fatalf("contentTransformForTarget = %#v, true; want false", got)
			}
		})
	}
}

func TestPatternContentTransformForTargetRejectsOverflowingBounds(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	target := identity()
	tests := []struct {
		name string
		bounds floatBounds
	}{
		{name: "width overflow", bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true}},
		{name: "height overflow", bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if got, ok := pattern.contentTransformForTarget(tt.bounds, target); ok {
				t.Fatalf("contentTransformForTarget = %#v, true; want false", got)
			}
		})
	}
}

// Source: pattern_context_unavailable_nested_background_test.go
func TestContextualPatternDoesNotFallThroughUnavailableNestedBackgroundScope(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-nearest-background",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackground != outer {
		t.Fatal("failed to build ancestor-context Pattern tile")
	}

	// The nearest new scope is unavailable. Background lookup must stop here
	// rather than falling through to the still-available ancestor snapshot.
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	inner := budget.background
	if inner == nil || inner.available || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("fixture did not establish an unavailable nearest new scope")
	}

	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil {
		t.Fatal("Pattern without Background-dependent content failed in unavailable scope")
	}
	if innerTile == outerTile || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("Pattern reused the ancestor Background snapshot inside unavailable nested scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 32 {
		t.Fatalf("scope-specific cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outer || activeBackgroundFrame(budget) != outer {
		t.Fatal("leaving unavailable nested scope did not restore ancestor frame")
	}
	restoredTile := pattern.contextualTile(target, identity())
	if restoredTile != outerTile || pattern.lastContextBackground != outer {
		t.Fatal("ancestor Pattern tile was not restored after unavailable nested scope")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}

// Source: pattern_context_unavailable_sibling_background_scopes_test.go
func TestContextualPatternDoesNotReuseTilesAcrossUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-sibling-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	rootTile := pattern.contextualTile(target, identity())
	if rootTile == nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("failed to build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreFirst := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	firstScope := budget.background
	firstTile := pattern.contextualTile(target, identity())
	if firstTile == nil || firstTile == rootTile ||
		pattern.lastContextBackgroundScope != firstScope {
		t.Fatal("first unavailable sibling reused the root Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("first sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreFirst()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("root Pattern tile was not reusable after first sibling exit")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	secondScope := budget.background
	secondTile := pattern.contextualTile(target, identity())
	if secondTile == nil || secondTile == rootTile || secondTile == firstTile ||
		pattern.lastContextBackgroundScope != secondScope {
		t.Fatal("second unavailable sibling reused a tile from another scope")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("second sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreSecond()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("second sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile {
		t.Fatal("root Pattern tile was not reusable after second sibling exit")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_viewport_fast_cache_test.go
func TestContextualPatternFastCacheSeparatesViewportContexts(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth:  8,
		viewportHeight: 4,
	}
	pattern := &svgPattern{
		width:        2,
		height:       2,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "viewport-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "50%",
				"height": "100%",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("first viewport failed to build contextual Pattern tile")
	}

	budget.viewportOriginX = 3
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("changed viewport origin failed to build contextual Pattern tile")
	}
	if first == second {
		t.Fatal("fast contextual cache reused a tile across different viewport origins")
	}

	budget.viewportOriginX = 0
	budget.viewportWidth = 16
	third := pattern.contextualTile(bounds, identity())
	if third == nil {
		t.Fatal("changed viewport dimensions failed to build contextual Pattern tile")
	}
	if first == third || second == third {
		t.Fatal("fast contextual cache reused a tile across distinct viewport contexts")
	}

	// Returning to the first context must find its original full-cache entry.
	budget.viewportWidth = 8
	restored := pattern.contextualTile(bounds, identity())
	if restored != first {
		t.Fatal("returning to the original viewport did not reuse its cached tile")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 for distinct viewport contexts", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestContextualPatternFastCacheSeparatesBackgroundSnapshots(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		background: frame,
	}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "background-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "50%", "height": "100%", "fill": "red"},
		}},
		budget: budget,
	}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial Background snapshot failed to build Pattern tile")
	}

	contribution := image.NewRGBA(image.Rect(0, 0, 4, 4))
	contribution.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("fast cache reused Pattern tile after Background pixels changed")
	}

	nextFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = nextFrame
	third := pattern.contextualTile(bounds, identity())
	if third == nil || third == second || third == first {
		t.Fatal("fast cache reused Pattern tile across distinct Background scope identities")
	}

	cache := budget.patternContextCacheForRender()
	// The first and second tiles belong to different generations of the
	// same frame. Advancing that frame retires the first generation, while
	// the tile for the distinct nextFrame remains independently cached.
	if len(cache.entries) != 2 {
		t.Fatalf("contextual cache entries=%d, want 2 live Background snapshots", len(cache.entries))
	}
	frameEntries, nextFrameEntries, staleFrameEntries := 0, 0, 0
	for key := range cache.entries {
		switch key.background {
		case frame:
			if key.backgroundGeneration == frame.generation {
				frameEntries++
			} else {
				staleFrameEntries++
			}
		case nextFrame:
			nextFrameEntries++
		}
	}
	if frameEntries != 1 || nextFrameEntries != 1 || staleFrameEntries != 0 {
		t.Fatalf("cache Background ownership: current frame=%d next frame=%d stale frame=%d; want 1, 1, 0",
			frameEntries, nextFrameEntries, staleFrameEntries)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing Background-aware cache retained %d pixels", budget.usedPixels)
	}
}


func TestContextualPatternFastCacheRestoresOuterBackgroundAfterNestedScope(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		background: outer,
	}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-background-restore",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "50%", "height": "100%", "fill": "red"},
		}},
		budget: budget,
	}

	outerTile := pattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("outer Background scope failed to build contextual Pattern tile")
	}

	nested := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = nested
	nestedTile := pattern.contextualTile(bounds, identity())
	if nestedTile == nil || nestedTile == outerTile {
		t.Fatal("nested Background scope reused the outer contextual Pattern tile")
	}

	// Simulate leaving the nested viewport/scope and restoring its parent.
	budget.background = outer
	restoredOuterTile := pattern.contextualTile(bounds, identity())
	if restoredOuterTile != outerTile {
		t.Fatal("restoring outer Background scope did not recover its original cached tile")
	}

	// A completed contribution in the restored outer scope must invalidate
	// that tile without disturbing the still-distinct nested-scope entry.
	contribution := image.NewRGBA(image.Rect(0, 0, 4, 4))
	contribution.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	updatedOuterTile := pattern.contextualTile(bounds, identity())
	if updatedOuterTile == nil || updatedOuterTile == outerTile || updatedOuterTile == nestedTile {
		t.Fatal("outer Background generation change did not rebuild its contextual Pattern tile")
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 2 {
		t.Fatalf("contextual cache entries=%d, want 2 after retiring the stale outer generation", len(cache.entries))
	}
	outerEntries, nestedEntries, staleOuterEntries := 0, 0, 0
	for key := range cache.entries {
		switch key.background {
		case outer:
			if key.backgroundGeneration == outer.generation {
				outerEntries++
			} else {
				staleOuterEntries++
			}
		case nested:
			nestedEntries++
		}
	}
	if outerEntries != 1 || nestedEntries != 1 || staleOuterEntries != 0 {
		t.Fatalf("cache generation ownership: current outer=%d nested=%d stale outer=%d; want 1, 1, 0",
			outerEntries, nestedEntries, staleOuterEntries)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing nested Background cache retained %d reserved pixels", budget.usedPixels)
	}
}

// Consolidated from pattern_contextual_test.go
// --- Consolidated from pattern_contextual_gradient_opacity_test.go ---
func TestContextualPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="context-gradient" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="context-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<!-- Keep the same 25% painted band as the child-opacity fixture;
				     the remaining tile area is intentionally transparent. -->
				<rect width="25%" height="100%" fill="url(#context-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context-gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red Gradient content in contextual Pattern, got %#v", got)
	}
	// Gradient stop opacity is applied while painting the contextual tile.
	// Pattern opacity is then applied once to the completed tile.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and contextual Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 1)
	if gap.A != 0 {
		t.Fatalf("transparent contextual Pattern area became opaque: %#v", gap)
	}
}

// --- Consolidated from pattern_contextual_href_style_inheritance_test.go ---
func TestContextualPatternHrefContentUsesDerivedHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<g fill="green">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="4" height="4">
					<rect width="25%" height="100%"/>
				</pattern>
				<pattern id="derived" href="#base"/>
				<pattern id="blue-derived" href="#base" fill="blue"/>
			</defs>
		</g>
		<rect x="0" y="0" width="8" height="4" fill="url(#derived)"/>
		<rect x="8" y="0" width="8" height="4" fill="url(#blue-derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		// CSS/SVG named color "green" is #008000 (G=128), not
		// "lime" (#00ff00). Accept the standards-defined green value.
		if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
			t.Errorf("contextual inherited content should use derived host green at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{8, 9, 12, 13} {
		got := img.RGBAAt(x, 2)
		if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
			t.Errorf("derived Pattern fill should override host green for contextual content at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("contextual inherited tile gap should remain transparent at x=%d; got %#v", x, got)
		}
	}
}

// --- Consolidated from pattern_contextual_opacity_test.go ---
func TestContextualPatternOpacityComposesWithChildOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="25%" height="100%"
					fill="red" opacity="0.5"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child opacity (0.5) is applied while building the tile. Pattern
	// opacity (0.5) is a paint-server group effect and is applied once when
	// sampling the completed tile, yielding approximately 25% alpha.
	got := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red contextual Pattern content, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("child and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("transparent contextual tile area became opaque: %#v", gap)
	}
}

func TestContextualPatternOpacityAppliesAfterChildCompositing(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="75%" height="100%" fill="red"/>
				<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The second opaque child covers the first in the overlap. The completed
	// tile is opaque blue there; Pattern opacity is then applied once to the
	// composited result, so alpha remains about 50% rather than accumulating
	// as if opacity had been applied independently to both children.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 {
		t.Fatalf("expected the later blue child on top in the overlap, got %#v", got)
	}
	if got.A < 124 || got.A > 132 {
		t.Fatalf("Pattern opacity should be applied once after child compositing, got %#v", got)
	}
}

func TestContextualPatternAndNestedGroupOpacityComposeOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<g opacity="0.5">
					<rect x="0" y="0" width="75%" height="100%" fill="red"/>
					<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested Group first composites its overlapping opaque children and
	// applies its 50% opacity once. The completed Pattern tile then receives
	// the Pattern's own 50% opacity, giving approximately 25% final alpha.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 40 || got.G > 10 {
		t.Fatalf("expected the later blue child to remain visible, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("nested Group and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="translucent-red" x1="0" y1="0" x2="4" y2="0"
				gradientUnits="userSpaceOnUse">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="gradient-pattern" patternUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="4" height="4" fill="url(#translucent-red)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected translucent red Gradient content in Pattern, got %#v", got)
	}
	// Gradient stop opacity contributes 50% alpha inside the tile. The
	// Pattern's 50% opacity is applied to the completed tile exactly once.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestNestedContextualPatternOpacityComposesAtEachLevel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="2" opacity="0.5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="1" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red nested contextual Pattern content, got %#v", got)
	}
	// The inner paint server contributes 50% alpha to the outer tile;
	// outer Pattern opacity is applied after that tile is complete.
	if got.A < 55 || got.A > 72 {
		t.Fatalf("nested contextual Pattern opacities should compose to about 25%% alpha, got %#v", got)
	}
}

// --- Consolidated from pattern_contextual_three_level_test.go ---
func TestThreeLevelContextualPatternContentKeepsNestedBoundsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#middle)"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("render three-level contextual Pattern chain: %v", err)
	}

	for _, x := range []int{0, 4, 8} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("three-level contextual Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7, 9, 10, 11} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("three-level contextual Pattern should preserve nested transparent gaps at x=%d, got %#v", x, got)
		}
	}
}

// --- Consolidated from pattern_contextual_transform_test.go ---
func TestPatternContentTransformForTileMixedCoordinateModes(t *testing.T) {
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	target := matrix{a: 2, b: 0.25, c: -0.5, d: 3, e: 7, f: -9}
	tests := []struct {
		name string
		pattern *svgPattern
		points [][4]float64 // input x/y followed by expected tile pixel x/y
	}{
		{
			name: "user-space tile with object-bounding-box content",
			pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "objectBoundingBox", x: 2, y: 3, scaleX: 8, scaleY: 4},
			points: [][4]float64{{0, 0, 64, 68}, {1, 1, 96, 92}},
		},
		{
			name: "object-bounding-box tile with user-space content",
			pattern: &svgPattern{units: "objectBoundingBox", contentUnits: "userSpaceOnUse", x: .25, y: .5, scaleX: 4, scaleY: 8},
			points: [][4]float64{{10, 20, -1, -4}, {14, 26, 3, 4}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transform, ok := tt.pattern.contentTransformForTile(bounds, target)
			if !ok {
				t.Fatal("valid mixed coordinate transform rejected")
			}
			for _, point := range tt.points {
				x, y := transform.point(point[0], point[1])
				if math.Abs(x-point[2]) > 1e-12 || math.Abs(y-point[3]) > 1e-12 {
					t.Errorf("mapped (%v,%v) = (%v,%v), want (%v,%v)", point[0], point[1], x, y, point[2], point[3])
				}
			}
		})
	}
}

func TestPatternContentTransformForTileMatchingModesPreservesSharedMapping(t *testing.T) {
	for _, units := range []string{"userSpaceOnUse", "objectBoundingBox"} {
		t.Run(units, func(t *testing.T) {
			pattern := &svgPattern{units: units, contentUnits: units, x: .25, y: .5, scaleX: 4, scaleY: 8}
			bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
			got, ok := pattern.contentTransformForTile(bounds, identity())
			want := matrix{a: 4, d: 8, e: -1, f: -4}
			if !ok || got != want {
				t.Fatalf("contentTransformForTile = %#v, %v; want %#v, true", got, ok, want)
			}
		})
	}
}

func TestPatternContentTransformForTileCanonicalizesNegativeObjectBoxIntoUserSpaceTile(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		x: 0, y: 0, width: 4, height: 4, scaleX: 4, scaleY: 4,
		transform: identity(),
	}
	bounds := floatBounds{minX: -2, minY: -1.5, maxX: 1, maxY: -0.5, valid: true}
	got, ok := pattern.contentTransformForTile(bounds, identity())
	want := matrix{a: 12, d: 4, e: 8, f: 10}
	if !ok || got != want {
		t.Fatalf("canonicalized content transform = %#v, %v; want %#v, true", got, ok, want)
	}
	// The target box belongs to tile cell (-4,-4). After translation into
	// the canonical (0,0)-(4,4) tile, its content must occupy visible pixels.
	left, top := got.point(0, 0)
	right, bottom := got.point(0.5, 1)
	if left < 0 || top < 0 || right > 16 || bottom > 16 || right <= left || bottom <= top {
		t.Fatalf("canonicalized content bounds = (%v,%v)-(%v,%v), outside 16x16 tile", left, top, right, bottom)
	}
}

func TestPatternContentTransformForTileRejectsInvalidContext(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	tests := []struct {
		name string
		pattern *svgPattern
		bounds floatBounds
		target matrix
	}{
		{name: "nil pattern", target: identity()},
		{name: "unknown tile units", pattern: &svgPattern{contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: bounds, target: identity()},
		{name: "unknown content units", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "invalid", scaleX: 1, scaleY: 1}, bounds: bounds, target: identity()},
		{name: "degenerate bounds", pattern: &svgPattern{units: "objectBoundingBox", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: floatBounds{minX: 0, minY: 0, maxX: 0, maxY: 4, valid: true}, target: identity()},
		{name: "non-finite target", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: bounds, target: matrix{a: math.NaN(), d: 1}},
		{name: "invalid scale", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: math.Inf(1), scaleY: 1}, bounds: bounds, target: identity()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tt.pattern.contentTransformForTile(tt.bounds, tt.target); ok {
				t.Fatalf("contentTransformForTile = %#v, true; want false", got)
			}
		})
	}
}

func TestPatternContentTransformForRasterOffsetsDeviceOriginToLocal(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		x: 2, y: 3, scaleX: 8, scaleY: 4,
	}
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	target := matrix{a: 2, b: .25, c: -.5, d: 3, e: 7, f: -9}
	raster := image.Rect(37, 19, 90, 80)
	got, ok := pattern.contentTransformForRaster(bounds, target, raster)
	if !ok {
		t.Fatal("valid offset raster transform rejected")
	}
	base, _ := pattern.contentTransformForTarget(bounds, target)
	for _, point := range [][2]float64{{0, 0}, {1, 1}, {0.25, 0.75}} {
		x, y := base.point(point[0], point[1])
		x -= float64(raster.Min.X)
		y -= float64(raster.Min.Y)
		gotX, gotY := got.point(point[0], point[1])
		if math.Abs(gotX-x) > 1e-12 || math.Abs(gotY-y) > 1e-12 {
			t.Errorf("mapped (%v,%v) = (%v,%v), want (%v,%v)", point[0], point[1], gotX, gotY, x, y)
		}
	}
}

func TestPatternContentTransformForRasterRejectsEmptyBounds(t *testing.T) {
	pattern := &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 1, valid: true}
	if got, ok := pattern.contentTransformForRaster(bounds, identity(), image.Rectangle{}); ok {
		t.Fatalf("empty raster produced transform %#v", got)
	}
}

func TestPatternContentTransformForRasterRendersIntoZeroBasedSurface(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		scaleX: 4, scaleY: 4,
	}
	targetBounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	rasterBounds := image.Rect(10, 20, 14, 26)
	transform, ok := pattern.contentTransformForRaster(targetBounds, identity(), rasterBounds)
	if !ok {
		t.Fatal("valid contextual raster transform rejected")
	}

	dst := image.NewRGBA(image.Rect(0, 0, rasterBounds.Dx(), rasterBounds.Dy()))
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 6}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "1", "height": "1",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(dst, node, parent, transform, nil, nil, nil, map[string]bool{}, map[string]bool{}, budget); err != nil {
		t.Fatalf("render contextual pattern content: %v", err)
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{R: 0, G: 0, B: 0, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque black", x, y, got)
			}
		}
	}
}


func TestContextualPatternRendersIntoOffsetDestinationSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 100}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "offset-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		},
	}}}
	defs := &svgNode{name: "defs", children: []*svgNode{patternNode}}
	root := &svgNode{name: "svg", children: []*svgNode{defs}}
	// Keep the parent chain consistent with a parsed SVG tree. Pattern CSS
	// transform and inherited-style resolution walk these links.
	defs.parent = root
	patternNode.parent = defs
	patternNode.children[0].parent = patternNode
	ids := map[string]*svgNode{"offset-context": patternNode}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	pattern := patterns["offset-context"]
	if pattern == nil || !pattern.contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	// Exercise the real node renderer against a destination whose device-space
	// origin is neither zero nor positive on both axes.
	dst := image.NewRGBA(image.Rect(40, -30, 48, -26))
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "8", "height": "4",
		"fill": "url(#offset-context)",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(dst, target, parent, matrix{a: 1, d: 1, e: 40, f: -30}, nil, patterns, nil,
		make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render target with contextual Pattern: %v", err)
	}

	// The objectBoundingBox content occupies one quarter of the 8-unit
	// target width, which maps to half of each 4-unit Pattern tile. The
	// pattern therefore alternates two painted and two transparent pixels.
	for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
		got := dst.RGBAAt(x, -28)
		wantPainted := (x-dst.Bounds().Min.X)%4 < 2
		if wantPainted && (got.R < 240 || got.A < 240) {
			t.Errorf("expected painted Pattern pixel at (%d,-28), got %#v", x, got)
		}
		if !wantPainted && got.A != 0 {
			t.Errorf("expected transparent Pattern gap at (%d,-28), got %#v", x, got)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 {
		t.Fatalf("real render path did not publish exactly one contextual tile: %#v", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("offset destination render leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternCacheSeparatesDifferentTargetBounds(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 32, viewportHeight: 8}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "shared-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		},
	}}}
	defs := &svgNode{name: "defs", children: []*svgNode{patternNode}}
	root := &svgNode{name: "svg", children: []*svgNode{defs}}
	// Keep the manually assembled tree's ancestor links consistent with XML parsing.
	defs.parent = root
	patternNode.parent = defs
	patternNode.children[0].parent = patternNode
	ids := map[string]*svgNode{"shared-context": patternNode}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	if patterns["shared-context"] == nil || !patterns["shared-context"].contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	dst := image.NewRGBA(image.Rect(0, 0, 20, 4))
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	targets := []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "8", "height": "4", "fill": "url(#shared-context)"}},
		{name: "rect", attrs: map[string]string{"x": "12", "y": "0", "width": "4", "height": "4", "fill": "url(#shared-context)"}},
	}
	for _, target := range targets {
		if err := renderNode(dst, target, parent, identity(), nil, patterns, nil,
			make(map[string]bool), make(map[string]bool), budget); err != nil {
			t.Fatalf("render target with shared contextual Pattern: %v", err)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 2 {
		t.Fatalf("different target bounds shared contextual cache entries: %#v; want two", cache)
	}

	// Both targets must receive independent immutable tiles even though they
	// share one Pattern definition and render-scoped cache. Their object boxes
	// differ in both origin and width, so reusing the first target's tile would
	// apply the wrong content-coordinate transform to the second target.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("shared Pattern render leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternRotatedAndSkewedTargetKeepsPaintAndTransparentGaps(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48" viewBox="0 0 64 48">
		<defs>
			<pattern id="rotated-context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="5" height="5">
				<rect x="0" y="0" width="50%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="7" y="6" width="18" height="12"
			transform="translate(20 12) rotate(18) skewX(12)"
			fill="url(#rotated-context)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 48})
	if err != nil {
		t.Fatal(err)
	}

	painted, transparent := 0, 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				transparent++
				continue
			}
			if got.R > 200 && got.G < 80 && got.B < 80 {
				painted++
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated and skewed contextual Pattern produced no red pixels")
	}
	if transparent == 0 {
		t.Fatal("rotated and skewed contextual Pattern unexpectedly covered the full viewport")
	}
}


func TestContextualPatternCacheSeparatesAffineTargetTransforms(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 32, viewportHeight: 24}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "affine-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.5", "height": "1", "fill": "red",
		},
	}}}
	defs := &svgNode{name: "defs", children: []*svgNode{patternNode}}
	root := &svgNode{name: "svg", children: []*svgNode{defs}}
	// Keep the manually assembled tree's ancestor links consistent with XML parsing.
	defs.parent = root
	patternNode.parent = defs
	patternNode.children[0].parent = patternNode
	ids := map[string]*svgNode{"affine-context": patternNode}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	if patterns["affine-context"] == nil || !patterns["affine-context"].contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	dst := image.NewRGBA(image.Rect(0, 0, 32, 24))
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "2", "y": "2", "width": "8", "height": "4",
		"fill": "url(#affine-context)",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	transforms := []matrix{
		identity(),
		{a: 0, b: 1, c: -1, d: 0, e: 20, f: 0},
		{a: 1, b: 0.25, c: 0.5, d: 1, e: 4, f: 12},
	}
	for i, transform := range transforms {
		if err := renderNode(dst, target, parent, transform, nil, patterns, nil,
			make(map[string]bool), make(map[string]bool), budget); err != nil {
			t.Fatalf("render target with affine transform %d: %v", i, err)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != len(transforms) {
		t.Fatalf("distinct affine target transforms shared contextual cache entries: got %#v, want %d entries", cache, len(transforms))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("affine target renders leaked %d temporary pixels", budget.usedPixels)
	}
}

// Consolidated from pattern_coordinates_test.go
func TestPatternCoordinateStrictGrammar(t *testing.T) {
	tests := []struct {
		name, raw, units string
		want float64
		ok bool
	}{
		{"plain user unit", "12", "userSpaceOnUse", 12, true},
		{"XML whitespace around user unit", " \t12px\r\n", "userSpaceOnUse", 12, true},
		{"reject NBSP prefix", "\u00a012", "userSpaceOnUse", 0, false},
		{"reject NBSP suffix", "12\u00a0", "userSpaceOnUse", 0, false},
		{"reject whitespace before unit", "12 px", "userSpaceOnUse", 0, false},
		{"reject whitespace before percent", "25 %", "objectBoundingBox", 0, false},
		{"physical user unit", "1in", "userSpaceOnUse", 96, true},
		{"bbox percentage", "25%", "objectBoundingBox", .25, true},
		{"bbox number", ".5", "objectBoundingBox", .5, true},
		{"malformed suffix", "2junk", "userSpaceOnUse", 0, false},
		{"trailing number", "2 3", "userSpaceOnUse", 0, false},
		{"user space percentage requires viewport context", "25%", "userSpaceOnUse", 0, false},
		{"bbox physical unit", "1in", "objectBoundingBox", 0, false},
		{"incomplete exponent", "1e", "userSpaceOnUse", 0, false},
		{"non-finite", "1e999", "userSpaceOnUse", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateStrict(tt.raw, tt.units)
			if ok != tt.ok {
				t.Fatalf("parsePatternCoordinateStrict(%q, %q) ok = %v, want %v", tt.raw, tt.units, ok, tt.ok)
			}
			if ok && got != tt.want {
				t.Fatalf("parsePatternCoordinateStrict(%q, %q) = %v, want %v", tt.raw, tt.units, got, tt.want)
			}
		})
	}
}

func TestMalformedPatternCoordinateDoesNotFallBackToOrigin(t *testing.T) {
	tests := []struct {
		name, attrs string
	}{
		{"x", `x="2junk" y="0" width="4" height="4"`},
		{"x NBSP prefix", `x="&#160;2" y="0" width="4" height="4"`},
		{"x NBSP suffix", `x="2&#160;" y="0" width="4" height="4"`},
		{"y", `x="0" y="2junk" width="4" height="4"`},
		{"width", `x="0" y="0" width="4junk" height="4"`},
		{"height", `x="0" y="0" width="4" height="4junk"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" ` + tt.attrs + `>
					<rect width="4" height="4" fill="red"/>
				</pattern></defs>
				<rect width="8" height="8" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("malformed pattern %s coordinate unexpectedly painted: %#v", tt.name, got)
			}
		})
	}
}


func TestPatternUserSpacePercentagesUseViewportExtentWithoutAddingOrigin(t *testing.T) {
	tests := []struct { name, raw string; extent, want float64 }{
		{"x percentage uses viewport width only", "10%", 20, 2},
		{"y percentage uses viewport height only", "20%", 10, 2},
		{"width percentage uses viewport width", "50%", 20, 10},
		{"height percentage uses viewport height", "50%", 10, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, "userSpaceOnUse", tt.extent)
			if !ok || got != tt.want { t.Fatalf("parsePatternCoordinateInViewport(%q) = %v, %v; want %v, true", tt.raw, got, ok, tt.want) }
		})
	}
}

func TestUserSpacePatternPercentagesRenderAgainstRootViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="10 20 20 10">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10%" y="20%" width="50%" height="50%">
				<rect width="5" height="2.5" fill="red"/>
			</pattern>
		</defs>
		<rect x="10" y="20" width="20" height="10" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("percentage-positioned pattern did not start at viewport-relative (12,22): %#v", got)
	}
	if got := img.RGBAAt(11, 2); got.A != 0 {
		t.Fatalf("pattern content should leave the second half of its 10-unit tile transparent: %#v", got)
	}
	if got := img.RGBAAt(2, 5); got.A != 0 {
		t.Fatalf("pattern content should leave the second half of its 5-unit tile transparent: %#v", got)
	}
}

func TestPatternViewportPercentageBoundaryValues(t *testing.T) {
	tests := []struct { name, raw, units string; extent, want float64; ok bool }{
		{"negative percentage", "-25%", "userSpaceOnUse", 20, -5, true},
		{"percentage above one hundred", "150%", "userSpaceOnUse", 20, 30, true},
		{"large but finite percentage", "1000000%", "userSpaceOnUse", 20, 200000, true},
		{"percentage multiplication overflow", "1e308%", "userSpaceOnUse", 20, 0, false},
		{"zero viewport extent", "50%", "userSpaceOnUse", 0, 0, false},
		{"negative viewport extent", "50%", "userSpaceOnUse", -1, 0, false},
		{"object bounding box percentage remains normalized", "50%", "objectBoundingBox", 20, 0.5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, tt.units, tt.extent)
			if ok != tt.ok { t.Fatalf("parsePatternCoordinateInViewport(%q) ok=%v, want %v (value %v)", tt.raw, ok, tt.ok, got) }
			if ok && math.Abs(got-tt.want) > 1e-9*math.Max(1, math.Abs(tt.want)) { t.Fatalf("parsePatternCoordinateInViewport(%q)=%v, want %v", tt.raw, got, tt.want) }
		})
	}
}

func FuzzParsePatternCoordinateStrict(f *testing.F) {
	for _, seed := range []struct {
		raw, units string
	}{
		{"0", "userSpaceOnUse"},
		{"-12.5px", "userSpaceOnUse"},
		{"25%", "objectBoundingBox"},
		{"1e308", "userSpaceOnUse"},
		{"1e999", "userSpaceOnUse"},
		{"1e", "userSpaceOnUse"},
		{"2junk", "userSpaceOnUse"},
		{"", "objectBoundingBox"},
		{"100%", "userSpaceOnUse"},
		{"NaN", "userSpaceOnUse"},
	} {
		f.Add(seed.raw, seed.units)
	}

	f.Fuzz(func(t *testing.T, raw, units string) {
		// Keep the fuzz target focused on parser behavior rather than allowing
		// arbitrarily large strings to dominate the test process.
		if len(raw) > 4096 || len(units) > 64 {
			t.Skip()
		}
		value, ok := parsePatternCoordinateStrict(raw, units)
		if ok && (math.IsNaN(value) || math.IsInf(value, 0)) {
			t.Fatalf("parser accepted non-finite value %v for raw=%q units=%q", value, raw, units)
		}
		if ok && units != "userSpaceOnUse" && units != "objectBoundingBox" {
			t.Fatalf("parser accepted unknown coordinate units %q for raw=%q", units, raw)
		}
	})
}

func FuzzParsePatternCoordinateInViewportFinite(f *testing.F) {
	f.Add("50%", "userSpaceOnUse", 20.0)
	f.Add("-25%", "userSpaceOnUse", 400.0)
	f.Add("1e308%", "userSpaceOnUse", 20.0)
	f.Add("12px", "userSpaceOnUse", 100.0)
	f.Add("NaN%", "userSpaceOnUse", 10.0)

	f.Fuzz(func(t *testing.T, raw, units string, extent float64) {
		if len(raw) > 4096 || len(units) > 64 {
			t.Skip()
		}
		value, ok := parsePatternCoordinateInViewport(raw, units, extent)
		if ok && (math.IsNaN(value) || math.IsInf(value, 0)) {
			t.Fatalf("viewport parser accepted non-finite result %v: raw=%q units=%q extent=%v",
				value, raw, units, extent)
		}
	})
}

// Consolidated from pattern_duplicate_id_test.go
// Duplicate IDs are invalid SVG, but the renderer's recovery behavior must
// remain internally consistent: the last document-order node wins in both
// the general ID index and the Pattern definition registry.
func TestDuplicatePatternIDLastDefinitionWinsForDirectAndHrefReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#shared"/>
		</defs>
		<rect x="0" width="4" height="4" fill="url(#shared)"/>
		<rect x="4" width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, x := range []int{1, 5} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Fatalf("last duplicate Pattern definition should win for direct and href references at x=%d: %#v", x, got)
		}
	}
}

 
// When a non-Pattern element is the last node with a duplicated ID, it owns
// that ID in the document-wide index; the earlier Pattern must not remain
// reachable through the separate paint-server registry.
func TestDuplicateIDWonByNonPatternDoesNotRemainPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<rect id="shared" width="4" height="4" fill="blue"/>
			<pattern id="derived" href="#shared"/>
		</defs>
		<rect x="0" width="4" height="4" fill="url(#shared)"/>
		<rect x="4" width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, x := range []int{1, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("ID won by a non-Pattern node must not resolve as a Pattern at x=%d: %#v", x, got)
		}
	}
}


func TestDuplicateIDShadowedPatternDoesNotResolveThroughCSSURL(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<g id="shared"/>
		</defs>
		<rect width="4" height="4" style="fill:url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("CSS url() must not resolve a Pattern shadowed in the global ID index: %#v", got)
	}
}

// Consolidated from pattern_effect_composition_test.go
func TestPatternFilterMaskAndClipPathCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="tiles" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<feOffset dx="1" dy="0"/>
			</filter>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="6" height="6"/>
			</clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<rect x="5" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#tiles)"
			filter="url(#shift)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The filter shifts the Pattern-painted target one pixel right. The
	// user-space clip then limits output to x=[2,8), while the alpha mask
	// limits it to x=[5,9). The visible intersection is therefore x=[5,8).
	for _, point := range [][2]int{{5, 3}, {6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 200 || got.A < 200 {
			t.Errorf("expected filtered Pattern paint inside mask and clip at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 3}, {4, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside Pattern/filter/mask/clip intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}


func TestContextualPatternFilterMaskAndClipPathCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="25%" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<feOffset dx="1" dy="0"/>
			</filter>
			<clipPath id="clip" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#context)"
			filter="url(#shift)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The contextual Pattern paints target-local x=[2,4). The filter shifts
	// that paint one pixel right; the object-bounding-box clip ends at x=8,
	// and the user-space alpha mask begins at x=6. Their visible intersection
	// is x=[6,8).
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected contextual filtered Pattern paint inside mask and clip at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside contextual Pattern/filter/mask/clip intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}

func TestPatternMaskAndObjectBoundingBoxClipCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="right" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#p)"
			clip-path="url(#half)" mask="url(#right)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The object-bounding-box clip covers x=[2,8], while the user-space
	// alpha mask covers x=[6,10]. Their intersection is x=[6,8].
	// The target-local Pattern paints the second tile in that intersection.
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected masked Pattern paint inside both clip and mask at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside Pattern/clip/mask intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}


func TestContextualPatternMaskAndObjectBoundingBoxClipCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="25%" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="right" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#context)"
			clip-path="url(#half)" mask="url(#right)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The mixed-coordinate Pattern paints tile-local x=[2,4). The
	// object-bounding-box clip covers target x=[2,8], and the user-space
	// alpha mask covers x=[6,10]. Their intersection with the Pattern paint
	// is x=[6,8), so only those two columns should remain visible.
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected contextual Pattern paint inside clip and mask at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside contextual Pattern/clip/mask intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}

// Consolidated from pattern_effect_retry_test.go
func TestContextualPatternCacheRetriesAfterNestedFilterValidationError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	contentStyle, _ := patternContentBaseStyle(&svgNode{
		name: "pattern", attrs: map[string]string{},
	}, svgStyle{})
	filter := &svgNode{
		name: "filter",
		children: []*svgNode{{
			name: "feUnsupported",
		}},
	}
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width":  "0.25",
			"height": "1",
			"fill":   "red",
			"filter": "url(#broken-filter)",
		},
	}
	pattern := &svgPattern{
		width:        4,
		height:       4,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		contentStyle: contentStyle,
		contextual:   true,
		definitionID: "pattern-with-filter",
		content:      []*svgNode{child},
		ids:          map[string]*svgNode{"broken-filter": filter},
		budget:       budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("invalid nested filter unexpectedly produced a Pattern tile")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack was not restored after validation error: %v", budget.filterStack)
	}
	if cache := budget.patternContexts; cache != nil &&
		(len(cache.entries) != 0 || cache.pixels != 0 || patternContextReleaseCount(cache) != 0) {
		t.Fatalf("failed nested filter build polluted Pattern cache: entries=%d pixels=%d releases=%d",
			len(cache.entries), cache.pixels, patternContextReleaseCount(cache))
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed nested filter build retained %d temporary pixels", budget.usedPixels)
	}

	// Repair the child without replacing the Pattern or render budget. A
	// successful retry proves both the filter recursion guard and Pattern
	// definition guard were unwound on the failed nested render.
	delete(child.attrs, "filter")
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("Pattern tile did not recover after nested filter error")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack retained entries after retry: %v", budget.filterStack)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful retry did not publish exactly one tile: cache=%v", cache)
	}
	if budget.usedPixels != 16 {
		t.Fatalf("successful retry reserved %d pixels, want 16", budget.usedPixels)
	}
	if got := tile.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("recovered Pattern tile contains no painted pixels")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("closing recovered cache retained resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
}

func TestContextualPatternCacheRetriesAfterNestedMaskClipError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	contentStyle, _ := patternContentBaseStyle(&svgNode{
		name: "pattern", attrs: map[string]string{},
	}, svgStyle{})
	mask := &svgNode{
		name: "mask",
		children: []*svgNode{{
			name: "foreignObject",
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2",
			"fill": "red",
			"mask": "url(#broken-mask)",
			"clip-path": "url(#clip)",
		},
	}
	pattern := &svgPattern{
		width: 2, height: 2,
		scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform: identity(),
		contentStyle: contentStyle,
		contextual: true,
		definitionID: "pattern-with-mask-clip",
		content: []*svgNode{child},
		ids: map[string]*svgNode{
			"broken-mask": mask,
			"clip": clip,
		},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual Pattern tile was published after nested Mask render error")
	}
	if cache := budget.patternContexts; cache != nil &&
		(len(cache.entries) != 0 || cache.pixels != 0 || patternContextReleaseCount(cache) != 0) {
		t.Fatalf("failed Mask/ClipPath build polluted Pattern cache: entries=%d pixels=%d releases=%d",
			len(cache.entries), cache.pixels, patternContextReleaseCount(cache))
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed Mask/ClipPath build retained %d temporary pixels", budget.usedPixels)
	}

	// Repair only the Mask definition and retry with the same Pattern,
	// resource map, and budget. This catches stale Pattern/Mask recursion
	// state and cache entries left behind by the failed nested composition.
	mask.children = []*svgNode{{
		name: "rect",
		attrs: map[string]string{"width": "2", "height": "2", "fill": "white"},
	}}
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("Pattern tile did not recover after nested Mask/ClipPath error")
	}
	if got := tile.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("recovered Pattern tile sample = %#v, want opaque red", got)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("successful retry did not publish exactly one tile: cache=%v", cache)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("successful retry reserved %d pixels, want 4", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("closing recovered cache retained resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
}

// Consolidated from pattern_float_bounds_test.go
func TestPatternSamplingUsesFractionalObjectBounds(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	pattern := &svgPattern{
		width: 1, height: 1, scaleX: 2, scaleY: 1,
		units: "objectBoundingBox", transform: identity(), tile: tile,
	}
	bounds := floatBounds{minX: 0.75, minY: 0.6, maxX: 10.8, maxY: 4.2, valid: true}

	// With exact bounds, this sample maps just left of the tile midpoint.
	// Rounding the bounds to image.Rect(0, 0, 11, 5) moves it to the
	// opposite half and would incorrectly select the blue texel.
	got := color.NRGBAModel.Convert(pattern.sampleWithBounds(5.7, 0.8, bounds, identity())).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("fractional object bounds selected wrong tile texel: %#v", got)
	}
}

func TestPathPatternFillUsesAnalyticFractionalBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="7" viewBox="0 0 14 7">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="1">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<path d="M1.9 0.7H12.7V5.3H1.9Z" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 7})
	if err != nil { t.Fatal(err) }
	// The exact first content edge is x=4.6. The former rounded rectangle
	// bounds would place it at x=4.0, making this pixel incorrectly transparent.
	if got := img.RGBAAt(4, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("fractional path object bounds were rounded before Pattern sampling: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("Pattern content outside its fractional target-relative span should be transparent: %#v", got)
	}
}

// Consolidated from pattern_href_inheritance_test.go
// Pattern href template inheritance, coordinate modes, and child/style semantics.

// ---- Merged from pattern_href_descriptive_children_inheritance_test.go ----

func TestPatternHrefDescriptiveChildrenInheritContentButDrawableChildrenReplaceIt(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="descriptive" href="#base">
				<title>Inherited drawing remains active</title>
				<desc>Descriptive children do not replace paint content</desc>
				<metadata>metadata payload</metadata>
			</pattern>
			<pattern id="drawable" href="#base">
				<title>Own drawing replaces inherited drawing</title>
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#descriptive)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#drawable)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("descriptive-only children should inherit the base red drawing, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("own drawable child should replace inherited content with blue, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("replacing content should not retain the inherited full-tile red rectangle, got %#v", got)
	}
}


func TestPatternHrefMultiLevelShadowContentUsesNearestNonDescriptiveTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base">
				<title>Middle has no drawable children</title>
				<metadata>Descriptive content does not replace base drawing</metadata>
			</pattern>
			<pattern id="leaf" href="#middle"/>
			<pattern id="override" href="#base">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="leaf-override" href="#override"/>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#leaf)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#leaf-override)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#base)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("leaf should recursively clone base content through descriptive-only middle, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Errorf("leaf should clone nearest template with drawable content, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Errorf("nearest template's own content should replace base content, got %#v", got)
	}
	if got := img.RGBAAt(9, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("base template should remain independently renderable, got %#v", got)
	}
}

// ---- Merged from pattern_href_geometry_test.go ----

func TestPatternHrefInheritsTileGeometryAndTransform(t *testing.T) {
	tests := []struct {
		name         string
		derivedAttrs string
		paintedX     []int
		transparentX []int
		paintedY     []int
		transparentY []int
		sampleYAtX   int
	}{
		{
			name:         "inherits x y width height and patternTransform",
			paintedX:     []int{2, 3, 6, 7, 10, 11},
			transparentX: []int{0, 1, 4, 5, 8, 9},
			paintedY:     []int{2, 3, 6, 7},
			transparentY: []int{0, 1, 4, 5},
			sampleYAtX:   2,
		},
		{
			name:         "derived x and patternTransform override inherited values",
			derivedAttrs: ` x="0" patternTransform="translate(0 0)"`,
			paintedX:     []int{0, 1, 4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7, 10, 11},
			paintedY:     []int{2, 6},
			transparentY: []int{0, 3, 4, 7},
			sampleYAtX:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="4" patternTransform="translate(1 1)">
						<rect width="2" height="2" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"` + tt.derivedAttrs + `/>
				</defs>
				<rect width="12" height="8" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at x=%d, got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				got := img.RGBAAt(x, 2)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at x=%d, got %#v", x, got)
				}
			}
			for _, y := range tt.paintedY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at y=%d, got %#v", y, got)
				}
			}
			for _, y := range tt.transparentY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at y=%d, got %#v", y, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_mixed_coordinate_modes_test.go ----

func TestPatternHrefInheritsMixedCoordinateModes(t *testing.T) {
	tests := []struct {
		name          string
		svg           string
		width         int
		height        int
		paintedX      []int
		transparentX  []int
		y             int
		red           bool
	}{
		{
			name: "user-space tile with inherited object-bounding-box content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
						<rect width="0.25" height="1" fill="blue"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 8, height: 4,
			paintedX: []int{0, 4},
			transparentX: []int{2, 6},
			y: 2,
		},
		{
			name: "object-bounding-box tile with inherited user-space content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width="0.5" height="1">
						<rect width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 6},
			transparentX: []int{4, 8},
			y: 2,
			red: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, tt.y)
				if got.A < 240 {
					t.Errorf("inherited mixed-coordinate Pattern did not paint at (%d,%d): %#v", x, tt.y, got)
					continue
				}
				if tt.red && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,%d): %#v", x, tt.y, got)
				}
				if !tt.red && got.B < 240 {
					t.Errorf("expected inherited blue content at (%d,%d): %#v", x, tt.y, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, tt.y); got.A != 0 {
					t.Errorf("expected transparent inherited tile gap at (%d,%d): %#v", x, tt.y, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_attribute_overrides_test.go ----

func TestPatternHrefMultiLevelAttributeOverridesComposeByNearestDefinition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" x="1" width="3"/>
			<pattern id="leaf" href="#middle" y="1" height="2"/>
		</defs>
		<rect width="8" height="6" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			wantPaint := x%3 == 1 && y%2 == 1
			got := img.RGBAAt(x, y)
			if wantPaint {
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited x/width/y/height values should paint at (%d,%d), got %#v", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("overridden multi-level tile should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}


func TestPatternHrefMultiLevelViewBoxAspectRatioAndTransformInheritByNearestDefinition(t *testing.T) {
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "viewBox": "10 20 30 40", "preserveAspectRatio": "xMinYMin meet",
		"patternTransform": "translate(2 3)",
	}}
	middle := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "middle", "href": "#base", "preserveAspectRatio": "xMaxYMax slice",
		"patternTransform": "rotate(15)",
	}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "leaf", "href": "#middle", "viewBox": "1 2 3 4",
	}}
	ids := map[string]*svgNode{"base": base, "middle": middle, "leaf": leaf}

	resolved, ok := resolvePatternDefinition(leaf, ids, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("multi-level Pattern viewBox/aspect-ratio inheritance failed")
	}
	if got, want := resolved.attrs["viewBox"], "1 2 3 4"; got != want {
		t.Fatalf("nearest viewBox = %q, want %q", got, want)
	}
	if got, want := resolved.attrs["preserveAspectRatio"], "xMaxYMax slice"; got != want {
		t.Fatalf("nearest preserveAspectRatio = %q, want %q", got, want)
	}
	if got, want := resolved.attrs["patternTransform"], "rotate(15)"; got != want {
		t.Fatalf("nearest patternTransform = %q, want %q", got, want)
	}
}

func TestPatternHrefInheritsViewBoxAndAspectRatioFromBase(t *testing.T) {
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "viewBox": "10 20 30 40", "preserveAspectRatio": "xMidYMid meet",
	}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{"id": "leaf", "href": "#base"}}
	resolved, ok := resolvePatternDefinition(leaf, map[string]*svgNode{"base": base}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("Pattern failed to inherit base definition")
	}
	if got := resolved.attrs["viewBox"]; got != "10 20 30 40" {
		t.Fatalf("inherited viewBox = %q, want %q", got, "10 20 30 40")
	}
	if got := resolved.attrs["preserveAspectRatio"]; got != "xMidYMid meet" {
		t.Fatalf("inherited preserveAspectRatio = %q, want %q", got, "xMidYMid meet")
	}
}


func TestPatternHrefMultiLevelAttributeResolutionPreservesLeafContent(t *testing.T) {
	baseContent := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	leafContent := &svgNode{name: "circle", attrs: map[string]string{"fill": "blue"}}
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "x": "1", "y": "2", "width": "8", "height": "9",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}, children: []*svgNode{baseContent}}
	middle := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "middle", "href": "#base", "x": "3",
	}, children: []*svgNode{{name: "title"}}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "leaf", "href": "#middle", "y": "4",
	}, children: []*svgNode{leafContent}}

	resolved, ok := resolvePatternDefinition(leaf, map[string]*svgNode{
		"base": base, "middle": middle, "leaf": leaf,
	}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("multi-level Pattern template resolution failed")
	}
	want := map[string]string{
		"x": "3", "y": "4", "width": "8", "height": "9",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}
	for key, value := range want {
		if got := resolved.attrs[key]; got != value {
			t.Errorf("resolved %s = %q, want nearest template value %q", key, got, value)
		}
	}
	if len(resolved.children) != 1 || resolved.children[0] != leafContent {
		t.Fatalf("leaf drawable content must replace inherited template content: %#v", resolved.children)
	}
}

func TestPatternEmptySVG2HrefSuppressesXLinkTemplateFallback(t *testing.T) {
	baseContent := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "width": "8", "height": "8", "patternUnits": "userSpaceOnUse",
	}, children: []*svgNode{baseContent}}
	leafContent := &svgNode{name: "circle", attrs: map[string]string{"fill": "blue"}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "leaf", "href": "", "xlink:href": "#base",
	}, children: []*svgNode{leafContent}}

	resolved, ok := resolvePatternDefinition(leaf, map[string]*svgNode{
		"base": base, "leaf": leaf,
	}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("empty SVG2 href should leave the local Pattern valid")
	}
	if _, exists := resolved.attrs["width"]; exists {
		t.Fatal("empty SVG2 href must suppress xlink:href template inheritance")
	}
	if len(resolved.children) != 1 || resolved.children[0] != leafContent {
		t.Fatalf("local drawable content was replaced by XLink template content: %#v", resolved.children)
	}
}

func TestPatternSelfContainedDefinitionIgnoresCyclicOptionalHref(t *testing.T) {
	content := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	node := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "self-contained", "href": "#other",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{content}}
	other := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "other", "href": "#self-contained",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
		"x": "0", "y": "0", "width": "8", "height": "8",
	}}

	resolved, ok := resolvePatternDefinition(node, map[string]*svgNode{
		"self-contained": node, "other": other,
	}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("self-contained Pattern should not depend on its optional cyclic href")
	}
	for key, want := range map[string]string{
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
		"x": "0", "y": "0", "width": "4", "height": "4",
	} {
		if got := resolved.attrs[key]; got != want {
			t.Errorf("local %s = %q, want %q", key, got, want)
		}
	}
	if len(resolved.children) != 1 || resolved.children[0] != content {
		t.Fatalf("self-contained Pattern lost local drawable content: %#v", resolved.children)
	}
}

func TestPatternInvalidOptionalHrefKeepsOwnContentWhenAttributesAreMissing(t *testing.T) {
	content := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	node := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "self", "href": "#missing", "width": "4", "height": "4",
		"patternUnits": "userSpaceOnUse",
	}, children: []*svgNode{content}}

	resolved, ok := resolvePatternDefinition(node, map[string]*svgNode{"self": node}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("an invalid optional template reference must not invalidate the Pattern")
	}
	if len(resolved.children) != 1 || resolved.children[0] != content {
		t.Fatalf("own drawable content must survive an invalid optional href: %#v", resolved.children)
	}
	if _, exists := resolved.attrs["x"]; exists {
		t.Fatal("missing x must remain absent so the initial value is applied")
	}
}

// ---- Merged from pattern_href_multilevel_coordinate_units_test.go ----

func TestPatternHrefMultiLevelCoordinateUnitOverrides(t *testing.T) {
	tests := []struct {
		name string
		svg string
		width, height int
		paintedX []int
		transparentX []int
		wantRed bool
	}{
		{
			name: "middle overrides inherited patternUnits while content units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
						x="0" y="0" width="50%" height="100%">
						<rect x="0" y="0" width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7},
			wantRed: true,
		},
		{
			name: "middle overrides inherited patternContentUnits while tile units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
						x="0" y="0" width="4" height="4">
						<rect x="0" y="0" width="25%" height="100%" fill="blue"/>
					</pattern>
					<pattern id="middle" href="#base" patternContentUnits="userSpaceOnUse"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 4, 5, 6, 8, 9},
			transparentX: []int{3, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.A < 240 {
					t.Errorf("inherited coordinate units did not paint at (%d,2): %#v", x, got)
					continue
				}
				if tt.wantRed && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,2): %#v", x, got)
				}
				if !tt.wantRed && got.B < 240 {
					t.Errorf("expected overridden blue content at (%d,2): %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("coordinate-unit override painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_inheritance_test.go ----

func TestPatternHrefMultiLevelInheritanceCombinesNearestAttributesAndBaseChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" width="2"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	for _, x := range []int{0, 1, 2, 3, 4, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("multi-level Pattern should inherit nearest width and base children; pixel x=%d = %#v", x, got)
		}
	}
}

// ---- Merged from pattern_href_style_inheritance_test.go ----

func TestPatternHrefDoesNotCopyTemplatePresentationAttributes(t *testing.T) {
	tests := []struct {
		name        string
		derivedFill string
		want        string
	}{
		{name: "inherits from derived Pattern ancestors", want: "green"},
		{name: "derived Pattern presentation attribute wins", derivedFill: ` fill="blue"`, want: "blue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<g fill="green">
					<defs>
						<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red">
							<rect width="2" height="4"/>
						</pattern>
						<pattern id="derived" href="#base"` + tt.derivedFill + `/>
				</defs>
				</g>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(0, 2)
			switch tt.want {
			case "green":
				if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
					t.Fatalf("template fill must not override derived Pattern ancestor fill; got %#v", got)
				}
			case "blue":
				if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
					t.Fatalf("derived Pattern fill should override its ancestor; got %#v", got)
				}
			}
			if gap := img.RGBAAt(3, 2); gap.A != 0 {
				t.Fatalf("transparent template tile gap was unexpectedly painted: %#v", gap)
			}
		})
	}
}

func TestPatternHrefMultiLevelShadowContentUsesLeafHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<g fill="green" color="#00aa00">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red" color="red">
					<rect x="0" width="1" height="4"/>
					<rect x="1" width="1" height="4" fill="currentColor"/>
					<rect x="2" width="1" height="4" fill="blue"/>
				</pattern>
				<pattern id="middle" href="#base" style="fill: purple; color: purple"/>
				<pattern id="leaf" href="#middle"/>
			</defs>
		</g>
		<rect width="8" height="4" fill="url(#leaf)" color="red"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		x    int
		want string
	}{
		{x: 0, want: "green"},
		{x: 1, want: "currentColor from leaf ancestor"},
		{x: 2, want: "explicit child blue"},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 2)
		switch tc.want {
		case "green":
			if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("multi-level template content should inherit leaf ancestor fill at x=%d; got %#v", tc.x, got)
			}
		case "currentColor from leaf ancestor":
			if got.G < 150 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("currentColor in cloned content should resolve against leaf host ancestry at x=%d; got %#v", tc.x, got)
			}
		case "explicit child blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("explicit child presentation attribute should override inherited host style at x=%d; got %#v", tc.x, got)
			}
		}
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("unpainted area of the cloned template tile should remain transparent: %#v", gap)
	}
}

// --- Consolidated from pattern_href_multilevel_viewbox_render_test.go ---
func TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="none">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" preserveAspectRatio="xMidYMid meet"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base supplies viewBox through two href edges. The middle overrides
	// preserveAspectRatio, so the 4x2 viewBox is centered vertically in the
	// 4x4 tile (meet), rather than stretched vertically (none).
	for _, x := range []int{0, 4} {
		for _, y := range []int{1, 2} {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("inherited viewBox with nearest preserveAspectRatio should paint at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, y := range []int{0, 3} {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("meet alignment should leave vertical tile margin at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}


func TestPatternHrefLeafPreserveAspectRatioOverridesMiddleViewBox(t *testing.T) {
	inherited := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="10 20 4 2" preserveAspectRatio="none">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
		<pattern id="middle" href="#base" viewBox="20 30 2 4"/>
		<pattern id="leaf" href="#middle" preserveAspectRatio="xMaxYMin slice"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="20 30 2 4" preserveAspectRatio="xMaxYMin slice">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit effective definition): %v", err) }
	got, err := Render(inherited, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(multi-level href definition): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternNegativeViewBoxExtentActsAsUnspecified(t *testing.T) {
	cases := []struct {
		name, viewBox string
	}{
		{name: "negative width", viewBox: "0 0 -4 4"},
		{name: "negative height", viewBox: "0 0 4 -4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="` + tc.viewBox + `">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
			got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternNegativeViewBoxExtentFallsBackToContextualContentUnits(t *testing.T) {
	withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4" viewBox="0 0 -4 4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
	got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternInvalidPreserveAspectRatioUsesInitialValue(t *testing.T) {
	cases := []struct { name, preserve string }{
		{name: "removed defer keyword", preserve: "defer xMaxYMax slice"},
		{name: "invalid meet-or-slice keyword", preserve: "xMaxYMax stretch"},
		{name: "too many tokens", preserve: "xMaxYMax slice extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4" preserveAspectRatio="` + tc.preserve + `">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			defaultPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(defaultPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(default preserveAspectRatio): %v", err) }
			got, err := Render(withInvalidPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(invalid preserveAspectRatio): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	withSlice := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none slice">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutMode := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutMode, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none): %v", err) }
	got, err := Render(withSlice, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none slice): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

// ---- Merged from pattern_href_multilevel_viewbox_content_units_test.go ----

func TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				patternContentUnits="objectBoundingBox">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" viewBox="0 0 4 2" preserveAspectRatio="none"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// patternContentUnits comes from the base, while viewBox comes from the
	// middle. The inherited viewBox establishes the child coordinate system,
	// so the 1-unit-wide rectangle stays 1px wide instead of being scaled to
	// the full 4px object-bounding-box tile.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("viewBox content should paint the narrow inherited child at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, dx := range []int{1, 2, 3} {
			if got := img.RGBAAt(x+dx, 2); got.A != 0 {
				t.Errorf("inherited patternContentUnits must not scale content under viewBox at (%d,2): %#v", x+dx, got)
			}
		}
	}
}

// --- Consolidated from pattern_href_references_test.go ---
// Pattern href reference validity, precedence, cycle, depth, and fallback behavior.

// ---- Merged from pattern_href_initial_values_test.go ----

func TestPatternHrefInvalidTailUsesPatternInitialValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" href="#missing" width="50%" height="100%">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// With no inherited patternUnits, the initial value is objectBoundingBox:
	// 50% of the 8px target gives a 4px tile. patternContentUnits defaults to
	// userSpaceOnUse, so the 2px child occupies half of each tile.
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("initial-value tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("initial-value content coordinate system should leave tile gap at x=%d transparent, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_href_invalid_intermediate_reference_test.go ----

func TestPatternHrefInvalidIntermediateReferencePreservesOwnContentAndIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="broken" href="#missing" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="derived" href="#broken" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#derived)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render should tolerate an invalid intermediate Pattern reference: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("invalid intermediate template href must not discard the derived Pattern's own red content: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern should remain renderable, got %#v", got)
	}
}

// ---- Merged from pattern_href_invalid_precedence_test.go ----

func TestPatternInvalidHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "empty href attribute", href: ""},
		{name: "whitespace-only href attribute", href: "   "},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="red"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				xmlns:xlink="http://www.w3.org/1999/xlink"
				width="8" height="4" viewBox="0 0 8 4">
				<defs>
					` + tt.extra + `
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="blue"/>
					</pattern>
					<pattern id="derived" href="` + tt.href + `" xlink:href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("invalid authoritative href must not fall back to xlink:href; pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}

// ---- Merged from pattern_href_invalid_reference_test.go ----

func TestPatternHrefRejectsUnresolvedReferences(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "target is not a pattern", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="blue"/>`},
		{name: "external target is unsupported", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="derived" href="` + tt.href + `" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("unresolved Pattern href must fail closed, got %#v", got)
			}
		})
	}
}

// ---- Merged from pattern_href_precedence_test.go ----

func TestPatternHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="href-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="xlink-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#href-base" xlink:href="#xlink-base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	got := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("unprefixed href should take precedence over xlink:href: %#v", got)
	}
	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}

// DEV-896 regression: cached Pattern summaries must accept a path whose
// deepest reference is exactly maxSVGReferenceDepth, matching the live use
// traversal budget. Only paths strictly beyond the limit are rejected.
// TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent verifies that
// a cached Pattern's href-plus-use dependency height is charged to its caller.
func TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent(t *testing.T) {
	build := func(hrefFrames, useFrames int, outerFirst bool) map[string]*svgPattern {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		ids := make(map[string]*svgNode)
		outer := &svgNode{name: "pattern", attrs: map[string]string{
			"id": "cached-href-outer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
		}, children: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#cached-href-0)",
		}}}}
		ids["cached-href-outer"] = outer
		if outerFirst {
			root.children = append(root.children, outer)
		}
		for i := 0; i <= hrefFrames; i++ {
			attrs := map[string]string{"id": fmt.Sprintf("cached-href-%d", i)}
			node := &svgNode{name: "pattern", attrs: attrs}
			if i < hrefFrames {
				attrs["href"] = fmt.Sprintf("#cached-href-%d", i+1)
			} else {
				attrs["patternUnits"] = "userSpaceOnUse"
				attrs["width"], attrs["height"] = "1", "1"
				node.children = []*svgNode{{name: "use", attrs: map[string]string{"href": "#cached-href-use-0"}}}
			}
			ids[attrs["id"]] = node
			root.children = append(root.children, node)
		}
		for i := 0; i < useFrames; i++ {
			id := fmt.Sprintf("cached-href-use-%d", i)
			var children []*svgNode
			if i+1 < useFrames {
				children = []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#cached-href-use-%d", i+1)}}}
			} else {
				children = []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "red"}}}
			}
			group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
			ids[id] = group
			root.children = append(root.children, group)
		}
		if !outerFirst {
			root.children = append(root.children, outer)
		}
		patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
		defer release()
		return patterns
	}
	for _, order := range []struct {
		name string
		outerFirst bool
	}{
		{name: "outer builds cached dependency", outerFirst: true},
		{name: "dependency cached before outer", outerFirst: false},
	} {
		t.Run(order.name, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				hrefFrames int
				wantOuter bool
			}{
				{name: "combined exact boundary", hrefFrames: maxSVGReferenceDepth - 2, wantOuter: true},
				{name: "cached dependency one over", hrefFrames: maxSVGReferenceDepth - 1, wantOuter: false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					patterns := build(tc.hrefFrames, 1, order.outerFirst)
					if got := patterns["cached-href-outer"] != nil; got != tc.wantOuter {
						t.Fatalf("outer Pattern available = %v, want %v", got, tc.wantOuter)
					}
					if patterns["cached-href-0"] == nil {
						t.Fatal("inner href/use dependency should remain available at its own valid depth")
					}
				})
			}
		})
	}
}

// ---- Merged from pattern_href_reference_depth_test.go ----

func makePatternHrefChain(length int) (*svgNode, map[string]*svgNode) {
	ids := make(map[string]*svgNode, length)
	for i := 0; i < length; i++ {
		attrs := map[string]string{"id": fmt.Sprintf("p%d", i)}
		if i+1 < length {
			attrs["href"] = fmt.Sprintf("#p%d", i+1)
		}
		ids[attrs["id"]] = &svgNode{name: "pattern", attrs: attrs}
	}
	return ids["p0"], ids
}

func TestPatternHrefReferenceDepthAcceptsLimitAndStopsInheritanceBeyondLimit(t *testing.T) {
	t.Run("at limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth)
		resolved, ok := resolvePatternDefinition(root, ids, make(map[string]bool))
		if !ok || resolved == nil {
			t.Fatalf("Pattern href chain at depth limit %d should resolve", maxSVGReferenceDepth)
		}
	})

	t.Run("over limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth + 1)
		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(root, ids, visiting)
		if !ok || resolved == nil {
			t.Fatalf("local Pattern should remain usable when its optional href chain exceeds depth %d", maxSVGReferenceDepth)
		}
		if _, exists := resolved.attrs["width"]; exists {
			t.Fatal("width must remain unresolved after the over-depth template chain is stopped")
		}
		if len(visiting) != 0 {
			t.Fatalf("resolution leaked %d entries in the visiting set", len(visiting))
		}

		independent := &svgNode{name: "pattern", attrs: map[string]string{"id": "independent"}}
		ids["independent"] = independent
		resolved, ok = resolvePatternDefinition(independent, ids, visiting)
		if !ok || resolved == nil {
			t.Fatal("independent Pattern should resolve after an over-depth chain is rejected")
		}
	})
}


func FuzzResolvePatternDefinitionTerminatesAndCleansVisiting(f *testing.F) {
	f.Add([]byte{0})
	f.Add([]byte{1, 2, 3, 0, 4, 5, 6, 7})
	f.Add([]byte{255, 254, 253, 252, 251, 250, 249, 248})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, edges []byte) {
		// Bound graph construction so fuzzing explores resolver behavior,
		// rather than spending time allocating enormous synthetic documents.
		if len(edges) > maxSVGReferenceDepth*2 {
			t.Skip()
		}
		count := len(edges)
		if count == 0 {
			count = 1
		}
		ids := make(map[string]*svgNode, count)
		nodes := make([]*svgNode, count)
		for i := range nodes {
			id := fmt.Sprintf("fuzz-%d", i)
			nodes[i] = &svgNode{name: "pattern", attrs: map[string]string{"id": id}}
			ids[id] = nodes[i]
		}
		for i := range nodes {
			if i >= len(edges) || edges[i] == 0 {
				continue
			}
			target := int(edges[i]) % count
			nodes[i].attrs["href"] = "#fuzz-" + fmt.Sprint(target)
		}

		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("resolver leaked %d visiting entries after resolution (ok=%v resolved=%v)", len(visiting), ok, resolved != nil)
		}
		if ok != (resolved != nil) {
			t.Fatalf("resolver returned inconsistent result: ok=%v resolved=%v", ok, resolved != nil)
		}

		// Reusing the same visiting map must not inherit stale cycle state.
		resolvedAgain, okAgain := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("second resolution leaked %d visiting entries", len(visiting))
		}
		if okAgain != ok || (resolvedAgain != nil) != (resolved != nil) {
			t.Fatalf("resolution changed across identical calls: first=(%v,%v) second=(%v,%v)",
				ok, resolved != nil, okAgain, resolvedAgain != nil)
		}
	})
}

// ---- Merged from pattern_href_self_contained_test.go ----

func TestSelfContainedPatternDoesNotRequireHrefResolution(t *testing.T) {
	tests := []struct {
		name string
		href string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="1" height="1"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="self" href="` + tt.href + `"
						x="0" y="0" width="4" height="4"
						patternUnits="userSpaceOnUse"
						patternContentUnits="userSpaceOnUse"
						patternTransform="translate(0 0)"
						viewBox="0 0 4 4"
						preserveAspectRatio="none">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#self)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(2, 2)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("self-contained Pattern must render without resolving optional href: %#v", got)
			}
		})
	}
}

// ---- Merged from pattern_href_three_node_cycle_test.go ----

func TestPatternHrefThreeNodeCyclePreservesOwnContentAndIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="a" href="#b" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="b" href="#c"/>
			<pattern id="c" href="#a"/>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("three-node Pattern href cycle should fail safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("cyclic optional href must not discard the current Pattern's own red content: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern should still paint after cycle resolution: %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("independent Pattern transparent tile gap was lost: %#v", got)
	}
}

// ---- Merged from pattern_href_whitespace_fallback_test.go ----

func TestPatternWhitespaceHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="   " xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("present whitespace href must suppress legacy fallback; pixel (%d,%d) = %#v", x, y, got)
			}
		}
	}
}

func TestPatternUsesXLinkHrefWhenHrefAttributeIsAbsent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(0, 2)
	if got.B < 240 || got.A < 240 {
		t.Fatalf("xlink:href should be used when href is absent: %#v", got)
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}

// --- Consolidated from pattern_href_transforms_test.go ---
// Pattern href transform inheritance and CSS transform interactions.

// ---- Merged from pattern_href_css_transform_test.go ----

func renderPatternHrefCSSTransformFixture(t *testing.T, baseAttrs, leafAttrs string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" `+baseAttrs+`>
				<rect width="2" height="4" fill="#ff0000"/>
			</pattern>
			<pattern id="leaf" href="#base" `+leafAttrs+`/>
		</defs>
		<rect width="16" height="8" fill="url(#leaf)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func TestPatternHrefDoesNotCopyReferencedInlineCSSTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `style="transform: translate(2px, 0px)"`, "")
	if got := img.RGBAAt(0, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern should use its own default transform, got %#v at original tile origin", got)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("referenced Pattern inline style must not be copied through href, got %#v at translated position", got)
	}
}

func TestPatternHrefOwnInlineCSSTransformOverridesInheritedPatternTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `patternTransform="translate(6 0)"`, `style="transform: translate(2px, 0px)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("referencing Pattern CSS transform should move its tile, got %#v at original position", got)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern CSS transform should override the inherited presentation attribute, got %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("inherited patternTransform should not override the referencing Pattern CSS property, got %#v", got)
	}
}

// ---- Merged from pattern_href_multilevel_transform_test.go ----

func TestPatternHrefMultiLevelPatternTransformOverrides(t *testing.T) {
	tests := []struct {
		name            string
		baseTransform   string
		middleTransform string
		leafTransform   string
		redX            []int
		transparentX    []int
	}{
		{
			name:            "middle overrides base and leaf inherits middle",
			baseTransform:   "translate(1 0)",
			middleTransform: "translate(2 0)",
			redX:            []int{2, 6},
			transparentX:    []int{0, 1, 3, 4, 5, 7},
		},
		{
			name:          "leaf overrides base through an attribute-free middle",
			baseTransform: "translate(1 0)",
			leafTransform: "translate(3 0)",
			redX:          []int{3, 7},
			transparentX:  []int{0, 1, 2, 4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseAttr := ""
			if tt.baseTransform != "" {
				baseAttr = ` patternTransform="` + tt.baseTransform + `"`
			}
			middleAttr := ""
			if tt.middleTransform != "" {
				middleAttr = ` patternTransform="` + tt.middleTransform + `"`
			}
			leafAttr := ""
			if tt.leafTransform != "" {
				leafAttr = ` patternTransform="` + tt.leafTransform + `"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"` + baseAttr + `>
						<rect width="1" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base"` + middleAttr + `/>
					<pattern id="leaf" href="#middle"` + leafAttr + `/>
				</defs>
				<rect width="8" height="4" fill="url(#leaf)"/>
			</svg>`

			img, err := Render([]byte(svg), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.redX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited patternTransform should paint red at (%d,2), got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("overridden patternTransform painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_transform_viewbox_test.go ----

func TestPatternHrefMultiLevelTransformComposesWithInheritedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base contributes the viewBox content mapping; the middle contributes
	// tile placement. The leaf must inherit both independently. The viewBox
	// scales the child to 2px wide, then patternTransform shifts the repeated
	// tile origin by 2px without changing the content mapping.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("inherited viewBox and patternTransform should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("tile placement transform should leave x=%d transparent, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_marker_test.go
// Source: pattern_marker_test.go
// Source: pattern_marker_context_absolute_phase_test.go
// markerPatternPhaseFixture creates a four-pixel tile with an opaque first
// half and a transparent second half. The exact sample positions below are
// selected away from pixel boundaries so a phase shift cannot pass by chance.
func markerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: 0, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, d: 1}, opacity: 1,
		tile: tile,
	}
}

func assertMarkerPatternPhaseColor(t *testing.T, got color.Color, wantPaint bool, label string) {
	t.Helper()
	if got == nil {
		if wantPaint {
			t.Fatalf("%s: got nil paint, want opaque red tile band", label)
		}
		return
	}
	r, g, b, a := got.RGBA()
	if wantPaint {
		if r < 0xf000 || g != 0 || b != 0 || a < 0xf000 {
			t.Fatalf("%s: got RGBA16(%d,%d,%d,%d), want opaque red tile band", label, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: got alpha %d, want transparent tile gap", label, a)
	}
}

func TestUserSpaceMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("userSpaceOnUse")
	// A rotated/sheared, non-uniform affine transform composed with a
	// non-commuting Pattern transform exercises inverse mapping and phase.
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	base := host.mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .25, paint: true},
		{name: "transparent gap", x: 1.75, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, floatBounds{}, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}

func TestObjectBoundingBoxMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("objectBoundingBox")
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true}
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	bbox := matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	base := host.mul(bbox).mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .125, paint: true},
		{name: "transparent gap", x: .375, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, bounds, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}

// Source: pattern_marker_context_bbox_percentage_origin_test.go
// For objectBoundingBox Pattern units, percentage x/y values are fractions of
// the target's object bounding box. Compare percentage syntax with the
// equivalent unit-interval numbers for both Marker context-paint channels.
func TestMarkerContextPaintObjectBoundingBoxPatternPercentageOrigin(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		fraction   string
	}{
		{
			name:       "x percentage",
			percentage: `x="25%" y="0"`,
			fraction:   `x=".25" y="0"`,
		},
		{
			name:       "y percentage",
			percentage: `x="0" y="50%"`,
			fraction:   `x="0" y=".5"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			fraction:   `x=".25" y=".5"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
			<rect x="0" y="0" width="24" height="12" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				fraction := renderMultiHostMarkerPatternFixture(t, makePattern(tc.fraction), channel.paint)
				if !bytes.Equal(percentage, fraction) {
					t.Fatalf("objectBoundingBox Pattern percentage origin differs from equivalent fraction (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" percentage-origin Pattern")
			})
		}
	}
}

// Source: pattern_marker_context_default_origin_test.go
// SVG Pattern x and y default to zero. Exercise each omitted coordinate
// independently through both Marker context-paint channels.
func TestMarkerContextPaintPatternOriginDefaultsToZero(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name          string
		omittedOrigin string
		explicitZero  string
	}{
		{
			name:          "x defaults to zero",
			omittedOrigin: `y=".25"`,
			explicitZero:  `x="0" y=".25"`,
		},
		{
			name:          "y defaults to zero",
			omittedOrigin: `x=".25"`,
			explicitZero:  `x=".25" y="0"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				makePattern := func(origin string) string {
					return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
						<!-- patternContentUnits is userSpaceOnUse: cover the host document-space
					     coordinates so the test observes the origin rather than an off-host tile. -->
						<rect x="0" y="0" width="24" height="12" fill="red"/>
					</pattern>`
				}
				omitted := renderMultiHostMarkerPatternFixture(t, makePattern(tc.omittedOrigin), channel.paint)
				explicit := renderMultiHostMarkerPatternFixture(t, makePattern(tc.explicitZero), channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern origin coordinate does not match zero default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" Pattern origin default")
			})
		}
	}
}

// Source: pattern_marker_context_default_units_render_test.go
// Pattern defaults are patternUnits="objectBoundingBox" and
// patternContentUnits="userSpaceOnUse". Compare omitted attributes with
// explicit defaults through each Marker contextual paint channel.
func renderDefaultUnitMarkerPattern(t *testing.T, units string, hostPaint string) []byte {
	t.Helper()
	pattern := `<pattern id="paint" ` + units + ` width=".5" height=".5">
		<!-- patternContentUnits defaults to userSpaceOnUse: cover the host
		     document-space coordinates rather than the normalized object box. -->
		<rect x="0" y="0" width="24" height="12" fill="red"/>
	</pattern>`
	return renderMultiHostMarkerPatternFixture(t, pattern, hostPaint)
}

func TestMarkerContextFillPatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="url(#paint)" stroke="none"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="url(#paint)" stroke="none"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-fill")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-fill Pattern")
}

func TestMarkerContextStrokePatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="none" stroke="url(#paint)" stroke-width="2"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="none" stroke="url(#paint)" stroke-width="2"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-stroke")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-stroke Pattern")
}

// Source: pattern_marker_context_fractional_phase_render_test.go
// renderMarkerFractionalPatternOrigin renders contextual Pattern paint through
// a Marker. The two origins used below differ by exactly one tile period.
func renderMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="0" width="2.5" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(fractional Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: Pattern origins separated by exactly one 2.5-unit period produced different pixel buffers", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "context-fill")
}

func TestMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width="0.2"`, "context-stroke", "context-stroke")
}

// Source: pattern_marker_context_href_render_test.go
func TestHrefDerivedPatternFillFlowsIntoMarkerContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="url(#derived)" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("marker context-fill from href-derived Pattern host = %#v, want opaque red", got)
	}
}

func TestHrefDerivedPatternStrokeFlowsIntoMarkerContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="url(#derived)" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("marker context-stroke from href-derived Pattern host = %#v, want opaque blue", got)
	}
}

// Source: pattern_marker_context_individual_default_units_test.go
// Keep each omitted attribute independent: a combined omitted-vs-explicit
// comparison alone cannot identify which Pattern default was exercised.
func TestMarkerContextPaintPatternUnitDefaultsIndependently(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name             string
		omittedUnits     string
		explicitUnits    string
	}{
		{
			name:          "patternUnits defaults to objectBoundingBox",
			omittedUnits:  `patternContentUnits="userSpaceOnUse"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
		{
			name:          "patternContentUnits defaults to userSpaceOnUse",
			omittedUnits:  `patternUnits="objectBoundingBox"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				omitted := renderDefaultUnitMarkerPattern(t, tc.omittedUnits, channel.paint)
				explicit := renderDefaultUnitMarkerPattern(t, tc.explicitUnits, channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern attribute does not match its SVG default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" individual Pattern default")
			})
		}
	}
}

// Source: pattern_marker_context_instance_bounds_render_test.go
func renderMultiHostMarkerPatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}


func assertPatternPixelsHaveColor(t *testing.T, pixels []byte, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for i := 0; i+3 < len(pixels); i += 4 {
		r, g, b, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if a > 0 && r == red && g == green && b == blue {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected at least one opaque pixel with RGBA(%d,%d,%d,255)", label, red, green, blue)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-stroke)")
	}
}


func TestObjectBoundingBoxPatternMarkerContextFillCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-stroke)")
	}
}



func TestObjectBoundingBoxPatternMarkerContextFillTransformOverrideChangesOutput(t *testing.T) {
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeTransformOverrideChangesOutput(t *testing.T) {
	// A full-tile child produces a seamless solid pattern, so translations
	// cannot change its pixels. Keep a transparent gap to expose the phase.
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".25" height=".25" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".25" height=".25" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-stroke)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillNoneResetChangesOutput(t *testing.T) {
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeNoneResetChangesOutput(t *testing.T) {
	// Leave a transparent half-tile gap: a solid rect matching the tile size
	// repeats seamlessly, making patternTransform translations unobservable.
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".25" height=".25" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".25" height=".25" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-stroke)")
	}
}



func renderTransformedMultiHostUserSpacePatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	return renderTransformedMultiHostUserSpacePatternFixtureOrder(t, patternDefinition, paintAttribute, false)
}

func renderTransformedMultiHostUserSpacePatternFixtureOrder(t *testing.T, patternDefinition, paintAttribute string, reverseHosts bool) []byte {
	t.Helper()
	hosts := `<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	if reverseHosts {
		hosts = `<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<g transform="translate(2 1) scale(1.2)">` + hosts + `</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestUserSpacePatternMarkerContextFillKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(0.125 0)"><rect width="1.5" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	foundOpaqueRed := false
	var opaque, redDominant int
	minX, minY, maxX, maxY := 24, 12, -1, -1
	for i := 0; i+3 < len(derived); i += 4 {
		r, g, b, a := derived[i], derived[i+1], derived[i+2], derived[i+3]
		if a == 0 { continue }
		x, y := (i/4)%24, (i/4)/24
		opaque++
		if x < minX { minX = x }; if x > maxX { maxX = x }
		if y < minY { minY = y }; if y > maxY { maxY = y }
		if r > g*2 && r > b*2 { redDominant++ }
		if r == 255 && g == 0 && b == 0 && a == 255 { foundOpaqueRed = true }
	}
	if !foundOpaqueRed {
		t.Fatalf("userSpaceOnUse transformed context-fill derived Pattern: no opaque red pixel; opaque=%d red-dominant=%d bounds=[%d,%d]-[%d,%d]", opaque, redDominant, minX, minY, maxX, maxY)
	}
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-fill output")
	}
}

func TestUserSpacePatternMarkerContextStrokeKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(1 0)"><rect width="1.5" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	foundOpaqueBlue := false
	var opaque, blueDominant int
	minX, minY, maxX, maxY := 24, 12, -1, -1
	for i := 0; i+3 < len(derived); i += 4 {
		r, g, b, a := derived[i], derived[i+1], derived[i+2], derived[i+3]
		if a == 0 { continue }
		x, y := (i/4)%24, (i/4)/24
		opaque++
		if x < minX { minX = x }; if x > maxX { maxX = x }
		if y < minY { minY = y }; if y > maxY { maxY = y }
		if b > r*2 && b > g*2 { blueDominant++ }
		if r == 0 && g == 0 && b == 255 && a == 255 { foundOpaqueBlue = true }
	}
	if !foundOpaqueBlue {
		t.Fatalf("userSpaceOnUse transformed context-stroke derived Pattern: no opaque blue pixel; opaque=%d blue-dominant=%d bounds=[%d,%d]-[%d,%d]", opaque, blueDominant, minX, minY, maxX, maxY)
	}
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-stroke output")
	}
}



func TestUserSpacePatternMarkerContextFillTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		var opaqueOverride, opaqueInherited, redOverride, redInherited int
		for i := 0; i+3 < len(override); i += 4 {
			if override[i+3] != 0 { opaqueOverride++ }
			if inherited[i+3] != 0 { opaqueInherited++ }
			if override[i] == 255 && override[i+1] == 0 && override[i+2] == 0 && override[i+3] == 255 { redOverride++ }
			if inherited[i] == 255 && inherited[i+1] == 0 && inherited[i+2] == 0 && inherited[i+3] == 255 { redInherited++ }
		}
		t.Fatalf("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-fill); pixels=%d opaque(override,inherited)=(%d,%d) opaque-red=(%d,%d)", len(override)/4, opaqueOverride, opaqueInherited, redOverride, redInherited)
	}
}

func TestUserSpacePatternMarkerContextStrokeTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		var opaqueOverride, opaqueInherited, blueOverride, blueInherited int
		for i := 0; i+3 < len(override); i += 4 {
			if override[i+3] != 0 { opaqueOverride++ }
			if inherited[i+3] != 0 { opaqueInherited++ }
			if override[i] == 0 && override[i+1] == 0 && override[i+2] == 255 && override[i+3] == 255 { blueOverride++ }
			if inherited[i] == 0 && inherited[i+1] == 0 && inherited[i+2] == 255 && inherited[i+3] == 255 { blueInherited++ }
		}
		t.Fatalf("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-stroke); pixels=%d opaque(override,inherited)=(%d,%d) opaque-blue=(%d,%d)", len(override)/4, opaqueOverride, opaqueInherited, blueOverride, blueInherited)
	}
}



func TestMixedUnitPatternMarkerContextFillUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit userSpace tile/objectBoundingBox content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit userSpace tile/objectBoundingBox content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}

func TestMixedUnitPatternMarkerContextFillObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect x="0" y="0" width="100" height="100" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect x="0" y="0" width="100" height="100" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit objectBoundingBox tile/userSpace content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect x="0" y="0" width="100" height="100" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect x="0" y="0" width="100" height="100" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit objectBoundingBox tile/userSpace content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}



func TestMixedUnitPatternMarkerContextFillHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, true)
	assertPatternPixelsHaveColor(t, forward, 255, 0, 0, "mixed-unit context-fill forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-fill output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextStrokeHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect x="0" y="0" width="100" height="100" fill="blue"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, true)
	assertPatternPixelsHaveColor(t, forward, 0, 0, 255, "mixed-unit context-stroke forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-stroke output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextFillTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, override, 255, 0, 0, "mixed-unit context-fill transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-fill derived Pattern transform override had no observable effect")
	}
}

func TestMixedUnitPatternMarkerContextStrokeTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect x="0" y="0" width="100" height="100" fill="blue"/></pattern><pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect x="0" y="0" width="100" height="100" fill="blue"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, override, 0, 0, 255, "mixed-unit context-stroke transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-stroke derived Pattern transform override had no observable effect")
	}
}


// Marker glyphs for the two hosts occupy disjoint output regions: the first
// marker is anchored at (6,1), the second at (20,9). Checking each region
// separately prevents a single stray context-paint pixel from satisfying a
// global color-presence assertion for both host instances.
func assertPatternColorInRegion(t *testing.T, pixels []byte, imageWidth, imageHeight, x0, y0, x1, y1 int, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for y := y0; y < y1 && y < imageHeight; y++ {
		for x := x0; x < x1 && x < imageWidth; x++ {
			i := (y*imageWidth + x) * 4
			if i+3 >= len(pixels) || i < 0 {
				continue
			}
			if pixels[i+3] > 0 && pixels[i] == red && pixels[i+1] == green && pixels[i+2] == blue {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected opaque RGBA(%d,%d,%d,255) within region [%d,%d)-[%d,%d)", label, red, green, blue, x0, y0, x1, y1)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillPaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 255, 0, 0, "first host marker context-fill")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 255, 0, 0, "second host marker context-fill")
}

func TestObjectBoundingBoxPatternMarkerContextStrokePaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 0, 0, 255, "first host marker context-stroke")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 0, 0, 255, "second host marker context-stroke")
}


// These control samples sit outside both host geometry and the marker glyphs.
// They ensure the region-scoped positive assertions do not pass because the
// paint server leaks or paints an unexpectedly enlarged marker viewport.
func assertPatternPixelTransparent(t *testing.T, pixels []byte, imageWidth, imageHeight, x, y int, label string) {
	t.Helper()
	if x < 0 || y < 0 || x >= imageWidth || y >= imageHeight {
		t.Fatalf("%s: control sample (%d,%d) is outside %dx%d image", label, x, y, imageWidth, imageHeight)
	}
	i := (y*imageWidth + x) * 4
	if i+3 >= len(pixels) {
		t.Fatalf("%s: pixel buffer is too short for (%d,%d)", label, x, y)
	}
	if pixels[i+3] != 0 {
		t.Fatalf("%s: control sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent outside host/marker geometry", label, x, y, pixels[i], pixels[i+1], pixels[i+2], pixels[i+3])
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternPixelTransparent(t, pixels, 24, 12, 11, 3, "context-fill first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-fill second marker exterior control")
}

func TestObjectBoundingBoxPatternMarkerContextStrokeDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	// x=11 lies on the second host path's left stroke edge (x=12, stroke-width=2), so it is not an exterior control for context-stroke. Use a gap pixel beyond the first marker glyph instead.
	assertPatternPixelTransparent(t, pixels, 24, 12, 10, 5, "context-stroke first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-stroke second marker exterior control")
}

// Source: pattern_marker_context_mixed_unit_absolute_phase_test.go
// mixedMarkerPatternPhaseFixture builds the same four-pixel red-band /
// transparent-gap tile used by the absolute sampler tests, with tile scale
// selected for the active Pattern coordinate system.
func mixedMarkerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: -.125, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25},
		opacity: 1, tile: tile,
	}
}

func TestMixedUnitMarkerPatternAbsolutePhaseIsPerHostUnderAffineTransforms(t *testing.T) {
	modes := []struct {
		name, units, contentUnits string
		samples []struct {
			name string
			x float64
			paint bool
		}
	}{
		{
			name: "objectBoundingBox tile / userSpaceOnUse content",
			units: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .125, paint: true},
				{name: "transparent gap", x: .375, paint: false},
			},
		},
		{
			name: "userSpaceOnUse tile / objectBoundingBox content",
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			samples: []struct{name string; x float64; paint bool}{
				{name: "painted band", x: .25, paint: true},
				{name: "transparent gap", x: 1.75, paint: false},
			},
		},
	}
	hosts := []struct {
		name string
		bounds floatBounds
		target matrix
	}{
		{
			name: "first marker host",
			bounds: floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true},
			target: matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9},
		},
		{
			name: "second marker host",
			bounds: floatBounds{minX: 30, minY: 12, maxX: 38, maxY: 16, valid: true},
			target: matrix{a: 1.5, b: -.75, c: .5, d: 2, e: -11, f: 23},
		},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			for _, host := range hosts {
				t.Run(host.name, func(t *testing.T) {
					pattern := mixedMarkerPatternPhaseFixture(mode.units)
					// Keep the content-unit mode explicit in the test matrix:
					// it selects the tile's content transform during raster build;
					// this low-level oracle isolates the subsequent tile placement.
					pattern.contentUnits = mode.contentUnits
					local := identity()
					if mode.units == "objectBoundingBox" {
						b := host.bounds
						local = matrix{a: b.width(), d: b.height(), e: b.minX, f: b.minY}
					}
					local = local.mul(pattern.transform)
					// An omitted Pattern transform-origin falls back to the
					// reference box's top-left in this renderer. Include that
					// origin composition in the oracle before mapping samples
					// through the host CTM.
					var originErr error
					local, originErr = composeTransformOrigin(local, host.bounds.minX, host.bounds.minY)
					if originErr != nil {
						t.Fatalf("compose Pattern transform-origin: %v", originErr)
					}
					base := host.target.mul(local)
					for _, sample := range mode.samples {
						x, y := base.point(sample.x, .5)
						got := pattern.sampleWithBounds(x, y, host.bounds, host.target)
						assertMarkerPatternPhaseColor(t, got, sample.paint, host.name+"/"+sample.name)
					}
				})
			}
		})
	}
}

// Source: pattern_marker_context_nested_viewport_percentage_origin_test.go
// The nested SVG establishes a 12x12 viewBox whose user-space origin is
// (10,20). userSpaceOnUse percentages are compared with lengths resolved from
// the viewBox extent, while the marker paint is inherited from each host.
func renderNestedViewportMarkerPatternPercentage(t *testing.T, origin, paint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
					<!-- User-space content must overlap every tested tile origin; a 0..2 rect misses most tiles and invalidates the color-presence oracle. -->
					<rect x="-100" y="-100" width="200" height="200" fill="red"/>
				</pattern>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0" markerWidth="4" markerHeight="4">
					<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
				</marker>
			</defs>
			<path d="M10 20 L16 20 L16 24 L10 24 Z" ` + paint + ` marker-end="url(#tip)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render(nested viewport marker Pattern) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextPaintUserSpacePatternPercentagesUseNestedViewBoxExtent(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		absolute   string
	}{
		{name: "nested viewBox x percentage", percentage: `x="25%" y="20"`, absolute: `x="3" y="20"`},
		{name: "nested viewBox y percentage", percentage: `x="10" y="50%"`, absolute: `x="10" y="6"`},
		{name: "both nested viewBox percentages", percentage: `x="25%" y="50%"`, absolute: `x="3" y="6"`},
		{name: "negative fractional x percentage", percentage: `x="-10%" y="20"`, absolute: `x="-1.2" y="20"`},
		{name: "fractional y percentage", percentage: `x="10" y="12.5%"`, absolute: `x="10" y="1.5"`},
		{name: "negative and fractional coordinates", percentage: `x="-10%" y="12.5%"`, absolute: `x="-1.2" y="1.5"`},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderNestedViewportMarkerPatternPercentage(t, tc.percentage, channel.paint)
				absolute := renderNestedViewportMarkerPatternPercentage(t, tc.absolute, channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("nested-viewBox userSpaceOnUse percentage origin differs from its resolved user-space coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" nested-viewBox percentage Pattern")
			})
		}
	}
}

// Source: pattern_marker_context_noncommuting_transform_oracle_test.go
// The open host path ends at (1,0.5) and approaches from the right, so
// orient="auto" points the marker along -x. Pixel (0,0) has center (0.5,0.5):
// it is exactly 0.5 user units behind the endpoint on the marker's centerline,
// outside the host's degenerate fill geometry and inside the marker triangle.
// The marker's refY=2 maps that centerline to pattern y=2.
//
// At this sample, the marker-local pattern x is 0.5. Inverting
// scale(2 1) translate(.5 0) gives x=1.75 modulo the 2-unit tile (transparent);
// inverting translate(.5 0) scale(2 1) gives x=0 (opaque red).
func TestMarkerContextFillPatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
					<rect width="1.5" height="2" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" patternTransform="`+transform+`"/>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="2" markerWidth="4" markerHeight="4">
					<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="none"/>
				</marker>
			</defs>
			<path d="M2 .5 L1 .5" fill="url(#derived)" stroke="none" marker-end="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 8})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // (0,0), RGBA byte offset
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate marker sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale marker sample at (0,0) = RGBA%v, want opaque red", got)
	}
}

// Source: pattern_marker_context_nonpositive_dimensions_test.go
// Pattern width and height have an initial value of zero and must be positive
// to establish a paintable tile. Exercise missing, zero, and negative values
// through Marker context-fill and context-stroke.
func TestMarkerContextPaintPatternRequiresPositiveTileDimensions(t *testing.T) {
	channels := []struct {
		name       string
		paint      string
		transparent string
	}{
		{
			name:        "context-fill",
			paint:       `fill="url(#paint)" stroke="none"`,
			transparent: `fill="none" stroke="none"`,
		},
		{
			name:        "context-stroke",
			paint:       `fill="none" stroke="url(#paint)" stroke-width="2"`,
			transparent: `fill="none" stroke="none"`,
		},
	}
	cases := []struct {
		name       string
		dimensions string
	}{
		{name: "omitted width defaults to zero", dimensions: `height="4"`},
		{name: "zero width", dimensions: `width="0" height="4"`},
		{name: "negative width", dimensions: `width="-1" height="4"`},
		{name: "omitted height defaults to zero", dimensions: `width="4"`},
		{name: "zero height", dimensions: `width="4" height="0"`},
		{name: "negative height", dimensions: `width="4" height="-1"`},
	}
	render := func(t *testing.T, dimensions, paint string) []byte {
		t.Helper()
		pattern := `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + dimensions + `>
			<rect width="4" height="4" fill="red"/>
		</pattern>`
		return renderMultiHostMarkerPatternFixture(t, pattern, paint)
	}

	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				got := render(t, tc.dimensions, channel.paint)
				transparent := render(t, `width="4" height="4"`, channel.transparent)
				if !bytes.Equal(got, transparent) {
					t.Fatalf("Pattern with %s unexpectedly differs from a non-painting Marker control", tc.name)
				}
			})
		}
	}
}

// Source: pattern_marker_context_object_bbox_per_host_oracle_test.go
func renderOpenMultiHostObjectBBoxMarkerFixture(t *testing.T, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertOpaqueRedMarkerSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	got := color.NRGBAModel.Convert(color.NRGBA{
		R: pixels[offset], G: pixels[offset+1], B: pixels[offset+2], A: pixels[offset+3],
	}).(color.NRGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("%s: marker-only sample (%d,%d) = %#v, want opaque red", label, x, y, got)
	}
}

func assertTransparentSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	if got := pixels[offset+3]; got != 0 {
		t.Fatalf("%s: control sample (%d,%d) alpha = %d, want 0", label, x, y, got)
	}
}

func TestObjectBoundingBoxPatternContextFillHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="url(#paint)" stroke="none"`)
	// Each marker-end is explicitly oriented along +x. The sample centers are
	// outside the implicitly closed host fill and inside the marker triangle.
	assertOpaqueRedMarkerSample(t, pixels, 24, 7, 5, "first host context-fill")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-fill")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 8, "second marker control")
}

func TestObjectBoundingBoxPatternContextStrokeHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="none" stroke="url(#paint)" stroke-width="2"`)
	// The sample centers are beyond the host stroke endpoint and inside the
	// +x-oriented marker triangles; controls sit beyond the marker viewport.
	assertOpaqueRedMarkerSample(t, pixels, 24, 8, 5, "first host context-stroke")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-stroke")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 9, "second marker control")
}

// Source: pattern_marker_context_stroke_noncommuting_transform_oracle_test.go
// The open host path ends at (1,0.5) and approaches from the right, so
// orient="auto" points the marker along -x. Pixel (0,0) has center (0.5,0.5):
// it is 0.5 user units behind the endpoint on the marker centerline. The
// host's butt-ended stroke is only 0.2 units wide, so this pixel is marker-only.
// refY=2 maps the centerline to pattern y=2.
//
// At this sample, marker-local pattern x is 0.5. Inverting
// scale(2 1) translate(.5 0) gives x=1.75 modulo the 2-unit tile (transparent);
// inverting translate(.5 0) scale(2 1) gives x=0 (opaque red).
func TestMarkerContextStrokePatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
					<rect width="1.5" height="2" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" patternTransform="`+transform+`"/>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0" markerWidth="4" markerHeight="4">
					<rect x="-2" y="-2" width="4" height="4" fill="context-stroke" stroke="none"/>
				</marker>
			</defs>
			<path d="M2 .5 L1 .5" fill="none" stroke="url(#derived)" stroke-width=".2" marker-end="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 8})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // RGBA sample at (0,0), marker-only region
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate context-stroke sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale context-stroke sample at (0,0) = RGBA%v, want opaque red", got)
	}
}

// Source: pattern_marker_context_tile_phase_render_test.go
// This fixture deliberately paints only the first quarter of each half-bbox
// Pattern tile. The marker rectangle covers the sample row for both context
// channels; the thick context-stroke makes its interior sample points part of
// the stroke geometry instead of relying on a thin triangular outline.
func renderPartialObjectBBoxMarkerPattern(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width=".25" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternSample(t *testing.T, pixels []byte, width, x, y int, wantRed bool, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if x < 0 || y < 0 || offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
	if wantRed {
		if r < 240 || g > 20 || b > 20 || a < 240 {
			t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want opaque red Pattern band", label, x, y, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent Pattern tile gap", label, x, y, r, g, b, a)
	}
}

func TestObjectBoundingBoxMarkerContextFillUsesPerHostPatternBandAndGap(t *testing.T) {
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="url(#paint)" stroke="none"`)
	// The marker rectangle spans these sample rows. The first sample in each
	// host is in the painted quarter-tile; the second is in its transparent gap.
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-fill gap")
}

func TestObjectBoundingBoxMarkerContextStrokeUsesPerHostPatternBandAndGap(t *testing.T) {
	// The source path is narrow, while the marker's context-stroke is widened
	// by its own stroke-width so both samples lie inside marker stroke geometry.
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-stroke gap")
}


// UserSpaceOnUse tile and content coordinates use the host user coordinate
// system. A 2-unit period with a 1-unit painted band gives deterministic
// absolute samples at both marker endpoints without relying on host bounds.
func renderUserSpaceMarkerPatternBandGap(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestUserSpacePatternMarkerContextFillUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="url(#paint)" stroke="none"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-fill gap")
}

func TestUserSpacePatternMarkerContextStrokeUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-stroke gap")
}


// renderMixedUnitMarkerPattern exercises one of the two mixed Pattern
// coordinate systems while keeping both marker instances fully on-canvas.
// The caller selects the context-paint channel through hostPaint.
func renderMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerRegionHasPaintAndGap(t *testing.T, pixels []byte, width, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*width + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				continue
			}
			if pixels[offset+3] == 0 {
				transparent = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v, want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestMixedPatternUnitsMarkerContextFillHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="url(#paint)" stroke="none"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-fill")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-fill")
		})
	}
}

func TestMixedPatternUnitsMarkerContextStrokeHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-stroke")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-stroke")
		})
	}
}


// renderMixedUnitMarkerPatternOrder keeps two disjoint marker hosts identical
// while allowing their DOM declaration order to be reversed.
func renderMixedUnitMarkerPatternOrder(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>`
	second := `<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>`
	paths := first + second
	if reverse { paths = second + first }
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + paths + `
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	return append([]byte(nil), img.Pix...)
}

func TestMixedPatternUnitsMarkerContextIsIndependentOfHostDeclarationOrder(t *testing.T) {
	modes := []struct{name, patternUnits, contentUnits, tile, content string}{
		{name: "objectBoundingBox/objectBoundingBox", patternUnits: "objectBoundingBox", contentUnits: "objectBoundingBox", tile: `width=".5" height=".5"`, content: `width=".25" height="1"`},
		{name: "userSpaceOnUse/userSpaceOnUse", patternUnits: "userSpaceOnUse", contentUnits: "userSpaceOnUse", tile: `width="2" height="4"`, content: `width="1" height="4"`},
		{name: "objectBoundingBox/userSpaceOnUse", patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse", tile: `width=".5" height=".5"`, content: `width="1" height="10"`},
		{name: "userSpaceOnUse/objectBoundingBox", patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox", tile: `width="2" height="4"`, content: `width=".25" height="1"`},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				forward := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) { t.Fatalf("%s raster changes when disjoint host declaration order is reversed", channel.name) }
			})
		}
	}
}

// Source: pattern_marker_context_transform_order_render_test.go
// These cases exercise the non-commuting order of Pattern transforms while a
// paint server is forwarded through Marker context paint. The host group has a
// non-uniform scale and translation, so swapping the transform-list order
// changes the sampled Pattern phase.
func renderMarkerContextPatternTransformOrder(t *testing.T, paintAttribute, patternTransform string) []byte {
	t.Helper()
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" patternTransform="` + patternTransform + `"><rect width="2" height="3" fill="red"/></pattern>
		<pattern id="derived" href="#base"/>`
	return renderTransformedMultiHostUserSpacePatternFixture(t, definition, paintAttribute)
}

func TestMarkerContextFillPatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-fill translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-fill scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-stroke translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-stroke scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-stroke output")
	}
}


// skewX shears along X as a function of Y. An X-only translation commutes
// with skewX, so use a Y translation to make transform-list order observable.
func TestMarkerContextFillPatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "skewX(25) translate(0 1)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(0 1) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-fill skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-fill translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "skewX(25) translate(0 1)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(0 1) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-stroke skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-stroke translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-stroke output")
	}
}

// Source: pattern_marker_context_transform_render_test.go
func renderMarkerPatternContextFixture(t *testing.T, patternDefinition, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-fill output")
	}
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-stroke output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-fill output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-stroke output")
	}
}

// Source: pattern_marker_context_transformed_host_render_test.go
// renderTransformedMarkerPatternContext renders two spatially disjoint hosts
// through the same affine transform. Reversing their document order must not
// change either marker's target-specific Pattern tile.
func renderTransformedMarkerPatternContext(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<g transform="translate(2 1) scale(1.25 1)"><path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	second := `<g transform="translate(2 1) scale(1.25 1)"><path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	hosts := first + second
	if reverse {
		hosts = second + first
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="18" viewBox="0 0 36 18">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + hosts + `
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 18})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMarkerRegionHasPatternBandAndGap(t *testing.T, pixels []byte, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*36 + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				t.Fatalf("%s: sample (%d,%d) outside pixel buffer", label, x, y)
			}
			r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
			if a == 0 {
				transparent = true
			} else if r > 240 && g < 20 && b < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v; want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestTransformedMarkerContextPatternTilesAreHostIsolatedAcrossCoordinateModes(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{name: "objectBoundingBox/objectBoundingBox", patternUnits: "objectBoundingBox", contentUnits: "objectBoundingBox", tile: `width=".5" height=".5"`, content: `width=".25" height="1"`},
		{name: "userSpaceOnUse/userSpaceOnUse", patternUnits: "userSpaceOnUse", contentUnits: "userSpaceOnUse", tile: `width="2" height="4"`, content: `width="1" height="4"`},
		{name: "objectBoundingBox/userSpaceOnUse", patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse", tile: `width=".5" height=".5"`, content: `width="1" height="10"`},
		{name: "userSpaceOnUse/objectBoundingBox", patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox", tile: `width="2" height="4"`, content: `width=".25" height="1"`},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				forward := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) {
					t.Fatal("transformed marker Pattern raster changes when disjoint host declaration order is reversed")
				}
				// The transformed marker viewports are [9.5,13.5)×[4,8)
				// and [24.5,28.5)×[8,12), respectively.
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 10, 4, 14, 8, "first transformed host "+channel.name)
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 25, 8, 29, 12, "second transformed host "+channel.name)
			})
		}
	}
}

// Source: pattern_marker_context_transformed_href_mixed_units_render_test.go
// renderTransformedMarkerWithHrefPattern renders identical Marker context
// paint using either a base Pattern directly or an attribute-free two-level
// href chain. The transformed hosts exercise inherited mixed coordinate modes
// through the actual Marker paint-server path.
func renderTransformedMarkerWithHrefPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "base"
	if useHref {
		patternRef = "leaf"
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	chain := ""
	if useHref {
		chain = `<pattern id="middle" href="#base"/><pattern id="leaf" href="#middle"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			` + chain + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with href Pattern, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintInheritsMixedUnitPatternThroughHrefChain(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: two-level href-derived Pattern raster differs from its base Pattern under transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithHrefPatternTransform checks nearest-definition
// patternTransform selection while the Pattern is consumed as Marker context
// paint. The direct fixture represents the effective middle transform; the
// chained fixture must inherit that transform through an attribute-free leaf.
func renderTransformedMarkerWithHrefPatternTransform(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(2 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with inherited Pattern transform, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesNearestPatternTransformInHrefChain(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: href chain did not apply the nearest Pattern patternTransform in transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithLeafPatternTransformOverride verifies that the
// leaf's patternTransform takes precedence over both base and middle values.
func renderTransformedMarkerWithLeafPatternTransformOverride(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(3 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed Marker with leaf Pattern transform override, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesLeafPatternTransformOverride(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				direct := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: leaf Pattern patternTransform override did not match the equivalent direct Pattern in transformed Marker context paint", channel)
				}
			})
		}
	}
}

// Source: pattern_marker_context_transformed_mixed_unit_phase_render_test.go
// renderTransformedMixedUnitMarkerPattern renders a transformed Marker host
// with one of the mixed Pattern coordinate systems. The Pattern origin is
// parameterized so equivalent origins one tile period apart can be compared.
func renderTransformedMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="` + origin + `" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMixedUnitMarkerPatternHasBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, transparent := false, false
	for i := 0; i+3 < len(pixels); i += 4 {
		if pixels[i+3] == 0 {
			transparent = true
		} else if pixels[i] > 240 && pixels[i+1] < 20 && pixels[i+2] < 20 {
			painted = true
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: painted=%v transparent=%v; want visible Pattern band and transparent tile gap", label, painted, transparent)
	}
}

func TestTransformedMixedUnitMarkerPatternPreservesAbsolutePeriodicity(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content, origin, shifted string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
			origin: "-.3", shifted: ".2",
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
			origin: "-1", shifted: "1",
		},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				original := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.origin)
				shifted := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.shifted)
				if !bytes.Equal(original, shifted) {
					t.Fatal("mixed-unit Pattern origins separated by exactly one tile period produced different transformed Marker rasters")
				}
				assertTransformedMixedUnitMarkerPatternHasBandAndGap(t, original, channel.name)
			})
		}
	}
}

// Source: pattern_marker_context_transformed_negative_phase_render_test.go
// renderTransformedMarkerFractionalPatternOrigin applies a composed affine
// host transform to a Marker whose context paint is a fractional-origin
// userSpaceOnUse Pattern. Origins separated by one tile period must remain
// visually equivalent after the transform for both context channels.
func renderTransformedMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="0 0 24 18">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="-.65" width="2.5" height="3.25">
				<rect x="0" y="0" width="1" height="3.25" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(23) skewX(17) scale(1.25 .8)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 18})
	if err != nil {
		t.Fatalf("Render(transformed Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentTransformedFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: transformed Pattern origins separated by one 2.5-unit period produced different rasters", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: transformed equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestTransformedMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "transformed context-fill")
}

func TestTransformedMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width=".2"`, "context-stroke", "transformed context-stroke")
}

// Source: pattern_marker_context_two_host_clip_render_test.go
// renderTwoHostAxisAlignedMarkerOverflow gives each disjoint host its own
// axis-aligned Marker viewport. The two viewport origins are x=10 and x=30;
// the oversized Marker child also reaches two device pixels to the left.
func renderTwoHostAxisAlignedMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="44" height="14" viewBox="0 0 44 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
		<g transform="translate(24 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 44, Height: 14})
	if err != nil {
		t.Fatalf("Render(two-host Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTwoHostTransformedHrefMarkerClipsEachExactExteriorStrip(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				for _, host := range []struct {
					name string
					left int
				}{
					{name: "first host", left: 10},
					{name: "second host", left: 30},
				} {
					// Each Marker viewport is [left,left+8) x [5,9);
					// its oversized child reaches [left-2,left).
					interiorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left; x < host.left+8; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
								interiorPaint = true
							}
						}
					}
					if !interiorPaint {
						t.Fatalf("%s: %s has no opaque red Pattern sample inside its own Marker viewport", channel, host.name)
					}
					visibleExteriorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left - 2; x < host.left; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset+3] != 0 {
								t.Fatalf("%s: %s hidden overflow leaked at (%d,%d): alpha=%d", channel, host.name, x, y, hidden[offset+3])
							}
							if visible[offset+3] > 0 {
								visibleExteriorPaint = true
							}
						}
					}
					if !visibleExteriorPaint {
						t.Fatalf("%s: %s visible overflow did not paint its own exterior strip", channel, host.name)
					}
				}
			})
		}
	}
}

// Source: pattern_marker_context_unit_combinations_render_test.go
// renderMarkerPatternUnitCombination renders a Marker contextual paint using
// one of the four patternUnits/patternContentUnits combinations. Moving the
// Pattern origin by one complete tile period must preserve the repeated paint.
func renderMarkerPatternUnitCombination(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, origin string) []byte {
	t.Helper()
	period := "2.5"
	patternWidth := period
	patternHeight := "4"
	paintWidth := "1"
	paintHeight := "4"
	if patternUnits == "objectBoundingBox" {
		period = "0.5"
		patternWidth = period
		patternHeight = "1"
	}
	if contentUnits == "objectBoundingBox" {
		paintWidth = "0.25"
		paintHeight = "1"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="p" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `"
				x="` + origin + `" y="0" width="` + patternWidth + `" height="` + patternHeight + `">
				<rect width="` + paintWidth + `" height="` + paintHeight + `" fill="red"/>
			</pattern>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M2 2 L6 2 L6 6 Z" ` + hostPaint + ` marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(%s/%s origin=%s): %v", patternUnits, contentUnits, origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternUnitPeriodicity(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, label string) {
	t.Helper()
	origin := "0"
	shifted := "0"
	if patternUnits == "objectBoundingBox" {
		origin = "-0.2"
		shifted = "0.3" // exactly one 0.5-unit tile period
	} else {
		origin = "-1.8"
		shifted = "0.7" // exactly one 2.5-unit tile period
	}
	a := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, origin)
	b := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, shifted)
	if !bytes.Equal(a, b) {
		t.Errorf("%s: shifting Pattern origin by one tile period changed the rendered pixels", label)
	}
	hasPaint := false
	for i := 3; i < len(a); i += 4 {
		if a[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Errorf("%s: rendered Marker contains no visible paint; periodicity comparison would be vacuous", label)
	}
}

func TestMarkerContextFillPatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="url(#p)" stroke="none"`, "context-fill", units.pattern, units.content, name)
		})
	}
}

func TestMarkerContextStrokePatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="none" stroke="url(#p)" stroke-width="0.5"`, "context-stroke", units.pattern, units.content, name)
		})
	}
}

// Source: pattern_marker_context_viewport_clip_render_test.go
// renderMarkerContextPatternViewportClip paints an oversized marker child with
// the host's Pattern paint. The marker viewBox is the clipping viewport; the
// painted child extends two units beyond each horizontal edge.
func renderMarkerContextPatternViewportClip(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextFillPatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-fill Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-fill Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-fill Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextStrokePatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-stroke Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-stroke Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-stroke Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextFillPatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	// Pixel (2,3) lies outside the marker viewport but inside the oversized
	// child. The Pattern's 2-unit period makes this sample part of its red band.
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func TestMarkerContextStrokePatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func renderTransformedMarkerContextOverflow(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(5 3) rotate(25) scale(1.5 .75)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(transformed marker) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextFillOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-fill)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-fill)")
	}
}

func TestTransformedMarkerContextStrokeOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-stroke)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-stroke)")
	}
}

func assertMarkerViewportContainsPatternBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, gap := false, false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			offset := (y*12 + x) * 4
			if pixels[offset+3] == 0 {
				gap = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !gap {
		t.Fatalf("%s: Marker viewport painted=%v tileGap=%v, want both Pattern band and transparent tile gap", label, painted, gap)
	}
}

func TestMarkerContextFillPatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-fill")
}

func TestMarkerContextStrokePatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-stroke")
}


// renderTransformedMixedUnitHrefMarkerOverflow combines transformed host
// geometry, mixed Pattern coordinate systems, href inheritance, and the
// Marker viewBox overflow switch. The oversized child makes clipping observable
// without depending on a particular transformed exterior pixel coordinate.
func renderTransformedMixedUnitHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="paint" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []struct {
			name, hostPaint, markerPaint string
		}{
			{name: "context-fill", hostPaint: `fill="url(#paint)" stroke="none"`, markerPaint: "context-fill"},
			{name: "context-stroke", hostPaint: `fill="none" stroke="url(#paint)" stroke-width=".5"`, markerPaint: "context-stroke"},
		} {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				defaultOverflow := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, "")
				hidden := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="hidden"`)
				visible := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="visible"`)
				if !bytes.Equal(defaultOverflow, hidden) {
					t.Fatalf("%s: default Marker overflow differs from explicit hidden for mixed-unit href Pattern", channel.name)
				}
				if bytes.Equal(hidden, visible) {
					t.Fatalf("%s: overflow=visible did not change the transformed mixed-unit href Pattern raster", channel.name)
				}
			})
		}
	}
}


// renderTransformedHrefPatternTransformMarkerOverflow combines a three-level
// Pattern href chain and nearest patternTransform override with Marker viewport
// clipping. The direct fixture represents the effective leaf definition.
func renderTransformedHrefPatternTransformMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(3 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed href Pattern transform Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				render := func(overflow string, useHref bool) []byte {
					return renderTransformedHrefPatternTransformMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, overflow, useHref)
				}
				directHidden := render(`overflow="hidden"`, false)
				inheritedHidden := render(`overflow="hidden"`, true)
				if !bytes.Equal(directHidden, inheritedHidden) {
					t.Fatalf("%s: leaf transform override through href chain changed clipped Marker raster", channel)
				}
				defaultOverflow := render("", true)
				if !bytes.Equal(defaultOverflow, inheritedHidden) {
					t.Fatalf("%s: default overflow differs from explicit hidden for transformed href Pattern", channel)
				}
				visible := render(`overflow="visible"`, true)
				if bytes.Equal(inheritedHidden, visible) {
					t.Fatalf("%s: overflow=visible did not alter transformed href Pattern raster", channel)
				}
			})
		}
	}
}


// renderAxisAlignedTransformedHrefMarkerOverflow keeps the Marker viewport
// axis-aligned after a non-uniform host transform, so clipping can be checked
// in narrow, deterministic exterior strips rather than by whole-raster change.
func renderAxisAlignedTransformedHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(axis-aligned transformed href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				// The transformed Marker viewport is [10,18) x [5,9).
				// x=8..9 is inside the oversized child but strictly outside
				// the viewport; x=10..17 is the corresponding interior.
				visibleExteriorPaint := false
				for y := 5; y < 9; y++ {
					for x := 8; x < 10; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset+3] != 0 {
							t.Fatalf("%s: hidden overflow leaked outside viewport at (%d,%d): alpha=%d", channel, x, y, hidden[offset+3])
						}
						if visible[offset+3] > 0 {
							visibleExteriorPaint = true
						}
					}
				}
				if !visibleExteriorPaint {
					t.Fatalf("%s: visible overflow produced no painted samples in the known exterior strip", channel)
				}
				interiorPaint := false
				for y := 5; y < 9; y++ {
					for x := 10; x < 18; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
							interiorPaint = true
						}
					}
				}
				if !interiorPaint {
					t.Fatalf("%s: hidden overflow has no opaque red Pattern sample inside the transformed Marker viewport", channel)
				}
			})
		}
	}
}

// Source: pattern_marker_context_viewport_percentage_origin_test.go
// userSpaceOnUse Pattern percentages resolve against the active SVG viewport
// extent (24 by 12 in renderMultiHostMarkerPatternFixture). Compare each
// percentage coordinate with its equivalent user-space length through Marker
// context-fill and context-stroke.
func TestMarkerContextPaintUserSpacePatternPercentageOrigin(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		absolute   string
	}{
		{
			name:       "x percentage uses viewport width",
			percentage: `x="25%" y="0"`,
			absolute:   `x="6" y="0"`,
		},
		{
			name:       "y percentage uses viewport height",
			percentage: `x="0" y="50%"`,
			absolute:   `x="0" y="6"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			absolute:   `x="6" y="6"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
			<rect width="2" height="2" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				absolute := renderMultiHostMarkerPatternFixture(t, makePattern(tc.absolute), channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("userSpaceOnUse Pattern percentage origin differs from viewport-resolved coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" viewport-percentage Pattern")
			})
		}
	}
}

// Source: pattern_marker_href_inheritance_test.go
func TestMarkerGeometryUsesMultiLevelHrefDerivedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="base-paint" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="blue"/>
			</pattern>
			<pattern id="middle-paint" href="#base-paint" width="4"/>
			<pattern id="marker-paint" href="#middle-paint"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#marker-paint)"/>
			</marker>
		</defs>
		<path d="M1 3 L4 3" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.B > 200 && got.R < 30 && got.G < 30 && got.A > 240
	}
	if !blue(4) {
		t.Fatal("marker geometry did not render the base Pattern child inherited through the two-level href chain")
	}
	if got := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA); got.A != 0 {
		t.Fatalf("middle Pattern width override was not applied inside marker; x=5 pixel = %#v, want transparent tile gap", got)
	}
}

// Source: pattern_marker_transform_test.go
func TestPatternTransformComposesWithTransformedMarkerPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="stripe" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="2"
				patternTransform="translate(1 0)">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#stripe)"/>
			</marker>
		</defs>
		<path d="M2 3 L3 3" transform="translate(1 0)" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.R > 200 && got.G < 30 && got.B < 30 && got.A > 240
	}
	if red(4) {
		t.Fatal("Pattern stripe unexpectedly remained at its untransformed marker-local x coordinate")
	}
	if !red(5) {
		t.Fatal("Pattern stripe did not compose with the transformed marker placement")
	}
}

// Source: pattern_marker_units_test.go
func TestPatternPaintUsesMarkerUnitsStrokeWidthScale(t *testing.T) {
	render := func(markerUnits string, markerSize, patternSize, paintedWidth float64) []color.NRGBA {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" width="%g" height="%g">
					<rect width="%g" height="%g" fill="red"/>
				</pattern>
				<marker id="marker" markerUnits="%s" markerWidth="%g" markerHeight="%g"
					refX="0" refY="0" orient="0">
					<rect width="%g" height="%g" fill="url(#paint)"/>
				</marker>
			</defs>
			<path d="M2 4 L3 4" fill="none" stroke="black" stroke-width="2" marker-end="url(#marker)"/>
		</svg>`, patternSize, patternSize, paintedWidth, patternSize, markerUnits,
			markerSize, markerSize, markerSize, markerSize))
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%s) error = %v", markerUnits, err)
		}
		pixels := make([]color.NRGBA, 0, 12*8)
		for y := 0; y < 8; y++ {
			for x := 0; x < 12; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	// A strokeWidth marker scales its local geometry by the host stroke width.
	// The userSpaceOnUse fixture spells out the equivalent doubled coordinates.
	got := render("strokeWidth", 2, 1, 0.5)
	want := render("userSpaceOnUse", 4, 2, 1)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Pattern marker pixel %d differs: strokeWidth=%#v userSpaceOnUse equivalent=%#v", i, got[i], want[i])
		}
	}
}

// Consolidated from pattern_mixed_coordinate_modes_test.go
func TestPatternMixedCoordinateModesRenderContextualContent(t *testing.T) {
	tests := []struct {
		name string
		src []byte
		paintedX []int
		transparentX []int
		y int
		width int
		height int
	}{
		{
			name: "user-space tile with object-bounding-box content",
			src: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
						<rect x="0" y="0" width="0.25" height="1" fill="blue"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`),
			paintedX: []int{0, 4},
			transparentX: []int{2, 6},
			y: 2,
			width: 8,
			height: 4,
		},
		{
			name: "object-bounding-box tile with user-space content",
			src: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="p" patternUnits="objectBoundingBox" width="0.5" height="1">
						<rect x="0" y="0" width="2" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
			</svg>`),
			paintedX: []int{2, 6},
			transparentX: []int{4, 8},
			y: 2,
			width: 12,
			height: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render(tt.src, Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, tt.y)
				if got.A < 240 || got.R+got.G+got.B < 240 {
					t.Errorf("expected contextual Pattern content at (%d,%d), got %#v", x, tt.y, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, tt.y); got.A != 0 {
					t.Errorf("expected transparent tile gap at (%d,%d), got %#v", x, tt.y, got)
				}
			}
		})
	}
}


func TestPatternContextualContentIsolatedAcrossDifferentTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#context)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#context)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The same definition is used by two targets with different object
	// bounds. Its objectBoundingBox content occupies 25% of each target:
	// two pixels in the 8-unit target and one pixel in the 4-unit target.
	for _, x := range []int{0, 1, 4, 5, 8} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected target-contextual red content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 9, 10, 11} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("target-specific Pattern content leaked or painted outside its 25%% extent at x=%d: %#v", x, got)
		}
	}
}

// Consolidated from pattern_multi_use_viewport_test.go
func TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports(t *testing.T) {
	// Trace both sides of the first mark and each independently phased mark
	// in the second nested viewport. Points are device-space pixel centers.
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "p")
	t.Setenv("GO_SVG_PATTERN_TRACE_POINT", "2,5;3,5;4,5;30,5;32,5;33,5;42,5;44,5;45,5")
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="12" viewBox="0 0 64 12">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="12" fill="red"/>
			</pattern>
			<g id="shape"><rect x="10" y="20" width="24" height="12" fill="url(#p)"/></g>
		</defs>
		<svg x="0" y="0" width="16" height="12" viewBox="10 20 16 12">
			<use href="#shape"/>
		</svg>
		<svg x="24" y="0" width="24" height="12" viewBox="100 200 24 12">
			<use href="#shape" x="90" y="180"/>
		</svg>
		<rect x="0" y="0" width="64" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 12})
	if err != nil {
		t.Fatal(err)
	}

	// The first nested viewBox resolves the shared Pattern to user-space
	// x=4 and width=8. The referenced geometry is translated by the viewBox
	// origin (10), so the repeated content interval [4,6) lands at device
	// x=[2,4): pixels 2 and 3. The second viewport resolves x=6 and width=12;
	// its <use> translation maps the repeated [6,8) content interval to
	// device intervals [32,34) and [44,46): pixels 32, 33, 44, and 45.
	// Checking both pixels in each interval also guards the half-open edges.
	for _, x := range []int{2, 3, 32, 33, 44, 45} {
		got := img.RGBAAt(x, 5)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("nested viewport Pattern mark missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{18, 26, 34, 38, 46} {
		if got := img.RGBAAt(x, 5); got.A != 0 {
			t.Fatalf("Pattern cache leaked across nested viewport at x=%d: %#v", x, got)
		}
	}

	// Leaving both nested SVGs must restore the root viewport basis:
	// x=25% => 16 and width=50% => 32.
	for _, x := range []int{16, 48} {
		got := img.RGBAAt(x, 5)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("root viewport Pattern was not restored at x=%d: %#v", x, got)
		}
	}
	if got := img.RGBAAt(24, 5); got.A != 0 {
		t.Fatalf("root viewport reused a nested Pattern period: %#v", got)
	}
}

// Consolidated from pattern_multiple_nested_viewport_cache_test.go
func TestPatternViewportCacheSeparatesMultipleNestedViewBoxes(t *testing.T) {
	// Trace the first nested viewport sample to compare its inverse mapping with the percentage tile phase.
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "p")
	t.Setenv("GO_SVG_PATTERN_TRACE_POINT", "10,1")
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="20" viewBox="0 0 60 20">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="20" fill="red"/>
			</pattern>
		</defs>
		<svg x="10" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
		</svg>
		<svg x="30" y="0" width="20" height="12" viewBox="5 10 20 12">
			<rect x="5" y="10" width="20" height="12" fill="url(#p)"/>
		</svg>
		<rect x="0" y="12" width="60" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 60, Height: 20})
	if err != nil {
		t.Fatal(err)
	}

	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	transparent := func(x, y int) bool {
		return img.RGBAAt(x, y).A == 0
	}

	// First nested viewBox: percentage x resolves to 3 (without adding the viewBox origin 10), and tile width is 6.
	for _, point := range [][2]int{{10, 1}, {15, 1}} {
		if !red(point[0], point[1]) {
			t.Errorf("first nested Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	if !transparent(13, 1) {
		t.Errorf("first nested Pattern gap unexpectedly painted: %#v", img.RGBAAt(13, 1))
	}

	// Second nested viewBox: percentage x resolves to 5 (without adding the viewBox origin 5), and tile width is 10.
	for _, point := range [][2]int{{30, 1}, {40, 1}} {
		if !red(point[0], point[1]) {
			t.Errorf("second nested Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	if !transparent(35, 1) {
		t.Errorf("second nested Pattern gap unexpectedly painted: %#v", img.RGBAAt(35, 1))
	}

	// After both nested scopes exit, the root viewport must be restored:
	// x=15 and tile width=30, with the original root-sized content tile.
	if !red(15, 15) {
		t.Errorf("root Pattern mark missing after nested viewport scopes: %#v", img.RGBAAt(15, 15))
	}
	if !transparent(18, 15) {
		t.Errorf("root Pattern content leaked from a nested cache entry: %#v", img.RGBAAt(18, 15))
	}
}


func TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="25%" y="0" width="50%" height="100%">
				<rect x="25%" width="2" height="100%" fill="red"/>
			</pattern>
		</defs>
		<svg x="4" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#p)"/>
		</svg>
		<svg x="24" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#p)"/>
		</svg>
		<rect x="0" y="10" width="40" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 16})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// Each nested viewport has width 12: x=25% resolves to local 3,
	// and width=50% resolves to 6. Their different viewport origins
	// therefore place the red marks at global x=7 and x=27.
	for _, point := range [][2]int{{7, 3}, {13, 3}, {27, 3}, {33, 3}} {
		if !red(point[0], point[1]) {
			t.Errorf("sibling viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{10, 3}, {30, 3}, {17, 3}} {
		if !clear(point[0], point[1]) {
			t.Errorf("Pattern content leaked between sibling viewport contexts at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// After both nested viewport scopes exit, root percentages are restored:
	// x=25% => 10, width=50% => 20.
	for _, point := range [][2]int{{10, 12}, {30, 12}} {
		if !red(point[0], point[1]) {
			t.Errorf("root viewport Pattern mark missing after sibling scopes at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	if !clear(15, 12) {
		t.Errorf("nested viewport cache entry leaked into root viewport: %#v", img.RGBAAt(15, 12))
	}
}

// Consolidated from pattern_nested_test.go
// --- Consolidated from pattern_nested_failure_cache_retry_test.go ---
func TestOuterContextualPatternDoesNotCacheFailedNestedPatternAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	brokenFilter := &svgNode{
		name: "filter",
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.25", "height": "1",
			"fill": "blue", "filter": "url(#broken-filter)",
		},
	}
	inner := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(),
		contextual: true, definitionID: "inner-failing-pattern",
		// Hand-built Pattern definitions need the computed initial paint
		// opacities supplied by normal SVG style resolution.
		opacity: 1,
		contentStyle: svgStyle{opacity: 1, fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"broken-filter": brokenFilter},
		budget: budget,
	}
	outer := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(),
		contextual: true, definitionID: "outer-pattern",
		opacity: 1,
		contentStyle: svgStyle{opacity: 1, fillOpacity: 1, strokeOpacity: 1},
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"fill": "url(#inner)",
			},
		}},
		patterns: map[string]*svgPattern{"inner": inner},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := outer.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("outer Pattern published a tile after its nested Pattern failed")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed nested build left published resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.buildingDefinitions) != 0 {
		t.Fatalf("failed nested build left active definitions: %v", cache.buildingDefinitions)
	}

	// Repair only the nested definition and retry with the same outer Pattern,
	// budget, and target context. A cached transparent outer tile would make
	// this retry remain blank.
	delete(innerChild.attrs, "filter")
	tile := outer.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("outer Pattern did not recover after nested Pattern was repaired")
	}
	painted := false
	for y := 0; y < tile.Bounds().Dy(); y++ {
		for x := 0; x < tile.Bounds().Dx(); x++ {
			if tile.RGBAAt(x, y).A != 0 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatal("retried outer Pattern tile remained transparent")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("successful nested retry accounting: entries=%d cachePixels=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}

// --- Consolidated from pattern_nested_invalid_sampling_retry_test.go ---
func TestInvalidNestedContextualPatternSamplingAbortsOuterCache(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*svgPattern)
		repair  func(*svgPattern)
	}{
		{
			name: "unsupported tile units",
			breakIt: func(p *svgPattern) { p.units = "unsupportedUnits" },
			repair:  func(p *svgPattern) { p.units = "userSpaceOnUse" },
		},
		{
			name: "non-positive tile dimensions",
			breakIt: func(p *svgPattern) { p.width = 0 },
			repair:  func(p *svgPattern) { p.width = 2 },
		},
		{
			name: "invalid viewport percentage",
			breakIt: func(p *svgPattern) {
				p.dynamicViewportCoordinates = true
				p.rawWidth = "invalid%"
				p.rawHeight = "50%"
			},
			repair: func(p *svgPattern) { p.rawWidth = "50%"; p.rawHeight = "50%" },
		},
		{
			name: "unsupported content units",
			breakIt: func(p *svgPattern) { p.contentUnits = "unsupportedContentUnits" },
			repair:  func(p *svgPattern) { p.contentUnits = "objectBoundingBox" },
		},
		{
			name: "non-invertible pattern transform",
			breakIt: func(p *svgPattern) { p.transform = matrix{} },
			repair:  func(p *svgPattern) { p.transform = identity() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{
				viewportWidth:  4,
				viewportHeight: 4,
			}
			inner := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "invalid-inner-" + tt.name,
				// Hand-built Pattern definitions must include computed initial
				// paint opacities; zero-value opacity fields mean transparent.
				// Pattern opacity is applied when this tile is sampled; child paint opacity
				// is applied separately while rasterizing the Pattern contents.
				opacity: 1,
				contentStyle: svgStyle{opacity: 1, fillOpacity: 1, strokeOpacity: 1},
				content: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"},
				}},
				budget: budget,
			}
			tt.breakIt(inner)
			outer := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "outer-around-" + tt.name,
				opacity: 1,
				contentStyle: svgStyle{opacity: 1, fillOpacity: 1, strokeOpacity: 1},
				content: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1", "fill": "url(#inner)"},
				}},
				patterns: map[string]*svgPattern{"inner": inner},
				budget: budget,
			}
			bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

			if tile := outer.contextualTile(bounds, identity()); tile != nil {
				t.Fatal("outer tile was published after invalid nested Pattern sampling")
			}
			cache := budget.patternContextCacheForRender()
		if cache.buildingDefinitions == nil {
			cache.buildingDefinitions = make(map[string]bool)
		}
			if len(cache.entries) != 0 || budget.usedPixels != 0 || len(cache.buildingDefinitions) != 0 {
				t.Fatalf("invalid nested sampling leaked cache state: entries=%d reserved=%d building=%d", len(cache.entries), budget.usedPixels, len(cache.buildingDefinitions))
			}

			// Repair the nested definition and retry the exact same outer context.
			tt.repair(inner)
			tile := outer.contextualTile(bounds, identity())
			if tile == nil {
				t.Fatal("outer tile did not recover after nested Pattern was repaired")
			}
			painted := false
			for y := 0; y < tile.Bounds().Dy(); y++ {
				for x := 0; x < tile.Bounds().Dx(); x++ {
					if _, _, _, a := tile.At(x, y).RGBA(); a != 0 {
						painted = true
						break
					}
				}
			}
			if !painted {
				// Diagnose whether the nested definition itself can rasterize after
				// repair, independently of the outer Pattern's paint sampling.
				innerTile := inner.contextualTile(bounds, identity())
				innerPainted := 0
				if innerTile != nil {
					for y := innerTile.Bounds().Min.Y; y < innerTile.Bounds().Max.Y; y++ {
						for x := innerTile.Bounds().Min.X; x < innerTile.Bounds().Max.X; x++ {
							if innerTile.RGBAAt(x, y).A != 0 {
								innerPainted++
							}
						}
					}
				}
				t.Fatalf("recovered outer tile remained transparent (outer=%v inner=%v innerPaintedPixels=%d failureGeneration=%d)",
					tile.Bounds(), func() image.Rectangle { if innerTile == nil { return image.Rectangle{} }; return innerTile.Bounds() }(),
					innerPainted, budget.patternContextFailureGeneration)
			}
			if len(cache.entries) != 2 {
				t.Fatalf("successful nested recovery cached %d entries, want 2", len(cache.entries))
			}
			if len(cache.buildingDefinitions) != 0 {
				t.Fatalf("successful nested recovery retained %d active build markers", len(cache.buildingDefinitions))
			}
			budget.closePatternContextCache()
			if budget.usedPixels != 0 {
				t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
			}
		})
	}
}

// --- Consolidated from pattern_nested_viewport_percent_meet_slice_render_test.go ---
func TestPatternPercentagesWithNestedViewBoxMeetAndSlice(t *testing.T) {
	tests := []struct {
		name, preserve string
		marks, gaps [][2]int
	}{
		{
			name: "meet letterboxes vertically",
			preserve: "xMidYMid meet",
			// The 16x8 viewBox is centered in a 16x12 viewport.
			// Percentage tile geometry is 8x4 at user coordinate (4,2).
			marks: [][2]int{{10, 7}, {18, 7}, {10, 11}, {18, 11}},
			gaps: [][2]int{{14, 7}, {10, 9}, {16, 11}},
		},
		{
			name: "slice crops horizontally",
			preserve: "xMidYMid slice",
			// Slice scales the viewBox by 1.5 and crops 4 viewport
			// units from each horizontal side. Tile period becomes 12x6.
			// Sample well inside the transformed marks: their device-space
			// bounds are x=[19,22), y=[6.5,9.5) and y=[12.5,15.5).
			// Integer pixel (20,6) lies on the first mark's top edge, not
			// in its fully covered interior.
			marks: [][2]int{{20, 7}, {20, 13}},
			gaps: [][2]int{{16, 7}, {20, 10}, {23, 7}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
						x="25%" y="25%" width="50%" height="50%">
						<!-- userSpaceOnUse content shares the referencing user space;
						     align the mark with the percentage-derived tile origin. -->
						<rect x="4" y="3" width="2" height="2" fill="red"/>
					</pattern>
				</defs>
				<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 8"
					preserveAspectRatio="` + tt.preserve + `" overflow="hidden">
					<rect x="10" y="20" width="16" height="8" fill="url(#p)"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 48, Height: 28})
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}

			isRed := func(x, y int) bool {
				got := img.RGBAAt(x, y)
				return got.R >= 240 && got.G <= 15 && got.B <= 15 && got.A >= 240
			}
			isClear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

			for _, point := range tt.marks {
				if !isRed(point[0], point[1]) {
					t.Errorf("Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}
			for _, point := range tt.gaps {
				if !isClear(point[0], point[1]) {
					t.Errorf("Pattern tile gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}

			// The nested SVG viewport is [8,24) x [2,14), regardless
			// of whether its viewBox content is letterboxed or sliced.
			for y := 2; y < 14; y++ {
				for x := 0; x < 8; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to left at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
				for x := 24; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to right at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to top at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 14; y < 28; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to bottom at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
		})
	}
}

// --- Consolidated from pattern_nested_viewport_test.go ---
func TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10" y="20" width="4" height="4">
				<g transform="skewX(45)">
					<!-- Keep the mark in the nested viewBox user space after
					     skewX adds y to x and the tile origin is normalized. -->
					<rect x="-10" y="20" width="2" height="6" fill="red"/>
				</g>
			</pattern>
		</defs>
		<g transform="translate(3 1) scale(1.5)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil {
		t.Fatal(err)
	}

	// The ancestor transform maps the nested viewport to device pixels
	// [15,39) x [4,22). Pattern overflow must be clipped after all
	// transforms, not merely against the untransformed nested viewport.
	for y := 4; y < 22; y++ {
		for x := 0; x < 15; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to left at (%d,%d): %#v", x, y, got)
			}
		}
		for x := 39; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to right at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to top at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 22; y < 28; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to bottom at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if got := img.RGBAAt(17, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("transformed nested Pattern did not paint its viewport at (17,4): %#v", got)
	}
}

// --- Consolidated from pattern_nested_viewport_xy_percent_test.go ---
func TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<pattern id="root-pattern" patternUnits="userSpaceOnUse" x="25%" y="25%" width="50%" height="50%">
				<!-- userSpaceOnUse content uses the root user coordinate system. -->
				<rect x="10" y="6" width="2" height="2" fill="red"/>
			</pattern>
			<pattern id="nested-pattern" patternUnits="userSpaceOnUse" x="25%" y="25%" width="50%" height="50%">
				<!-- This Pattern is referenced in a different user coordinate
				     system (viewBox 10 20 12 12), so its content is separate. -->
				<rect x="3" y="3" width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#nested-pattern)"/>
		</svg>
		<rect x="0" y="0" width="16" height="12" fill="url(#root-pattern)"/>
		<rect x="0" y="12" width="16" height="12" fill="url(#root-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatal(err)
	}

	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	transparent := func(x, y int) bool {
		return img.RGBAAt(x, y).A == 0
	}

	// Root viewport: x=10, y=6, tile size=20x12.
	for _, point := range [][2]int{{10, 6}, {11, 7}, {10, 18}} {
		if !red(point[0], point[1]) {
			t.Errorf("root viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{10, 2}, {10, 13}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("root viewport Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// Nested viewBox 10 20 12 12: x=3, y=3, tile size=6x6.
	// The viewBox transform maps visible repeated marks to device positions (25,1) and (31,7).
	for _, point := range [][2]int{{25, 1}, {26, 2}, {31, 7}} {
		if !red(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{28, 1}, {25, 4}, {31, 4}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}

// Consolidated from pattern_object_bbox_clip_composition_test.go
func TestObjectBoundingBoxPatternAndClipPathShareTargetCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#p)" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The target-local Pattern has a four-pixel tile with two pixels of
	// content. The object-bounding-box clip keeps only the first four
	// target-local pixels, so the second tile and the clipped half do not leak.
	for _, point := range [][2]int{{3, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected Pattern content at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {7, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent Pattern gap or clipped exterior at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}

// Consolidated from pattern_rotated_target_mixed_units_test.go
func TestMixedUnitPatternWithObjectBoundingBoxTilesRespectsRotatedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="mixed" patternUnits="objectBoundingBox"
				patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="50%" height="100%">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(8 1) rotate(90)">
			<rect width="4" height="2" fill="url(#mixed)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The objectBoundingBox tile is half the target's local width. Its
	// user-space content paints the first half of each tile. Rotation maps
	// that local X alternation onto device Y; it must not be rebuilt from
	// the axis-aligned device-space bounds.
	for _, point := range []image.Point{{7, 1}, {7, 3}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Errorf("expected mixed-unit Pattern paint at %v, got %#v", point, got)
		}
	}
	for _, point := range []image.Point{{7, 2}, {7, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("expected mixed-unit Pattern gap at %v, got %#v", point, got)
		}
	}
}

// Consolidated from pattern_shared_definition_different_target_sizes_test.go
func TestSharedPatternDefinitionRendersContentAgainstEachTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared)"/>
		<rect x="12" y="0" width="4" height="4" fill="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The same Pattern definition is painted onto two target boxes with
	// different widths. Its objectBoundingBox content must be recomputed for
	// each target: 25% is two user units in the first box and one in the
	// second. The user-space tile remains four units wide in both cases.
	for _, x := range []int{0, 1, 4, 5, 12} {
		if got := img.RGBAAt(x, 1); got.R < 240 || got.A < 240 {
			t.Errorf("shared Pattern should paint target-specific content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 13, 14, 15} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("shared Pattern should leave target-specific gap at x=%d, got %#v", x, got)
		}
	}
}

// Consolidated from pattern_shared_definition_same_bounds_different_ctm_test.go
func TestSharedPatternDefinitionSeparatesSameBoundsAcrossCTMs(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared-ctm" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared-ctm)"/>
		<g transform="translate(12 0)">
			<rect x="0" y="0" width="8" height="4" fill="url(#shared-ctm)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatalf("render shared Pattern under distinct CTMs: %v", err)
	}

	// Both targets have identical local geometry and therefore identical
	// target-local Pattern content. The second target is translated by its
	// parent; its painted and transparent intervals must move with it without
	// reusing a device-space tile from the first CTM.
	for _, offset := range []int{0, 12} {
		for _, x := range []int{0, 1, 4, 5} {
			got := img.RGBAAt(offset+x, 1)
			if got.R < 240 || got.A < 240 {
				t.Errorf("expected translated target-local Pattern paint at x=%d, got %#v", offset+x, got)
			}
		}
		for _, x := range []int{2, 3, 6, 7} {
			got := img.RGBAAt(offset+x, 1)
			if got.A != 0 {
				t.Errorf("Pattern paint leaked into target-local gap at x=%d: %#v", offset+x, got)
			}
		}
	}
	for x := 8; x < 12; x++ {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("translated Pattern painted between targets at x=%d: %#v", x, got)
		}
	}
}

// Consolidated from pattern_shared_nested_context_different_targets_test.go
func TestSharedNestedContextualPatternRendersForDifferentTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#outer)"/>
		<rect x="12" y="0" width="4" height="4" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatalf("render shared nested contextual Pattern definitions: %v", err)
	}

	for _, region := range []struct {
		name string
		minX int
		maxX int
	}{{"wide target", 0, 8}, {"narrow target", 12, 16}} {
		bluePixels := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := region.minX; x < region.maxX; x++ {
				got := img.RGBAAt(x, y)
				if got.B > 200 && got.R < 80 && got.A > 200 {
					bluePixels++
				}
			}
		}
		if bluePixels == 0 {
			t.Errorf("%s received no nested contextual Pattern paint", region.name)
		}
	}

	// The gap between the two target shapes must not be painted by either
	// target's nested Pattern context.
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 8; x < 12; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("nested Pattern leaked paint into the gap at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

// Consolidated from pattern_skewed_nested_viewport_percent_render_test.go
func TestPatternPercentagesRenderInsideSkewedNestedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%">
				<rect x="4" y="3" width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="skewX(15)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	isRed := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.G <= 15 && got.B <= 15 && got.A >= 240
	}
	isClear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// The percentage-derived tile lattice starts at (4,3) with an 8x6
	// period. Within the target, repeated marks begin at (12,21),
	// (20,21), (12,27), and (20,27). The nested viewBox maps these
	// to (10,3), (18,3), (10,9), and (18,9) before ancestor skewX(15).
	for _, point := range [][2]int{{11, 4}, {19, 4}, {13, 10}, {21, 10}} {
		if !isRed(point[0], point[1]) {
			t.Errorf("skewed nested viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{16, 4}, {24, 4}, {17, 10}, {25, 10}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("skewed nested viewport Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// The skewed viewport is a parallelogram. These samples lie outside
	// its transformed left/right edges or beyond its top/bottom edges.
	for _, point := range [][2]int{{8, 5}, {27, 5}, {10, 13}, {29, 13}, {10, 1}, {20, 1}, {20, 15}, {30, 15}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("Pattern escaped skewed nested viewport at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}

// Consolidated from pattern_stroke_cap_join_test.go
func TestPatternStrokeMatchesSolidPaintForLineCapsAndJoins(t *testing.T) {
	cases := []struct {
		name string
		cap  string
		join string
	}{
		{name: "butt-miter", cap: "butt", join: "miter"},
		{name: "square-bevel", cap: "square", join: "bevel"},
		{name: "round-round", cap: "round", join: "round"},
		{name: "round-miter", cap: "round", join: "miter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stroke string) []byte {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="0 0 24 20">
					<defs><pattern id="solid" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="red"/>
					</pattern></defs>
					<path d="M4 4 H12 V14" fill="none" stroke="` + stroke + `"
						stroke-width="4" stroke-linecap="` + tc.cap + `" stroke-linejoin="` + tc.join + `"/>
				</svg>`)
				img, err := Render(src, Options{Width: 24, Height: 20})
				if err != nil {
					t.Fatalf("Render with stroke %q failed: %v", stroke, err)
				}
				return img.Pix
			}
			patternPixels := render("url(#solid)")
			solidPixels := render("red")
			if string(patternPixels) != string(solidPixels) {
				t.Fatalf("Pattern stroke pixels differ from equivalent solid stroke for linecap=%s linejoin=%s", tc.cap, tc.join)
			}
		})
	}
}

// Consolidated from pattern_transform_test.go
// Pattern transform composition, coordinate mapping, and CSS cascade tests.
func TestPatternCSSInlineTransformAcceptsImportant(t *testing.T) {
	render := func(priority string) []color.NRGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"
					patternTransform="translate(0 0)" style="transform:translate(1px, 0px) PRIORITY">
					<rect width="1" height="2" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`)
		src = []byte(strings.ReplaceAll(string(src), "PRIORITY", priority))
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(priority=%q) error = %v", priority, err)
		}
		pixels := make([]color.NRGBA, 0, 8*4)
		for y := 0; y < 4; y++ {
			for x := 0; x < 8; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	want := render("")
	for _, priority := range []string{"!important", "! IMPORTANT", "!  ImPoRtAnT  "} {
		got := render(priority)
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("pixel %d differs with priority %q: got %#v, want %#v", i, priority, got[i], want[i])
			}
		}
	}
}

func TestPatternObjectBoundingBoxTransformOrderWithTranslateThenScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="translate(0.25 0) scale(2)">
				<rect width="0.25" height="1" fill="green"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{4, 5, 6, 7} {
		// SVG's named color "green" is #008000 (G=128), not lime (#00ff00).
		if got := img.RGBAAt(x, 2); got.R > 5 || got.G < 120 || got.B > 5 || got.A < 240 {
			t.Fatalf("post-multiplied Pattern transform should paint opaque SVG green at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 8, 9} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("Pattern transform order should leave x=%d transparent: %#v", x, got)
		}
	}
}


// A non-uniform scale and translation do not commute. The two fixtures below
// intentionally reverse their transform-list order: with an 8-unit-wide
// object box, scale(2 1) translate(.25 0) paints the right half of the host,
// while translate(.25 0) scale(2 1) paints the middle half. These absolute
// samples guard against implementations that accidentally compare two
// equally misplaced Pattern outputs.
func TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder(t *testing.T) {
	render := func(transform string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
			<defs>
				<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
					x="0" y="0" width="0.5" height="1" patternTransform="` + transform + `">
					<rect width="0.25" height="1" fill="green"/>
				</pattern>
			</defs>
			<rect x="2" y="1" width="8" height="2" fill="url(#p)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 4})
		if err != nil {
			t.Fatalf("Render(%q): %v", transform, err)
		}
		return img
	}

	assertRow := func(img *image.RGBA, painted, transparent []int, label string) {
		t.Helper()
		for _, x := range painted {
			got := img.RGBAAt(x, 2)
			// SVG's named color "green" is #008000, not lime (#00ff00).
			if got.R > 5 || got.G < 120 || got.B > 5 || got.A < 240 {
				t.Errorf("%s: expected opaque SVG green at (%d,2), got %#v", label, x, got)
			}
		}
		for _, x := range transparent {
			got := img.RGBAAt(x, 2)
			if got.A != 0 {
				t.Errorf("%s: expected transparency at (%d,2), got %#v", label, x, got)
			}
		}
	}

	scaleThenTranslate := render("scale(2 1) translate(0.25 0)")
	translateThenScale := render("translate(0.25 0) scale(2 1)")
	assertRow(scaleThenTranslate, []int{6, 7, 8, 9}, []int{2, 3, 4, 5}, "scale then translate")
	assertRow(translateThenScale, []int{4, 5, 6, 7}, []int{2, 3, 8, 9}, "translate then scale")
	if bytes.Equal(scaleThenTranslate.Pix, translateThenScale.Pix) {
		t.Fatal("reversing non-commuting Pattern transforms produced identical pixels")
	}
}

func renderPatternTransformComposition(t *testing.T, transformAttr string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+transformAttr+`>
				<rect width="1" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertPatternTransformCompositionPixels(t *testing.T, img *image.RGBA) {
	t.Helper()
	for _, x := range []int{2, 3, 10, 11} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Errorf("transformed tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("transformed tile should leave x=%d transparent, got %#v", x, got)
		}
	}
}

func TestPatternTransformAttributeComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `patternTransform="translate(2 0) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}

func TestPatternCSSInlineTransformComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `style="transform: translate(2px, 0px) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}

func renderPatternCoordinateSystemFixture(t *testing.T, patternAttrs, child string, width, height int) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs><pattern id="p" `+patternAttrs+`>`+child+`</pattern></defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = width, height
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertRedAndTransparentX(t *testing.T, img *image.RGBA, redX, clearX []int) {
	t.Helper()
	for _, x := range redX {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 { t.Errorf("expected red at (%d,2), got %#v", x, got) }
	}
	for _, x := range clearX {
		got := img.RGBAAt(x, 2)
		if got.A != 0 { t.Errorf("expected transparency at (%d,2), got %#v", x, got) }
	}
}

func TestPatternTransformKeepsViewBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" viewBox="0 0 2 2" patternTransform="translate(2 0)"`,
		`<rect width="1" height="2" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}

func TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4" patternTransform="translate(2 0)"`,
		`<rect width="0.125" height="1" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}

// Consolidated from pattern_transformed_nested_viewport_percent_render_test.go
func TestPatternPercentagesResolveBeforeAncestorViewportTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%">
				<rect x="4" y="3" width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(3 1) scale(1.5)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	isRed := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.G <= 15 && got.B <= 15 && got.A >= 240
	}
	isClear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// In the nested viewBox (10,20,16,12), the percentage-derived
	// tile origin is (4,3) and its size is (8,6). The target rectangle
	// intersects repeated tiles at (12,21), (20,21), (12,27), and
	// (20,27); after the viewBox and ancestor transforms, their device
	// origins are (18,5.5), (30,5.5), (18,14.5), and (30,14.5).
	for _, point := range [][2]int{{19, 7}, {20, 7}, {31, 7}, {32, 7}, {19, 16}, {20, 16}, {31, 16}, {32, 16}} {
		if !isRed(point[0], point[1]) {
			t.Errorf("transformed nested viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{25, 7}, {27, 7}, {19, 11}, {31, 11}, {25, 16}, {19, 13}, {31, 13}, {25, 16}} {
		if !isClear(point[0], point[1]) {
			t.Errorf("Pattern percentage content unexpectedly painted in tile gap at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// The transformed nested SVG viewport occupies device bounds [15,39) x [4,22).
	for y := 4; y < 22; y++ {
		for x := 0; x < 15; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to left at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
		for x := 39; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to right at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to top at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
	for y := 22; y < 28; y++ {
		for x := 0; x < 48; x++ {
			if !isClear(x, y) {
				t.Fatalf("Pattern escaped transformed nested viewport to bottom at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
			}
		}
	}
}

// Consolidated from pattern_viewbox_geometry_test.go
func TestPatternViewBoxTransformAllPreserveAspectRatioAlignments(t *testing.T) {
	tests := []struct {
		align string
		wantX, wantY float64
	}{
		{align: "xMinYMin", wantX: 0, wantY: 0},
		{align: "xMidYMin", wantX: 0, wantY: 0},
		{align: "xMaxYMin", wantX: 0, wantY: 0},
		{align: "xMinYMid", wantX: 0, wantY: 2},
		{align: "xMidYMid", wantX: 0, wantY: 2},
		{align: "xMaxYMid", wantX: 0, wantY: 2},
		{align: "xMinYMax", wantX: 0, wantY: 4},
		{align: "xMidYMax", wantX: 0, wantY: 4},
		{align: "xMaxYMax", wantX: 0, wantY: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 4 2", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != tt.wantY {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,%v)", got, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestPatternViewBoxTransformSliceAndNoneGeometry(t *testing.T) {
	t.Run("slice alignment", func(t *testing.T) {
		got, ok := patternViewBoxTransform("0 0 4 2", "xMaxYMid slice", 8, 8)
		if !ok {
			t.Fatal("valid slice alignment rejected")
		}
		if got.a != 4 || got.d != 4 || got.e != -8 || got.f != 0 {
			t.Fatalf("slice transform = %#v, want scale 4 and horizontal crop offset -8", got)
		}
	})
	t.Run("none uses independent axis scales", func(t *testing.T) {
		got, ok := patternViewBoxTransform("1 2 4 2", "none", 8, 8)
		if !ok {
			t.Fatal("valid none alignment rejected")
		}
		if got.a != 2 || got.d != 4 || got.e != -2 || got.f != -8 {
			t.Fatalf("none transform = %#v, want scales (2,4) and offsets (-2,-8)", got)
		}
	})
}

func TestPatternViewBoxRejectsMalformedCommaSeparators(t *testing.T) {
	for _, raw := range []string{
		",0 0 4 4", "0 0 4 4,", "0,,0 4 4", "0, ,0 4 4", "0\u00a00 4 4", "0 0\u00a04 4",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); ok {
				t.Fatalf("malformed viewBox %q accepted", raw)
			}
		})
	}
	for _, raw := range []string{"0 0 4 4", "0,0 4 4", "0 0,4 4", "0, 0, 4, 4", "0-1 4 4", "0 0 4+4", "+0-.5 4. 4e0", "0,0+4,4"} {
		t.Run("valid_"+raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); !ok {
				t.Fatalf("valid viewBox number list %q rejected", raw)
			}
		})
	}
}

func TestPatternViewBoxRejectsNonSVGNumberSyntax(t *testing.T) {
	for _, raw := range []string{
		"0x1p2 0 4 4",
		"0 0 4 4 trailing",
		"0 0 4e 4",
		"0 0 --4 4",
		"0 0 4 4 5",
		"0 0, ,4 4",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, ok := patternViewBoxTransform(raw, "xMidYMid meet", 8, 8); ok {
				t.Fatalf("invalid SVG viewBox number list %q accepted", raw)
			}
		})
	}
}

func TestPatternXMLWhitespaceTokenizerDoesNotSplitUnicodeSpaces(t *testing.T) {
	got := splitPatternXMLWhitespace("xMidYMid\u00a0meet\t slice")
	want := []string{"xMidYMid\u00a0meet", "slice"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitPatternXMLWhitespace() = %#v, want %#v", got, want)
	}
}

func TestPatternViewBoxTransformRejectsNonFiniteResults(t *testing.T) {
	for _, raw := range []string{
		"NaN 0 4 4",
		"Inf 0 4 4",
		"0 0 +Inf 4",
		"0 0 4 -Inf",
		"1e308 0 1e-308 1",
	} {
		t.Run(raw, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(raw, "xMinYMin meet", 8, 8); ok {
				t.Fatalf("non-finite viewBox %q returned a valid transform: %#v", raw, got)
			}
		})
	}
}

func TestPatternViewBoxTransformHorizontalAlignmentOffsets(t *testing.T) {
	tests := []struct {
		align string
		wantX float64
	}{
		{align: "xMinYMin", wantX: 0},
		{align: "xMidYMid", wantX: 2},
		{align: "xMaxYMax", wantX: 4},
	}
	for _, tt := range tests {
		t.Run(tt.align, func(t *testing.T) {
			got, ok := patternViewBoxTransform("0 0 2 4", tt.align+" meet", 8, 8)
			if !ok {
				t.Fatal("valid alignment rejected")
			}
			if got.a != 2 || got.d != 2 || got.e != tt.wantX || got.f != 0 {
				t.Fatalf("transform = %#v, want scale (2,2) and offset (%v,0)", got, tt.wantX)
			}
		})
	}
}


func TestPatternViewBoxTransformAccountsForNonZeroViewBoxOrigin(t *testing.T) {
	tests := []struct {
		name string
		viewBox string
		preserve string
		width, height int
		want matrix
	}{
		{
			name: "meet with vertical alignment",
			viewBox: "10 20 4 2",
			preserve: "xMinYMid meet",
			width: 8, height: 8,
			want: matrix{a: 2, d: 2, e: -20, f: -38},
		},
		{
			name: "slice with right bottom alignment",
			viewBox: "10 20 4 2",
			preserve: "xMaxYMax slice",
			width: 8, height: 8,
			want: matrix{a: 4, d: 4, e: -48, f: -80},
		},
		{
			name: "none with independent scales",
			viewBox: "10 20 4 2",
			preserve: "none",
			width: 8, height: 8,
			want: matrix{a: 2, d: 4, e: -20, f: -80},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternViewBoxTransform(tt.viewBox, tt.preserve, tt.width, tt.height)
			if !ok {
				t.Fatal("valid non-zero-origin viewBox rejected")
			}
			if got != tt.want {
				t.Fatalf("transform = %#v, want %#v", got, tt.want)
			}
			// The source viewBox origin must map to the alignment offset,
			// independently of the source-space origin values.
			x, y := got.point(10, 20)
			if x != tt.want.e+10*tt.want.a || y != tt.want.f+20*tt.want.d {
				t.Fatalf("mapped viewBox origin = (%v,%v), unexpected transform", x, y)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_nonzero_origin_render_test.go ---
func TestPatternViewBoxNonZeroOriginComposesWithPatternTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="10 20 4 2" preserveAspectRatio="xMinYMid meet"
				patternTransform="translate(2 0)">
				<rect x="11" y="20" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-zero viewBox origin maps the child to tile-local x=[1,2),
	// y=[1,3). patternTransform translates the repeating tile lattice by
	// two user units, so the red column appears at x=3,7,11,15.
	for y := 0; y < 4; y++ {
		for x := 0; x < 16; x++ {
			got := img.RGBAAt(x, y)
			wantRed := (x == 3 || x == 7 || x == 11 || x == 15) && (y == 1 || y == 2)
			if wantRed {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("transformed non-zero-origin viewBox should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("unexpected paint outside transformed non-zero-origin viewBox content at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

// --- Consolidated from pattern_viewbox_numeric_safety_test.go ---
func TestPatternViewBoxTransformRejectsFiniteInputOverflow(t *testing.T) {
	tests := []struct {
		name, viewBox, preserveAspectRatio string
	}{
		{name: "nonuniform scale overflow", viewBox: "0 0 1e-308 1", preserveAspectRatio: "none"},
		{name: "viewBox origin translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "none"},
		{name: "aligned translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "xMidYMid meet"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(tt.viewBox, tt.preserveAspectRatio, 16, 16); ok {
				t.Fatalf("patternViewBoxTransform(%q, %q) = %#v, true; want rejection", tt.viewBox, tt.preserveAspectRatio, got)
			}
		})
	}
}

func TestPatternViewBoxTransformKeepsFiniteMappings(t *testing.T) {
	for _, par := range []string{"none", "xMinYMin meet", "xMaxYMax slice"} {
		got, ok := patternViewBoxTransform("10 20 4 2", par, 16, 16)
		if !ok {
			t.Fatalf("patternViewBoxTransform(%q) rejected valid finite mapping", par)
		}
		if !got.finite() {
			t.Fatalf("patternViewBoxTransform(%q) returned non-finite matrix: %#v", par, got)
		}
	}
}


func TestPatternViewBoxTransformRejectsEmptyCommaSeparatedComponents(t *testing.T) {
	for _, viewBox := range []string{
		",0 0 4 4",
		"0 0 4 4,",
		"0,,0 4 4",
		"0, ,0,4,4",
		"0 , , 0 4 4",
		"0\u00a00 4 4",
		"0 0\u00a04 4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); ok {
				t.Fatalf("malformed viewBox %q unexpectedly produced transform %#v", viewBox, got)
			}
		})
	}
}

func TestPatternViewBoxTransformAcceptsCommaWhitespaceSeparators(t *testing.T) {
	for _, viewBox := range []string{
		"0,0,4,4",
		"0 , 0 , 4 , 4",
		"0 0,4 4",
		"0\t,\t0\n4\r4",
		"0 0 4 4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); !ok || !got.finite() {
				t.Fatalf("valid comma-wsp viewBox %q rejected: transform=%#v ok=%v", viewBox, got, ok)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_preserve_aspect_ratio_test.go ---
func TestPatternViewBoxTransformValidatesPreserveAspectRatioGrammar(t *testing.T) {
	tests := []struct {
		name string
		value string
		valid bool
	}{
		{name: "omitted uses default", value: "", valid: true},
		{name: "none", value: "none", valid: true},
		{name: "defer prefix before none falls back", value: "defer none", valid: true},
		{name: "defer prefix before alignment falls back", value: "defer xMidYMid meet", valid: true},
		{name: "alignment with default meet", value: "xMaxYMin", valid: true},
		{name: "slice", value: "xMinYMax slice", valid: true},
		{name: "unknown alignment falls back", value: "xCenterYMid", valid: true},
		{name: "unknown mode falls back", value: "xMidYMid stretch", valid: true},
		// Invalid attribute values use the SVG initial value, so they still
		// produce a valid transform. SVG 2 also ignores meetOrSlice for none.
		{name: "none with meet ignored", value: "none meet", valid: true},
		{name: "none with slice ignored", value: "none slice", valid: true},
		{name: "defer without alignment falls back", value: "defer", valid: true},
		{name: "defer with alignment falls back", value: "defer xMidYMid meet", valid: true},
		{name: "defer with extra token falls back", value: "defer xMidYMid meet extra", valid: true},
		{name: "extra token falls back", value: "xMidYMid meet extra", valid: true},
		{name: "leading defer repeated falls back", value: "defer defer xMidYMid", valid: true},
		{name: "case-sensitive keyword falls back", value: "XMidYMid meet", valid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := patternViewBoxTransform("0 0 4 2", tt.value, 8, 8)
			if ok != tt.valid {
				t.Fatalf("patternViewBoxTransform(..., %q, ...) valid = %v, want %v", tt.value, ok, tt.valid)
			}
		})
	}
}

// --- Consolidated from pattern_viewbox_slice_geometry_test.go ---
// Pattern viewBox slice clipping, alignment, and composition regressions.

// ---- Merged from pattern_viewbox_slice_alignment_clip_test.go ----

func TestPatternViewBoxRightAlignedSliceClipsAtTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect x="3" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// xMax slice aligns the right edge of the scaled 2:1 viewBox with the
	// square tile. The child crosses the right tile edge before clipping.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("right-aligned slice content should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("right-aligned slice should clip outside the tile at x=%d, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_viewbox_slice_clip_path_composition_test.go ----

func TestPatternViewBoxSliceClipsBeforeTargetClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<clipPath id="window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="3" height="4"/>
			</clipPath>
		</defs>
		<rect width="8" height="4" fill="url(#p)" clip-path="url(#window)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice maps the Pattern child to columns 2 and 3 in each tile.
	// The independent user-space ClipPath retains only column 3.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/ClipPath intersection should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/ClipPath composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_filter_composition_test.go ----

func TestPatternViewBoxSliceComposesWithOffsetFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feOffset dx="1" dy="0"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="url(#p)" filter="url(#shift)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice paints source columns 2-3 in each 4px tile. The offset
	// filter moves that paint one pixel right, and its explicit filter
	// region clips the final repeated tile at the right edge of the canvas.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 4 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Filter output should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Filter composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_group_transform_test.go ----

func TestPatternViewBoxSliceClippingSurvivesTranslatedGroup(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<rect width="8" height="4" fill="url(#p)"/>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The Pattern's local slice viewport is clipped before the target's
	// translated group transform is applied to the composed paint.
	for _, x := range []int{4, 5, 8, 9} {
		got := img.RGBAAt(x, 3)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("translated slice content should paint red at (%d,3), got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11} {
		if got := img.RGBAAt(x, 3); got.A != 0 {
			t.Errorf("translated slice should leave (%d,3) transparent, got %#v", x, got)
		}
	}
	for _, y := range []int{0, 5, 6, 7} {
		for x := 0; x < 12; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("translated slice should not paint outside transformed target at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_horizontal_alignment_test.go ----

func TestPatternViewBoxSliceHorizontalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="left" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMidYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="right" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMaxYMid slice">
				<rect x="3" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#left)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#right)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// For a 4x2 viewBox sliced into a 4x4 tile, the horizontal alignment
	// offsets are 0, -2 and -4 device pixels. Each fixture positions its
	// child so that the expected visible pair distinguishes that alignment.
	wantRed := map[int]bool{2: true, 3: true, 4: true, 5: true, 10: true, 11: true}
	for y := 0; y < 4; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if wantRed[x] {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_left_top_edges_test.go ----

func TestPatternViewBoxSliceClipsAtLeftTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="-0.5" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the left edge of each tile. Only its in-tile
	// half-column is visible; the negative half must not wrap into a gap.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("left-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

func TestPatternViewBoxSliceClipsAtTopTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="-0.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child crosses the top edge of each tile. Its negative half-row
	// is clipped, while the first in-tile row repeats at every tile origin.
	for _, y := range []int{0, 4} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("top-edge slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{1, 2, 3, 5, 6, 7} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("top-edge slice should clip outside child at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_mask_composition_test.go ----

func TestPatternViewBoxSliceComposesWithAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<mask id="window" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<rect x="3" y="0" width="5" height="4" fill="white"/>
			</mask>
		</defs>
		<rect width="8" height="4" fill="url(#p)" mask="url(#window)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Slice scales the 4x2 viewBox by 2, mapping the child rectangle
	// to tile columns [2,4). Repeating the 4-unit tile places the next
	// red interval at [6,8). The alpha mask keeps device columns [3,8),
	// so the visible intersection is x=3,6,7.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 6 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("slice/Mask intersection should be red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("slice/Mask composition should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_nested_content_transform_test.go ----

func TestPatternViewBoxSliceClipsNestedTransformedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<g transform="translate(0.5 0)">
					<g>
						<rect x="1" y="0" width="1" height="2" fill="red"/>
					</g>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested content Group shifts the rectangle by one tile-space pixel
	// after the viewBox scale. Only its final column remains inside each tile.
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 || x == 7 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("nested slice content should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("nested slice content should be clipped or transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// --- Consolidated from pattern_viewbox_slice_render_test.go ---
func TestPatternViewBoxSliceCropsContentToTileViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 to fill the 1:1 tile viewport.
	// The child rectangle therefore occupies columns 2..3 in each tile.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("slice-scaled content should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("slice viewport should leave x=%d transparent, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_viewbox_slice_nested_group_transform_test.go ----

func TestPatternViewBoxSliceClippingSurvivesNestedGroupTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<g transform="scale(2 1)">
				<rect width="4" height="4" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Nested transforms place the 4×4 target in [2,10)×[1,5).
	// Pattern paint must remain clipped to the composed group transform.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("nested transformed Pattern target painted outside bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("nested transformed Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_non_square_tile_test.go ----

func TestPatternViewBoxSliceClipsIntoNonSquareTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The 2:1 viewBox is scaled by 2 into a 6:4 tile. The excess
	// horizontal content is cropped on the right by the Pattern viewport.
	for _, x := range []int{2, 3, 8, 9} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("non-square slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 10, 11} {
		for y := 0; y < 4; y++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("non-square slice should clip or leave gap at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_slice_non_uniform_scale_test.go ----

func TestPatternViewBoxSliceClippingSurvivesNonUniformTargetScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) scale(2 1)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The non-uniform scale maps the 4×4 target to an 8×4 device-space
	// rectangle at [2,10)×[1,5). Pattern paint must stay within that extent.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x >= 10 || y < 1 || y >= 5 {
				t.Errorf("scaled Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("non-uniformly scaled Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_rotated_target_test.go ----

func TestPatternViewBoxSliceClippingSurvivesRotatedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(8 0) rotate(90)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The square target is rotated into the [4,8]×[0,4] device-space
	// bounds. Pattern content must remain clipped to that transformed shape.
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if got.A != 0 {
				painted++
				if x < 4 || x >= 8 || y >= 4 {
					t.Errorf("rotated Pattern target painted outside transformed bounds at (%d,%d): %#v", x, y, got)
				}
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_skewed_target_test.go ----

func TestPatternViewBoxSliceClippingSurvivesSkewedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" transform="translate(2 1) skewX(20)" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// skewX(20) maps the target square to a parallelogram whose bounding
	// box is contained in x=[2, 2+4+tan(20°)*4], y=[1,5].
	painted := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				continue
			}
			painted++
			if x < 2 || x > 9 || y < 1 || y >= 5 {
				t.Errorf("skewed Pattern target painted outside conservative bounds at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if painted == 0 {
		t.Fatal("skewed Pattern target produced no painted pixels")
	}
}

// ---- Merged from pattern_viewbox_slice_vertical_alignment_test.go ----

func TestPatternViewBoxSliceVerticalAlignmentPositions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="top" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMin slice">
				<rect x="0" y="0.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMid slice">
				<rect x="0" y="1.5" width="2" height="1" fill="red"/>
			</pattern>
			<pattern id="bottom" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="2.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="8" fill="url(#top)"/>
		<rect x="4" y="0" width="4" height="8" fill="url(#middle)"/>
		<rect x="8" y="0" width="4" height="8" fill="url(#bottom)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is sliced into each square tile at scale 2.
	// Its source width therefore maps across the complete 4-unit tile;
	// xMid changes only the horizontal alignment of overflow (there is
	// none here). The three Y alignments place their source rectangles in
	// rows 1-2 and 5-6 respectively.
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 || y == 2 || y == 5 || y == 6 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("vertically aligned slice should paint red at (%d,%d), got %#v", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("vertically aligned slice should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// ---- Merged from pattern_viewbox_vertical_slice_clip_test.go ----

func TestPatternViewBoxVerticalSliceClipsAtTileEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 2 4" preserveAspectRatio="xMidYMax slice">
				<rect x="0" y="3.5" width="2" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The portrait viewBox is scaled by 2 and aligned at the bottom of
	// each square tile. The child extends below the tile and must be clipped.
	for _, y := range []int{3, 7} {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("visible vertical slice should paint red at (%d,%d), got %#v", x, y, got)
			}
		}
	}
	for _, y := range []int{0, 1, 2, 4, 5, 6} {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("vertical slice should clip outside tile at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}

// --- Consolidated from pattern_viewbox_transform_integration_test.go ---
func TestPatternTransformComposesWithViewBoxTilePlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2" patternTransform="translate(2 0)">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("translated viewBox Pattern should leave x=%d transparent: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("translated viewBox content missing at x=%d: %#v", x, got)
		}
	}
}

func TestPatternTransformCSSOverrideComposesWithViewBox(t *testing.T) {
	// Use an eight-unit tile so the CSS translation (2) and presentation
	// attribute translation (6) produce distinct phases. With a four-unit
	// tile these translations are equivalent modulo the repeat period.
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" width="8" height="4"
				viewBox="0 0 2 2" patternTransform="translate(6 0)"
				style="transform: translate(2px, 0px)">
				<rect width="1" height="2" fill="blue"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("CSS transform should move viewBox Pattern away from origin: %#v", got)
	}
	// The viewBox meet mapping places the source rectangle at tile x=[2,4).
	// CSS translate(2px) then moves that content to x=[4,6); the SVG
	// presentation attribute translate(6) must not win the CSS cascade.
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("CSS transform translation was not applied to viewBox content: %#v", got)
	}
	if got := img.RGBAAt(4, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("CSS transform was not composed with viewBox content mapping: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("translated viewBox content should end before x=6: %#v", got)
	}
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("presentation transform unexpectedly overrode inline CSS transform: %#v", got)
	}
}

// Consolidated from pattern_viewport_cache_different_viewbox_origins_test.go
func TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins(t *testing.T) {
	t.Setenv("GO_SVG_PATTERN_TRACE_ID", "origin-sensitive")
	t.Setenv("GO_SVG_PATTERN_TRACE_POINT", "7,3")
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
		<defs>
			<pattern id="origin-sensitive" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="25%" y="0"
				width="50%" height="100%">
				<rect x="3" width="2" height="100%" fill="red"/>
			</pattern>
		</defs>
		<svg x="4" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#origin-sensitive)"/>
		</svg>
		<svg x="24" y="0" width="12" height="8" viewBox="10 20 12 8">
			<rect x="10" y="20" width="12" height="8" fill="url(#origin-sensitive)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 12})
	if err != nil {
		t.Fatalf("Render() failed: %v", err)
	}
	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// The two nested SVGs have identical physical dimensions but different
	// viewBox origins. Their percentage-based Pattern tiles must be resolved
	// in each local coordinate system, not reused across the sibling scopes.
	for _, point := range [][2]int{{7, 3}, {13, 3}} {
		if !red(point[0], point[1]) {
			t.Errorf("first viewBox Pattern mark missing at (%d,%d): %#v",
				point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	// The second viewBox starts at (10,20). The same user-space tile
	// phase intersects it at user x=15..17, producing a mark at device x=30;
	// the sibling's first-tile positions must not be copied verbatim.
	if !red(30, 3) {
		t.Errorf("non-zero-origin viewBox Pattern mark missing at (30,3): %#v", img.RGBAAt(30, 3))
	}
	for _, point := range [][2]int{{27, 3}, {33, 3}, {17, 3}} {
		if !clear(point[0], point[1]) {
			t.Errorf("Pattern tile leaked across different viewBox origins at (%d,%d): %#v",
				point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}

// Consolidated from pattern_viewport_percentage_resolution_test.go
func TestPatternViewportPercentageUsesViewBoxExtentWithoutAddingOrigin(t *testing.T) {
	tests := []struct {
		name string
		raw string
		extent float64
		want float64
	}{
		{name: "x position percentage", raw: "25%", extent: 200, want: 50},
		{name: "width percentage", raw: "25%", extent: 200, want: 50},
		{name: "negative position percentage", raw: "-10%", extent: 200, want: -20},
		{name: "y percentage uses its own viewport extent", raw: "50%", extent: 80, want: 40},
		{name: "fractional percentage", raw: "12.5%", extent: 16, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, "userSpaceOnUse", tt.extent)
			if !ok {
				t.Fatal("valid viewport percentage rejected")
			}
			if got != tt.want {
				t.Fatalf("resolved coordinate = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPatternViewportPercentageRejectsInvalidContextAndSyntax(t *testing.T) {
	tests := []struct {
		name string
		raw, units string
		extent float64
	}{
		{name: "missing percentage number", raw: "%", units: "objectBoundingBox", extent: 100},
		{name: "zero viewport extent", raw: "25%", units: "userSpaceOnUse", extent: 0},
		{name: "negative viewport extent", raw: "25%", units: "userSpaceOnUse", extent: -1},
		{name: "non finite extent", raw: "25%", units: "userSpaceOnUse", extent: math.Inf(1)},
		{name: "missing percent number", raw: "%", units: "userSpaceOnUse", extent: 100},
		{name: "repeated percent", raw: "25%%", units: "userSpaceOnUse", extent: 100},
		{name: "unsupported unit", raw: "25em", units: "userSpaceOnUse", extent: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := parsePatternCoordinateInViewport(tt.raw, tt.units, tt.extent); ok {
				t.Fatalf("invalid viewport coordinate accepted as %v", got)
			}
		})
	}
}


// L559 — Pattern href invalid-target and optional-reference semantics.
func TestPatternHrefInvalidTargetsAndSelfContainedFallback(t *testing.T) {
	tests := []struct {
		name string
		defs string
		pattern string
		wantRed bool
	}{
		{
			name: "missing local target does not synthesize inherited content",
			defs: `<pattern id="derived" href="#missing" patternUnits="userSpaceOnUse" width="4" height="4"/>`,
			pattern: "derived",
		},
		{
			name: "non-Pattern target is ignored",
			defs: `<rect id="not-a-pattern" width="4" height="4" fill="green"/>
				<pattern id="derived" href="#not-a-pattern" patternUnits="userSpaceOnUse" width="4" height="4"/>`,
			pattern: "derived",
		},
		{
			name: "external URI is not treated as a local template",
			defs: `<pattern id="derived" href="https://example.invalid/pattern.svg#base"
				patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>`,
			pattern: "derived",
			wantRed: true,
		},
		{
			name: "self-reference does not suppress complete own definition",
			defs: `<pattern id="derived" href="#derived" patternUnits="userSpaceOnUse"
				width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>`,
			pattern: "derived",
			wantRed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>` + tt.defs + `</defs>
				<rect width="4" height="4" fill="url(#` + tt.pattern + `)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatalf("Render() failed: %v", err)
			}
			got := img.RGBAAt(2, 2)
			if tt.wantRed {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Fatalf("self-contained Pattern content = %#v, want opaque red", got)
				}
			} else if got.A != 0 {
				t.Fatalf("invalid Pattern template target unexpectedly painted: %#v", got)
			}
		})
	}
}


// L560: Pattern href uses the same percent-decoded same-document fragment
// grammar as Gradient and use, and malformed references fail closed without
// discarding drawable content owned by the referencing Pattern.
func TestPatternHrefPercentEncodedFragmentAndMalformedReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="sharedé" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="lime"/>
			</pattern>
			<pattern id="encoded" href="#shared%C3%A9" patternUnits="userSpaceOnUse" width="4" height="4"/>
			<pattern id="malformed" href="#shared%2Gtarget" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#encoded)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#malformed)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	encoded := img.RGBAAt(2, 2)
	if encoded.G < 200 || encoded.R > 30 || encoded.A < 240 {
		t.Fatalf("percent-encoded Pattern href pixel = %#v, want opaque green", encoded)
	}
	malformed := img.RGBAAt(6, 2)
	if malformed.R < 240 || malformed.G > 30 || malformed.A < 240 {
		t.Fatalf("malformed Pattern href should retain own red content, got %#v", malformed)
	}
}


// buildNestedContextualPatternUseDepthSVG creates an acyclic mixed
// outer-use / contextual-Pattern / inner-use chain with the requested total
// active reference depth. Keep the number of distinct Pattern definitions
// below buildPatterns' independent maxPatterns resource cap; nested <use>
// bridge scopes provide the remaining depth without weakening that cap.
const contextualPatternDepthPatternCount = 63

func buildNestedContextualPatternUseDepthSVG(referenceDepth int) []byte {
	patternCount := contextualPatternDepthPatternCount
	bridgeUseCount := referenceDepth - patternCount - 2 // outer use + final inner use
	if bridgeUseCount < 1 {
		panic("contextual Pattern reference depth requires at least one bridge use")
	}
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1" viewBox="0 0 1 1"><defs>`)
	for i := 0; i < patternCount; i++ {
		switch {
		case i == 0:
			fmt.Fprintf(&source, `<pattern id="context-depth-%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="1" height="1"><use href="#context-depth-bridge-0"/></pattern>`, i)
		case i+1 < patternCount:
			fmt.Fprintf(&source, `<pattern id="context-depth-%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="1" height="1"><rect width="1" height="1" fill="url(#context-depth-%d)"/></pattern>`, i, i+1)
		default:
			fmt.Fprintf(&source, `<pattern id="context-depth-%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="1" height="1"><use href="#context-depth-leaf"/></pattern>`, i)
		}
	}
	for i := 0; i < bridgeUseCount; i++ {
		if i+1 < bridgeUseCount {
			fmt.Fprintf(&source, `<g id="context-depth-bridge-%d"><use href="#context-depth-bridge-%d"/></g>`, i, i+1)
		} else {
			fmt.Fprintf(&source, `<g id="context-depth-bridge-%d"><rect width="1" height="1" fill="url(#context-depth-1)"/></g>`, i)
		}
	}
	source.WriteString(`<g id="context-depth-leaf"><rect width="1" height="1" fill="white"/></g><g id="context-depth-host"><rect width="1" height="1" fill="url(#context-depth-0)"/></g></defs><use href="#context-depth-host"/></svg>`)
	return []byte(source.String())
}

// L601: contextual Pattern builds participate in the same active reference
// budget as <use>, ClipPath, Mask, and Filter references. Nested bridge
// <use> scopes and the terminal inner <use> contribute alongside Pattern builds.
func TestContextualPatternUseReferenceDepthBoundary(t *testing.T) {
	tests := []struct {
		name          string
		referenceDepth int
		wantDepth     int
		wantOpaque    bool
	}{
		{name: "one below", referenceDepth: maxSVGReferenceDepth - 1, wantDepth: maxSVGReferenceDepth - 1, wantOpaque: true},
		{name: "exact limit", referenceDepth: maxSVGReferenceDepth, wantDepth: maxSVGReferenceDepth, wantOpaque: true},
		{name: "one over", referenceDepth: maxSVGReferenceDepth + 1, wantDepth: maxSVGReferenceDepth + 1, wantOpaque: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := DefaultOptions()
			opts.Width, opts.Height = 1, 1
			source := buildNestedContextualPatternUseDepthSVG(tc.referenceDepth)
			img, err := Render(source, opts)
			if err != nil {
				t.Fatalf("Render() with total reference depth %d: %v", tc.referenceDepth, err)
			}
			got := img.RGBAAt(0, 0)
			if tc.wantOpaque && got.A < 240 {
				root, parseErr := parseSVG(bytes.NewReader(source))
				debugBudget := &temporarySurfaceBudget{}
				debugDst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				var renderErr error
				if parseErr == nil {
					_, _, renderErr = renderTreeWithBudget(root, debugDst, debugBudget)
				}
				buildingPatterns := 0
				if debugBudget.patternContexts != nil {
					buildingPatterns = len(debugBudget.patternContexts.buildingDefinitions)
				}
				t.Fatalf("mixed outer-use/Pattern/inner-use depth %d pixel = %#v, want opaque; diagnostic parseErr=%v renderErr=%v patternFailure=%v failureGeneration=%d errorGeneration=%d activeScopes=%d buildingPatterns=%d retryPixel=%#v",
					tc.wantDepth, got, parseErr, renderErr, debugBudget.patternContextFailureErr,
					debugBudget.patternContextFailureGeneration, debugBudget.patternContextFailureErrGeneration,
					debugBudget.activeReferenceScopes, buildingPatterns, debugDst.RGBAAt(0, 0))
			}
			if !tc.wantOpaque && got.A != 0 {
				t.Fatalf("mixed outer-use/Pattern/inner-use depth %d pixel = %#v, want fail-closed transparency", tc.wantDepth, got)
			}
		})
	}
}


// L602: a rejected cross-context Pattern build must release the render-wide
// scope counter and temporary tiles so the same parsed tree and budget can
// render after the final inner reference is simplified.
func TestContextualPatternReferenceDepthFailureAllowsSameBudgetRetry(t *testing.T) {
	source := buildNestedContextualPatternUseDepthSVG(maxSVGReferenceDepth + 1)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() contextual Pattern fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("over-depth contextual Pattern render should fail closed without aborting document: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("over-depth contextual Pattern output = %#v, want transparent", got)
	}
	if budget.activeReferenceScopes != 0 || budget.usedPixels != 0 ||
		len(budget.maskStack) != 0 || len(budget.filterStack) != 0 || budget.patternContexts != nil {
		t.Fatalf("failed contextual Pattern render leaked budget state: scopes=%d pixels=%d masks=%v filters=%v cache=%p",
			budget.activeReferenceScopes, budget.usedPixels, budget.maskStack, budget.filterStack, budget.patternContexts)
	}

	var findNode func(*svgNode, string) *svgNode
	findNode = func(node *svgNode, id string) *svgNode {
		if node == nil {
			return nil
		}
		if node.attrs["id"] == id {
			return node
		}
		for _, child := range node.children {
			if found := findNode(child, id); found != nil {
				return found
			}
		}
		return nil
	}
	lastPattern := findNode(root, fmt.Sprintf("context-depth-%d", contextualPatternDepthPatternCount-1))
	if lastPattern == nil || len(lastPattern.children) != 1 {
		t.Fatal("contextual Pattern fixture is missing its final nested <use>")
	}
	leaf := lastPattern.children[0]
	leaf.name = "rect"
	leaf.attrs = map[string]string{"width": "1", "height": "1", "fill": "white"}

	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("retry with the same parsed tree and render budget failed: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got.A < 240 || got.R < 240 {
		t.Fatalf("same-budget contextual Pattern retry output = %#v, want opaque white", got)
	}
	if budget.activeReferenceScopes != 0 || budget.usedPixels != 0 ||
		len(budget.maskStack) != 0 || len(budget.filterStack) != 0 || budget.patternContexts != nil {
		t.Fatalf("successful contextual Pattern retry left budget state: scopes=%d pixels=%d masks=%v filters=%v cache=%p",
			budget.activeReferenceScopes, budget.usedPixels, budget.maskStack, budget.filterStack, budget.patternContexts)
	}
}

// L606: CSS custom properties are substituted before Pattern paint-server
// dependency discovery and before ordinary fill/stroke paint parsing.
func TestPatternPaintCSSVariablesResolveNestedPaintServersAndFallbacks(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
	<defs>
		<pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4" style="--nested-paint: url(#inner)">
			<rect width="4" height="4" fill="var(--nested-paint)"/>
		</pattern>
		<pattern id="inner" patternUnits="userSpaceOnUse" width="4" height="4">
			<rect width="4" height="4" fill="blue"/>
		</pattern>
	</defs>
	<rect x="0" y="0" width="4" height="4" fill="url(#outer)"/>
	<rect x="4" y="0" width="4" height="4" style="--fallback-paint: red" fill="var(--missing-paint, var(--fallback-paint))"/>
	<rect x="8" y="0" width="4" height="4" style="--cyclic-paint: var(--cyclic-paint)" fill="var(--cyclic-paint, green)" stroke="var(--missing-stroke, blue)" stroke-width="1"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil { t.Fatalf("render CSS-variable paint servers: %v", err) }
	if got := img.RGBAAt(1, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("nested Pattern referenced through custom property = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(5, 2); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("nested var() fallback fill = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(10, 2); got.G < 120 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("cyclic custom property did not use consuming-site green fallback (#008000): %#v", got)
	}
	if got := img.RGBAAt(9, 0); got.B <= got.G || got.A < 240 {
		t.Fatalf("stroke var() fallback = %#v, want blue-dominant opaque edge", got)
	}
}

// L607: SVG 2 paint-server fallback remains effective after CSS variable
// substitution, for both fill and stroke, when a local target is unresolved.
func TestSVG2PaintServerFallbackAfterCSSVariableSubstitution(t *testing.T) {
	cases := []struct {
		name string
		raw string
		valid bool
		wantRef string
		wantFallback color.Color
	}{
		{name: "color fallback", raw: "url(#missing) red", valid: true, wantRef: "missing", wantFallback: color.NRGBA{R: 255, A: 255}},
		{name: "none fallback", raw: "url(#missing) none", valid: true, wantRef: "missing"},
		{name: "omitted fallback", raw: "url(#missing)", valid: true, wantRef: "missing"},
		{name: "currentColor fallback", raw: "url(#missing) currentColor", valid: true, wantRef: "missing", wantFallback: color.NRGBA{G: 255, A: 255}},
		{name: "multiple fallback tokens", raw: "url(#missing) red blue", valid: false},
		{name: "malformed URL", raw: "url(#missing", valid: false},
		{name: "empty URL", raw: "url() red", valid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref, fallback, valid := parseSVGPaintReference(tc.raw, color.NRGBA{G: 255, A: 255})
			if valid != tc.valid || ref != tc.wantRef {
				t.Fatalf("parseSVGPaintReference(%q) = (%q, %v), want (%q, %v)", tc.raw, ref, valid, tc.wantRef, tc.valid)
			}
			if tc.wantFallback == nil {
				if fallback != nil { t.Fatalf("fallback = %#v, want nil", fallback) }
				return
			}
			got := color.NRGBAModel.Convert(fallback).(color.NRGBA)
			want := color.NRGBAModel.Convert(tc.wantFallback).(color.NRGBA)
			if got != want { t.Fatalf("fallback = %#v, want %#v", got, want) }
		})
	}

	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
		<rect x="0" y="0" width="8" height="8" fill="url(#missing) red"/>
		<rect x="8" y="0" width="8" height="8" style="--paint-fallback: url(#missing) green" fill="var(--paint-fallback)"/>
		<rect x="16" y="0" width="8" height="8" fill="none" stroke="url(#missing) blue" stroke-width="2"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 8})
	if err != nil { t.Fatalf("render SVG2 paint fallbacks: %v", err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("unresolved fill URL fallback = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(12, 4); got.G < 120 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("CSS-variable URL fallback = %#v, want opaque green (#008000)", got)
	}
	if got := img.RGBAAt(16, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("unresolved stroke URL fallback = %#v, want opaque blue", got)
	}
}

// L608: a later non-paint element with a duplicate ID shadows an earlier
// Gradient; wrong-type Pattern targets likewise use the declared fallback.
func TestPaintServerWrongTypeAndShadowedIDUseFallbackWithoutStalePaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
		<defs>
			<linearGradient id="valid-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="shadowed-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="url(#valid-gradient)"/>
		<rect id="shadowed-gradient" x="8" y="0" width="1" height="1" fill="none"/>
		<rect x="8" y="0" width="8" height="8" fill="url(#shadowed-gradient) red"/>
		<rect id="not-a-pattern" x="16" y="0" width="1" height="1" fill="none"/>
		<rect x="16" y="0" width="8" height="8" fill="url(#not-a-pattern) green"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 8})
	if err != nil { t.Fatalf("render shadowed and wrong-type paint servers: %v", err) }
	if got := img.RGBAAt(4, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("valid Gradient was lost after shadowed target: %#v", got)
	}
	if got := img.RGBAAt(12, 4); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("shadowed Gradient did not use red fallback: %#v", got)
	}
	if got := img.RGBAAt(20, 4); got.G < 120 || got.G > 136 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("wrong-type Pattern target did not use CSS green fallback (#008000): %#v", got)
	}
}

// L612: Pattern collection and href resolution must both use the final
// document ID target, including when a Pattern is shadowed by a non-Pattern.
func TestPatternPaintUsesFinalDuplicateIDTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
		<defs>
			<pattern id="shared-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="shared-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="derived-pattern" href="#shared-pattern" patternUnits="userSpaceOnUse" width="4" height="4"/>
			<pattern id="shadowed-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect id="shadowed-pattern" x="0" y="0" width="1" height="1" fill="none"/>
		<rect x="0" y="0" width="8" height="8" fill="url(#shadowed-pattern) red"/>
		<rect x="8" y="0" width="8" height="8" fill="url(#derived-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 8})
	if err != nil { t.Fatalf("render duplicate Pattern IDs: %v", err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("shadowed Pattern target did not use red fallback: %#v", got)
	}
	if got := img.RGBAAt(12, 4); got.G < 120 || got.G > 136 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("Pattern href did not inherit CSS green (#008000) from the final duplicate ID target: %#v", got)
	}
}

// L613: a Pattern defined inside one nested SVG remains document-addressable,
// while its user-space percentage tile is resolved independently at each use
// site (including sibling viewports and the restored root viewport).
func TestNestedSVGDefinedPatternReusesViewportSpecificTiles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="0 0 24 20">
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<pattern id="nested-defined" patternUnits="userSpaceOnUse"
					patternContentUnits="userSpaceOnUse" x="0" y="0" width="50%" height="100%">
					<rect width="2" height="100%" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="8" fill="url(#nested-defined)"/>
		</svg>
		<svg x="10" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#nested-defined)"/>
		</svg>
		<rect x="0" y="10" width="24" height="8" fill="url(#nested-defined)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 20})
	if err != nil { t.Fatalf("render nested-defined Pattern across viewports: %v", err) }
	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.G < 20 && got.A >= 240
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// First nested viewport: width=8, so the tile period is 4.
	for _, point := range [][2]int{{0, 3}, {4, 3}} {
		if !red(point[0], point[1]) { t.Errorf("first nested tile missing at %v: %#v", point, img.RGBAAt(point[0], point[1])) }
	}
	if !clear(2, 3) { t.Errorf("first nested tile period was not 4: %#v", img.RGBAAt(2, 3)) }

	// Sibling viewport: width=12, so the same definition's period is 6.
	for _, point := range [][2]int{{10, 3}, {16, 3}} {
		if !red(point[0], point[1]) { t.Errorf("sibling nested tile missing at %v: %#v", point, img.RGBAAt(point[0], point[1])) }
	}
	if !clear(13, 3) { t.Errorf("sibling viewport reused the first tile period: %#v", img.RGBAAt(13, 3)) }

	// Root viewport is restored after both nested scopes: period=12.
	for _, point := range [][2]int{{0, 13}, {12, 13}} {
		if !red(point[0], point[1]) { t.Errorf("root tile missing after nested use at %v: %#v", point, img.RGBAAt(point[0], point[1])) }
	}
	if !clear(3, 13) { t.Errorf("root viewport reused a nested tile period: %#v", img.RGBAAt(3, 13)) }
}

// L614: a Pattern declared in a nested SVG can inherit drawable content from
// an outer href template while its explicit percentage dimensions resolve at
// each nested/root use-site viewport.
func TestNestedDefinedPatternInheritsOuterHrefContentPerViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="0 0 24 20">
		<defs>
			<pattern id="outer-template" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="100%" fill="red"/>
			</pattern>
		</defs>
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<pattern id="nested-derived" href="#outer-template"
					patternUnits="userSpaceOnUse" width="50%" height="100%"/>
			</defs>
			<rect width="8" height="8" fill="url(#nested-derived)"/>
		</svg>
		<svg x="10" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#nested-derived)"/>
		</svg>
		<rect x="0" y="10" width="24" height="8" fill="url(#nested-derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 20})
	if err != nil { t.Fatalf("render nested href-derived Pattern: %v", err) }
	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.G < 20 && got.A >= 240
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }
	for _, point := range [][2]int{{0, 3}, {4, 3}, {10, 3}, {16, 3}, {0, 13}, {12, 13}} {
		if !red(point[0], point[1]) { t.Errorf("inherited Pattern content missing at %v: %#v", point, img.RGBAAt(point[0], point[1])) }
	}
	for _, point := range [][2]int{{2, 3}, {13, 3}, {3, 13}} {
		if !clear(point[0], point[1]) { t.Errorf("href-derived Pattern reused another viewport's tile at %v: %#v", point, img.RGBAAt(point[0], point[1])) }
	}
}

// L615: local drawable children replace href-inherited content, and the
// derived Pattern's own presentation style applies only to its local content.
func TestNestedDerivedPatternLocalChildrenAndStyleDoNotMutateTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="0 0 24 20">
		<defs>
			<pattern id="outer-template" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" width="4" height="4" style="fill:blue">
				<rect width="3" height="4"/>
			</pattern>
		</defs>
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<pattern id="nested-local" href="#outer-template"
					patternUnits="userSpaceOnUse" width="50%" height="100%"
					style="fill:red">
					<rect width="1" height="100%"/>
				</pattern>
			</defs>
			<rect width="8" height="8" fill="url(#nested-local)"/>
		</svg>
		<svg x="10" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#nested-local)"/>
		</svg>
		<rect x="0" y="10" width="24" height="8" fill="url(#nested-local)"/>
		<rect x="0" y="18" width="24" height="2" fill="url(#outer-template)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 20})
	if err != nil { t.Fatalf("render nested href-derived Pattern with local content: %v", err) }
	isColor := func(x, y int, want string) bool {
		got := img.RGBAAt(x, y)
		switch want {
		case "red": return got.R >= 240 && got.G < 20 && got.B < 20 && got.A >= 240
		case "blue": return got.B >= 240 && got.R < 20 && got.G < 20 && got.A >= 240
		default: return false
		}
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// The nested viewport (width 8) resolves a four-unit period. Only the
	// derived Pattern's one-unit local child is painted, in its own red style.
	if !isColor(0, 3, "red") || !clear(2, 3) {
		t.Errorf("nested local child/style did not replace inherited template content: origin=%#v gap=%#v", img.RGBAAt(0, 3), img.RGBAAt(2, 3))
	}
	// The sibling width 12 resolves a six-unit period, independently.
	if !isColor(10, 3, "red") || !clear(12, 3) {
		t.Errorf("sibling viewport reused inherited/local tile state: origin=%#v gap=%#v", img.RGBAAt(10, 3), img.RGBAAt(12, 3))
	}
	// Root width 24 resolves a twelve-unit period after nested scopes exit.
	if !isColor(0, 13, "red") || !clear(2, 13) {
		t.Errorf("root viewport did not restore derived Pattern style/content: origin=%#v gap=%#v", img.RGBAAt(0, 13), img.RGBAAt(2, 13))
	}
	// Referencing the original template must still produce its original blue,
	// three-unit child; derived style and children must not mutate that source.
	if !isColor(0, 19, "blue") || !isColor(2, 19, "blue") || !clear(3, 19) {
		t.Errorf("derived Pattern mutated its outer template: samples=%#v %#v %#v", img.RGBAAt(0, 19), img.RGBAAt(2, 19), img.RGBAAt(3, 19))
	}
}

// L616: dependency discovery must inspect the effective local children of a
// nested href-derived Pattern, including paint-server URLs after var() expansion.
func TestNestedDerivedPatternLocalCustomPropertyDiscoversPatternDependency(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>
			<pattern id="outer-template" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="inner-blue" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="1" height="2" fill="blue"/>
			</pattern>
		</defs>
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<pattern id="nested-derived" href="#outer-template"
					patternUnits="userSpaceOnUse" width="50%" height="100%"
					style="--nested-paint: url(#inner-blue)">
					<rect width="100%" height="100%" fill="var(--nested-paint)"/>
				</pattern>
			</defs>
			<rect width="8" height="8" fill="url(#nested-derived)"/>
		</svg>
		<svg x="10" y="0" width="8" height="8" viewBox="0 0 8 8">
			<rect width="8" height="8" fill="url(#nested-derived)"/>
		</svg>
		<rect x="0" y="10" width="20" height="6" fill="url(#outer-template)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("render nested Pattern dependency through custom property: %v", err) }
	blue := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.B >= 240 && got.R < 20 && got.G < 20 && got.A >= 240
	}
	green := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.G >= 100 && got.R < 20 && got.B < 20 && got.A >= 240
	}
	if !blue(0, 3) || !blue(10, 3) {
		t.Errorf("nested derived child did not resolve its var()-provided Pattern dependency: %#v %#v", img.RGBAAt(0, 3), img.RGBAAt(10, 3))
	}
	if !green(0, 13) || !green(3, 13) {
		t.Errorf("derived dependency/style mutated the outer template: %#v %#v", img.RGBAAt(0, 13), img.RGBAAt(3, 13))
	}
}

// L617: a nested href-derived Pattern's local child can resolve a Gradient
// dependency through an inherited CSS custom property after template replacement.
func TestNestedDerivedPatternLocalCustomPropertyDiscoversGradientDependency(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>
			<pattern id="outer-template" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<linearGradient id="inner-gradient" x1="0" y1="0" x2="4" y2="0">
				<stop offset="0" stop-color="blue"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
		</defs>
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<pattern id="nested-gradient" href="#outer-template"
					patternUnits="userSpaceOnUse" width="4" height="4"
					style="--paint: url(#inner-gradient)">
					<rect width="4" height="4" fill="var(--paint)"/>
				</pattern>
			</defs>
			<rect width="8" height="8" fill="url(#nested-gradient)"/>
		</svg>
		<rect x="0" y="10" width="8" height="6" fill="url(#outer-template)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("render nested Pattern Gradient dependency through custom property: %v", err) }
	for _, point := range [][2]int{{1, 2}, {5, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("nested derived Pattern Gradient dependency missing at %v: %#v", point, got)
		}
	}
	got := img.RGBAAt(1, 12)
	if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Errorf("Gradient dependency changed outer template paint: %#v", got)
	}
}

// L618: a nested derived Pattern must not retain a Gradient whose ID is
// shadowed by a later non-Gradient element; the SVG paint fallback wins.
func TestNestedDerivedPatternGradientDependencyUsesFinalIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="shadowed-gradient">
				<stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="valid-gradient">
				<stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/>
			</linearGradient>
			<pattern id="base-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="black"/>
			</pattern>
			<rect id="shadowed-gradient" width="1" height="1"/>
		</defs>
		<svg width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="nested-final-id" href="#base-pattern"
					patternUnits="userSpaceOnUse" width="4" height="4">
					<rect x="0" y="0" width="2" height="4" fill="url(#shadowed-gradient) red"/>
					<rect x="2" y="0" width="2" height="4" fill="url(#valid-gradient)"/>
				</pattern>
			</defs>
			<rect width="12" height="8" fill="url(#nested-final-id)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("render nested Pattern with shadowed Gradient dependency: %v", err) }
	for _, point := range [][2]int{{0, 2}, {4, 2}, {8, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("shadowed Gradient should use red fallback at %v, got %#v", point, got)
		}
	}
	for _, point := range [][2]int{{2, 2}, {6, 2}, {10, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("independent final Gradient target lost green paint at %v: %#v", point, got)
		}
	}
}

// L619: nested href-derived Pattern dependencies use the final document ID
// target, never an earlier Pattern shadowed by a non-Pattern element.
func TestNestedDerivedPatternPatternDependencyUsesFinalIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="shadowed-pattern" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<pattern id="valid-pattern" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="green"/>
			</pattern>
			<pattern id="base-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="black"/>
			</pattern>
			<rect id="shadowed-pattern" width="1" height="1"/>
		</defs>
		<svg width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="nested-final-pattern" href="#base-pattern"
					patternUnits="userSpaceOnUse" width="4" height="4">
					<rect x="0" y="0" width="2" height="4" fill="url(#shadowed-pattern) red"/>
					<rect x="2" y="0" width="2" height="4" fill="url(#valid-pattern)"/>
				</pattern>
			</defs>
			<rect width="12" height="8" fill="url(#nested-final-pattern)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("render nested Pattern with shadowed Pattern dependency: %v", err) }
	for _, point := range [][2]int{{0, 2}, {4, 2}, {8, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("shadowed Pattern should use red fallback at %v, got %#v", point, got)
		}
	}
	for _, point := range [][2]int{{2, 2}, {6, 2}, {10, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("independent final Pattern target lost green paint at %v: %#v", point, got)
		}
	}
}

 
// L620: Pattern dependencies declared after their consumers must be built
// transitively, regardless of document order.
func TestPatternForwardDependenciesResolveTransitively(t *testing.T) {
	patternDefinitions := []string{
		`<pattern id="consumer" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#middle)"/></pattern>`,
		`<pattern id="middle" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#leaf)"/></pattern>`,
		`<pattern id="leaf" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>`,
	}
	for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}} {
		t.Run(fmt.Sprintf("definition order %v", order), func(t *testing.T) {
			var defs strings.Builder
			for _, index := range order { defs.WriteString(patternDefinitions[index]) }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>` + defs.String() + `</defs><rect width="8" height="4" fill="url(#consumer)"/></svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("render forward Pattern dependency chain: %v", err) }
			for _, point := range [][2]int{{1, 1}, {6, 1}} {
				got := img.RGBAAt(point[0], point[1])
				if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
					t.Errorf("forward dependency chain did not resolve to blue at %v: %#v", point, got)
				}
			}
		})
	}
}

// L620: a cyclic Pattern dependency must not publish a partially built tile;
// unrelated acyclic paint servers remain available.
func TestPatternDependencyCycleFailsClosedWithoutPoisoningSiblings(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="cycle-a" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#cycle-b) red"/></pattern>
			<pattern id="cycle-b" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#cycle-a) blue"/></pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#cycle-a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render document containing cyclic Pattern references: %v", err) }
	if got := img.RGBAAt(2, 2); got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("cyclic Pattern must fail closed to the consuming red fallback, got %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("cyclic Pattern dependency poisoned independent green Pattern: %#v", got)
	}
}


// L621: paint-server dependencies inside a locally referenced use subtree
// must be discovered before the containing Pattern is rasterized.
func TestPatternUseSubtreeDiscoversGradientDependency(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="use-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g id="paint-group"><rect width="4" height="4" fill="url(#use-gradient)"/></g>
			<pattern id="use-pattern" patternUnits="userSpaceOnUse" width="4" height="4"><use href="#paint-group"/></pattern>
		</defs>
		<rect width="12" height="8" fill="url(#use-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("render Pattern with Gradient dependency in use subtree: %v", err) }
	for _, point := range [][2]int{{1, 1}, {5, 1}, {9, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("Gradient referenced through use subtree was not available at %v: %#v", point, got)
		}
	}
}

// L621: a Pattern -> use -> Pattern cycle must be detected before either
// partially constructed tile can be published; an independent sibling works.
func TestPatternUseSubtreeCycleFailsClosedWithoutPoisoningSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<g id="cycle-group"><rect width="4" height="4" fill="url(#cycle-pattern) red"/></g>
			<pattern id="cycle-pattern" patternUnits="userSpaceOnUse" width="4" height="4"><use href="#cycle-group"/></pattern>
			<pattern id="independent-use-pattern" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		</defs>
		<rect width="4" height="4" fill="url(#cycle-pattern)"/>
		<rect x="4" width="4" height="4" fill="url(#independent-use-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render mixed Pattern/use dependency cycle: %v", err) }
	if got := img.RGBAAt(2, 2); got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("Pattern -> use -> Pattern cycle should use red fallback, got %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("mixed reference cycle poisoned independent Pattern: %#v", got)
	}
}

// L621: dependency discovery must use the final ID map for use targets;
// a stale earlier target must not make a shadowed paint server reachable.
func TestPatternUseDependencyUsesFinalIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="shared-target"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g id="shared-target"><rect width="4" height="4" fill="green"/></g>
			<pattern id="use-final-target" patternUnits="userSpaceOnUse" width="4" height="4"><use href="#shared-target"/></pattern>
		</defs>
		<rect width="8" height="4" fill="url(#use-final-target)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render Pattern using final duplicate-ID target: %v", err) }
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("use should resolve final green ID target at %v, got %#v", point, got)
		}
	}
}


// L622: custom properties inherited from the use host participate in the
// referenced subtree's effective paint values during Pattern prebuilding.
func TestPatternUseSubtreeInheritsHostCustomProperties(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="host-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g id="host-styled-target"><rect width="4" height="4" fill="var(--pattern-paint)"/></g>
			<pattern id="host-styled-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#host-styled-target" style="--pattern-paint:var(--missing-paint, url(#host-gradient))"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#host-styled-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render Pattern with use-host custom property: %v", err) }
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("use-host custom property Gradient was not prebuilt at %v: %#v", point, got)
		}
	}
}

// L622: explicitly present empty SVG 2 href suppresses the legacy XLink
// reference, while an XLink-only use still follows its local target.
func TestPatternUseHrefEmptyAndXLinkFallbackPrecedence(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="4">
		<defs>
			<g id="xlink-target"><rect width="4" height="4" fill="blue"/></g>
			<pattern id="xlink-pattern" patternUnits="userSpaceOnUse" width="4" height="4"><use xlink:href="#xlink-target"/></pattern>
			<pattern id="empty-href-pattern" patternUnits="userSpaceOnUse" width="4" height="4"><use href="" xlink:href="#xlink-target"/><rect width="4" height="4" fill="red"/></pattern>
		</defs>
		<rect width="4" height="4" fill="url(#xlink-pattern)"/>
		<rect x="4" width="4" height="4" fill="url(#empty-href-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render Pattern with XLink precedence cases: %v", err) }
	if got := img.RGBAAt(1, 1); got.B < 240 || got.R > 20 || got.G > 20 {
		t.Fatalf("XLink-only use did not resolve blue target: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.R < 240 || got.G > 20 || got.B > 20 {
		t.Fatalf("empty href must suppress XLink target and render local red child: %#v", got)
	}
}


// L623: nested use instances must resolve custom properties from the nearest
// use host first, without losing variables inherited from outer use hosts.
func TestPatternNestedUseCustomPropertyScopesPreferNearestHost(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="outer-gradient"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="inner-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g id="inner-target"><rect width="4" height="4" fill="var(--paint, green)"/></g>
			<g id="outer-target"><use href="#inner-target" style="--paint:url(#inner-gradient)"/></g>
			<pattern id="nested-use-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#outer-target" style="--paint:url(#outer-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#nested-use-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render nested use custom-property scopes: %v", err) }
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("nearest inner use custom property should select blue Gradient at %v: %#v", point, got)
		}
	}
}

// L623: a nested use can inherit a variable from an outer host, and a cyclic
// custom-property value can still take the var() fallback without poisoning
// an unrelated Pattern that uses a valid Gradient directly.
func TestPatternNestedUseOuterVariableAndCyclicFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="outer-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="sibling-gradient"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<g id="inner-target"><rect width="4" height="4" fill="var(--cycle, var(--outer-paint, red))"/></g>
			<g id="outer-target"><use href="#inner-target" style="--cycle:var(--cycle)"/></g>
			<pattern id="outer-var-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#outer-target" style="--outer-paint:url(#outer-gradient)"/>
			</pattern>
			<pattern id="sibling-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="url(#sibling-gradient)"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#outer-var-pattern)"/>
		<rect x="4" width="4" height="4" fill="url(#sibling-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render nested use outer custom property: %v", err) }
	if got := img.RGBAAt(1, 1); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("outer use variable was not inherited through inner use: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("cyclic custom property handling poisoned sibling Pattern: %#v", got)
	}
}


// L623: a use host's inherited stroke paint is part of the referenced
// instance's computed style and must be discovered before Pattern rasterization.
func TestPatternUseHostInheritedStrokePaintDependency(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="stroke-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<rect id="stroke-target" x="1" y="1" width="2" height="2"/>
			<pattern id="stroke-use-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#stroke-target" fill="none" stroke="url(#stroke-gradient)" stroke-width="2"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#stroke-use-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render Pattern with use-host stroke paint: %v", err) }
	for _, point := range [][2]int{{1, 2}, {5, 2}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("use-host inherited stroke Gradient missing at %v: %#v", point, got)
		}
	}
}


// L624: an instance inherits from its use host, not from unrelated original
// DOM ancestors of the referenced target. A declaration on the target root
// itself remains part of the instance and takes precedence over the host.
func TestPatternUseCustomPropertiesRespectShadowTreeBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="host-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="outer-gradient"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="target-gradient"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<g style="--paint:url(#outer-gradient)">
				<g id="target-without-own-property"><rect width="4" height="4" fill="var(--paint, red)"/></g>
			</g>
			<g id="target-with-own-property" style="--paint:url(#target-gradient)"><rect width="4" height="4" fill="var(--paint, red)"/></g>
			<pattern id="host-instance-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#target-without-own-property" style="--paint:url(#host-gradient)"/>
			</pattern>
			<pattern id="target-instance-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#target-with-own-property" style="--paint:url(#host-gradient)"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#host-instance-pattern)"/>
		<rect x="4" width="4" height="4" fill="url(#target-instance-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render Pattern with use shadow-tree custom properties: %v", err) }
	if got := img.RGBAAt(1, 1); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("original DOM ancestor leaked into use instance instead of host inheritance: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("referenced target root custom property did not override use host: %#v", got)
	}
}


// L624: dependency discovery and instance rendering must agree at the shared
// local-reference depth limit: the exact boundary is accepted and one extra
// use edge is rejected deterministically.
func TestPatternNestedUseReferenceDepthBoundary(t *testing.T) {
	buildDocument := func(chainLength int) []byte {
		var src strings.Builder
		src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><defs>`)
		// Keep the XML tree shallow: the test measures local-reference depth,
		// not the parser's independent element-nesting limit. Each <use>
		// points to the next sibling definition.
		for i := 0; i < chainLength; i++ {
			fmt.Fprintf(&src, `<g id="chain-%d">`, i)
			if i+1 < chainLength {
				fmt.Fprintf(&src, `<use href="#chain-%d"/>`, i+1)
			} else {
				src.WriteString(`<rect width="2" height="2" fill="blue"/>`)
			}
			src.WriteString(`</g>`)
		}
		src.WriteString(`<pattern id="depth-pattern" patternUnits="userSpaceOnUse" width="2" height="2"><use href="#chain-0"/></pattern></defs><rect width="2" height="2" fill="url(#depth-pattern)"/></svg>`)
		return []byte(src.String())
	}

	img, err := Render(buildDocument(maxSVGReferenceDepth), Options{Width: 2, Height: 2})
	if err != nil { t.Fatalf("exact use reference-depth boundary should render: %v", err) }
	if got := img.RGBAAt(0, 0); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("exact reference-depth boundary rendered unexpected pixel: %#v", got)
	}

	_, err = Render(buildDocument(maxSVGReferenceDepth+1), Options{Width: 2, Height: 2})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("one reference beyond the depth limit should fail with ErrDocumentTooComplex, got %v", err)
	}
}


// L625: custom properties on ancestors of a use host participate in that
// instance, while nested use scopes remain bounded by the containing target.
func TestPatternUseHostAncestorCustomPropertyInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="outer-blue"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="inner-green"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<g id="leaf"><rect width="4" height="4" fill="var(--paint, red)"/></g>
			<g id="nested-host-tree" style="--paint:url(#outer-blue)">
				<g><use href="#leaf" style="--paint:url(#inner-green)"/></g>
			</g>
			<pattern id="outer-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#nested-host-tree"/>
			</pattern>
			<pattern id="ancestor-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<g style="--paint:url(#outer-blue)"><use href="#leaf"/></g>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#ancestor-pattern)"/>
		<rect x="4" width="4" height="4" fill="url(#outer-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render use host ancestor custom properties: %v", err) }
	if got := img.RGBAAt(1, 1); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("custom property on use host ancestor was not inherited: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("nearest nested use-host custom property did not win: %#v", got)
	}
}

// Custom-property declarations obey the cascade inside each instance scope:
// an !important stylesheet declaration beats a normal inline declaration,
// while an !important inline declaration beats a normal stylesheet rule.
func TestPatternUseCustomPropertyCascadeWithinScopes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<style>
			#source { --paint: url(#outer-blue) !important; }
			#host { --paint: url(#outer-blue); }
			#inline-important { --paint: url(#outer-blue); }
		</style>
		<defs>
			<linearGradient id="outer-blue"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="inline-green"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<g id="source" style="--paint:url(#inline-green)"><rect width="4" height="4" fill="var(--paint, red)"/></g>
			<g id="host" style="--paint:url(#inline-green)"><use href="#plain"/></g>
			<g id="plain"><rect width="4" height="4" fill="var(--paint, red)"/></g>
			<pattern id="source-cascade" patternUnits="userSpaceOnUse" width="4" height="4"><use href="#source"/></pattern>
			<pattern id="host-cascade" patternUnits="userSpaceOnUse" width="4" height="4"><use href="#plain" style="--paint:url(#inline-green) !important"/></pattern>
		</defs>
		<rect width="4" height="4" fill="url(#source-cascade)"/>
		<rect x="4" width="4" height="4" fill="url(#host-cascade)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render custom-property cascade in use instances: %v", err) }
	if got := img.RGBAAt(1, 1); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("stylesheet !important did not beat normal inline declaration: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("inline !important did not resolve in use-host scope: %#v", got)
	}
}


// Symbol instances clone the viewport root but retain the symbol's own
// declarations as instance-local values; unrelated defs ancestors stay out.
func TestPatternUseSymbolCustomPropertyInstanceBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="ancestor-red"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="symbol-green"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<linearGradient id="host-blue"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g style="--paint:url(#ancestor-red)">
				<symbol id="symbol-target" viewBox="0 0 4 4" style="--paint:url(#symbol-green)">
					<rect width="4" height="4" fill="var(--paint, red)"/>
				</symbol>
			</g>
			<pattern id="symbol-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#symbol-target" width="4" height="4" style="--paint:url(#host-blue)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#symbol-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render symbol use custom-property instance: %v", err) }
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
			t.Errorf("symbol root custom property should win over host and original ancestor at %v: %#v", point, got)
		}
	}
}


// A nested use inside an instantiated symbol inherits through the symbol
// root first, then may fall back to the outer use host without crossing the
// symbol's original DOM ancestors.
func TestPatternNestedUseInsideSymbolInstanceScopes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="outer-red"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="symbol-green"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
			<linearGradient id="host-blue"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<g style="--paint:url(#outer-red)">
				<g id="leaf"><rect width="4" height="4" fill="var(--paint, red)"/></g>
				<symbol id="symbol-with-paint" viewBox="0 0 4 4" style="--paint:url(#symbol-green)">
					<use href="#leaf"/>
				</symbol>
				<symbol id="symbol-without-paint" viewBox="0 0 4 4">
					<use href="#leaf"/>
				</symbol>
			</g>
			<pattern id="symbol-local-scope" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#symbol-with-paint" width="4" height="4" style="--paint:url(#host-blue)"/>
			</pattern>
			<pattern id="symbol-host-fallback" patternUnits="userSpaceOnUse" width="4" height="4">
				<use href="#symbol-without-paint" width="4" height="4" style="--paint:url(#host-blue)"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#symbol-local-scope)"/>
		<rect x="4" width="4" height="4" fill="url(#symbol-host-fallback)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("render nested use inside symbol instance: %v", err) }
	if got := img.RGBAAt(1, 1); got.G < 100 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("symbol-root custom property did not win in nested use: %#v", got)
	}
	if got := img.RGBAAt(5, 1); got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
		t.Fatalf("outer use-host custom property was not available through nested symbol use: %#v", got)
	}
}


func TestPatternDependencyDepthBoundary(t *testing.T) {
	if !canEnterPatternDependencyDepth(maxSVGReferenceDepth-1) {
		t.Fatal("the final permitted dependency frame should be admitted")
	}
	if canEnterPatternDependencyDepth(maxSVGReferenceDepth) {
		t.Fatal("a dependency frame beyond the configured limit should be rejected")
	}
	if canEnterPatternDependencyDepth(-1) {
		t.Fatal("negative dependency depth must be rejected")
	}
}


// buildNestedPatternDependencyDepthFixture creates a Pattern-only reference
// chain. patternEdges counts edges below the root Pattern, not definitions.
func buildNestedPatternDependencyDepthFixture(patternEdges int) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode, patternEdges+1)
	for i := 0; i <= patternEdges; i++ {
		id := fmt.Sprintf("nested-pattern-depth-%d", i)
		var children []*svgNode
		if i == patternEdges {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "red",
			}}}
		} else {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1",
				"fill": fmt.Sprintf("url(#nested-pattern-depth-%d)", i+1),
			}}}
		}
		pattern := &svgNode{name: "pattern", attrs: map[string]string{
			"id": id, "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
		}, children: children}
		root.children = append(root.children, pattern)
		ids[id] = pattern
	}
	return root, ids
}

// Pattern-to-Pattern edges and Pattern-to-use edges share one inclusive
// maximum depth. The final permitted nested Pattern must be admitted.
func TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow(t *testing.T) {
	for _, tc := range []struct {
		name string
		patternEdges int
		wantRoot bool
	}{
		{name: "exact limit", patternEdges: maxSVGReferenceDepth, wantRoot: true},
		{name: "one over limit", patternEdges: maxSVGReferenceDepth + 1, wantRoot: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, ids := buildNestedPatternDependencyDepthFixture(tc.patternEdges)
			patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
			defer release()
			if got := patterns["nested-pattern-depth-0"] != nil; got != tc.wantRoot {
				available := make([]string, 0, len(patterns))
				for id := range patterns {
					available = append(available, id)
				}
				t.Fatalf("root Pattern available = %v, want %v; independently built Pattern IDs = %v", got, tc.wantRoot, available)
			}
			if !tc.wantRoot && patterns["nested-pattern-depth-1"] == nil {
				available := make([]string, 0, len(patterns))
				for id := range patterns {
					available = append(available, id)
				}
				t.Fatalf("the valid suffix of an over-limit Pattern chain should remain independently buildable; built Pattern IDs = %v", available)
			}
		})
	}
}


func buildPatternUseDepthFixture(useFrames int) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode)
	for i := 0; i < useFrames; i++ {
		id := fmt.Sprintf("use-depth-%d", i)
		var children []*svgNode
		if i == useFrames-1 {
			children = []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "red"}}}
		} else {
			children = []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#use-depth-%d", i+1)}}}
		}
		group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
		root.children = append(root.children, group)
		ids[id] = group
	}
	deep := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "deep", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#use-depth-0"}}}}
	sibling := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "sibling", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"}}}}
	root.children = append(root.children, deep, sibling)
	ids["deep"], ids["sibling"] = deep, sibling
	return root, ids
}

func TestPatternUseDependencyDepthExactBoundaryAndOverflow(t *testing.T) {
	for _, tc := range []struct {
		name       string
		useFrames  int
		wantDeep   bool
	}{
		{name: "exact limit", useFrames: maxSVGReferenceDepth, wantDeep: true},
		{name: "one over limit", useFrames: maxSVGReferenceDepth + 1, wantDeep: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, ids := buildPatternUseDepthFixture(tc.useFrames)
			patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
			defer release()
			if got := patterns["deep"] != nil; got != tc.wantDeep {
				t.Fatalf("deep Pattern available = %v, want %v", got, tc.wantDeep)
			}
			if patterns["sibling"] == nil {
				t.Fatal("depth-limited dependency traversal poisoned the independent sibling Pattern")
			}
		})
	}
}


func buildMixedPatternUseDepthFixture(useFrames int, innerFirst bool) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode)
	for i := 0; i < useFrames; i++ {
		id := fmt.Sprintf("mixed-use-depth-%d", i)
		var children []*svgNode
		if i == useFrames-1 {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#mixed-inner)",
			}}}
		} else {
			children = []*svgNode{{name: "use", attrs: map[string]string{
				"href": fmt.Sprintf("#mixed-use-depth-%d", i+1),
			}}}
		}
		group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
		root.children = append(root.children, group)
		ids[id] = group
	}
	outer := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "mixed-outer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#mixed-use-depth-0"}}}}
	inner := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "mixed-inner", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "red",
	}}}}
	sibling := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "mixed-sibling", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}}
	if innerFirst {
		root.children = append(root.children, inner, outer, sibling)
	} else {
		root.children = append(root.children, outer, inner, sibling)
	}
	ids["mixed-outer"], ids["mixed-inner"], ids["mixed-sibling"] = outer, inner, sibling
	return root, ids
}

func TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder(t *testing.T) {
	for _, order := range []struct {
		name       string
		innerFirst bool
	}{
		{name: "outer definition first", innerFirst: false},
		{name: "inner definition first", innerFirst: true},
	} {
		t.Run(order.name, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				useFrames int
				wantOuter bool
			}{
				{name: "exact limit", useFrames: maxSVGReferenceDepth - 1, wantOuter: true},
				{name: "one over limit", useFrames: maxSVGReferenceDepth, wantOuter: false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					root, ids := buildMixedPatternUseDepthFixture(tc.useFrames, order.innerFirst)
					patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
					defer release()
					if got := patterns["mixed-outer"] != nil; got != tc.wantOuter {
						// Re-run only the failing fixture with the dependency-depth
						// trace enabled. Keeping the first pass quiet avoids flooding
						// normal test runs while making boundary regressions actionable.
						t.Setenv("GO_SVG_PATTERN_DEPTH_DEBUG", "1")
						diagnosticPatterns, diagnosticRelease := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
						if diagnosticRelease != nil {
							defer diagnosticRelease()
						}
						t.Fatalf("outer Pattern available = %v, want %v (diagnostic rerun=%v, useFrames=%d, dependencyEdges=%d, limit=%d)", got, tc.wantOuter, diagnosticPatterns["mixed-outer"] != nil, tc.useFrames, tc.useFrames+1, maxSVGReferenceDepth)
					}
					if patterns["mixed-inner"] == nil {
						t.Fatal("nested paint-server Pattern should remain independently buildable")
					}
					if patterns["mixed-sibling"] == nil {
						t.Fatal("depth-limited mixed dependency poisoned the unrelated sibling Pattern")
					}
				})
			}
		})
	}
}


func buildTransitivePatternUseDepthFixture(useFrames int, leafFirst bool) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode)
	for i := 0; i < useFrames; i++ {
		id := fmt.Sprintf("transitive-use-depth-%d", i)
		var children []*svgNode
		if i == useFrames-1 {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#transitive-inner)",
			}}}
		} else {
			children = []*svgNode{{name: "use", attrs: map[string]string{
				"href": fmt.Sprintf("#transitive-use-depth-%d", i+1),
			}}}
		}
		group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
		root.children = append(root.children, group)
		ids[id] = group
	}
	outer := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "transitive-outer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#transitive-use-depth-0"}}}}
	inner := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "transitive-inner", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#transitive-leaf)",
	}}}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "transitive-leaf", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "red",
	}}}}
	sibling := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "transitive-sibling", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}}
	if leafFirst {
		root.children = append(root.children, leaf, inner, outer, sibling)
	} else {
		root.children = append(root.children, outer, inner, leaf, sibling)
	}
	ids["transitive-outer"], ids["transitive-inner"] = outer, inner
	ids["transitive-leaf"], ids["transitive-sibling"] = leaf, sibling
	return root, ids
}

func TestPatternCachedTransitiveDepthAcrossUseChain(t *testing.T) {
	for _, order := range []struct {
		name      string
		leafFirst bool
	}{
		{name: "outer built before dependencies", leafFirst: false},
		{name: "dependencies cached before outer", leafFirst: true},
	} {
		t.Run(order.name, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				useFrames int
				wantOuter bool
			}{
				{name: "exact transitive limit", useFrames: maxSVGReferenceDepth - 2, wantOuter: true},
				{name: "transitive depth overflow", useFrames: maxSVGReferenceDepth - 1, wantOuter: false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					root, ids := buildTransitivePatternUseDepthFixture(tc.useFrames, order.leafFirst)
					patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
					defer release()
					if got := patterns["transitive-outer"] != nil; got != tc.wantOuter {
						// Re-run only the failing fixture with the dependency-depth
						// trace enabled. Keeping the first pass quiet avoids flooding
						// normal test runs while making boundary regressions actionable.
						t.Setenv("GO_SVG_PATTERN_DEPTH_DEBUG", "1")
						diagnosticPatterns, diagnosticRelease := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
						if diagnosticRelease != nil {
							defer diagnosticRelease()
						}
						t.Fatalf("outer Pattern available = %v, want %v (diagnostic rerun=%v, useFrames=%d, dependencyEdges=%d, limit=%d)", got, tc.wantOuter, diagnosticPatterns["transitive-outer"] != nil, tc.useFrames, tc.useFrames+2, maxSVGReferenceDepth)
					}
					for _, id := range []string{"transitive-inner", "transitive-leaf", "transitive-sibling"} {
						if patterns[id] == nil {
							t.Errorf("independent dependency Pattern %q was not built", id)
						}
					}
				})
			}
		})
	}
}


func buildCachedPatternUseSubtreeFixture(useFrames int, innerFirst bool) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode)
	for i := 0; i < useFrames; i++ {
		id := fmt.Sprintf("cached-use-subtree-%d", i)
		var children []*svgNode
		if i == useFrames-1 {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#cached-use-leaf)",
			}}}
		} else {
			children = []*svgNode{{name: "use", attrs: map[string]string{
				"href": fmt.Sprintf("#cached-use-subtree-%d", i+1),
			}}}
		}
		group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
		root.children = append(root.children, group)
		ids[id] = group
	}
	outer := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cached-use-outer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#cached-use-inner)",
	}}}}
	inner := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cached-use-inner", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#cached-use-subtree-0"}}}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cached-use-leaf", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "red",
	}}}}
	sibling := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cached-use-sibling", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}}
	if innerFirst {
		root.children = append(root.children, leaf, inner, outer, sibling)
	} else {
		root.children = append(root.children, outer, inner, leaf, sibling)
	}
	ids["cached-use-outer"], ids["cached-use-inner"] = outer, inner
	ids["cached-use-leaf"], ids["cached-use-sibling"] = leaf, sibling
	return root, ids
}

func TestPatternCachedSubtreeContainingUseDepthBoundary(t *testing.T) {
	for _, order := range []struct {
		name       string
		innerFirst bool
	}{
		{name: "inner cached before outer", innerFirst: true},
		{name: "inner built during outer", innerFirst: false},
	} {
		t.Run(order.name, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				useFrames int
				wantOuter bool
			}{
				{name: "exact limit", useFrames: maxSVGReferenceDepth - 2, wantOuter: true},
				{name: "one over", useFrames: maxSVGReferenceDepth - 1, wantOuter: false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					root, ids := buildCachedPatternUseSubtreeFixture(tc.useFrames, order.innerFirst)
					patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
					defer release()
					if got := patterns["cached-use-outer"] != nil; got != tc.wantOuter {
						t.Fatalf("outer Pattern available = %v, want %v", got, tc.wantOuter)
					}
					for _, id := range []string{"cached-use-inner", "cached-use-leaf", "cached-use-sibling"} {
						if patterns[id] == nil {
							t.Errorf("independent Pattern %q was not built", id)
						}
					}
				})
			}
		})
	}
}

func TestPatternCycleRemainsDistinctFromDepthOverflow(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cycle-first", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#cycle-second)",
	}}}}
	second := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cycle-second", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#cycle-first)",
	}}}}
	deep := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cycle-adjacent-deep", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#cycle-first)",
	}}}}
	sibling := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "cycle-adjacent-sibling", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}}
	root.children = []*svgNode{first, second, deep, sibling}
	ids := map[string]*svgNode{
		"cycle-first": first, "cycle-second": second,
		"cycle-adjacent-deep": deep, "cycle-adjacent-sibling": sibling,
	}
	patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
	defer release()
	if patterns["cycle-first"] != nil || patterns["cycle-second"] != nil || patterns["cycle-adjacent-deep"] != nil {
		t.Fatal("cyclic paint-server dependencies must fail closed independently of depth accounting")
	}
	if patterns["cycle-adjacent-sibling"] == nil {
		t.Fatal("cyclic dependency chain poisoned the unrelated sibling Pattern")
	}
}


func buildPatternDepthRetryFixture(useFrames int) (*svgNode, map[string]*svgNode) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	ids := make(map[string]*svgNode)
	for i := 0; i < useFrames; i++ {
		id := fmt.Sprintf("retry-use-%d", i)
		var children []*svgNode
		if i == useFrames-1 {
			children = []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#retry-shared)",
			}}}
		} else {
			children = []*svgNode{{name: "use", attrs: map[string]string{
				"href": fmt.Sprintf("#retry-use-%d", i+1),
			}}}
		}
		group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
		root.children = append(root.children, group)
		ids[id] = group
	}
	deep := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "retry-deep-consumer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#retry-use-0"}}}}
	shared := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "retry-shared", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "red",
	}}}}
	shallow := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "retry-shallow-consumer", "patternUnits": "userSpaceOnUse", "width": "1", "height": "1",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "url(#retry-shared)",
	}}}}
	root.children = append(root.children, deep, shared, shallow)
	ids["retry-deep-consumer"], ids["retry-shared"] = deep, shared
	ids["retry-shallow-consumer"] = shallow
	return root, ids
}

func TestPatternDepthLimitedDependencyCanBeRetriedShallow(t *testing.T) {
	root, ids := buildPatternDepthRetryFixture(maxSVGReferenceDepth)
	patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
	defer release()
	if patterns["retry-deep-consumer"] != nil {
		t.Fatal("deep consumer should be rejected when its dependency exceeds the depth limit")
	}
	if patterns["retry-shared"] == nil {
		t.Fatal("shared Pattern should be rebuilt successfully at its own shallow top-level depth")
	}
	if patterns["retry-shallow-consumer"] == nil {
		t.Fatal("shallow consumer should remain usable after the earlier deep attempt failed")
	}
}


// A paint server inherited from the Pattern host must be prebuilt even
// when the referencing Pattern appears later in document order.
func TestPatternPrebuildDiscoversHostInheritedPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4" style="fill:url(#inner)">
				<rect width="4" height="4"/>
			</pattern>
			<pattern id="inner" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render Pattern with host-inherited paint server: %v", err)
	}
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point[0], point[1])
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Errorf("host-inherited nested Pattern at %v = %#v, want opaque blue", point, got)
		}
	}
}

// Pattern paint servers inherited from an ancestor of the Pattern host are
// dependencies too. Cover both fill and stroke so prebuilding does not depend
// on a child repeating the host's computed paint declaration.
func TestPatternPrebuildDiscoversAncestorInheritedPaintServers(t *testing.T) {
	for _, tc := range []struct {
		name, inheritedStyle, content string
		point [2]int
	}{
		{
			name: "fill inherited from ancestor group",
			inheritedStyle: "fill:url(#inner)",
			content: `<rect width="4" height="4"/>`,
			point: [2]int{1, 1},
		},
		{
			name: "stroke inherited from ancestor group",
			inheritedStyle: "fill:none;stroke:url(#inner);stroke-width:2",
			content: `<path d="M0 2H4" fill="none"/>`,
			point: [2]int{1, 2},
		},
		{
			name: "fill inherited through ancestor custom property",
			inheritedStyle: "--pattern-paint:url(#inner);fill:var(--pattern-paint)",
			content: `<rect width="4" height="4"/>`,
			point: [2]int{1, 1},
		},
		{
			name: "fill inherited through nested custom-property fallback",
			inheritedStyle: "--pattern-paint:var(--missing-paint, url(#inner));fill:var(--pattern-paint)",
			content: `<rect width="4" height="4"/>`,
			point: [2]int{1, 1},
		},
		{
			name: "stroke inherited through ancestor custom property",
			inheritedStyle: "fill:none;--pattern-stroke:url(#inner);stroke:var(--pattern-stroke);stroke-width:2",
			content: `<path d="M0 2H4" fill="none"/>`,
			point: [2]int{1, 2},
		},
		{
			name: "child fill resolves ancestor custom property",
			inheritedStyle: "--pattern-paint:url(#inner)",
			content: `<rect width="4" height="4" fill="var(--pattern-paint)"/>`,
			point: [2]int{1, 1},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<g style="` + tc.inheritedStyle + `">
						<pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4">` + tc.content + `</pattern>
					</g>
					<pattern id="inner" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="blue"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#outer)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("render Pattern with ancestor-inherited paint server: %v", err)
			}
			for _, x := range []int{tc.point[0], tc.point[0] + 4} {
				got := img.RGBAAt(x, tc.point[1])
				if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
					t.Errorf("ancestor-inherited nested Pattern at (%d,%d) = %#v, want opaque blue", x, tc.point[1], got)
				}
			}
		})
	}
}

// L733: Pattern tile content inherits presentation properties from defs ancestors.
func TestPatternContentInheritsFillFromDefs(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs style="fill: blue">
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4"/>
			</pattern>
		</defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(Pattern inherited fill): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("Pattern content inherited pixel = %#v, want opaque blue", got)
	}
}


// L734: CSS-wide transform reset keywords override patternTransform as the
// presentation-hint spelling of the same property.
func TestPatternTransformCSSWideResetKeywords(t *testing.T) {
	base := renderPatternFixture(t, "")
	for _, keyword := range []string{"initial", "INITIAL", "unset", "UNSET"} {
		t.Run(keyword, func(t *testing.T) {
			got := renderPatternFixture(t, `patternTransform="translate(2 0)" style="transform: `+keyword+`"`)
			if !bytes.Equal(got.Pix, base.Pix) {
				t.Fatalf("transform:%s did not reset patternTransform to none", keyword)
			}
		})
	}
}

func TestPatternInvalidCSSTransformFallsBackToPresentationAttribute(t *testing.T) {
	want := renderPatternFixture(t, `patternTransform="translate(2 0)"`)
	got := renderPatternFixture(t, `patternTransform="translate(2 0)" style="transform: not-a-transform"`)
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("invalid inline transform should be discarded without masking patternTransform")
	}
}


// L735: Pattern transform uses the same author cascade as ordinary SVG nodes.
func renderPatternTransformCascadeCase(t *testing.T, stylesheet, patternAttrs string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<style>`+stylesheet+`</style>
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+patternAttrs+`>
				<rect width="1" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(Pattern transform cascade): %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestPatternTransformUsesStylesheetCascade(t *testing.T) {
	want := renderPatternTransformComposition(t, `style="transform: translate(2px, 0px)"`)
	got := renderPatternTransformCascadeCase(t, `pattern { transform: translate(2px, 0px) }`, `patternTransform="translate(0 0)"`)
	if !bytes.Equal(got, want.Pix) {
		t.Fatal("stylesheet transform should override patternTransform presentation attribute")
	}
}

func TestPatternTransformImportantStylesheetBeatsInlineNormal(t *testing.T) {
	want := renderPatternTransformComposition(t, `style="transform: translate(2px, 0px)"`)
	got := renderPatternTransformCascadeCase(t, `pattern { transform: translate(2px, 0px) !important }`, `patternTransform="translate(0 0)" style="transform: translate(0px, 0px)"`)
	if !bytes.Equal(got, want.Pix) {
		t.Fatal("important stylesheet transform should override normal inline transform")
	}
}

func TestPatternTransformExplicitInheritUsesParentComputedValue(t *testing.T) {
	want := renderPatternTransformComposition(t, `patternTransform="translate(2 0)"`)
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<g style="transform: translate(2px, 0px)">
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" style="transform: inherit">
				<rect width="1" height="4" fill="red"/>
			</pattern>
		</g>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(Pattern transform inherit): %v", err)
	}
	if !bytes.Equal(img.Pix, want.Pix) {
		t.Fatal("transform: inherit should use the parent computed transform")
	}
}


// L746: Pattern content currentColor is based on the resource's computed
// color, including inherited custom properties and invalid-var inheritance.
func TestPatternCurrentColorUsesResourceCustomPropertyContext(t *testing.T) {
	render := func(t *testing.T, ancestorAttrs, patternStyle string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<g ` + ancestorAttrs + `>
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" style="` + patternStyle + `">
						<rect width="4" height="4" fill="currentColor"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 4})
		if err != nil { t.Fatalf("Render(Pattern currentColor custom property): %v", err) }
		return img
	}

	assertEqual := func(got, want image.Image, label string) {
		t.Helper()
		if got.Bounds() != want.Bounds() { t.Fatalf("%s: bounds %v != %v", label, got.Bounds(), want.Bounds()) }
		for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
			for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
				if a, b := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA), color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA); a != b {
					t.Fatalf("%s: pixel (%d,%d) = %#v, want %#v", label, x, y, a, b)
				}
			}
		}
	}
	inheritedVariable := render(t, `style="--pattern-paint: green"`, `color: var(--pattern-paint)`)
	literalGreen := render(t, `color="green"`, `color: green`)
	assertEqual(inheritedVariable, literalGreen, "Pattern currentColor resolves inherited custom property")

	invalidVariable := render(t, `color="blue"`, `color: var(--missing-pattern-paint)`)
	literalBlue := render(t, `color="blue"`, `color: blue`)
	assertEqual(invalidVariable, literalBlue, "invalid Pattern color var() inherits resource ancestor color")
}


// L750: Pattern transform resolves custom properties before CSS-wide keyword
// handling and keeps invalid winning CSS declarations from revealing the
// lower-priority patternTransform presentation hint.
func TestPatternTransformCustomPropertyComputedValues(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs style="transform: translate(3px, 0px)">
			<pattern id="variable" style="--pattern-shift: translate(2px, 0px); transform: var(--pattern-shift)"/>
			<pattern id="initial" style="transform: var(--missing-initial, initial)"/>
			<pattern id="unset" style="transform: var(--missing-unset, unset)"/>
			<pattern id="inherit" style="transform: var(--missing-inherit, inherit)"/>
			<pattern id="invalid" patternTransform="translate(9 0)" style="transform: var(--missing-transform)"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	nodes := make(map[string]*svgNode)
	var visit func(*svgNode)
	visit = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { nodes[id] = n }
		for _, child := range n.children { visit(child) }
	}
	visit(root)
	for _, tc := range []struct { id, want string }{
		{id: "variable", want: "translate(2px, 0px)"},
		{id: "initial", want: "none"},
		{id: "unset", want: "none"},
		{id: "inherit", want: "translate(3px, 0px)"},
		{id: "invalid", want: "none"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			got, isCSS, found, _ := patternComputedTransformValue(nodes[tc.id], 0, nil)
			if !found || !isCSS || got != tc.want {
				t.Fatalf("pattern computed transform = (%q, css=%v, found=%v), want (%q, true, true)", got, isCSS, found, tc.want)
			}
		})
	}
}


// L949: Pattern clip:rect() is evaluated in the Pattern content coordinate
// system and repeats consistently for each tile.
func TestPatternSVG11ClipRectMasksEachTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<pattern id="p" x="0" y="0" width="8" height="8"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				clip="rect(0, 4, 8, 0)">
				<rect x="0" y="0" width="8" height="8" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(Pattern clip:rect()): %v", err) }
	for _, point := range [][2]int{{1, 3}, {9, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("Pattern clip interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {13, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("Pattern clip exterior %v = %#v, want transparent", point, got) }
	}
}

// Pattern clip:auto is bounded by the repeated tile viewport; child paint
// outside the tile must never leak into an adjacent repetition.
func TestPatternSVG11ClipAutoKeepsTileViewportBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<pattern id="p" x="0" y="0" width="8" height="8"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				clip="auto" overflow="visible">
				<rect x="-4" y="0" width="16" height="8" fill="green"/>
			</pattern>
		</defs>
		<rect width="16" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(Pattern clip:auto): %v", err) }
	for _, point := range [][2]int{{1, 3}, {7, 3}, {9, 3}, {15, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.G < 100 || got.A < 240 { t.Errorf("Pattern tile interior %v = %#v, want opaque CSS green", point, got) }
	}
}


// L1286: test attributes on a referenced Pattern root do not disable the
// paint server, while conditional processing still filters its child graphics.
func TestPatternConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"
		viewBox="0 0 8 4">
		<defs>
			<pattern id="conditional-pattern" patternUnits="userSpaceOnUse"
				width="4" height="4" requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<rect width="4" height="4" fill="red"
					requiredFeatures="urn:renderer:unsupported"/>
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#conditional-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4, Languages: []string{"en"}})
	if err != nil {
		t.Fatalf("Render(conditional Pattern resource root): %v", err)
	}
	for _, x := range []int{0, 4} {
		got := img.RGBAAt(x, 2)
		if got.B < 200 || got.R > 40 || got.A < 240 {
			t.Errorf("eligible Pattern child at x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{3, 7} {
		got := img.RGBAAt(x, 2)
		if got.A != 0 {
			t.Errorf("ineligible Pattern child at x=%d = %#v, want transparent", x, got)
		}
	}
}


// L1491 — Pattern clip participates in the same presentation-hint,
// stylesheet, and inline-style cascade before the Pattern content tile is
// masked in its user coordinate system.
func TestPatternSVG11ClipCascade(t *testing.T) {
	tests := []struct {
		name, patternAttrs, stylesheet, inlineStyle, patternUnits, patternContentUnits, patternWidth, patternHeight string
		wantRightHalf bool
	}{
		{
			name: "presentation attribute clips tile",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
		},
		{
			name: "stylesheet overrides presentation attribute",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `pattern { clip: rect(0, 8, 8, 0); }`,
			wantRightHalf: true,
		},
		{
			name: "inline style overrides normal stylesheet",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `pattern { clip: rect(0, 4, 8, 0); }`,
			inlineStyle: `clip: rect(0, 8, 8, 0)`,
			wantRightHalf: true,
		},
		{
			name: "custom property substitution feeds Pattern clip",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `:root { --pattern-clip: rect(0, 8, 8, 0); } pattern { clip: var(--pattern-clip); }`,
			wantRightHalf: true,
		},
		{
			name: "initial resets presentation hint",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `pattern { clip: initial; }`,
			wantRightHalf: true,
		},
		{
			name: "unset resets non-inherited clip",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `pattern { clip: unset; }`,
			wantRightHalf: true,
		},
		{
			name: "revert discards author declaration and presentation hint",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `pattern { clip: revert; }`,
			wantRightHalf: true,
		},
		{
			name: "revert-layer falls back to presentation hint",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			stylesheet: `@layer theme { pattern { clip: revert-layer; } }`,
		},
		{
			name: "viewBox maps clip in Pattern content coordinates",
			patternAttrs: `viewBox="0 0 4 4" clip="rect(0, 2, 4, 0)"`,
			wantRightHalf: false,
		},
		{
			name: "viewBox preserveAspectRatio meet maps clip after alignment",
			patternAttrs: `viewBox="0 0 4 2" preserveAspectRatio="xMinYMin meet" clip="rect(0, 2, 2, 0)"`,
			wantRightHalf: false,
		},
		{
			name: "viewBox preserveAspectRatio slice clips overflow after alignment",
			patternAttrs: `viewBox="0 0 4 2" preserveAspectRatio="xMinYMin slice" clip="rect(0, 2, 2, 0)"`,
			wantRightHalf: true,
		},
		{
			name: "viewBox preserveAspectRatio none uses independent clip scales",
			patternAttrs: `viewBox="0 0 4 2" preserveAspectRatio="none" clip="rect(0, 4, 2, 0)"`,
			wantRightHalf: true,
		},
		{
			name: "patternTransform changes tile phase without changing content clip",
			patternAttrs: `patternTransform="translate(1 0)" clip="rect(0, 4, 8, 0)"`,
			wantRightHalf: false,
		},
		{
			name: "contextual Pattern applies clip in content coordinates",
			patternAttrs: `clip="rect(0, 4, 8, 0)"`,
			patternUnits: "objectBoundingBox",
			patternContentUnits: "userSpaceOnUse",
			patternWidth: "1",
			patternHeight: "1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">`
			if tc.stylesheet != "" {
				src += `<style>` + tc.stylesheet + `</style>`
			}
			patternUnits, patternContentUnits := tc.patternUnits, tc.patternContentUnits
			patternWidth, patternHeight := tc.patternWidth, tc.patternHeight
			if patternUnits == "" { patternUnits = "userSpaceOnUse" }
			if patternContentUnits == "" { patternContentUnits = "userSpaceOnUse" }
			if patternWidth == "" { patternWidth = "8" }
			if patternHeight == "" { patternHeight = "8" }
			src += `<defs><pattern id="p" x="0" y="0" width="` + patternWidth + `" height="` + patternHeight + `"
				patternUnits="` + patternUnits + `" patternContentUnits="` + patternContentUnits + `" ` +
				tc.patternAttrs + ` style="` + tc.inlineStyle + `">
				<rect x="0" y="0" width="8" height="8" fill="red"/>
			</pattern></defs><rect width="8" height="8" fill="url(#p)"/></svg>`
			img, err := Render([]byte(src), Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(Pattern clip cascade): %v", err)
			}
			for _, point := range [][2]int{{1, 3}, {6, 3}} {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				wantPainted := point[0] < 4 || tc.wantRightHalf
				if wantPainted && (got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240) {
					t.Errorf("Pattern clip pixel %v = %#v, want opaque red", point, got)
				}
				if !wantPainted && got.A != 0 {
					t.Errorf("Pattern clip pixel %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}


// L1504: Pattern clip:rect() resolves ex against the Pattern's selected
// font metric rather than silently using the 0.5em fallback.
func TestPatternSVG11ClipUsesSelectedFontXHeight(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			tile.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	applyPatternClipRect(tile, nil, "rect(0, 4ex, 4ex, 0)", identity(), 64, 64, 20, 12.4)
	if got := tile.RGBAAt(45, 45).A; got != 255 {
		t.Fatalf("pixel inside selected x-height clip alpha=%d, want 255", got)
	}
	if got := tile.RGBAAt(55, 55).A; got != 0 {
		t.Fatalf("pixel outside selected x-height clip alpha=%d, want 0", got)
	}
}



// Pattern opacity is a CSS compositing property: inline and stylesheet
// declarations, custom properties, and presentation-attribute precedence
// must all affect the completed paint server rather than each child.
func TestPatternOpacityUsesComputedCSSCascade(t *testing.T) {
	tests := []struct {
		name, patternAttrs, stylesheet, inlineStyle string
		wantAlpha int
	}{
		{
			name: "presentation attribute",
			patternAttrs: `opacity="0.5"`,
			wantAlpha: 128,
		},
		{
			name: "inline style overrides presentation attribute",
			patternAttrs: `opacity="0.25"`,
			inlineStyle: "opacity: 0.5",
			wantAlpha: 128,
		},
		{
			name: "stylesheet overrides presentation attribute",
			patternAttrs: `opacity="0.25"`,
			stylesheet: `pattern { opacity: 0.5; }`,
			wantAlpha: 128,
		},
		{
			name: "custom property supplies computed opacity",
			patternAttrs: `opacity="0.25"`,
			stylesheet: `:root { --pattern-alpha: 50%; } pattern { opacity: var(--pattern-alpha); }`,
			wantAlpha: 128,
		},
		{
			name: "important stylesheet overrides normal inline style",
			patternAttrs: `opacity="0.1"`,
			stylesheet: `pattern { opacity: 75% !important; }`,
			inlineStyle: "opacity: 0.25",
			wantAlpha: 191,
		},
		{
			name: "initial resets presentation opacity",
			patternAttrs: `opacity="0.25"`,
			stylesheet: `pattern { opacity: initial; }`,
			wantAlpha: 255,
		},
		{
			name: "unset resets non-inherited opacity",
			patternAttrs: `opacity="0.25"`,
			stylesheet: `pattern { opacity: unset; }`,
			wantAlpha: 255,
		},
		{
			name: "revert-layer falls back to presentation opacity",
			patternAttrs: `opacity="0.25"`,
			stylesheet: `@layer theme { pattern { opacity: revert-layer; } }`,
			wantAlpha: 64,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">`
			if tc.stylesheet != "" {
				src += `<style>` + tc.stylesheet + `</style>`
			}
			src += `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" ` +
				tc.patternAttrs + ` style="` + tc.inlineStyle + `"><rect width="4" height="4" fill="red"/></pattern></defs>` +
				`<rect width="4" height="4" fill="url(#p)"/></svg>`
			img, err := Render([]byte(src), Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatalf("Render(Pattern computed opacity): %v", err)
			}
			got := img.RGBAAt(2, 2)
			// image.RGBA stores premultiplied channels: a partially
			// transparent red sample has R approximately equal to A.
			if got.G > 20 || got.B > 20 || int(got.R)+8 < int(got.A) {
				t.Fatalf("expected premultiplied red Pattern sample, got %#v", got)
			}
			if int(got.A) < tc.wantAlpha-8 || int(got.A) > tc.wantAlpha+8 {
				t.Fatalf("Pattern computed opacity alpha=%d, want approximately %d", got.A, tc.wantAlpha)
			}
		})
	}
}


func TestPatternOpacityExplicitInheritUsesDefinitionParent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs opacity="0.5">
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" style="opacity: inherit">
				<rect width="4" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render(Pattern opacity:inherit): %v", err)
	}
	got := img.RGBAAt(2, 2)
	if got.G > 20 || got.B > 20 || int(got.R)+8 < int(got.A) || got.A < 120 || got.A > 136 {
		t.Fatalf("Pattern opacity:inherit pixel = %#v, want premultiplied red at approximately 50%% alpha", got)
	}
}


func TestPatternOpacityInheritUsesImmediateDefinitionParent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs opacity="0.5">
			<g>
				<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" style="opacity: inherit">
					<rect width="4" height="4" fill="red"/>
				</pattern>
			</g>
		</defs>
		<rect width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render(Pattern opacity:inherit through default-opacity Group): %v", err)
	}
	got := img.RGBAAt(2, 2)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 247 {
		t.Fatalf("Pattern opacity:inherit must use the immediate Group's initial opacity, got %#v", got)
	}
}


func TestPatternHrefDerivedOpacityUsesComputedCSSCascade(t *testing.T) {
	tests := []struct {
		name string
		style string
		patternAttrs string
		stylesheet string
		wantAlpha int
	}{
		{
			name: "derived inline style overrides template opacity",
			style: "opacity: 0.25",
			wantAlpha: 64,
		},
		{
			name: "derived stylesheet overrides template opacity",
			stylesheet: `#derived { opacity: 25%; }`,
			wantAlpha: 64,
		},
		{
			name: "derived stylesheet custom property overrides template opacity",
			stylesheet: `:root { --derived-alpha: 25%; } #derived { opacity: var(--derived-alpha); }`,
			wantAlpha: 64,
		},
		{
			name: "invalid derived custom property computes to initial opacity",
			stylesheet: `:root { --derived-alpha: not-a-number; } #derived { opacity: var(--derived-alpha); }`,
			wantAlpha: 255,
		},
		{
			name: "derived custom property missing value uses var fallback",
			stylesheet: `#derived { opacity: var(--missing-alpha, 25%); }`,
			wantAlpha: 64,
		},
		{
			name: "derived revert-layer exposes derived presentation opacity",
			stylesheet: `@layer theme { #derived { opacity: revert-layer; } }`,
			patternAttrs: `opacity="0.25"`,
			wantAlpha: 64,
		},
		{
			name: "derived revert restores initial opacity",
			stylesheet: `#derived { opacity: revert; }`,
			patternAttrs: `opacity="0.25"`,
			wantAlpha: 255,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">`
			if tt.stylesheet != "" {
				src += `<style>` + tt.stylesheet + `</style>`
			}
			src += `<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" opacity="0.5">
					<rect width="4" height="4" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" ` + tt.patternAttrs + ` style="` + tt.style + `"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/></svg>`
			img, err := Render([]byte(src), Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatalf("Render(href-derived Pattern opacity cascade): %v", err)
			}
			got := img.RGBAAt(2, 2)
			// image.RGBA stores premultiplied channels. A partially transparent
			// red sample therefore has R approximately equal to A, not 255.
			if got.G > 20 || got.B > 20 || int(got.R)+8 < int(got.A) {
				t.Fatalf("expected premultiplied red href-derived Pattern sample, got %#v", got)
			}
			if int(got.A) < tt.wantAlpha-8 || int(got.A) > tt.wantAlpha+8 {
				t.Fatalf("derived Pattern alpha=%d, want approximately %d", got.A, tt.wantAlpha)
			}
		})
	}
}


func TestNestedPatternPaintFallbackDiscoversPatternDependency(t *testing.T) {
	render := func(t *testing.T, childFill string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="inner" patternUnits="userSpaceOnUse" width="2" height="2">
					<rect width="1" height="2" fill="red"/>
				</pattern>
				<pattern id="outer" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="4" height="4" fill="` + childFill + `"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#outer)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render nested Pattern paint %q: %v", childFill, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	withFallback := render(t, "url(#inner) blue")
	withoutFallback := render(t, "url(#inner)")
	if !bytes.Equal(withFallback, withoutFallback) {
		t.Fatal("resolved nested Pattern must be discovered and override the explicit fallback paint")
	}
}


// L2309: Pattern transform uses the CSS cascade, including CSS-wide keywords
// and custom-property substitution, while patternTransform remains its
// presentation-attribute fallback.
func TestPatternTransformUsesComputedCSSCascade(t *testing.T) {
	tests := []struct {
		name, stylesheet, inlineStyle, patternTransform string
		wantTranslated bool
	}{
		{
			name: "stylesheet overrides presentation attribute",
			stylesheet: `pattern { transform: translate(2px, 0px); }`,
			patternTransform: "translate(0 0)",
			wantTranslated: true,
		},
		{
			name: "important stylesheet overrides normal inline style",
			stylesheet: `pattern { transform: translate(2px, 0px) !important; }`,
			inlineStyle: "transform: translate(0px, 0px)",
			patternTransform: "translate(0 0)",
			wantTranslated: true,
		},
		{
			name: "inline style overrides normal stylesheet",
			stylesheet: `pattern { transform: translate(0px, 0px); }`,
			inlineStyle: "transform: translate(2px, 0px)",
			patternTransform: "translate(0 0)",
			wantTranslated: true,
		},
		{
			name: "initial resets presentation attribute",
			stylesheet: `pattern { transform: initial; }`,
			patternTransform: "translate(2 0)",
		},
		{
			name: "invalid custom property computes to none",
			stylesheet: `:root { --pattern-shift: not-a-transform; } pattern { transform: var(--pattern-shift); }`,
			patternTransform: "translate(2 0)",
		},
		{
			name: "custom property supplies CSS transform",
			stylesheet: `:root { --pattern-shift: translate(2px, 0px); } pattern { transform: var(--pattern-shift); }`,
			patternTransform: "translate(0 0)",
			wantTranslated: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">`
			if tt.stylesheet != "" {
				source += `<style>` + tt.stylesheet + `</style>`
			}
			source += `<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="` +
				tt.patternTransform + `" style="` + tt.inlineStyle + `"><rect width="2" height="4" fill="red"/></pattern></defs>` +
				`<rect width="8" height="4" fill="url(#p)"/></svg>`
			img, err := Render([]byte(source), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render(Pattern CSS transform cascade): %v", err)
			}
			first, shifted := img.RGBAAt(0, 2), img.RGBAAt(2, 2)
			if tt.wantTranslated {
				if first.A != 0 || shifted.R < 240 || shifted.A < 240 {
					t.Fatalf("translated Pattern pixels: first=%#v shifted=%#v, want transparent then opaque red", first, shifted)
				}
				return
			}
			if first.R < 240 || first.A < 240 || shifted.A != 0 {
				t.Fatalf("untransformed Pattern pixels: first=%#v shifted=%#v, want opaque red then transparent", first, shifted)
			}
		})
	}
}


// L2310: href resolution must preserve the original parent chain for CSS
// computed-value inheritance. The resolved Pattern is a template clone, but
// CSS inherit still reads the referencing Pattern's actual parent context.
func TestPatternTransformInheritUsesOriginalParentComputedValue(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<g style="transform: translate(2px, 0px)">
				<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" style="transform: inherit">
					<rect width="2" height="4" fill="red"/>
				</pattern>
			</g>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(Pattern transform:inherit from original parent): %v", err)
	}
	first, shifted := img.RGBAAt(0, 2), img.RGBAAt(2, 2)
	if first.A != 0 || shifted.R < 240 || shifted.A < 240 {
		t.Fatalf("Pattern transform:inherit pixels: first=%#v shifted=%#v, want transparent then opaque red", first, shifted)
	}
}

// A CSS transform on a Pattern is not an SVG pattern template attribute.
// The derived Pattern keeps the referenced tile definition, but its own CSS
// transform is resolved in the derived element's original parent context.
func TestHrefDerivedPatternKeepsOwnComputedTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" patternTransform="translate(0 0)">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base" style="transform: translate(2px, 0px)"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(href-derived Pattern computed transform): %v", err)
	}
	first, shifted := img.RGBAAt(0, 2), img.RGBAAt(2, 2)
	if first.A != 0 || shifted.R < 240 || shifted.A < 240 {
		t.Fatalf("href-derived Pattern transform pixels: first=%#v shifted=%#v, want transparent then opaque red", first, shifted)
	}
}


// L2311: Pattern transform-origin percentages resolve against the referencing
// graphics element's bounds, not the Pattern's absent own geometry box.
func TestPatternTransformOriginUsesReferencingElementBounds(t *testing.T) {
	render := func(origin string) *image.RGBA {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				style="transform: rotate(90deg); transform-origin: ` + origin + `">
				<rect width="2" height="4" fill="red"/>
			</pattern></defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 8, Height: 4})
		if err != nil { t.Fatalf("Render(Pattern transform-origin %q): %v", origin, err) }
		return img
	}
	originAtZero := render("0 0")
	originAtCenter := render("50% 50%")
	different := false
	for y := 0; y < 4 && !different; y++ {
		for x := 0; x < 8; x++ {
			if originAtZero.RGBAAt(x,y) != originAtCenter.RGBAAt(x,y) {
				different = true
				break
			}
		}
	}
	if !different {
		t.Fatal("Pattern transform-origin: 50% 50% had no effect relative to 0 0; expected pivot at the referencing rect bounds center")
	}
}


// L2312: patternTransform is expressed in the referencing user coordinate
// system even when patternUnits uses normalized objectBoundingBox coordinates.
func TestPatternTransformObjectBoundingBoxUsesReferencingUserSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
			width="0.5" height="1" patternTransform="translate(0.125 0)">
			<rect width="0.25" height="1" fill="red"/>
		</pattern></defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(objectBoundingBox Pattern transform): %v", err) }
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("Pattern transform should shift the first stripe by one user unit; pixel (0,2) = %#v", got)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("translated stripe should begin at x=1 user unit; pixel (1,2) = %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("translated Pattern should repeat every four user units; pixel (5,2) = %#v", got)
	}
}


// L2338: unsupported Pattern coordinate-unit keywords recover to their SVG
// initial values instead of disabling the paint server.
func TestPatternInvalidCoordinateUnitsUseInitialValues(t *testing.T) {
	render := func(t *testing.T, patternUnits, contentUnits string) []byte {
		t.Helper()
		attrs := ""
		if patternUnits != "" {
			attrs += ` patternUnits="` + patternUnits + `"`
		}
		if contentUnits != "" {
			attrs += ` patternContentUnits="` + contentUnits + `"`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<pattern id="p" x="0" y="0" width="0.5" height="0.5"` + attrs + `>
					<rect x="0" y="0" width="0.5" height="1" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="8" fill="url(#p)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 8, Height: 8})
		if err != nil {
			t.Fatalf("Render(Pattern units %q/%q): %v", patternUnits, contentUnits, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	// The empty attributes are the SVG initial-value baseline:
	// objectBoundingBox for patternUnits and userSpaceOnUse for
	// patternContentUnits.
	initial := render(t, "", "")
	cases := []struct {
		name, patternUnits, contentUnits string
	}{
		{name: "invalid patternUnits", patternUnits: "invalid"},
		{name: "invalid patternContentUnits", contentUnits: "invalid"},
		{name: "both invalid", patternUnits: "invalid", contentUnits: "invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := render(t, tc.patternUnits, tc.contentUnits); !bytes.Equal(got, initial) {
				t.Fatal("invalid Pattern coordinate-unit keyword must render identically to the corresponding SVG initial value")
			}
		})
	}
}


// L2339: an explicitly invalid unit keyword on an href-derived Pattern
// overrides the template attribute, then falls back to the SVG initial value.
func TestHrefDerivedPatternInvalidCoordinateUnitsOverrideTemplate(t *testing.T) {
	render := func(t *testing.T, derivedAttrs string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="4" height="4">
					<rect x="0" y="0" width="0.5" height="1" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" ` + derivedAttrs + `/>
			</defs>
			<rect width="8" height="8" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 8})
		if err != nil {
			t.Fatalf("Render(href-derived Pattern attrs %q): %v", derivedAttrs, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	initialValues := render(t, `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`)
	cases := []struct {
		name, attrs string
	}{
		{name: "invalid patternUnits overrides inherited userSpaceOnUse", attrs: `patternUnits="invalid"`},
		{name: "invalid patternContentUnits overrides inherited objectBoundingBox", attrs: `patternContentUnits="invalid"`},
		{name: "both invalid override inherited values", attrs: `patternUnits="invalid" patternContentUnits="invalid"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := render(t, tc.attrs); !bytes.Equal(got, initialValues) {
				t.Fatal("invalid explicit unit keywords must use initial values rather than inherited template values")
			}
		})
	}
}


// L2340: a present but invalid negative-extent viewBox must invalidate the
// Pattern; it must not be treated as if no viewBox were specified.
func TestPatternNegativeViewBoxExtentDoesNotFallBackToContentUnits(t *testing.T) {
	for _, tc := range []struct {
		name, viewBox, contentUnits string
	}{
		{name: "negative width shared tile", viewBox: "0 0 -2 2", contentUnits: "userSpaceOnUse"},
		{name: "negative height shared tile", viewBox: "0 0 2 -2", contentUnits: "userSpaceOnUse"},
		{name: "negative width contextual tile", viewBox: "0 0 -2 2", contentUnits: "objectBoundingBox"},
		{name: "negative height contextual tile", viewBox: "0 0 2 -2", contentUnits: "objectBoundingBox"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="` + tc.contentUnits + `"
						width="4" height="4" viewBox="` + tc.viewBox + `">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="8" height="8" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(Pattern negative viewBox %q): %v", tc.viewBox, err)
			}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("invalid negative-extent viewBox must not fall back to patternContentUnits; pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}


func TestPatternInvalidPreserveAspectRatioUsesInitialValueTransform(t *testing.T) {
	defaultTransform, ok := patternViewBoxTransform("0 0 4 2", "", 8, 8)
	if !ok {
		t.Fatal("default preserveAspectRatio should produce a transform")
	}
	for _, value := range []string{
		"defer xMinYMin slice",
		"xMinYMin stretch",
		"xMidYMid meet extra",
		"none unknown",
		"defer",
	} {
		t.Run(value, func(t *testing.T) {
			got, valid := patternViewBoxTransform("0 0 4 2", value, 8, 8)
			if !valid {
				t.Fatalf("invalid preserveAspectRatio %q must fall back to its initial value", value)
			}
			if got != defaultTransform {
				t.Fatalf("invalid preserveAspectRatio %q transform = %#v, want initial %#v", value, got, defaultTransform)
			}
		})
	}
}

func TestPatternNonePreserveAspectRatioIgnoresValidMeetOrSlice(t *testing.T) {
	noneTransform, ok := patternViewBoxTransform("0 0 4 2", "none", 8, 8)
	if !ok {
		t.Fatal("none preserveAspectRatio should be valid")
	}
	for _, value := range []string{"none meet", "none slice"} {
		t.Run(value, func(t *testing.T) {
			got, valid := patternViewBoxTransform("0 0 4 2", value, 8, 8)
			if !valid || got != noneTransform {
				t.Fatalf("%q should be equivalent to none: transform=%#v valid=%v", value, got, valid)
			}
		})
	}
}

func TestPatternHrefUsesEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct { name, xmlBase string; wantPaint bool }{
		{name: "relative base remains current document", xmlBase: "drawing.svg", wantPaint: true},
		{name: "relative base points to another resource", xmlBase: "assets/", wantPaint: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\" xml:base=\"" + tc.xmlBase + "\">" +
				"<defs><pattern id=\"base\" patternUnits=\"userSpaceOnUse\" width=\"4\" height=\"4\"><rect width=\"4\" height=\"4\" fill=\"blue\"/></pattern>" +
				"<pattern id=\"derived\" href=\"#base\"/></defs><rect width=\"4\" height=\"4\" fill=\"url(#derived)\"/></svg>")
			img, err := Render(src, Options{Width: 4, Height: 4, BaseURI: "https://example.test/drawing.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if tc.wantPaint {
				if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("same-document Pattern href pixel = %#v, want opaque blue", got) }
			} else if got.A != 0 {
				t.Fatalf("external-resource Pattern href must not inherit local content: %#v, want transparent", got)
			}
		})
	}
}

func TestPatternHrefInheritsPatternTransformFromReferencedPattern(t *testing.T) {
	base := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + base + `
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#base)"/></svg>`)
	derived := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + base + `
		<pattern id="derived" href="#base"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#derived)"/></svg>`)
	want, err := Render(direct, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(base Pattern): %v", err)
	}
	got, err := Render(derived, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(href-derived Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLocalPatternTransformOverridesReferencedValue(t *testing.T) {
	const content = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="blue"/>
	</pattern>`
	derived := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + content + `
		<pattern id="derived" href="#base" patternTransform="translate(0 1) rotate(180)"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#derived)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4" patternTransform="translate(0 1) rotate(180)">
			<rect width="1" height="4" fill="blue"/>
		</pattern>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(explicit Pattern transform): %v", err)
	}
	got, err := Render(derived, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(overridden href-derived Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMultiHopInheritsTransformGeometryAndChildren(t *testing.T) {
	const defs = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + defs +
		`</defs><rect x="2" y="2" width="12" height="8" fill="url(#base)"/></svg>`)
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + defs + `
		<pattern id="middle" href="#base"/>
		<pattern id="leaf" href="#middle"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#leaf)"/></svg>`)
	want, err := Render(direct, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(base Pattern): %v", err)
	}
	got, err := Render(chained, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(two-hop href Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefCycleTerminatesWithoutPainting(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="a" href="#b"/>
		<pattern id="b" href="#a"/>
	</defs><rect width="8" height="8" fill="url(#a)"/></svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(cyclic Pattern href): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("cyclic Pattern href painted pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


func TestPatternHrefIntermediateNodeOverridesInheritedAttributes(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="middle" href="#base" width="6" patternTransform="translate(2 0)"/>
		<pattern id="leaf" href="#middle"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" patternTransform="translate(2 0)">
			<rect width="1" height="4" fill="red"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit Pattern): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(intermediate override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLeafOverridesIntermediatePatternTransform(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4" patternTransform="translate(1 0)">
		<rect width="1" height="4" fill="blue"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
		<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4" patternTransform="translate(3 0)">
			<rect width="1" height="4" fill="blue"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit Pattern): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(leaf override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLeafChildrenReplaceInheritedPatternContent(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4">
		<rect width="4" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>` + base + `
		<pattern id="middle" href="#base"/>
		<pattern id="leaf" href="#middle"><rect width="2" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4">
			<rect width="2" height="4" fill="blue"/>
		</pattern>
	</defs><rect width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(explicit leaf content): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(leaf content override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefMiddleChildrenReplaceBasePatternContent(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4">
		<rect width="4" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>` + base + `
		<pattern id="middle" href="#base"><rect width="1" height="4" fill="green"/></pattern>
		<pattern id="leaf" href="#middle"/>
	</defs><rect width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4">
			<rect width="1" height="4" fill="green"/>
		</pattern>
	</defs><rect width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(explicit middle content): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(middle content override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefPatternUnitsOverridesIndependently(t *testing.T) {
	const base = `<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
		x="0.25" y="0" width="0.5" height="1">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternUnits="userSpaceOnUse"/>
	</defs><rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0.25" y="0" width="0.5" height="1"><rect width="1" height="4" fill="red"/></pattern>
	</defs><rect x="2" y="1" width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(patternUnits override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefPatternContentUnitsOverridesIndependently(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4"><rect width="1" height="4" fill="blue"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternContentUnits="objectBoundingBox"/>
	</defs><rect x="2" y="2" width="4" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4"><rect width="1" height="4" fill="blue"/></pattern>
	</defs><rect x="2" y="2" width="4" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(patternContentUnits override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefXOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="2" width="4" height="3"><rect width="1" height="3" fill="red"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" x="3"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="3" y="2" width="4" height="3"><rect width="1" height="3" fill="red"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(x override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefYOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="green"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" y="2"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="2" width="4" height="3"><rect width="1" height="3" fill="green"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(y override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefWidthOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="blue"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" width="6"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="1" width="6" height="3"><rect width="1" height="3" fill="blue"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(width override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefHeightOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="purple"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" height="5"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="1" width="4" height="5"><rect width="1" height="3" fill="purple"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(height override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMultiHopMixedAttributeOverrides(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="2" width="4" height="3" patternTransform="translate(1 0)">
		<rect width="1" height="3" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10"><defs>` + base + `
		<pattern id="middle" href="#base" y="3" width="6"/>
		<pattern id="leaf" href="#middle" x="2" height="5" patternTransform="translate(2 0)"/>
	</defs><rect width="16" height="10" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="2" y="3" width="6" height="5" patternTransform="translate(2 0)">
			<rect width="1" height="3" fill="red"/>
		</pattern>
	</defs><rect width="16" height="10" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 10})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 10})
	if err != nil { t.Fatalf("Render(mixed multi-hop overrides): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefInheritedViewBoxOverridesPatternContentUnits(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
		<rect width="1" height="2" fill="blue"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternContentUnits="objectBoundingBox"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
			<rect width="1" height="2" fill="blue"/>
		</pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(inherited viewBox): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefUserSpacePercentGeometryInheritsAndResolvesInViewport(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="25%" y="25%" width="50%" height="50%">
		<rect width="2" height="2" fill="green"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%">
			<rect width="2" height="2" fill="green"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(inherited percentage geometry): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefExternalReferenceDoesNotDisableSelfContainedPattern(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="https://example.invalid/patterns.svg#remote"
			patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4">
			<rect width="4" height="4" fill="orange"/>
		</pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4"><rect width="4" height="4" fill="orange"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(self-contained Pattern with external href): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMissingLocalTargetPreservesOwnContent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="#missing" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(missing local target): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefSelfReferencePreservesOwnContent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="#paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(self-reference): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLegacyXLinkUsedWhenSVG2HrefAbsent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		<pattern id="paint" xlink:href="#base"/>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(xlink fallback): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefEmptySVG2HrefDoesNotFallBackToXLink(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		<pattern id="paint" href="" xlink:href="#base" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse" width="4" height="4">
			<rect width="4" height="4" fill="red"/>
		</pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(empty SVG2 href): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternObjectBoundingBoxPercentagesMatchFractions(t *testing.T) {
	percent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>
		<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
			x="10%" y="20%" width="50%" height="40%"><rect width="2" height="2" fill="purple"/></pattern>
	</defs><rect x="2" y="1" width="16" height="8" fill="url(#paint)"/></svg>`)
	fraction := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>
		<pattern id="expected" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
			x=".1" y=".2" width=".5" height=".4"><rect width="2" height="2" fill="purple"/></pattern>
	</defs><rect x="2" y="1" width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(fraction, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render(fraction): %v", err) }
	got, err := Render(percent, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render(percent): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternNegativeObjectBoundingBoxOffsetIsAllowed(t *testing.T) {
	percent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
			x="-25%" y="0" width="50%" height="50%"><rect width=".5" height=".5" fill="orange"/></pattern>
	</defs><rect width="12" height="8" fill="url(#paint)"/></svg>`)
	fraction := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
			x="-.25" y="0" width=".5" height=".5"><rect width=".5" height=".5" fill="orange"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(fraction, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(fraction): %v", err) }
	got, err := Render(percent, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(negative offset): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternZeroWidthDisablesPainting(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="0" height="4">
			<rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	transparent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<rect width="8" height="8" fill="none"/></svg>`)
	want, err := Render(transparent, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(transparent): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(zero-width Pattern): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternNegativeHeightDisablesInvalidPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="-1">
			<rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	transparent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<rect width="8" height="8" fill="none"/></svg>`)
	want, err := Render(transparent, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(transparent): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(negative-height Pattern): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefInheritedPercentagesResolvePerNestedViewport(t *testing.T) {
	inherited := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
		<pattern id="shared" href="#base"/>
	</defs>
	<svg x="0" y="0" width="16" height="8" viewBox="10 20 16 8">
		<rect x="10" y="20" width="16" height="8" fill="url(#shared)"/>
	</svg>
	<svg x="16" y="0" width="16" height="8" viewBox="30 40 8 4">
		<rect x="30" y="40" width="8" height="4" fill="url(#shared)"/>
	</svg></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16"><defs>
		<pattern id="first" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
		<pattern id="second" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
	</defs>
	<svg x="0" y="0" width="16" height="8" viewBox="10 20 16 8">
		<rect x="10" y="20" width="16" height="8" fill="url(#first)"/>
	</svg>
	<svg x="16" y="0" width="16" height="8" viewBox="30 40 8 4">
		<rect x="30" y="40" width="8" height="4" fill="url(#second)"/>
	</svg></svg>`)
	want, err := Render(explicit, Options{Width: 32, Height: 16})
	if err != nil { t.Fatalf("Render(explicit viewport-specific definitions): %v", err) }
	got, err := Render(inherited, Options{Width: 32, Height: 16})
	if err != nil { t.Fatalf("Render(shared inherited definition): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}



func TestPatternContentTransformForTileNormalizesObjectBoxOriginWhenTargetSpansTile(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		x: 0, y: 0, width: 4, height: 4, scaleX: 4, scaleY: 4,
		transform: identity(),
	}
	bounds := floatBounds{minX: 2, minY: 2, maxX: 10, maxY: 6, valid: true}
	got, ok := pattern.contentTransformForTile(bounds, identity())
	if !ok {
		t.Fatal("valid mixed-unit target spanning tile periods was rejected")
	}
	// The target box starts at (2,2), spans two 4-unit horizontal tiles,
	// and one vertical tile. ObjectBoundingBox coordinates are normalized
	// relative to that box, then rasterized from the canonical tile origin.
	for _, point := range []struct {
		inputX, inputY float64
		wantX, wantY   float64
	}{
		{0.25, 0, 8, 0},
		{0.5, 1, 16, 16},
	} {
		x, y := got.point(point.inputX, point.inputY)
		if math.Abs(x-point.wantX) > 1e-12 || math.Abs(y-point.wantY) > 1e-12 {
			t.Errorf("mapped (%v,%v) = (%v,%v), want (%v,%v)",
				point.inputX, point.inputY, x, y, point.wantX, point.wantY)
		}
	}
}


// TestPatternHrefDepthCombinesWithInheritedUseSubtree verifies that template
// href edges remain part of the dependency budget while inherited content is
// scanned, independent of the fact that href resolution has already returned.
func TestPatternHrefDepthCombinesWithInheritedUseSubtree(t *testing.T) {
	build := func(hrefFrames, useFrames int) (map[string]*svgPattern, func()) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		ids := make(map[string]*svgNode)
		for i := 0; i <= hrefFrames; i++ {
			attrs := map[string]string{"id": fmt.Sprintf("href-depth-%d", i)}
			node := &svgNode{name: "pattern", attrs: attrs}
			if i < hrefFrames {
				attrs["href"] = fmt.Sprintf("#href-depth-%d", i+1)
			} else {
				attrs["patternUnits"] = "userSpaceOnUse"
				attrs["width"], attrs["height"] = "1", "1"
				node.children = []*svgNode{{name: "use", attrs: map[string]string{"href": "#href-use-0"}}}
			}
			ids[attrs["id"]] = node
			root.children = append(root.children, node)
		}
		for i := 0; i < useFrames; i++ {
			id := fmt.Sprintf("href-use-%d", i)
			var children []*svgNode
			if i+1 < useFrames {
				children = []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#href-use-%d", i+1)}}}
			} else {
				children = []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "red"}}}
			}
			group := &svgNode{name: "g", attrs: map[string]string{"id": id}, children: children}
			ids[id] = group
			root.children = append(root.children, group)
		}
		patterns, release := buildPatterns(root, nil, ids, &temporarySurfaceBudget{})
		return patterns, release
	}

	t.Run("combined exact boundary", func(t *testing.T) {
		patterns, release := build(maxSVGReferenceDepth-1, 1)
		defer release()
		if patterns["href-depth-0"] == nil {
			t.Fatal("Pattern at the combined exact reference-depth boundary should build")
		}
	})
	t.Run("combined one over", func(t *testing.T) {
		patterns, release := build(maxSVGReferenceDepth-1, 2)
		defer release()
		if patterns["href-depth-0"] != nil {
			t.Fatal("Pattern beyond the combined href and inherited-use depth limit should be rejected")
		}
	})
}

// Percentage-valued userSpaceOnUse Pattern geometry is resolved in the
// referencing nested SVG's user coordinate system before ancestor transforms.
// Compare it with the equivalent absolute lengths to avoid baking device-space
// rounding assumptions into the regression.
func TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform(t *testing.T) {
	render := func(x, y, width, height string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
					x="` + x + `" y="` + y + `" width="` + width + `" height="` + height + `">
					<rect x="4" y="3" width="2" height="2" fill="red"/>
				</pattern>
			</defs>
			<g transform="translate(3 1) scale(1.5)">
				<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
					<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
				</svg>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 48, Height: 28})
		if err != nil {
			t.Fatalf("Render(Pattern geometry %q %q %q %q): %v", x, y, width, height, err)
		}
		return img
	}

	percentage := render("25%", "25%", "50%", "50%")
	absolute := render("4", "3", "8", "6")
	if !bytes.Equal(percentage.Pix, absolute.Pix) {
		t.Fatal("percentage Pattern geometry must resolve to x=4, y=3, width=8, height=6 in the nested 16x12 viewBox before ancestor transforms")
	}
}
