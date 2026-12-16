package svg2image

import (
	"errors"
	"fmt"
	"image/color"
	"strings"
	"testing"
)

// Shared SVG reference depth, namespace, target-type, and stack safety tests.
func TestGradientHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" legacy:href="#base"/>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.G < 200 {
			t.Fatalf("alternate-prefix XLink href did not inherit stops: %#v", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" foreign:href="#base"><stop offset="0" stop-color="red"/></linearGradient>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.R < 200 || got.stops[0].col.G > 10 {
			t.Fatalf("foreign namespace href must not replace local Gradient content: %#v", got)
		}
	})
}

func TestPatternHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" legacy:href="#base"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
			t.Fatalf("alternate-prefix XLink Pattern pixel = %#v, want opaque blue", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" foreign:href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("foreign namespace href unexpectedly inherited Pattern content: %#v", got)
		}
	})
}

func TestGradientInheritanceDepthIsBounded(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 32
	var src strings.Builder
	src.WriteString("<svg><defs>")
	for i := 0; i < chainLength; i++ {
		fmt.Fprintf(&src, "<linearGradient id=\"g%d\" href=\"#g%d\"/>", i, i+1)
	}
	fmt.Fprintf(&src, "<linearGradient id=\"g%d\"><stop offset=\"0\" stop-color=\"red\"/></linearGradient>", chainLength)
	src.WriteString("</defs></svg>")

	root, err := parseSVG(strings.NewReader(src.String()))
	if err != nil {
		t.Fatalf("parseSVG returned error: %v", err)
	}
	gradients := parseGradients(root)
	if gradients["g0"] != nil {
		t.Fatal("gradient with an over-depth inheritance chain should not be resolved")
	}
	if gradients[fmt.Sprintf("g%d", chainLength)] == nil {
		t.Fatal("terminal gradient should remain resolvable")
	}
}

func TestUseReferenceDepthIsBounded(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 2
	ids := make(map[string]*svgNode, chainLength)
	for i := 0; i < chainLength; i++ {
		ids[fmt.Sprintf("u%d", i)] = &svgNode{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}
	}
	ids[fmt.Sprintf("u%d", chainLength)] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}

	stack := make(map[string]bool)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		stack[fmt.Sprintf("u%d", i)] = true
	}
	_, err := nodeGeometryBounds(ids[fmt.Sprintf("u%d", maxSVGReferenceDepth-1)], ids, stack)
	if err == nil {
		t.Fatal("expected over-depth use reference chain to be rejected")
	}
	if err != ErrDocumentTooComplex {
		t.Fatalf("error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestClipPathReferenceDepthIsBounded(t *testing.T) {
 const chainLength = maxSVGReferenceDepth + 2
 var src strings.Builder
 src.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\"><defs>")
 for i:=0;i<chainLength;i++ {
  fmt.Fprintf(&src,"<clipPath id=\"c%d\"><rect width=\"4\" height=\"4\" clip-path=\"url(#c%d)\"/></clipPath>",i,i+1)
 }
 fmt.Fprintf(&src,"<clipPath id=\"c%d\"><rect width=\"4\" height=\"4\"/></clipPath>",chainLength)
 src.WriteString("</defs><rect width=\"4\" height=\"4\" fill=\"red\" clip-path=\"url(#c0)\"/></svg>")
 opts:=DefaultOptions();opts.Width=4;opts.Height=4
 _,err:=Render([]byte(src.String()),opts)
 if !errors.Is(err,ErrDocumentTooComplex) {
  t.Fatalf("Render error = %v, want ErrDocumentTooComplex",err)
 }
}

func TestActiveSVGReferenceDepthCountsAllReferenceKinds(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   map[string]bool{"mask-a": true, "mask-b": true},
		filterStack: map[string]bool{"filter-a": true},
	}
	useStack := map[string]bool{"use-a": true, "feImage:b": true}
	clipStack := map[string]bool{"clip-a": true, "clip-b": true, "clip-c": true}

	if got, want := activeSVGReferenceDepth(useStack, clipStack, budget), 8; got != want {
		t.Fatalf("activeSVGReferenceDepth() = %d, want %d", got, want)
	}
}

