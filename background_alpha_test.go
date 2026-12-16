package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop},
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"f": filter}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit from the later primitive", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after BackgroundAlpha cache cleanup = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after successful retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 120 {
		t.Fatalf("retry output pixel = %#v, want red masked by half-alpha backdrop", got)
	}
}

func TestFilterBackgroundAlphaAllocationFailureReleasesSourceForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 120, B: 160, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 40, G: 90, B: 130, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 60, B: 100, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 10, G: 30, B: 50, A: 192})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - int64(bounds.Dx()*bounds.Dy()),
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha materialization error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("budget after BackgroundAlpha allocation failure = %d, want original baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()))
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("BackgroundAlpha allocation failure mutated immutable backdrop")
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("BackgroundAlpha allocation failure leaked Filter/background state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}

	// Restore capacity and retry the same Filter against the same backdrop.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("BackgroundAlpha Filter retry after budget recovery: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful BackgroundAlpha retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful BackgroundAlpha retry changed caller backdrop context or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful BackgroundAlpha retry did not publish Filter output")
	}
}

func TestFilterGraphReusesBackgroundAlphaWithinTemporaryPixelBudget(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "masked",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "masked", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter graph should fit with one shared BackgroundAlpha allocation: %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d", got, want)
	}
	if got := dst.RGBAAt(0, 0).A; got != 64 {
		t.Fatalf("twice-masked output alpha = %d, want 64", got)
	}
}

func TestBackgroundAlphaFilterRegionAndPostFilterClipComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<clipPath id="left-half">
			<rect x="2" y="2" width="2" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-alpha)" clip-path="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with post-filter clip: %v", err)
	}

	// The explicit background region and the final clip are independent:
	// only their intersection receives the filtered blue contribution.
	// Everywhere else, the already-painted half-alpha red sibling remains.
	for _, point := range [][2]int{{2, 2}, {3, 4}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 85, B: 170, A: 192}); got != want {
			t.Errorf("pixel inside background region and clip (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{5, 3}, {3, 6}, {1, 3}, {6, 6}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside background-region/clip intersection (%d,%d) = %#v, want prior backdrop %#v", point[0], point[1], got, want)
		}
	}
}

func TestFilterBackgroundAlphaSnapshotReleasedAfterLaterPrimitiveFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 64})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 30, G: 80, B: 10, A: 128})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 30, B: 90, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "MissingBackdropResult", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: frame,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil {
		t.Fatal("Filter with unresolved later primitive input unexpectedly succeeded")
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late Filter failure partially changed destination")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after late Filter failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("late Filter failure leaked caller state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late Filter failure mutated pinned backdrop")
	}

	// Repair only the invalid second input and retry with the same budget and
	// backdrop. This proves the failed invocation released its alpha snapshot.
	filter.children[1].attrs["in2"] = "BackgroundAlpha"
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("Filter retry after late primitive failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish Filter output")
	}
}

func TestBackgroundAlphaFilterRegionAndPostFilterMaskComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-alpha)" mask="url(#left-half)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with post-filter alpha mask: %v", err)
	}

	// The explicit background region is x=[2,6), y=[2,6), while the
	// independent user-space mask is x=[2,4), y=[2,6). Only their
	// intersection admits the filtered blue contribution. The other
	// three sample classes must preserve the prior half-alpha red sibling.
	if got := dst.RGBAAt(3, 3).A; got != 192 {
		t.Fatalf("alpha inside background region and mask = %d, want 192", got)
	}
	for _, point := range [][2]int{{5, 3}, {1, 3}, {7, 7}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 128 {
			t.Errorf("alpha outside background-region/mask intersection (%d,%d) = %d, want prior backdrop alpha 128", point[0], point[1], got)
		}
	}
}

