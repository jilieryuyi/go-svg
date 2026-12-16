package svg2image

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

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
				<rect width="50%" height="100%" fill="red"/>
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
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4" viewBox="0 0 2 2">
				<rect width="2" height="2" fill="green"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(1, 2); got.G < 100 || got.A < 240 {
		t.Fatalf("viewBox should define pattern content coordinates: %#v", got)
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
				<rect width="2" height="12" fill="red"/>
			</pattern>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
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

	// In the nested viewBox, the same definition resolves to x=13 and
	// width=6. Its two-pixel marks therefore appear at device x=23 and 29.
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
				<rect width="2" height="12" fill="red"/>
			</pattern>
			<g id="shape"><rect x="10" y="20" width="12" height="12" fill="url(#p)"/></g>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<use href="#shape"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width:40, Height:12})
	if err != nil { t.Fatal(err) }

	// The referenced group is instantiated in the nested SVG's viewBox.
	// The root viewport would place the first mark outside this expected
	// position; the nested viewport resolves x=13 and tile width=6.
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
	if cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("failed build left cache state: pixels=%d entries=%d releases=%d", cache.pixels, len(cache.entries), len(cache.releases))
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
		{"slice-mid-min", "xMidYMin slice", matrix{a: 2, d: 2, e: -120, f: -40}},
		{"slice-max-min", "xMaxYMin slice", matrix{a: 2, d: 2, e: -220, f: -40}},
		{"slice-min-mid", "xMinYMid slice", matrix{a: 2, d: 2, e: -20, f: -40}},
		{"slice-mid-mid", "xMidYMid slice", matrix{a: 2, d: 2, e: -120, f: -40}},
		{"slice-max-mid", "xMaxYMid slice", matrix{a: 2, d: 2, e: -220, f: -40}},
		{"slice-min-max", "xMinYMax slice", matrix{a: 2, d: 2, e: -20, f: -40}},
		{"slice-mid-max", "xMidYMax slice", matrix{a: 2, d: 2, e: -120, f: -40}},
		{"slice-max-max", "xMaxYMax slice", matrix{a: 2, d: 2, e: -220, f: -40}},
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
			if got.A < tt.wantAlpha-8 || got.A > tt.wantAlpha+8 {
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
			if got.A < tt.wantAlpha-8 || got.A > tt.wantAlpha+8 {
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
			inside: [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}},
			outside: [][2]int{{0, 3}, {0, 2}, {3, 0}},
		},
		{
			name: "skewY",
			transform: "skewY(45)",
			rect: `<rect width="6" height="2" fill="red"/>`,
			inside: [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}},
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

			// The skew pushes content beyond a tile edge. Interior diagonal
			// samples must repeat, while samples outside the clipped tile
			// geometry remain transparent in both adjacent repetitions.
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
					<rect width="2" height="6" fill="red"/>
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
				<rect width="2" height="12" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1) scale(1.5 1)">
			<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12" overflow="hidden">
				<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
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
	// nested SVG must restore the root viewport's 40x12 percentage basis.
	if got := img.RGBAAt(10, 5); got.R < 240 || got.A < 240 {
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


func TestPatternHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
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
	for _, x := range []int{3, 4, 8, 9} {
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
		if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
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
				<path d="M0 -1 L3 0 L0 1 Z" fill="url(#marker-paint)"/>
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
			<rect width="4" height="2" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 5})
	if err != nil {
		t.Fatal(err)
	}

	// A horizontal shear must preserve the pattern in target-local space:
	// the local X pattern alternation shifts diagonally with each output row.
	for _, point := range []image.Point{{0, 0}, {2, 0}, {1, 1}, {3, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("sheared target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{1, 0}, {3, 0}, {2, 1}, {4, 1}} {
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
					patternTransform="translate(1 0)" style="STYLE">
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
				<rect width="0.5" height="1" fill="url(#derived-gradient)"/>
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