func TestActiveSVGReferenceDepthHandlesNilAndEmptyStacks(t *testing.T) {
	if got := activeSVGReferenceDepth(nil, nil, nil); got != 0 {
		t.Fatalf("empty activeSVGReferenceDepth() = %d, want 0", got)
	}

	budget := &temporarySurfaceBudget{}
	if got := activeSVGReferenceDepth(map[string]bool{"use": true}, nil, budget); got != 1 {
		t.Fatalf("single-stack activeSVGReferenceDepth() = %d, want 1", got)
	}
}

func TestActiveSVGReferenceDepthCountsNestedMechanismsTowardLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   make(map[string]bool),
		filterStack: make(map[string]bool),
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		switch i % 4 {
		case 0:
			useStack[string(rune('a'+i))] = true
		case 1:
			clipStack[string(rune('a'+i))] = true
		case 2:
			budget.maskStack[string(rune('a'+i))] = true
		case 3:
			budget.filterStack[string(rune('a'+i))] = true
		}
	}

	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth {
		t.Fatalf("combined reference depth = %d, want %d", got, maxSVGReferenceDepth)
	}
}

func TestRenderWithSVGReferenceStackCleansNestedKeyOnError(t *testing.T) {
	stack := map[string]bool{"outer": true}
	wantErr := errors.New("injected referenced render error")
	gotErr := renderWithSVGReferenceStack(stack, "nested", func() error {
		if !stack["outer"] || !stack["nested"] {
			t.Fatalf("reference stack inside nested render = %v, want outer and nested", stack)
		}
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after error = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansNestedKeyOnPanic(t *testing.T) {
	stack := map[string]bool{"outer": true}
	func() {
		defer func() {
			if got := recover(); got != "injected referenced render panic" {
				t.Fatalf("panic = %v, want injected referenced render panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "nested", func() error {
			panic("injected referenced render panic")
		})
	}()
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after panic = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansKeyAfterSuccess(t *testing.T) {
	stack := make(map[string]bool)
	if err := renderWithSVGReferenceStack(stack, "reference", func() error {
		if !stack["reference"] {
			t.Fatal("reference key not present during nested render")
		}
		return nil
	}); err != nil {
		t.Fatalf("nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after success = %v, want empty", stack)
	}
}

func TestUseTranslationRejectsNestedTransformOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><rect id="shape" width="1" height="1"/></defs>
	<g transform="translate(1e308 0)"><use href="#shape" x="1e308"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want nested use transform overflow error")
	}
}

func TestClipPathTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><clipPath id="clip" transform="translate(1e308 0)"><rect width="1" height="1"/></clipPath></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" clip-path="url(#clip)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want clip transform composition overflow error")
	}
}

func TestMaskTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><mask id="mask" maskUnits="userSpaceOnUse" x="-1e308" y="0" width="1" height="1" maskContentUnits="userSpaceOnUse" transform="translate(1e308 0)"><rect width="1" height="1" fill="white"/></mask></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" mask="url(#mask)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want mask transform composition overflow error")
	}
}

func TestWrongTypeClipPathReferenceIsIgnored(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="wrong"><stop offset="0" stop-color="red"/></linearGradient></defs>
		<rect width="4" height="4" fill="blue" clip-path="url(#wrong)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("wrong-type clip-path should be ignored: %v", err) }
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("wrong-type clip-path changed target rendering: %#v", got) }
}

func TestWrongTypeMaskReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><clipPath id="wrong"><rect width="4" height="4"/></clipPath></defs>
		<rect width="4" height="4" fill="blue" mask="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type mask reference error = %v, want ErrUnsupportedElement", err) }
}

func TestWrongTypeFilterReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><mask id="wrong"><rect width="4" height="4" fill="white"/></mask></defs>
		<rect width="4" height="4" fill="blue" filter="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type filter reference error = %v, want ErrUnsupportedElement", err) }
}

func TestWrongTypePaintServerReferenceUsesSVG2Fallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><rect id="not-a-paint-server" width="4" height="4" fill="red"/></defs>
		<rect width="4" height="4" fill="url(#not-a-paint-server) blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("unresolved paint server with fallback should render: %v", err) }
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("paint fallback pixel = %#v, want opaque blue", got) }
}

func TestUseReferenceToNonRenderableResourceDoesNotRenderResourceChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="not-renderable"><stop offset="0" stop-color="red"/></linearGradient></defs>
		<use href="#not-renderable"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("use of a non-renderable resource should not crash: %v", err) }
	if got := img.RGBAAt(2, 2); got.A != 0 { t.Fatalf("non-renderable resource produced pixels: %#v", got) }
}