func TestBackgroundAlphaFirstLookupSharesSnapshotAcrossBackgroundImageReads(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 100, G: 20, B: 40, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-first",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-first", "in2": "BackgroundImage",
				"operator": "in", "result": "image-middle",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "image-middle", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// SourceGraphic, one cached BackgroundAlpha materialization, and three
	// primitive outputs consume twenty pixels. BackgroundImage borrows the
	// active backdrop and the final BackgroundAlpha read reuses its cache.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"alpha-first": filter}, make(map[string]bool),
		make(map[string]bool), budget, "alpha-first"); err != nil {
		t.Fatalf("filter with BackgroundAlpha-first mixed lookups: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0).A, uint8(32); got != want {
		t.Fatalf("mixed BackgroundAlpha/BackgroundImage output alpha = %d, want %d", got, want)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after mixed lookups = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after mixed lookups = %v, want empty", budget.filterStack)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 100, G: 20, B: 40, A: 128}) {
		t.Fatalf("mixed lookups mutated backdrop pixel = %#v", got)
	}
}

func TestBackgroundAlphaAndImageRegionWithIndependentMaskAndClip(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="left-area" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<rect x="2" y="2" width="4" height="4" fill="white"/>
			</mask>
			<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="4" height="4"/>
			</clipPath>
			<filter id="read-both-background-inputs" filterUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="image-blend"/>
				<feComposite in="image-blend" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 2 2 4 4">
			<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="8" height="8" fill="blue"
				filter="url(#read-both-background-inputs)"
				mask="url(#left-area)" clip-path="url(#right-area)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundAlpha/BackgroundImage/Mask/ClipPath fixture: %v", err)
	}

	// The Background capture/filter region and alpha Mask cover [2,6)x[2,6),
	// while the independent ClipPath covers [3,7)x[2,6). Only their
	// intersection may receive the Filter output. The BackgroundImage blend
	// and BackgroundAlpha composite are both exercised inside that area.
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 3 && x < 6 && y >= 2 && y < 6 {
				if got.A < 188 || got.A > 196 || got.R != 0 || got.G != 0 {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha near 192 with blue-filter contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 255, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

func TestBackgroundAlphaFilterOutputRespectsMaskAndClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="left-three" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="right-three" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="3" height="2"/>
			</clipPath>
			<filter id="background-alpha-in">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="red" opacity="0.5"/>
			<rect width="4" height="2" fill="blue" filter="url(#background-alpha-in)"
				mask="url(#left-three)" clip-path="url(#right-three)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with mask and clip intersection: %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 || x == 2 {
				if got.A < 126 || got.A > 130 {
					t.Errorf("pixel (%d,%d) alpha = %d, want approximately 128 inside mask/clip intersection", x, y, got.A)
				}
				if got.B <= got.R {
					t.Errorf("pixel (%d,%d) = %#v, want blue filtered content inside intersection", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel (%d,%d) alpha = %d, want 0 outside mask/clip intersection", x, y, got.A)
			}
		}
	}
}

func TestFilterBackgroundAlphaAllocationFailureReleasesEarlierSourceAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceAlpha",
				"operator": "in", "result": "source-alpha-result",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "source-alpha-result", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic, SourceAlpha, and the first primitive output fit exactly.
	// BackgroundAlpha is the next allocation and must fail. The failure must
	// release every earlier invocation-owned surface, not only its own input.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("filter failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed filter mutated its pinned backdrop")
	}

	// Restore capacity and retry without changing the graph. The second
	// attempt must allocate a fresh SourceAlpha and BackgroundAlpha pair.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter retry after partial input allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish filter output")
	}
}

func TestBackgroundAlphaRegionWithIndependentPostFilterMask(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="right-half" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="read-background-alpha" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 2">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#read-background-alpha)" mask="url(#right-half)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha region with independent alpha Mask: %v", err)
	}

	// The background region covers columns 0-1; the independent Mask covers
	// columns 1-2. Only column 1 is in both. Every excluded class must retain
	// the preceding half-alpha red sibling without a blue filtered contribution.
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 {
				if got.A < 188 || got.A > 196 || got.B <= got.R {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha about 192 with blue contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 255, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}

func TestBackgroundAlphaRepeatedPrimitiveLookupsShareOneMaterialization(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 240, G: 80, B: 20, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "first-alpha-mask",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-alpha-mask", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if err != nil {
		t.Fatalf("filter with repeated BackgroundAlpha lookups: %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixel budget after repeated lookups = %d, want restored baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated lookups = %v, want empty", budget.filterStack)
	}
	if got, want := dst.RGBAAt(0, 0).A, uint8(128); got != want {
		t.Fatalf("repeated BackgroundAlpha result alpha = %d, want %d", got, want)
	}
}

