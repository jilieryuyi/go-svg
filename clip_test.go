package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Consolidated from clip_test.go
func TestClipGeometryNodePreservesXMLContext(t *testing.T) {
	ancestor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, effectiveBaseURI: "assets/", documentBaseURI: "docs/main.svg"}
	source := &svgNode{
		name: "rect", namespaceURI: svgNamespaceURI, effectiveBaseURI: "assets/icons/",
		documentBaseURI: "docs/main.svg", parent: ancestor,
		attrs: map[string]string{"fill": "red", "stroke": "blue", "style": "fill:green; stroke:orange"},
		children: []*svgNode{{name: "title", namespaceURI: svgNamespaceURI, text: "clip", hasText: true}},
	}
	clone := clipGeometryNode(source)
	if clone == source || clone.namespaceURI != source.namespaceURI || clone.foreignNamespace != source.foreignNamespace {
		t.Fatalf("clone must preserve SVG namespace identity: %#v", clone)
	}
	if clone.effectiveBaseURI != source.effectiveBaseURI || clone.documentBaseURI != source.documentBaseURI {
		t.Fatalf("clone must preserve base URI context: effective=%q document=%q", clone.effectiveBaseURI, clone.documentBaseURI)
	}
	if clone.parent != ancestor {
		t.Fatal("root clone must retain its original ancestry for inherited context")
	}
	if _, ok := clone.attrs["stroke"]; ok || strings.Contains(clone.attrs["style"], "stroke") {
		t.Fatalf("clip geometry must exclude stroke: %#v", clone.attrs)
	}
	if len(clone.children) != 1 || clone.children[0] == source.children[0] || clone.children[0].parent != clone {
		t.Fatal("cloned descendants must be independent and point to their cloned parent")
	}
	if clone.children[0].text != "clip" || !clone.children[0].hasText {
		t.Fatal("clone must preserve descendant text state")
	}
}

func TestClipPathCircleClipsRectangle(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
	<defs><clipPath id="round"><circle cx="20" cy="20" r="10"/></clipPath></defs>
	<rect width="40" height="40" fill="red" clip-path="url(#round)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=40
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=color.NRGBAModel.Convert(img.At(20,20)).(color.NRGBA)
	corner:=color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA)
	if center.R<200||center.A<200{t.Fatalf("clip center should remain painted: %#v",center)}
	if corner.A!=0{t.Fatalf("outside clip should be transparent: %#v",corner)}
}

func TestClipPathSupportsTransformAndCSSProperty(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><clipPath id="box"><rect x="0" y="0" width="5" height="10"/></clipPath></defs>
	<rect x="10" y="0" width="20" height="20" fill="blue" style="clip-path:url(#box)" transform="translate(5 0)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(16,5)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(22,5)).(color.NRGBA)
	if inside.B<200{t.Fatalf("transformed clip interior should be blue: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside transformed clip should be transparent: %#v",outside)}
}

func TestClipPathObjectBoundingBoxMapsNormalizedRectangle(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<rect x="10" y="5" width="20" height="10" fill="red" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(14,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(25,10)).(color.NRGBA)
	if inside.R<200||inside.A<200{t.Fatalf("first half of object bbox should be painted: %#v",inside)}
	if outside.A!=0{t.Fatalf("second half should be clipped: %#v",outside)}
}

func TestClipPathObjectBoundingBoxIncludesTargetTransform(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<rect x="2" y="2" width="20" height="10" transform="translate(10 5)" fill="blue" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(15,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(23,10)).(color.NRGBA)
	if inside.B<200||inside.A<200{t.Fatalf("transformed object interior should be painted: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside transformed bbox clip should be transparent: %#v",outside)}
}

func TestClipPathIgnoresStrokeGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
	<defs><clipPath id="c"><rect x="5" y="5" width="10" height="10" fill="none" stroke="white" stroke-width="8"/></clipPath></defs>
	<rect width="20" height="20" fill="red" clip-path="url(#c)"/></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	edge:=color.NRGBAModel.Convert(img.At(3,10)).(color.NRGBA)
	center:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	if edge.A!=0{t.Fatalf("clip stroke must not expand clipping geometry: %#v",edge)}
	if center.A!=0{t.Fatalf("fill=none clip geometry should not paint: %#v",center)}
}

func TestNestedClipPathsIntersect(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
 <defs>
  <clipPath id="outer"><rect x="0" y="0" width="20" height="20" clip-path="url(#inner)"/></clipPath>
  <clipPath id="inner"><rect x="10" y="0" width="20" height="20"/></clipPath>
 </defs>
 <rect width="30" height="20" fill="red" clip-path="url(#outer)"/>
 </svg>`)
 opts:=DefaultOptions();opts.Width=30;opts.Height=20
 img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 left:=color.NRGBAModel.Convert(img.At(5,10)).(color.NRGBA)
 overlap:=color.NRGBAModel.Convert(img.At(15,10)).(color.NRGBA)
 right:=color.NRGBAModel.Convert(img.At(25,10)).(color.NRGBA)
 if left.A!=0{t.Fatalf("outside nested clip intersection should be transparent: %#v",left)}
 if overlap.R<200||overlap.A<200{t.Fatalf("nested clip intersection should remain painted: %#v",overlap)}
 if right.A!=0{t.Fatalf("outside outer clip should be transparent: %#v",right)}
}

func TestClipPathSelfReferenceFailsClosed(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
 <defs><clipPath id="loop"><rect width="20" height="20" clip-path="url(#loop)"/></clipPath></defs>
 <rect width="20" height="20" fill="red" clip-path="url(#loop)"/>
 </svg>`)
 opts:=DefaultOptions();opts.Width=20;opts.Height=20
 img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 pixel:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
 if pixel.A!=0{t.Fatalf("cyclic clip path must not paint un-clipped geometry: %#v",pixel)}
}

func TestSharedObjectBoundingBoxClipPathUsesEachTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<clipPath id="shared" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="0" y="2" width="10" height="12" fill="red" clip-path="url(#shared)"/>
		<rect x="20" y="2" width="16" height="12" fill="blue" clip-path="url(#shared)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	cases := []struct {
		name string
		point [2]int
		want string
	}{
		{name: "small target interior", point: [2]int{2, 8}, want: "red"},
		{name: "small target clipped half", point: [2]int{7, 8}, want: "transparent"},
		{name: "large target interior", point: [2]int{23, 8}, want: "blue"},
		{name: "large target clipped half", point: [2]int{31, 8}, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 200 || got.A < 200 {
				t.Errorf("%s at %v should be red: %#v", tc.name, tc.point, got)
			}
		case "blue":
			if got.B < 200 || got.A < 200 {
				t.Errorf("%s at %v should be blue: %#v", tc.name, tc.point, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at %v should be transparent: %#v", tc.name, tc.point, got)
			}
		}
	}
}

// Consolidated from clip_rule_test.go
func TestClipPathEvenOddRuleCreatesHole(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
	<defs><clipPath id="ring"><path clip-rule="evenodd" d="M2 2H28V28H2Z M10 10H20V20H10Z"/></clipPath></defs>
	<rect width="30" height="30" fill="green" clip-path="url(#ring)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	ring:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	hole:=color.NRGBAModel.Convert(img.At(15,15)).(color.NRGBA)
	if ring.G<100||ring.A==0{t.Fatalf("ring should be painted: %#v",ring)}
	if hole.A!=0{t.Fatalf("evenodd clip hole should be transparent: %#v",hole)}
}

// Consolidated from clip_use_test.go
func TestClipPathObjectBoundingBoxSupportsUseInstance(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
	<defs>
		<rect id="shape" x="4" y="2" width="20" height="10"/>
		<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath>
	</defs>
	<use href="#shape" x="10" y="3" fill="purple" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(19,8)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(29,8)).(color.NRGBA)
	if inside.A==0{t.Fatalf("use instance's first half should be visible: %#v",inside)}
	if outside.A!=0{t.Fatalf("use instance's second half should be clipped: %#v",outside)}
}

// Consolidated from clip_group_test.go
func TestClipPathAndGroupOpacityComposeAsSingleLayer(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
	<defs><clipPath id="c"><circle cx="10" cy="10" r="8"/></clipPath></defs>
	<g opacity="0.5" clip-path="url(#c)">
		<rect width="15" height="20" fill="red"/>
		<rect x="5" width="15" height="20" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(1,1)).(color.NRGBA)
	if inside.A<120||inside.A>136{t.Fatalf("clipped group alpha = %d, want about 128",inside.A)}
	if inside.B<200||inside.R>30{t.Fatalf("top child should be blue: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside clip should remain transparent: %#v",outside)}
}

// Consolidated from clip_path_object_bbox_rotated_target_test.go
func TestObjectBoundingBoxClipPathFollowsRotatedTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
		<defs>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="green"
			transform="rotate(90 20 10)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// The target's local left half [10, 20] rotates into the upper
	// half of the vertical device-space rectangle.
	inside := color.NRGBAModel.Convert(img.At(20, 5)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(20, 15)).(color.NRGBA)
	if inside.G < 150 || inside.A < 200 {
		t.Fatalf("rotated first half of object bounding box should be painted: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("rotated second half of object bounding box should be clipped: %#v", outside)
	}
}

// Consolidated from clip_path_object_bbox_skewed_target_test.go
func TestObjectBoundingBoxClipPathFollowsSkewedTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30" viewBox="0 0 50 30">
		<defs>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="blue"
			transform="skewX(45)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 50, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// At y=10, skewX(45) maps the target's local x range [10, 30]
	// to [20, 40]. The clipped local first half maps to [20, 30].
	inside := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(35, 10)).(color.NRGBA)
	if inside.B < 200 || inside.A < 200 {
		t.Fatalf("skewed first half of object bounding box should be painted: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("skewed second half of object bounding box should be clipped: %#v", outside)
	}
}

// Consolidated from clip_path_object_bbox_group_transform_test.go
func TestObjectBoundingBoxClipPathAppliesNestedGroupTransformInNormalizedSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<clipPath id="shifted" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1" transform="translate(0.25 0) scale(0.5 1)"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="red" clip-path="url(#shifted)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// The normalized child [0, 0.5] is scaled to [0, 0.25], then
	// translated to [0.25, 0.5] within the target bounding box.
	left := color.NRGBAModel.Convert(img.At(12, 10)).(color.NRGBA)
	middle := color.NRGBAModel.Convert(img.At(17, 10)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	if left.A != 0 {
		t.Fatalf("outside normalized transformed clip should be transparent: %#v", left)
	}
	if middle.R < 200 || middle.A < 200 {
		t.Fatalf("transformed normalized clip interior should be painted: %#v", middle)
	}
	if right.A != 0 {
		t.Fatalf("outside target bounding-box clip should be transparent: %#v", right)
	}
}

// Consolidated from clip_path_pattern_object_bbox_test.go
func TestObjectBoundingBoxClipPathRestrictsPatternOnSkewedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30" viewBox="0 0 50 30">
		<defs>
			<pattern id="tiles" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<clipPath id="first-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="10" y="5" width="20" height="10" fill="url(#tiles)"
			transform="skewX(45)" clip-path="url(#first-half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 50, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	// At y=10 the skewed target spans x=[20, 40], and its local
	// first half spans x=[20, 30]. Pattern paint must remain clipped
	// to that transformed object-bounding-box region.
	inside := color.NRGBAModel.Convert(img.At(25, 10)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(35, 10)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("Pattern paint inside the transformed clip should be visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("Pattern paint outside the transformed clip must remain transparent: %#v", outside)
	}
}

// Consolidated from clip_path_nested_render_error_test.go
func TestNestedClipPathStacksRestoreAfterDescendantRenderError(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
			"clip-path": "url(#outer)",
		},
	}
	inner := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "clipPath",
		children: []*svgNode{{
			namespaceURI: svgNamespaceURI,
			name: "foreignObject",
		}},
	}
	outer := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "clipPath",
		children: []*svgNode{{
			namespaceURI: svgNamespaceURI,
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"clip-path": "url(#inner)",
			},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode error=%v, want ErrUnsupportedElement", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after descendant error: %#v", clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surfaces leaked after descendant error: %d pixels", budget.usedPixels)
	}

	// Repair the failing definition and retry with the same recursion map and
	// budget. A leaked marker would silently bypass one of the clip paths.
	inner.children = []*svgNode{{
		namespaceURI: svgNamespaceURI,
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1"},
	}}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("nested clip retry after descendant error failed: %v", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after successful retry: %#v", clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested clip retry did not composite target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful retry retained %d temporary pixels", budget.usedPixels)
	}
}

// Consolidated clip-path bounds and allocation-retry regression coverage.
func TestClipPathObjectBoundingBoxSupportsNestedGroupGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<g transform="translate(5 5)" clip-path="url(#half)">
		<rect width="20" height="10" fill="red"/>
		<rect x="10" width="20" height="10" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(30,10)).(color.NRGBA)
	if inside.A==0{t.Fatalf("first half of group bbox should be visible: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside group bbox clip should be transparent: %#v",outside)}
}

func TestInlineClipPathOverridesPresentationAttribute(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
	<defs><clipPath id="left"><rect width="5" height="10"/></clipPath><clipPath id="right"><rect x="20" width="5" height="10"/></clipPath></defs>
	<rect width="30" height="10" fill="red" clip-path="url(#left)" style="clip-path:url(#right)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(2,5)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(22,5)).(color.NRGBA)
	if left.A!=0{t.Fatalf("presentation attribute should be overridden by inline style: %#v",left)}
	if right.A==0{t.Fatalf("inline style clip path should be active: %#v",right)}
}

func TestClipPathObjectBoundingBoxUsesCubicExtrema(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<defs><clipPath id="upper" clipPathUnits="objectBoundingBox"><rect width="1" height="0.5"/></clipPath></defs>
		<path d="M0 0 C0 100 100 100 100 0 Z" fill="red" clip-path="url(#upper)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 100
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	inside := color.NRGBAModel.Convert(img.At(50, 20)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(50, 45)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("point inside the cubic path and upper half of its true bounds should be painted: %#v", inside)
	}
	// The cubic's true vertical maximum is 75, not its control-point
	// maximum of 100. The objectBoundingBox clip therefore ends at y=37.5.
	if outside.A != 0 {
		t.Fatalf("clip should use the cubic's exact 75-unit bound, not its control points: %#v", outside)
	}
}

func TestClipPathObjectBoundingBoxUsesEllipticalArcExtrema(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<defs><clipPath id="upper" clipPathUnits="objectBoundingBox"><rect width="1" height="0.5"/></clipPath></defs>
		<path d="M0 50 A50 25 0 0 1 100 50 L0 50 Z" fill="blue" clip-path="url(#upper)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 100
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	inside := color.NRGBAModel.Convert(img.At(50, 35)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(50, 40)).(color.NRGBA)
	if inside.B < 200 || inside.A < 200 {
		t.Fatalf("point inside the arc and upper half of its bounds should be painted: %#v", inside)
	}
	// The upper semicircle has bounds y=[25,50], so the first half of
	// its object bounding box ends at y=37.5.
	if outside.A != 0 {
		t.Fatalf("clip should use the arc's exact 25-unit minimum y: %#v", outside)
	}
}

func TestClipPathStackRestoredWhenMaskSurfaceAllocationFails(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "rect",
		attrs: map[string]string{
			"width":     "1",
			"height":    "1",
			"fill":      "red",
			"clip-path": "url(#clip)",
		},
	}
	clip := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "clipPath",
		children: []*svgNode{{
			namespaceURI: svgNamespaceURI,
			name: "rect",
			attrs: map[string]string{
				"width":  "1",
				"height": "1",
			},
		}},
	}
	ids := map[string]*svgNode{"clip": clip}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	// Leave room for exactly the target layer. The clip mask allocation must
	// fail after clipStack has been entered.
	releaseReservation, err := budget.reservePixels(maxTemporarySurfacePixels - 1)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("renderNode error=%v, want ErrTemporaryPixelLimit", err)
	}
	if clipStack["clip"] {
		t.Fatal("clipPath recursion state remained set after mask allocation failure")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-1 {
		t.Fatalf("temporary pixel accounting=%d after failed render, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-1)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation was not released: %d", budget.usedPixels)
	}

	// The same target and clip definition must be renderable after the budget
	// becomes available again; a stale recursion marker would skip clipping.
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("retry after restoring temporary-surface budget failed: %v", err)
	}
	if clipStack["clip"] {
		t.Fatal("clipPath recursion state remained set after successful retry")
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful retry did not composite clipped target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful retry retained %d temporary pixels", budget.usedPixels)
	}
}

func TestNestedClipPathStacksRestoreAfterInnerMaskBudgetFailure(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
			"clip-path": "url(#outer)",
		},
	}
	inner := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "clipPath",
		children: []*svgNode{{
			namespaceURI: svgNamespaceURI,
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	outer := &svgNode{
		namespaceURI: svgNamespaceURI,
		name: "clipPath",
		children: []*svgNode{{
			namespaceURI: svgNamespaceURI,
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"clip-path": "url(#inner)",
			},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	// The outer target layer, outer mask, and inner target layer fit. The
	// inner mask allocation is the first allocation that must exceed budget.
	releaseReservation, err := budget.reservePixels(maxTemporarySurfacePixels - 3)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("renderNode error=%v, want ErrTemporaryPixelLimit", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after allocation failure: %#v", clipStack)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("temporary pixel accounting=%d after failure, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-3)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation was not released: %d", budget.usedPixels)
	}

	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("nested clip retry after restoring budget failed: %v", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after successful retry: %#v", clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested clip retry did not composite target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful nested clip retained %d temporary pixels", budget.usedPixels)
	}
}


// L561: ClipPath url() references percent-decode the same local fragment
// identifiers as the other SVG resource consumers.
func TestClipPathPercentEncodedFragmentReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><clipPath id="clipé" clipPathUnits="userSpaceOnUse"><rect width="4" height="4"/></clipPath></defs>
		<rect width="8" height="4" fill="red" clip-path="url(#clip%C3%A9)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("inside percent-encoded ClipPath = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("outside percent-encoded ClipPath = %#v, want transparent", got)
	}
}


// L521: userSpaceOnUse clip geometry shares the referencing element's local
// coordinate system, including that element's transform attribute. Keep this
// regression beside the other ClipPath coordinate-system cases.
func TestClipPathUserSpaceOnUseFollowsTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<clipPath id="local" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="12"/>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="20" height="12" transform="translate(10 6)"
			fill="red" clip-path="url(#local)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{12, 8}, {15, 15}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.A < 240 {
			t.Errorf("transformed clip interior at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{18, 8}, {5, 8}, {12, 20}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed userSpaceOnUse clip at %v = %#v, want transparent", point, got)
		}
	}
}

func TestClipPathUserSpaceOnUseComposesTargetAndAncestorTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" viewBox="0 0 48 32">
		<defs>
			<clipPath id="local" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="5" height="10"/>
			</clipPath>
		</defs>
		<g transform="translate(8 4)">
			<rect width="20" height="12" transform="translate(10 8)"
				fill="blue" clip-path="url(#local)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(20, 15)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(25, 15)).(color.NRGBA)
	if inside.B < 200 || inside.A < 240 {
		t.Fatalf("ancestor/target transformed clip interior = %#v, want opaque blue", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside ancestor/target transformed clip = %#v, want transparent", outside)
	}
}


func TestClipPathUserSpaceOnUseFollowsUseInstancePosition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<rect id="shape" width="20" height="10"/>
			<clipPath id="local" clipPathUnits="userSpaceOnUse">
				<rect width="6" height="10"/>
			</clipPath>
		</defs>
		<use href="#shape" x="10" y="5" fill="green" clip-path="url(#local)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 7)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(18, 7)).(color.NRGBA)
	if inside.G < 150 || inside.A < 240 {
		t.Fatalf("use-positioned clip interior = %#v, want opaque green", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside use-positioned clip = %#v, want transparent", outside)
	}
}


// L521: objectBoundingBox clip coordinates are mapped after the target's
// local transform, so the clip follows transformed target geometry.
func TestClipPathObjectBoundingBoxFollowsTargetTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24" viewBox="0 0 48 24">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" transform="translate(12 6)"
			fill="red" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{14, 8}, {20, 15}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.A < 240 {
			t.Errorf("objectBoundingBox clip interior at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{24, 8}, {8, 8}, {14, 20}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside transformed objectBoundingBox clip at %v = %#v, want transparent", point, got)
		}
	}
}

// L521: a use host's own transform and x/y placement are both part of the
// user-space coordinate frame used by its clip path.
func TestClipPathUserSpaceOnUseComposesUseTransformAndPosition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" viewBox="0 0 48 32">
		<defs>
			<rect id="shape" width="20" height="12"/>
			<clipPath id="local" clipPathUnits="userSpaceOnUse">
				<rect width="6" height="12"/>
			</clipPath>
		</defs>
		<use href="#shape" x="10" y="5" transform="translate(8 4)"
			fill="blue" clip-path="url(#local)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(20, 10)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(28, 10)).(color.NRGBA)
	if inside.B < 200 || inside.A < 240 {
		t.Fatalf("transformed use clip interior = %#v, want opaque blue", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside transformed use clip = %#v, want transparent", outside)
	}
}


// L521: percentage x/y on use are resolved against the active parent
// viewport for userSpaceOnUse clipping, matching the rendered instance.
func TestClipPathUserSpaceOnUseResolvesPercentageUsePosition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<rect id="shape" width="20" height="10"/>
			<clipPath id="local" clipPathUnits="userSpaceOnUse">
				<rect width="6" height="10"/>
			</clipPath>
		</defs>
		<use href="#shape" x="25%" y="25%" fill="green" clip-path="url(#local)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 7)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(18, 7)).(color.NRGBA)
	if inside.G < 150 || inside.A < 240 {
		t.Fatalf("percentage-positioned use clip interior = %#v, want opaque green", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside percentage-positioned use clip = %#v, want transparent", outside)
	}
}


// L521: objectBoundingBox bounds for a use instance include percentage x/y
// resolved against the same parent viewport used to render that instance.
func TestClipPathObjectBoundingBoxResolvesPercentageUsePosition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<rect id="shape" width="20" height="10"/>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#shape" x="25%" y="25%" fill="red" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 7)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(18, 7)).(color.NRGBA)
	if inside.R < 200 || inside.A < 240 {
		t.Fatalf("percentage-positioned objectBoundingBox interior = %#v, want opaque red", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside percentage-positioned objectBoundingBox clip = %#v, want transparent", outside)
	}
}


// L521: a symbol instantiated through use establishes its own viewBox
// mapping before objectBoundingBox clip bounds are computed.
func TestClipPathObjectBoundingBoxUsesSymbolViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<symbol id="tile" viewBox="0 0 10 10" preserveAspectRatio="none">
				<rect width="10" height="10"/>
			</symbol>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#tile" x="10" y="5" width="20" height="10"
			fill="blue" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(17, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(22, 8)).(color.NRGBA)
	if inside.B < 200 || inside.A < 240 {
		t.Fatalf("symbol viewport objectBoundingBox interior = %#v, want opaque blue", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside symbol viewport objectBoundingBox clip = %#v, want transparent", outside)
	}
}


// L521: percentage-positioned nested use geometry is measured in the
// instantiated symbol's viewBox coordinate system for objectBoundingBox clips.
func TestClipPathObjectBoundingBoxNestedUseUsesSymbolViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<symbol id="tile" viewBox="0 0 10 10" preserveAspectRatio="none">
				<rect id="shape" width="10" height="10"/>
				<use href="#shape" x="50%" y="0"/>
			</symbol>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#tile" x="10" y="5" width="20" height="10"
			fill="green" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(17, 8)).(color.NRGBA)
	if inside.G < 150 || inside.A < 240 {
		t.Fatalf("nested symbol use clip interior = %#v, want opaque green", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside nested symbol use clip = %#v, want transparent", outside)
	}
}


// L521: nested SVG x/y and viewBox mapping inside a referenced symbol must
// participate in the geometry frame used by objectBoundingBox clipping.
func TestClipPathObjectBoundingBoxNestedSVGInSymbolViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<symbol id="tile" viewBox="0 0 20 10" preserveAspectRatio="none">
				<svg x="50%" y="0" width="50%" height="100%" viewBox="0 0 10 10">
					<rect width="10" height="10"/>
				</svg>
			</symbol>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#tile" x="10" y="5" width="20" height="10"
			fill="purple" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(22, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(27, 8)).(color.NRGBA)
	if inside.R < 100 || inside.B < 100 || inside.A < 240 {
		t.Fatalf("nested SVG symbol clip interior = %#v, want opaque purple", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside nested SVG symbol clip = %#v, want transparent", outside)
	}
}


// L521: nested SVG overflow clips its measured geometry before that geometry
// becomes the objectBoundingBox frame of a referencing <use>.
func TestClipPathObjectBoundingBoxRespectsNestedSVGOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<svg id="viewport" x="10" y="5" width="10" height="10" overflow="hidden">
				<rect x="-5" y="0" width="20" height="10"/>
			</svg>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#viewport" fill="orange" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(17, 8)).(color.NRGBA)
	if inside.R < 200 || inside.G < 80 || inside.A < 240 {
		t.Fatalf("nested SVG overflow clip interior = %#v, want opaque orange", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside nested SVG overflow objectBoundingBox clip = %#v, want transparent", outside)
	}
}


// L521: a symbol without viewBox still uses the <use> viewport as the
// percentage basis for nested SVG descendants.
func TestClipPathObjectBoundingBoxSymbolWithoutViewBoxUsesInstanceViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<symbol id="tile">
				<svg x="50%" y="0" width="50%" height="100%">
					<rect width="100%" height="100%"/>
				</svg>
			</symbol>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#tile" x="5" y="5" width="20" height="10"
			fill="teal" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(17, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(22, 8)).(color.NRGBA)
	if inside.G < 80 || inside.B < 80 || inside.A < 240 {
		t.Fatalf("symbol without viewBox clip interior = %#v, want opaque teal", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside symbol without viewBox objectBoundingBox clip = %#v, want transparent", outside)
	}
}

// L521: overflow on a symbol instance clips the geometry frame used by
// objectBoundingBox clipping, not merely the final painted pixels.
func TestClipPathObjectBoundingBoxRespectsSymbolInstanceOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<symbol id="wide" viewBox="0 0 10 10" overflow="hidden">
				<rect x="-5" y="0" width="20" height="10"/>
			</symbol>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<use href="#wide" x="10" y="5" width="20" height="10"
			fill="orange" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(12, 8)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(17, 8)).(color.NRGBA)
	if inside.R < 200 || inside.G < 80 || inside.A < 240 {
		t.Fatalf("symbol instance overflow clip interior = %#v, want opaque orange", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside symbol instance overflow objectBoundingBox clip = %#v, want transparent", outside)
	}
}

func TestClipPathObjectBoundingBoxUsesDirectNestedSVGViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<clipPath id="left-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10"
			preserveAspectRatio="none" clip-path="url(#left-half)">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{12, 8}, {18, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested SVG objectBoundingBox clip interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{22, 8}, {28, 12}, {8, 8}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG objectBoundingBox clip exterior %v = %#v, want transparent", point, got)
		}
	}
}



// L641: percentage rectangle lengths use the nested SVG's viewBox user units
// for both raster painting and objectBoundingBox geometry measurement.
func TestClipPathObjectBoundingBoxTracksPercentageRectInNestedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<clipPath id="left-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 10 10"
			preserveAspectRatio="none" clip-path="url(#left-half)">
			<rect x="50%" y="0" width="50%" height="100%" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{21, 8}, {24, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("percentage rectangle clipped interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{19, 8}, {26, 8}, {29, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("percentage rectangle clipped exterior %v = %#v, want transparent", point, got)
		}
	}
}


// CSS Geometry Properties d is shared by clipPath rendering and target bounds.
func TestClipPathUsesStylesheetCSSPathGeometry(t *testing.T) {
 src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
  <style>.clip-geometry { d: path("M10 0 H15 V12 H10 Z"); }</style>
  <defs>
   <clipPath id="css-clip" clipPathUnits="userSpaceOnUse">
    <path class="clip-geometry" d="M0 0 H5 V12 H0 Z"/>
   </clipPath>
  </defs>
  <rect width="24" height="12" fill="red" clip-path="url(#css-clip)"/>
 </svg>`)
 opts := DefaultOptions()
 opts.Width, opts.Height = 24, 12
 img, err := Render(src, opts)
 if err != nil { t.Fatalf("Render: %v", err) }
 if got := color.NRGBAModel.Convert(img.At(12, 6)).(color.NRGBA); got.A == 0 {
  t.Fatalf("stylesheet CSS d path should define the clip region: %#v", got)
 }
 if got := color.NRGBAModel.Convert(img.At(2, 6)).(color.NRGBA); got.A != 0 {
  t.Fatalf("clip used the legacy presentation-attribute path: %#v", got)
 }
}

func TestClipPathObjectBoundingBoxUsesComputedCSSPathBounds(t *testing.T) {
 src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
  <style>.target-geometry { d: path("M10 2 H30 V22 H10 Z"); }</style>
  <defs>
   <clipPath id="left-half" clipPathUnits="objectBoundingBox">
    <rect width="0.5" height="1"/>
   </clipPath>
  </defs>
  <path class="target-geometry" d="M0 2 H10 V22 H0 Z"
        fill="blue" clip-path="url(#left-half)"/>
 </svg>`)
 opts := DefaultOptions()
 opts.Width, opts.Height = 40, 24
 img, err := Render(src, opts)
 if err != nil { t.Fatalf("Render: %v", err) }
 if got := color.NRGBAModel.Convert(img.At(15, 12)).(color.NRGBA); got.A == 0 {
  t.Fatalf("objectBoundingBox clip should use computed CSS path bounds: %#v", got)
 }
 if got := color.NRGBAModel.Convert(img.At(25, 12)).(color.NRGBA); got.A != 0 {
  t.Fatalf("objectBoundingBox clip did not restrict the computed path's right half: %#v", got)
 }
 if got := color.NRGBAModel.Convert(img.At(5, 12)).(color.NRGBA); got.A != 0 {
  t.Fatalf("legacy presentation-attribute path geometry affected target bounds: %#v", got)
 }
}


// L673: a ClipPath descendant failure after its isolated surfaces and
// reference scope are acquired must unwind cleanly and permit a same-state retry.
func TestClipPathDescendantFailureReleasesScopeAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	dst := image.NewRGBA(bounds)
	clip := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "4", "transform": "translate(NaN 0)",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "4", "height": "4", "fill": "red", "clip-path": "url(#retry-clip)",
	}}
	ids := map[string]*svgNode{"retry-clip": clip}
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	useStack["caller-scope"] = true
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		maskStack: make(map[string]bool), filterStack: make(map[string]bool),
	}

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("renderNode() with invalid ClipPath descendant transform = %v, want ErrUnsupportedTransform", err)
	}
	if len(clipStack) != 0 || len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-scope"] || budget.usedPixels != 0 {
		t.Fatalf("failed ClipPath render leaked state: clip=%v mask=%v filter=%v use=%v pixels=%d",
			clipStack, budget.maskStack, budget.filterStack, useStack, budget.usedPixels)
	}

	delete(clip.children[0].attrs, "transform")
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("renderNode() ClipPath retry with the same document and budget: %v", err)
	}
	if len(clipStack) != 0 || len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 1 || !useStack["caller-scope"] || budget.usedPixels != 0 {
		t.Fatalf("successful ClipPath retry leaked state: clip=%v mask=%v filter=%v use=%v pixels=%d",
			clipStack, budget.maskStack, budget.filterStack, useStack, budget.usedPixels)
	}
	if got := dst.RGBAAt(2, 2); got.A == 0 || got.R < 200 {
		t.Fatalf("successful ClipPath retry did not paint the target: %#v", got)
	}
}


// L732: ClipPath geometry inherits clip-rule through its resource ancestors.
func TestClipPathInheritsClipRuleFromDefs(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
		<defs style="clip-rule: evenodd">
			<clipPath id="ring"><path d="M2 2H28V28H2Z M10 10H20V20H10Z"/></clipPath>
		</defs>
		<rect width="30" height="30" fill="green" clip-path="url(#ring)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 30
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(ClipPath inherited clip-rule): %v", err)
	}
	ring := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	hole := color.NRGBAModel.Convert(img.At(15, 15)).(color.NRGBA)
	if ring.G < 100 || ring.A == 0 {
		t.Fatalf("inherited evenodd ring should be painted: %#v", ring)
	}
	if hole.A != 0 {
		t.Fatalf("inherited evenodd clip hole should be transparent: %#v", hole)
	}
}


func TestSVG11ClipValueParser(t *testing.T) {
	tests := []struct {
		name string
		value string
		wantAuto bool
		wantValid bool
		want svg11ClipRect
	}{
		{name: "auto", value: " auto ", wantAuto: true, wantValid: true},
		{name: "unitless coordinates", value: "rect(1, 20, 30, 4)", wantValid: true,
			want: svg11ClipRect{values: [4]svg11ClipLength{{value: 1}, {value: 20}, {value: 30}, {value: 4}}}},
		{name: "mixed auto and absolute units", value: "rect(auto, 2px, 3.5pt, auto)", wantValid: true,
			want: svg11ClipRect{values: [4]svg11ClipLength{{auto: true}, {value: 2, unit: "px"}, {value: 3.5, unit: "pt"}, {auto: true}}}},
		{name: "signed and exponent values", value: "rect(-1e1, +2.5, 3, -4)", wantValid: true,
			want: svg11ClipRect{values: [4]svg11ClipLength{{value: -10}, {value: 2.5}, {value: 3}, {value: -4}}}},
		{name: "reject percentages", value: "rect(0, 100%, 10, 0)"},
		{name: "reject unsupported units", value: "rect(0, 1vw, 10, 0)"},
		{name: "reject missing component", value: "rect(0, 10, 0)"},
		{name: "reject extra component", value: "rect(0, 10, 10, 0, 1)"},
		{name: "reject whitespace-only separators", value: "rect(0 10 10 0)"},
		{name: "reject non-finite values", value: "rect(0, 1e999, 10, 0)"},
		{name: "reject malformed function", value: "rect(0, 10, 10, 0"},
		{name: "reject unrelated keyword", value: "inherit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, auto, ok := parseSVG11ClipValue(tc.value)
			if auto != tc.wantAuto || ok != tc.wantValid {
				t.Fatalf("parseSVG11ClipValue(%q) = (auto=%v, ok=%v), want (auto=%v, ok=%v)",
					tc.value, auto, ok, tc.wantAuto, tc.wantValid)
			}
			if ok && !auto && got != tc.want {
				t.Fatalf("parseSVG11ClipValue(%q) = %#v, want %#v", tc.value, got, tc.want)
			}
		})
	}
}


// L1162: a singular transform collapses clip geometry to an empty region,
// while the clipped target remains isolated from following sibling paints.
func TestClipPathSingularDescendantTransformProducesEmptyClipAndPreservesSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="12" viewBox="0 0 30 12">
		<defs>
			<clipPath id="collapsed">
				<rect width="10" height="10" transform="scale(0 1)"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="red" clip-path="url(#collapsed)"/>
		<rect x="20" width="10" height="12" fill="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(singular ClipPath descendant): %v", err)
	}
	if got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA); got.A != 0 {
		t.Fatalf("singular clip geometry should produce an empty clip, got target pixel %#v", got)
	}
	if got := color.NRGBAModel.Convert(img.At(25, 5)).(color.NRGBA); got.B < 200 || got.A < 200 {
		t.Fatalf("sibling paint should remain visible after empty clip, got %#v", got)
	}
}

// L1162: an invertible but highly anisotropic clip transform must preserve
// its finite narrow-axis mapping and must not contaminate sibling painting.
func TestClipPathNearSingularAnisotropicTransformPreservesClipAndSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="12" viewBox="0 0 30 12">
		<defs>
			<clipPath id="narrow">
				<rect width="10000000" height="10" transform="scale(0.000001 1)"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="red" clip-path="url(#narrow)"/>
		<rect x="20" width="10" height="12" fill="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(near-singular ClipPath descendant): %v", err)
	}
	if got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA); got.R < 200 || got.A < 200 {
		t.Fatalf("near-singular clip should preserve its mapped interior, got %#v", got)
	}
	if got := color.NRGBAModel.Convert(img.At(15, 5)).(color.NRGBA); got.A != 0 {
		t.Fatalf("near-singular clip should exclude pixels beyond its mapped edge, got %#v", got)
	}
	if got := color.NRGBAModel.Convert(img.At(25, 5)).(color.NRGBA); got.B < 200 || got.A < 200 {
		t.Fatalf("sibling paint should remain isolated and visible, got %#v", got)
	}
}


// L1163: finite endpoints whose difference is not representable must not
// be converted into a non-finite objectBoundingBox transform during clipping.
func TestClipPathObjectBoundingBoxRejectsUnrepresentableGeometrySpan(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0  0 20 12">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath>
		</defs>
		<path d="M-1e308 0 L1e308 0 L1e308 10 L-1e308 10 Z" fill="red" clip-path="url(#half)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 20, Height: 12})
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("Render(unrepresentable objectBoundingBox span) error = %v, want ErrUnsupportedTransform", err)
	}
}


// L1164: a very large but representable objectBoundingBox span must remain
// usable when the root viewBox maps it into a small device viewport.
func TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="1e150 0 1e140 12">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath>
		</defs>
		<path d="M1e150 0 L1.0000000001e150 0 L1.0000000001e150 10 L1e150 10 Z" fill="red" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render(large representable objectBoundingBox span): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 5)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(15, 5)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("large representable clip interior should remain painted, got %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("large representable clip should exclude the right half, got %#v", outside)
	}
}


// L1166: degenerate objectBoundingBox reference geometry must fail closed.
func TestClipPathObjectBoundingBoxDegenerateTargetBoundsFailClosed(t *testing.T) {
	cases := []struct {
		name string
		source string
		probe [2]int
	}{
		{
			name: "zero-width vertical line",
			source: `<line x1="10" y1="2" x2="10" y2="18" stroke="red" stroke-width="6" clip-path="url(#unit)"/>`,
			probe: [2]int{10, 10},
		},
		{
			name: "zero-height horizontal line",
			source: `<line x1="2" y1="10" x2="18" y2="10" stroke="blue" stroke-width="6" clip-path="url(#unit)"/>`,
			probe: [2]int{10, 10},
		},
		{
			name: "zero-width rectangle",
			source: `<rect x="10" y="2" width="0" height="16" fill="green" stroke="green" stroke-width="6" clip-path="url(#unit)"/>`,
			probe: [2]int{10, 10},
		},
		{
			name: "zero-height rectangle",
			source: `<rect x="2" y="10" width="16" height="0" fill="purple" stroke="purple" stroke-width="6" clip-path="url(#unit)"/>`,
			probe: [2]int{10, 10},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
				<defs><clipPath id="unit" clipPathUnits="objectBoundingBox"><rect width="1" height="1"/></clipPath></defs>` + tc.source + `
				<rect x="1" y="1" width="2" height="2" fill="orange"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 20, 20
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v; degenerate object bounds should fail closed without non-finite transforms", err)
			}
			got := color.NRGBAModel.Convert(img.At(tc.probe[0], tc.probe[1])).(color.NRGBA)
			if got.A != 0 {
				t.Fatalf("degenerate objectBoundingBox target must not leak stroke/fill through clip: %#v", got)
			}
			unclippedSibling := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if unclippedSibling.R < 150 || unclippedSibling.A < 200 {
				t.Fatalf("following sibling must remain independently painted: %#v", unclippedSibling)
			}
		})
	}
}


// L1167: objectBoundingBox uses geometric bounds, not stroke-expanded bounds,
// and the mapping remains attached to the target through nested transforms.
func TestClipPathObjectBoundingBoxStrokeDoesNotExpandReferenceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" viewBox="0 0 48 32">
		<defs>
			<clipPath id="left-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<g transform="translate(4 3) scale(1.2 1.1)">
			<g transform="translate(2 1)">
				<rect x="10" y="8" width="20" height="12"
					fill="red" stroke="blue" stroke-width="8"
					clip-path="url(#left-half)"/>
			</g>
		</g>
		<rect x="1" y="1" width="2" height="2" fill="orange"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 32
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(stroked objectBoundingBox target): %v", err)
	}

	// The target's geometric local bounds are x=[10,30], y=[8,20].
	// Its first-half clip therefore ends at local x=20. The 8-unit stroke
	// extends beyond the geometry, but must not move the normalized clip edge.
	// Apply the two ancestor transforms: x'=4+1.2*(2+x), y'=3+1.1*(1+y).
	strokeOnlyLeft := color.NRGBAModel.Convert(img.At(17, 19)).(color.NRGBA)
	clippedInterior := color.NRGBAModel.Convert(img.At(22, 17)).(color.NRGBA)
	clippedRight := color.NRGBAModel.Convert(img.At(34, 17)).(color.NRGBA)
	if strokeOnlyLeft.A != 0 {
		t.Fatalf("stroke outside geometric object bounds must not enlarge objectBoundingBox clip: %#v", strokeOnlyLeft)
	}
	if clippedInterior.A < 200 || clippedInterior.R < 180 {
		t.Fatalf("geometric first half should retain filled target pixels: %#v", clippedInterior)
	}
	if clippedRight.A != 0 {
		t.Fatalf("geometric second half must remain clipped after nested transforms: %#v", clippedRight)
	}

	// A following sibling must not inherit the target's clip or transforms.
	sibling := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if sibling.R < 150 || sibling.A < 200 {
		t.Fatalf("following sibling should render independently: %#v", sibling)
	}
}


// L1168: objectBoundingBox clipping resolves against complete group and use
// instance geometry, including the use element's x/y placement.
func TestClipPathObjectBoundingBoxNestedGroupAndUseBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="28" viewBox="0 0 64 28">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<rect id="shape" x="0" y="0" width="16" height="16" fill="blue"/>
		</defs>
		<g transform="translate(4 4)" clip-path="url(#half)">
			<rect x="0" y="0" width="16" height="16" fill="red"/>
			<rect x="20" y="0" width="4" height="4" fill="green"/>
		</g>
		<use href="#shape" x="36" y="4" clip-path="url(#half)"/>
		<rect x="1" y="1" width="2" height="2" fill="orange"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 64, 28
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested group/use objectBoundingBox clips): %v", err)
	}
	checks := []struct {
		name string
		x, y int
		wantPaint bool
		want color.NRGBA
	}{
		{name:"group clipped interior", x:8, y:10, wantPaint:true, want:color.NRGBA{R:255, A:255}},
		{name:"group clipped exterior", x:17, y:10, wantPaint:false},
		{name:"group sibling inside group bounds", x:25, y:5, wantPaint:false},
		{name:"use instance clipped interior", x:40, y:10, wantPaint:true, want:color.NRGBA{B:255, A:255}},
		{name:"use instance clipped exterior", x:49, y:10, wantPaint:false},
		{name:"unclipped document sibling", x:2, y:2, wantPaint:true, want:color.NRGBA{R:255, G:165, A:255}},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
			if tc.wantPaint {
				if got.A < 200 {
					t.Fatalf("expected painted pixel at (%d,%d), got %#v", tc.x, tc.y, got)
				}
				if tc.name == "group clipped interior" && got.R < 200 {
					t.Fatalf("expected red group interior, got %#v", got)
				}
				if tc.name == "use instance clipped interior" && got.B < 200 {
					t.Fatalf("expected blue use interior, got %#v", got)
				}
				if tc.name == "unclipped document sibling" && (got.R < 150 || got.G < 80) {
					t.Fatalf("expected orange sibling, got %#v", got)
				}
			} else if got.A != 0 {
				t.Fatalf("expected clipped/transparent pixel at (%d,%d), got %#v", tc.x, tc.y, got)
			}
		})
	}
}


// L1169: temporary mask surfaces must respect the shared pixel budget and
// release reservations exactly once on both successful and rejected paths.
func TestClipTemporarySurfaceBudgetReservationLifecycle(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	release, err := budget.reservePixels(12)
	if err != nil {
		t.Fatalf("reservePixels(12): %v", err)
	}
	if budget.usedPixels != 12 {
		t.Fatalf("usedPixels after reservation = %d, want 12", budget.usedPixels)
	}
	release()
	release() // release callbacks are intentionally idempotent.
	if budget.usedPixels != 0 {
		t.Fatalf("usedPixels after repeated release = %d, want 0", budget.usedPixels)
	}

	bounds := image.Rect(3, 5, 7, 8)
	layer, releaseLayer, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate(%v): %v", bounds, err)
	}
	if layer.Bounds() != bounds {
		t.Fatalf("allocated layer bounds = %v, want %v", layer.Bounds(), bounds)
	}
	if budget.usedPixels != 12 {
		t.Fatalf("usedPixels after layer allocation = %d, want 12", budget.usedPixels)
	}
	releaseLayer()
	if budget.usedPixels != 0 {
		t.Fatalf("usedPixels after layer release = %d, want 0", budget.usedPixels)
	}

	if _, _, err := budget.allocate(image.Rect(0, 0, int(maxTemporarySurfacePixels), 2)); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("oversized temporary layer error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("rejected allocation changed usedPixels to %d", budget.usedPixels)
	}

	if _, err := budget.reservePixels(-1); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("negative reservation error = %v, want ErrTemporaryPixelLimit", err)
	}
}


// L1170: inverse device-coordinate mapping remains finite for large positive
// and negative translations when the destination probes stay viewport-bounded.
func TestClipAffineInverseExtremeTranslatedDeviceCoordinates(t *testing.T) {
	cases := []struct {
		name string
		m matrix
		px, py float64
		wantX, wantY float64
	}{
		{
			name: "large positive origin with rotation and anisotropic scale",
			m: matrix{a: 0, b: 2e140, c: -3e140, d: 0, e: 1e150, f: 1e150},
			px: 1e150 - 1.5e140, py: 1e150 + 1e140,
			wantX: 0.5, wantY: 0.5,
		},
		{
			name: "large negative origin with shear",
			m: matrix{a: 2e140, b: 1e140, c: 5e139, d: 3e140, e: -1e150, f: -1e150},
			px: -1e150 + 1.25e140, py: -1e150 + 2e140,
			wantX: 0.5, wantY: 0.5,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, ok := newAffineInverse(tc.m)
			if !ok {
				t.Fatal("newAffineInverse rejected finite nonsingular transform")
			}
			x, y, valid := inv.point(tc.m, tc.px, tc.py)
			if !valid || math.Abs(x-tc.wantX) > 2e-6 || math.Abs(y-tc.wantY) > 2e-6 {
				t.Fatalf("inverse point = (%g,%g), valid=%v; want (%g,%g)", x, y, valid, tc.wantX, tc.wantY)
			}
			if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
				t.Fatalf("inverse mapping produced non-finite coordinates: (%g,%g)", x, y)
			}
		})
	}
}


// L1171: nested clip allocation failure must unwind every already allocated
// intermediate surface and every active clip reference before a retry.
func TestNestedClipTemporarySurfaceBudgetFailureRestoresState(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
			"clip-path": "url(#outer)",
		},
	}
	inner := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	outer := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"clip-path": "url(#inner)",
			},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 2,
	}

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested clip render error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-2 {
		t.Fatalf("temporary pixels after failed nested allocation = %d, want baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-2)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("clip reference state leaked after allocation failure: %#v", clipStack)
	}

	// Remove the synthetic pressure and retry with the exact same tree and
	// recursion state. The render must not inherit stale reservations/markers.
	budget.usedPixels = 0
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("nested clip retry after allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after successful retry: %d", budget.usedPixels)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("clip reference state leaked after successful retry: %#v", clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful retry did not composite the clipped target")
	}
}


// L1172: huge user-space origins must remain bounded by the ordinary output
// viewport throughout a complete clip render, including unrelated siblings.
func TestClipExtremeViewBoxCoordinatesStayWithinViewportSurface(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="1e150 1e150 2e140 1e140">
		<defs>
			<clipPath id="left-half">
				<rect x="1e150" y="1e150" width="1e140" height="1e140"/>
			</clipPath>
		</defs>
		<rect x="1e150" y="1e150" width="2e140" height="1e140"
			fill="red" clip-path="url(#left-half)"/>
		<rect x="1e150" y="1.05e150" width="2e140" height="5e139" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse extreme-coordinate SVG: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render bounded extreme-coordinate clip fixture: %v", err)
	}
	redInside := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
	redOutside := color.NRGBAModel.Convert(dst.At(6, 1)).(color.NRGBA)
	greenSibling := color.NRGBAModel.Convert(dst.At(6, 3)).(color.NRGBA)
	if redInside.R < 200 || redInside.A < 200 {
		t.Fatalf("left clip region should remain red: %#v", redInside)
	}
	if redOutside.A != 0 {
		t.Fatalf("right half of clipped target should remain transparent: %#v", redOutside)
	}
	if greenSibling.G < 100 || greenSibling.A < 200 {
		t.Fatalf("unclipped sibling should render inside ordinary viewport: %#v", greenSibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after bounded render: %d", budget.usedPixels)
	}
}


// L1173: cyclic nested clip references fail closed without poisoning a later
// sibling that reuses the same outer clip definition.
func TestNestedClipReferenceCycleDoesNotLeakIntoSiblingReuse(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "1", "fill": "blue",
			"clip-path": "url(#outer)",
		},
	}
	outer := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "1",
				"clip-path": "url(#inner)",
			},
		}},
	}
	cyclicInner := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "1",
				"clip-path": "url(#outer)",
			},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": cyclicInner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("cyclic nested clip should fail closed without aborting traversal: %v", err)
	}
	if got := dst.RGBAAt(1, 0).A; got != 0 {
		t.Fatalf("cyclic nested clip should not paint target pixels, alpha=%d", got)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("cyclic clip reference markers leaked: %#v", clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after cyclic clip: %d", budget.usedPixels)
	}

	// Repair only the inner definition and reuse the same outer reference on
	// the same target, mirroring a later sibling in the same render traversal.
	ids["inner"] = &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "4", "height": "1"},
		}},
	}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("valid sibling reuse after cyclic reference: %v", err)
	}
	if got := dst.RGBAAt(1, 0).B; got < 200 {
		t.Fatalf("valid sibling reuse should paint through repaired clip, blue=%d", got)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("clip reference markers leaked after sibling reuse: %#v", clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after sibling reuse: %d", budget.usedPixels)
	}
}


// L1174: negative extreme origins and mixed-sign transforms remain bounded
// by the ordinary viewport while both target and clipPath transforms apply.
func TestClipNegativeExtremeViewBoxWithMixedSignTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="-1e150 -1e150 2e140 1e140">
		<defs>
			<clipPath id="shifted-half" transform="translate(-1e139 0)">
				<rect x="-1e150" y="-1e150" width="1e140" height="1e140"/>
			</clipPath>
		</defs>
		<rect x="-1e150" y="-1e150" width="2e140" height="1e140"
			transform="translate(2e139 1e139)" fill="red" clip-path="url(#shifted-half)"/>
		<rect x="-1e150" y="-9.9995e149" width="2e140" height="5e139" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse negative extreme-coordinate SVG: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render negative extreme-coordinate clip fixture: %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(2, 0)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(dst.At(6, 0)).(color.NRGBA)
	sibling := color.NRGBAModel.Convert(dst.At(6, 3)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("mixed-sign transformed clip interior should be red: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside mixed-sign transformed clip should remain transparent: %#v", outside)
	}
	if sibling.G < 100 || sibling.A < 200 {
		t.Fatalf("negative-origin unclipped sibling should remain visible: %#v", sibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after negative-origin render: %d", budget.usedPixels)
	}
}


// L1175: the combined use/clip reference budget permits exactly the configured
// maximum number of active scopes and rejects the next scope without leaks.
func TestClipCombinedReferenceDepthExactBoundary(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "1", "fill": "red",
			"clip-path": "url(#outer)",
		},
	}
	outer := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "2", "height": "1"},
		}},
	}
	ids := map[string]*svgNode{"outer": outer}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	for i := 0; i < 128; i++ {
		useStack[fmt.Sprintf("use-%d", i)] = true
	}
	for i := 0; i < 127; i++ {
		clipStack[fmt.Sprintf("clip-%d", i)] = true
	}
	budget := &temporarySurfaceBudget{}

	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth-1 {
		t.Fatalf("seeded combined reference depth = %d, want %d", got, maxSVGReferenceDepth-1)
	}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("reference at exact maximum depth should render: %v", err)
	}
	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth-1 {
		t.Fatalf("combined reference depth after exact-boundary render = %d, want %d", got, maxSVGReferenceDepth-1)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained at exact reference boundary: %d", budget.usedPixels)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("exact-boundary clip did not paint its target")
	}

	// One additional active scope reaches the limit before entering the outer
	// clip. The next reference must be rejected deterministically.
	clipStack["clip-extra"] = true
	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth {
		t.Fatalf("combined reference depth before rejection = %d, want %d", got, maxSVGReferenceDepth)
	}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, clipStack, budget); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("reference beyond exact boundary error = %v, want ErrDocumentTooComplex", err)
	}
	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth {
		t.Fatalf("combined reference depth changed after rejection = %d, want %d", got, maxSVGReferenceDepth)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after over-depth rejection: %d", budget.usedPixels)
	}
	if clipStack["outer"] {
		t.Fatalf("outer clip marker leaked after over-depth rejection: %#v", clipStack)
	}
}


// L1176: exercise the combined reference-depth boundary through real nested
// <use> expansion followed by a descendant clip-path reference.
func TestNestedUseExpansionReachesCombinedClipReferenceBoundary(t *testing.T) {
	buildDocument := func(useCount int) string {
		var b strings.Builder
		b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><defs>`)
		for i := 0; i < useCount; i++ {
			fmt.Fprintf(&b, `<g id="u%d">`, i)
			if i+1 < useCount {
				fmt.Fprintf(&b, `<use href="#u%d"/>`, i+1)
			} else {
				b.WriteString(`<rect width="2" height="1" fill="red" clip-path="url(#c)"/>`)
			}
			b.WriteString(`</g>`)
		}
		b.WriteString(`<clipPath id="c"><rect width="2" height="1"/></clipPath></defs><use href="#u0"/></svg>`)
		return b.String()
	}

	for _, tc := range []struct {
		name string
		uses int
		wantErr error
	}{
		{name: "maximum combined depth accepted", uses: maxSVGReferenceDepth - 1},
		{name: "clip reference beyond maximum rejected", uses: maxSVGReferenceDepth},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(buildDocument(tc.uses)))
			if err != nil {
				t.Fatalf("parse nested-use boundary fixture: %v", err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
			budget := &temporarySurfaceBudget{}
			_, _, err = renderTreeWithBudget(root, dst, budget)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("nested-use boundary render error = %v, want %v", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatalf("nested-use exact maximum should render: %v", err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels retained after nested-use boundary case: %d", budget.usedPixels)
			}
			if tc.wantErr == nil {
				if got := dst.RGBAAt(0, 0).A; got == 0 {
					t.Fatal("maximum-depth nested-use clip did not paint")
				}
			}
		})
	}
}


// L1177: mixed-sign affine terms (shear plus translation) preserve the
// transformed clip intersection inside a small, bounded output surface.
func TestClipMixedSignShearTransformPixelIntersection(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs><clipPath id="half"><rect x="0" y="0" width="2" height="2"/></clipPath></defs>
		<g transform="matrix(1 0.5 -0.5 1 3 1)">
			<rect x="0" y="0" width="4" height="2" fill="red" clip-path="url(#half)"/>
		</g>
		<rect x="0" y="7" width="2" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse mixed-sign shear clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render mixed-sign shear clip fixture: %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(4, 2)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(dst.At(5, 2)).(color.NRGBA)
	sibling := color.NRGBAModel.Convert(dst.At(0, 7)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("pixel inside sheared clip intersection should be red: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("pixel outside sheared clip intersection should be transparent: %#v", outside)
	}
	if sibling.G < 100 || sibling.A < 200 {
		t.Fatalf("unclipped sibling should remain visible: %#v", sibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after sheared clip render: %d", budget.usedPixels)
	}
}


// L1178: separate <use> instances of one clipped definition must not share
// active clip-reference state or contaminate each other's rendered pixels.
func TestUseInstancesReuseClippedDefinitionWithoutCrossContamination(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="1" viewBox="0 0 6 1">
		<defs>
			<clipPath id="left-half"><rect x="0" y="0" width="1" height="1"/></clipPath>
			<g id="clipped-shape"><rect x="0" y="0" width="2" height="1" fill="blue" clip-path="url(#left-half)"/></g>
		</defs>
		<use href="#clipped-shape" x="0"/>
		<use href="#clipped-shape" x="4"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse repeated clipped-use fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 6, 1))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render repeated clipped-use fixture: %v", err)
	}
	for _, x := range []int{0, 4} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.B < 200 || got.A < 200 {
			t.Errorf("use instance at x=%d should paint its clipped interior blue: %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel x=%d should remain transparent outside both clipped instances: %#v", x, got)
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after repeated clipped-use instances: %d", budget.usedPixels)
	}
}


// L1179: nested use references inside independently clipped instance groups
// must retain per-instance transforms and clip state.
func TestNestedUseInsideClippedInstancesKeepsIndependentTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="2" viewBox="0 0 8 2">
		<defs>
			<clipPath id="clip-a"><rect x="0" y="0" width="1" height="1"/></clipPath>
			<clipPath id="clip-b"><rect x="0" y="0" width="1" height="1"/></clipPath>
			<g id="shape"><rect x="0" y="0" width="2" height="1" fill="blue"/></g>
			<g id="instance-a" clip-path="url(#clip-a)"><use href="#shape"/></g>
			<g id="instance-b" clip-path="url(#clip-b)"><use href="#shape"/></g>
		</defs>
		<use href="#instance-a" x="0"/>
		<use href="#instance-b" x="4"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested clipped-use instance fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 2))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render nested clipped-use instance fixture: %v", err)
	}
	for _, x := range []int{0, 4} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.B < 200 || got.A < 200 {
			t.Errorf("nested use instance at x=%d should be clipped blue: %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested use pixel x=%d should remain transparent: %#v", x, got)
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after nested clipped-use instances: %d", budget.usedPixels)
	}
}

// L1180: rotated user-space clip geometry with fractional translation must
// retain a predictable interior pixel and exclude distant viewport pixels.
func TestRotatedClipWithFractionalTranslationPixelEdges(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<clipPath id="rotated" transform="translate(3.25 2.25) rotate(45)">
				<rect x="0" y="0" width="2" height="2"/>
			</clipPath>
		</defs>
		<rect x="-2" y="-2" width="12" height="12" fill="red" clip-path="url(#rotated)"/>
		<rect x="7" y="7" width="1" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse rotated fractional clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render rotated fractional clip fixture: %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(3, 3)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
	sibling := color.NRGBAModel.Convert(dst.At(7, 7)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("pixel inside rotated clip should be red: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("pixel outside rotated clip should be transparent: %#v", outside)
	}
	if sibling.G < 100 || sibling.A < 200 {
		t.Fatalf("unclipped viewport sibling should remain green: %#v", sibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after rotated clip render: %d", budget.usedPixels)
	}
}


// L1181: nested use instances with different affine transforms, including a
// reflection, must preserve their independent local clip geometries.
func TestNestedClippedUseInstancesWithDistinctAffineTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="2" viewBox="0 0 8 2">
		<defs>
			<clipPath id="clip-a"><rect x="0" y="0" width="1" height="1"/></clipPath>
			<clipPath id="clip-b"><rect x="0" y="0" width="1" height="1"/></clipPath>
			<g id="shape"><rect x="0" y="0" width="2" height="1" fill="purple"/></g>
			<g id="instance-a" transform="translate(1 0)" clip-path="url(#clip-a)"><use href="#shape"/></g>
			<g id="instance-b" transform="translate(6 0) scale(-1 1)" clip-path="url(#clip-b)"><use href="#shape"/></g>
		</defs>
		<use href="#instance-a"/>
		<use href="#instance-b"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse distinct affine clipped-use fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 2))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render distinct affine clipped-use fixture: %v", err)
	}
	for _, x := range []int{1, 5} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.R < 100 || got.B < 100 || got.A < 200 {
			t.Errorf("transformed clipped instance at x=%d should be purple: %#v", x, got)
		}
	}
	for _, x := range []int{0, 2, 3, 4, 6, 7} {
		got := color.NRGBAModel.Convert(dst.At(x, 0)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel x=%d should remain transparent outside transformed clips: %#v", x, got)
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after transformed clipped-use instances: %d", budget.usedPixels)
	}
}


// L1182: fractional clip bounds that coincide with destination pixel centers
// use the half-open geometry interval consistently.
func TestFractionalClipBoundsAtPixelCenterEdges(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0.25 0.25 8 8">
		<defs>
			<clipPath id="fractional" clipPathUnits="userSpaceOnUse">
				<rect x="2.5" y="2.5" width="1" height="1"/>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="red" clip-path="url(#fractional)"/>
		<rect x="7" y="7" width="1" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse fractional clip-boundary fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render fractional clip-boundary fixture: %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
	rightEdge := color.NRGBAModel.Convert(dst.At(3, 2)).(color.NRGBA)
	bottomEdge := color.NRGBAModel.Convert(dst.At(2, 3)).(color.NRGBA)
	sibling := color.NRGBAModel.Convert(dst.At(7, 7)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("pixel center on inclusive fractional lower bounds should be red: %#v", inside)
	}
	if rightEdge.A != 0 || bottomEdge.A != 0 {
		t.Fatalf("pixel centers on exclusive fractional upper bounds should be transparent: right=%#v bottom=%#v", rightEdge, bottomEdge)
	}
	if sibling.G < 100 || sibling.A < 200 {
		t.Fatalf("unclipped sibling should remain visible: %#v", sibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after fractional clip-boundary render: %d", budget.usedPixels)
	}
}

// L1183: subpixel movement of each clip edge across a destination pixel center
// changes geometric inclusion at the half-open boundary without relying on AA.
func TestClipEdgesStraddlingPixelCentersBySubpixelOffsets(t *testing.T) {
	cases := []struct {
		name string
		x, width float64
		wantPaint bool
	}{
		{name: "lower edge just before center", x: 2.49, width: 1.5, wantPaint: true},
		{name: "lower edge just after center", x: 2.51, width: 1.5, wantPaint: false},
		{name: "upper edge just before center", x: 1, width: 1.49, wantPaint: false},
		{name: "upper edge just after center", x: 1, width: 1.51, wantPaint: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs><clipPath id="edge"><rect x="%.2f" y="2" width="%.2f" height="1"/></clipPath></defs>
				<rect width="8" height="4" fill="red" clip-path="url(#edge)"/>
			</svg>`, tc.x, tc.width)
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parse subpixel edge fixture: %v", err) }
			dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("render subpixel edge fixture: %v", err) }
			got := color.NRGBAModel.Convert(dst.At(2, 2)).(color.NRGBA)
			if tc.wantPaint && (got.R < 200 || got.A < 200) { t.Errorf("pixel center should be included: %#v", got) }
			if !tc.wantPaint && got.A != 0 { t.Errorf("pixel center should be excluded: %#v", got) }
			if budget.usedPixels != 0 { t.Errorf("temporary pixels retained: %d", budget.usedPixels) }
		})
	}
}

// L1184: nested SVG viewport clipping and a transformed user-space clip
// intersect in device space even when the nested viewport has fractional origin.
func TestNestedFractionalViewportIntersectsTransformedClip(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<svg x="2.25" y="1.25" width="4" height="4" viewBox="0 0 2 2" overflow="hidden">
			<defs><clipPath id="local"><rect x="0" y="0" width="1" height="1"/></clipPath></defs>
			<rect x="-1" y="-1" width="4" height="4" fill="blue" transform="translate(0.25 0.25)" clip-path="url(#local)"/>
		</svg>
		<rect x="7" y="7" width="1" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parse nested fractional viewport fixture: %v", err) }
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("render nested fractional viewport fixture: %v", err) }
	inside := color.NRGBAModel.Convert(dst.At(3, 2)).(color.NRGBA)
	outsideViewport := color.NRGBAModel.Convert(dst.At(6, 2)).(color.NRGBA)
	sibling := color.NRGBAModel.Convert(dst.At(7, 7)).(color.NRGBA)
	if inside.B < 200 || inside.A < 200 { t.Fatalf("nested viewport/clip intersection interior should be blue: %#v", inside) }
	if outsideViewport.A != 0 { t.Fatalf("pixel beyond fractional nested viewport should be transparent: %#v", outsideViewport) }
	if sibling.G < 100 || sibling.A < 200 { t.Fatalf("outer sibling should remain visible: %#v", sibling) }
	if budget.usedPixels != 0 { t.Fatalf("temporary pixels retained after nested viewport clip: %d", budget.usedPixels) }
}

// L1185: a nested SVG viewport clips all four sides even when its child
// geometry and user-space clip both extend beyond the viewport.
func TestNestedViewportFractionalOriginClipsAllFourEdges(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<svg x="2.25" y="1.25" width="4" height="4" viewBox="0 0 2 2" overflow="hidden">
			<defs><clipPath id="wide"><rect x="-2" y="-2" width="6" height="6"/></clipPath></defs>
			<rect x="-2" y="-2" width="6" height="6" fill="blue" clip-path="url(#wide)"/>
		</svg>
		<rect x="7" y="7" width="1" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parse four-edge nested viewport fixture: %v", err) }
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("render four-edge nested viewport fixture: %v", err) }
	for _, p := range []image.Point{{2, 3}, {5, 3}, {4, 1}, {4, 5}} {
		got := color.NRGBAModel.Convert(dst.At(p.X, p.Y)).(color.NRGBA)
		if got.B < 200 || got.A < 200 { t.Errorf("viewport interior edge sample %v should be blue: %#v", p, got) }
	}
	for _, p := range []image.Point{{1, 3}, {6, 3}, {4, 0}, {4, 6}} {
		got := color.NRGBAModel.Convert(dst.At(p.X, p.Y)).(color.NRGBA)
		if got.A != 0 { t.Errorf("sample beyond viewport edge %v should be transparent: %#v", p, got) }
	}
	sibling := color.NRGBAModel.Convert(dst.At(7, 7)).(color.NRGBA)
	if sibling.G < 100 || sibling.A < 200 { t.Fatalf("outer sibling should remain visible: %#v", sibling) }
	if budget.usedPixels != 0 { t.Fatalf("temporary pixels retained after four-edge viewport clip: %d", budget.usedPixels) }
}

// L1186: a failed temporary allocation inside nested SVG viewport clipping
// must restore the caller's viewport context and shared pixel accounting.
func TestNestedViewportClipAllocationFailureRestoresBudgetContext(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<svg x="0.25" y="0.25" width="3" height="3" viewBox="0 0 3 3" overflow="hidden">
			<defs><clipPath id="local"><rect width="2" height="2"/></clipPath></defs>
			<rect width="3" height="3" fill="red" clip-path="url(#local)"/>
		</svg>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parse nested viewport allocation-failure fixture: %v", err) }
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 1,
		viewportWidth: 17, viewportHeight: 19,
		viewportOriginX: 23, viewportOriginY: 29,
	}
	_, _, err = renderTreeWithBudget(root, dst, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) { t.Fatalf("render error = %v, want ErrTemporaryPixelLimit", err) }
	if budget.usedPixels != maxTemporarySurfacePixels-1 { t.Fatalf("failed nested viewport render changed pixel baseline: %d", budget.usedPixels) }
	if budget.viewportWidth != 17 || budget.viewportHeight != 19 || budget.viewportOriginX != 23 || budget.viewportOriginY != 29 {
		t.Fatalf("caller viewport context leaked after failed nested render: width=%g height=%g origin=(%g,%g)", budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
	budget.usedPixels = 0
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("retry nested viewport clip after allocation failure: %v", err) }
	if budget.usedPixels != 0 { t.Fatalf("temporary pixels retained after successful retry: %d", budget.usedPixels) }
	if budget.viewportWidth != 17 || budget.viewportHeight != 19 || budget.viewportOriginX != 23 || budget.viewportOriginY != 29 { t.Fatalf("caller viewport context not restored after retry") }
}


// L1188: fail each allocation in the nested-viewport plus ClipPath pipeline.
// The nested SVG viewport owns the outer surface; its child ClipPath then
// allocates a target layer and a clip mask. Every failure boundary must unwind
// all earlier reservations without committing partial pixels to the destination.
func TestNestedViewportClipPathAllocationFailuresRestoreBudgetAndRetry(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<svg x="0.25" y="0.25" width="3" height="3" viewBox="0 0 3 3" overflow="hidden">
			<defs><clipPath id="local"><rect width="2" height="3"/></clipPath></defs>
			<rect width="3" height="3" fill="red" clip-path="url(#local)"/>
		</svg>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested viewport ClipPath allocation fixture: %v", err)
	}
	cases := []struct {
		name string
		used int64
	}{
		{name: "nested viewport surface", used: maxTemporarySurfacePixels - 1},
		{name: "ClipPath target surface", used: maxTemporarySurfacePixels - 16},
		{name: "ClipPath mask surface", used: maxTemporarySurfacePixels - 32},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			budget := &temporarySurfaceBudget{
				usedPixels: tc.used,
				viewportWidth: 17, viewportHeight: 19,
				viewportOriginX: 23, viewportOriginY: 29,
			}
			_, _, err := renderTreeWithBudget(root, dst, budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("render error = %v, want %v", err, ErrTemporaryPixelLimit)
			}
			if got := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA); got.A != 0 {
				t.Fatalf("failed nested viewport/clip render modified destination: %#v", got)
			}
			if budget.usedPixels != tc.used {
				t.Fatalf("failed render changed caller pixel baseline: got %d, want %d", budget.usedPixels, tc.used)
			}
			if budget.viewportWidth != 17 || budget.viewportHeight != 19 ||
				budget.viewportOriginX != 23 || budget.viewportOriginY != 29 {
				t.Fatalf("caller viewport context leaked: width=%g height=%g origin=(%g,%g)",
					budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
			}

			budget.usedPixels = 0
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("retry after %s allocation failure: %v", tc.name, err)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("successful retry retained temporary pixels: %d", budget.usedPixels)
			}
			if budget.viewportWidth != 17 || budget.viewportHeight != 19 ||
				budget.viewportOriginX != 23 || budget.viewportOriginY != 29 {
				t.Fatalf("caller viewport context not restored after retry")
			}
			inside := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
			outsideClip := color.NRGBAModel.Convert(dst.At(2, 1)).(color.NRGBA)
			outsideViewport := color.NRGBAModel.Convert(dst.At(3, 1)).(color.NRGBA)
			if inside.R < 200 || inside.A < 200 {
				t.Fatalf("successful retry did not paint nested clipped interior: %#v", inside)
			}
			if outsideClip.A != 0 {
				t.Fatalf("successful retry painted outside child ClipPath: %#v", outsideClip)
			}
			if outsideViewport.A != 0 {
				t.Fatalf("successful retry painted outside nested viewport: %#v", outsideViewport)
			}
		})
	}
}


// L1189: a referenced clip subtree may establish its own nested SVG viewport
// and invoke a second descendant clipPath. Both reference scopes must unwind
// independently so another target can reuse the outer definition.
func TestClipSubtreeNestedViewportAndDescendantClipReuse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2" viewBox="0 0 6 2">
		<defs>
			<clipPath id="inner">
				<rect x="1" y="0" width="2" height="1"/>
			</clipPath>
			<clipPath id="outer">
				<svg x="0" y="0" width="4" height="1" viewBox="0 0 4 1" overflow="hidden">
					<rect x="-1" y="0" width="6" height="1" clip-path="url(#inner)"/>
				</svg>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="6" height="1" fill="red" clip-path="url(#outer)"/>
		<rect x="0" y="1" width="6" height="1" fill="blue" clip-path="url(#outer)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested clip-subtree fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 6, 2))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render nested clip-subtree fixture: %v", err)
	}
	for _, tc := range []struct {
		point image.Point
		want  color.NRGBA
	}{
		{point: image.Pt(1, 0), want: color.NRGBA{R: 255, A: 255}},
		{point: image.Pt(2, 0), want: color.NRGBA{R: 255, A: 255}},
		{point: image.Pt(1, 1), want: color.NRGBA{B: 255, A: 255}},
		{point: image.Pt(2, 1), want: color.NRGBA{B: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(dst.At(tc.point.X, tc.point.Y)).(color.NRGBA)
		if got != tc.want {
			t.Errorf("nested viewport/descendant clip interior %v = %#v, want %#v", tc.point, got, tc.want)
		}
	}
	for _, point := range []image.Point{
		image.Pt(0, 0), image.Pt(3, 0), image.Pt(4, 0), image.Pt(5, 0),
		image.Pt(0, 1), image.Pt(3, 1), image.Pt(4, 1), image.Pt(5, 1),
	} {
		got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested clip subtree leaked outside descendant clip at %v: %#v", point, got)
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after nested clip subtree reuse: %d", budget.usedPixels)
	}
}


// L1190: exhausting the innermost descendant ClipPath mask allocation while
// the outer clip target/mask and nested SVG viewport surfaces are active must
// release every reservation and both active clip references before retry.
func TestNestedClipSubtreeAllocationFailureUnwindsAllReferences(t *testing.T) {
	stages := []struct {
		name string
		allocation int64
	}{
		{name: "outer target layer", allocation: 1},
		{name: "outer clip mask", allocation: 2},
		{name: "nested SVG viewport", allocation: 3},
		{name: "inner target layer", allocation: 4},
		{name: "inner clip mask", allocation: 5},
	}
	for _, stage := range stages {
		t.Run(stage.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			target := &svgNode{
				name: "rect",
				attrs: map[string]string{
					"width": "1", "height": "1", "fill": "red",
					"clip-path": "url(#outer)",
				},
			}
			inner := &svgNode{
				name: "clipPath",
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1"},
				}},
			}
			outer := &svgNode{
				name: "clipPath",
				children: []*svgNode{{
					name: "svg",
					attrs: map[string]string{
						"x": "0", "y": "0", "width": "1", "height": "1",
						"viewBox": "0 0 1 1", "overflow": "hidden",
					},
					children: []*svgNode{{
						name: "rect",
						attrs: map[string]string{
							"width": "1", "height": "1",
							"clip-path": "url(#inner)",
						},
					}},
				}},
			}
			ids := map[string]*svgNode{"outer": outer, "inner": inner}
			clipStack := make(map[string]bool)
			// Each surface is one pixel. Leave exactly enough room for all
			// allocations preceding the selected failure point.
			baseline := maxTemporarySurfacePixels - (stage.allocation - 1)
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				viewportWidth: 7, viewportHeight: 9,
				viewportOriginX: 11, viewportOriginY: 13,
			}

			err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("allocation error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.usedPixels != baseline {
				t.Fatalf("temporary pixels after allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
			}
			if clipStack["outer"] || clipStack["inner"] {
				t.Fatalf("active clip references leaked after allocation failure: %#v", clipStack)
			}
			if got := dst.RGBAAt(0, 0).A; got != 0 {
				t.Fatalf("failed nested clip render modified destination, alpha=%d", got)
			}
			if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
				budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
				t.Fatalf("caller viewport context changed after allocation failure: %#v", budget)
			}

			// Retry the exact same tree after removing only synthetic pressure.
			budget.usedPixels = 0
			if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
				t.Fatalf("retry after %s allocation failure: %v", stage.name, err)
			}
			if got := dst.RGBAAt(0, 0); got.R < 200 || got.A < 200 {
				t.Fatalf("successful retry did not composite clipped red target: %#v", got)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels retained after successful retry: %d", budget.usedPixels)
			}
			if clipStack["outer"] || clipStack["inner"] {
				t.Fatalf("active clip references leaked after successful retry: %#v", clipStack)
			}
			if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
				budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
				t.Fatalf("caller viewport context changed after successful retry: %#v", budget)
			}
		})
	}
}

// L1192: affine transforms on a referenced ClipPath, a fractional nested
// viewport origin, and a transformed descendant clip must compose identically
// when the same outer clip definition is reused by separate target rows.
func TestNestedClipSubtreeFractionalViewportAndAffineReuse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<clipPath id="inner">
				<rect x="0.25" y="0.25" width="2.5" height="2"/>
			</clipPath>
			<clipPath id="outer" transform="translate(1.25 0.75) scale(1)">
				<svg x="0.25" y="0.25" width="4" height="3" viewBox="0 0 4 3" overflow="hidden">
					<rect x="-1" y="-1" width="6" height="5"
						transform="translate(0.5 0.5) scale(1.1)"
						clip-path="url(#inner)"/>
				</svg>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="10" height="4" fill="red" clip-path="url(#outer)"/>
		<rect x="0" y="5" width="10" height="4" fill="blue" clip-path="url(#outer)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse transformed nested clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 12, 10))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render transformed nested clip fixture: %v", err)
	}

	painted := 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 12; x++ {
			top := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
			bottom := color.NRGBAModel.Convert(dst.At(x, y+5)).(color.NRGBA)
			if top.A != bottom.A {
				t.Errorf("reused outer clip alpha differs at normalized pixel (%d,%d): top=%d bottom=%d", x, y, top.A, bottom.A)
			}
			if top.A != 0 {
				painted++
				if top.R < 200 || top.B != 0 {
					t.Errorf("first target has unexpected clipped color at (%d,%d): %#v", x, y, top)
				}
				if bottom.B < 200 || bottom.R != 0 {
					t.Errorf("second target has unexpected clipped color at (%d,%d): %#v", x, y+5, bottom)
				}
			}
		}
	}
	if painted == 0 {
		t.Fatal("combined affine/fractional nested clip produced no visible pixels")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after transformed nested clip reuse: %d", budget.usedPixels)
	}
}


// L1193: rotation and non-uniform scale must compose with a fractional nested
// viewport and descendant clip on every viewport edge. Reusing the definition
// for a second target must not leak transforms or clipping into an outer sibling.
func TestNestedClipSubtreeRotatedNonUniformScaleViewportEdgesAndSibling(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="16" viewBox="0 0 18 16">
		<defs>
			<clipPath id="descendant">
				<rect x="-1.5" y="-1.5" width="7" height="6"
					transform="rotate(-9 2 1.5)"/>
			</clipPath>
			<clipPath id="rotated-outer" transform="translate(2.25 2.25) rotate(11) scale(1.15 0.8)">
				<svg x="0.25" y="0.5" width="4" height="3"
					viewBox="0 0 4 3" overflow="hidden">
					<rect x="-3" y="-3" width="10" height="9"
						transform="rotate(7 2 1.5) scale(1.1 0.9)"
						clip-path="url(#descendant)"/>
				</svg>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="12" height="6" fill="red" clip-path="url(#rotated-outer)"/>
		<rect x="0" y="7" width="12" height="6" fill="blue" clip-path="url(#rotated-outer)"/>
		<rect x="15" y="13" width="2" height="2" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse rotated nested clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 18, 16))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render rotated nested clip fixture: %v", err)
	}

	painted := 0
	for y := 0; y < 6; y++ {
		for x := 0; x < 18; x++ {
			top := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
			bottom := color.NRGBAModel.Convert(dst.At(x, y+7)).(color.NRGBA)
			if top.A != bottom.A {
				t.Errorf("rotated/reused clip alpha differs at normalized pixel (%d,%d): top=%d bottom=%d", x, y, top.A, bottom.A)
			}
			if top.A == 0 {
				continue
			}
			painted++
			if top.R < 200 || top.B != 0 {
				t.Errorf("first transformed target has unexpected color at (%d,%d): %#v", x, y, top)
			}
			if bottom.B < 200 || bottom.R != 0 {
				t.Errorf("second transformed target has unexpected color at (%d,%d): %#v", x, y+7, bottom)
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated non-uniform nested clip produced no visible pixels")
	}

	// The viewport's four physical sides bound the nested clip subtree. The
	// broad child geometry must not paint in the surrounding outer canvas.
	for _, point := range []image.Point{
		image.Pt(0, 0), image.Pt(0, 5), image.Pt(10, 0), image.Pt(10, 5),
		image.Pt(0, 7), image.Pt(0, 12), image.Pt(10, 7), image.Pt(10, 12),
	} {
		got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("transformed nested clip escaped its viewport/clip bounds at %v: %#v", point, got)
		}
	}
	sibling := color.NRGBAModel.Convert(dst.At(15, 13)).(color.NRGBA)
	if sibling.G < 200 || sibling.A < 200 {
		t.Fatalf("unclipped outer sibling was affected by nested clip reuse: %#v", sibling)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after rotated nested clip reuse: %d", budget.usedPixels)
	}
}


// L1194: percentage nested viewport geometry is resolved against the
// containing viewport even when the nested SVG is rendered inside a reused,
// transformed ClipPath definition.
func TestNestedClipSubtreePercentageViewportGeometryAndReuse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<clipPath id="percentage-viewport" transform="translate(1 1)">
				<svg x="25%" y="25%" width="50%" height="50%"
					viewBox="0 0 4 3" overflow="hidden">
					<rect x="-10" y="-10" width="30" height="30"/>
				</svg>
			</clipPath>
		</defs>
		<rect x="0" y="0" width="10" height="8" fill="red"
			clip-path="url(#percentage-viewport)"/>
		<rect x="10" y="8" width="6" height="4" fill="blue"
			clip-path="url(#percentage-viewport)"/>
		<rect x="15" y="1" width="1" height="1" fill="green"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse percentage nested clip viewport: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, img, budget); err != nil {
		t.Fatalf("render percentage nested clip viewport: %v", err)
	}

	assertPaint := func(name string, point image.Point, want string) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		switch want {
		case "red":
			if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
				t.Errorf("%s at %v = %#v, want opaque red", name, point, got)
			}
		case "blue":
			if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
				t.Errorf("%s at %v = %#v, want opaque blue", name, point, got)
			}
		case "green":
			if got.G < 180 || got.R > 40 || got.B > 40 || got.A < 240 {
				t.Errorf("%s at %v = %#v, want opaque green", name, point, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at %v = %#v, want transparent", name, point, got)
			}
		}
	}

	// The containing viewport is 16×12: x/y resolve to (4,3), width/height
	// to (8,6), and the ClipPath transform moves the final region to
	// [5,13)×[4,10). Each disjoint target must retain its own paint.
	assertPaint("first target interior", image.Pt(7, 6), "red")
	assertPaint("first target left exterior", image.Pt(4, 6), "transparent")
	assertPaint("first target upper exterior", image.Pt(7, 3), "transparent")
	assertPaint("second target interior", image.Pt(11, 8), "blue")
	assertPaint("second target right exterior", image.Pt(13, 8), "transparent")
	assertPaint("second target lower exterior", image.Pt(11, 10), "transparent")
	assertPaint("unclipped sibling", image.Pt(15, 1), "green")
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after percentage nested clip reuse: %d", budget.usedPixels)
	}
}

// L1194: omitted nested SVG dimensions use the containing viewport, whereas
// an explicit zero dimension makes the nested viewport non-rendering.
func TestNestedClipSubtreeOmittedAndZeroViewportDimensions(t *testing.T) {
	t.Run("omitted dimensions use containing viewport", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
			<defs><clipPath id="auto-viewport">
				<svg viewBox="0 0 16 12">
					<rect x="-1" y="-1" width="18" height="14"/>
				</svg>
			</clipPath></defs>
			<rect width="16" height="12" fill="purple" clip-path="url(#auto-viewport)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 16, Height: 12})
		if err != nil {
			t.Fatalf("Render(omitted nested viewport dimensions): %v", err)
		}
		for _, point := range []image.Point{image.Pt(0, 0), image.Pt(8, 6), image.Pt(15, 11)} {
			got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
			if got.R < 100 || got.B < 100 || got.A < 240 {
				t.Errorf("omitted-dimension viewport pixel at %v = %#v, want opaque purple", point, got)
			}
		}
	})

	for _, dimensions := range []struct {
		name, attrs string
	}{
		{name: "zero width", attrs: `width="0" height="100%"`},
		{name: "zero height", attrs: `width="100%" height="0"`},
	} {
		t.Run(dimensions.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<defs><clipPath id="zero-viewport">
					<svg ` + dimensions.attrs + `>
						<rect width="16" height="12"/>
					</svg>
				</clipPath></defs>
				<rect width="16" height="12" fill="red" clip-path="url(#zero-viewport)"/>
				<rect x="14" y="10" width="2" height="2" fill="green"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 12})
			if err != nil {
				t.Fatalf("Render(%s): %v", dimensions.name, err)
			}
			for _, point := range []image.Point{image.Pt(2, 2), image.Pt(8, 6)} {
				got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("%s painted clipped target at %v: %#v", dimensions.name, point, got)
				}
			}
			sibling := color.NRGBAModel.Convert(img.At(14, 10)).(color.NRGBA)
			if sibling.G < 180 || sibling.A < 240 {
				t.Errorf("%s affected following sibling: %#v", dimensions.name, sibling)
			}
		})
	}
}


// L1195: nested SVG viewport percentages are resolved in the containing
// viewBox's user-space extent, then mapped through its non-zero origin and
// non-uniform viewport transform. The nested SVG's own viewBox establishes
// the descendant coordinate system independently.
func TestNestedClipSubtreePercentageViewportWithMappedParentViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"
		viewBox="10 20 8 6" preserveAspectRatio="none">
		<defs>
			<clipPath id="mapped-percentage-viewport" transform="translate(1 0)">
				<svg x="25%" y="25%" width="50%" height="50%"
					viewBox="100 200 4 3" overflow="hidden">
					<rect x="100" y="200" width="4" height="3"/>
				</svg>
			</clipPath>
		</defs>
		<rect x="10" y="20" width="8" height="6" fill="red"
			clip-path="url(#mapped-percentage-viewport)"/>
		<rect x="17.5" y="20" width=".5" height=".5" fill="green"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse mapped percentage nested clip viewport: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, img, budget); err != nil {
		t.Fatalf("render mapped percentage nested clip viewport: %v", err)
	}

	assert := func(name string, point image.Point, want string) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		switch want {
		case "red":
			if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
				t.Errorf("%s at %v = %#v, want opaque red", name, point, got)
			}
		case "green":
			if got.G < 180 || got.R > 40 || got.B > 40 || got.A < 240 {
				t.Errorf("%s at %v = %#v, want opaque green", name, point, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at %v = %#v, want transparent", name, point, got)
			}
		}
	}

	// Parent viewBox (10,20 8×6) maps non-uniformly to 16×12.
	// Nested x/y are 25% of the parent extent => (12,21.5);
	// nested size is 50% => 4×3 user units. Its own viewBox maps
	// the full child rect to that viewport. The clip transform adds
	// one parent user unit in x, yielding device bounds [6,14)×[3,9).
	assert("nested viewport interior", image.Pt(8, 5), "red")
	assert("left edge exterior", image.Pt(5, 5), "transparent")
	assert("right edge exterior", image.Pt(14, 5), "transparent")
	assert("top edge exterior", image.Pt(8, 2), "transparent")
	assert("bottom edge exterior", image.Pt(8, 9), "transparent")
	assert("unclipped sibling", image.Pt(15, 1), "green")
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after mapped percentage nested clip: %d", budget.usedPixels)
	}
}


// L1196: invalid, non-finite, and negative nested viewport dimensions must
// fall back without corrupting the containing clip or following siblings.
func TestNestedClipSubtreeInvalidAndNegativeViewportDimensions(t *testing.T) {
	for _, tc := range []struct {
		name, width, height string
	}{
		{name: "negative width", width: "-2", height: "100%"},
		{name: "negative calc width", width: "calc(-1px)", height: "100%"},
		{name: "negative height", width: "100%", height: "-3"},
		{name: "invalid width", width: "not-a-length", height: "100%"},
		{name: "nan width", width: "NaN", height: "100%"},
		{name: "infinite width", width: "Infinity", height: "100%"},
		{name: "invalid height", width: "100%", height: "not-a-length"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<defs><clipPath id="invalid-viewport">
					<svg x="0" y="0" width="` + tc.width + `" height="` + tc.height + `"
						viewBox="0 0 16 12" overflow="hidden">
						<rect width="16" height="12"/>
					</svg>
				</clipPath></defs>
				<rect width="16" height="12" fill="red" clip-path="url(#invalid-viewport)"/>
				<rect x="14" y="10" width="2" height="2" fill="green"/>
			</svg>`)
			root, err := parseSVG(strings.NewReader(string(src)))
			if err != nil {
				t.Fatalf("parse %s: %v", tc.name, err)
			}
			img := image.NewRGBA(image.Rect(0, 0, 16, 12))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, img, budget); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			for _, point := range []image.Point{image.Pt(1, 1), image.Pt(8, 6), image.Pt(13, 9)} {
				got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
				if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
					t.Errorf("%s fallback viewport pixel at %v = %#v, want opaque red", tc.name, point, got)
				}
			}
			sibling := color.NRGBAModel.Convert(img.At(14, 10)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 40 || sibling.B > 40 || sibling.A < 240 {
				t.Errorf("%s changed following sibling: %#v", tc.name, sibling)
			}
			if budget.usedPixels != 0 {
				t.Errorf("%s retained temporary pixels: %d", tc.name, budget.usedPixels)
			}
		})
	}
}


// L1197: successful repeated use of a nested clip subtree must unwind only
// the references it owns and restore the caller's viewport context each time.
func TestNestedClipSubtreeReuseRestoresCallerReferenceAndViewportState(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	targets := []*svgNode{
		{name: "rect", attrs: map[string]string{
			"width": "2", "height": "1", "fill": "red", "clip-path": "url(#outer)",
		}},
		{name: "rect", attrs: map[string]string{
			"width": "2", "height": "1", "fill": "blue", "clip-path": "url(#outer)",
		}},
	}
	inner := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	outer := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "svg",
			attrs: map[string]string{
				"x": "0", "y": "0", "width": "1", "height": "1",
				"viewBox": "0 0 1 1", "overflow": "hidden",
			},
			children: []*svgNode{{
				name: "rect",
				attrs: map[string]string{
					"width": "1", "height": "1", "clip-path": "url(#inner)",
				},
			}},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := map[string]bool{"caller-owned-reference": true}
	budget := &temporarySurfaceBudget{
		viewportWidth: 17, viewportHeight: 19,
		viewportOriginX: 23, viewportOriginY: 29,
	}
	for i, target := range targets {
		transform := identity()
		transform.e = 0
		transform.f = float64(i)
		if err := renderNode(dst, target, svgStyle{}, transform, nil, nil, ids, nil, clipStack, budget); err != nil {
			t.Fatalf("render target %d using reused nested clip subtree: %v", i, err)
		}
		if !clipStack["caller-owned-reference"] || clipStack["outer"] || clipStack["inner"] {
			t.Fatalf("target %d changed caller/temporary clip references: %#v", i, clipStack)
		}
		if budget.viewportWidth != 17 || budget.viewportHeight != 19 ||
			budget.viewportOriginX != 23 || budget.viewportOriginY != 29 {
			t.Fatalf("target %d changed caller viewport context: %#v", i, budget)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("target %d retained temporary pixels: %d", i, budget.usedPixels)
		}
	}
	for i, want := range []color.NRGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
		got := color.NRGBAModel.Convert(dst.At(0, i)).(color.NRGBA)
		if got != want {
			t.Errorf("reused nested clip target row %d = %#v, want %#v", i, got, want)
		}
	}
	if got := color.NRGBAModel.Convert(dst.At(1, 0)).(color.NRGBA); got.A != 0 {
		t.Errorf("nested clip leaked beyond viewport: %#v", got)
	}
}


// L1198: nested viewport geometry attributes and CSS geometry properties
// must resolve custom properties in the declaring element's environment;
// invalid-at-computed-value-time values use the viewport initial fallback.
func TestNestedClipSubtreeViewportCustomPropertiesAndInvalidComputedValues(t *testing.T) {
	for _, tc := range []struct {
		name, rootStyle, nestedStyle, x, width, height string
		wantLeft, wantRight int
	}{
		{
			name: "inherited custom properties",
			rootStyle: "--nested-x: 2px; --nested-width: 4px; --nested-height: 4px",
			x: "var(--nested-x)", width: "var(--nested-width)", height: "var(--nested-height)",
			wantLeft: 2, wantRight: 6,
		},
		{
			name: "local custom properties",
			nestedStyle: "--nested-x: 1px; --nested-width: 3px; --nested-height: 4px",
			x: "var(--nested-x)", width: "var(--nested-width)", height: "var(--nested-height)",
			wantLeft: 1, wantRight: 4,
		},
		{
			name: "missing width variable falls back to auto",
			x: "0", width: "var(--missing-width)", height: "100%",
			wantLeft: 0, wantRight: 8,
		},
		{
			name: "cyclic width variable falls back to auto",
			rootStyle: "--nested-a: var(--nested-b); --nested-b: var(--nested-a)",
			x: "0", width: "var(--nested-a)", height: "100%",
			wantLeft: 0, wantRight: 8,
		},
		{
			name: "missing x variable falls back to zero",
			x: "var(--missing-x)", width: "4px", height: "100%",
			wantLeft: 0, wantRight: 4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" style="` + tc.rootStyle + `">
				<defs><clipPath id="custom-viewport">
					<svg x="` + tc.x + `" y="0" width="` + tc.width + `" height="` + tc.height + `"
						style="` + tc.nestedStyle + `" viewBox="0 0 8 4" overflow="hidden">
						<rect width="8" height="4"/>
					</svg>
				</clipPath></defs>
				<rect width="8" height="4" fill="red" clip-path="url(#custom-viewport)"/>
				<rect x="7" y="3" width="1" height="1" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse %s: %v", tc.name, err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			for x := 0; x < 8; x++ {
				got := color.NRGBAModel.Convert(dst.At(x, 1)).(color.NRGBA)
				inside := x >= tc.wantLeft && x < tc.wantRight
				if inside && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
					t.Errorf("%s pixel x=%d = %#v, want opaque red", tc.name, x, got)
				}
				if !inside && got.A != 0 {
					t.Errorf("%s pixel x=%d = %#v, want transparent outside viewport", tc.name, x, got)
				}
			}
			sibling := color.NRGBAModel.Convert(dst.At(7, 3)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 40 || sibling.B > 40 || sibling.A < 240 {
				t.Errorf("%s changed following sibling: %#v", tc.name, sibling)
			}
			if budget.usedPixels != 0 {
				t.Errorf("%s retained temporary pixels: %d", tc.name, budget.usedPixels)
			}
		})
	}
}


// L1199: nested viewport overflow policy and an affine transform on the
// referenced ClipPath must remain stable when the same definition is reused.
func TestNestedClipSubtreeOverflowOverrideAndTransformedReuse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<clipPath id="hidden-viewport" transform="translate(1 0)">
				<svg x="0" y="0" width="2" height="2" viewBox="0 0 2 2" overflow="hidden">
					<rect width="4" height="2"/>
				</svg>
			</clipPath>
			<clipPath id="visible-viewport" transform="translate(1 0)">
				<svg x="0" y="0" width="2" height="2" viewBox="0 0 2 2" overflow="visible">
					<rect width="4" height="2"/>
				</svg>
			</clipPath>
		</defs>
		<rect y="0" width="8" height="2" fill="red" clip-path="url(#hidden-viewport)"/>
		<rect y="2" width="8" height="2" fill="blue" clip-path="url(#visible-viewport)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested viewport overflow fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render nested viewport overflow fixture: %v", err)
	}
	for _, tc := range []struct {
		point image.Point
		want  color.NRGBA
	}{
		{image.Pt(1, 0), color.NRGBA{R: 255, A: 255}},
		{image.Pt(2, 0), color.NRGBA{R: 255, A: 255}},
		{image.Pt(3, 0), color.NRGBA{}},
		{image.Pt(1, 2), color.NRGBA{B: 255, A: 255}},
		{image.Pt(2, 2), color.NRGBA{B: 255, A: 255}},
		{image.Pt(3, 2), color.NRGBA{B: 255, A: 255}},
		{image.Pt(4, 2), color.NRGBA{B: 255, A: 255}},
		{image.Pt(5, 2), color.NRGBA{}},
	} {
		got := color.NRGBAModel.Convert(dst.At(tc.point.X, tc.point.Y)).(color.NRGBA)
		if got != tc.want {
			t.Errorf("overflow/transformed clip pixel %v = %#v, want %#v", tc.point, got, tc.want)
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after transformed overflow clips: %d", budget.usedPixels)
	}
}


// L1200: percentage viewport geometry supplied through custom properties is
// resolved before the fractional ClipPath transform and remains reusable.
func TestNestedClipSubtreeCustomPropertyPercentagesWithFractionalTransform(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"
		style="--vp-x: 25%; --vp-y: 25%; --vp-width: 50%; --vp-height: 50%">
		<defs>
			<clipPath id="custom-percent" transform="translate(0.5 0.5)">
				<svg x="var(--vp-x)" y="var(--vp-y)"
					width="var(--vp-width)" height="var(--vp-height)"
					viewBox="0 0 4 4" overflow="hidden">
					<rect x="-2" y="-2" width="8" height="8"/>
				</svg>
			</clipPath>
		</defs>
		<rect width="8" height="4" fill="red" clip-path="url(#custom-percent)"/>
		<rect y="4" width="8" height="4" fill="blue" clip-path="url(#custom-percent)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse custom-property percentage viewport fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render custom-property percentage viewport fixture: %v", err)
	}
	painted := 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			top := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
			bottom := color.NRGBAModel.Convert(dst.At(x, y+4)).(color.NRGBA)
			if top.A != bottom.A {
				t.Errorf("reused percentage viewport alpha differs at (%d,%d): top=%d bottom=%d", x, y, top.A, bottom.A)
			}
			if top.A != 0 {
				painted++
				if top.R < 200 || top.B != 0 {
					t.Errorf("first target has unexpected color at (%d,%d): %#v", x, y, top)
				}
				if bottom.B < 200 || bottom.R != 0 {
					t.Errorf("second target has unexpected color at (%d,%d): %#v", x, y+4, bottom)
				}
			}
		}
	}
	if painted == 0 {
		t.Fatal("custom-property percentage viewport with fractional transform produced no visible pixels")
	}
	if got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA); got.A != 0 {
		t.Errorf("pixel outside transformed percentage viewport unexpectedly painted: %#v", got)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after custom-property percentage clip reuse: %d", budget.usedPixels)
	}
}


// L1201: inherited clip geometry must compose through multiple nested SVG
// viewports. Explicit overflow values on each viewport independently control
// whether its descendants may paint beyond that viewport.
func TestNestedClipSubtreeInheritedFillAndOverflowAcrossViewportLevels(t *testing.T) {
	for _, tc := range []struct {
		name, outerOverflow, innerOverflow string
		wantBeyondOuter, wantBeyondInner bool
	}{
		{name: "both hidden", outerOverflow: "hidden", innerOverflow: "hidden"},
		{name: "outer hidden inner visible", outerOverflow: "hidden", innerOverflow: "visible"},
		{name: "outer visible inner hidden", outerOverflow: "visible", innerOverflow: "hidden", wantBeyondOuter: true},
		{name: "both visible", outerOverflow: "visible", innerOverflow: "visible", wantBeyondOuter: true, wantBeyondInner: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8">
				<defs>
					<clipPath id="nested-geometry">
						<rect x="0" y="0" width="6" height="3"/>
					</clipPath>
					<clipPath id="nested-viewports">
						<g fill="white">
							<svg x="2" y="1" width="8" height="6" viewBox="0 0 4 3" overflow="` + tc.outerOverflow + `">
								<svg x="0" y="0" width="6" height="3" viewBox="0 0 4 3" overflow="` + tc.innerOverflow + `">
									<rect x="-1" y="0" width="7" height="3" clip-path="url(#nested-geometry)"/>
								</svg>
							</svg>
						</g>
					</clipPath>
				</defs>
				<rect width="24" height="8" fill="red" clip-path="url(#nested-viewports)"/>
				<rect x="22" y="0" width="2" height="8" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse nested viewport clip fixture: %v", err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 24, 8))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render nested viewport clip fixture: %v", err)
			}
			assertRed := func(x int, want bool) {
				t.Helper()
				got := color.NRGBAModel.Convert(dst.At(x, 2)).(color.NRGBA)
				if want && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
					t.Errorf("pixel x=%d = %#v, want opaque red", x, got)
				}
				if !want && got.A != 0 {
					t.Errorf("pixel x=%d = %#v, want transparent", x, got)
				}
			}
			assertRed(4, true)
			assertRed(11, tc.wantBeyondOuter)
			assertRed(15, tc.wantBeyondInner)
			assertRed(21, false)
			sibling := color.NRGBAModel.Convert(dst.At(23, 2)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 40 || sibling.B > 40 || sibling.A < 240 {
				t.Errorf("nested clip changed following sibling: %#v", sibling)
			}
			if budget.usedPixels != 0 {
				t.Errorf("nested viewport clip retained temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1202: percentage viewport geometry, non-zero viewBox origins, inherited
// paint properties, nested clips, and fractional transforms must compose in
// one coordinate chain without expanding the clip beyond its mapped bounds.
func TestNestedClipSubtreePercentagesInheritedClipAndNonZeroViewBox(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"
		viewBox="-4 6 8 6">
		<defs>
			<clipPath id="inner-half" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="-5" width="2" height="3"/>
			</clipPath>
			<clipPath id="outer-nested" transform="translate(0.25 0.25)">
				<g fill="white">
					<svg x="25%" y="25%" width="50%" height="50%"
						viewBox="10 -5 4 3" overflow="hidden">
						<rect x="10" y="-5" width="4" height="3"
							clip-path="url(#inner-half)"/>
					</svg>
				</g>
			</clipPath>
		</defs>
		<rect x="-4" y="6" width="8" height="6" fill="red"
			clip-path="url(#outer-nested)"/>
		<rect x="3" y="6" width="1" height="1" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested percentage/non-zero viewBox clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 16, 12))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render nested percentage/non-zero viewBox clip fixture: %v", err)
	}
	assertPixel := func(point image.Point, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
		if got != want {
			t.Errorf("pixel %v = %#v, want %#v", point, got, want)
		}
	}
	// The parent viewBox maps 8×6 user units to 16×12 device pixels.
	// The nested viewport is x=-2, y=7.5, width=4, height=3.
	// Its non-zero child viewBox maps the inner clip's left half to
	// device x=[4,8), while the outer fractional translation shifts
	// the painted clip by half a device pixel.
	assertPixel(image.Pt(5, 4), color.NRGBA{R: 255, A: 255})
	assertPixel(image.Pt(10, 4), color.NRGBA{})
	assertPixel(image.Pt(5, 10), color.NRGBA{})
	assertPixel(image.Pt(14, 1), color.NRGBA{G: 128, A: 255})
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after nested percentage/non-zero viewBox clip: %d", budget.usedPixels)
	}
}


// L1204: nested viewport preserveAspectRatio alignment changes the mapped
// clip geometry, while the viewport's overflow boundary remains independent.
func TestNestedClipViewportPreserveAspectRatioMapping(t *testing.T) {
	for _, tc := range []struct {
		name, preserve string
		wantAtThree bool
	}{
		{name: "meet centered letterbox", preserve: "xMidYMid meet"},
		{name: "none non-uniform", preserve: "none", wantAtThree: true},
		{name: "slice centered crop", preserve: "xMidYMid slice", wantAtThree: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs>
					<clipPath id="aspect-clip">
						<svg x="2" y="1" width="8" height="4"
							viewBox="0 0 4 4" preserveAspectRatio="` + tc.preserve + `"
							overflow="hidden">
							<rect x="0" y="0" width="2" height="4"/>
						</svg>
					</clipPath>
				</defs>
				<rect width="12" height="8" fill="red" clip-path="url(#aspect-clip)"/>
				<rect x="10" y="0" width="2" height="8" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse preserveAspectRatio clip fixture: %v", err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 12, 8))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render preserveAspectRatio clip fixture: %v", err)
			}
			assertRed := func(x, y int, want bool) {
				t.Helper()
				got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
				if want && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
				if !want && got.A != 0 {
					t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
			assertRed(3, 2, tc.wantAtThree)
			assertRed(5, 2, true)
			assertRed(7, 2, false)
			assertRed(5, 6, false)
			green := color.NRGBAModel.Convert(dst.At(11, 2)).(color.NRGBA)
			if green.G < 180 || green.R > 40 || green.B > 40 || green.A < 240 {
				t.Errorf("following sibling changed by nested aspect-ratio clip: %#v", green)
			}
			if budget.usedPixels != 0 {
				t.Errorf("preserveAspectRatio clip retained temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1205: all nine preserveAspectRatio meet alignments must position nested
// ClipPath geometry consistently on both horizontal and vertical letterbox axes.
func TestNestedClipViewportPreserveAspectRatioAllMeetAlignments(t *testing.T) {
	alignments := []struct {
		name string
		x, y int
	}{
		{name: "xMinYMin", x: 0, y: 0},
		{name: "xMidYMin", x: 1, y: 0},
		{name: "xMaxYMin", x: 2, y: 0},
		{name: "xMinYMid", x: 0, y: 1},
		{name: "xMidYMid", x: 1, y: 1},
		{name: "xMaxYMid", x: 2, y: 1},
		{name: "xMinYMax", x: 0, y: 2},
		{name: "xMidYMax", x: 1, y: 2},
		{name: "xMaxYMax", x: 2, y: 2},
	}
	for _, alignment := range alignments {
		t.Run(alignment.name, func(t *testing.T) {
			for _, axis := range []string{"horizontal", "vertical"} {
				t.Run(axis, func(t *testing.T) {
					viewportWidth, viewportHeight := 8, 4
					width, height := 2, 4
					probePoints := []image.Point{{3, 2}, {5, 2}, {7, 2}}
					wantIndex := alignment.x
					if axis == "vertical" {
						viewportWidth, viewportHeight = 4, 8
						width, height = 4, 2
						probePoints = []image.Point{{3, 2}, {3, 4}, {3, 6}}
						wantIndex = alignment.y
					}
					src := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
						<defs><clipPath id="aligned">
							<svg x="2" y="1" width="` + strconv.Itoa(viewportWidth) + `" height="` + strconv.Itoa(viewportHeight) + `"
								viewBox="0 0 4 4" preserveAspectRatio="` + alignment.name + ` meet" overflow="hidden">
								<rect x="0" y="0" width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `"/>
							</svg>
						</clipPath></defs>
						<rect width="12" height="12" fill="red" clip-path="url(#aligned)"/>
					</svg>`
					root, err := parseSVG(strings.NewReader(src))
					if err != nil {
						t.Fatalf("parse %s preserveAspectRatio fixture: %v", axis, err)
					}
					dst := image.NewRGBA(image.Rect(0, 0, 12, 12))
					budget := &temporarySurfaceBudget{}
					if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
						t.Fatalf("render %s preserveAspectRatio fixture: %v", axis, err)
					}
					for i, point := range probePoints {
						got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
						if i == wantIndex {
							if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
								t.Errorf("alignment %s %s pixel %v = %#v, want opaque red", alignment.name, axis, point, got)
							}
						} else if got.A != 0 {
							t.Errorf("alignment %s %s pixel %v = %#v, want letterbox transparency", alignment.name, axis, point, got)
						}
					}
					if budget.usedPixels != 0 {
						t.Errorf("alignment %s %s retained temporary pixels: %d", alignment.name, axis, budget.usedPixels)
					}
				})
			}
		})
	}
}


// L1206: slice alignment controls which portion of oversized nested viewBox
// content survives the viewport clip. Probe both crop axes independently.
func TestNestedClipViewportPreserveAspectRatioAllSliceAlignments(t *testing.T) {
	alignments := []struct {
		name string
		x, y int
	}{
		{name: "xMinYMin", x: 0, y: 0},
		{name: "xMidYMin", x: 1, y: 0},
		{name: "xMaxYMin", x: 2, y: 0},
		{name: "xMinYMid", x: 0, y: 1},
		{name: "xMidYMid", x: 1, y: 1},
		{name: "xMaxYMid", x: 2, y: 1},
		{name: "xMinYMax", x: 0, y: 2},
		{name: "xMidYMax", x: 1, y: 2},
		{name: "xMaxYMax", x: 2, y: 2},
	}
	for _, alignment := range alignments {
		t.Run(alignment.name, func(t *testing.T) {
			for _, axis := range []string{"vertical crop", "horizontal crop"} {
				t.Run(axis, func(t *testing.T) {
					viewportWidth, viewportHeight := 8, 4
					rectX, rectY, rectWidth, rectHeight := 0, 1, 4, 2
					probePoints := []image.Point{{4, 1}, {4, 2}, {4, 4}}
					cropAlignment := alignment.y
					if axis == "horizontal crop" {
						viewportWidth, viewportHeight = 4, 8
						rectX, rectY, rectWidth, rectHeight = 1, 0, 2, 4
						probePoints = []image.Point{{2, 4}, {3, 4}, {5, 4}}
						cropAlignment = alignment.x
					}
					want := [3]bool{}
					switch cropAlignment {
					case 0:
						want = [3]bool{false, false, true}
					case 1:
						want = [3]bool{true, true, true}
					case 2:
						want = [3]bool{true, true, false}
					}
					src := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
						<defs><clipPath id="slice-aligned">
							<svg x="2" y="1" width="` + strconv.Itoa(viewportWidth) + `" height="` + strconv.Itoa(viewportHeight) + `"
								viewBox="0 0 4 4" preserveAspectRatio="` + alignment.name + ` slice" overflow="hidden">
								<rect x="` + strconv.Itoa(rectX) + `" y="` + strconv.Itoa(rectY) + `"
									width="` + strconv.Itoa(rectWidth) + `" height="` + strconv.Itoa(rectHeight) + `"/>
							</svg>
						</clipPath></defs>
						<rect width="12" height="12" fill="red" clip-path="url(#slice-aligned)"/>
					</svg>`
					root, err := parseSVG(strings.NewReader(src))
					if err != nil {
						t.Fatalf("parse %s slice fixture: %v", axis, err)
					}
					dst := image.NewRGBA(image.Rect(0, 0, 12, 12))
					budget := &temporarySurfaceBudget{}
					if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
						t.Fatalf("render %s slice fixture: %v", axis, err)
					}
					for i, point := range probePoints {
						got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
						if want[i] && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
							t.Errorf("%s %s pixel %v = %#v, want opaque red", alignment.name, axis, point, got)
						}
						if !want[i] && got.A != 0 {
							t.Errorf("%s %s pixel %v = %#v, want cropped transparency", alignment.name, axis, point, got)
						}
					}
					if budget.usedPixels != 0 {
						t.Errorf("%s %s retained temporary pixels: %d", alignment.name, axis, budget.usedPixels)
					}
				})
			}
		})
	}
}


// L1207: preserveAspectRatio's parser accepts only the implemented SVG
// alignment/mode grammar. Keep defer explicitly rejected until its element-
// specific semantics are implemented rather than silently discarding it.
func TestNestedClipPreserveAspectRatioParserGrammar(t *testing.T) {
	valid := []struct {
		input, align, mode string
	}{
		{input: "", align: "xMidYMid", mode: "meet"},
		{input: "xMinYMin", align: "xMinYMin", mode: "meet"},
		{input: "xMaxYMax slice", align: "xMaxYMax", mode: "slice"},
		{input: "none", align: "none", mode: "meet"},
		{input: "none slice", align: "none", mode: "slice"},
		{input: "  xMidYMax   meet  ", align: "xMidYMax", mode: "meet"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.input, func(t *testing.T) {
			align, mode, err := parsePreserveAspectRatio(tc.input)
			if err != nil {
				t.Fatalf("parsePreserveAspectRatio(%q): %v", tc.input, err)
			}
			if align != tc.align || mode != tc.mode {
				t.Fatalf("parsePreserveAspectRatio(%q) = (%q,%q), want (%q,%q)", tc.input, align, mode, tc.align, tc.mode)
			}
		})
	}
	invalid := []string{
		"defer xMidYMid",
		"defer xMidYMid meet",
		"xMidYMid meet extra",
		"xMidYMid stretch",
		"none meet slice",
		"xmidymid meet",
		"xMinYMinSlice",
		"xBogusYMid meet",
	}
	for _, input := range invalid {
		t.Run("invalid/"+input, func(t *testing.T) {
			if _, _, err := parsePreserveAspectRatio(input); err == nil {
				t.Errorf("parsePreserveAspectRatio(%q) unexpectedly succeeded", input)
			}
		})
	}
}


// L1208: percentage viewport dimensions, non-zero viewBox origins,
// preserveAspectRatio mapping, descendant transforms, and a referenced child
// ClipPath must compose in the same nested clipping coordinate chain.
func TestNestedClipViewportPercentagesViewBoxPreserveAspectRatioAndTransformedDescendant(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
		viewBox="-8 4 12 8">
		<defs>
			<clipPath id="inner-half" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="-5" width="2" height="3"/>
			</clipPath>
			<clipPath id="outer-composed">
				<svg x="25%" y="25%" width="50%" height="50%"
					viewBox="10 -5 4 3" preserveAspectRatio="none" overflow="hidden">
					<g transform="translate(0.25 0.25)">
						<rect x="10" y="-5" width="4" height="3"
							clip-path="url(#inner-half)"/>
					</g>
				</svg>
			</clipPath>
		</defs>
		<rect x="-8" y="4" width="12" height="8" fill="red"
			clip-path="url(#outer-composed)"/>
		<rect x="3" y="6" width="1" height="2" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse composed percentage/viewBox/preserveAspectRatio clip fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render composed percentage/viewBox/preserveAspectRatio clip fixture: %v", err)
	}
	assertRed := func(x, y int, want bool) {
		t.Helper()
		got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
		if want && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
			t.Errorf("pixel (%d,%d) = %#v, want opaque red", x, y, got)
		}
		if !want && got.A != 0 {
			t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
		}
	}
	// Root viewBox scaling is 2x. The nested viewport is positioned at
	// (25%,25%) and sized to (50%,50%) of the root user-space viewport.
	// Its non-zero viewBox is mapped non-uniformly by preserveAspectRatio=none;
	// the child clip retains only its left half after the fractional transform.
	assertRed(8, 6, true)
	assertRed(11, 8, true)
	assertRed(14, 8, false)
	assertRed(8, 13, false)
	assertRed(5, 6, false)
	green := color.NRGBAModel.Convert(dst.At(23, 6)).(color.NRGBA)
	if green.G < 180 || green.R > 40 || green.B > 40 || green.A < 240 {
		t.Errorf("composed nested clip changed following sibling: %#v", green)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("composed nested clip retained temporary pixels: %d", budget.usedPixels)
	}
}


// L1209: meet and slice alignment must remain composed with percentage
// viewport geometry, non-zero viewBox origins, and a transformed child clip.
func TestNestedClipViewportPercentagesMeetSliceAndTransformedDescendant(t *testing.T) {
	for _, tc := range []struct {
		name, preserve string
	}{
		{name: "meet trailing horizontal", preserve: "xMaxYMin meet"},
		{name: "slice leading horizontal trailing vertical", preserve: "xMinYMax slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
				viewBox="-8 4 12 8">
				<defs>
					<clipPath id="inner-half" clipPathUnits="userSpaceOnUse">
						<rect x="10" y="-5" width="2" height="3"/>
					</clipPath>
					<clipPath id="outer-composed">
						<svg x="25%" y="25%" width="50%" height="50%"
							viewBox="10 -5 4 3" preserveAspectRatio="` + tc.preserve + `" overflow="hidden">
							<g transform="translate(0.25 0.25)">
								<rect x="10" y="-5" width="4" height="3"
									clip-path="url(#inner-half)"/>
							</g>
						</svg>
					</clipPath>
				</defs>
				<rect x="-8" y="4" width="12" height="8" fill="red"
					clip-path="url(#outer-composed)"/>
				<rect x="3" y="6" width="1" height="2" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse %s nested aspect-ratio clip fixture: %v", tc.preserve, err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render %s nested aspect-ratio clip fixture: %v", tc.preserve, err)
			}
			assertRed := func(x, y int, want bool) {
				t.Helper()
				got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
				if want && (got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240) {
					t.Errorf("%s pixel (%d,%d) = %#v, want opaque red", tc.preserve, x, y, got)
				}
				if !want && got.A != 0 {
					t.Errorf("%s pixel (%d,%d) = %#v, want transparent", tc.preserve, x, y, got)
				}
			}
			assertRed(10, 8, true)
			assertRed(15, 8, false)
			assertRed(10, 14, false)
			green := color.NRGBAModel.Convert(dst.At(23, 6)).(color.NRGBA)
			if green.G < 180 || green.R > 40 || green.B > 40 || green.A < 240 {
				t.Errorf("%s changed following sibling: %#v", tc.preserve, green)
			}
			if budget.usedPixels != 0 {
				t.Errorf("%s retained temporary pixels: %d", tc.preserve, budget.usedPixels)
			}
		})
	}
}


// L1210: CSS cascade and computed-value fallback for the SVG viewport property.
func TestNestedClipPreserveAspectRatioComputedCSSCascadeAndFallback(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
		<style>
			#sheet { preserveAspectRatio: xMaxYMin slice; }
			#important { preserveAspectRatio: xMinYMax meet !important; }
			#invalid { preserveAspectRatio: xMidYMax stretch; }
			#variable { --viewport-map: xMaxYMax slice; preserveAspectRatio: var(--viewport-map); }
			#parent { preserveAspectRatio: xMinYMax slice; }
		</style>
		<svg id="attribute" preserveAspectRatio="xMinYMax meet"/>
		<svg id="sheet" preserveAspectRatio="xMinYMin meet"/>
		<svg id="inline" preserveAspectRatio="xMinYMin meet" style="preserveAspectRatio: xMidYMax slice"/>
		<svg id="important" preserveAspectRatio="xMinYMin meet" style="preserveAspectRatio: xMaxYMin slice"/>
		<svg id="invalid" preserveAspectRatio="xMinYMin meet"/>
		<svg id="variable" preserveAspectRatio="xMinYMin meet"/>
		<svg id="parent"><svg id="inherited" style="preserveAspectRatio: inherit"/></svg>
		<svg id="unset" preserveAspectRatio="xMinYMax slice" style="preserveAspectRatio: unset"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse computed preserveAspectRatio fixture: %v", err)
	}
	byID := make(map[string]*svgNode)
	var visit func(*svgNode)
	visit = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { byID[id] = n }
		for _, child := range n.children { visit(child) }
	}
	visit(root)
	cases := []struct { id, want string }{
		{"attribute", "xMinYMax meet"},
		{"sheet", "xMaxYMin slice"},
		{"inline", "xMidYMax slice"},
		{"important", "xMinYMax meet"},
		// A malformed winning author declaration is invalid at computed-value
		// time; it must not expose the lower-priority presentation attribute.
		{"invalid", "xMidYMid meet"},
		{"variable", "xMaxYMax slice"},
		{"inherited", "xMinYMax slice"},
		{"unset", "xMidYMid meet"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			n := byID[tc.id]
			if n == nil { t.Fatalf("missing SVG node %q", tc.id) }
			got, err := computedPreserveAspectRatio(n)
			if err != nil { t.Fatalf("computedPreserveAspectRatio(%s): %v", tc.id, err) }
			if got != tc.want { t.Errorf("computedPreserveAspectRatio(%s) = %q, want %q", tc.id, got, tc.want) }
		})
	}
}


// L1211: computed CSS viewport mapping must affect the actual clip pixels.
func TestNestedClipPreserveAspectRatioComputedCSSChangesRenderedViewportMask(t *testing.T) {
	for _, tc := range []struct {
		name, style, attribute string
		insideX, outsideX int
	}{
		{name: "stylesheet alignment", style: "#nested { preserveAspectRatio: xMaxYMin meet; }", attribute: "xMinYMin meet", insideX: 13, outsideX: 3},
		{name: "custom property alignment", style: "#nested { --map: xMaxYMin meet; preserveAspectRatio: var(--map); }", attribute: "xMinYMin meet", insideX: 13, outsideX: 3},
		{name: "invalid winner uses initial alignment", style: "#nested { preserveAspectRatio: xMaxYMin stretch; }", attribute: "xMinYMin meet", insideX: 5, outsideX: 13},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 10 6">
				<style>` + tc.style + `</style>
				<defs>
					<clipPath id="viewport-clip">
						<svg id="nested" x="1" y="1" width="6" height="4"
							viewBox="0 0 4 4" preserveAspectRatio="` + tc.attribute + `">
							<rect width="4" height="4"/>
						</svg>
					</clipPath>
				</defs>
				<rect width="10" height="6" fill="red" clip-path="url(#viewport-clip)"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parse rendered computed-value fixture: %v", err) }
			dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render computed-value clip fixture: %v", err)
			}
			assertAlpha := func(x, y int, want bool) {
				t.Helper()
				got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
				if want && (got.R < 200 || got.A < 240) {
					t.Errorf("pixel (%d,%d) = %#v, want opaque clipped red", x, y, got)
				}
				if !want && got.A != 0 {
					t.Errorf("pixel (%d,%d) = %#v, want transparent outside computed viewport mask", x, y, got)
				}
			}
			assertAlpha(tc.insideX, 5, true)
			assertAlpha(tc.outsideX, 5, false)
			assertAlpha(3, 1, false)
			if budget.usedPixels != 0 {
				t.Errorf("computed-value clip retained temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1212: nested SVG overflow is independent of a descendant ClipPath under
// both meet and slice viewBox mappings.
func TestNestedClipViewportOverflowIndependentOfDescendantClip(t *testing.T) {
	for _, mapping := range []struct {
		name, preserve string
		sampleY int
	}{
		{name: "meet", preserve: "xMidYMid meet", sampleY: 4},
		{name: "slice", preserve: "xMidYMid slice", sampleY: 6},
	} {
		for _, overflow := range []string{"hidden", "visible"} {
			t.Run(mapping.name+"/"+overflow, func(t *testing.T) {
				src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 10 6">
					<defs>
						<clipPath id="inner" clipPathUnits="userSpaceOnUse">
							<rect x="0" y="0" width="6" height="4"/>
						</clipPath>
						<clipPath id="outer">
							<svg x="2" y="1" width="4" height="4" viewBox="0 0 8 4"
								preserveAspectRatio="` + mapping.preserve + `" overflow="` + overflow + `">
								<rect x="-4" y="0" width="16" height="4" clip-path="url(#inner)"/>
							</svg>
						</clipPath>
					</defs>
					<rect width="10" height="6" fill="red" clip-path="url(#outer)"/>
					<rect x="9" y="0" width="1" height="6" fill="green"/>
				</svg>`
				root, err := parseSVG(strings.NewReader(src))
				if err != nil {
					t.Fatalf("parse nested overflow/child-clip fixture: %v", err)
				}
				dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
				budget := &temporarySurfaceBudget{}
				if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
					t.Fatalf("render nested overflow/child-clip fixture: %v", err)
				}
				pixel := func(x, y int) color.NRGBA {
					return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
				}
				// In slice mode, the descendant clip extends left of the nested
				// viewport. Only overflow:visible may paint that region. In meet
				// mode the mapped child clip stays within the viewport.
				left := pixel(1, mapping.sampleY)
				wantLeft := mapping.name == "slice" && overflow == "visible"
				if wantLeft && (left.R < 200 || left.A < 240) {
					t.Errorf("left overflow pixel = %#v, want opaque red", left)
				}
				if !wantLeft && left.A != 0 {
					t.Errorf("left overflow pixel = %#v, want transparent", left)
				}
				inside := pixel(5, mapping.sampleY)
				if inside.R < 200 || inside.A < 240 {
					t.Errorf("child-clip interior pixel = %#v, want opaque red", inside)
				}
				// The child ClipPath still excludes content to its right even
				// when the containing nested viewport allows visible overflow.
				outsideChild := pixel(17, mapping.sampleY)
				if outsideChild.A != 0 {
					t.Errorf("outside child ClipPath pixel = %#v, want transparent", outsideChild)
				}
				green := pixel(19, 2)
				if green.G < 180 || green.R > 40 || green.A < 240 {
					t.Errorf("nested overflow changed following sibling: %#v", green)
				}
				if budget.usedPixels != 0 {
					t.Errorf("nested overflow retained temporary pixels: %d", budget.usedPixels)
				}
			})
		}
	}
}


// L1213: inline and !important preserveAspectRatio winners must drive the
// rendered viewport mask without leaking into following siblings.
func TestNestedClipPreserveAspectRatioRenderedInlineAndImportantCascade(t *testing.T) {
	for _, tc := range []struct {
		name, id, stylesheet, inline string
		insideX, outsideX int
	}{
		{name: "inline winner", id: "inline", stylesheet: "", inline: "preserveAspectRatio: xMaxYMin meet", insideX: 13, outsideX: 3},
		{name: "important stylesheet winner", id: "important", stylesheet: "#important { preserveAspectRatio: xMinYMin meet !important; }", inline: "preserveAspectRatio: xMaxYMin meet", insideX: 3, outsideX: 13},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 10 6">
				<style>` + tc.stylesheet + `</style>
				<defs>
					<clipPath id="viewport-clip">
						<svg id="` + tc.id + `" x="1" y="1" width="6" height="4"
							viewBox="0 0 4 4" preserveAspectRatio="xMinYMin meet"
							style="` + tc.inline + `">
							<rect width="4" height="4"/>
						</svg>
					</clipPath>
				</defs>
				<rect width="10" height="6" fill="red" clip-path="url(#viewport-clip)"/>
				<rect x="9" y="0" width="1" height="6" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse %s rendered cascade fixture: %v", tc.name, err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render %s cascade fixture: %v", tc.name, err)
			}
			assertRed := func(x int, want bool) {
				t.Helper()
				got := color.NRGBAModel.Convert(dst.At(x, 5)).(color.NRGBA)
				if want && (got.R < 200 || got.G > 40 || got.A < 240) {
					t.Errorf("pixel (%d,5) = %#v, want opaque red", x, got)
				}
				if !want && got.A != 0 {
					t.Errorf("pixel (%d,5) = %#v, want transparent", x, got)
				}
			}
			assertRed(tc.insideX, true)
			assertRed(tc.outsideX, false)
			green := color.NRGBAModel.Convert(dst.At(19, 2)).(color.NRGBA)
			if green.G < 180 || green.R > 40 || green.A < 240 {
				t.Errorf("computed viewport clip changed following sibling: %#v", green)
			}
			if budget.usedPixels != 0 {
				t.Errorf("computed viewport clip retained temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1214: invalid winning preserveAspectRatio CSS falls back to the initial
// mapping while nested overflow and descendant clipping remain independent.
func TestNestedClipInvalidPreserveAspectRatioFallbackWithOverflowAndChildClip(t *testing.T) {
	for _, overflow := range []string{"hidden", "visible"} {
		t.Run(overflow, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 10 6">
				<style>#nested { preserveAspectRatio: xMaxYMin stretch; }</style>
				<defs>
					<clipPath id="child" clipPathUnits="userSpaceOnUse">
						<rect x="0" y="0" width="4" height="4"/>
					</clipPath>
					<clipPath id="outer">
						<svg id="nested" x="1" y="1" width="6" height="4"
							viewBox="0 0 4 4" preserveAspectRatio="xMinYMin meet"
							overflow="` + overflow + `">
							<rect x="-2" y="0" width="8" height="4" clip-path="url(#child)"/>
						</svg>
					</clipPath>
				</defs>
				<rect width="10" height="6" fill="red" clip-path="url(#outer)"/>
				<rect x="9" y="0" width="1" height="6" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse invalid preserveAspectRatio fallback fixture: %v", err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render invalid preserveAspectRatio fallback fixture: %v", err)
			}
			pixel := func(x, y int) color.NRGBA {
				return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
			}
			// Invalid winning CSS must use the initial xMidYMid meet mapping,
			// not reveal the lower-priority xMinYMin presentation attribute.
			centered := pixel(5, 5)
			if centered.R < 200 || centered.A < 240 {
				t.Errorf("initial centered mapping pixel = %#v, want opaque red", centered)
			}
			attributeOnly := pixel(13, 5)
			if attributeOnly.A != 0 {
				t.Errorf("presentation-attribute mapping leaked through invalid CSS: %#v", attributeOnly)
			}
			// The child clip remains effective regardless of viewport overflow.
			childExcluded := pixel(17, 5)
			if childExcluded.A != 0 {
				t.Errorf("descendant ClipPath exclusion lost under overflow:%s: %#v", overflow, childExcluded)
			}
			green := pixel(19, 2)
			if green.G < 180 || green.R > 40 || green.A < 240 {
				t.Errorf("invalid viewport fallback changed following sibling: %#v", green)
			}
			if budget.usedPixels != 0 {
				t.Errorf("invalid viewport fallback retained temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1215: malformed and duplicate preserveAspectRatio tokens must not be
// accepted as valid alignment/mode pairs.
func TestNestedClipPreserveAspectRatioMalformedTokenBoundaries(t *testing.T) {
	invalid := []string{
		"xMinYMin xMinYMax",
		"xMidYMid meet meet",
		"xMidYMid slice meet",
		"xMinYMin,meet",
		"xMinYMin, meet",
		"xMinYMin / meet",
		"xMidYMid none",
		"none xMidYMid",
		"none none",
		"xMinYMin !important",
		"xMinYMin\nmeet\nslice",
		"xMinYMin\tmeet\tmeet",
		"defer",
		"defer none",
	}
	for _, input := range invalid {
		t.Run(strconv.Quote(input), func(t *testing.T) {
			if align, mode, err := parsePreserveAspectRatio(input); err == nil {
				t.Errorf("parsePreserveAspectRatio(%q) = (%q,%q), want syntax error", input, align, mode)
			}
		})
	}
	valid := []struct {
		input, align, mode string
	}{
		{"xMinYMin\tmeet", "xMinYMin", "meet"},
		{"xMaxYMax\nslice", "xMaxYMax", "slice"},
		{"none\tmeet", "none", "meet"},
		{"none\nslice", "none", "slice"},
	}
	for _, tc := range valid {
		t.Run("valid/"+strconv.Quote(tc.input), func(t *testing.T) {
			align, mode, err := parsePreserveAspectRatio(tc.input)
			if err != nil {
				t.Fatalf("parsePreserveAspectRatio(%q): %v", tc.input, err)
			}
			if align != tc.align || mode != tc.mode {
				t.Errorf("parsePreserveAspectRatio(%q) = (%q,%q), want (%q,%q)", tc.input, align, mode, tc.align, tc.mode)
			}
		})
	}
}


// L1216: overflow is non-inherited; only an explicit CSS inherit keyword
// carries the ancestor's computed value into a nested SVG viewport.
func TestNestedSVGViewportOverflowInheritanceAndReset(t *testing.T) {
	for _, tc := range []struct {
		name, parentOverflow, childOverflow string
		wantClip bool
	}{
		{name: "explicit inherit hidden", parentOverflow: "hidden", childOverflow: "inherit", wantClip: true},
		{name: "explicit inherit visible", parentOverflow: "visible", childOverflow: "inherit", wantClip: false},
		{name: "child visible resets hidden parent", parentOverflow: "hidden", childOverflow: "visible", wantClip: false},
		{name: "child hidden overrides visible parent", parentOverflow: "visible", childOverflow: "hidden", wantClip: true},
		{name: "unset child uses nested viewport default", parentOverflow: "hidden", childOverflow: "", wantClip: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
				<svg id="parent" x="1" y="1" width="16" height="16" style="overflow:` + tc.parentOverflow + `">
					<svg id="child" x="1" y="1" width="8" height="8" style="overflow:` + tc.childOverflow + `"/>
				</svg>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse nested overflow inheritance fixture: %v", err)
			}
			ids := map[string]*svgNode{}
			var walk func(*svgNode)
			walk = func(n *svgNode) {
				if id := n.attrs["id"]; id != "" {
					ids[id] = n
				}
				for _, child := range n.children {
					walk(child)
				}
			}
			walk(root)
			child := ids["child"]
			if child == nil || child.parent == nil || child.parent != ids["parent"] {
				t.Fatal("nested SVG parent relationship was not preserved")
			}
			if got := nestedSVGViewportClipsOverflow(child); got != tc.wantClip {
				t.Errorf("nestedSVGViewportClipsOverflow(child) = %v, want %v", got, tc.wantClip)
			}
		})
	}
}


// L1217: reusing one nested-viewport ClipPath across targets must not leak
// its overflow mask or temporary render state between consumers.
func TestNestedViewportClipPathReuseAcrossTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
		<defs>
			<clipPath id="shared" clipPathUnits="userSpaceOnUse">
				<svg x="2" y="1" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
					<rect x="-2" y="0" width="8" height="4"/>
				</svg>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="red" clip-path="url(#shared)"/>
		<rect width="20" height="12" fill="blue" clip-path="url(#shared)"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse shared nested viewport ClipPath fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render shared nested viewport ClipPath fixture: %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(5, 5)).(color.NRGBA)
	if inside.B < 200 || inside.A < 240 {
		t.Errorf("shared clip interior = %#v, want opaque blue from second consumer", inside)
	}
	outside := color.NRGBAModel.Convert(dst.At(15, 5)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("shared nested viewport clip leaked outside its mask: %#v", outside)
	}
	if budget.usedPixels != 0 {
		t.Errorf("shared nested viewport ClipPath retained temporary pixels: %d", budget.usedPixels)
	}
}


// L1218: a transformed, translucent first consumer must not mutate the
// shared ClipPath geometry or opacity used by the following consumer.
func TestNestedViewportClipPathReuseTransformOpacityIsolation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			<clipPath id="shared" clipPathUnits="userSpaceOnUse">
				<svg x="2" y="1" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
					<rect x="-2" y="0" width="8" height="4"/>
				</svg>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="red" opacity="0.25"
			transform="translate(8 0)" clip-path="url(#shared)"/>
		<rect width="20" height="12" fill="blue" clip-path="url(#shared)"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse transformed shared ClipPath fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 24, 12))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render transformed shared ClipPath fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
	}
	// The untransformed second consumer must remain fully opaque blue.
	shared := pixel(5, 5)
	if shared.B < 200 || shared.R > 40 || shared.A < 240 {
		t.Errorf("second consumer pixel = %#v, want opaque blue", shared)
	}
	// The first consumer's transformed clip occupies a separate region and
	// retains its own 25% opacity rather than inheriting the second's state.
	transformed := pixel(13, 5)
	if transformed.R < 200 || transformed.B > 40 || transformed.A < 40 || transformed.A > 90 {
		t.Errorf("transformed first consumer pixel = %#v, want translucent red", transformed)
	}
	outside := pixel(22, 5)
	if outside.A != 0 {
		t.Errorf("shared clip mask leaked into unrelated region: %#v", outside)
	}
	if budget.usedPixels != 0 {
		t.Errorf("transformed shared ClipPath retained temporary pixels: %d", budget.usedPixels)
	}
}


// L1219: reversing the order of targets sharing a nested viewport ClipPath
// must reverse only paint stacking, never the computed clip mask itself.
func TestNestedViewportClipPathReuseReversePaintOrder(t *testing.T) {
	render := func(first, second string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
			<defs>
				<clipPath id="shared" clipPathUnits="userSpaceOnUse">
					<svg x="2" y="1" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
						<rect x="-2" y="0" width="8" height="4"/>
					</svg>
				</clipPath>
			</defs>
			<rect width="20" height="12" fill="` + first + `" clip-path="url(#shared)"/>
			<rect width="20" height="12" fill="` + second + `" clip-path="url(#shared)"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse reverse-order shared ClipPath fixture: %v", err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
		budget := &temporarySurfaceBudget{}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render reverse-order shared ClipPath fixture: %v", err)
		}
		if budget.usedPixels != 0 {
			t.Errorf("reverse-order shared ClipPath retained temporary pixels: %d", budget.usedPixels)
		}
		return dst
	}
	assertColor := func(dst *image.RGBA, wantRed bool) {
		t.Helper()
		inside := color.NRGBAModel.Convert(dst.At(5, 5)).(color.NRGBA)
		if wantRed && (inside.R < 200 || inside.B > 40 || inside.A < 240) {
			t.Errorf("inside pixel = %#v, want opaque red", inside)
		}
		if !wantRed && (inside.B < 200 || inside.R > 40 || inside.A < 240) {
			t.Errorf("inside pixel = %#v, want opaque blue", inside)
		}
		outside := color.NRGBAModel.Convert(dst.At(15, 5)).(color.NRGBA)
		if outside.A != 0 {
			t.Errorf("outside shared mask = %#v, want transparent", outside)
		}
	}
	assertColor(render("red", "blue"), false)
	assertColor(render("blue", "red"), true)
}


// L1220: shared ClipPaths must resolve objectBoundingBox geometry against
// each target independently, including a transformed target with a different
// bounding-box aspect ratio.
func TestSharedObjectBoundingBoxClipPathResolvesPerTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="8" fill="red" clip-path="url(#half)"/>
		<rect x="12" y="2" width="4" height="8" fill="blue"
			transform="translate(2 0)" clip-path="url(#half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("render shared objectBoundingBox ClipPath fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	if got := pixel(4, 6); got.R < 200 || got.A < 240 {
		t.Errorf("first target's normalized clip interior = %#v, want opaque red", got)
	}
	if got := pixel(8, 6); got.A != 0 {
		t.Errorf("first target's normalized clip exterior = %#v, want transparent", got)
	}
	if got := pixel(15, 6); got.B < 200 || got.A < 240 {
		t.Errorf("transformed second target's normalized clip interior = %#v, want opaque blue", got)
	}
	if got := pixel(17, 6); got.A != 0 {
		t.Errorf("transformed second target's normalized clip exterior = %#v, want transparent", got)
	}
}

// L1220: userSpaceOnUse geometry remains in the referencing user coordinate
// system when the same ClipPath is applied to targets with distinct transforms.
func TestSharedUserSpaceClipPathResolvesInTargetUserSpace(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14" viewBox="0 0 28 14">
		<defs>
			<clipPath id="window" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="4" height="8"/>
			</clipPath>
		</defs>
		<g transform="translate(0 0)">
			<rect x="0" y="0" width="10" height="12" fill="red" clip-path="url(#window)"/>
		</g>
		<g transform="translate(12 0)">
			<rect x="0" y="0" width="10" height="12" fill="blue" clip-path="url(#window)"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("render shared userSpaceOnUse ClipPath fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	if got := pixel(3, 6); got.R < 200 || got.A < 240 {
		t.Errorf("first user-space clip interior = %#v, want opaque red", got)
	}
	if got := pixel(7, 6); got.A != 0 {
		t.Errorf("first user-space clip exterior = %#v, want transparent", got)
	}
	if got := pixel(15, 6); got.B < 200 || got.A < 240 {
		t.Errorf("translated user-space clip interior = %#v, want opaque blue", got)
	}
	if got := pixel(19, 6); got.A != 0 {
		t.Errorf("translated user-space clip exterior = %#v, want transparent", got)
	}
}


// L1221: nested viewport overflow and a descendant ClipPath intersect inside
// a shared ClipPath must produce the same bounded region for each consumer.
func TestSharedClipPathNestedViewportOverflowIntersection(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
		<defs>
			<clipPath id="inner" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="4" height="8"/>
			</clipPath>
			<clipPath id="shared" clipPathUnits="userSpaceOnUse">
				<svg x="2" y="1" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
					<rect x="-2" y="0" width="8" height="4" clip-path="url(#inner)"/>
				</svg>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="red" clip-path="url(#shared)"/>
		<rect width="20" height="12" fill="blue" clip-path="url(#shared)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("render nested viewport/ClipPath intersection fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	inside := pixel(5, 5)
	if inside.B < 200 || inside.A < 240 {
		t.Errorf("reused nested intersection interior = %#v, want opaque blue", inside)
	}
	for _, point := range []struct{ x, y int }{{3, 5}, {9, 5}, {5, 10}, {15, 5}} {
		if got := pixel(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside nested viewport/clip intersection at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}


// L1222: a shared nested-viewport ClipPath follows each consumer's transform
// without retaining a transformed mask from the preceding consumer.
func TestSharedNestedViewportClipPathAcrossTargetTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="30" height="16" viewBox="0 0 30 16">
		<defs>
			<clipPath id="shared" clipPathUnits="userSpaceOnUse">
				<svg x="1" y="1" width="6" height="6" viewBox="0 0 3 3" overflow="hidden">
					<rect x="-1" y="-1" width="5" height="5"/>
				</svg>
			</clipPath>
		</defs>
		<g transform="translate(2 1)">
			<rect width="10" height="10" fill="red" clip-path="url(#shared)"/>
		</g>
		<g transform="translate(12 1) scale(1.5)">
			<rect width="10" height="10" fill="blue" clip-path="url(#shared)"/>
		</g>
		<g transform="translate(26 1) rotate(90)">
			<rect width="10" height="10" fill="green" clip-path="url(#shared)"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse transformed shared nested viewport ClipPath fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 30, 16))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render transformed shared nested viewport ClipPath fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
	}
	assert := func(x, y int, want string) {
		t.Helper()
		got := pixel(x, y)
		switch want {
		case "red":
			if got.R < 200 || got.A < 240 { t.Errorf("pixel (%d,%d) = %#v, want red", x, y, got) }
		case "blue":
			if got.B < 200 || got.A < 240 { t.Errorf("pixel (%d,%d) = %#v, want blue", x, y, got) }
		case "green":
			if got.G < 100 || got.R > 80 || got.B > 80 || got.A < 240 { t.Errorf("pixel (%d,%d) = %#v, want green", x, y, got) }
		case "clear":
			if got.A != 0 { t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got) }
		}
	}
	assert(5, 4, "red")
	assert(10, 4, "clear")
	assert(17, 5, "blue")
	assert(23, 5, "clear")
	assert(22, 4, "green")
	assert(27, 4, "clear")
	if budget.usedPixels != 0 {
		t.Errorf("transformed shared nested viewport ClipPath retained temporary pixels: %d", budget.usedPixels)
	}
}


// L1223: overflow on two nested SVG viewports is evaluated at each level;
// explicit visible on the inner viewport must not disable the outer clip.
func TestSharedClipPathTwoLevelViewportOverflowAndReuse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<clipPath id="two-level" clipPathUnits="userSpaceOnUse">
				<svg x="2" y="2" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
					<svg x="-2" y="0" width="8" height="4" viewBox="0 0 4 4" overflow="visible">
						<rect x="-2" y="0" width="8" height="4"/>
					</svg>
				</svg>
			</clipPath>
		</defs>
		<rect width="24" height="14" fill="red" clip-path="url(#two-level)"/>
		<rect width="24" height="14" fill="blue" clip-path="url(#two-level)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse two-level viewport overflow fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 24, 14))
	budget := &temporarySurfaceBudget{}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render two-level viewport overflow fixture: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
	}
	inside := pixel(5, 5)
	if inside.B < 200 || inside.A < 240 {
		t.Errorf("two-level viewport intersection interior = %#v, want opaque blue", inside)
	}
	for _, point := range []struct{ x, y int }{{1, 5}, {10, 5}, {5, 1}, {5, 10}, {15, 5}} {
		if got := pixel(point.x, point.y); got.A != 0 {
			t.Errorf("two-level viewport overflow leaked at (%d,%d): %#v", point.x, point.y, got)
		}
	}
	if budget.usedPixels != 0 {
		t.Errorf("two-level viewport ClipPath retained temporary pixels: %d", budget.usedPixels)
	}
}


// L1224: nested viewport and descendant ClipPath intersections must remain
// target-local under distinct transforms; reversing paint order may change
// colors but must not mutate the shared clipping geometry.
func TestSharedNestedViewportClipIntersectionAcrossTransformsAndPaintOrder(t *testing.T) {
	render := func(reverse bool) *image.RGBA {
		t.Helper()
		first := `<g transform="translate(2 1)">
			<rect width="12" height="12" fill="red" clip-path="url(#shared)"/>
		</g>`
		second := `<g transform="translate(1.5 1) scale(1.2)">
			<rect width="12" height="12" fill="blue" clip-path="url(#shared)"/>
		</g>`
		if reverse { first, second = second, first }
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="18" viewBox="0 0 36 18">
			<defs>
				<clipPath id="inner" clipPathUnits="userSpaceOnUse"><rect x="0.5" y="0.5" width="1" height="2"/></clipPath>
				<clipPath id="shared" clipPathUnits="userSpaceOnUse">
					<svg x="2" y="1" width="8" height="8" viewBox="0 0 4 4" overflow="hidden">
						<rect x="-2" y="0" width="8" height="4" clip-path="url(#inner)"/>
					</svg>
				</clipPath>
			</defs>` + first + second + `</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil { t.Fatalf("parse transformed shared viewport/ClipPath fixture: %v", err) }
		dst := image.NewRGBA(image.Rect(0, 0, 36, 18))
		budget := &temporarySurfaceBudget{}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("render transformed shared viewport/ClipPath fixture: %v", err) }
		if budget.usedPixels != 0 { t.Errorf("transformed shared viewport/ClipPath retained temporary pixels: %d", budget.usedPixels) }
		return dst
	}
	normal, reversed := render(false), render(true)
	paintedPixels := 0
	for y := 0; y < 18; y++ {
		for x := 0; x < 36; x++ {
			a := color.NRGBAModel.Convert(normal.At(x, y)).(color.NRGBA).A
			b := color.NRGBAModel.Convert(reversed.At(x, y)).(color.NRGBA).A
			if a != b { t.Fatalf("paint-order reversal changed shared clip alpha at (%d,%d): %d != %d", x, y, a, b) }
			if a != 0 { paintedPixels++ }
		}
	}
	if paintedPixels == 0 { t.Fatal("transformed consumers did not paint through the shared intersection") }
	normalOverlap := color.NRGBAModel.Convert(normal.At(6, 5)).(color.NRGBA)
	reversedOverlap := color.NRGBAModel.Convert(reversed.At(6, 5)).(color.NRGBA)
	if normalOverlap.B < 200 || normalOverlap.A < 240 {
		t.Errorf("normal paint order overlap = %#v, want opaque blue on top", normalOverlap)
	}
	if reversedOverlap.R < 200 || reversedOverlap.B > 40 || reversedOverlap.A < 240 {
		t.Errorf("reversed paint order overlap = %#v, want opaque red on top", reversedOverlap)
	}
}


// L1225: overflow inheritance is resolved independently at each nested SVG
// viewport level, and the resulting clip remains stable when a ClipPath is
// reused by multiple paint consumers.
func TestSharedClipPathNestedViewportOverflowInheritanceMatrix(t *testing.T) {
	for _, tc := range []struct {
		name, outerOverflow, innerOverflow string
		wantStart, wantEnd int
	}{
		{name: "hidden outer and inherited inner", outerOverflow: "hidden", innerOverflow: "inherit", wantStart: 2, wantEnd: 10},
		{name: "visible outer and inherited inner", outerOverflow: "visible", innerOverflow: "inherit", wantStart: 0, wantEnd: 10},
		{name: "hidden outer and unset inner", outerOverflow: "hidden", wantStart: 2, wantEnd: 10},
		{name: "visible outer and unset inner", outerOverflow: "visible", wantStart: 0, wantEnd: 10},
		{name: "unset outer and inherited inner", innerOverflow: "inherit", wantStart: 2, wantEnd: 10},
		{name: "visible outer and explicit hidden inner", outerOverflow: "visible", innerOverflow: "hidden", wantStart: 0, wantEnd: 10},
		{name: "hidden outer and explicit visible inner", outerOverflow: "hidden", innerOverflow: "visible", wantStart: 2, wantEnd: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outerStyle := ""
			if tc.outerOverflow != "" { outerStyle = ` style="overflow:` + tc.outerOverflow + `"` }
			innerStyle := ""
			if tc.innerOverflow != "" { innerStyle = ` style="overflow:` + tc.innerOverflow + `"` }
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 8 4">
				<defs>
					<clipPath id="shared" clipPathUnits="userSpaceOnUse">
						<svg x="2" y="0" width="8" height="8" viewBox="0 0 4 4" ` + outerStyle + `>
							<svg x="-2" y="0" width="8" height="4" viewBox="0 0 4 4" ` + innerStyle + `>
								<rect x="-2" y="0" width="8" height="4"/>
							</svg>
						</svg>
					</clipPath>
				</defs>
				<rect width="8" height="4" fill="red" clip-path="url(#shared)"/>
				<rect width="8" height="4" fill="blue" clip-path="url(#shared)"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parse nested overflow inheritance matrix: %v", err) }
			dst := image.NewRGBA(image.Rect(0, 0, 16, 8))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil { t.Fatalf("render nested overflow inheritance matrix: %v", err) }
			for x := 0; x < 16; x++ {
				got := color.NRGBAModel.Convert(dst.At(x, 3)).(color.NRGBA)
				inside := x >= tc.wantStart && x < tc.wantEnd
				if inside && (got.B < 200 || got.R > 40 || got.A < 240) {
					t.Errorf("pixel x=%d = %#v, want opaque blue inside [%d,%d)", x, got, tc.wantStart, tc.wantEnd)
				}
				if !inside && got.A != 0 {
					t.Errorf("pixel x=%d = %#v, want transparent outside [%d,%d)", x, got, tc.wantStart, tc.wantEnd)
				}
			}
			if budget.usedPixels != 0 { t.Errorf("nested overflow inheritance reuse retained temporary pixels: %d", budget.usedPixels) }
		})
	}
}


// L1226: a shared nested ClipPath is consumed by two sibling targets. Fail
// each allocation boundary in either consumer and verify that the already
// committed sibling remains intact, reference scopes and viewport context
// unwind, and a subsequent render can reuse the same definitions.
func TestSharedNestedClipPathSecondConsumerAllocationFailuresAndRetry(t *testing.T) {
	stages := []struct {
		name string
		allocation int64
		firstConsumerCompleted bool
	}{
		{name: "first consumer target layer", allocation: 1},
		{name: "first consumer descendant target layer", allocation: 2},
		{name: "first consumer descendant mask", allocation: 3},
		{name: "first consumer outer mask", allocation: 4},
		{name: "first consumer nested viewport", allocation: 5},
		{name: "second consumer target layer", allocation: 6, firstConsumerCompleted: true},
		{name: "second consumer descendant target layer", allocation: 7, firstConsumerCompleted: true},
		{name: "second consumer descendant mask", allocation: 8, firstConsumerCompleted: true},
		{name: "second consumer outer mask", allocation: 9, firstConsumerCompleted: true},
		{name: "second consumer nested viewport", allocation: 10, firstConsumerCompleted: true},
	}
	for _, stage := range stages {
		t.Run(stage.name, func(t *testing.T) {
			target := &svgNode{
				name: "g",
				children: []*svgNode{
					{name: "rect", attrs: map[string]string{
						"width": "1", "height": "1", "fill": "red",
						"clip-path": "url(#outer)",
					}},
					{name: "rect", attrs: map[string]string{
						"width": "1", "height": "1", "fill": "blue",
						"clip-path": "url(#outer)",
					}},
				},
			}
			inner := &svgNode{
				name: "clipPath",
				children: []*svgNode{{name: "rect", attrs: map[string]string{
					"width": "1", "height": "1",
				}}},
			}
			outer := &svgNode{
				name: "clipPath",
				children: []*svgNode{
					{
						name: "svg",
						attrs: map[string]string{
							"x": "0", "y": "0", "width": "1", "height": "1",
							"viewBox": "0 0 1 1", "overflow": "hidden",
						},
						children: []*svgNode{
							{name: "rect", attrs: map[string]string{
								"width": "1", "height": "1", "clip-path": "url(#inner)",
							}},
						},
					},
				},
			}
			
			ids := map[string]*svgNode{"outer": outer, "inner": inner}
			clipStack := make(map[string]bool)
			baseline := maxTemporarySurfacePixels - (stage.allocation - 1)
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				viewportWidth: 7, viewportHeight: 9,
				viewportOriginX: 11, viewportOriginY: 13,
			}
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))

			err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("allocation error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.usedPixels != baseline {
				t.Fatalf("temporary pixels after failed consumer = %d, want baseline %d", budget.usedPixels, baseline)
			}
			if len(clipStack) != 0 || budget.activeReferenceScopes != 0 {
				t.Fatalf("reference scopes leaked after failed consumer: clipStack=%#v active=%d", clipStack, budget.activeReferenceScopes)
			}
			if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
				budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
				t.Fatalf("caller viewport context changed after failure: %#v", budget)
			}
			got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
			if stage.firstConsumerCompleted {
				if got.R < 200 || got.B != 0 || got.A < 240 {
					t.Fatalf("failed second consumer damaged first consumer's committed red pixel: %#v", got)
				}
			} else if got.A != 0 {
				t.Fatalf("failed first consumer modified destination: %#v", got)
			}

			// Retry both siblings with only synthetic budget pressure removed.
			budget.usedPixels = 0
			if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
				t.Fatalf("retry shared nested ClipPath after %s failure: %v", stage.name, err)
			}
			got = color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
			if got.B < 200 || got.R != 0 || got.A < 240 {
				t.Fatalf("second shared-clip consumer did not paint after retry: %#v", got)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels retained after successful retry: %d", budget.usedPixels)
			}
			if len(clipStack) != 0 || budget.activeReferenceScopes != 0 {
				t.Fatalf("reference scopes leaked after retry: clipStack=%#v active=%d", clipStack, budget.activeReferenceScopes)
			}
			if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
				budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
				t.Fatalf("caller viewport context changed after retry: %#v", budget)
			}
		})
	}
}


// L1227: three nested SVG viewports with independent preserveAspectRatio
// mappings compose into one shared ClipPath. Reversing consumer paint order
// must not change the complete alpha geometry, even when the consumers use
// different transforms.
func TestThreeLevelNestedClipPathPreserveAspectRatioSharedConsumers(t *testing.T) {
	cases := []struct {
		name, outer, middle, inner string
	}{
		{name: "meet-slice-none", outer: "xMidYMid meet", middle: "xMaxYMin slice", inner: "none"},
		{name: "slice-meet-none", outer: "xMinYMax slice", middle: "xMidYMid meet", inner: "none"},
		{name: "none-slice-meet", outer: "none", middle: "xMaxYMax slice", inner: "xMidYMid meet"},
		{name: "meet-none-slice", outer: "xMidYMid meet", middle: "none", inner: "xMinYMin slice"},
	}
	render := func(tc struct {
		name, outer, middle, inner string
	}, reverse bool) *image.RGBA {
		t.Helper()
		first := `<g transform="translate(1 1)"><rect width="10" height="8" fill="red" clip-path="url(#shared)"/></g>`
		second := `<g transform="translate(3 1) scale(0.9 1.1)"><rect width="10" height="8" fill="blue" clip-path="url(#shared)"/></g>`
		if reverse {
			first, second = second, first
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" viewBox="0 0 24 16">
			<defs>
				<clipPath id="shared" clipPathUnits="userSpaceOnUse">
					<svg x="1" y="1" width="18" height="14" viewBox="0 0 9 5" preserveAspectRatio="` + tc.outer + `" overflow="hidden">
						<svg x="0.5" y="0.5" width="8" height="6" viewBox="0 0 4 2" preserveAspectRatio="` + tc.middle + `" overflow="hidden">
							<svg x="0" y="0" width="4" height="3" viewBox="0 0 8 4" preserveAspectRatio="` + tc.inner + `" overflow="hidden">
								<rect x="2" y="1" width="4" height="2"/>
							</svg>
						</svg>
					</svg>
				</clipPath>
			</defs>` + first + second + `</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse three-level nested viewport fixture (%s): %v", tc.name, err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 48, 32))
		budget := &temporarySurfaceBudget{}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render three-level nested viewport fixture (%s, reverse=%t): %v", tc.name, reverse, err)
		}
		if budget.usedPixels != 0 {
			t.Errorf("three-level shared ClipPath retained temporary pixels (%s): %d", tc.name, budget.usedPixels)
		}
		return dst
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normal, reversed := render(tc, false), render(tc, true)
			painted := 0
			for y := 0; y < 32; y++ {
				for x := 0; x < 48; x++ {
					a := color.NRGBAModel.Convert(normal.At(x, y)).(color.NRGBA).A
					b := color.NRGBAModel.Convert(reversed.At(x, y)).(color.NRGBA).A
					if a != b {
						t.Fatalf("paint-order reversal changed three-level clip alpha at (%d,%d): %d != %d", x, y, a, b)
					}
					if a != 0 {
						painted++
					}
				}
			}
			if painted == 0 {
				t.Fatal("three-level shared ClipPath produced an empty mask")
			}
			if painted >= 48*32 {
				t.Fatalf("three-level viewport overflow did not constrain the mask: painted %d pixels", painted)
			}

		})
	}
}


// L1228: zero-sized nested viewports suppress only the shared clip subtree,
// while invalid/negative/non-finite dimensions retain the renderer's existing
// fallback behavior. Both middle and innermost levels are exercised with
// multiple consumers and an unclipped sibling after the clipped targets.
func TestThreeLevelNestedClipPathDegenerateViewportIsolation(t *testing.T) {
	cases := []struct {
		name, middleAttrs, innerAttrs string
		wantClipPaint bool
	}{
		{name: "middle zero width", middleAttrs: `width="0" height="12"`, innerAttrs: `width="8" height="6"`},
		{name: "middle zero height", middleAttrs: `width="16" height="0"`, innerAttrs: `width="8" height="6"`},
		{name: "inner zero width", middleAttrs: `width="16" height="12"`, innerAttrs: `width="0" height="6"`},
		{name: "inner zero height", middleAttrs: `width="16" height="12"`, innerAttrs: `width="8" height="0"`},
		{name: "middle negative width fallback", middleAttrs: `width="-2" height="12"`, innerAttrs: `width="8" height="6"`, wantClipPaint: true},
		{name: "inner negative height fallback", middleAttrs: `width="16" height="12"`, innerAttrs: `width="8" height="-3"`, wantClipPaint: true},
		{name: "middle nan width fallback", middleAttrs: `width="NaN" height="12"`, innerAttrs: `width="8" height="6"`, wantClipPaint: true},
		{name: "inner infinite width fallback", middleAttrs: `width="16" height="12"`, innerAttrs: `width="Infinity" height="6"`, wantClipPaint: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
				<defs>
					<clipPath id="shared-degenerate">
						<svg x="0" y="0" width="16" height="12" viewBox="0 0 16 12" overflow="hidden">
							<svg x="0" y="0" ` + tc.middleAttrs + ` viewBox="0 0 16 12" overflow="hidden">
								<svg x="0" y="0" ` + tc.innerAttrs + ` viewBox="0 0 8 6" overflow="hidden">
									<rect width="8" height="6"/>
								</svg>
							</svg>
						</svg>
					</clipPath>
				</defs>
				<rect width="16" height="12" fill="red" clip-path="url(#shared-degenerate)"/>
				<rect width="16" height="12" fill="blue" clip-path="url(#shared-degenerate)"/>
				<rect x="14" y="10" width="2" height="2" fill="green"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parse three-level degenerate viewport fixture: %v", err)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 16, 12))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			for _, point := range []image.Point{image.Pt(2, 2), image.Pt(8, 6), image.Pt(12, 9)} {
				got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
				if tc.wantClipPaint {
					if got.B < 200 || got.R > 40 || got.A < 240 {
						t.Errorf("%s clip pixel at %v = %#v, want opaque blue fallback", tc.name, point, got)
					}
				} else if got.A != 0 {
					t.Errorf("%s zero-sized viewport painted at %v: %#v", tc.name, point, got)
				}
			}
			sibling := color.NRGBAModel.Convert(dst.At(14, 10)).(color.NRGBA)
			if sibling.G < 180 || sibling.R > 40 || sibling.B > 40 || sibling.A < 240 {
				t.Errorf("%s changed unclipped following sibling: %#v", tc.name, sibling)
			}
			if budget.usedPixels != 0 {
				t.Errorf("%s retained temporary pixels: %d", tc.name, budget.usedPixels)
			}
			if budget.activeReferenceScopes != 0 {
				t.Errorf("%s retained active reference scopes: %d", tc.name, budget.activeReferenceScopes)
			}
		})
	}
}


// L1229: percentage x/y/width/height are resolved at each nested SVG level
// in that level's containing viewBox coordinate system. Non-zero viewBox
// origins and independent preserveAspectRatio mappings must compose without
// leaking viewport state between shared ClipPath consumers.
func TestThreeLevelNestedClipPathPercentageGeometryAndViewportOrigins(t *testing.T) {
	cases := []struct {
		name, outerPAR, middlePAR, innerPAR string
	}{
		{name: "meet-slice-none", outerPAR: "xMidYMid meet", middlePAR: "xMaxYMin slice", innerPAR: "none"},
		{name: "slice-none-meet", outerPAR: "xMinYMax slice", middlePAR: "none", innerPAR: "xMidYMid meet"},
		{name: "none-meet-slice", outerPAR: "none", middlePAR: "xMidYMid meet", innerPAR: "xMinYMin slice"},
	}
	render := func(tc struct{name, outerPAR, middlePAR, innerPAR string}, reverse bool) *image.RGBA {
		t.Helper()
		first := `<rect x="10" y="20" width="8" height="6" fill="red" clip-path="url(#percent-chain)"/>`
		second := `<rect x="10" y="20" width="8" height="6" fill="blue" clip-path="url(#percent-chain)"/>`
		if reverse { first, second = second, first }
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24"
			viewBox="10 20 8 6" preserveAspectRatio="none">
			<defs><clipPath id="percent-chain" clipPathUnits="userSpaceOnUse">
				<svg x="25%" y="25%" width="50%" height="50%" viewBox="100 200 8 6"
					preserveAspectRatio="` + tc.outerPAR + `" overflow="hidden">
					<svg x="25%" y="25%" width="50%" height="50%" viewBox="300 400 8 6"
						preserveAspectRatio="` + tc.middlePAR + `" overflow="hidden">
						<svg x="25%" y="25%" width="50%" height="50%" viewBox="0 0 4 3"
							preserveAspectRatio="` + tc.innerPAR + `" overflow="hidden">
							<rect x="0" y="0" width="4" height="3"/>
						</svg>
					</svg>
				</svg>
			</clipPath></defs>` + first + second + `</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil { t.Fatalf("parse percentage viewport chain (%s): %v", tc.name, err) }
		dst := image.NewRGBA(image.Rect(0, 0, 32, 24))
		budget := &temporarySurfaceBudget{}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render percentage viewport chain (%s, reverse=%t): %v", tc.name, reverse, err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("percentage viewport chain leaked resources (%s): pixels=%d scopes=%d",
				tc.name, budget.usedPixels, budget.activeReferenceScopes)
		}
		return dst
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normal, reversed := render(tc, false), render(tc, true)
			painted := 0
			minX, minY, maxX, maxY := 32, 24, -1, -1
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					a := color.NRGBAModel.Convert(normal.At(x, y)).(color.NRGBA).A
					b := color.NRGBAModel.Convert(reversed.At(x, y)).(color.NRGBA).A
					if a != b {
						t.Fatalf("paint-order reversal changed percentage clip alpha (%s) at (%d,%d): %d != %d",
							tc.name, x, y, a, b)
					}
					if a != 0 {
						painted++
						if x < minX { minX = x }; if x > maxX { maxX = x }
						if y < minY { minY = y }; if y > maxY { maxY = y }
					}
				}
			}
			if painted == 0 { t.Fatal("three-level percentage viewport clip produced an empty mask") }
			if painted >= 32*24 { t.Fatalf("nested viewport overflow failed to constrain percentage clip: %d pixels", painted) }
			if minX < 0 || minY < 0 || maxX >= 32 || maxY >= 24 {
				t.Fatalf("percentage clip bounds escaped destination: (%d,%d)-(%d,%d)", minX,minY,maxX,maxY)
			}
		})
	}
}


// L1230: overflow clipping is independently applied at each of three nested
// SVG viewport levels. Hiding any one level must monotonically reduce the
// visible mask relative to the all-visible reference, without changing the
// shared ClipPath consumers' isolation or leaking temporary render state.
func TestThreeLevelNestedClipPathOverflowPerLevelMatrix(t *testing.T) {
	cases := []struct {
		name, outer, middle, inner string
	}{
		{name: "all visible", outer: "visible", middle: "visible", inner: "visible"},
		{name: "outer hidden", outer: "hidden", middle: "visible", inner: "visible"},
		{name: "middle hidden", outer: "visible", middle: "hidden", inner: "visible"},
		{name: "inner hidden", outer: "visible", middle: "visible", inner: "hidden"},
		{name: "outer and middle hidden", outer: "hidden", middle: "hidden", inner: "visible"},
		{name: "outer and inner hidden", outer: "hidden", middle: "visible", inner: "hidden"},
		{name: "middle and inner hidden", outer: "visible", middle: "hidden", inner: "hidden"},
		{name: "all hidden", outer: "hidden", middle: "hidden", inner: "hidden"},
	}
	type mask struct {
		pixels map[image.Point]bool
		minX, minY, maxX, maxY int
	}
	render := func(tc struct{name, outer, middle, inner string}) mask {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24" viewBox="0 0 16 12">
			<defs><clipPath id="overflow-chain" clipPathUnits="userSpaceOnUse">
				<svg x="2" y="1" width="12" height="10" viewBox="0 0 6 5" style="overflow:` + tc.outer + `">
					<svg x="-1" y="-0.5" width="8" height="7" viewBox="0 0 4 3.5" style="overflow:` + tc.middle + `">
						<svg x="-1" y="-0.5" width="6" height="5" viewBox="0 0 3 2.5" style="overflow:` + tc.inner + `">
							<rect x="-4" y="-4" width="12" height="10"/>
						</svg>
					</svg>
				</svg>
			</clipPath></defs>
			<rect width="16" height="12" fill="red" clip-path="url(#overflow-chain)"/>
			<rect width="16" height="12" fill="blue" clip-path="url(#overflow-chain)"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil { t.Fatalf("parse overflow matrix (%s): %v", tc.name, err) }
		dst := image.NewRGBA(image.Rect(0, 0, 32, 24))
		budget := &temporarySurfaceBudget{}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render overflow matrix (%s): %v", tc.name, err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("overflow matrix leaked resources (%s): pixels=%d scopes=%d",
				tc.name, budget.usedPixels, budget.activeReferenceScopes)
		}
		got := mask{pixels: make(map[image.Point]bool), minX: 32, minY: 24, maxX: -1, maxY: -1}
		for y := 0; y < 24; y++ {
			for x := 0; x < 32; x++ {
				p := image.Pt(x,y)
				px := color.NRGBAModel.Convert(dst.At(x,y)).(color.NRGBA)
				if px.A != 0 {
					if px.B < 200 || px.R > 40 || px.A < 240 {
						t.Fatalf("%s pixel %v = %#v, want opaque blue from second consumer", tc.name,p,px)
					}
					got.pixels[p] = true
					if x < got.minX { got.minX=x }; if x > got.maxX { got.maxX=x }
					if y < got.minY { got.minY=y }; if y > got.maxY { got.maxY=y }
				}
			}
		}
		return got
	}
	var reference mask
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc)
			if tc.name == "all visible" {
				reference = got
				if len(got.pixels) == 0 { t.Fatal("all-visible nested viewport mask is empty") }
				if got.minX == got.maxX || got.minY == got.maxY {
					t.Fatalf("all-visible mask lacks two-dimensional extent: (%d,%d)-(%d,%d)",
						got.minX,got.minY,got.maxX,got.maxY)
				}
				return
			}
			if len(got.pixels) == 0 { t.Fatalf("%s unexpectedly removed the entire clip mask",tc.name) }
			if len(got.pixels) >= len(reference.pixels) {
				t.Fatalf("%s mask area=%d, want smaller than all-visible area=%d",
					tc.name,len(got.pixels),len(reference.pixels))
			}
			for p := range got.pixels {
				if !reference.pixels[p] {
					t.Fatalf("%s added pixel %v outside all-visible reference",tc.name,p)
				}
			}
			if got.minX < reference.minX || got.minY < reference.minY ||
				got.maxX > reference.maxX || got.maxY > reference.maxY {
				t.Fatalf("%s bounds (%d,%d)-(%d,%d) escaped all-visible bounds (%d,%d)-(%d,%d)",
					tc.name,got.minX,got.minY,got.maxX,got.maxY,
					reference.minX,reference.minY,reference.maxX,reference.maxY)
			}
		})
	}
}


// L1231: nested viewport transforms, percentage geometry, non-zero viewBox
// origins, and a transformed shared ClipPath must compose while restoring
// the caller's viewport context on both successful and failed renders.
func TestThreeLevelNestedClipPathTransformCompositionRestoresViewportContext(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="10 20 8 6">
		<defs><clipPath id="transformed-percent" transform="translate(0.25 0.5) rotate(3)">
			<svg x="25%" y="20%" width="75%" height="70%" viewBox="100 200 8 6"
				preserveAspectRatio="xMidYMid meet" overflow="hidden">
				<svg x="20%" y="25%" width="70%" height="65%" viewBox="300 400 8 6"
					preserveAspectRatio="xMaxYMin slice" overflow="hidden">
					<svg x="15%" y="10%" width="80%" height="75%" viewBox="0 0 4 3"
						preserveAspectRatio="none" overflow="hidden">
						<rect x="-2" y="-2" width="8" height="7"/>
					</svg>
				</svg>
			</svg>
		</clipPath></defs>
		<rect x="10" y="20" width="8" height="6" fill="red"
			transform="translate(0.5 0.25) rotate(2)" clip-path="url(#transformed-percent)"/>
		<rect x="10" y="20" width="8" height="6" fill="blue"
			transform="translate(-0.25 0.5) rotate(-2)" clip-path="url(#transformed-percent)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parse transformed percentage viewport chain: %v", err) }

	render := func() *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 24, 18))
		budget := &temporarySurfaceBudget{
			viewportWidth: 37, viewportHeight: 41,
			viewportOriginX: 43, viewportOriginY: 47,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render transformed percentage viewport chain: %v", err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("successful transformed render leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 37 || budget.viewportHeight != 41 ||
			budget.viewportOriginX != 43 || budget.viewportOriginY != 47 {
			t.Fatalf("successful render did not restore caller viewport context: width=%g height=%g origin=(%g,%g)",
				budget.viewportWidth,budget.viewportHeight,budget.viewportOriginX,budget.viewportOriginY)
		}
		return dst
	}
	normal, repeated := render(), render()
	painted := 0
	for y := 0; y < 18; y++ {
		for x := 0; x < 24; x++ {
			a := color.NRGBAModel.Convert(normal.At(x,y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(repeated.At(x,y)).(color.NRGBA)
			if a != b { t.Fatalf("repeated transformed render differs at (%d,%d): %#v != %#v",x,y,a,b) }
			if a.A != 0 { painted++ }
		}
	}
	if painted == 0 { t.Fatal("transformed nested viewport chain produced an empty clip") }
	if painted >= 24*18 { t.Fatalf("transformed nested viewport chain did not constrain output: %d pixels",painted) }

	dst := image.NewRGBA(image.Rect(0,0,24,18))
	for i := range dst.Pix { dst.Pix[i] = 0x5a }
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels-1,
		viewportWidth: 37, viewportHeight: 41,
		viewportOriginX: 43, viewportOriginY: 47,
	}
	_, _, err = renderTreeWithBudget(root,dst,budget)
	if !errors.Is(err,ErrTemporaryPixelLimit) {
		t.Fatalf("allocation-limited transformed render error=%v, want %v",err,ErrTemporaryPixelLimit)
	}
	for i,v := range dst.Pix {
		if v != 0x5a { t.Fatalf("failed transformed render modified destination byte %d: %#x",i,v) }
	}
	if budget.usedPixels != maxTemporarySurfacePixels-1 {
		t.Fatalf("failed transformed render changed caller pixel baseline: %d",budget.usedPixels)
	}
	if budget.activeReferenceScopes != 0 {
		t.Fatalf("failed transformed render retained reference scopes: %d",budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 37 || budget.viewportHeight != 41 ||
		budget.viewportOriginX != 43 || budget.viewportOriginY != 47 {
		t.Fatalf("failed render did not restore caller viewport context: width=%g height=%g origin=(%g,%g)",
			budget.viewportWidth,budget.viewportHeight,budget.viewportOriginX,budget.viewportOriginY)
	}
}


// L1232: inherited/reset overflow on percentage-sized nested viewports must
// preserve each viewport's own clipping boundary and the outer percentage basis.
func TestNestedClipPathPercentageViewportOverflowInheritancePixelEdges(t *testing.T) {
	cases := []struct {
		name string
		innerOverflow string
		wantOutsideInner bool
	}{
		{name: "inherit outer hidden", innerOverflow: "inherit"},
		{name: "explicit hidden", innerOverflow: "hidden"},
		{name: "explicit visible", innerOverflow: "visible", wantOutsideInner: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs><clipPath id="nested-percent" clipPathUnits="userSpaceOnUse">
					<svg x="25%" y="25%" width="50%" height="50%" viewBox="0 0 10 8" overflow="hidden">
						<svg x="20%" y="25%" width="80%" height="75%" viewBox="0 0 8 6"
							style="overflow:` + tc.innerOverflow + `">
							<rect x="-2" y="-2" width="12" height="10"/>
						</svg>
					</svg>
				</clipPath></defs>
				<rect width="20" height="16" fill="red" clip-path="url(#nested-percent)"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parse nested percentage overflow: %v", err) }
			dst := image.NewRGBA(image.Rect(0, 0, 20, 16))
			budget := &temporarySurfaceBudget{}
			if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
				t.Fatalf("render nested percentage overflow: %v", err)
			}
			painted := func(x, y int) bool {
				return color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA).A != 0
			}
			// The outer viewport resolves to [5,15) x [4,12). The inner
			// viewport resolves within its 10x8 viewBox to [7,15) x [6,12).
			for _, p := range []image.Point{{10, 8}, {14, 10}} {
				if !painted(p.X, p.Y) {
					t.Errorf("expected interior pixel %v to be clipped in", p)
				}
			}
			if got := painted(6, 8); got != tc.wantOutsideInner {
				t.Errorf("pixel outside inner but inside outer viewport = %v, want %v",
					got, tc.wantOutsideInner)
			}
			for _, p := range []image.Point{{4, 8}, {15, 8}, {10, 3}, {10, 12}} {
				if painted(p.X, p.Y) {
					t.Errorf("pixel %v escaped outer viewport clipping", p)
				}
			}
			if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
				t.Errorf("nested percentage clip leaked resources: pixels=%d scopes=%d",
					budget.usedPixels, budget.activeReferenceScopes)
			}
		})
	}
}


// L1233: a descendant allocation failure during nested ClipPath evaluation
// must restore viewport state before a subsequent percentage-sized sibling
// is rendered on a clean retry.
func TestNestedClipPathDescendantFailureRestoresPercentageViewportBasis(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20"
		viewBox="10 20 15 10" preserveAspectRatio="none">
		<defs><clipPath id="failing-nested-viewport" clipPathUnits="userSpaceOnUse">
			<svg x="20%" y="10%" width="60%" height="80%" viewBox="100 200 12 8"
				preserveAspectRatio="xMaxYMin meet" overflow="hidden">
				<svg x="25%" y="25%" width="75%" height="75%" viewBox="-5 7 6 4"
					preserveAspectRatio="none" overflow="hidden">
					<rect x="-8" y="-8" width="24" height="20"/>
				</svg>
			</svg>
		</clipPath></defs>
		<rect x="10" y="20" width="15" height="10" fill="red"
			clip-path="url(#failing-nested-viewport)"/>
		<rect x="50%" y="10%" width="25%" height="30%" fill="blue"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested ClipPath failure fixture: %v", err)
	}

	render := func(budget *temporarySurfaceBudget) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 30, 20))
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render nested ClipPath retry: %v", err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("successful retry leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 0 || budget.viewportHeight != 0 ||
			budget.viewportOriginX != 0 || budget.viewportOriginY != 0 {
			t.Fatalf("successful retry did not restore zero caller viewport: width=%g height=%g origin=(%g,%g)",
				budget.viewportWidth, budget.viewportHeight,
				budget.viewportOriginX, budget.viewportOriginY)
		}
		return dst
	}

	baseline := render(&temporarySurfaceBudget{})
	failedDst := image.NewRGBA(image.Rect(0, 0, 30, 20))
	for i := range failedDst.Pix { failedDst.Pix[i] = 0x6b }
	failedBudget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 1,
		viewportWidth: 37, viewportHeight: 41,
		viewportOriginX: 43, viewportOriginY: 47,
	}
	_, _, err = renderTreeWithBudget(root, failedDst, failedBudget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested descendant failure = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	for i, value := range failedDst.Pix {
		if value != 0x6b {
			t.Fatalf("failed nested render modified destination byte %d: %#x", i, value)
		}
	}
	if failedBudget.usedPixels != maxTemporarySurfacePixels-1 {
		t.Fatalf("failed nested render changed caller pixel baseline: %d", failedBudget.usedPixels)
	}
	if failedBudget.activeReferenceScopes != 0 {
		t.Fatalf("failed nested render retained reference scopes: %d", failedBudget.activeReferenceScopes)
	}
	if failedBudget.viewportWidth != 37 || failedBudget.viewportHeight != 41 ||
		failedBudget.viewportOriginX != 43 || failedBudget.viewportOriginY != 47 {
		t.Fatalf("failed nested render did not restore caller viewport: width=%g height=%g origin=(%g,%g)",
			failedBudget.viewportWidth, failedBudget.viewportHeight,
			failedBudget.viewportOriginX, failedBudget.viewportOriginY)
	}

	retried := render(&temporarySurfaceBudget{})
	for y := 0; y < 20; y++ {
		for x := 0; x < 30; x++ {
			a := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(retried.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("retry differs from clean baseline at (%d,%d): %#v != %#v", x, y, a, b)
			}
		}
	}
	// The following percentage-sized blue sibling must paint after the
	// failed attempt/retry, proving the root viewport basis is still intact.
	sibling := color.NRGBAModel.Convert(retried.At(20, 4)).(color.NRGBA)
	if sibling.B < 180 || sibling.R > 50 || sibling.A < 240 {
		t.Fatalf("following percentage sibling pixel = %#v, want opaque blue", sibling)
	}
}


// L1234: failures in a later consumer of a shared nested percentage ClipPath
// must not damage an earlier committed consumer or leak viewport/reference
// state; after removing synthetic budget pressure both consumers can retry.
func TestSharedNestedPercentageClipPathLaterConsumerFailureIsolation(t *testing.T) {
	target := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red", "clip-path": "url(#outer)",
		}},
		{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue", "clip-path": "url(#outer)",
		}},
	}}
	outer := &svgNode{name: "clipPath", children: []*svgNode{
		{name: "svg", attrs: map[string]string{
			"x": "25%", "y": "10%", "width": "75%", "height": "80%",
			"viewBox": "10 20 1 1", "preserveAspectRatio": "none", "overflow": "hidden",
		}, children: []*svgNode{
			{name: "svg", attrs: map[string]string{
				"x": "20%", "y": "25%", "width": "80%", "height": "75%",
				"viewBox": "-5 7 1 1", "preserveAspectRatio": "none", "overflow": "hidden",
			}, children: []*svgNode{{name: "rect", attrs: map[string]string{
				"x": "-1", "y": "-1", "width": "3", "height": "3",
			}}}},
		}},
	}}
	ids := map[string]*svgNode{"outer": outer}
	clipStack := make(map[string]bool)
	// The first consumer needs five temporary allocations in this nested
	// structure; fail the second consumer's first target-layer allocation.
	baseline := maxTemporarySurfacePixels - 6
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		viewportWidth: 7, viewportHeight: 9,
		viewportOriginX: 11, viewportOriginY: 13,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later shared consumer error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	got := color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
	if got.R < 200 || got.B != 0 || got.A < 240 {
		t.Fatalf("later consumer failure damaged committed first consumer: %#v", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel accounting after later failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(clipStack) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("nested reference state leaked: stack=%#v scopes=%d", clipStack, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
		budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
		t.Fatalf("later failure changed caller viewport: %#v", budget)
	}

	budget.usedPixels = 0
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("retry shared nested percentage consumers: %v", err)
	}
	got = color.NRGBAModel.Convert(dst.At(0, 0)).(color.NRGBA)
	if got.B < 200 || got.R != 0 || got.A < 240 {
		t.Fatalf("second consumer did not replace first consumer after retry: %#v", got)
	}
	if budget.usedPixels != 0 || len(clipStack) != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("retry leaked resources: pixels=%d stack=%#v scopes=%d",
			budget.usedPixels, clipStack, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 7 || budget.viewportHeight != 9 ||
		budget.viewportOriginX != 11 || budget.viewportOriginY != 13 {
		t.Fatalf("retry changed caller viewport: %#v", budget)
	}
}


// L1235: a ClipPath reference cycle reached beneath nested percentage SVG
// viewports must terminate fail-closed, release all reference/viewport state,
// and leave later consumers and ordinary percentage siblings renderable.
func TestNestedPercentageViewportClipReferenceCycleIsolatedFromSiblings(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
		viewBox="10 20 24 16" preserveAspectRatio="none">
		<defs>
			<clipPath id="outer" clipPathUnits="userSpaceOnUse">
				<svg x="10%" y="10%" width="80%" height="80%" viewBox="100 200 12 8"
					preserveAspectRatio="none" overflow="hidden">
					<svg x="20%" y="25%" width="75%" height="75%" viewBox="-5 7 8 6"
						preserveAspectRatio="none" overflow="hidden">
						<rect x="-10" y="-10" width="30" height="30" clip-path="url(#inner)"/>
					</svg>
				</svg>
			</clipPath>
			<clipPath id="inner" clipPathUnits="userSpaceOnUse">
				<svg x="15%" y="20%" width="70%" height="70%" viewBox="3 4 10 8"
					preserveAspectRatio="none" overflow="hidden">
					<rect x="-5" y="-5" width="30" height="30" clip-path="url(#outer)"/>
				</svg>
			</clipPath>
		</defs>
		<rect width="24" height="16" fill="red" clip-path="url(#outer)"/>
		<rect width="24" height="16" fill="green" clip-path="url(#outer)"/>
		<rect x="50%" y="50%" width="25%" height="25%" fill="blue"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested percentage cycle fixture: %v", err)
	}

	render := func() *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
		budget := &temporarySurfaceBudget{
			viewportWidth: 31, viewportHeight: 29,
			viewportOriginX: 17, viewportOriginY: 19,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render nested percentage cycle fixture: %v", err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("cycle render leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 31 || budget.viewportHeight != 29 ||
			budget.viewportOriginX != 17 || budget.viewportOriginY != 19 {
			t.Fatalf("cycle render did not restore caller viewport: %#v", budget)
		}
		return dst
	}

	first, second := render(), render()
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			a := color.NRGBAModel.Convert(first.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(second.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("cycle render is nondeterministic at (%d,%d): %#v != %#v", x, y, a, b)
			}
			// Both clipped consumers must fail closed rather than paint red or
			// green through a recursive reference.
			if a.R > 40 || a.G > 40 {
				t.Fatalf("cyclic ClipPath painted a clipped consumer at (%d,%d): %#v", x, y, a)
			}
		}
	}
	blue := color.NRGBAModel.Convert(first.At(15, 10)).(color.NRGBA)
	if blue.B < 180 || blue.R > 50 || blue.G > 50 || blue.A < 240 {
		t.Fatalf("ordinary percentage sibling after cyclic consumers = %#v, want opaque blue", blue)
	}
}


// L1236: transformed cyclic ClipPath references under mixed nested viewport
// mappings must fail closed without affecting an independent valid consumer.
func TestTransformedClipCycleUnderMixedViewportMappingsPreservesIndependentConsumer(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
		viewBox="10 20 24 16" preserveAspectRatio="none">
		<defs>
			<clipPath id="outer" clipPathUnits="userSpaceOnUse"
				transform="translate(0.5 0.25) rotate(2)">
				<svg x="10%" y="10%" width="80%" height="80%" viewBox="100 200 12 8"
					preserveAspectRatio="xMidYMid meet" overflow="hidden">
					<svg x="20%" y="25%" width="75%" height="75%" viewBox="-5 7 8 6"
						preserveAspectRatio="xMaxYMin slice" overflow="hidden">
						<rect x="-10" y="-10" width="30" height="30" clip-path="url(#inner)"/>
					</svg>
				</svg>
			</clipPath>
			<clipPath id="inner" clipPathUnits="userSpaceOnUse"
				transform="translate(-0.25 0.5) scale(0.95)">
				<svg x="15%" y="20%" width="70%" height="70%" viewBox="3 4 10 8"
					preserveAspectRatio="xMinYMax slice" overflow="hidden">
					<rect x="-5" y="-5" width="30" height="30" clip-path="url(#outer)"/>
				</svg>
			</clipPath>
			<clipPath id="safe" clipPathUnits="userSpaceOnUse"
				transform="translate(0.25 0.25) scale(0.9)">
				<rect width="8" height="8"/>
			</clipPath>
		</defs>
		<rect width="24" height="16" fill="red" clip-path="url(#outer)"/>
		<rect width="24" height="16" fill="green" clip-path="url(#outer)"/>
		<rect width="4" height="4" fill="yellow" clip-path="url(#safe)"/>
		<rect x="50%" y="50%" width="25%" height="25%" fill="blue"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse transformed nested cycle fixture: %v", err)
	}
	render := func() *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
		budget := &temporarySurfaceBudget{
			viewportWidth: 31, viewportHeight: 29,
			viewportOriginX: 17, viewportOriginY: 19,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render transformed nested cycle fixture: %v", err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("transformed cycle leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 31 || budget.viewportHeight != 29 ||
			budget.viewportOriginX != 17 || budget.viewportOriginY != 19 {
			t.Fatalf("transformed cycle did not restore caller viewport: %#v", budget)
		}
		return dst
	}
	first, second := render(), render()
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			a := color.NRGBAModel.Convert(first.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(second.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("transformed cycle render differs at (%d,%d): %#v != %#v", x, y, a, b)
			}
			inIndependentConsumer := x < 5 && y < 5
			inBlueSibling := x >= 12 && x < 18 && y >= 8 && y < 12
			if !inIndependentConsumer && !inBlueSibling && (a.R > 40 || a.G > 40) {
				t.Fatalf("cyclic consumers painted unexpected red/green at (%d,%d): %#v", x, y, a)
			}
		}
	}
	safe := color.NRGBAModel.Convert(first.At(1, 1)).(color.NRGBA)
	if safe.R < 180 || safe.G < 180 || safe.B > 80 || safe.A < 240 {
		t.Fatalf("independent transformed ClipPath consumer = %#v, want opaque yellow", safe)
	}
	blue := color.NRGBAModel.Convert(first.At(15, 10)).(color.NRGBA)
	if blue.B < 180 || blue.R > 50 || blue.G > 50 || blue.A < 240 {
		t.Fatalf("percentage sibling after transformed cycle = %#v, want opaque blue", blue)
	}
}


// L1237: target transforms and paint-order changes must not let a cyclic
// transformed ClipPath contaminate an independent valid consumer.
func TestTargetTransformsWithCyclicClipArePaintOrderIndependent(t *testing.T) {
	renderScene := func(reverse bool) *image.RGBA {
		t.Helper()
		cycleTargets := `<rect x="1" y="1" width="20" height="12" fill="red"
			transform="translate(0.5 0.25) rotate(3 10 7)" clip-path="url(#outer)"/>
			<rect x="1" y="1" width="20" height="12" fill="green"
			transform="translate(-0.25 0.5) scale(0.98)" clip-path="url(#outer)"/>`
		if reverse {
			cycleTargets = `<rect x="1" y="1" width="20" height="12" fill="green"
				transform="translate(-0.25 0.5) scale(0.98)" clip-path="url(#outer)"/>
				<rect x="1" y="1" width="20" height="12" fill="red"
				transform="translate(0.5 0.25) rotate(3 10 7)" clip-path="url(#outer)"/>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
			viewBox="10 20 24 16" preserveAspectRatio="none">
			<defs>
				<clipPath id="outer" clipPathUnits="userSpaceOnUse"
					transform="translate(0.5 0.25) rotate(2)">
					<svg x="10%" y="10%" width="80%" height="80%" viewBox="100 200 12 8"
						preserveAspectRatio="xMidYMid meet" overflow="hidden">
						<rect width="12" height="8" clip-path="url(#inner)"/>
					</svg>
				</clipPath>
				<clipPath id="inner" clipPathUnits="userSpaceOnUse"
					transform="translate(-0.25 0.5) scale(0.95)">
					<svg x="15%" y="20%" width="70%" height="70%" viewBox="3 4 10 8"
						preserveAspectRatio="xMinYMax slice" overflow="hidden">
						<rect width="10" height="8" clip-path="url(#outer)"/>
					</svg>
				</clipPath>
				<clipPath id="safe" clipPathUnits="userSpaceOnUse"
					transform="translate(0.25 0.25) rotate(1)">
					<rect width="8" height="8"/>
				</clipPath>
			</defs>` + cycleTargets + `
			<rect x="1" y="1" width="6" height="6" fill="yellow"
				transform="translate(1 0) rotate(2 4 4)" clip-path="url(#safe)"/>
			<rect x="50%" y="50%" width="25%" height="25%" fill="blue"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse paint-order fixture: %v", err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
		budget := &temporarySurfaceBudget{
			viewportWidth: 31, viewportHeight: 29,
			viewportOriginX: 17, viewportOriginY: 19,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render paint-order fixture: %v", err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("paint-order render leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 31 || budget.viewportHeight != 29 ||
			budget.viewportOriginX != 17 || budget.viewportOriginY != 19 {
			t.Fatalf("paint-order render changed caller viewport: %#v", budget)
		}
		return dst
	}

	forward, reverse := renderScene(false), renderScene(true)
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			a := color.NRGBAModel.Convert(forward.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(reverse.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("reordering cyclic transformed consumers changed pixel (%d,%d): %#v != %#v",
					x, y, a, b)
			}
		}
	}
	yellow := color.NRGBAModel.Convert(forward.At(4, 4)).(color.NRGBA)
	if yellow.R < 180 || yellow.G < 180 || yellow.B > 80 || yellow.A < 240 {
		t.Fatalf("independent target-transformed ClipPath consumer = %#v, want opaque yellow", yellow)
	}
	blue := color.NRGBAModel.Convert(forward.At(15, 10)).(color.NRGBA)
	if blue.B < 180 || blue.R > 50 || blue.G > 50 || blue.A < 240 {
		t.Fatalf("percentage sibling after transformed cycle = %#v, want opaque blue", blue)
	}
}


// L1238: transform-list order must preserve matrix composition semantics.
// The two equivalent target transform lists render identically even while a
// cyclic ClipPath is encountered; a deliberately non-equivalent order remains
// distinguishable and must not inherit state from the failed cycle.
func TestEquivalentTargetTransformOrdersRemainStableAroundClipCycle(t *testing.T) {
	render := func(targetTransform string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
			viewBox="0 0 24 16" preserveAspectRatio="none">
			<defs>
				<clipPath id="outer" clipPathUnits="userSpaceOnUse">
					<rect width="20" height="12" clip-path="url(#inner)"/>
				</clipPath>
				<clipPath id="inner" clipPathUnits="userSpaceOnUse">
					<rect width="20" height="12" clip-path="url(#outer)"/>
				</clipPath>
				<clipPath id="safe" clipPathUnits="userSpaceOnUse">
					<rect width="20" height="12"/>
				</clipPath>
			</defs>
			<rect width="20" height="12" fill="red" clip-path="url(#outer)"/>
			<rect x="1" y="1" width="4" height="4" fill="yellow"
				transform="` + targetTransform + `" clip-path="url(#safe)"/>
			<rect x="50%" y="50%" width="25%" height="25%" fill="blue"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse transform-order cycle fixture (%s): %v", targetTransform, err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 24, 16))
		budget := &temporarySurfaceBudget{
			viewportWidth: 27, viewportHeight: 25,
			viewportOriginX: 9, viewportOriginY: 11,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render transform-order cycle fixture (%s): %v", targetTransform, err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("transform-order render leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 27 || budget.viewportHeight != 25 ||
			budget.viewportOriginX != 9 || budget.viewportOriginY != 11 {
			t.Fatalf("transform-order render changed caller viewport: %#v", budget)
		}
		return dst
	}
	equivalentA := "translate(2 1) scale(2)"
	equivalentB := "scale(2) translate(1 0.5)"
	nonEquivalent := "scale(2) translate(2 1)"

	matrixA, err := parseTransformList(equivalentA)
	if err != nil {
		t.Fatalf("parse first equivalent transform list: %v", err)
	}
	matrixB, err := parseTransformList(equivalentB)
	if err != nil {
		t.Fatalf("parse second equivalent transform list: %v", err)
	}
	if matrixA != matrixB {
		t.Fatalf("mathematically equivalent transform lists differ: %#v != %#v", matrixA, matrixB)
	}
	matrixControl, err := parseTransformList(nonEquivalent)
	if err != nil {
		t.Fatalf("parse non-equivalent transform list: %v", err)
	}
	if matrixA == matrixControl {
		t.Fatalf("non-equivalent transform order unexpectedly produced same matrix: %#v", matrixA)
	}

	imageA := render(equivalentA)
	imageB := render(equivalentB)
	control := render(nonEquivalent)
	yellowPixels := 0
	controlDiffers := false
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			a := color.NRGBAModel.Convert(imageA.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(imageB.At(x, y)).(color.NRGBA)
			c := color.NRGBAModel.Convert(control.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("equivalent transform orders differ at (%d,%d): %#v != %#v", x, y, a, b)
			}
			if a.R > 180 && a.G > 180 && a.B < 80 && a.A > 240 {
				yellowPixels++
			}
			if a != c {
				controlDiffers = true
			}
		}
	}
	if yellowPixels == 0 {
		t.Fatal("independent transformed ClipPath consumer painted no yellow pixels")
	}
	if !controlDiffers {
		t.Fatal("non-equivalent transform order did not change rendered output")
	}
	blue := color.NRGBAModel.Convert(imageA.At(15, 10)).(color.NRGBA)
	if blue.B < 180 || blue.R > 50 || blue.G > 50 || blue.A < 240 {
		t.Fatalf("percentage sibling after transform-order cycle = %#v, want opaque blue", blue)
	}
}


// L1239: matrix, skew, and centered rotation transforms on ClipPath elements
// must remain usable beside a cyclic reference, while malformed transform
// lists fail without leaking temporary surfaces or reference scopes.
func TestClipPathMatrixSkewAndCenteredRotationTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="20"
		viewBox="0 0 36 20" preserveAspectRatio="none">
		<defs>
			<clipPath id="cycleA" clipPathUnits="userSpaceOnUse">
				<rect width="8" height="8" clip-path="url(#cycleB)"/>
			</clipPath>
			<clipPath id="cycleB" clipPathUnits="userSpaceOnUse">
				<rect width="8" height="8" clip-path="url(#cycleA)"/>
			</clipPath>
			<clipPath id="matrixClip" clipPathUnits="userSpaceOnUse"
				transform="matrix(1 0 0 1 1 0)">
				<rect width="6" height="6"/>
			</clipPath>
			<clipPath id="skewXClip" clipPathUnits="userSpaceOnUse"
				transform="skewX(12)">
				<rect width="6" height="6"/>
			</clipPath>
			<clipPath id="skewYClip" clipPathUnits="userSpaceOnUse"
				transform="skewY(-8)">
				<rect width="6" height="6"/>
			</clipPath>
			<clipPath id="centerRotateClip" clipPathUnits="userSpaceOnUse"
				transform="rotate(18 3 3)">
				<rect width="6" height="6"/>
			</clipPath>
		</defs>
		<rect width="8" height="8" fill="red" clip-path="url(#cycleA)"/>
		<rect x="2" y="1" width="6" height="6" fill="yellow" clip-path="url(#matrixClip)"/>
		<rect x="10" y="1" width="6" height="6" fill="green" clip-path="url(#skewXClip)"/>
		<rect x="19" y="1" width="6" height="6" fill="purple" clip-path="url(#skewYClip)"/>
		<rect x="28" y="1" width="6" height="6" fill="orange" clip-path="url(#centerRotateClip)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse matrix/skew/centered rotation ClipPath fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 36, 20))
	budget := &temporarySurfaceBudget{
		viewportWidth: 41, viewportHeight: 37,
		viewportOriginX: 13, viewportOriginY: 17,
	}
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("render matrix/skew/centered rotation ClipPaths: %v", err)
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("valid transformed ClipPaths leaked resources: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 41 || budget.viewportHeight != 37 ||
		budget.viewportOriginX != 13 || budget.viewportOriginY != 17 {
		t.Fatalf("valid transformed ClipPaths changed caller viewport: %#v", budget)
	}
	regions := []struct {
		name string
		x0, x1 int
		want color.NRGBA
	}{
		{name: "matrix", x0: 2, x1: 9, want: color.NRGBA{R: 255, G: 255, A: 255}},
		{name: "skewX", x0: 10, x1: 18, want: color.NRGBA{G: 128, A: 255}},
		{name: "skewY", x0: 19, x1: 27, want: color.NRGBA{R: 128, B: 128, A: 255}},
		{name: "centered rotation", x0: 28, x1: 36, want: color.NRGBA{R: 255, G: 165, A: 255}},
	}
	for _, region := range regions {
		t.Run(region.name, func(t *testing.T) {
			found := false
			for y := 0; y < 10; y++ {
				for x := region.x0; x < region.x1; x++ {
					got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
					if got == region.want {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("no expected %s ClipPath pixels found in x=[%d,%d)", region.name, region.x0, region.x1)
			}
		})
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 8; x++ {
			got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
			if got.R > 40 {
				t.Fatalf("cyclic ClipPath unexpectedly painted at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

// L1239: malformed and non-finite transforms on referenced ClipPaths must
// fail closed and leave the caller's reference/temporary state reusable.
func TestInvalidClipPathTransformsDoNotLeakReferenceState(t *testing.T) {
	for _, transform := range []string{
		"matrix(1 0 0 1 0)",
		"skewX(NaN)",
		"rotate(10 1)",
		"translate(1)scale(2)",
	} {
		t.Run(transform, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><clipPath id="bad" clipPathUnits="userSpaceOnUse" transform="` +
				transform + `"><rect width="8" height="8"/></clipPath></defs>
				<rect width="8" height="8" fill="red" clip-path="url(#bad)"/>
			</svg>`
			root, parseErr := parseSVG(strings.NewReader(src))
			if parseErr == nil {
				dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
				budget := &temporarySurfaceBudget{
					viewportWidth: 19, viewportHeight: 17,
					viewportOriginX: 5, viewportOriginY: 7,
				}
				_, _, renderErr := renderTreeWithBudget(root, dst, budget)
				if renderErr == nil {
					t.Fatalf("invalid ClipPath transform %q unexpectedly rendered", transform)
				}
				if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
					t.Fatalf("invalid transform leaked resources: pixels=%d scopes=%d",
						budget.usedPixels, budget.activeReferenceScopes)
				}
				if budget.viewportWidth != 19 || budget.viewportHeight != 17 ||
					budget.viewportOriginX != 5 || budget.viewportOriginY != 7 {
					t.Fatalf("invalid transform changed caller viewport: %#v", budget)
				}
			}
			// A parser-level rejection is also valid; either layer must reject
			// malformed transform syntax before it can paint the consumer.
		})
	}
}


// L1240: a ClipPath traversal error after an earlier sibling has painted must
// stop later siblings, unwind resource/reference state, and permit retry.
// The public Render API must not expose a partially rendered image on error.
func TestClipPathTraversalFailureAfterPaintedSiblingCanRetry(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"
		viewBox="0 0 12 8" preserveAspectRatio="none">
		<defs>
			<clipPath id="broken" clipPathUnits="userSpaceOnUse"
				transform="translate(NaN 0)">
				<rect width="4" height="4"/>
			</clipPath>
		</defs>
		<rect width="4" height="4" fill="blue"/>
		<rect x="4" width="4" height="4" fill="red" clip-path="url(#broken)"/>
		<rect x="8" width="4" height="4" fill="green"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse partial traversal failure fixture: %v", err)
	}

	budget := &temporarySurfaceBudget{
		viewportWidth: 23, viewportHeight: 19,
		viewportOriginX: 7, viewportOriginY: 11,
	}
	failed := image.NewRGBA(image.Rect(0, 0, 12, 8))
	_, _, err = renderTreeWithBudget(root, failed, budget)
	if err == nil {
		t.Fatal("renderTreeWithBudget() with malformed ClipPath transform unexpectedly succeeded")
	}
	blue := color.NRGBAModel.Convert(failed.At(1, 1)).(color.NRGBA)
	if blue.B < 240 || blue.R > 10 || blue.G > 10 || blue.A < 240 {
		t.Fatalf("first sibling was not painted before traversal failure: %#v", blue)
	}
	for _, point := range []struct {
		name string
		x, y int
	}{
		{name: "failing target", x: 5, y: 1},
		{name: "later sibling", x: 9, y: 1},
	} {
		got := color.NRGBAModel.Convert(failed.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("%s painted despite traversal failure: %#v", point.name, got)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("failed traversal leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 23 || budget.viewportHeight != 19 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 11 {
		t.Fatalf("failed traversal did not restore caller viewport: %#v", budget)
	}

	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	publicImage, publicErr := Render([]byte(src), opts)
	if publicErr == nil || publicImage != nil {
		t.Fatalf("Render() on partial traversal failure = (%v, %v), want (nil, error)",
			publicImage, publicErr)
	}

	var repairClip func(*svgNode) bool
	repairClip = func(node *svgNode) bool {
		if node == nil {
			return false
		}
		if node.attrs["id"] == "broken" {
			node.attrs["transform"] = "translate(0 0)"
			return true
		}
		for _, child := range node.children {
			if repairClip(child) {
				return true
			}
		}
		return false
	}
	if !repairClip(root) {
		t.Fatal("could not find broken ClipPath to repair for retry")
	}

	retried := image.NewRGBA(image.Rect(0, 0, 12, 8))
	if _, _, err := renderTreeWithBudget(root, retried, budget); err != nil {
		t.Fatalf("retry after repairing ClipPath using the same budget: %v", err)
	}
	for _, point := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{name: "first sibling", x: 1, y: 1, want: color.NRGBA{B: 255, A: 255}},
		{name: "repaired clipped target", x: 5, y: 1, want: color.NRGBA{R: 255, A: 255}},
		{name: "later sibling", x: 9, y: 1, want: color.NRGBA{G: 128, A: 255}},
	} {
		got := color.NRGBAModel.Convert(retried.At(point.x, point.y)).(color.NRGBA)
		if got != point.want {
			t.Fatalf("%s after retry = %#v, want %#v", point.name, got, point.want)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("successful retry leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 23 || budget.viewportHeight != 19 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 11 {
		t.Fatalf("successful retry did not restore caller viewport: %#v", budget)
	}
}


// L1241: a failure inside a nested use instance must unwind both use and
// ClipPath reference scopes so a later render can reuse the same definitions.
func TestNestedUseClipFailureAllowsLaterDefinitionReuse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"
		viewBox="0 0 16 8" preserveAspectRatio="none">
		<defs>
			<clipPath id="nested-bad" clipPathUnits="userSpaceOnUse"
				transform="translate(NaN 0)">
				<rect width="2" height="4"/>
			</clipPath>
			<g id="nested-clipped-shape">
				<rect width="2" height="4" fill="red"
					clip-path="url(#nested-bad)"/>
			</g>
			<g id="nested-shared">
				<rect width="2" height="4" fill="blue"/>
				<use href="#nested-clipped-shape" x="2"/>
			</g>
		</defs>
		<use href="#nested-shared"/>
		<use href="#nested-shared" x="8"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested use/ClipPath fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 29, viewportHeight: 23,
		viewportOriginX: 5, viewportOriginY: 7,
	}
	failed := image.NewRGBA(image.Rect(0, 0, 16, 8))
	if _, _, err := renderTreeWithBudget(root, failed, budget); err == nil {
		t.Fatal("nested use instance with invalid ClipPath unexpectedly rendered")
	}
	firstBlue := color.NRGBAModel.Convert(failed.At(1, 1)).(color.NRGBA)
	if firstBlue.B < 240 || firstBlue.R > 10 || firstBlue.G > 10 || firstBlue.A < 240 {
		t.Fatalf("outer use did not paint its leading sibling before nested failure: %#v", firstBlue)
	}
	for _, point := range []struct {
		name string
		x, y int
	}{
		{name: "nested clipped target", x: 3, y: 1},
		{name: "later outer use", x: 9, y: 1},
	} {
		got := color.NRGBAModel.Convert(failed.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("%s painted after nested use failure: %#v", point.name, got)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("nested use failure leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 29 || budget.viewportHeight != 23 ||
		budget.viewportOriginX != 5 || budget.viewportOriginY != 7 {
		t.Fatalf("nested use failure did not restore caller viewport: %#v", budget)
	}

	var repairClip func(*svgNode) bool
	repairClip = func(node *svgNode) bool {
		if node == nil {
			return false
		}
		if node.attrs["id"] == "nested-bad" {
			node.attrs["transform"] = "translate(0 0)"
			return true
		}
		for _, child := range node.children {
			if repairClip(child) {
				return true
			}
		}
		return false
	}
	if !repairClip(root) {
		t.Fatal("could not find nested ClipPath to repair")
	}

	retried := image.NewRGBA(image.Rect(0, 0, 16, 8))
	if _, _, err := renderTreeWithBudget(root, retried, budget); err != nil {
		t.Fatalf("reuse nested use/ClipPath definitions after repair: %v", err)
	}
	for _, point := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{name: "first outer-use sibling", x: 1, y: 1, want: color.NRGBA{B: 255, A: 255}},
		{name: "first nested-use target", x: 3, y: 1, want: color.NRGBA{R: 255, A: 255}},
		{name: "second outer-use sibling", x: 9, y: 1, want: color.NRGBA{B: 255, A: 255}},
		{name: "second nested-use target", x: 11, y: 1, want: color.NRGBA{R: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(retried.At(point.x, point.y)).(color.NRGBA)
		if got != point.want {
			t.Fatalf("%s after retry = %#v, want %#v", point.name, got, point.want)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("nested use retry leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 29 || budget.viewportHeight != 23 ||
		budget.viewportOriginX != 5 || budget.viewportOriginY != 7 {
		t.Fatalf("nested use retry did not restore caller viewport: %#v", budget)
	}
}


// L1242: outer and inner use instances compose their own affine transforms
// independently, including after an earlier failed ClipPath traversal.
func TestNestedUseClipFailurePreservesInstanceAffineTransforms(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8"
		viewBox="0 0 20 8" preserveAspectRatio="none">
		<defs>
			<clipPath id="affine-bad" clipPathUnits="userSpaceOnUse"
				transform="translate(NaN 0)">
				<rect width="1" height="4"/>
			</clipPath>
			<g id="affine-clipped-shape">
				<rect width="1" height="4" fill="red"
					clip-path="url(#affine-bad)"/>
			</g>
			<g id="affine-shared">
				<rect width="1" height="4" fill="blue"/>
				<use href="#affine-clipped-shape" x="2"
					transform="matrix(2 0 0 2 0 0)"/>
			</g>
		</defs>
		<use href="#affine-shared" x="1" transform="translate(1 0)"/>
		<use href="#affine-shared" x="10" transform="translate(1 0)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse nested affine use/ClipPath fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 31, viewportHeight: 27,
		viewportOriginX: 4, viewportOriginY: 6,
	}
	failed := image.NewRGBA(image.Rect(0, 0, 20, 8))
	if _, _, err := renderTreeWithBudget(root, failed, budget); err == nil {
		t.Fatal("nested affine use with invalid ClipPath unexpectedly rendered")
	}
	for _, point := range []struct {
		name string
		x, y int
	}{
		{name: "first transformed leading sibling", x: 2, y: 1},
	} {
		got := color.NRGBAModel.Convert(failed.At(point.x, point.y)).(color.NRGBA)
		if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
			t.Fatalf("%s was not painted before nested failure: %#v", point.name, got)
		}
	}
	for _, point := range []struct {
		name string
		x, y int
	}{
		{name: "first nested clipped target", x: 6, y: 1},
		{name: "second outer use", x: 11, y: 1},
	} {
		got := color.NRGBAModel.Convert(failed.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("%s painted after affine nested failure: %#v", point.name, got)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("affine nested failure leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 31 || budget.viewportHeight != 27 ||
		budget.viewportOriginX != 4 || budget.viewportOriginY != 6 {
		t.Fatalf("affine nested failure did not restore caller viewport: %#v", budget)
	}

	var repairClip func(*svgNode) bool
	repairClip = func(node *svgNode) bool {
		if node == nil {
			return false
		}
		if node.attrs["id"] == "affine-bad" {
			node.attrs["transform"] = "translate(0 0)"
			return true
		}
		for _, child := range node.children {
			if repairClip(child) {
				return true
			}
		}
		return false
	}
	if !repairClip(root) {
		t.Fatal("could not find affine ClipPath to repair")
	}

	retried := image.NewRGBA(image.Rect(0, 0, 20, 8))
	if _, _, err := renderTreeWithBudget(root, retried, budget); err != nil {
		t.Fatalf("retry transformed nested use instances after repair: %v", err)
	}
	for _, point := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{name: "first transformed blue sibling", x: 2, y: 1, want: color.NRGBA{B: 255, A: 255}},
		{name: "first scaled red target", x: 6, y: 1, want: color.NRGBA{R: 255, A: 255}},
		{name: "second transformed blue sibling", x: 11, y: 1, want: color.NRGBA{B: 255, A: 255}},
		{name: "second scaled red target", x: 15, y: 1, want: color.NRGBA{R: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(retried.At(point.x, point.y)).(color.NRGBA)
		if got != point.want {
			t.Fatalf("%s after affine retry = %#v, want %#v", point.name, got, point.want)
		}
	}
	for _, point := range []struct {
		name string
		x, y int
	}{
		{name: "outside first scaled target", x: 8, y: 1},
		{name: "outside second scaled target", x: 17, y: 1},
	} {
		got := color.NRGBAModel.Convert(retried.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("%s unexpectedly painted: %#v", point.name, got)
		}
	}
	if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
		t.Fatalf("affine nested retry leaked resources/reference scopes: pixels=%d scopes=%d",
			budget.usedPixels, budget.activeReferenceScopes)
	}
	if budget.viewportWidth != 31 || budget.viewportHeight != 27 ||
		budget.viewportOriginX != 4 || budget.viewportOriginY != 6 {
		t.Fatalf("affine nested retry did not restore caller viewport: %#v", budget)
	}
}


// L1243: equivalent affine transform lists on an outer use instance must
// remain equivalent when composed with a separately transformed nested use
// whose referenced subtree consumes a ClipPath.
func TestNestedUseClipEquivalentTransformCompositionOrders(t *testing.T) {
	render := func(outerTransform string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24"
			viewBox="0 0 40 24" preserveAspectRatio="none">
			<defs>
				<clipPath id="composition-clip" clipPathUnits="userSpaceOnUse">
					<rect width="32" height="16"/>
				</clipPath>
				<g id="composition-shape">
					<rect width="3" height="5" fill="red"
						clip-path="url(#composition-clip)"/>
				</g>
				<g id="composition-group">
					<rect width="2" height="3" fill="blue"/>
					<use href="#composition-shape" x="3"
						transform="translate(1 0) scale(1.5)"/>
				</g>
			</defs>
			<use href="#composition-group" x="4" y="2"
				transform="` + outerTransform + `"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse nested-use transform composition (%s): %v", outerTransform, err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 40, 24))
		budget := &temporarySurfaceBudget{
			viewportWidth: 43, viewportHeight: 37,
			viewportOriginX: 13, viewportOriginY: 17,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render nested-use transform composition (%s): %v", outerTransform, err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("nested-use composition leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 43 || budget.viewportHeight != 37 ||
			budget.viewportOriginX != 13 || budget.viewportOriginY != 17 {
			t.Fatalf("nested-use composition changed caller viewport: %#v", budget)
		}
		return dst
	}

	equivalentA := "translate(2 1) scale(2)"
	equivalentB := "scale(2) translate(1 0.5)"
	nonEquivalent := "scale(2) translate(2 1)"
	matrixA, err := parseTransformList(equivalentA)
	if err != nil {
		t.Fatalf("parse first equivalent outer transform: %v", err)
	}
	matrixB, err := parseTransformList(equivalentB)
	if err != nil {
		t.Fatalf("parse second equivalent outer transform: %v", err)
	}
	if matrixA != matrixB {
		t.Fatalf("equivalent outer transforms differ: %#v != %#v", matrixA, matrixB)
	}
	matrixControl, err := parseTransformList(nonEquivalent)
	if err != nil {
		t.Fatalf("parse non-equivalent outer transform: %v", err)
	}
	if matrixA == matrixControl {
		t.Fatalf("non-equivalent outer transform unexpectedly matches: %#v", matrixA)
	}

	imageA := render(equivalentA)
	imageB := render(equivalentB)
	control := render(nonEquivalent)
	redPixels := 0
	controlDiffers := false
	for y := 0; y < 24; y++ {
		for x := 0; x < 40; x++ {
			a := color.NRGBAModel.Convert(imageA.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(imageB.At(x, y)).(color.NRGBA)
			c := color.NRGBAModel.Convert(control.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("equivalent nested-use transform orders differ at (%d,%d): %#v != %#v",
					x, y, a, b)
			}
			if a.R > 180 && a.G < 80 && a.B < 80 && a.A > 240 {
				redPixels++
			}
			if a != c {
				controlDiffers = true
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("nested ClipPath consumer painted no red pixels")
	}
	if !controlDiffers {
		t.Fatal("non-equivalent outer transform order did not change nested clipped output")
	}
}


// L1244: an affine composition split between outer and inner use elements
// must match the same composition placed wholly on either instance. A later
// independent ClipPath consumer must remain stable and free of instance state.
func TestNestedUseClipAffineCompositionCanBeSplitAcrossInstances(t *testing.T) {
	render := func(outerTransform, innerTransform string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24"
			viewBox="0 0 40 24" preserveAspectRatio="none">
			<defs>
				<clipPath id="split-composition-clip" clipPathUnits="userSpaceOnUse">
					<rect width="24" height="16"/>
				</clipPath>
				<g id="split-composition-shape">
					<rect width="3" height="4" fill="red"
						clip-path="url(#split-composition-clip)"/>
				</g>
				<g id="split-composition-group">
					<use href="#split-composition-shape" transform="` + innerTransform + `"/>
				</g>
			</defs>
			<use href="#split-composition-group" transform="` + outerTransform + `"/>
			<rect x="30" y="2" width="4" height="4" fill="green"
				clip-path="url(#split-composition-clip)"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatalf("parse split affine composition outer=%q inner=%q: %v",
				outerTransform, innerTransform, err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 40, 24))
		budget := &temporarySurfaceBudget{
			viewportWidth: 47, viewportHeight: 39,
			viewportOriginX: 15, viewportOriginY: 19,
		}
		if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
			t.Fatalf("render split affine composition outer=%q inner=%q: %v",
				outerTransform, innerTransform, err)
		}
		if budget.usedPixels != 0 || budget.activeReferenceScopes != 0 {
			t.Fatalf("split affine composition leaked resources: pixels=%d scopes=%d",
				budget.usedPixels, budget.activeReferenceScopes)
		}
		if budget.viewportWidth != 47 || budget.viewportHeight != 39 ||
			budget.viewportOriginX != 15 || budget.viewportOriginY != 19 {
			t.Fatalf("split affine composition changed caller viewport: %#v", budget)
		}
		return dst
	}

	// T(2,1) * S(2) is identical to S(2) * T(1,0.5).
	outerOnly := render("translate(2 1) scale(2)", "")
	innerOnly := render("", "scale(2) translate(1 0.5)")
	splitAcrossInstances := render("translate(2 1)", "scale(2)")
	nonEquivalent := render("", "scale(2) translate(2 1)")

	redPixels := 0
	greenPixels := 0
	controlDiffers := false
	for y := 0; y < 24; y++ {
		for x := 0; x < 40; x++ {
			a := color.NRGBAModel.Convert(outerOnly.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(innerOnly.At(x, y)).(color.NRGBA)
			c := color.NRGBAModel.Convert(splitAcrossInstances.At(x, y)).(color.NRGBA)
			d := color.NRGBAModel.Convert(nonEquivalent.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("outer-only and inner-only equivalent composition differ at (%d,%d): %#v != %#v",
					x, y, a, b)
			}
			if a != c {
				t.Fatalf("equivalent composition split across instances differs at (%d,%d): %#v != %#v",
					x, y, a, c)
			}
			if a.R > 180 && a.G < 80 && a.B < 80 && a.A > 240 {
				redPixels++
			}
			if a.G > 80 && a.R < 80 && a.B < 80 && a.A > 240 {
				greenPixels++
			}
			if a != d {
				controlDiffers = true
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("nested ClipPath consumer painted no red pixels")
	}
	if greenPixels == 0 {
		t.Fatal("independent later ClipPath sibling painted no green pixels")
	}
	if !controlDiffers {
		t.Fatal("non-equivalent inner-use transform order did not change rendered output")
	}
	green := color.NRGBAModel.Convert(outerOnly.At(31, 3)).(color.NRGBA)
	if green.G < 120 || green.R > 30 || green.B > 30 || green.A < 240 {
		t.Fatalf("later independent clipped sibling = %#v, want opaque green", green)
	}
}


// L1245: objectBoundingBox ClipPaths on referenced geometry must be
// instantiated against each nested-use instance, not shared across instances.
func TestNestedUseObjectBoundingBoxClipUsesEachInstanceBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="24"
		viewBox="0 0 44 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="instance-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<rect id="instance-shape" width="8" height="6" fill="red"
				clip-path="url(#instance-half)"/>
			<g id="nested-instance">
				<use href="#instance-shape"/>
			</g>
		</defs>
		<use href="#nested-instance" x="2" y="2"/>
		<use href="#nested-instance" transform="translate(20 2) scale(2)"/>
		<rect x="32" y="16" width="8" height="4" fill="green"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 44, Height: 24})
	if err != nil {
		t.Fatalf("Render() nested objectBoundingBox instances: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance clipped interior", x: 4, y: 4, want: "red"},
		{name: "first instance clipped exterior", x: 8, y: 4, want: "transparent"},
		{name: "scaled instance clipped interior", x: 24, y: 8, want: "red"},
		{name: "scaled instance clipped exterior", x: 30, y: 8, want: "transparent"},
		{name: "later sibling clipped interior", x: 34, y: 17, want: "green"},
		{name: "later sibling clipped exterior", x: 38, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1246: objectBoundingBox normalization must use the referenced geometry's
// non-zero local origin before nested non-uniform instance transforms apply.
func TestNestedUseObjectBoundingBoxClipMapsNonZeroLocalBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="24"
		viewBox="0 0 44 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="offset-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="independent-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<rect id="offset-shape" x="4" y="3" width="8" height="6"
				fill="red" clip-path="url(#offset-half)"/>
			<g id="offset-inner">
				<use href="#offset-shape" transform="translate(4 2) scale(2 1)"/>
			</g>
		</defs>
		<use href="#offset-inner" transform="translate(2 1)"/>
		<rect x="34" y="15" width="8" height="6" fill="green"
			clip-path="url(#independent-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 44, Height: 24})
	if err != nil {
		t.Fatalf("Render() nested non-zero objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "normalized clip left edge", x: 15, y: 7, want: "red"},
		{name: "normalized clip near right edge", x: 21, y: 11, want: "red"},
		{name: "clip excludes right half", x: 23, y: 8, want: "transparent"},
		{name: "clip excludes translated left exterior", x: 13, y: 8, want: "transparent"},
		{name: "clip excludes top exterior", x: 18, y: 5, want: "transparent"},
		{name: "clip excludes bottom exterior", x: 18, y: 13, want: "transparent"},
		{name: "later sibling interior", x: 35, y: 17, want: "green"},
		{name: "later sibling clipped half", x: 39, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1247: objectBoundingBox on a use instance is computed from the complete
// referenced subtree, then applied consistently to every painted descendant.
func TestNestedUseObjectBoundingBoxClipUsesCompoundSubtreeBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="24"
		viewBox="0 0 72 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="compound-shape">
				<rect x="4" y="2" width="6" height="8" fill="red"/>
				<rect x="10" y="2" width="10" height="8" fill="blue"/>
			</g>
			<g id="compound-nested">
				<use href="#compound-shape"/>
			</g>
		</defs>
		<use href="#compound-nested" transform="translate(2 2)"
			clip-path="url(#compound-half)"/>
		<use href="#compound-nested" transform="translate(34 2) scale(1.5 1)"
			clip-path="url(#compound-half)"/>
		<rect x="2" y="16" width="8" height="4" fill="green"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 72, Height: 24})
	if err != nil {
		t.Fatalf("Render() compound nested objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance first descendant", x: 8, y: 5, want: "red"},
		{name: "first instance second descendant within shared clip", x: 13, y: 5, want: "blue"},
		{name: "first instance second descendant outside shared clip", x: 16, y: 5, want: "transparent"},
		{name: "scaled instance first descendant", x: 44, y: 5, want: "red"},
		{name: "scaled instance second descendant within shared clip", x: 50, y: 5, want: "blue"},
		{name: "scaled instance second descendant outside shared clip", x: 54, y: 5, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "green"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1248: display:none descendants must not enlarge a compound use instance's
// objectBoundingBox, while disjoint painted descendants jointly define it.
func TestNestedUseObjectBoundingBoxClipExcludesDisplayNoneDescendant(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="24"
		viewBox="0 0 72 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="sparse-compound">
				<rect x="2" y="2" width="4" height="8" fill="red"/>
				<rect x="8" y="2" width="8" height="8" fill="blue"/>
				<rect x="40" y="2" width="20" height="8" fill="yellow" display="none"/>
			</g>
			<g id="sparse-nested">
				<use href="#sparse-compound"/>
			</g>
		</defs>
		<use href="#sparse-nested" transform="translate(2 2)"
			clip-path="url(#compound-half)"/>
		<use href="#sparse-nested" transform="translate(30 2) scale(1.5 1)"
			clip-path="url(#compound-half)"/>
		<rect x="2" y="16" width="8" height="4" fill="green"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 72, Height: 24})
	if err != nil {
		t.Fatalf("Render() sparse nested objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance first painted descendant", x: 5, y: 6, want: "red"},
		{name: "first instance disjoint descendant intersects shared half", x: 10, y: 6, want: "blue"},
		{name: "first instance disjoint descendant beyond shared half", x: 14, y: 6, want: "transparent"},
		{name: "scaled instance first painted descendant", x: 36, y: 6, want: "red"},
		{name: "scaled instance disjoint descendant intersects shared half", x: 42, y: 6, want: "blue"},
		{name: "scaled instance disjoint descendant beyond shared half", x: 47, y: 6, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "green"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1249: visibility:hidden and opacity:0 suppress paint but retain geometry
// in the compound subtree's object bounding box.
func TestNestedUseObjectBoundingBoxClipRetainsInvisibleDescendantBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="24"
		viewBox="0 0 76 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="invisible-compound">
				<rect x="2" y="2" width="4" height="8" fill="red"/>
				<g visibility="hidden">
					<rect x="8" y="2" width="8" height="8" fill="purple"/>
				</g>
				<rect x="14" y="2" width="4" height="8" fill="blue"/>
				<g opacity="0">
					<rect x="20" y="2" width="12" height="8" fill="yellow"/>
				</g>
			</g>
			<g id="invisible-nested">
				<use href="#invisible-compound"/>
			</g>
		</defs>
		<use href="#invisible-nested" transform="translate(2 2)"
			clip-path="url(#compound-half)"/>
		<use href="#invisible-nested" transform="translate(34 2) scale(1.5 1)"
			clip-path="url(#compound-half)"/>
		<rect x="2" y="16" width="8" height="4" fill="green"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 76, Height: 24})
	if err != nil {
		t.Fatalf("Render() invisible nested objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance visible geometry before normalized midpoint", x: 5, y: 6, want: "red"},
		{name: "first instance visible descendant inside bounds from suppressed geometry", x: 17, y: 6, want: "blue"},
		{name: "first instance visible descendant beyond normalized midpoint", x: 19, y: 6, want: "transparent"},
		{name: "scaled instance visible geometry before normalized midpoint", x: 39, y: 6, want: "red"},
		{name: "scaled instance visible descendant inside bounds from suppressed geometry", x: 57, y: 6, want: "blue"},
		{name: "scaled instance visible descendant beyond normalized midpoint", x: 60, y: 6, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "green"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1250: a descendant can restore visibility beneath a hidden ancestor;
// both hidden and visible geometry still define the compound object bounds.
func TestNestedUseObjectBoundingBoxClipVisibilityOverrideKeepsAncestorBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="24"
		viewBox="0 0 76 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="visibility-compound">
				<rect x="2" y="2" width="4" height="8" fill="red"/>
				<g visibility="hidden">
					<rect x="8" y="2" width="12" height="8" fill="purple"/>
					<rect x="9" y="3" width="3" height="6" fill="green"
						visibility="visible"/>
				</g>
				<rect x="20" y="2" width="4" height="8" fill="blue"/>
			</g>
			<g id="visibility-nested">
				<use href="#visibility-compound"/>
			</g>
		</defs>
		<use href="#visibility-nested" transform="translate(2 2)"
			clip-path="url(#compound-half)"/>
		<use href="#visibility-nested" transform="translate(34 2) scale(1.5 1)"
			clip-path="url(#compound-half)"/>
		<rect x="2" y="16" width="8" height="4" fill="orange"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 76, Height: 24})
	if err != nil {
		t.Fatalf("Render() visibility override nested objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance visible geometry before hidden ancestor bounds", x: 5, y: 6, want: "red"},
		{name: "first instance visible override descendant inside shared half", x: 12, y: 6, want: "green"},
		{name: "first instance visible override descendant outside shared half", x: 15, y: 6, want: "transparent"},
		{name: "first instance later visible descendant beyond shared half", x: 22, y: 6, want: "transparent"},
		{name: "scaled instance visible geometry", x: 39, y: 6, want: "red"},
		{name: "scaled instance visibility override inside shared half", x: 50, y: 6, want: "green"},
		{name: "scaled instance beyond shared half", x: 55, y: 6, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "orange"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "green":
			if got.G < 120 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque green from visibility override", tc.name, tc.x, tc.y, got)
			}
		case "orange":
			if got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque orange", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1251: opacity on a referenced group suppresses its composited paint but
// its geometry remains part of the compound subtree's object bounding box.
func TestNestedUseObjectBoundingBoxClipIncludesZeroOpacityGroupGeometry(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="24"
		viewBox="0 0 76 24" preserveAspectRatio="none">
		<defs>
			<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="opacity-compound">
				<rect x="2" y="2" width="4" height="8" fill="red"/>
				<g opacity="0">
					<rect x="8" y="2" width="8" height="8" fill="yellow"/>
				</g>
				<rect x="12" y="2" width="4" height="8" fill="blue"/>
				<rect x="20" y="2" width="4" height="8" fill="purple"/>
			</g>
			<g id="opacity-nested">
				<use href="#opacity-compound"/>
			</g>
		</defs>
		<use href="#opacity-nested" transform="translate(2 2)"
			clip-path="url(#compound-half)"/>
		<use href="#opacity-nested" transform="translate(34 2) scale(1.5 1)"
			clip-path="url(#compound-half)"/>
		<rect x="2" y="16" width="8" height="4" fill="orange"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 76, Height: 24})
	if err != nil {
		t.Fatalf("Render() zero-opacity nested objectBoundingBox: %v", err)
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance red before full-bounds midpoint", x: 5, y: 6, want: "red"},
		{name: "zero-opacity group itself remains unpainted", x: 12, y: 6, want: "blue"},
		{name: "later blue descendant clipped by midpoint expanded by zero-opacity geometry", x: 14, y: 6, want: "transparent"},
		{name: "later purple descendant beyond midpoint", x: 22, y: 6, want: "transparent"},
		{name: "scaled instance red", x: 39, y: 6, want: "red"},
		{name: "scaled blue descendant within normalized half", x: 52, y: 6, want: "blue"},
		{name: "scaled blue descendant beyond normalized half", x: 54, y: 6, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "orange"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
			}
		case "orange":
			if got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque orange", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1252: opacity on an individual descendant and opacity on an ancestor
// group are distinct compositing operations, but neither removes geometry
// from the referenced subtree's objectBoundingBox.
func TestNestedUseObjectBoundingBoxClipSeparatesDescendantAndGroupOpacity(t *testing.T) {
	render := func(groupOpacity bool) *image.RGBA {
		t.Helper()
		invisible := `<rect x="8" y="2" width="8" height="8" fill="yellow" opacity="0"/>`
		if groupOpacity {
			invisible = `<g opacity="0"><rect x="8" y="2" width="8" height="8" fill="yellow"/></g>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="24"
			viewBox="0 0 76 24" preserveAspectRatio="none">
			<defs>
				<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="opacity-compound">
					<rect x="2" y="2" width="4" height="8" fill="red"/>
					` + invisible + `
					<rect x="12" y="2" width="4" height="8" fill="blue"/>
					<rect x="20" y="2" width="4" height="8" fill="purple"/>
				</g>
				<g id="opacity-nested"><use href="#opacity-compound"/></g>
			</defs>
			<use href="#opacity-nested" transform="translate(2 2)"
				clip-path="url(#compound-half)"/>
			<use href="#opacity-nested" transform="translate(34 2) scale(1.5 1)"
				clip-path="url(#compound-half)"/>
			<rect x="2" y="16" width="8" height="4" fill="orange"
				clip-path="url(#sibling-half)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 76, Height: 24})
		if err != nil {
			t.Fatalf("Render() nested objectBoundingBox groupOpacity=%v: %v", groupOpacity, err)
		}
		return img
	}

	individual := render(false)
	group := render(true)
	for y := 0; y < 24; y++ {
		for x := 0; x < 76; x++ {
			a := color.NRGBAModel.Convert(individual.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(group.At(x, y)).(color.NRGBA)
			if a != b {
				t.Fatalf("individual descendant opacity and ancestor group opacity differ at (%d,%d): %#v != %#v", x, y, a, b)
			}
		}
	}

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance visible geometry", x: 5, y: 6, want: "red"},
		{name: "first instance blue within bounds contributed by transparent descendant", x: 14, y: 6, want: "blue"},
		{name: "first instance blue beyond normalized midpoint", x: 17, y: 6, want: "transparent"},
		{name: "scaled instance visible geometry", x: 39, y: 6, want: "red"},
		{name: "scaled instance blue within shared half", x: 52, y: 6, want: "blue"},
		{name: "scaled instance blue beyond shared half", x: 55, y: 6, want: "transparent"},
		{name: "later independent sibling interior", x: 4, y: 17, want: "orange"},
		{name: "later independent sibling exterior", x: 8, y: 17, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(individual.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", tc.name, tc.x, tc.y, got)
			}
		case "blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
			}
		case "orange":
			if got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque orange", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1253: group opacity is applied once to the composited group, not once
// per overlapping descendant; all descendant geometry still defines the
// referenced subtree's objectBoundingBox.
func TestNestedUseObjectBoundingBoxGroupOpacityCompositesOverlappingSiblingsOnce(t *testing.T) {
	render := func(groupOpacity bool) *image.RGBA {
		t.Helper()
		overlap := `<g opacity="0.5">
			<rect x="6" y="2" width="8" height="8" fill="yellow"/>
			<rect x="10" y="2" width="8" height="8" fill="blue"/>
		</g>`
		if !groupOpacity {
			overlap = `<rect x="6" y="2" width="8" height="8" fill="yellow" opacity="0.5"/>
				<rect x="10" y="2" width="8" height="8" fill="blue" opacity="0.5"/>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24"
			viewBox="0 0 32 24" preserveAspectRatio="none">
			<defs>
				<clipPath id="compound-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="overlap-compound">
					<rect x="2" y="2" width="4" height="8" fill="red"/>
					` + overlap + `
					<rect x="22" y="2" width="4" height="8" fill="purple"/>
				</g>
				<g id="overlap-nested"><use href="#overlap-compound"/></g>
			</defs>
			<use href="#overlap-nested" clip-path="url(#compound-half)"/>
			<rect x="2" y="16" width="8" height="4" fill="orange"
				clip-path="url(#sibling-half)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil {
			t.Fatalf("Render() nested objectBoundingBox groupOpacity=%v: %v", groupOpacity, err)
		}
		return img
	}

	group := render(true)
	perDescendant := render(false)

	// The overlap at x=11 is inside the left half of the complete compound
	// bounds [2,26]. Group opacity must leave one half-alpha composited pixel;
	// applying the same opacity independently to both children stacks alpha.
	groupOverlap := color.NRGBAModel.Convert(group.At(11, 6)).(color.NRGBA)
	if groupOverlap.A < 110 || groupOverlap.A > 145 {
		t.Errorf("group-opacity overlap at (11,6) = %#v, want approximately 50%% alpha", groupOverlap)
	}
	if groupOverlap.B <= groupOverlap.G {
		t.Errorf("group-opacity overlap at (11,6) = %#v, want the top blue child after one group composite", groupOverlap)
	}
	descendantOverlap := color.NRGBAModel.Convert(perDescendant.At(11, 6)).(color.NRGBA)
	if descendantOverlap.A < 175 || descendantOverlap.A > 205 {
		t.Errorf("per-descendant-opacity overlap at (11,6) = %#v, want stacked alpha greater than group opacity", descendantOverlap)
	}
	if descendantOverlap == groupOverlap {
		t.Errorf("overlap compositing unexpectedly matches: group=%#v per-descendant=%#v", groupOverlap, descendantOverlap)
	}

	// The purple descendant extends the geometric bounds to x=26, so the
	// objectBoundingBox half-clip ends at x=14 even though purple does not
	// paint inside the clipped region. The later sibling must remain isolated.
	for _, tc := range []struct {
		name string
		img  *image.RGBA
		x, y int
		want string
	}{
		{name: "group-opacity overlap remains inside normalized half", img: group, x: 11, y: 6, want: "painted"},
		{name: "group-opacity descendant beyond normalized half", img: group, x: 15, y: 6, want: "transparent"},
		{name: "per-descendant overlap remains inside normalized half", img: perDescendant, x: 11, y: 6, want: "painted"},
		{name: "per-descendant later descendant beyond normalized half", img: perDescendant, x: 15, y: 6, want: "transparent"},
		{name: "later independent sibling interior", img: group, x: 4, y: 17, want: "orange"},
		{name: "later independent sibling exterior", img: group, x: 8, y: 17, want: "transparent"},
	} {
		got := color.NRGBAModel.Convert(tc.img.At(tc.x, tc.y)).(color.NRGBA)
		switch tc.want {
		case "painted":
			if got.A == 0 {
				t.Errorf("%s at (%d,%d) = %#v, want painted", tc.name, tc.x, tc.y, got)
			}
		case "orange":
			if got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque orange", tc.name, tc.x, tc.y, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
			}
		}
	}
}


// L1254: each transformed nested-use instance gets its own objectBoundingBox
// clip mapping and group-opacity compositing surface.
func TestNestedUseGroupOpacityObjectBoundsAreInstanceLocal(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="32"
		viewBox="0 0 96 32" preserveAspectRatio="none">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="sibling-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="instance-content">
				<rect x="2" y="2" width="4" height="8" fill="red"/>
				<g opacity="0.5">
					<rect x="6" y="2" width="8" height="8" fill="yellow"/>
					<rect x="10" y="2" width="8" height="8" fill="blue"/>
				</g>
				<rect x="22" y="2" width="4" height="8" fill="purple"/>
			</g>
			<g id="instance-nested"><use href="#instance-content"/></g>
		</defs>
		<use href="#instance-nested" transform="translate(2 2)"
			clip-path="url(#half)"/>
		<use href="#instance-nested" transform="translate(42 2) scale(1.5 1)"
			clip-path="url(#half)"/>
		<rect x="2" y="25" width="8" height="4" fill="orange"
			clip-path="url(#sibling-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 96, Height: 32})
	if err != nil {
		t.Fatalf("Render() transformed nested-use group opacity: %v", err)
	}

	// Both instance-local overlap samples are inside their own normalized
	// half-bounds. The overlapping opaque children are first composited as a
	// group and then receive the group's 50% opacity exactly once.
	for _, p := range []struct {
		name string
		x, y int
	}{
		{name: "unscaled nested-use overlap", x: 12, y: 6},
		{name: "scaled nested-use overlap", x: 60, y: 6},
	} {
		got := color.NRGBAModel.Convert(img.At(p.x, p.y)).(color.NRGBA)
		if got.A < 110 || got.A > 145 {
			t.Errorf("%s at (%d,%d) = %#v, want approximately 50%% alpha", p.name, p.x, p.y, got)
		}
		if got.B <= got.G {
			t.Errorf("%s at (%d,%d) = %#v, want top blue child", p.name, p.x, p.y, got)
		}
	}

	for _, p := range []struct {
		name string
		x, y int
		want string
	}{
		{name: "unscaled instance beyond its own half-bound", x: 17, y: 6, want: "transparent"},
		{name: "scaled instance beyond its own half-bound", x: 65, y: 6, want: "transparent"},
		{name: "unscaled instance painted interior", x: 5, y: 6, want: "red"},
		{name: "scaled instance painted interior", x: 47, y: 6, want: "red"},
		{name: "later independent sibling interior", x: 4, y: 27, want: "orange"},
		{name: "later independent sibling exterior", x: 8, y: 27, want: "transparent"},
	} {
		got := color.NRGBAModel.Convert(img.At(p.x, p.y)).(color.NRGBA)
		switch p.want {
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at (%d,%d) = %#v, want transparent", p.name, p.x, p.y, got)
			}
		case "red":
			if got.R < 180 || got.G > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque red", p.name, p.x, p.y, got)
			}
		case "orange":
			if got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240 {
				t.Errorf("%s at (%d,%d) = %#v, want opaque orange", p.name, p.x, p.y, got)
			}
		}
	}
}


// L1255: target-level clipping and clipping inside referenced content both
// constrain the referenced group, while nested group opacity is composited
// once over the surviving overlap.
func TestNestedUseGroupOpacityIntersectsTargetAndReferencedContentClips(t *testing.T) {
	render := func(targetClip bool, contentClip bool) *image.RGBA {
		t.Helper()
		target := ""
		if targetClip {
			target = ` clip-path="url(#target-window)"`
		}
		content := ""
		if contentClip {
			content = ` clip-path="url(#content-window)"`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20"
			viewBox="0 0 32 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="target-window" clipPathUnits="userSpaceOnUse">
					<rect x="8" y="2" width="12" height="12"/>
				</clipPath>
				<clipPath id="content-window" clipPathUnits="userSpaceOnUse">
					<rect x="4" y="2" width="12" height="12"/>
				</clipPath>
				<g id="clipped-content"` + content + `>
					<g opacity="0.5">
						<rect x="4" y="4" width="12" height="8" fill="yellow"/>
						<rect x="8" y="4" width="12" height="8" fill="blue"/>
					</g>
				</g>
				<g id="nested-clipped-content"><use href="#clipped-content"/></g>
			</defs>
			<use href="#nested-clipped-content"` + target + `/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 32, Height: 20})
		if err != nil {
			t.Fatalf("Render() targetClip=%v contentClip=%v: %v", targetClip, contentClip, err)
		}
		return img
	}

	targetOnly := render(true, false)
	contentOnly := render(false, true)
	both := render(true, true)

	// The target window is [8,20), the referenced-content window is [4,16),
	// and their intersection is [8,16). All samples are inside the painted
	// vertical band, away from antialiased edges.
	for _, p := range []struct {
		name string
		x    int
		want bool
	}{
		{name: "before target window", x: 6, want: false},
		{name: "inside both clip windows", x: 10, want: true},
		{name: "inside target but outside content clip", x: 18, want: false},
		{name: "inside content but outside target clip", x: 6, want: false},
		{name: "after both clip windows", x: 22, want: false},
	} {
		got := color.NRGBAModel.Convert(both.At(p.x, 7)).(color.NRGBA)
		if p.want && got.A == 0 {
			t.Errorf("%s at x=%d = %#v, want painted intersection", p.name, p.x, got)
		}
		if !p.want && got.A != 0 {
			t.Errorf("%s at x=%d = %#v, want clipped", p.name, p.x, got)
		}
	}

	// Within the intersection, the overlapping opaque siblings must be
	// composited together before the group's 50% opacity is applied.
	overlap := color.NRGBAModel.Convert(both.At(10, 7)).(color.NRGBA)
	if overlap.A < 110 || overlap.A > 145 {
		t.Errorf("intersection overlap at (10,7) = %#v, want approximately 50%% alpha", overlap)
	}
	if overlap.B <= overlap.G {
		t.Errorf("intersection overlap at (10,7) = %#v, want top blue child", overlap)
	}

	// The two single-clip controls ensure the intersection is not accidentally
	// produced by either clip alone.
	for _, p := range []struct {
		name string
		img  *image.RGBA
		x    int
	}{
		{name: "target clip alone reaches right-hand area", img: targetOnly, x: 18},
		{name: "content clip alone reaches left-hand area", img: contentOnly, x: 6},
	} {
		got := color.NRGBAModel.Convert(p.img.At(p.x, 7)).(color.NRGBA)
		if got.A == 0 {
			t.Errorf("%s at x=%d = %#v, want painted control region", p.name, p.x, got)
		}
	}
}


// L1256: target and referenced-content objectBoundingBox clips use distinct
// geometric frames even when the referenced subtree is instantiated through
// differently transformed nested-use consumers.
func TestNestedUseTargetAndContentObjectBoundsUseDistinctFrames(t *testing.T) {
	render := func(targetClip, contentClip bool) *image.RGBA {
		t.Helper()
		targetAttr := ""
		if targetClip {
			targetAttr = ` clip-path="url(#target-half)"`
		}
		contentAttr := ""
		if contentClip {
			contentAttr = ` clip-path="url(#content-half)"`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="24"
			viewBox="0 0 96 24" preserveAspectRatio="none">
			<defs>
				<clipPath id="target-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="content-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="inner-content"` + contentAttr + `>
					<g opacity="0.5">
						<rect x="10" y="2" width="10" height="10" fill="yellow"/>
						<rect x="10" y="2" width="10" height="10" fill="blue"/>
					</g>
				</g>
				<g id="outer-content">
					<use href="#inner-content"/>
					<rect x="30" y="2" width="10" height="10" fill="purple"/>
				</g>
				<g id="nested-outer"><use href="#outer-content"/></g>
			</defs>
			<use href="#nested-outer" transform="translate(2 2)"` + targetAttr + `/>
			<use href="#nested-outer" transform="translate(46 2) scale(0.8 1)"` + targetAttr + `/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 96, Height: 24})
		if err != nil {
			t.Fatalf("Render() targetClip=%v contentClip=%v: %v", targetClip, contentClip, err)
		}
		return img
	}

	targetOnly := render(true, false)
	contentOnly := render(false, true)
	both := render(true, true)

	// The inner group's non-zero-origin bounds are [10,20], so its half clip
	// ends at x=15. The outer referenced subtree also contains a sibling at
	// [30,40], making the outer target's bounds [10,40] and its half clip end
	// at x=25. Translation/scaling maps those separate frames per instance.
	for _, p := range []struct {
		name string
		x, y int
		want string
	}{
		{name: "first instance common-frame interior", x: 13, y: 7, want: "painted"},
		{name: "first instance target-only remainder", x: 18, y: 7, want: "transparent"},
		{name: "scaled instance common-frame interior", x: 57, y: 7, want: "painted"},
		{name: "scaled instance target-only remainder", x: 63, y: 7, want: "transparent"},
	} {
		got := color.NRGBAModel.Convert(both.At(p.x, p.y)).(color.NRGBA)
		if p.want == "painted" && (got.A < 110 || got.A > 145) {
			t.Errorf("%s at (%d,%d) = %#v, want approximately 50%% group alpha", p.name, p.x, p.y, got)
		}
		if p.want == "transparent" && got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want clipped", p.name, p.x, p.y, got)
		}
	}

	// Each single-clip control must retain the portion excluded by the other
	// frame: target-only reaches x=18/63, while content-only stops earlier.
	for _, p := range []struct {
		name string
		img  *image.RGBA
		x    int
		want bool
	}{
		{name: "first target-only control", img: targetOnly, x: 18, want: true},
		{name: "first content-only control", img: contentOnly, x: 18, want: false},
		{name: "scaled target-only control", img: targetOnly, x: 63, want: true},
		{name: "scaled content-only control", img: contentOnly, x: 63, want: false},
	} {
		got := color.NRGBAModel.Convert(p.img.At(p.x, 7)).(color.NRGBA)
		if p.want && got.A == 0 {
			t.Errorf("%s at x=%d = %#v, want painted", p.name, p.x, got)
		}
		if !p.want && got.A != 0 {
			t.Errorf("%s at x=%d = %#v, want clipped", p.name, p.x, got)
		}
	}
}


// L1257: multiple nested consumers of one referenced subtree retain
// instance-local target clips and group-opacity compositing surfaces.
func TestSharedNestedUseConsumersKeepClipAndOpacityStateInstanceLocal(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="112" height="28"
		viewBox="0 0 112 28" preserveAspectRatio="none">
		<defs>
			<clipPath id="target-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="content-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<g id="shared-painted-content">
				<g opacity="0.5">
					<rect x="10" y="3" width="10" height="10" fill="yellow"/>
					<rect x="10" y="3" width="10" height="10" fill="blue"/>
				</g>
			</g>
			<g id="shared-clipped-content" clip-path="url(#content-half)">
				<use href="#shared-painted-content"/>
			</g>
			<g id="shared-nested-consumer">
				<use href="#shared-clipped-content"/>
				<rect x="30" y="3" width="10" height="10" fill="purple"/>
			</g>
			<g id="later-independent">
				<rect x="10" y="17" width="10" height="8" fill="orange"/>
			</g>
		</defs>
		<use href="#shared-nested-consumer" transform="translate(2 1)"
			clip-path="url(#target-half)"/>
		<use href="#shared-nested-consumer" transform="translate(52 1) scale(0.75 1)"
			clip-path="url(#target-half)"/>
		<use href="#later-independent" transform="translate(2 1)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 112, Height: 28})
	if err != nil {
		t.Fatalf("Render() shared nested-use consumers: %v", err)
	}

	// Each consumer maps the inner [10,20] content frame independently.
	// The target frame spans [10,40], but the content half-clip restricts
	// painted pixels to the first half of the inner group.
	for _, p := range []struct {
		name string
		x, y int
	}{
		{name: "first consumer overlap", x: 14, y: 7},
		{name: "scaled consumer overlap", x: 60, y: 7},
	} {
		got := color.NRGBAModel.Convert(img.At(p.x, p.y)).(color.NRGBA)
		if got.A < 110 || got.A > 145 {
			t.Errorf("%s at (%d,%d) = %#v, want one approximately 50%% group composite", p.name, p.x, p.y, got)
		}
		if got.B <= got.G {
			t.Errorf("%s at (%d,%d) = %#v, want top blue child", p.name, p.x, p.y, got)
		}
	}

	// The second consumer's scale changes its local-to-device mapping. Its
	// content clip must not inherit the first consumer's device-space bounds.
	for _, p := range []struct {
		name string
		x, y int
	}{
		{name: "first consumer beyond content half", x: 19, y: 7},
		{name: "scaled consumer beyond content half", x: 62, y: 7},
		{name: "first consumer outside target half", x: 29, y: 7},
		{name: "scaled consumer outside target half", x: 72, y: 7},
	} {
		got := color.NRGBAModel.Convert(img.At(p.x, p.y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want transparent", p.name, p.x, p.y, got)
		}
	}

	// The independent later sibling is opaque and must not inherit either
	// shared consumer's clip or opacity state.
	for _, p := range []struct {
		name string
		x, y int
		want bool
	}{
		{name: "later sibling interior", x: 14, y: 21, want: true},
		{name: "later sibling exterior", x: 19, y: 21, want: false},
	} {
		got := color.NRGBAModel.Convert(img.At(p.x, p.y)).(color.NRGBA)
		if p.want && (got.R < 180 || got.G < 70 || got.B > 80 || got.A < 240) {
			t.Errorf("%s at (%d,%d) = %#v, want opaque orange", p.name, p.x, p.y, got)
		}
		if !p.want && got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want transparent", p.name, p.x, p.y, got)
		}
	}
}


// L1258: empty and zero-area descendants inside an established geometric
// frame must not perturb nested-use objectBoundingBox clip mapping.
func TestNestedUseObjectBoundsIgnoreEmptyAndContainedDegenerateDescendants(t *testing.T) {
	render := func(includeDegenerate bool) *image.RGBA {
		t.Helper()
		extra := ""
		if includeDegenerate {
			extra = `
				<g/>
				<path d=""/>
				<rect x="15" y="7" width="0" height="0"/>
				<path d="M15 8 L15 8"/>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20"
			viewBox="0 0 32 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="bounded-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>` + extra + `
				</g>
				<g id="nested-bounded-content">
					<use href="#bounded-content"/>
				</g>
			</defs>
			<use href="#nested-bounded-content" transform="translate(2 1)"
				clip-path="url(#half)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 32, Height: 20})
		if err != nil {
			t.Fatalf("Render() includeDegenerate=%v: %v", includeDegenerate, err)
		}
		return img
	}

	baseline := render(false)
	withDegenerate := render(true)

	// All degenerate geometry is either empty or located inside the existing
	// [10,20] x [3,13] frame. It must not enlarge or shift that frame, nor
	// create paint. Compare every pixel so the test catches subtle clip-map
	// changes as well as visible artifacts.
	for y := 0; y < baseline.Bounds().Dy(); y++ {
		for x := 0; x < baseline.Bounds().Dx(); x++ {
			want := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
			got := color.NRGBAModel.Convert(withDegenerate.At(x, y)).(color.NRGBA)
			if got != want {
				t.Errorf("degenerate descendants changed pixel (%d,%d): got %#v, baseline %#v", x, y, got, want)
				return
			}
		}
	}

	// Explicitly anchor the expected half-frame behavior and the one-time
	// group-opacity result, rather than relying only on image equivalence.
	inside := color.NRGBAModel.Convert(withDegenerate.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("valid clipped overlap at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(withDegenerate.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("outside objectBoundingBox half at (18,7) = %#v, want transparent", outside)
	}
}


// L1259: an empty/degenerate consumer of shared referenced content must not
// contaminate the objectBoundingBox mapping or opacity surface of a valid
// sibling consumer.
func TestNestedUseEmptyConsumerDoesNotContaminateValidSharedConsumer(t *testing.T) {
	render := func(includeEmptyConsumer bool) *image.RGBA {
		t.Helper()
		empty := ""
		if includeEmptyConsumer {
			// A zero scale collapses the referenced geometry to an empty
			// instance frame. It shares the same referenced subtree and clip
			// definition as the valid consumer below.
			empty = `
				<use href="#shared-content" transform="translate(72 1) scale(0)"
					clip-path="url(#half)"/>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"
			viewBox="0 0 40 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
			</defs>` + empty + `
			<use href="#shared-content" transform="translate(2 1)"
				clip-path="url(#half)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 40, Height: 20})
		if err != nil {
			t.Fatalf("Render() includeEmptyConsumer=%v: %v", includeEmptyConsumer, err)
		}
		return img
	}

	validOnly := render(false)
	emptyAndValid := render(true)
	for y := 0; y < validOnly.Bounds().Dy(); y++ {
		for x := 0; x < validOnly.Bounds().Dx(); x++ {
			want := color.NRGBAModel.Convert(validOnly.At(x, y)).(color.NRGBA)
			got := color.NRGBAModel.Convert(emptyAndValid.At(x, y)).(color.NRGBA)
			if got != want {
				t.Errorf("empty shared consumer changed valid render at (%d,%d): got %#v, baseline %#v", x, y, got, want)
				return
			}
		}
	}

	inside := color.NRGBAModel.Convert(emptyAndValid.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("valid consumer overlap at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(emptyAndValid.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("valid consumer outside half clip at (18,7) = %#v, want transparent", outside)
	}
}


// L1260: objectBoundingBox clipping on referenced instances with no
// non-degenerate geometry is characterized without assuming a fallback
// bounding box. Since these subtrees have no paint, clipping must not create
// pixels or turn an otherwise valid render into an error.
func TestObjectBoundsClipOnCompletelyEmptyReferencedInstances(t *testing.T) {
	tests := []struct {
		name string
		defs string
		ref  string
	}{
		{
			name: "empty group and path",
			defs: `<g id="empty-content"><g/><path d=""/></g>`,
			ref:  "empty-content",
		},
		{
			name: "zero-area rectangle and zero-length path",
			defs: `<g id="zero-content">
				<rect x="4" y="4" width="0" height="0"/>
				<path d="M6 6 L6 6"/>
			</g>`,
			ref: "zero-content",
		},
		{
			name: "nested empty referenced group",
			defs: `<g id="inner-empty"><g/><path d=""/></g>
				<g id="outer-empty"><use href="#inner-empty"/></g>`,
			ref: "outer-empty",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16"
				viewBox="0 0 24 16" preserveAspectRatio="none">
				<defs>
					<clipPath id="object-half" clipPathUnits="objectBoundingBox">
						<rect width="0.5" height="1"/>
					</clipPath>` + tc.defs + `
				</defs>
				<use href="#` + tc.ref + `" transform="translate(2 1)"
					clip-path="url(#object-half)"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 24, Height: 16})
			if err != nil {
				t.Fatalf("Render() empty referenced instance with objectBoundingBox clip: %v", err)
			}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if got.A != 0 {
						t.Fatalf("empty referenced instance painted pixel (%d,%d): %#v; want no paint", x, y, got)
					}
				}
			}
		})
	}
}


// L1261: a completely empty instance of shared referenced content must not
// perturb a valid sibling's objectBoundingBox mapping, regardless of traversal
// order. The same source subtree is instantiated once with zero scale and
// once with ordinary geometry; the valid consumer must match its baseline.
func TestEmptyAndValidSharedReferenceConsumersRemainIsolated(t *testing.T) {
	render := func(mode int) *image.RGBA {
		t.Helper()
		emptyUse := `<use href="#shared-content" transform="translate(30 1) scale(0)"
			clip-path="url(#object-half)"/>`
		validUse := `<use href="#shared-content" transform="translate(2 1)"
			clip-path="url(#object-half)"/>`
		consumers := validUse
		if mode == 1 {
			consumers = emptyUse + validUse
		} else if mode == 2 {
			consumers = validUse + emptyUse
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"
			viewBox="0 0 40 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="object-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
			</defs>` + consumers + `
		</svg>`
		img, err := Render([]byte(src), Options{Width: 40, Height: 20})
		if err != nil {
			t.Fatalf("Render() mode=%d: %v", mode, err)
		}
		return img
	}

	baseline := render(0)
	emptyFirst := render(1)
	emptyLast := render(2)
	for _, tc := range []struct {
		name string
		img  *image.RGBA
	}{
		{name: "empty consumer first", img: emptyFirst},
		{name: "empty consumer last", img: emptyLast},
	} {
		for y := 0; y < baseline.Bounds().Dy(); y++ {
			for x := 0; x < baseline.Bounds().Dx(); x++ {
				want := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
				got := color.NRGBAModel.Convert(tc.img.At(x, y)).(color.NRGBA)
				if got != want {
					t.Fatalf("%s changed valid baseline pixel (%d,%d): got %#v, want %#v",
						tc.name, x, y, got, want)
				}
			}
		}
	}

	inside := color.NRGBAModel.Convert(emptyFirst.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("valid shared consumer overlap at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(emptyFirst.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("valid shared consumer outside half clip at (18,7) = %#v, want transparent", outside)
	}
}


// L1262: zero-area consumers remain isolated when the singular transform is
// composed in a different order or introduced by a nested referenced use.
func TestEmptySharedConsumersWithNestedAndReorderedTransformsRemainIsolated(t *testing.T) {
	render := func(emptyConsumer string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="22"
			viewBox="0 0 48 22" preserveAspectRatio="none">
			<defs>
				<clipPath id="object-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
				<g id="nested-shared-content">
					<use href="#shared-content"/>
				</g>
			</defs>
			<use href="#shared-content" transform="translate(2 1)"
				clip-path="url(#object-half)"/>` + emptyConsumer + `
		</svg>`
		img, err := Render([]byte(src), Options{Width: 48, Height: 22})
		if err != nil {
			t.Fatalf("Render() empty consumer %q: %v", emptyConsumer, err)
		}
		return img
	}

	baseline := render("")
	cases := []struct {
		name string
		use  string
	}{
		{
			name: "zero scale after translation",
			use: `<use href="#shared-content" transform="translate(30 1) scale(0)"
				clip-path="url(#object-half)"/>`,
		},
		{
			name: "zero scale before translation",
			use: `<use href="#shared-content" transform="scale(0) translate(30 1)"
				clip-path="url(#object-half)"/>`,
		},
		{
			name: "nested use with outer zero scale",
			use: `<use href="#nested-shared-content" transform="translate(30 1) scale(0)"
				clip-path="url(#object-half)"/>`,
		},
		{
			name: "nested use with inner zero scale",
			use: `<g transform="translate(30 1) scale(0)">
				<use href="#nested-shared-content" clip-path="url(#object-half)"/>
			</g>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.use)
			for y := 0; y < baseline.Bounds().Dy(); y++ {
				for x := 0; x < baseline.Bounds().Dx(); x++ {
					wantPixel := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
					gotPixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					if gotPixel != wantPixel {
						t.Fatalf("empty consumer changed valid baseline at (%d,%d): got %#v, want %#v",
							x, y, gotPixel, wantPixel)
					}
				}
			}
		})
	}
}


// L1263: an empty consumer's distinct ClipPath resource must not replace or
// contaminate the ClipPath mapping used by a valid consumer of shared content.
func TestEmptyAndValidSharedConsumersKeepDistinctClipPathsIsolated(t *testing.T) {
	render := func(mode int) *image.RGBA {
		t.Helper()
		emptyUse := `<use href="#shared-content" transform="translate(30 1) scale(0)"
			clip-path="url(#empty-quarter)"/>`
		validUse := `<use href="#shared-content" transform="translate(2 1)"
			clip-path="url(#valid-half)"/>`
		consumers := validUse
		if mode == 1 {
			consumers = emptyUse + validUse
		} else if mode == 2 {
			consumers = validUse + emptyUse
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="20"
			viewBox="0 0 44 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="valid-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="empty-quarter" clipPathUnits="objectBoundingBox">
					<rect width="0.25" height="1"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
			</defs>` + consumers + `
		</svg>`
		img, err := Render([]byte(src), Options{Width: 44, Height: 20})
		if err != nil {
			t.Fatalf("Render() mode=%d with distinct ClipPaths: %v", mode, err)
		}
		return img
	}

	baseline := render(0)
	emptyFirst := render(1)
	emptyLast := render(2)
	for _, tc := range []struct {
		name string
		img  *image.RGBA
	}{
		{name: "empty distinct clip first", img: emptyFirst},
		{name: "empty distinct clip last", img: emptyLast},
	} {
		for y := 0; y < baseline.Bounds().Dy(); y++ {
			for x := 0; x < baseline.Bounds().Dx(); x++ {
				want := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
				got := color.NRGBAModel.Convert(tc.img.At(x, y)).(color.NRGBA)
				if got != want {
					t.Fatalf("%s changed valid consumer at (%d,%d): got %#v, want %#v",
						tc.name, x, y, got, want)
				}
			}
		}
	}

	inside := color.NRGBAModel.Convert(emptyFirst.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("valid half-clip interior at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(emptyFirst.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("valid half-clip exterior at (18,7) = %#v, want transparent", outside)
	}
}


// L1264: distinct ClipPath resources stay instance-local when the shared
// geometry is reached through an additional referenced group/use layer.
func TestNestedSharedConsumersKeepDistinctClipPathsIsolated(t *testing.T) {
	render := func(mode int) *image.RGBA {
		t.Helper()
		emptyUse := `<use href="#nested-shared-content" transform="translate(30 1) scale(0)"
			clip-path="url(#empty-quarter)"/>`
		validUse := `<use href="#nested-shared-content" transform="translate(2 1)"
			clip-path="url(#valid-half)"/>`
		consumers := validUse
		if mode == 1 {
			consumers = emptyUse + validUse
		} else if mode == 2 {
			consumers = validUse + emptyUse
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="20"
			viewBox="0 0 44 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="valid-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="empty-quarter" clipPathUnits="objectBoundingBox">
					<rect width="0.25" height="1"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
				<g id="nested-shared-content">
					<use href="#shared-content"/>
				</g>
			</defs>` + consumers + `
		</svg>`
		img, err := Render([]byte(src), Options{Width: 44, Height: 20})
		if err != nil {
			t.Fatalf("Render() nested consumers mode=%d: %v", mode, err)
		}
		return img
	}

	baseline := render(0)
	for _, tc := range []struct {
		name string
		mode int
	}{
		{name: "empty nested consumer first", mode: 1},
		{name: "empty nested consumer last", mode: 2},
	} {
		got := render(tc.mode)
		for y := 0; y < baseline.Bounds().Dy(); y++ {
			for x := 0; x < baseline.Bounds().Dx(); x++ {
				wantPixel := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
				gotPixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				if gotPixel != wantPixel {
					t.Fatalf("%s changed valid nested consumer at (%d,%d): got %#v, want %#v",
						tc.name, x, y, gotPixel, wantPixel)
				}
			}
		}
	}

	inside := color.NRGBAModel.Convert(baseline.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("nested valid half-clip interior at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(baseline.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("nested valid half-clip exterior at (18,7) = %#v, want transparent", outside)
	}
}


// L1266: consumers sharing one referenced subtree may select ClipPaths with
// different coordinate systems. The empty userSpaceOnUse consumer must not
// disturb the valid object's objectBoundingBox mapping.
func TestSharedConsumersWithDifferentClipPathUnitsRemainIsolated(t *testing.T) {
	render := func(mode int) *image.RGBA {
		t.Helper()
		emptyUse := `<use href="#shared-content" transform="translate(30 1) scale(0)"
			clip-path="url(#user-space-empty)"/>`
		validUse := `<use href="#shared-content" transform="translate(2 1)"
			clip-path="url(#object-half)"/>`
		consumers := validUse
		if mode == 1 {
			consumers = emptyUse + validUse
		} else if mode == 2 {
			consumers = validUse + emptyUse
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="20"
			viewBox="0 0 44 20" preserveAspectRatio="none">
			<defs>
				<clipPath id="object-half" clipPathUnits="objectBoundingBox">
					<rect width="0.5" height="1"/>
				</clipPath>
				<clipPath id="user-space-empty" clipPathUnits="userSpaceOnUse">
					<rect x="0" y="0" width="3" height="12"/>
				</clipPath>
				<g id="shared-content">
					<g opacity="0.5">
						<rect x="10" y="3" width="10" height="10" fill="yellow"/>
						<rect x="10" y="3" width="10" height="10" fill="blue"/>
					</g>
				</g>
			</defs>` + consumers + `
		</svg>`
		img, err := Render([]byte(src), Options{Width: 44, Height: 20})
		if err != nil {
			t.Fatalf("Render() mode=%d with different clipPathUnits: %v", mode, err)
		}
		return img
	}

	baseline := render(0)
	for _, tc := range []struct {
		name string
		mode int
	}{
		{name: "userSpaceOnUse empty consumer first", mode: 1},
		{name: "userSpaceOnUse empty consumer last", mode: 2},
	} {
		got := render(tc.mode)
		for y := 0; y < baseline.Bounds().Dy(); y++ {
			for x := 0; x < baseline.Bounds().Dx(); x++ {
				want := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
				pixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				if pixel != want {
					t.Fatalf("%s changed objectBoundingBox consumer at (%d,%d): got %#v, want %#v",
						tc.name, x, y, pixel, want)
				}
			}
		}
	}

	inside := color.NRGBAModel.Convert(baseline.At(14, 7)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 || inside.B <= inside.G {
		t.Errorf("objectBoundingBox clip interior at (14,7) = %#v, want top blue at approximately 50%% alpha", inside)
	}
	outside := color.NRGBAModel.Convert(baseline.At(18, 7)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("objectBoundingBox clip exterior at (18,7) = %#v, want transparent", outside)
	}
}


// L1267: both clipPathUnits modes must independently map a non-empty shared
// subtree; matching half-frame output at different instance positions proves
// the userSpaceOnUse path is exercised rather than merely being inert.
func TestNonEmptySharedConsumersMapDifferentClipPathUnitsIndependently(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="20"
		viewBox="0 0 48 20" preserveAspectRatio="none">
		<defs>
			<clipPath id="object-half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="user-half" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="3" width="5" height="10"/>
			</clipPath>
			<g id="shared-content">
				<rect x="10" y="3" width="10" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#shared-content" transform="translate(2 1)"
			clip-path="url(#object-half)"/>
		<use href="#shared-content" transform="translate(24 1)"
			clip-path="url(#user-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 48, Height: 20})
	if err != nil {
		t.Fatalf("Render() shared non-empty consumers with distinct clipPathUnits: %v", err)
	}

	for _, tc := range []struct {
		name string
		x, y int
		want bool
	}{
		{name: "objectBoundingBox interior", x: 14, y: 7, want: true},
		{name: "objectBoundingBox excluded half", x: 18, y: 7},
		{name: "userSpaceOnUse interior", x: 36, y: 7, want: true},
		{name: "userSpaceOnUse excluded half", x: 40, y: 7},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		if tc.want && (got.B < 180 || got.A < 240) {
			t.Errorf("%s at (%d,%d) = %#v, want opaque blue", tc.name, tc.x, tc.y, got)
		}
		if !tc.want && got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
		}
	}
}


// L1268: SVG 2 clipPath transform composes with the referencing target's
// transform in userSpaceOnUse coordinates; the clip resource transform must
// move the clip geometry without moving or resizing the target itself.
func TestClipPathUserSpaceTransformComposesWithTargetTransform(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60"
		viewBox="0 0 80 60" preserveAspectRatio="none">
		<defs>
			<clipPath id="translated-clip" clipPathUnits="userSpaceOnUse"
				transform="translate(10 0)">
				<rect x="20" y="20" width="20" height="20"/>
			</clipPath>
		</defs>
		<rect x="20" y="20" width="40" height="20" fill="red"
			transform="translate(5 0)" clip-path="url(#translated-clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 80, Height: 60})
	if err != nil {
		t.Fatalf("Render(userSpaceOnUse clipPath transform): %v", err)
	}

	for _, point := range [][2]int{{36, 25}, {45, 35}, {54, 25}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
			t.Errorf("translated clip interior at (%d,%d) = %#v, want opaque red",
				point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{30, 25}, {56, 25}, {40, 19}, {40, 41}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside translated clip at (%d,%d) = %#v, want transparent",
				point[0], point[1], got)
		}
	}
}


// L1269: a ClipPath rotation and target translation do not commute. Compare
// the transformed resource with its explicitly rotated user-space geometry
// so an incorrect transform multiplication order changes the raster.
func TestClipPathRotationComposesWithTranslatedTargetInUserSpace(t *testing.T) {
	render := func(clipGeometry string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="64"
			viewBox="0 0 80 64" preserveAspectRatio="none">
			<defs>
				<clipPath id="clip" clipPathUnits="userSpaceOnUse" ` + clipGeometry + `>
					<rect x="20" y="20" width="20" height="10"/>
				</clipPath>
			</defs>
			<rect x="20" y="20" width="40" height="30" fill="red"
				transform="translate(10 5)" clip-path="url(#clip)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 80, Height: 64})
		if err != nil {
			t.Fatalf("Render(%s): %v", clipGeometry, err)
		}
		return img
	}

	transformed := render(`transform="rotate(90 30 25)"`)
	// Rotation around (30,25) maps [20,40]x[20,30] to
	// [25,35]x[15,35]. The target translation then moves it to
	// [35,45]x[20,40].
	explicitSrc := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="64"
		viewBox="0 0 80 64" preserveAspectRatio="none">
		<defs><clipPath id="clip" clipPathUnits="userSpaceOnUse">
			<rect x="25" y="15" width="10" height="20"/>
		</clipPath></defs>
		<rect x="20" y="20" width="40" height="30" fill="red"
			transform="translate(10 5)" clip-path="url(#clip)"/>
	</svg>`
	explicit, err := Render([]byte(explicitSrc), Options{Width: 80, Height: 64})
	if err != nil {
		t.Fatalf("Render(explicit rotated clip geometry): %v", err)
	}
	for y := 0; y < transformed.Bounds().Dy(); y++ {
		for x := 0; x < transformed.Bounds().Dx(); x++ {
			got := color.NRGBAModel.Convert(transformed.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(explicit.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("rotated ClipPath differs from explicit user-space geometry at (%d,%d): got %#v, want %#v",
					x, y, got, want)
			}
		}
	}
	for _, point := range [][2]int{{36, 25}, {44, 35}} {
		got := color.NRGBAModel.Convert(transformed.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
			t.Errorf("rotated clip interior at (%d,%d) = %#v, want opaque red",
				point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{34, 25}, {46, 25}, {40, 19}, {40, 41}} {
		got := color.NRGBAModel.Convert(transformed.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated clip exterior at (%d,%d) = %#v, want transparent",
				point[0], point[1], got)
		}
	}
}


// L1270: a non-uniform ClipPath transform in objectBoundingBox coordinates
// must map identically to the explicitly resolved user-space clip rectangle.
func TestClipPathObjectBoundingBoxNonUniformTransformMatchesUserSpace(t *testing.T) {
	render := func(clipDefinition string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="48"
			viewBox="0 0 72 48" preserveAspectRatio="none">
			<defs>` + clipDefinition + `</defs>
			<rect x="20" y="12" width="40" height="20" fill="red"
				clip-path="url(#clip)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 72, Height: 48})
		if err != nil {
			t.Fatalf("Render(%s): %v", clipDefinition, err)
		}
		return img
	}

	objectBox := render(`<clipPath id="clip" clipPathUnits="objectBoundingBox"
		transform="scale(0.5 0.75)"><rect width="0.5" height="1"/></clipPath>`)
	userSpace := render(`<clipPath id="clip" clipPathUnits="userSpaceOnUse">
		<rect x="20" y="12" width="10" height="15"/></clipPath>`)
	for y := 0; y < objectBox.Bounds().Dy(); y++ {
		for x := 0; x < objectBox.Bounds().Dx(); x++ {
			got := color.NRGBAModel.Convert(objectBox.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(userSpace.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("objectBoundingBox non-uniform transform differs from user-space control at (%d,%d): got %#v, want %#v",
					x, y, got, want)
			}
		}
	}
	for _, point := range [][2]int{{22, 15}, {28, 25}} {
		got := color.NRGBAModel.Convert(objectBox.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
			t.Errorf("objectBoundingBox transformed interior at (%d,%d) = %#v, want opaque red",
				point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{32, 15}, {25, 28}, {19, 15}, {31, 25}} {
		got := color.NRGBAModel.Convert(objectBox.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("objectBoundingBox transformed exterior at (%d,%d) = %#v, want transparent",
				point[0], point[1], got)
		}
	}
}


// L1271: ClipPath resource transforms use the same strict affine-transform
// validation as graphics elements; malformed, non-finite, and unknown
// transform functions must fail deterministically at the Render boundary.
func TestClipPathTransformRejectsMalformedAndUnsupportedValues(t *testing.T) {
	tests := []struct {
		name      string
		transform string
	}{
		{name: "malformed argument", transform: "translate(nope 2)"},
		{name: "wrong arity", transform: "rotate(10 2)"},
		{name: "non-finite matrix", transform: "matrix(1 0 0 1 0 NaN)"},
		{name: "unsupported function", transform: "perspective(2)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs><clipPath id="clip" clipPathUnits="userSpaceOnUse"
					transform="` + tc.transform + `">
					<rect width="10" height="10"/>
				</clipPath></defs>
				<rect width="16" height="12" fill="red" clip-path="url(#clip)"/>
			</svg>`)
			_, err := Render(src, Options{Width: 20, Height: 16})
			if !errors.Is(err, ErrUnsupportedTransform) {
				t.Fatalf("Render() error = %v, want ErrUnsupportedTransform", err)
			}
		})
	}
}


// L1272: clip-rule set on the ClipPath resource must inherit through nested
// container elements to the actual graphics geometry that defines the clip.
func TestClipPathClipRuleInheritsThroughNestedGroups(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="36"
		viewBox="0 0 36 36">
		<defs>
			<clipPath id="nested-ring" clip-rule="evenodd">
				<g>
					<g>
						<path d="M2 2H34V34H2Z M11 11H25V25H11Z"/>
					</g>
				</g>
			</clipPath>
		</defs>
		<rect width="36" height="36" fill="green"
			clip-path="url(#nested-ring)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 36})
	if err != nil {
		t.Fatalf("Render(nested ClipPath clip-rule inheritance): %v", err)
	}
	ring := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	hole := color.NRGBAModel.Convert(img.At(18, 18)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	if ring.G < 100 || ring.A == 0 {
		t.Errorf("nested evenodd ring should be painted: %#v", ring)
	}
	if hole.A != 0 {
		t.Errorf("nested evenodd hole should remain transparent: %#v", hole)
	}
	if outside.A != 0 {
		t.Errorf("outside nested ClipPath geometry should be transparent: %#v", outside)
	}
}


// L1273: an explicit descendant clip-rule overrides the inherited resource
// value for that geometry only; a sibling must retain the inherited rule.
func TestClipPathDescendantClipRuleOverrideIsIsolatedFromSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="38" height="18"
		viewBox="0 0 38 18">
		<defs>
			<clipPath id="rules" clip-rule="evenodd">
				<g>
					<path d="M1 1H15V15H1Z M5 5H11V11H5Z"/>
					<path transform="translate(18 0)" clip-rule="nonzero"
						d="M1 1H15V15H1Z M5 5H11V11H5Z"/>
				</g>
			</clipPath>
		</defs>
		<rect width="38" height="18" fill="green" clip-path="url(#rules)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 38, Height: 18})
	if err != nil {
		t.Fatalf("Render(descendant clip-rule override): %v", err)
	}
	cases := []struct {
		name string
		x, y int
		wantPaint bool
	}{
		{name: "inherited evenodd ring", x: 2, y: 2, wantPaint: true},
		{name: "inherited evenodd hole", x: 8, y: 8},
		{name: "overridden nonzero ring", x: 20, y: 2, wantPaint: true},
		{name: "overridden nonzero center", x: 26, y: 8, wantPaint: true},
		{name: "outside both geometries", x: 36, y: 8},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		if tc.wantPaint && (got.G < 100 || got.A == 0) {
			t.Errorf("%s at (%d,%d) = %#v, want painted green", tc.name, tc.x, tc.y, got)
		}
		if !tc.wantPaint && got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
		}
	}
}


// L1274: a direct shape child may itself carry clip-path; the nested
// clipping region intersects the outer clipPath silhouette before use.
func TestNestedClipPathOnClipPathShapeIntersectsOuterGeometry(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20"
		viewBox="0 0 32 20">
		<defs>
			<clipPath id="outer">
				<rect x="2" y="2" width="26" height="16" clip-path="url(#inner)"/>
			</clipPath>
			<clipPath id="inner">
				<rect x="10" y="0" width="10" height="20"/>
			</clipPath>
		</defs>
		<rect width="32" height="20" fill="green" clip-path="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(nested clip-path on direct ClipPath shape): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(15, 10)).(color.NRGBA)
	if inside.G < 100 || inside.A == 0 {
		t.Errorf("nested clip intersection interior at (15,10) = %#v, want green", inside)
	}
	for _, point := range [][2]int{{5, 10}, {29, 10}, {15, 1}, {15, 19}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside nested clip intersection at (%d,%d) = %#v, want transparent",
				point[0], point[1], got)
		}
	}
}


// L1275: clip-rule inheritance and local override must survive <use>
// expansion when referenced graphics are children of a ClipPath resource.
func TestClipPathUseInheritsAndOverridesClipRulePerInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="38" height="18"
		viewBox="0 0 38 18">
		<defs>
			<path id="compound-ring" d="M1 1H15V15H1Z M5 5H11V11H5Z"/>
			<clipPath id="use-rules" clip-rule="evenodd">
				<use href="#compound-ring"/>
				<use href="#compound-ring" x="18" clip-rule="nonzero"/>
			</clipPath>
		</defs>
		<rect width="38" height="18" fill="green"
			clip-path="url(#use-rules)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 38, Height: 18})
	if err != nil {
		t.Fatalf("Render(use inside ClipPath with inherited clip-rule): %v", err)
	}
	cases := []struct {
		name string
		x, y int
		wantPaint bool
	}{
		{name: "use inherited evenodd ring", x: 2, y: 2, wantPaint: true},
		{name: "use inherited evenodd hole", x: 8, y: 8},
		{name: "use override nonzero ring", x: 20, y: 2, wantPaint: true},
		{name: "use override nonzero center", x: 26, y: 8, wantPaint: true},
		{name: "outside both use instances", x: 36, y: 8},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		if tc.wantPaint && (got.G < 100 || got.A == 0) {
			t.Errorf("%s at (%d,%d) = %#v, want painted green", tc.name, tc.x, tc.y, got)
		}
		if !tc.wantPaint && got.A != 0 {
			t.Errorf("%s at (%d,%d) = %#v, want transparent", tc.name, tc.x, tc.y, got)
		}
	}
}


// L1276: SVG 1.1 permits text graphics in clipping paths, but this renderer
// does not implement text layout yet. Keep that capability gap explicit and
// deterministic rather than silently treating text as empty clip geometry.
func TestClipPathTextChildReportsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		<defs>
			<clipPath id="text-clip">
				<text x="1" y="16">clip text</text>
			</clipPath>
		</defs>
		<rect width="32" height="20" fill="green" clip-path="url(#text-clip)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 32, Height: 20})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(text child in ClipPath) error = %v, want ErrUnsupportedElement", err)
	}
}


// L1277: SVG 1.1 §14.3.5 does not include image in the
// clipPath content model. Reject it rather than counting SVG 2 or
// implementation-specific behavior as SVG 1.1 conformance.
func TestClipPathImageChildIsRejectedBySVG11ContentModel(t *testing.T) {
	uri := embeddedPNG(t)
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><clipPath id="image-clip">
			<image x="3" y="2" width="6" height="6" href="` + uri + `"/>
		</clipPath></defs>
		<rect width="16" height="12" fill="green" clip-path="url(#image-clip)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 16, Height: 12})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(image child in SVG 1.1 ClipPath) error = %v, want ErrUnsupportedElement", err)
	}
}


// L1278: foreignObject has bounded parsing/layout support but positive-size
// HTML painting is not implemented; ClipPath use must report that limitation
// instead of treating an unpainted foreign subtree as valid clip geometry.
func TestClipPathForeignObjectChildReportsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:h="http://www.w3.org/1999/xhtml" width="24" height="16">
		<defs>
			<clipPath id="foreign-clip">
				<foreignObject x="2" y="2" width="12" height="8">
					<h:div>content</h:div>
				</foreignObject>
			</clipPath>
		</defs>
		<rect width="24" height="16" fill="green"
			clip-path="url(#foreign-clip)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 24, Height: 16})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(foreignObject child in ClipPath) error = %v, want ErrUnsupportedElement", err)
	}
}


// SVG 1.1 ClipPath content excludes switch. Conditional processing belongs
// on the clipPath resource and must not be inferred from SVG 2/container rules.
func TestClipPathSwitchChildIsRejectedBySVG11ContentModel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><clipPath id="clip"><switch>
			<rect width="8" height="12"/>
		</switch></clipPath></defs>
		<rect width="16" height="12" fill="green" clip-path="url(#clip)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 16, Height: 12})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(switch child in SVG 1.1 ClipPath) error = %v, want ErrUnsupportedElement", err)
	}
}


// L1284: empty and malformed conditional-processing values are false, and
// systemLanguage prefix matching follows the SVG 1.1 user-preference direction.
func TestConditionalProcessingTokenAndLanguageBoundaries(t *testing.T) {
	languageCases := []struct {
		name string
		value string
		preferred []string
		want bool
	}{
		{name: "exact match", value: "en-US", preferred: []string{"en-US"}, want: true},
		{name: "preferred prefix", value: "en-US", preferred: []string{"en"}, want: true},
		{name: "reverse prefix rejected", value: "en", preferred: []string{"en-US"}, want: false},
		{name: "comma separated alternatives", value: "fr, en-US", preferred: []string{"en"}, want: true},
		{name: "empty attribute", value: "", preferred: []string{"en"}, want: false},
		{name: "malformed underscore", value: "en_US", preferred: []string{"en"}, want: false},
		{name: "malformed empty subtag", value: "en--US", preferred: []string{"en"}, want: false},
		{name: "invalid preference ignored", value: "en-US", preferred: []string{"en_US"}, want: false},
		{name: "no preferences", value: "en-US", preferred: nil, want: false},
	}
	for _, tc := range languageCases {
		t.Run("systemLanguage/"+tc.name, func(t *testing.T) {
			if got := systemLanguageMatches(tc.value, tc.preferred); got != tc.want {
				t.Fatalf("systemLanguageMatches(%q, %#v) = %v, want %v", tc.value, tc.preferred, got, tc.want)
			}
		})
	}

	extensionSupport := map[string]struct{}{"urn:svg:test:a": {}, "urn:svg:test:b": {}}
	if !requiredExtensionsSupported("urn:svg:test:a\t urn:svg:test:b", extensionSupport) {
		t.Fatal("requiredExtensionsSupported should accept all supported whitespace-separated URIs")
	}
	for _, value := range []string{"", " \t\n ", "urn:svg:test:a urn:svg:test:missing"} {
		if requiredExtensionsSupported(value, extensionSupport) {
			t.Errorf("requiredExtensionsSupported(%q) = true, want false", value)
		}
	}
	featureSupport := map[string]struct{}{"urn:svg:feature:a": {}, "urn:svg:feature:b": {}}
	if !requiredFeaturesSupported("urn:svg:feature:a\nurn:svg:feature:b", featureSupport) {
		t.Fatal("requiredFeaturesSupported should accept all supported whitespace-separated feature strings")
	}
	for _, value := range []string{"", " \t\n ", "urn:svg:feature:a urn:svg:feature:missing"} {
		if requiredFeaturesSupported(value, featureSupport) {
			t.Errorf("requiredFeaturesSupported(%q) = true, want false", value)
		}
	}
}


// L1285: test attributes on a referenced clipPath resource root do not
// suppress the referencing graphics element; its child geometry still paints.
func TestClipPathConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<clipPath id="conditional-root" requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<rect width="10" height="12"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="green" clip-path="url(#conditional-root)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12, Languages: []string{"en"}})
	if err != nil { t.Fatalf("Render(conditional clipPath resource root): %v", err) }
	inside := color.NRGBAModel.Convert(img.At(5, 6)).(color.NRGBA)
	if inside.G < 200 || inside.R > 40 || inside.A < 240 {
		t.Fatalf("inside clip pixel = %#v, want opaque green", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(15, 6)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("outside clip pixel = %#v, want transparent", outside) }
}

// L1348: transformed nested SVG viewport clipping intersects the legacy
// clip:rect() region in the nested SVG's user coordinate system. Compare the
// clipped full viewport against equivalent explicit child geometry so the
// non-zero viewBox origin and affine transform are exercised by both paths.
func TestNestedSVGTransformedViewportIntersectsLegacyClipRect(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<svg x="8" y="5" width="16" height="12" viewBox="-4 -2 8 6"
			preserveAspectRatio="none" transform="translate(1 0) rotate(7 0 0)"`
	const suffix = `</svg></svg>`
	clipped := prefix + ` clip="rect(1px, 6px, 5px, 2px)">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		` + suffix
	explicit := prefix + `>
			<rect x="-2" y="-1" width="4" height="4" fill="#20c040"/>
		` + suffix

	got, err := Render([]byte(clipped), Options{Width: 32, Height: 24})
	if err != nil {
		t.Fatalf("Render transformed nested SVG with clip:rect(): %v", err)
	}
	want, err := Render([]byte(explicit), Options{Width: 32, Height: 24})
	if err != nil {
		t.Fatalf("Render equivalent explicit nested SVG geometry: %v", err)
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
				t.Fatalf("clip:rect() differs from equivalent geometry at (%d,%d): got %#v, want %#v", x, y, a, b)
			}
		}
	}
}

// L1349: legacy clip on a transformed nested SVG must be resolved through
// the CSS cascade consistently, including custom-property substitution.
// Every declaration source is compared with the same canonical
// presentation-attribute raster to avoid duplicate pixel fixtures.
func TestNestedSVGTransformedViewportClipRectCSSCascadeParity(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLE}</style>
		<g ${PARENT}>
			<svg id="nested" x="8" y="5" width="16" height="12"
				viewBox="-4 -2 8 6" preserveAspectRatio="none"
				transform="translate(1 0) rotate(7 0 0)" ${ATTRIBUTE} ${INLINE}>
				<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
			</svg>
		</g>
	</svg>`
	cases := []struct {
		name, style, parent, attribute, inline string
	}{
		{name: "presentation attribute", attribute: `clip="rect(1px, 6px, 5px, 2px)"`},
		{name: "inline style", inline: `style="clip: rect(1px, 6px, 5px, 2px)"`},
		{name: "stylesheet", style: `#nested { clip: rect(1px, 6px, 5px, 2px); }`},
		{name: "custom property", style: `#nested { --nested-clip: rect(1px, 6px, 5px, 2px); clip: var(--nested-clip); }`},
	}
	render := func(tc struct {
		name, style, parent, attribute, inline string
	}) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${STYLE}", tc.style, "${PARENT}", tc.parent,
			"${ATTRIBUTE}", tc.attribute, "${INLINE}", tc.inline).Replace(document)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil {
			t.Fatalf("Render(%s): %v", tc.name, err)
		}
		return img
	}
	baseline := render(cases[0])
	painted := 0
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			if baseline.RGBAAt(x, y).A != 0 { painted++ }
		}
	}
	if painted == 0 { t.Fatal("canonical transformed clip rectangle produced no pixels") }
	for _, tc := range cases[1:] {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc)
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					if a, b := got.RGBAAt(x, y), baseline.RGBAAt(x, y); a != b {
						t.Fatalf("%s differs from presentation-attribute raster at (%d,%d): got %#v, want %#v", tc.name, x, y, a, b)
					}
				}
			}
		})
	}
}

// L1350: CSS-wide keywords and invalid custom-property substitution for the
// non-inherited legacy clip property resolve to the expected initial/auto or
// fallback rectangle on a transformed nested SVG viewport.
func TestNestedSVGTransformedViewportClipCSSWideKeywordsAndVarFallback(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLE}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			transform="translate(1 0) rotate(7 0 0)" ${ATTRIBUTE} ${INLINE}>
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(style, attribute string) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${STYLE}", style, "${ATTRIBUTE}", attribute,
			"${INLINE}", "").Replace(document)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render(style=%q, attribute=%q): %v", style, attribute, err) }
		return img
	}
	unclipped := render("", "")
	clipped := render("", `clip="rect(1px, 6px, 5px, 2px)"`)
	cases := []struct {
		name, style string
		wantClip bool
	}{
		{name: "initial", style: `#nested { clip: initial; }`},
		{name: "unset", style: `#nested { clip: unset; }`},
		{name: "invalid var uses initial", style: `#nested { clip: var(--missing-clip); }`},
		{name: "var fallback rectangle", style: `#nested { clip: var(--missing-clip, rect(1px, 6px, 5px, 2px)); }`, wantClip: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.style, "")
			want := unclipped
			if tc.wantClip { want = clipped }
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
						t.Fatalf("CSS value differs from expected %s raster at (%d,%d): got %#v, want %#v",
							map[bool]string{true: "clip", false: "auto"}[tc.wantClip], x, y, a, b)
					}
				}
			}
		})
	}
}

 
// L1351: explicit CSS inherit copies the parent's computed legacy clip value
// onto a nested SVG viewport. The parent is a <g>, so it supplies the value
// without introducing a second viewport clipping operation of its own.
func TestNestedSVGClipRectExplicitInheritUsesParentComputedValue(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<g style="clip: rect(1px, 6px, 5px, 2px)">
			<svg x="8" y="5" width="16" height="12" viewBox="-4 -2 8 6"
				preserveAspectRatio="none" transform="translate(1 0) rotate(7 0 0)"
				style="clip: ${CHILD_CLIP}">
				<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
			</svg>
		</g>
	</svg>`
	render := func(childClip string) *image.RGBA {
		t.Helper()
		src := strings.ReplaceAll(document, "${CHILD_CLIP}", childClip)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render(child clip %q): %v", childClip, err) }
		return img
	}
	inherited := render("inherit")
	explicit := render("rect(1px, 6px, 5px, 2px)")
	painted := 0
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			got, want := inherited.RGBAAt(x, y), explicit.RGBAAt(x, y)
			if got != want {
				t.Fatalf("clip:inherit differs from the parent's explicit computed value at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 { painted++ }
		}
	}
	if painted == 0 { t.Fatal("inherited clip produced no visible pixels; parity would be vacuous") }
}

 
// L1352: explicit clip:inherit also handles an auto parent computed value;
// var() substitution may produce inherit, while an invalid substitution on
// this non-inherited property resolves to the initial value (auto).
func TestNestedSVGClipCSSInheritAutoAndVarSubstitution(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<g style="clip: ${PARENT_CLIP}; --inherited-clip: inherit">
			<svg x="8" y="5" width="16" height="12" viewBox="-4 -2 8 6"
				preserveAspectRatio="none" transform="translate(1 0) rotate(7 0 0)"
				style="clip: ${CHILD_CLIP}">
				<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
			</svg>
		</g>
	</svg>`
	render := func(parentClip, childClip string) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${PARENT_CLIP}", parentClip,
			"${CHILD_CLIP}", childClip).Replace(document)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil {
			t.Fatalf("Render(parent clip=%q, child clip=%q): %v", parentClip, childClip, err)
		}
		return img
	}
	cases := []struct {
		name, parentClip, childClip, expectedChildClip string
	}{
		{name: "inherit parent auto", parentClip: "auto", childClip: "inherit", expectedChildClip: "auto"},
		{name: "var resolves to inherit", parentClip: "rect(1px, 6px, 5px, 2px)", childClip: "var(--inherited-clip)", expectedChildClip: "rect(1px, 6px, 5px, 2px)"},
		{name: "var fallback resolves to inherit", parentClip: "rect(1px, 6px, 5px, 2px)", childClip: "var(--missing-clip, inherit)", expectedChildClip: "rect(1px, 6px, 5px, 2px)"},
		{name: "invalid var uses initial auto", parentClip: "rect(1px, 6px, 5px, 2px)", childClip: "var(--missing-clip)", expectedChildClip: "auto"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.parentClip, tc.childClip)
			want := render(tc.parentClip, tc.expectedChildClip)
			painted := 0
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y)
					if actual != expected {
						t.Fatalf("computed clip differs from %q baseline at (%d,%d): got %#v, want %#v",
							tc.expectedChildClip, x, y, actual, expected)
					}
					if actual.A != 0 { painted++ }
				}
			}
			if painted == 0 {
				t.Fatal("clip result has no visible pixels; parity would be vacuous")
			}
		})
	}
}

 
// L1353: revert rolls an author declaration back to the unstyled initial
// value, while revert-layer exposes the winning declaration in the prior
// author cascade layer.
func TestNestedSVGClipRevertAndRevertLayerCascade(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLESHEET}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			transform="translate(1 0) rotate(7 0 0)"
			clip="rect(1px, 6px, 5px, 2px)">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(stylesheet string) *image.RGBA {
		t.Helper()
		src := strings.ReplaceAll(document, "${STYLESHEET}", stylesheet)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render(stylesheet=%q): %v", stylesheet, err) }
		return img
	}
	unclipped := render("")
	baseClip := render(`@layer base { #nested { clip: rect(1px, 6px, 5px, 2px); } }`)
	cases := []struct {
		name, stylesheet string
		want *image.RGBA
	}{
		{name: "revert removes author declaration and presentation hint", stylesheet: `#nested { clip: revert; }`, want: unclipped},
		{name: "revert-layer restores lower named layer", stylesheet: `@layer base, override;
			@layer base { #nested { clip: rect(1px, 6px, 5px, 2px); } }
			@layer override { #nested { clip: revert-layer; } }`, want: baseClip},
		{name: "var substitution to revert-layer restores lower named layer", stylesheet: `@layer base, override;
			@layer base { #nested { clip: rect(1px, 6px, 5px, 2px); } }
			@layer override { #nested { clip: var(--missing, revert-layer); } }`, want: baseClip},
		{name: "var fallback to revert-layer restores lower named layer", stylesheet: `@layer base, override;
			@layer base { #nested { clip: rect(1px, 6px, 5px, 2px); } }
			@layer override { #nested { clip: var(--missing, revert-layer); } }`, want: baseClip},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.stylesheet)
			painted := 0
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					actual, expected := got.RGBAAt(x, y), tc.want.RGBAAt(x, y)
					if actual != expected {
						t.Fatalf("cascade result differs from expected baseline at (%d,%d): got %#v, want %#v", x, y, actual, expected)
					}
					if actual.A != 0 { painted++ }
				}
			}
			if painted == 0 { t.Fatal("clip result has no visible pixels; parity would be vacuous") }
		})
	}
}

 
// L1354: an inline normal revert-layer rolls back the unlayered author
// layer, exposing a named layer or (when none remains) the presentation hint.
// Important layer order is reversed, and important inline revert-layer only
// rolls back the element-attached declaration rather than named author layers.
func TestNestedSVGClipInlineRevertLayerAndImportantLayerOrder(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLESHEET}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			transform="translate(1 0) rotate(7 0 0)"
			clip="rect(1px, 6px, 5px, 2px)"
			style="clip: ${INLINE_CLIP}">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(stylesheet, inlineClip string) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${STYLESHEET}", stylesheet,
			"${INLINE_CLIP}", inlineClip).Replace(document)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil {
			t.Fatalf("Render(stylesheet=%q, inline clip=%q): %v", stylesheet, inlineClip, err)
		}
		return img
	}
	rect := "rect(1px, 6px, 5px, 2px)"
	presentationHint := render("", rect)
	baseLayer := render("@layer base { #nested { clip: "+rect+"; } }", rect)
	importantBase := render("@layer override, base; @layer base { #nested { clip: "+rect+" !important; } }", "auto")
	cases := []struct {
		name, stylesheet, inlineClip string
		want *image.RGBA
	}{
		{name: "inline revert-layer reveals named normal layer",
			stylesheet: "@layer base { #nested { clip: "+rect+"; } }",
			inlineClip: "revert-layer", want: baseLayer},
		{name: "inline revert-layer preserves presentation hint",
			stylesheet: "", inlineClip: "revert-layer", want: presentationHint},
		{name: "inline important revert-layer exposes author important stylesheet",
			stylesheet: "@layer base { #nested { clip: "+rect+" !important; } }",
			inlineClip: "revert-layer !important", want: importantBase},
		{name: "important revert-layer rolls back first layer to second layer",
			stylesheet: "@layer override, base; @layer override { #nested { clip: revert-layer !important; } } @layer base { #nested { clip: "+rect+" !important; } }",
			inlineClip: "auto", want: importantBase},
		{name: "stylesheet revert-layer reveals legacy presentation hint",
			stylesheet: "@layer override { #nested { clip: revert-layer; } }",
			inlineClip: "", want: render("", "")},
		{name: "var fallback revert-layer reveals legacy presentation hint",
			stylesheet: "@layer override { #nested { clip: var(--missing, revert-layer); } }",
			inlineClip: "", want: render("", "")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.stylesheet, tc.inlineClip)
			painted := 0
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					actual, expected := got.RGBAAt(x, y), tc.want.RGBAAt(x, y)
					if actual != expected {
						t.Fatalf("inline/layer cascade differs from expected baseline at (%d,%d): got %#v, want %#v", x, y, actual, expected)
					}
					if actual.A != 0 { painted++ }
				}
			}
			if painted == 0 { t.Fatal("clip result has no visible pixels; parity would be vacuous") }
		})
	}
}

 
// L1355: revert-layer removes every matching declaration in the winning
// layer, not merely the declaration that supplied the keyword. CSS-wide
// keywords supplied by var() fallbacks are interpreted after substitution.
func TestNestedSVGClipRevertLayerSameLayerAndVarFallback(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLESHEET}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			transform="translate(1 0) rotate(7 0 0)"
			clip="rect(1px, 6px, 5px, 2px)" style="clip: ${INLINE_CLIP}">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(stylesheet, inlineClip string) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${STYLESHEET}", stylesheet,
			"${INLINE_CLIP}", inlineClip).Replace(document)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render(stylesheet=%q): %v", stylesheet, err) }
		return img
	}
	rect := "rect(1px, 6px, 5px, 2px)"
	lowerLayer := render("@layer base { #nested { clip: "+rect+"; } }", "")
	initialAuto := render("#nested { clip: auto; }", "")
	cases := []struct {
		name, stylesheet, inlineClip string
		want *image.RGBA
	}{
		{name: "revert-layer removes all declarations in winning layer",
			stylesheet: "@layer base, override; "+
				"@layer base { #nested { clip: "+rect+"; } } "+
				"@layer override { #nested { clip: "+rect+"; } #nested { clip: revert-layer; } }",
			inlineClip: "", want: lowerLayer},
		{name: "var fallback revert-layer restores lower named layer",
			stylesheet: "@layer base, override; "+
				"@layer base { #nested { clip: "+rect+"; } } "+
				"@layer override { #nested { clip: var(--missing-clip, revert-layer); } }",
			want: lowerLayer},
		{name: "var fallback revert returns to initial value",
			stylesheet: "#nested { clip: var(--missing-clip, revert); }",
			inlineClip: "", want: initialAuto},
		{name: "inline var fallback revert-layer restores named layer",
			stylesheet: "@layer base { #nested { clip: "+rect+"; } }",
			inlineClip: "var(--missing-clip, revert-layer)", want: lowerLayer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.stylesheet, tc.inlineClip)
			painted := 0
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					actual, expected := got.RGBAAt(x, y), tc.want.RGBAAt(x, y)
					if actual != expected {
						t.Fatalf("cascade rollback differs from expected baseline at (%d,%d): got %#v, want %#v", x, y, actual, expected)
					}
					if actual.A != 0 { painted++ }
				}
			}
			if painted == 0 { t.Fatal("clip result has no visible pixels; parity would be vacuous") }
		})
	}
}

 
// L1357: var()-produced revert-layer keywords may occur in successive
// author layers. Each rollback must remove only the current winning layer
// and continue until a concrete lower-layer value is found.
func TestNestedSVGClipVarFallbackRevertLayerChain(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLESHEET}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			transform="translate(1 0) rotate(7 0 0)"
			clip="auto" style="clip: ${INLINE_CLIP}">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(stylesheet, inlineClip string, presentationHint ...string) *image.RGBA {
		t.Helper()
		src := strings.NewReplacer("${STYLESHEET}", stylesheet,
			"${INLINE_CLIP}", inlineClip).Replace(document)
		if len(presentationHint) > 0 && presentationHint[0] != "" {
			src = strings.Replace(src, `clip="auto"`, `clip="`+presentationHint[0]+`"`, 1)
		}
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render(stylesheet=%q, inline clip=%q): %v", stylesheet, inlineClip, err) }
		return img
	}
	rect := "rect(1px, 6px, 5px, 2px)"
	base := render("@layer base { #nested { clip: "+rect+"; } }", "")
	presentation := render("", "", rect)
	importantBase := render("@layer high, middle, low; @layer low { #nested { clip: "+rect+" !important; } }", "")
	painted := 0
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			if base.RGBAAt(x, y).A != 0 { painted++ }
		}
	}
	if painted == 0 { t.Fatal("base-layer clip produced no visible pixels; rollback parity would be vacuous") }
	cases := []struct {
		name, stylesheet, inlineClip, hint string
		want *image.RGBA
	}{
		{name: "two successive stylesheet var rollbacks",
			stylesheet: "@layer base, middle, top; "+
				"@layer base { #nested { clip: "+rect+"; } } "+
				"@layer middle { #nested { clip: var(--missing-middle, revert-layer); } } "+
				"@layer top { #nested { clip: var(--missing-top, revert-layer); } }"},
		{name: "inline then two successive stylesheet var rollbacks",
			stylesheet: "@layer base, middle, top; "+
				"@layer base { #nested { clip: "+rect+"; } } "+
				"@layer middle { #nested { clip: var(--missing-middle, revert-layer); } } "+
				"@layer top { #nested { clip: var(--missing-top, revert-layer); } }",
			inlineClip: "var(--missing-inline, revert-layer)"},
		{name: "inline var rollback removes unlayered stylesheet declarations",
			stylesheet: "@layer base { #nested { clip: "+rect+"; } } "+
				"#nested { clip: auto; }",
			inlineClip: "var(--missing-inline, revert-layer)"},
		{name: "stylesheet var rollback removes unlayered stylesheet declarations",
			stylesheet: "@layer base { #nested { clip: "+rect+"; } } "+
				"#nested { clip: var(--missing-sheet, revert-layer); }"},
		{name: "inline var rollback reaches presentation hint",
			inlineClip: "var(--missing-inline, revert-layer)", hint: rect, want: presentation},
		{name: "important mixed var and literal rollback chain",
			stylesheet: "@layer high, middle, low; "+
				"@layer high { #nested { clip: var(--missing-high, revert-layer) !important; } } "+
				"@layer middle { #nested { clip: revert-layer !important; } } "+
				"@layer low { #nested { clip: "+rect+" !important; } }",
			want: importantBase},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := base
			if tc.want != nil { want = tc.want }
			got := render(tc.stylesheet, tc.inlineClip, tc.hint)
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					if actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y); actual != expected {
						t.Fatalf("rollback chain differs from base-layer raster at (%d,%d): got %#v, want %#v", x, y, actual, expected)
					}
				}
			}
		})
	}
}

// L1359: invalid-at-computed-value clip declarations become unset after
// custom-property substitution. They must not expose a presentation hint.
func TestNestedSVGClipInvalidCustomPropertyComputesAsUnset(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<style>${STYLESHEET}</style>
		<svg id="nested" x="8" y="5" width="16" height="12"
			viewBox="-4 -2 8 6" preserveAspectRatio="none"
			clip="rect(1px, 6px, 5px, 2px)">
			<rect x="-4" y="-2" width="8" height="6" fill="#20c040"/>
		</svg>
	</svg>`
	render := func(stylesheet string) *image.RGBA {
		t.Helper()
		src := strings.Replace(document, "${STYLESHEET}", stylesheet, 1)
		img, err := Render([]byte(src), Options{Width: 32, Height: 24})
		if err != nil {
			t.Fatalf("Render(stylesheet=%q): %v", stylesheet, err)
		}
		return img
	}

	// Explicit auto is the initial-value oracle. The SVG presentation hint
	// deliberately differs, so invalid computed values cannot pass by falling
	// back to the XML attribute.
	want := render("#nested { clip: auto; }")
	cases := []struct {
		name, stylesheet string
	}{
		{
			name:       "missing custom property without fallback",
			stylesheet: "#nested { clip: var(--missing-clip); }",
		},
		{
			name:       "cyclic custom property without fallback",
			stylesheet: "#nested { --clip-a: var(--clip-b); --clip-b: var(--clip-a); clip: var(--clip-a); }",
		},
		{
			name:       "cyclic custom property uses fallback",
			stylesheet: "#nested { --clip-a: var(--clip-b); --clip-b: var(--clip-a); clip: var(--clip-a, auto); }",
		},
		{
			name:       "malformed value after substitution",
			stylesheet: "#nested { --clip-value: not-a-clip; clip: var(--clip-value); }",
		},
		{
			name:       "malformed fallback after substitution",
			stylesheet: "#nested { clip: var(--missing-clip, not-a-clip); }",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.stylesheet)
			for y := 0; y < 24; y++ {
				for x := 0; x < 32; x++ {
					if actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y); actual != expected {
						t.Fatalf("invalid computed clip differs from unset/initial baseline at (%d,%d): got %#v, want %#v", x, y, actual, expected)
					}
				}
			}
		})
	}
}

// L1360: the legacy SVG clip property is non-inherited. Explicit inherit
// copies the parent's computed value; unset/initial and invalid values use
// the initial value instead, regardless of declaration origin.
func TestSVGClipComputedInheritanceAndInvalidValues(t *testing.T) {
	const inheritedClip = "rect(1px, 7px, 6px, 2px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			#sheet-inherit { clip: inherit; }
			#sheet-unset { clip: unset; }
			#sheet-initial { clip: initial; }
			#sheet-invalid { clip: not-a-clip; }
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, selector, inline string
		want string
	}{
		{name: "no declaration resets inherited struct state", selector: "plain", want: "auto"},
		{name: "stylesheet inherit", selector: "sheet-inherit", want: inheritedClip},
		{name: "stylesheet unset", selector: "sheet-unset", want: "auto"},
		{name: "stylesheet initial", selector: "sheet-initial", want: "auto"},
		{name: "stylesheet invalid literal", selector: "sheet-invalid", want: "auto"},
		{name: "inline inherit", selector: "plain", inline: "clip: inherit", want: inheritedClip},
		{name: "inline unset", selector: "plain", inline: "clip: unset", want: "auto"},
		{name: "inline initial", selector: "plain", inline: "clip: initial", want: "auto"},
		{name: "inline invalid literal", selector: "plain", inline: "clip: not-a-clip", want: "auto"},
	}
	parent := svgStyle{clip: inheritedClip}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": tc.selector}}
			if tc.inline != "" {
				child.attrs["style"] = tc.inline
			}
			child.parent = root
			got := styleFor(child, parent).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}

// L1361: inspect computed values for cascade rollback keywords directly.
// Raster output alone cannot distinguish several cases when a nested SVG's
// own viewport or an ancestor clip masks the descendant's computed clip.
func TestSVGClipComputedRevertAndRevertLayer(t *testing.T) {
	const hint = "rect(1px, 7px, 6px, 2px)"
	const lower = "rect(2px, 6px, 5px, 3px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			#sheet-revert { clip: revert; }
			@layer base, override;
			@layer base { #sheet-layer-rollback { clip: rect(2px, 6px, 5px, 3px); } }
			@layer override { #sheet-layer-rollback { clip: revert-layer; } }
			@layer base { #inline-layer-rollback { clip: rect(2px, 6px, 5px, 3px); } }
			#sheet-important-revert { clip: revert !important; }
			#inline-important-unlayered { clip: rect(2px, 6px, 5px, 3px) !important; }
			@layer important-override, important-base;
			@layer important-base { #sheet-important-layer { clip: rect(2px, 6px, 5px, 3px) !important; } }
			@layer important-override { #sheet-important-layer { clip: revert-layer !important; } }
			@layer important-base { #inline-important-layer { clip: rect(2px, 6px, 5px, 3px) !important; } }
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, inline string
		want string
	}{
		{name: "stylesheet revert discards author presentation hint", id: "sheet-revert", want: "auto"},
		{name: "inline revert discards author presentation hint", id: "plain", inline: "clip: revert", want: "auto"},
		{name: "stylesheet revert-layer restores lower named layer", id: "sheet-layer-rollback", want: lower},
		{name: "inline revert-layer restores lower named layer", id: "inline-layer-rollback", inline: "clip: revert-layer", want: lower},
		{name: "inline revert-layer falls through to presentation hint", id: "plain", inline: "clip: revert-layer", want: hint},
		{name: "important stylesheet revert-layer restores lower important layer", id: "sheet-important-layer", want: lower},
		{name: "named important stylesheet outranks inline important revert-layer", id: "inline-important-layer", inline: "clip: revert-layer !important", want: lower},
		{name: "inline important revert-layer rolls back unlayered stylesheet", id: "inline-important-unlayered", inline: "clip: revert-layer !important", want: hint},
		{name: "important stylesheet revert discards author value", id: "sheet-important-revert", want: "auto"},
	}
	parent := svgStyle{clip: "auto"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"id": tc.id, "clip": hint}
			if tc.inline != "" {
				attrs["style"] = tc.inline
			}
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: attrs, parent: root}
			got := styleFor(child, parent).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}

// L1362: var() substitution can reveal cascade rollback keywords. The
// rollback must use the winning declaration's origin/layer, then compute the
// newly exposed declaration without falling through an invalid value.
func TestSVGClipComputedVarRollbackKeywords(t *testing.T) {
	const hint = "rect(1px, 7px, 6px, 2px)"
	const lower = "rect(2px, 6px, 5px, 3px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			#sheet-var-revert { clip: var(--missing-clip, revert); }
			#inline-var-revert { clip: rect(2px, 6px, 5px, 3px); }
			@layer base, top;
			@layer base { #sheet-var-layer { clip: rect(2px, 6px, 5px, 3px); } }
			@layer top { #sheet-var-layer { clip: var(--missing-clip, revert-layer); } }
			@layer base { #inline-var-layer { clip: rect(2px, 6px, 5px, 3px); } }
			@layer base { #sheet-invalid-lower { clip: var(--missing-clip); } }
			@layer top { #sheet-invalid-lower { clip: var(--missing-top, revert-layer); } }
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, inline string
		want string
	}{
		{name: "stylesheet var fallback produces revert", id: "sheet-var-revert", want: "auto"},
		{name: "inline var fallback produces revert", id: "inline-var-revert", inline: "clip: var(--missing-clip, revert)", want: "auto"},
		{name: "stylesheet var fallback produces revert-layer", id: "sheet-var-layer", want: lower},
		{name: "inline var fallback produces revert-layer", id: "inline-var-layer", inline: "clip: var(--missing-inline, revert-layer)", want: lower},
		{name: "invalid exposed lower layer computes as unset", id: "sheet-invalid-lower", want: "auto"},
	}
	parent := svgStyle{clip: "auto"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"id": tc.id, "clip": hint}
			if tc.inline != "" {
				attrs["style"] = tc.inline
			}
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: attrs, parent: root}
			got := styleFor(child, parent).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}

// L1363: important declarations use reversed cascade-layer priority. A
// var()-substituted revert-layer must roll back the actual winning layer,
// including the unlayered inline layer, without disturbing higher-priority
// named important layers.
func TestSVGClipComputedImportantVarRevertLayer(t *testing.T) {
	const hint = "rect(1px, 7px, 6px, 2px)"
	const lower = "rect(2px, 6px, 5px, 3px)"
	const unlayered = "rect(3px, 5px, 4px, 4px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			@layer important-top, important-base;
			@layer important-base {
				#sheet-important-var { clip: rect(2px, 6px, 5px, 3px) !important; }
			}
			@layer important-top {
				#sheet-important-var { clip: var(--missing-clip, revert-layer) !important; }
			}
			#inline-important-var { clip: rect(3px, 5px, 4px, 4px) !important; }
			@layer important-base {
				#inline-named-important { clip: rect(2px, 6px, 5px, 3px) !important; }
			}
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, inline string
		want string
	}{
		{name: "stylesheet important var rollback reaches lower important layer", id: "sheet-important-var", want: lower},
		{name: "inline important var rollback removes unlayered inline layer", id: "plain", inline: "clip: var(--missing-inline, revert-layer) !important", want: hint},
		{name: "inline important var rollback removes unlayered stylesheet declaration too", id: "inline-important-var", inline: "clip: var(--missing-inline, revert-layer) !important", want: hint},
		{name: "named important stylesheet outranks inline important var declaration", id: "inline-named-important", inline: "clip: var(--missing-inline, revert-layer) !important", want: lower},
		{name: "inline important var revert resets author value", id: "plain", inline: "clip: var(--missing-inline, revert) !important", want: "auto"},
	}
	parent := svgStyle{clip: "auto"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"id": tc.id, "clip": hint}
			if tc.id == "inline-important-var" {
				attrs["style"] = "clip: " + unlayered + " !important"
			}
			if tc.inline != "" {
				attrs["style"] = tc.inline
			}
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: attrs, parent: root}
			got := styleFor(child, parent).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}

// L1364 regression: stylesheet revert-layer must re-enter the full author
// cascade, including inline declarations in the unlayered layer.
func TestSVGClipComputedRevertLayerExposesInlineDeclaration(t *testing.T) {
	const hint = "rect(1px, 7px, 6px, 2px)"
	const inlineValue = "rect(3px, 5px, 4px, 4px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			@layer important-top, important-base;
			@layer important-top {
				#inline-normal-after-rollback { clip: var(--missing-clip, revert-layer) !important; }
				#inline-important-after-rollback { clip: var(--missing-clip, revert-layer) !important; }
				#inline-after-chain { clip: var(--missing-top, revert-layer) !important; }
			}
			@layer important-base {
				#inline-after-chain { clip: var(--missing-base, revert-layer) !important; }
			}
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, inline string
	}{
		{name: "inline normal declaration exposed after important layer rollback", id: "inline-normal-after-rollback", inline: "clip: " + inlineValue},
		{name: "inline important declaration exposed after important layer rollback", id: "inline-important-after-rollback", inline: "clip: " + inlineValue + " !important"},
		{name: "inline declaration exposed after multiple important layer rollbacks", id: "inline-after-chain", inline: "clip: " + inlineValue + " !important"},
	}
	parent := svgStyle{clip: "auto"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{
				"id": tc.id, "clip": hint, "style": tc.inline,
			}, parent: root}
			got := styleFor(child, parent).clip
			if got != inlineValue {
				t.Fatalf("computed clip = %q, want inline declaration %q", got, inlineValue)
			}
		})
	}
}

// L1365: inline revert-layer removes the complete unlayered author layer,
// then continues through named layers and finally the presentation hint.
func TestSVGClipComputedInlineVarRevertLayerChain(t *testing.T) {
	const hint = "rect(1px, 7px, 6px, 2px)"
	const base = "rect(2px, 6px, 5px, 3px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			@layer base, top;
			@layer base {
				#inline-to-base { clip: rect(2px, 6px, 5px, 3px); }
				#inline-chain { clip: rect(2px, 6px, 5px, 3px); }
			}
			@layer top {
				#inline-chain { clip: var(--missing-top, revert-layer); }
			}
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, want string
	}{
		{name: "inline rollback exposes named normal layer", id: "inline-to-base", want: base},
		{name: "inline rollback continues through a second named layer", id: "inline-chain", want: base},
		{name: "inline rollback with no remaining author declarations reaches presentation hint", id: "inline-hint", want: hint},
	}
	parent := svgStyle{clip: "auto"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"id": tc.id, "clip": hint}
			attrs["style"] = "--inline-rollback: revert-layer; clip: var(--inline-rollback)"
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: attrs, parent: root}
			got := styleFor(child, parent).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}


// L1366: CSS-wide keywords declared as custom-property values are handled by
// the custom-property cascade itself. They must not be confused with a
// revert-layer token produced later by var() fallback in the consuming
// property. Invalid-at-computed-value inline declarations compute as unset;
// they do not reveal a lower-priority clip declaration or presentation hint.
func TestSVGClipDistinguishesCustomPropertyRollbackFromVarFallback(t *testing.T) {
	const hint = "rect(1px, 15px, 14px, 1px)"
	const base = "rect(3px, 13px, 12px, 3px)"
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			@layer base, top;
			@layer base {
				#custom-sheet-rollback { --clip-value: rect(3px, 13px, 12px, 3px); }
				#custom-inline-rollback { --clip-value: rect(3px, 13px, 12px, 3px); }
			}
			@layer top {
				#custom-sheet-rollback { --clip-value: revert-layer; }
			}
			#invalid-inline-clip { clip: rect(4px, 12px, 11px, 4px); }\n\t\t\t@layer base { #custom-var-fallback { clip: rect(3px, 13px, 12px, 3px); } }
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	cases := []struct {
		name, id, inline, want string
	}{
		{
			name: "stylesheet custom-property revert-layer exposes its lower custom-property value",
			id: "custom-sheet-rollback",
			inline: "clip: var(--clip-value)",
			want: base,
		},
		{
			name: "inline custom-property revert-layer exposes lower custom-property value",
			id: "custom-inline-rollback",
			inline: "--clip-value: revert-layer; clip: var(--clip-value)",
			want: base,
		},
		{
			name: "custom-property rollback with no lower value makes consuming inline clip unset",
			id: "custom-no-fallback",
			inline: "--clip-value: revert-layer; clip: var(--clip-value)",
			want: "auto",
		},
		{
			name: "invalid inline var substitution does not expose stylesheet clip or presentation hint",
			id: "invalid-inline-clip",
			inline: "clip: var(--missing-clip)",
			want: "auto",
		},
		{
			name: "var fallback keyword rolls back the consuming clip property",
			id: "custom-var-fallback",
			inline: "clip: var(--missing-clip, revert-layer)",
			want: base,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{
				"id": tc.id, "clip": hint, "style": tc.inline,
			}, parent: root}
			got := styleFor(child, svgStyle{clip: "auto"}).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}


// L1367: custom-property revert-layer is evaluated in the custom property's
// own cascade. Rollback must continue through each winning layer, use the
// reversed order for important declarations, and inherit only after all local
// candidates have been removed. An invalid winning custom property must not
// reveal a lower-priority declaration.
func TestSVGCustomPropertyRollbackAcrossLayersAndComputedInvalidity(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			@layer normal-base, normal-middle, normal-top;
			@layer normal-base { #normal-chain { --value: base-normal; } }
			@layer normal-middle { #normal-chain { --value: revert-layer; } }
			@layer normal-top { #normal-chain { --value: revert-layer; } }

			@layer important-top, important-middle, important-base;
			@layer important-top { #important-chain { --value: revert-layer !important; } }
			@layer important-middle { #important-chain { --value: revert-layer !important; } }
			@layer important-base { #important-chain { --value: base-important !important; } }

			@layer invalid-base, invalid-top;
			@layer invalid-base { #invalid-chain { --value: lower-valid; } }
			@layer invalid-top { #invalid-chain { --value: var(--missing); } }

			#inherited-parent { --inherited: parent-value; }
			@layer normal-top { #inherited-child { --inherited: revert-layer; } }
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}

	cases := []struct {
		name, id, property, want string
	}{
		{name: "normal rollback traverses multiple layers", id: "normal-chain", property: "--value", want: "base-normal"},
		{name: "important rollback traverses layers in reversed order", id: "important-chain", property: "--value", want: "base-important"},
		{name: "invalid winning custom property does not expose lower declaration", id: "invalid-chain", property: "--value", want: "var(--missing)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": tc.id}, parent: root}
			got, ok := cssCustomPropertyValue(node, tc.property)
			if !ok || got != tc.want {
				t.Fatalf("custom property = (%q, %t), want (%q, true)", got, ok, tc.want)
			}
		})
	}

	invalidNode := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "invalid-chain"}, parent: root}
	resolved, err := resolveCSSVariables(invalidNode, "var(--value, consumer-fallback)")
	if err != nil || resolved != "consumer-fallback" {
		t.Fatalf("invalid winning custom property substitution = (%q, %v), want (%q, nil)", resolved, err, "consumer-fallback")
	}

	parent := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "inherited-parent"}, parent: root}
	child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "inherited-child"}, parent: parent}
	got, ok := cssCustomPropertyValue(child, "--inherited")
	if !ok || got != "parent-value" {
		t.Fatalf("inherited custom property = (%q, %t), want (%q, true)", got, ok, "parent-value")
	}
}


// L1368: custom properties are inherited, but the CSS-wide keywords do not
// all share inheritance semantics. In particular, revert reaches the
// guaranteed-invalid initial value when no lower origin is modeled, whereas
// inherit and unset use the parent's computed custom-property value.
func TestSVGCustomPropertyCSSWideKeywordInheritanceSemantics(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: `
			#custom-parent {
				--revert: parent-revert;
				--initial: parent-initial;
				--inherit: parent-inherit;
				--unset: parent-unset;
			}
			#custom-child {
				--revert: revert;
				--initial: initial;
				--inherit: inherit;
				--unset: unset;
			}
		`},
	}}
	for _, child := range root.children {
		child.parent = root
	}
	parent := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "custom-parent"}, parent: root}
	child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "custom-child"}, parent: parent}

	cases := []struct {
		name string
		want string
		ok   bool
	}{
		{name: "revert reaches guaranteed-invalid initial value", want: "", ok: false},
		{name: "initial is guaranteed-invalid", want: "", ok: false},
		{name: "inherit uses parent computed value", want: "parent-inherit", ok: true},
		{name: "unset inherits inherited custom property", want: "parent-unset", ok: true},
	}
	properties := []string{"--revert", "--initial", "--inherit", "--unset"}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := cssCustomPropertyValue(child, properties[i])
			if got != tc.want || ok != tc.ok {
				t.Fatalf("custom property = (%q, %t), want (%q, %t)", got, ok, tc.want, tc.ok)
			}
		})
	}
}


// L1369: inline custom-property declarations use the same CSS-wide keyword
// semantics as stylesheet declarations. Nested var() references on a child
// resolve inherited custom-property values without changing the parent's
// computed value.
func TestSVGInlineCustomPropertyKeywordsAndInheritedVarReferences(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
	parent := &svgNode{
		name: "g", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "--parent-token: parent-value; --inline-revert: parent-revert; --inline-inherit: parent-inherit; --inline-unset: parent-unset"},
		parent: root,
	}
	child := &svgNode{
		name: "rect", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "--inline-revert: revert; --inline-inherit: inherit; --inline-unset: unset; --inline-initial: initial; --child-token: var(--parent-token)"},
		parent: parent,
	}

	cases := []struct {
		name, property, want string
		ok bool
	}{
		{name: "inline revert is guaranteed-invalid", property: "--inline-revert", want: "", ok: false},
		{name: "inline inherit uses parent value", property: "--inline-inherit", want: "parent-inherit", ok: true},
		{name: "inline unset inherits parent value", property: "--inline-unset", want: "parent-unset", ok: true},
		{name: "inline initial is guaranteed-invalid", property: "--inline-initial", want: "", ok: false},
		{name: "inline nested token stream is retained", property: "--child-token", want: "var(--parent-token)", ok: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := cssCustomPropertyValue(child, tc.property)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("custom property = (%q, %t), want (%q, %t)", got, ok, tc.want, tc.ok)
			}
		})
	}

	resolved, err := resolveCSSVariables(child, "var(--child-token, child-fallback)")
	if err != nil || resolved != "parent-value" {
		t.Fatalf("nested inherited var() = (%q, %v), want (%q, nil)", resolved, err, "parent-value")
	}
	parentValue, ok := cssCustomPropertyValue(parent, "--parent-token")
	if !ok || parentValue != "parent-value" {
		t.Fatalf("parent computed custom property = (%q, %t), want (%q, true)", parentValue, ok, "parent-value")
	}
}


// L1370: opacity-family presentation properties must substitute custom
// properties before parsing numeric values. Invalid computed values follow
// each property's inherited/non-inherited unset behavior.
func TestSVGOpacityPropertiesResolveCustomPropertiesAtComputedValueTime(t *testing.T) {
	parent := svgStyle{opacity: 0.8, fillOpacity: 0.6, strokeOpacity: 0.7}
	cases := []struct {
		name, declarations string
		wantOpacity, wantFillOpacity, wantStrokeOpacity float64
	}{
		{
			name: "custom properties resolve for all opacity properties",
			declarations: "--a: 25%; --b: 50%; --c: 75%; opacity: var(--a); fill-opacity: var(--b); stroke-opacity: var(--c)",
			wantOpacity: 0.25, wantFillOpacity: 0.5, wantStrokeOpacity: 0.75,
		},
		{
			name: "consumer fallback resolves before numeric parsing",
			declarations: "opacity: var(--missing, 40%); fill-opacity: var(--missing, 30%); stroke-opacity: var(--missing, 20%)",
			wantOpacity: 0.4, wantFillOpacity: 0.3, wantStrokeOpacity: 0.2,
		},
		{
			name: "invalid opacity is initial while invalid inherited opacities inherit",
			declarations: "opacity: var(--missing); fill-opacity: var(--missing); stroke-opacity: var(--missing)",
			wantOpacity: 1, wantFillOpacity: 0.6, wantStrokeOpacity: 0.7,
		},
		{
			name: "explicit CSS-wide keywords preserve inheritance rules",
			declarations: "opacity: inherit; fill-opacity: unset; stroke-opacity: initial",
			wantOpacity: 0.8, wantFillOpacity: 0.6, wantStrokeOpacity: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{
				name: "rect", namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"style": tc.declarations},
			}
			got := styleFor(node, parent)
			if math.Abs(got.opacity-tc.wantOpacity) > 1e-9 ||
				math.Abs(got.fillOpacity-tc.wantFillOpacity) > 1e-9 ||
				math.Abs(got.strokeOpacity-tc.wantStrokeOpacity) > 1e-9 {
				t.Fatalf("computed opacity tuple = (%v, %v, %v), want (%v, %v, %v)",
					got.opacity, got.fillOpacity, got.strokeOpacity,
					tc.wantOpacity, tc.wantFillOpacity, tc.wantStrokeOpacity)
			}
		})
	}
}


// L1371: inherited SVG presentation properties substitute var() before
// keyword/value validation. Invalid computed values behave as unset.
func TestSVGInheritedPresentationPropertiesResolveCustomProperties(t *testing.T) {
	parent := svgStyle{
		fillRule: "evenodd", clipRule: "evenodd", visibility: "hidden",
		lineCap: "round", lineJoin: "bevel", miterLimit: 7,
		dashArray: []float64{3, 2}, dashOffset: 4,
	}
	cases := []struct {
		name, declarations string
		fillRule, clipRule, visibility, lineCap, lineJoin string
		miterLimit, dashOffset float64
		dashArray []float64
	}{
		{
			name: "custom values resolve across inherited properties",
			declarations: "--rule: nonzero; --cap: square; --join: round; --limit: 9; --dash: 5 2; --offset: 6; --visibility: visible; fill-rule: var(--rule); clip-rule: var(--rule); stroke-linecap: var(--cap); stroke-linejoin: var(--join); stroke-miterlimit: var(--limit); stroke-dasharray: var(--dash); stroke-dashoffset: var(--offset); visibility: var(--visibility)",
			fillRule: "nonzero", clipRule: "nonzero", visibility: "visible",
			lineCap: "square", lineJoin: "round", miterLimit: 9,
			dashArray: []float64{5, 2}, dashOffset: 6,
		},
		{
			name: "consumer fallbacks resolve before validation",
			declarations: "fill-rule: var(--missing, nonzero); clip-rule: var(--missing, nonzero); stroke-linecap: var(--missing, butt); stroke-linejoin: var(--missing, miter); stroke-miterlimit: var(--missing, 5); stroke-dasharray: var(--missing, 4 3); stroke-dashoffset: var(--missing, 2); visibility: var(--missing, visible)",
			fillRule: "nonzero", clipRule: "nonzero", visibility: "visible",
			lineCap: "butt", lineJoin: "miter", miterLimit: 5,
			dashArray: []float64{4, 3}, dashOffset: 2,
		},
		{
			name: "invalid computed values inherit parent",
			declarations: "fill-rule: var(--missing); clip-rule: var(--missing); stroke-linecap: var(--missing); stroke-linejoin: var(--missing); stroke-miterlimit: var(--missing); stroke-dasharray: var(--missing); stroke-dashoffset: var(--missing); visibility: var(--missing)",
			fillRule: "evenodd", clipRule: "evenodd", visibility: "hidden",
			lineCap: "round", lineJoin: "bevel", miterLimit: 7,
			dashArray: []float64{3, 2}, dashOffset: 4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": tc.declarations}}
			got := styleFor(node, parent)
			if got.fillRule != tc.fillRule || got.clipRule != tc.clipRule ||
				got.visibility != tc.visibility || got.lineCap != tc.lineCap ||
				got.lineJoin != tc.lineJoin || math.Abs(got.miterLimit-tc.miterLimit) > 1e-9 ||
				math.Abs(got.dashOffset-tc.dashOffset) > 1e-9 {
				t.Fatalf("computed inherited properties mismatch: fill-rule=%q clip-rule=%q visibility=%q cap=%q join=%q miter=%v dashoffset=%v",
					got.fillRule, got.clipRule, got.visibility, got.lineCap, got.lineJoin, got.miterLimit, got.dashOffset)
			}
			if len(got.dashArray) != len(tc.dashArray) {
				t.Fatalf("dasharray = %v, want %v", got.dashArray, tc.dashArray)
			}
			for i := range tc.dashArray {
				if math.Abs(got.dashArray[i]-tc.dashArray[i]) > 1e-9 {
					t.Fatalf("dasharray = %v, want %v", got.dashArray, tc.dashArray)
				}
			}
		})
	}
}


// L1372: remaining SVG style fields substitute custom properties before
// keyword handling and validation, preserving inherited/non-inherited rules.
func TestSVGRemainingStylePropertiesResolveCustomProperties(t *testing.T) {
	parent := svgStyle{
		fontSize: 20, strokeWidth: 3, nonScalingStroke: true,
		colorInterpolationFilters: "sRGB",
	}
	cases := []struct {
		name, declarations string
		fontSize, strokeWidth float64
		nonScalingStroke bool
		colorInterpolationFilters string
	}{
		{
			name: "custom values resolve",
			declarations: "--font: 24px; --width: 5; --effect: none; --filter: linearRGB; font-size: var(--font); stroke-width: var(--width); vector-effect: var(--effect); color-interpolation-filters: var(--filter)",
			fontSize: 24, strokeWidth: 5, nonScalingStroke: false, colorInterpolationFilters: "linearRGB",
		},
		{
			name: "consumer fallbacks resolve",
			declarations: "font-size: var(--missing, 18px); stroke-width: var(--missing, 2); vector-effect: var(--missing, non-scaling-stroke); color-interpolation-filters: var(--missing, auto)",
			fontSize: 18, strokeWidth: 2, nonScalingStroke: true, colorInterpolationFilters: "auto",
		},
		{
			name: "invalid inherited values inherit while vector effect unsets",
			declarations: "font-size: var(--missing); stroke-width: var(--missing); vector-effect: var(--missing); color-interpolation-filters: var(--missing)",
			fontSize: 20, strokeWidth: 3, nonScalingStroke: false, colorInterpolationFilters: "sRGB",
		},
		{
			name: "CSS wide keywords follow property inheritance",
			declarations: "font-size: unset; stroke-width: inherit; vector-effect: inherit; color-interpolation-filters: unset",
			fontSize: 20, strokeWidth: 3, nonScalingStroke: true, colorInterpolationFilters: "sRGB",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": tc.declarations}}
			got := styleFor(node, parent)
			if math.Abs(got.fontSize-tc.fontSize) > 1e-9 ||
				math.Abs(got.strokeWidth-tc.strokeWidth) > 1e-9 ||
				got.nonScalingStroke != tc.nonScalingStroke ||
				got.colorInterpolationFilters != tc.colorInterpolationFilters {
				t.Fatalf("computed style mismatch: font-size=%v stroke-width=%v vector-effect=%t color-interpolation-filters=%q",
					got.fontSize, got.strokeWidth, got.nonScalingStroke, got.colorInterpolationFilters)
			}
		})
	}
}


// L1373: invalid paint tokens after successful var() substitution must
// compute as unset and preserve the full inherited paint/context state.
func TestSVGInvalidSubstitutedPaintPreservesInheritedState(t *testing.T) {
	parent := svgStyle{
		fill: color.RGBA{R: 10, G: 20, B: 30, A: 255}, fillRef: "parent-fill",
		stroke: color.RGBA{R: 40, G: 50, B: 60, A: 255}, strokeRef: "parent-stroke",
		currentColor: color.RGBA{R: 70, G: 80, B: 90, A: 255},
		fillPaintContext: true, fillPaintBounds: floatBounds{minX: 1, minY: 2, maxX: 3, maxY: 4},
		fillPaintTransform: matrix{a: 2, d: 3}, fillPaintUserTransform: matrix{a: 4, d: 5},
		strokePaintContext: true, strokePaintBounds: floatBounds{minX: 5, minY: 6, maxX: 7, maxY: 8},
		strokePaintTransform: matrix{a: 6, d: 7}, strokePaintUserTransform: matrix{a: 8, d: 9},
	}
	node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"style": "--bad-paint: definitely-not-a-paint; fill: var(--bad-paint); stroke: var(--bad-paint); color: var(--bad-paint)",
	}}
	got := styleFor(node, parent)
	if got.fill != parent.fill || got.fillRef != parent.fillRef ||
		got.stroke != parent.stroke || got.strokeRef != parent.strokeRef ||
		got.currentColor != parent.currentColor {
		t.Fatalf("invalid substituted paint did not inherit colors/references: fill=%v/%q stroke=%v/%q currentColor=%v",
			got.fill, got.fillRef, got.stroke, got.strokeRef, got.currentColor)
	}
	if !got.fillPaintContext || got.fillPaintBounds != parent.fillPaintBounds ||
		got.fillPaintTransform != parent.fillPaintTransform || got.fillPaintUserTransform != parent.fillPaintUserTransform {
		t.Fatalf("invalid fill did not preserve inherited context metadata: %+v", got)
	}
	if !got.strokePaintContext || got.strokePaintBounds != parent.strokePaintBounds ||
		got.strokePaintTransform != parent.strokePaintTransform || got.strokePaintUserTransform != parent.strokePaintUserTransform {
		t.Fatalf("invalid stroke did not preserve inherited context metadata: %+v", got)
	}
}

func TestSVGPaintCustomPropertyFallbackAndCurrentColor(t *testing.T) {
	parent := svgStyle{
		fill: color.Black, stroke: color.Black, currentColor: color.RGBA{R: 12, G: 34, B: 56, A: 255},
	}
	node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"style": "fill: var(--missing, currentColor); stroke: var(--missing, currentColor)",
	}}
	got := styleFor(node, parent)
	want := color.RGBA{R: 12, G: 34, B: 56, A: 255}
	if got.fill != want || got.stroke != want {
		t.Fatalf("paint fallback currentColor mismatch: fill=%v stroke=%v want=%v", got.fill, got.stroke, want)
	}
}


func TestCSSCascadeCandidateResolverAppliesSubstitutionRollback(t *testing.T) {
	const highRank = 100
	const lowRank = 90
	candidates := []cssCascadeCandidate{
		{value: "var(--rollback)", layer: "high", layerRank: highRank, important: true},
		{value: "red", layer: "low", layerRank: lowRank, important: true},
	}
	resolved, ok := resolveCSSCascadeCandidates(candidates, func(value string) (string, bool) {
		if value == "var(--rollback)" {
			return "revert-layer", true
		}
		return value, true
	})
	if !ok || resolved.value != "red" || resolved.layer != "low" {
		t.Fatalf("resolved candidate = %#v, ok=%v; want lower layer red", resolved, ok)
	}
}

func TestCSSCascadeCandidateResolverKeepsDeclarationMetadata(t *testing.T) {
	candidate := cssCascadeCandidate{
		value: "var(--paint)", important: true, layer: "theme",
		layerRank: 17, inline: false, ids: 1, classes: 2, types: 3,
		ruleOrder: 4, declarationOrder: 5,
	}
	resolved, ok := resolveCSSCascadeCandidates([]cssCascadeCandidate{candidate}, func(value string) (string, bool) {
		if value != "var(--paint)" {
			t.Fatalf("substitution input = %q", value)
		}
		return "blue", true
	})
	if !ok || resolved.value != "blue" || resolved.layer != "theme" ||
		!resolved.important || resolved.layerRank != 17 || resolved.ids != 1 ||
		resolved.classes != 2 || resolved.types != 3 || resolved.ruleOrder != 4 ||
		resolved.declarationOrder != 5 {
		t.Fatalf("resolved candidate lost cascade metadata: %#v, ok=%v", resolved, ok)
	}
}

func TestCSSCascadeCandidateResolverInvalidSubstitutionComputesUnset(t *testing.T) {
	candidates := []cssCascadeCandidate{
		{value: "var(--missing)", layer: "high", layerRank: 10},
		{value: "red", layer: "low", layerRank: 1},
	}
	resolved, ok := resolveCSSCascadeCandidates(candidates, func(string) (string, bool) {
		return "", false
	})
	if !ok || resolved.value != "unset" || resolved.layer != "high" {
		t.Fatalf("invalid substitution = %#v, ok=%v; want winning declaration computed as unset", resolved, ok)
	}
}

// L1378: SVG clip uses the shared post-substitution cascade resolver. These
// cases protect layer rollback, computed-value invalidation, and the
// presentation-attribute fallback boundary during the consumer migration.
func TestSVGClipUsesSharedPostSubstitutionCascadeResolver(t *testing.T) {
	const baseClip = "rect(1px, 14px, 10px, 2px)"
	const hintClip = "rect(2px, 12px, 9px, 3px)"
	cases := []struct {
		name, stylesheet, inlineStyle, hint, want string
	}{
		{
			name: "stylesheet var rollback removes the winning layer",
			stylesheet: "@layer base, override; @layer base { #target { clip: " + baseClip + "; } } @layer override { #target { --rollback: revert-layer; clip: var(--rollback); } }",
			want: baseClip,
		},
		{
			name: "inline var rollback removes the unlayered author layer",
			stylesheet: "@layer base { #target { clip: " + baseClip + "; } }",
			inlineStyle: "clip: var(--missing, revert-layer)",
			want: baseClip,
		},
		{
			name: "invalid computed value does not reveal lower author declaration",
			stylesheet: "@layer base, override; @layer base { #target { clip: " + baseClip + "; } } @layer override { #target { clip: var(--missing); } }",
			want: "auto",
		},
		{
			name: "revert-layer exhaustion falls back to presentation hint",
			stylesheet: "@layer only { #target { clip: revert-layer; } }",
			hint: hintClip,
			want: hintClip,
		},
		{
			name: "revert reaches initial value rather than presentation hint",
			stylesheet: "#target { clip: revert; }",
			hint: hintClip,
			want: "auto",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
			if tc.stylesheet != "" {
				style := &svgNode{name: "style", namespaceURI: svgNamespaceURI, text: tc.stylesheet, parent: root}
				root.children = []*svgNode{style}
			}
			attrs := map[string]string{"id": "target"}
			if tc.inlineStyle != "" {
				attrs["style"] = tc.inlineStyle
			}
			if tc.hint != "" {
				attrs["clip"] = tc.hint
			}
			target := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: attrs, parent: root}
			got := styleFor(target, svgStyle{clip: "auto"}).clip
			if got != tc.want {
				t.Fatalf("computed clip = %q, want %q", got, tc.want)
			}
		})
	}
}

// L1380: opacity-family consumers apply CSS-wide rollback after var()
// substitution and discard invalid raw declarations before selecting a
// winner. Opacity is non-inherited; fill/stroke opacity are inherited.
func TestSVGOpacityPropertiesUseSharedPostSubstitutionCascadeResolver(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
	root.children = []*svgNode{{
		name: "style", namespaceURI: svgNamespaceURI, parent: root,
		text: "@layer base, override; " +
			"@layer base { #target { opacity: 0.25; fill-opacity: 0.35; stroke-opacity: 0.45; } } " +
			"@layer override { #target { opacity: var(--missing, revert-layer); fill-opacity: var(--missing, revert-layer); stroke-opacity: var(--missing, revert-layer); } }",
	}}
	node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
	parent := svgStyle{opacity: 0.8, fillOpacity: 0.6, strokeOpacity: 0.7}
	got := styleFor(node, parent)
	if math.Abs(got.opacity-0.25) > 1e-9 ||
		math.Abs(got.fillOpacity-0.35) > 1e-9 ||
		math.Abs(got.strokeOpacity-0.45) > 1e-9 {
		t.Fatalf("var()-produced revert-layer opacity tuple = (%v, %v, %v), want (0.25, 0.35, 0.45)",
			got.opacity, got.fillOpacity, got.strokeOpacity)
	}

	t.Run("invalid raw declaration is discarded before cascade", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { opacity: 0.25; } } @layer override { #target { opacity: not-a-number; } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		if value := styleFor(node, svgStyle{opacity: 0.8}).opacity; math.Abs(value-0.25) > 1e-9 {
			t.Fatalf("opacity after invalid declaration = %v, want 0.25", value)
		}
	})

	t.Run("invalid substituted values compute as unset", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { opacity: 0.25; fill-opacity: 0.35; } } @layer override { #target { opacity: var(--missing); fill-opacity: var(--missing); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{opacity: 0.8, fillOpacity: 0.6})
		if math.Abs(got.opacity-1) > 1e-9 || math.Abs(got.fillOpacity-0.6) > 1e-9 {
			t.Fatalf("invalid computed opacity tuple = (%v, %v), want (1, 0.6)", got.opacity, got.fillOpacity)
		}
	})

	t.Run("exhausted author layer restores presentation hint", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { opacity: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target", "opacity": "0.3"}, parent: root}
		if value := styleFor(node, svgStyle{opacity: 0.8}).opacity; math.Abs(value-0.3) > 1e-9 {
			t.Fatalf("opacity after author-layer exhaustion = %v, want 0.3", value)
		}
	})
}

// L1383: vector-effect is non-inherited, but still participates in
// post-substitution cascade rollback before its initial/unset behavior.
func TestSVGVectorEffectUsesSharedPostSubstitutionCascadeResolver(t *testing.T) {
	t.Run("var fallback restores lower author layer", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { vector-effect: non-scaling-stroke; } } @layer override { #target { vector-effect: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		if got := styleFor(node, svgStyle{}).nonScalingStroke; !got {
			t.Fatal("vector-effect rollback did not restore non-scaling-stroke")
		}
	})

	t.Run("invalid computed value uses non-inherited initial value", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { vector-effect: non-scaling-stroke; } } @layer override { #target { vector-effect: var(--missing); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		if got := styleFor(node, svgStyle{nonScalingStroke: true}).nonScalingStroke; got {
			t.Fatal("invalid vector-effect should compute to initial none")
		}
	})

	t.Run("presentation hint returns after author layer exhaustion", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { vector-effect: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target", "vector-effect": "non-scaling-stroke"}, parent: root}
		if got := styleFor(node, svgStyle{}).nonScalingStroke; !got {
			t.Fatal("vector-effect rollback did not restore presentation hint")
		}
	})
}


// L1384: stroke geometry properties are inherited, but must resolve
// var()-produced revert-layer before applying their distinct initial values.
func TestSVGStrokeGeometryPropertiesUsePostSubstitutionCascadeResolver(t *testing.T) {
	t.Run("var fallback restores lower author layer", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { stroke-width: 8; stroke-dasharray: 8 2; stroke-dashoffset: -3; } } @layer override { #target { stroke-width: var(--missing, revert-layer); stroke-dasharray: var(--missing, revert-layer); stroke-dashoffset: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{strokeWidth: 2, dashArray: []float64{3, 1}, dashOffset: 4})
		if got.strokeWidth != 8 {
			t.Fatalf("stroke-width = %v, want lower-layer value 8", got.strokeWidth)
		}
		if len(got.dashArray) != 2 || got.dashArray[0] != 8 || got.dashArray[1] != 2 {
			t.Fatalf("stroke-dasharray = %v, want [8 2]", got.dashArray)
		}
		if got.dashOffset != -3 {
			t.Fatalf("stroke-dashoffset = %v, want lower-layer value -3", got.dashOffset)
		}
	})

	t.Run("invalid substituted values compute as unset", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; @layer base { #target { stroke-width: 8; stroke-dasharray: 8 2; stroke-dashoffset: 5; } } @layer override { #target { stroke-width: var(--missing); stroke-dasharray: var(--missing); stroke-dashoffset: var(--missing); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{strokeWidth: 2, dashArray: []float64{3, 1}, dashOffset: 4})
		if got.strokeWidth != 2 || got.dashOffset != 4 {
			t.Fatalf("invalid substituted values did not inherit: width=%v offset=%v", got.strokeWidth, got.dashOffset)
		}
		if len(got.dashArray) != 2 || got.dashArray[0] != 3 || got.dashArray[1] != 1 {
			t.Fatalf("invalid substituted dasharray = %v, want inherited [3 1]", got.dashArray)
		}
	})

	t.Run("presentation hints return after author layer exhaustion", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { stroke-width: var(--missing, revert-layer); stroke-dasharray: var(--missing, revert-layer); stroke-dashoffset: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"id": "target", "stroke-width": "9", "stroke-dasharray": "7 1", "stroke-dashoffset": "-4",
		}, parent: root}
		got := styleFor(node, svgStyle{strokeWidth: 2, dashArray: []float64{3, 1}, dashOffset: 4})
		if got.strokeWidth != 9 || got.dashOffset != -4 {
			t.Fatalf("presentation hints not restored: width=%v offset=%v", got.strokeWidth, got.dashOffset)
		}
		if len(got.dashArray) != 2 || got.dashArray[0] != 7 || got.dashArray[1] != 1 {
			t.Fatalf("presentation dasharray = %v, want [7 1]", got.dashArray)
		}
	})

	t.Run("initial and revert use each property's initial value", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "#target { stroke-width: revert; stroke-dasharray: revert; stroke-dashoffset: revert; }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{strokeWidth: 2, dashArray: []float64{3, 1}, dashOffset: 4})
		if got.strokeWidth != 1 || got.dashArray != nil || got.dashOffset != 0 {
			t.Fatalf("revert initial values = width:%v dash:%v offset:%v", got.strokeWidth, got.dashArray, got.dashOffset)
		}
	})
}



 // L1279: nested svg is a container element, not an allowed SVG 1.1
 // clipPath child. Keep this separate from SVG 2 or implementation extensions.
func TestClipPathNestedSVGChildIsRejectedBySVG11ContentModel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><clipPath id="nested-viewport">
			<svg x="4" y="2" width="8" height="8" viewBox="0 0 4 4">
				<rect width="4" height="4"/>
			</svg>
		</clipPath></defs>
		<rect width="16" height="12" fill="green" clip-path="url(#nested-viewport)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 16, Height: 12})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(nested svg child in SVG 1.1 ClipPath) error = %v, want ErrUnsupportedElement", err)
	}
}

// L1282: SVG 1.1 requires a use child of clipPath to reference a path,
// text, or basic shape directly; group and use targets are indirect.
func TestClipPathUseRequiresDirectGeometryReference(t *testing.T) {
	cases := []struct {
		name, definitions, href string
		wantError bool
	}{
		{
			name: "direct basic shape reference",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			href: "#shape",
		},
		{
			name: "group reference is indirect",
			definitions: `<g id="group"><rect width="8" height="8"/></g>`,
			href: "#group",
			wantError: true,
		},
		{
			name: "use reference is indirect",
			definitions: `<rect id="shape" width="8" height="8"/><use id="alias" href="#shape"/>`,
			href: "#alias",
			wantError: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<defs>` + tc.definitions + `
					<clipPath id="clip"><use href="` + tc.href + `"/></clipPath>
				</defs>
				<rect width="16" height="12" fill="green" clip-path="url(#clip)"/>
			</svg>`)
			_, err := Render(src, Options{Width: 16, Height: 12})
			if tc.wantError {
				if !errors.Is(err, ErrUnsupportedElement) {
					t.Fatalf("Render(indirect clipPath use) error = %v, want ErrUnsupportedElement", err)
				}
			} else if err != nil {
				t.Fatalf("Render(direct clipPath use) error = %v, want nil", err)
			}
		})
	}
}


// L1283: descriptive and animation children are permitted by the SVG 1.1
// ClipPath content model but do not independently contribute silhouettes.
func TestClipPathDescriptiveAndAnimationChildrenDoNotContributeGeometry(t *testing.T) {
	render := func(children string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
			<defs><clipPath id="clip">` + children + `</clipPath></defs>
			<rect width="16" height="12" fill="green" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 16, Height: 12})
		if err != nil {
			t.Fatalf("Render(ClipPath children): %v", err)
		}
		return img
	}
	withNonGeometry := render(`<title>clip title</title><desc>clip description</desc>
		<metadata>metadata payload</metadata>
		<animate attributeName="opacity" from="0" to="1" dur="1s"/>
		<animateColor attributeName="fill" from="red" to="blue" dur="1s"/>
		<animateMotion dur="1s" path="M0 0 L1 1"/>
		<animateTransform attributeName="transform" type="rotate" from="0" to="90" dur="1s"/>
		<set attributeName="opacity" to="0.5" begin="0s"/>
		<rect width="8" height="12"/>`)
	geometryOnly := render(`<rect width="8" height="12"/>`)
	if !bytes.Equal(withNonGeometry.Pix, geometryOnly.Pix) {
		t.Fatal("descriptive/animation children changed the static ClipPath silhouette")
	}
}


// L1284: ClipPath use references share the SVG2 href precedence and the
// legacy XLink fallback used by ordinary use instances. ClipPath still
// requires the resolved target itself to be an allowed geometry element.
func TestClipPathUseReferenceHrefVariants(t *testing.T) {
	cases := []struct {
		name, definitions, referenceAttrs string
		wantError bool
	}{
		{
			name: "SVG href direct shape",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			referenceAttrs: `href="#shape"`,
		},
		{
			name: "XLink href direct shape fallback",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			referenceAttrs: `xlink:href="#shape"`,
		},
		{
			name: "percent encoded fragment",
			definitions: `<rect id="shape-one" width="8" height="8"/>`,
			referenceAttrs: `href="#shape%2Done"`,
		},
		{
			name: "empty SVG href takes precedence over XLink",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			referenceAttrs: `href="" xlink:href="#shape"`,
			wantError: true,
		},
		{
			name: "missing local target",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			referenceAttrs: `href="#missing"`,
			wantError: true,
		},
		{
			name: "external document reference is unsupported",
			definitions: `<rect id="shape" width="8" height="8"/>`,
			referenceAttrs: `href="shapes.svg#shape"`,
			wantError: true,
		},
		{
			name: "foreign namespace target",
			definitions: `<foreign:rect xmlns:foreign="urn:foreign" id="shape" width="8" height="8"/>`,
			referenceAttrs: `href="#shape"`,
			wantError: true,
		},
		{
			name: "indirect group target",
			definitions: `<g id="shape"><rect width="8" height="8"/></g>`,
			referenceAttrs: `href="#shape"`,
			wantError: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				xmlns:xlink="http://www.w3.org/1999/xlink" width="16" height="12">
				<defs>` + tc.definitions + `
					<clipPath id="clip"><use ` + tc.referenceAttrs + `/></clipPath>
				</defs>
				<rect width="16" height="12" fill="green" clip-path="url(#clip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 12})
			if tc.wantError {
				if !errors.Is(err, ErrUnsupportedElement) {
					t.Fatalf("Render(invalid/unsupported ClipPath use reference) error = %v, want ErrUnsupportedElement", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Render(valid ClipPath use reference): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if inside.G < 180 || inside.A < 240 {
				t.Fatalf("inside ClipPath use pixel = %#v, want opaque green", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(12, 4)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("outside ClipPath use pixel = %#v, want transparent", outside)
			}
		})
	}
}


// L1285: SVG 1.1 §14.3.5 combines visible child silhouettes with logical OR;
// display:none and visibility:hidden children do not contribute.
func TestClipPathVisibleChildrenAreUnionedAndInvisibleChildrenSkipped(t *testing.T) {
	render := func(children string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
			<defs><clipPath id="clip">` + children + `</clipPath></defs>
			<rect width="20" height="10" fill="green" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 10})
		if err != nil {
			t.Fatalf("Render(ClipPath child union): %v", err)
		}
		return img
	}
	got := render(`
		<rect x="0" width="5" height="10"/>
		<rect x="5" width="5" height="10" display="none"/>
		<rect x="10" width="5" height="10" visibility="hidden"/>
		<rect x="15" width="5" height="10"/>
	`)
	for _, point := range [][2]int{{2, 5}, {17, 5}} {
		pixel := color.NRGBAModel.Convert(got.At(point[0], point[1])).(color.NRGBA)
		if pixel.G < 180 || pixel.A < 240 {
			t.Errorf("visible union pixel %v = %#v, want opaque green", point, pixel)
		}
	}
	for _, point := range [][2]int{{7, 5}, {12, 5}} {
		pixel := color.NRGBAModel.Convert(got.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("invisible child pixel %v = %#v, want transparent", point, pixel)
		}
	}
	visibleOnly := render(`<rect x="0" width="5" height="10"/><rect x="15" width="5" height="10"/>`)
	if !bytes.Equal(got.Pix, visibleOnly.Pix) {
		t.Fatal("display:none or visibility:hidden ClipPath children changed the union silhouette")
	}
}


// L1286: a clip-path on one ClipPath child intersects that child's
// silhouette before it is OR-combined with the remaining siblings.
func TestClipPathChildClipPathIntersectsBeforeSiblingUnion(t *testing.T) {
	render := func(definitions, clipID string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
			<defs>` + definitions + `</defs>
			<rect width="20" height="10" fill="green" clip-path="url(#` + clipID + `)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 10})
		if err != nil {
			t.Fatalf("Render(child clip-path intersection): %v", err)
		}
		return img
	}
	got := render(`
		<clipPath id="child-clip"><rect width="5" height="10"/></clipPath>
		<clipPath id="outer-clip">
			<rect width="10" height="10" clip-path="url(#child-clip)"/>
			<rect x="10" width="5" height="10"/>
		</clipPath>`, "outer-clip")
	want := render(`
		<clipPath id="expected">
			<rect width="5" height="10"/>
			<rect x="10" width="5" height="10"/>
		</clipPath>`, "expected")
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("child clip-path was not intersected before sibling silhouette union")
	}
}


// L1287: clip-path on the ClipPath resource intersects the aggregate child
// silhouette. Both user-space and object-bounding-box references are covered.
func TestClipPathResourceClipPathIntersectsAggregateSilhouette(t *testing.T) {
	tests := []struct {
		name, intersectionUnits, intersectionGeometry string
	}{
		{
			name: "userSpaceOnUse",
			intersectionUnits: "userSpaceOnUse",
			intersectionGeometry: `<rect width="5" height="10"/>`,
		},
		{
			name: "objectBoundingBox",
			intersectionUnits: "objectBoundingBox",
			intersectionGeometry: `<rect width=".5" height="1"/>`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			render := func(definitions, clipID string) *image.RGBA {
				t.Helper()
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
					<defs>` + definitions + `</defs>
					<rect width="20" height="10" fill="green" clip-path="url(#` + clipID + `)"/>
				</svg>`)
				img, err := Render(src, Options{Width: 20, Height: 10})
				if err != nil {
					t.Fatalf("Render(resource clip-path intersection): %v", err)
				}
				return img
			}
			got := render(`
				<clipPath id="intersection" clipPathUnits="`+tc.intersectionUnits+`">`+tc.intersectionGeometry+`</clipPath>
				<clipPath id="resource" clip-path="url(#intersection)">
					<rect width="10" height="10"/>
				</clipPath>`, "resource")
			want := render(`
				<clipPath id="expected"><rect width="5" height="10"/></clipPath>`, "expected")
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("resource-level clip-path did not intersect the aggregate ClipPath silhouette")
			}
		})
	}
}


// L1288: the resource-level clip applies after the OR of every child
// silhouette, and CSS style declarations are honored like presentation attrs.
func TestClipPathResourceClipPathIntersectsMultiChildUnion(t *testing.T) {
	render := func(definitions, clipID string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
			<defs>` + definitions + `</defs>
			<rect width="20" height="10" fill="green" clip-path="url(#` + clipID + `)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 10})
		if err != nil {
			t.Fatalf("Render(multi-child resource clip-path): %v", err)
		}
		return img
	}
	got := render(`
		<clipPath id="intersection"><rect width="12" height="10"/></clipPath>
		<clipPath id="resource" style="clip-path:url(#intersection)">
			<rect width="5" height="10"/>
			<rect x="10" width="5" height="10"/>
		</clipPath>`, "resource")
	want := render(`
		<clipPath id="expected">
			<rect width="5" height="10"/>
			<rect x="10" width="2" height="10"/>
		</clipPath>`, "expected")
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("resource-level clip-path did not intersect the OR-combined multi-child silhouette")
	}
}


// L1289: clipPath transform is applied to the resource coordinate system,
// including the resource-level clip-path intersection.
func TestClipPathResourceClipPathTransformOrdering(t *testing.T) {
	tests := []struct {
		name, transform string
		wantMinX, wantMaxX int
	}{
		{name: "translate", transform: "translate(2 0)", wantMinX: 2, wantMaxX: 7},
		{name: "non-uniform scale", transform: "scale(2 1)", wantMinX: 0, wantMaxX: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
				<defs>
					<clipPath id="intersection"><rect width="5" height="10"/></clipPath>
					<clipPath id="resource" transform="` + tc.transform + `" clip-path="url(#intersection)">
						<rect width="10" height="10"/>
					</clipPath>
				</defs>
				<rect width="20" height="10" fill="green" clip-path="url(#resource)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 10})
			if err != nil {
				t.Fatalf("Render(transformed resource clip-path): %v", err)
			}
			for x := 0; x < 20; x++ {
				pixel := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
				inside := x >= tc.wantMinX && x < tc.wantMaxX
				if inside && (pixel.G < 180 || pixel.A < 240) {
					t.Errorf("x=%d pixel=%#v, want opaque green inside transformed intersection", x, pixel)
				}
				if !inside && pixel.A != 0 {
					t.Errorf("x=%d pixel=%#v, want transparent outside transformed intersection", x, pixel)
				}
			}
		})
	}
}


// L1290: resource-level ClipPath cycles terminate without recursively
// allocating masks forever; cyclic references produce an empty silhouette.
func TestClipPathResourceClipPathCyclesTerminate(t *testing.T) {
	tests := []struct {
		name, definitions, target string
	}{
		{
			name: "self reference",
			definitions: `<clipPath id="a" clip-path="url(#a)"><rect width="10" height="10"/></clipPath>`,
			target: "a",
		},
		{
			name: "mutual reference",
			definitions: `
				<clipPath id="a" clip-path="url(#b)"><rect width="10" height="10"/></clipPath>
				<clipPath id="b" clip-path="url(#a)"><rect width="10" height="10"/></clipPath>`,
			target: "a",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<defs>` + tc.definitions + `</defs>
				<rect width="12" height="12" fill="green" clip-path="url(#` + tc.target + `)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(cyclic resource clip-path): %v", err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					pixel := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if pixel.A != 0 {
						t.Fatalf("cyclic ClipPath pixel (%d,%d) = %#v, want transparent", x, y, pixel)
					}
				}
			}
		})
	}
}


// L1291: clipPathUnits defaults to userSpaceOnUse; unknown values are not
// silently reinterpreted as either coordinate system by this renderer.
func TestClipPathUnitsDefaultAndInvalidValue(t *testing.T) {
	render := func(units string, includeUnits bool) *image.RGBA {
		t.Helper()
		attribute := ""
		if includeUnits {
			attribute = ` clipPathUnits="` + units + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
			<defs><clipPath id="clip"` + attribute + `><rect x="2" width="5" height="10"/></clipPath></defs>
			<rect width="20" height="10" fill="green" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 10})
		if err != nil {
			t.Fatalf("Render(clipPathUnits=%q, present=%v): %v", units, includeUnits, err)
		}
		return img
	}
	defaultUnits := render("", false)
	explicitUserSpace := render("userSpaceOnUse", true)
	if !bytes.Equal(defaultUnits.Pix, explicitUserSpace.Pix) {
		t.Fatal("omitted clipPathUnits must behave exactly as userSpaceOnUse")
	}

	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<defs><clipPath id="clip" clipPathUnits="invalid"><rect width="10" height="10"/></clipPath></defs>
		<rect width="20" height="10" fill="green" clip-path="url(#clip)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 20, Height: 10}); err == nil {
		t.Fatal("invalid clipPathUnits must not be silently accepted")
	}
}


// L1292: resource-level objectBoundingBox clipping is evaluated in the
// ClipPath's local geometry space, then follows the ClipPath and target
// transforms as one composed coordinate system.
func TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew(t *testing.T) {
	tests := []struct {
		name, resourceTransform string
		inside, outside [2]int
	}{
		{
			name: "rotated resource",
			resourceTransform: "rotate(90 10 5)",
			inside: [2]int{13, 2},
			outside: [2]int{13, 10},
		},
		{
			name: "skewed resource",
			resourceTransform: "skewX(45)",
			inside: [2]int{10, 7},
			outside: [2]int{20, 7},
		},
		{
			name: "skewY resource",
			resourceTransform: "skewY(45)",
			inside: [2]int{5, 10},
			outside: [2]int{5, 18},
		},
		{
			name: "translated skewY resource",
			resourceTransform: "translate(2 1) skewY(45)",
			inside: [2]int{8, 10},
			outside: [2]int{8, 18},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
				<defs>
					<clipPath id="half" clipPathUnits="objectBoundingBox">
						<rect width="0.5" height="1"/>
					</clipPath>
					<clipPath id="resource" transform="` + tc.resourceTransform + `" clip-path="url(#half)">
						<rect width="20" height="10"/>
					</clipPath>
				</defs>
				<rect width="20" height="10" transform="translate(3 2)"
					fill="green" clip-path="url(#resource)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render(transformed resource objectBoundingBox intersection): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(tc.inside[0], tc.inside[1])).(color.NRGBA)
			if inside.G < 180 || inside.A < 240 {
				t.Errorf("inside probe %v = %#v, want opaque green", tc.inside, inside)
			}
			outside := color.NRGBAModel.Convert(img.At(tc.outside[0], tc.outside[1])).(color.NRGBA)
			if outside.A != 0 {
				t.Errorf("outside probe %v = %#v, want transparent", tc.outside, outside)
			}
		})
	}
}


// L1293: mixed child-level and resource-level references participate in the
// same cycle guard; a cycle must not leak the unclipped child silhouette.
func TestClipPathMixedChildAndResourceCyclesTerminate(t *testing.T) {
	tests := []struct {
		name, definitions string
	}{
		{
			name: "child references containing resource",
			definitions: `<clipPath id="a"><rect width="10" height="10" clip-path="url(#a)"/></clipPath>`,
		},
		{
			name: "child clip reaches resource cycle",
			definitions: `
				<clipPath id="a">
					<rect width="10" height="10" clip-path="url(#b)"/>
				</clipPath>
				<clipPath id="b" clip-path="url(#a)">
					<rect width="10" height="10"/>
				</clipPath>`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<defs>` + tc.definitions + `</defs>
				<rect width="12" height="12" fill="green" clip-path="url(#a)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(mixed ClipPath cycle): %v", err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					pixel := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if pixel.A != 0 {
						t.Fatalf("mixed cycle painted pixel (%d,%d) = %#v, want transparent", x, y, pixel)
					}
				}
			}
		})
	}
}


// L1294: the combined SVG reference-depth limit is enforced at the exact
// ClipPath boundary, including resource-level nested references.
func TestClipPathResourceReferenceDepthBoundary(t *testing.T) {
	buildDocument := func(resourceCount int) []byte {
		var src strings.Builder
		src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>`)
		for i := 0; i < resourceCount; i++ {
			src.WriteString(`<clipPath id="c`)
			src.WriteString(strconv.Itoa(i))
			src.WriteString(`"`)
			if i+1 < resourceCount {
				src.WriteString(` clip-path="url(#c`)
				src.WriteString(strconv.Itoa(i + 1))
				src.WriteString(`)">`)
			} else {
				src.WriteString(`>`)
			}
			src.WriteString(`<rect width="8" height="8"/></clipPath>`)
		}
		src.WriteString(`</defs><rect width="8" height="8" fill="green" clip-path="url(#c0)"/></svg>`)
		return []byte(src.String())
	}

	t.Run("exact limit accepted", func(t *testing.T) {
		_, err := Render(buildDocument(maxSVGReferenceDepth), Options{Width: 8, Height: 8})
		if err != nil {
			t.Fatalf("Render(%d nested ClipPaths): unexpected error at exact depth limit: %v", maxSVGReferenceDepth, err)
		}
	})
	t.Run("one beyond limit rejected", func(t *testing.T) {
		_, err := Render(buildDocument(maxSVGReferenceDepth+1), Options{Width: 8, Height: 8})
		if !errors.Is(err, ErrDocumentTooComplex) {
			t.Fatalf("Render(%d nested ClipPaths) error = %v, want ErrDocumentTooComplex", maxSVGReferenceDepth+1, err)
		}
	})
}


// L1295: use and ClipPath references share the combined structural depth
// budget; alternating reference kinds cannot evade the global limit.
func TestClipPathMixedUseReferenceDepthBoundary(t *testing.T) {
	buildDocument := func(levels int) []byte {
		var src strings.Builder
		src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>`)
		for i := 0; i < levels; i++ {
			src.WriteString(`<rect id="s`)
			src.WriteString(strconv.Itoa(i))
			src.WriteString(`" width="8" height="8"`)
			if i+1 < levels {
				src.WriteString(` clip-path="url(#c`)
				src.WriteString(strconv.Itoa(i + 1))
				src.WriteString(`)"`)
			}
			src.WriteString(`/>`)
		}
		for i := 0; i < levels; i++ {
			src.WriteString(`<clipPath id="c`)
			src.WriteString(strconv.Itoa(i))
			src.WriteString(`)><use href="#s`)
			src.WriteString(strconv.Itoa(i))
			src.WriteString(`"/></clipPath>`)
		}
		src.WriteString(`</defs><rect width="8" height="8" fill="green" clip-path="url(#c0)"/></svg>`)
		return []byte(src.String())
	}

	// Each level keeps one ClipPath and one use instance active. Half the
	// combined limit therefore permits exactly this many alternating pairs.
	levelsAtLimit := maxSVGReferenceDepth / 2
	t.Run("exact combined limit accepted", func(t *testing.T) {
		_, err := Render(buildDocument(levelsAtLimit), Options{Width: 8, Height: 8})
		if err != nil {
			t.Fatalf("Render(%d alternating levels): unexpected error at combined limit: %v", levelsAtLimit, err)
		}
	})
	t.Run("one pair beyond combined limit rejected", func(t *testing.T) {
		_, err := Render(buildDocument(levelsAtLimit+1), Options{Width: 8, Height: 8})
		if !errors.Is(err, ErrDocumentTooComplex) {
			t.Fatalf("Render(%d alternating levels) error = %v, want ErrDocumentTooComplex", levelsAtLimit+1, err)
		}
	})
}


// L1296: a failure while allocating the resource-level intersection mask
// must unwind every nested surface and ClipPath stack before a retry.
func TestClipPathResourceIntersectionBudgetFailureRestoresState(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1", "fill": "red", "clip-path": "url(#outer)"},
	}
	outer := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clip-path": "url(#inner)"},
		children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}},
	}
	inner := &svgNode{
		name: "clipPath",
		children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	// Target layer, outer mask, resource intersection surface, nested target
	// layer, and nested mask each need one pixel. Reserve all but four slots
	// so the nested mask allocation fails after the intersection is active.
	releaseReservation, err := budget.reservePixels(maxTemporarySurfacePixels - 4)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("renderNode() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if len(clipStack) != 0 {
		t.Fatalf("ClipPath stack leaked after resource intersection allocation failure: %#v", clipStack)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-4 {
		t.Fatalf("usedPixels after failed nested intersection = %d, want reservation %d",
			budget.usedPixels, maxTemporarySurfacePixels-4)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("reservation release left %d temporary pixels", budget.usedPixels)
	}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("resource-level intersection retry after budget restoration failed: %v", err)
	}
	if len(clipStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("successful retry leaked state: clip=%#v pixels=%d", clipStack, budget.usedPixels)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 || got.R < 200 {
		t.Fatalf("successful resource intersection retry did not paint target: %#v", got)
	}
}


// L1297: malformed and unresolved resource-level clip-path IRIs are ignored
// as invalid property values; they must not manufacture an empty mask or
// accidentally erase the ClipPath's own geometry.
func TestClipPathResourceInvalidIRILeavesResourceGeometryUnclipped(t *testing.T) {
	tests := []struct {
		name, clipValue string
	}{
		{name: "malformed URL", clipValue: "url(#broken"},
		{name: "missing local target", clipValue: "url(#does-not-exist)"},
		{name: "external IRI", clipValue: "url(other.svg#clip)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					<clipPath id="resource" clip-path="` + tc.clipValue + `">
						<rect width="8" height="8"/>
					</clipPath>
				</defs>
				<rect width="8" height="8" fill="red" clip-path="url(#resource)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(invalid resource clip-path %q): %v", tc.clipValue, err)
			}
			got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if got.A < 240 || got.R < 200 {
				t.Fatalf("resource geometry pixel = %#v, want painted red geometry", got)
			}
		})
	}
}

// L1297: invalid clipPathUnits in a nested resource intersection must return
// the renderer's explicit unsupported-value error and unwind all temporary
// surfaces and ClipPath recursion state.
func TestClipPathNestedInvalidUnitsRestoresBudgetAndStack(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1", "fill": "red", "clip-path": "url(#outer)"},
	}
	outer := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clip-path": "url(#inner)"},
		children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}},
	}
	inner := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clipPathUnits": "invalid"},
		children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if err == nil || !strings.Contains(err.Error(), "unsupported clipPathUnits") {
		t.Fatalf("nested invalid clipPathUnits error = %v, want explicit unsupported-value error", err)
	}
	if len(clipStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("nested invalid units leaked state: clip=%#v pixels=%d", clipStack, budget.usedPixels)
	}

	inner.attrs["clipPathUnits"] = "userSpaceOnUse"
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("retry after correcting nested clipPathUnits failed: %v", err)
	}
	if len(clipStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("successful retry leaked state: clip=%#v pixels=%d", clipStack, budget.usedPixels)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 || got.R < 200 {
		t.Fatalf("successful retry did not paint target: %#v", got)
	}
}


// L2152: a later non-clipPath node owns a duplicate ID; the earlier clipPath
// must not remain reachable through clip-path url().
func TestDuplicateIDWonByNonClipPathDisablesEarlierClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><clipPath id="shared"><rect width="2" height="4"/></clipPath></defs>
		<rect id="shared" width="1" height="1"/>
		<rect width="8" height="4" fill="lime" clip-path="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render duplicate ID shadowing clipPath: %v", err) }
	got := img.RGBAAt(6, 2)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("shadowed clipPath remained active: pixel = %#v, want opaque lime outside earlier clip geometry", got)
	}
}


// L2153: when multiple clipPaths share an ID, the final document target
// supplies the clipping geometry.
func TestDuplicateClipPathIDUsesFinalResource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<clipPath id="shared"><rect width="2" height="4"/></clipPath>
			<clipPath id="shared"><rect width="6" height="4"/></clipPath>
		</defs>
		<rect width="8" height="4" fill="lime" clip-path="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render duplicate clipPath resources: %v", err) }
	if got := img.RGBAAt(4, 2); got.G < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("final clipPath geometry missing at x=4: %#v, want opaque lime", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("earlier/wrong clipPath geometry used beyond final clip: %#v, want transparent", got)
	}
}

func TestClipPathReferenceUsesEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, xmlBase string
		wantClip bool
	}{
		{name: "relative base remains current document", xmlBase: "drawing.svg", wantClip: true},
		{name: "relative base points to another resource", xmlBase: "assets/", wantClip: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"8\" height=\"4\" xml:base=\"" + tc.xmlBase + "\">" +
				"<defs><clipPath id=\"half\"><rect width=\"4\" height=\"4\"/></clipPath></defs>" +
				"<rect width=\"8\" height=\"4\" fill=\"lime\" clip-path=\"url(#half)\"/></svg>")
			img, err := Render(source, Options{Width: 8, Height: 4, BaseURI: "https://example.test/drawing.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			left, right := img.RGBAAt(1, 2), img.RGBAAt(6, 2)
			if left.G < 240 || left.R > 15 || left.A < 240 { t.Fatalf("ClipPath interior = %#v, want opaque lime", left) }
			if tc.wantClip {
				if right.A != 0 { t.Fatalf("same-document ClipPath outside pixel = %#v, want transparent", right) }
			} else if right.G < 240 || right.R > 15 || right.A < 240 {
				t.Fatalf("external-resource ClipPath incorrectly selected local geometry: %#v, want opaque lime", right)
			}
		})
	}
}
