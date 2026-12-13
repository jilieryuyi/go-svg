package svg2image

import (
	"image/color"
	"testing"
)

func TestMaskReferenceRenders(t *testing.T) {
	cases := []struct {
		name      string
		attribute string
	}{
		{"presentation attribute", `mask="url(#m)"`},
		{"inline style", `style="mask: url(#m)"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" ` + tc.attribute + `/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			_, err := Render(src, opts)
			if err != nil { t.Fatalf("Render returned unexpected mask error: %v", err) }
		})
	}
}

func TestMaskNoneAndInitialValuesPreservePainting(t *testing.T) {
	values := []string{"none", "initial", "unset"}
	for _, value := range values {
		for _, syntax := range []string{"attribute", "style"} {
			t.Run(syntax+"/"+value, func(t *testing.T) {
				mask := `mask="` + value + `"`
				if syntax == "style" {
					mask = `style="mask: ` + value + `"`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red" ` + mask + `/></svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 8, 8
				img, err := Render(src, opts)
				if err != nil {
					t.Fatalf("Render returned error for mask=%s (%s): %v", value, syntax, err)
				}
				r, g, b, a := img.At(4, 4).RGBA()
				if r == 0 || g != 0 || b != 0 || a == 0 {
					t.Fatalf("center pixel = (%d, %d, %d, %d), want opaque red", r, g, b, a)
				}
			})
		}
	}
}

func TestMaskImportantDeclarationUsesCSSPriority(t *testing.T) {
	cases := []struct {
		name        string
		style       string
		wantVisible bool
	}{
		{"important URL", "mask: url(#m) !important", false},
		{"important none overrides URL", "mask: none !important; mask: url(#m)", true},
		{"important URL overrides none", "mask: none; mask: url(#m) !important", false},
		{"later important none wins", "mask: url(#m) !important; mask: none !important", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" style="` + tc.style + `"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render returned unexpected error: %v", err) }
			got := img.RGBAAt(4, 4)
			if visible := got.A > 0; visible != tc.wantVisible {
				t.Fatalf("center alpha = %d, visible=%v; want visible=%v", got.A, visible, tc.wantVisible)
			}
		})
	}
}

func TestCSSImportantPriorityIsSharedAcrossProperties(t *testing.T) {
	cases := []struct {
		name  string
		style string
		want  string
	}{
		{"mask important none", "mask: none !important; mask: url(#m)", ""},
		{"mask important URL", "mask: none; mask: url(#m) !important", "mask"},
		{"visibility important hidden", "visibility: hidden !important; visibility: visible", "hidden"},
		{"clip path important none", "clip-path: none !important; clip-path: url(#missing)", ""},
		{"spaced important", "mask: none ! important; mask: url(#m)", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{attrs: map[string]string{"mask": "none", "style": tc.style}}
			if tc.want == "mask" {
				n.attrs["mask"] = "none"
				if got := nodeProperty(n, "mask"); got != "url(#m)" {
					t.Fatalf("nodeProperty(mask) = %q, want url(#m)", got)
				}
				return
			}
			if tc.name == "visibility important hidden" {
				got := styleFor(n, svgStyle{visibility: "visible"}).visibility
				if got != tc.want { t.Fatalf("visibility = %q, want %q", got, tc.want) }
				return
			}
			if tc.name == "clip path important none" {
				got, ok := styleProperty(n, "clip-path")
				if !ok || got != "none" { t.Fatalf("clip-path = %q, %v; want none, true", got, ok) }
				return
			}
			if got := nodeProperty(n, "mask"); got != tc.want {
				t.Fatalf("nodeProperty(mask) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCSSImportantBeatsLaterNormalDeclaration(t *testing.T) {
	decls := cssDeclarations("FiLl: red !important; fill: blue; fill: green !important")
	if got := decls["fill"]; got != "green" {
		t.Fatalf("resolved fill = %q, want green", got)
	}
	decls = cssDeclarations("mask: none ! important; mask: url(#m)")
	if got := decls["mask"]; got != "none" {
		t.Fatalf("resolved mask = %q, want none", got)
	}
}

func TestCSSImportantPreservesPaintInheritanceKeywords(t *testing.T) {
	parent := svgStyle{fill: color.RGBA{R: 255, A: 255}, stroke: color.RGBA{B: 255, A: 255}}
	n := &svgNode{attrs: map[string]string{"style": "fill: inherit !important; fill: blue; stroke: initial !important; stroke: red"}}
	got := styleFor(n, parent)
	if got.fill != parent.fill {
		t.Fatalf("fill = %#v, want inherited parent fill %#v", got.fill, parent.fill)
	}
	if got.stroke != nil {
		t.Fatalf("stroke = %#v, want nil for initial", got.stroke)
	}
}

func TestCSSOpacityInitialAndInheritanceSemantics(t *testing.T) {
	parent := svgStyle{opacity: 0.4, fillOpacity: 0.3, strokeOpacity: 0.6, strokeWidth: 5}
	t.Run("unset opacity resets non-inherited property", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "opacity: unset"}}
		got := styleFor(n, parent)
		if got.opacity != 1 {
			t.Fatalf("opacity = %v, want 1 for unset", got.opacity)
		}
	})
	t.Run("inherit opacity uses parent value", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "opacity: inherit"}}
		got := styleFor(n, parent)
		if got.opacity != parent.opacity {
			t.Fatalf("opacity = %v, want inherited value %v", got.opacity, parent.opacity)
		}
	})
	t.Run("initial resets inherited paint properties", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "fill-opacity: initial; stroke-opacity: initial; stroke-width: initial"}}
		got := styleFor(n, parent)
		if got.fillOpacity != 1 || got.strokeOpacity != 1 || got.strokeWidth != 1 {
			t.Fatalf("initial values = fill-opacity %v, stroke-opacity %v, stroke-width %v; want all 1", got.fillOpacity, got.strokeOpacity, got.strokeWidth)
		}
	})
}

func TestClipGeometryRemovesStrokeRegardlessOfCSSPropertyCase(t *testing.T) {
	n := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"stroke": "red",
			"style": "FiLl: blue; STROKE: red !important; opacity: 0.5",
		},
	}
	got := clipGeometryNode(n)
	if _, ok := got.attrs["stroke"]; ok {
		t.Fatal("clip geometry retained presentation stroke attribute")
	}
	decls := cssDeclarations(got.attrs["style"])
	if _, ok := decls["stroke"]; ok {
		t.Fatalf("clip geometry retained CSS stroke declaration: %q", got.attrs["style"])
	}
	if decls["fill"] != "blue" || decls["opacity"] != "0.5" {
		t.Fatalf("clip geometry lost unrelated declarations: %#v", decls)
	}
}

func TestClipPathClipRuleInheritsIntoGeometry(t *testing.T) {
	clip := &svgNode{attrs: map[string]string{"clip-rule": "evenodd"}}
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	clipStyle := styleFor(clip, base)
	child := &svgNode{attrs: map[string]string{}}
	childStyle := styleFor(child, clipStyle)
	if childStyle.clipRule != "evenodd" {
		t.Fatalf("clip geometry clip-rule = %q, want inherited evenodd", childStyle.clipRule)
	}
}

func TestClipRuleDoesNotOverrideOrdinaryFillRule(t *testing.T) {
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
		fillRule: "nonzero",
	}
	n := &svgNode{attrs: map[string]string{"clip-rule": "evenodd"}}
	got := styleFor(n, base)
	if got.fillRule != "nonzero" {
		t.Fatalf("clip-rule changed ordinary fill-rule to %q", got.fillRule)
	}
	if got.clipRule != "evenodd" {
		t.Fatalf("clip-rule = %q, want evenodd", got.clipRule)
	}
}

func TestClipRuleOverridesAtNestedGeometryNodes(t *testing.T) {
	base := svgStyle{
		fill: color.White, visibility: "visible", strokeWidth: 1,
		opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
		fillRule: "nonzero", clipGeometry: true,
	}
	clip := &svgNode{attrs: map[string]string{"clip-rule": "evenodd"}}
	clipStyle := styleFor(clip, base)
	group := &svgNode{attrs: map[string]string{}}
	groupStyle := styleFor(group, clipStyle)
	child := &svgNode{attrs: map[string]string{"style": "clip-rule: nonzero"}}
	childStyle := styleFor(child, groupStyle)
	if childStyle.fillRule != "nonzero" {
		t.Fatalf("nested geometry fill-rule = %q, want child clip-rule nonzero", childStyle.fillRule)
	}
	if childStyle.clipRule != "nonzero" {
		t.Fatalf("nested geometry clip-rule = %q, want nonzero", childStyle.clipRule)
	}
}

func TestNodeGeometryBoundsUseTransformOrder(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "1", "y": "2", "width": "2", "height": "3",
			"transform": "scale(2)",
		},
	}
	use := &svgNode{
		name: "use",
		attrs: map[string]string{"href": "#target", "x": "5", "y": "7"},
	}
	bounds, err := nodeGeometryBounds(use, map[string]*svgNode{"target": target}, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if !bounds.valid || bounds.minX != 7 || bounds.maxX != 11 || bounds.minY != 11 || bounds.maxY != 17 {
		t.Fatalf("use bounds = %+v, want x=[7,11] y=[11,17]", bounds)
	}
}

func TestNodeGeometryBoundsIgnoresDisplayNoneDescendants(t *testing.T) {
	group := &svgNode{
		name: "g",
		children: []*svgNode{
			{
				name: "rect",
				attrs: map[string]string{
					"x": "100", "y": "100", "width": "500", "height": "500",
					"style": "display: none",
				},
			},
			{
				name: "rect",
				attrs: map[string]string{
					"x": "2", "y": "3", "width": "4", "height": "5",
				},
			},
		},
	}
	bounds, err := nodeGeometryBounds(group, nil, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if !bounds.valid || bounds.minX != 2 || bounds.maxX != 6 || bounds.minY != 3 || bounds.maxY != 8 {
		t.Fatalf("group bounds = %+v, want x=[2,6] y=[3,8]", bounds)
	}
}

func TestNodeGeometryBoundsDisplayNoneGroupIsEmpty(t *testing.T) {
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"display": "none"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "20", "height": "30"},
		}},
	}
	bounds, err := nodeGeometryBounds(group, nil, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds returned error: %v", err)
	}
	if bounds.valid {
		t.Fatalf("display:none group contributed geometry bounds: %+v", bounds)
	}
}

func TestAlphaMaskAppliesSourceAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.R < 240 || got.A < 120 || got.A > 136 {
		t.Fatalf("alpha mask pixel = %#v, want red with about 50%% alpha", got)
	}
}

func TestLuminanceMaskUsesMaskColorBrightness(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m">
			<rect width="4" height="8" fill="white"/>
			<rect x="4" width="4" height="8" fill="black"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("white luminance mask should reveal source: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("black luminance mask should hide source: %#v", got)
	}
}

func TestObjectBoundingBoxMaskContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskContentUnits="objectBoundingBox" mask-type="alpha">
			<rect width="0.5" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="blue" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("objectBoundingBox mask should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("objectBoundingBox mask should hide second half: %#v", got)
	}
}

func TestMaskCombinesWithClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white"/></mask>
			<clipPath id="c"><rect width="4" height="8"/></clipPath>
		</defs>
		<rect width="8" height="8" fill="red" mask="url(#m)" clip-path="url(#c)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("combined mask and clip should reveal clipped source: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("clip path should still hide second half: %#v", got)
	}
}

func TestMaskReferenceCycleTerminates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m"><rect width="8" height="8" fill="white" mask="url(#m)"/></mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("cyclic mask reference should terminate safely: %v", err) }
	if got := img.RGBAAt(4, 4); got.A != 0 {
		t.Fatalf("cyclic mask content should be transparent: %#v", got)
	}
}

func TestUserSpaceMaskRegionClipsRenderedMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="4" height="8" mask-type="alpha">
			<rect width="8" height="8" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="green" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.G < 100 || got.A < 240 {
		t.Fatalf("user-space mask region should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("user-space mask region should clip second half: %#v", got)
	}
}

func TestObjectBoundingBoxMaskRegionClipsRenderedMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="objectBoundingBox" x="0" y="0" width="0.5" height="1" mask-type="alpha">
			<rect width="1" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("objectBoundingBox mask region should reveal first half: %#v", got)
	}
	if got := img.RGBAAt(6, 4); got.A != 0 {
		t.Fatalf("objectBoundingBox mask region should clip second half: %#v", got)
	}
}

func TestLuminanceMaskUsesLinearRGB(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m"><rect width="8" height="8" fill="#808080"/></mask></defs>
		<rect width="8" height="8" fill="blue" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.A < 50 || got.A > 60 {
		t.Fatalf("50%% gray linear luminance alpha = %d, want approximately 55", got.A)
	}
}

func TestMaskComposesWithGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask></defs>
		<g opacity="0.5" mask="url(#m)"><rect width="8" height="8" fill="red"/></g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.R < 240 || got.A < 55 || got.A > 72 {
		t.Fatalf("mask and group opacity pixel = %#v, want red with about 25%% alpha", got)
	}
}

func TestNestedMasksComposeWithoutRecursion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="inner" mask-type="alpha"><rect width="8" height="8" fill="white" opacity="0.5"/></mask>
			<mask id="outer" mask-type="alpha"><rect width="8" height="8" fill="white" mask="url(#inner)"/></mask>
		</defs>
		<rect width="8" height="8" fill="blue" mask="url(#outer)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.B < 240 || got.A < 120 || got.A > 136 {
		t.Fatalf("nested mask pixel = %#v, want approximately 50%% alpha", got)
	}
}

func TestMaskRegionClampsExtremeCoordinatesBeforeRasterBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><mask id="m" maskUnits="objectBoundingBox" x="-1e300" y="-1e300" width="2e300" height="2e300" mask-type="alpha">
			<rect width="1" height="1" fill="white"/>
		</mask></defs>
		<rect width="8" height="8" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("extreme but intersecting mask region should remain bounded and visible: %#v", got)
	}
}
