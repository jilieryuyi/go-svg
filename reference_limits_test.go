package svg2image

import (
	"fmt"
	"errors"
	"strings"
	"testing"
)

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