func TestBackgroundAlphaSnapshotIsReleasedAndRefreshedAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 64})
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic, the BackgroundAlpha materialization, and the first
	// primitive output each reserve four pixels. The following flood must
	// fail, exercising cleanup after the snapshot has been cached.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first filter evaluation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	// A retry in the same background scope must materialize a fresh alpha
	// surface from the changed backdrop, not retain the failed invocation's
	// cached 64-alpha snapshot.
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 192})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
		t.Fatalf("retry after changing backdrop: %v", err)
	}
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("retry output alpha = %d, want refreshed BackgroundAlpha 192", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after retry: filter=%v feImage=%v, want empty", budget.filterStack, useStack)
	}
}

func TestRepeatedBackgroundAlphaSnapshotsAreStableAndReleaseBudget(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 64})
	backdrop.SetRGBA(3, 4, color.RGBA{B: 255, A: 192})
	budget := &temporarySurfaceBudget{}

	first, releaseFirst, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("first BackgroundAlpha snapshot: %v", err)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget after first snapshot = %d, want 4", budget.usedPixels)
	}

	// The derived alpha input is an immutable snapshot, not a live view of
	// the backdrop. Mutating the source while the input is retained must not
	// change the materialized filter input.
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 17})
	if got, want := first.Pix[3], byte(64); got != want {
		t.Fatalf("materialized BackgroundAlpha changed with source backdrop: got %d, want snapshot alpha %d", got, want)
	}

	releaseFirst()
	releaseFirst()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after repeated first release = %d, want 0", budget.usedPixels)
	}

	// A second materialization after release must observe the updated source,
	// while the first retained snapshot above remained immutable.
	second, releaseSecond, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("second BackgroundAlpha snapshot: %v", err)
	}
	defer releaseSecond()
	if got, want := second.RGBAAt(2, 3), (color.RGBA{A: 17}); got != want {
		t.Fatalf("fresh BackgroundAlpha snapshot at mutated source pixel = %#v, want %#v", got, want)
	}
	if got, want := second.RGBAAt(3, 4), (color.RGBA{A: 192}); got != want {
		t.Fatalf("fresh BackgroundAlpha snapshot at unchanged source pixel = %#v, want %#v", got, want)
	}
	if got := backdrop.RGBAAt(2, 3); got != (color.RGBA{R: 255, A: 17}) {
		t.Fatalf("source backdrop changed during fresh alpha materialization: %#v", got)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget during second snapshot = %d, want 4", budget.usedPixels)
	}
	releaseSecond()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after second release = %d, want 0", budget.usedPixels)
	}
}

func TestFilterSourceAlphaAllocationFailureReleasesEarlierBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 70, G: 30, B: 10, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "background-alpha-result",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "background-alpha-result", "in2": "SourceAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic, BackgroundAlpha, and the first primitive output fit.
	// The later SourceAlpha allocation must fail and release the cached alpha
	// snapshot together with all other invocation-owned temporary surfaces.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("SourceAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after SourceAlpha allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("filter failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed filter mutated its pinned backdrop")
	}

	// Restore capacity and retry unchanged. Both lazily allocated inputs must
	// be recreated, and the successful invocation must release them as well.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter retry after SourceAlpha allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish filter output")
	}
}

