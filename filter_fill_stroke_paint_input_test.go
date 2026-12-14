package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestSVGFilterFillPaintInputRendersOnlyTargetFill(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<rect x="1" y="3" width="4" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("FillPaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(4, 2); got.A != 0 {
		t.Fatalf("FillPaint must not include target stroke, got %#v", got)
	}
	if got := img.RGBAAt(1, 4); got.A != 0 {
		t.Fatalf("unfiltered source position should remain transparent, got %#v", got)
	}
}

func TestSVGFilterStrokePaintInputRendersOnlyTargetStroke(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter></defs>
		<rect x="3" y="3" width="4" height="4" fill="blue" stroke="red" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(6, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("StrokePaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(7, 5); got.A != 0 {
		t.Fatalf("StrokePaint must not include target fill, got %#v", got)
	}
}

func TestSVGFilterPaintOnlyInputsAvoidSourceGraphicAllocation(t *testing.T) {
	cases := []struct {
		name string
		filter *svgNode
		want bool
	}{
		{name: "FillPaint", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}}}, want: false},
		{name: "StrokePaint", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "StrokePaint"}}}}, want: false},
		{name: "later SourceGraphic", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}, {name: "feOffset", attrs: map[string]string{"in": "SourceGraphic"}}}}, want: true},
		{name: "default first input", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{}}}}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tc.filter); got != tc.want {
				t.Fatalf("filterNeedsSourceGraphic() = %v, want %v", got, tc.want)
			}
		})
	}
}


func TestSVGFilterFillPaintResolvesInheritedCurrentColor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<g color="#8040c0"><rect x="1" y="3" width="4" height="4" fill="currentColor" filter="url(#paint)"/></g>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.R < 110 || got.R > 150 || got.G < 45 || got.G > 75 || got.B < 175 || got.B > 205 || got.A < 240 {
		t.Fatalf("inherited currentColor FillPaint pixel = %#v, want opaque #8040c0", got)
	}
}

func TestSVGFilterFillPaintSamplesGradientPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<linearGradient id="paintGradient"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
			<filter id="paint"><feOffset in="FillPaint" dx="2"/></filter>
		</defs>
		<rect x="1" y="3" width="8" height="4" fill="url(#paintGradient)" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	left, right := img.RGBAAt(3, 4), img.RGBAAt(10, 4)
	if left.A < 240 || right.A < 240 {
		t.Fatalf("gradient FillPaint alpha = (%d, %d), want opaque samples", left.A, right.A)
	}
	if left.R <= left.B || right.B <= right.R {
		t.Fatalf("gradient FillPaint samples = (%#v, %#v), want red-to-blue progression", left, right)
	}
}

func TestSVGFilterStrokePaintResolvesInheritedCurrentColor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter></defs>
		<g color="#20a060" fill="none" stroke="currentColor" stroke-width="2">
			<rect x="2" y="3" width="4" height="4" filter="url(#paint)"/>
		</g>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(5, 2)
	if got.G < 140 || got.G > 180 || got.R > 50 || got.B < 70 || got.B > 110 || got.A < 240 {
		t.Fatalf("inherited currentColor StrokePaint pixel = %#v, want opaque #20a060", got)
	}
}


func TestSVGFilterFillPaintSamplesPatternPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<pattern id="paintPattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<filter id="paint"><feOffset in="FillPaint" dx="2"/></filter>
		</defs>
		<rect x="1" y="3" width="8" height="4" fill="url(#paintPattern)" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	red := img.RGBAAt(3, 4)
	gap := img.RGBAAt(5, 4)
	next := img.RGBAAt(7, 4)
	if red.R < 240 || red.A < 240 { t.Fatalf("pattern FillPaint first tile sample = %#v, want opaque red", red) }
	if gap.A != 0 { t.Fatalf("pattern FillPaint transparent tile sample = %#v, want transparent", gap) }
	if next.R < 240 || next.A < 240 { t.Fatalf("pattern FillPaint repeated tile sample = %#v, want opaque red", next) }
}


func TestSVGFilterFillPaintPreservesTargetTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<rect x="1" y="3" width="4" height="4" transform="translate(2 1)" fill="green" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 16
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 5); got.G < 100 || got.A < 240 {
		t.Fatalf("transformed FillPaint output pixel = %#v, want opaque green", got)
	}
	if got := img.RGBAAt(3, 4); got.A != 0 {
		t.Fatalf("transformed FillPaint appeared at unfiltered source position: %#v", got)
	}
}

func TestSVGFilterBlendCanConsumeFillPaintAsSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feBlend in="SourceGraphic" in2="FillPaint" mode="normal"/></filter></defs>
		<rect x="3" y="3" width="5" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	fill := img.RGBAAt(5, 5)
	stroke := img.RGBAAt(5, 2)
	if fill.R < 240 || fill.A < 240 { t.Fatalf("feBlend FillPaint fill sample = %#v, want opaque red", fill) }
	if stroke.B < 180 || stroke.A < 240 { t.Fatalf("feBlend SourceGraphic stroke sample = %#v, want opaque blue", stroke) }
}


func TestSVGFilterPaintInputAllocationFailureReleasesSurfaceForRetry(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"}}
	ids := map[string]*svgNode{"paint": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	baseline := maxTemporarySurfacePixels - 4
	budget := &temporarySurfaceBudget{usedPixels: baseline, filterStack: make(map[string]bool)}
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, make(map[string]bool), make(map[string]bool), budget, "paint")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed paint-input allocation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.filterStack["paint"] {
		t.Fatal("filter reference remained on recursion stack after failed paint-input allocation")
	}

	budget.usedPixels = maxTemporarySurfacePixels - 8
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, make(map[string]bool), make(map[string]bool), budget, "paint"); err != nil {
		t.Fatalf("retry after paint-input allocation failure = %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("temporary pixels after successful retry = %d, want restored baseline %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if budget.filterStack["paint"] {
		t.Fatal("filter reference remained on recursion stack after successful paint-input retry")
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("retry output pixel = %#v, want opaque red", got)
	}
}