func TestMakeBackgroundAlphaSurfaceClipsOffsetBackdropBounds(t *testing.T) {
	backdropBounds := image.Rect(1, 2, 4, 4)
	backdrop := image.NewRGBA(backdropBounds)
	backdrop.SetRGBA(1, 2, color.RGBA{R: 220, G: 30, B: 10, A: 64})
	backdrop.SetRGBA(2, 2, color.RGBA{R: 10, G: 200, B: 30, A: 128})
	backdrop.SetRGBA(3, 3, color.RGBA{B: 240, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	// The requested filter surface begins before the backdrop and extends
	// beyond its right edge. Only the intersection may receive alpha values.
	requestedBounds := image.Rect(-1, 1, 5, 5)
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, backdrop)
	if err != nil {
		t.Fatalf("make offset BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	if alpha.Bounds() != requestedBounds {
		t.Fatalf("alpha bounds = %v, want %v", alpha.Bounds(), requestedBounds)
	}
	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			got := alpha.RGBAAt(x, y)
			want := color.RGBA{}
			if image.Pt(x, y).In(backdrop.Bounds()) {
				want = color.RGBA{A: backdrop.RGBAAt(x, y).A}
			}
			if got != want {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha snapshot mutated the offset backdrop")
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceWithDisjointOffsetBoundsIsTransparent(t *testing.T) {
	backdrop := image.NewRGBA(image.Rect(4, 5, 7, 8))
	backdrop.SetRGBA(4, 5, color.RGBA{R: 255, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	requestedBounds := image.Rect(-3, -2, -1, 0)
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, backdrop)
	if err != nil {
		t.Fatalf("make disjoint BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("disjoint BackgroundAlpha at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceBudgetFailureDoesNotLeakReservation(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 96})
	backdrop.SetRGBA(3, 3, color.RGBA{G: 255, A: 160})
	backdrop.SetRGBA(2, 4, color.RGBA{B: 255, A: 224})
	backdrop.SetRGBA(3, 4, color.RGBA{R: 10, G: 20, B: 30, A: 32})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	pressure, err := budget.reservePixels(maxTemporarySurfacePixels - 3)
	if err != nil {
		t.Fatalf("reserve synthetic budget pressure: %v", err)
	}

	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("make BackgroundAlpha error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if alpha != nil || release != nil {
		t.Fatalf("failed materialization returned alpha=%v release-nil=%t", alpha, release == nil)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("reserved pixels after failed allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-3)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed BackgroundAlpha materialization modified its source")
	}

	pressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after releasing pressure = %d, want 0", budget.usedPixels)
	}

	alpha, release, err = makeBackgroundAlphaSurface(budget, bounds, backdrop)
	if err != nil {
		t.Fatalf("retry BackgroundAlpha materialization after capacity recovery: %v", err)
	}
	if alpha == nil || release == nil {
		t.Fatal("successful retry returned a nil alpha surface or release function")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels after retry = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after successful retry release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceRespectsPaddedBackdropStride(t *testing.T) {
	bounds := image.Rect(5, 7, 7, 9)
	const stride = 16 // Two pixels occupy 8 bytes; retain padding per row.
	backdrop := &image.RGBA{
		Pix:    bytes.Repeat([]byte{0xA5}, stride*bounds.Dy()),
		Stride: stride,
		Rect:   bounds,
	}
	backdrop.SetRGBA(5, 7, color.RGBA{R: 240, G: 10, B: 20, A: 32})
	backdrop.SetRGBA(6, 7, color.RGBA{R: 20, G: 240, B: 10, A: 96})
	backdrop.SetRGBA(5, 8, color.RGBA{R: 10, G: 20, B: 240, A: 160})
	backdrop.SetRGBA(6, 8, color.RGBA{R: 80, G: 90, B: 100, A: 224})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(
		budget, bounds, backdrop,
	)
	if err != nil {
		t.Fatalf("make BackgroundAlpha from padded backdrop: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	wantAlpha := []uint8{32, 96, 160, 224}
	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{A: wantAlpha[i]}) {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want alpha %d", x, y, got, wantAlpha[i])
			}
			i++
		}
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha materialization modified source pixels or row padding")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}
