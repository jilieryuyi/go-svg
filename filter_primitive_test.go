package svg2image

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"
)

// Source: filter_primitive_animation_content_model_test.go
func TestSVGFilterPrimitiveAcceptsInertAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feFlood flood-color="#204080">
				<animate attributeName="flood-color" values="red;green" dur="1s"/>
				<set attributeName="flood-opacity" to="0"/>
			</feFlood>
		</filter></defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feFlood animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 32 || got.G != 64 || got.B != 128 || got.A != 255 {
		t.Fatalf("pixel = %#v, want static flood color (32,64,128,255); animation must remain inert", got)
	}
}

func TestSVGFilterMergeRejectsDirectAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feFlood flood-color="blue" result="blue"/>
			<feMerge>
				<animate attributeName="result" values="a;b" dur="1s"/>
				<feMergeNode in="blue"/>
			</feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected animate directly inside feMerge to be rejected by its narrower content model")
	}
}

func TestSVGFilterComponentTransferRejectsDirectAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feComponentTransfer>
				<animate attributeName="type" values="identity;linear" dur="1s"/>
				<feFuncR type="identity"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected animate directly inside feComponentTransfer to be rejected")
	}
}

// Source: filter_primitive_auxiliary_cleanup_test.go
func TestReleaseFilterPrimitiveAuxiliarySurfacesOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	var releases []func()
	wantErr := errors.New("injected Filter primitive error")
	gotErr := func() error {
		defer func() { releaseFilterPrimitiveAuxiliarySurfaces(releases) }()
		for _, bounds := range []image.Rectangle{image.Rect(0, 0, 3, 2), image.Rect(0, 0, 2, 2)} {
			_, _, err := allocateFilterPrimitiveAuxiliarySurface(budget, bounds, &releases)
			if err != nil {
				return err
			}
		}
		return wantErr
	}()
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("error = %v, want injected Filter primitive error", gotErr)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed primitive = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	var releases []func()
	func() {
		defer func() {
			releaseFilterPrimitiveAuxiliarySurfaces(releases)
			if got := recover(); got != "injected Filter primitive panic" {
				t.Fatalf("panic = %v, want injected Filter primitive panic", got)
			}
		}()
		for _, bounds := range []image.Rectangle{image.Rect(0, 0, 3, 2), image.Rect(0, 0, 2, 2)} {
			_, _, err := allocateFilterPrimitiveAuxiliarySurface(budget, bounds, &releases)
			if err != nil {
				t.Fatalf("allocate auxiliary surface: %v", err)
			}
		}
		panic("injected Filter primitive panic")
	}()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking primitive = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesAllowsEarlyRelease(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	_, release, err := budget.allocate(image.Rect(0, 0, 3, 2))
	if err != nil {
		t.Fatalf("allocate auxiliary surface: %v", err)
	}
	releases := []func(){release}
	release()
	releaseFilterPrimitiveAuxiliarySurfaces(releases)
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after repeated release = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesOnAllocationFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 6}
	var releases []func()

	_, _, firstErr := allocateFilterPrimitiveAuxiliarySurface(budget, image.Rect(0, 0, 3, 2), &releases)
	if firstErr != nil {
		t.Fatalf("first auxiliary allocation: %v", firstErr)
	}
	if len(releases) != 1 {
		t.Fatalf("registered releases after first allocation = %d, want 1", len(releases))
	}

	_, release, secondErr := allocateFilterPrimitiveAuxiliarySurface(budget, image.Rect(0, 0, 2, 2), &releases)
	if !errors.Is(secondErr, ErrTemporaryPixelLimit) {
		t.Fatalf("second auxiliary allocation error = %v, want ErrTemporaryPixelLimit", secondErr)
	}
	if release != nil {
		t.Fatal("failed auxiliary allocation returned a release callback")
	}
	if len(releases) != 1 {
		t.Fatalf("registered releases after failed allocation = %d, want 1", len(releases))
	}

	releaseFilterPrimitiveAuxiliarySurfaces(releases)
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-6; got != want {
		t.Fatalf("temporary pixels after scope cleanup = %d, want %d", got, want)
	}
}

// Source: filter_primitive_background_input_region_test.go
func TestFilterPrimitiveInputRegionBackdropInputsCoverFilterRegion(t *testing.T) {
	current := image.Rect(2, 2, 3, 3)
	filterRegion := image.Rect(0, 0, 12, 8)
	named := map[string]image.Rectangle{
		"small": image.Rect(5, 3, 7, 5),
		"empty": image.Rectangle{},
	}

	tests := []struct {
		name      string
		primitive *svgNode
	}{
		{
			name: "feBlend BackgroundAlpha plus named result",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "small",
			}},
		},
		{
			name: "feComposite BackgroundImage plus empty named result",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "empty",
			}},
			},
		{
			name: "feDisplacementMap BackgroundAlpha plus named result",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"in": "small", "in2": "BackgroundAlpha",
			}},
		},
		{
			name: "feMerge BackgroundImage plus named result",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "small"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tc.primitive, current, filterRegion, named)
			if got != filterRegion {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want full filter region %v", got, filterRegion)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionBackdropOnlyRemainsFullWhenNamedInputIsEmpty(t *testing.T) {
	filterRegion := image.Rect(1, 2, 9, 7)
	for _, input := range []string{"BackgroundImage", "BackgroundAlpha"} {
		t.Run(input, func(t *testing.T) {
			primitive := &svgNode{name: "feComposite", attrs: map[string]string{
				"in": input, "in2": "empty",
			}}
			got := filterPrimitiveInputRegion(primitive, image.Rect(3, 3, 4, 4), filterRegion,
				map[string]image.Rectangle{"empty": {}})
			if got != filterRegion {
				t.Fatalf("backdrop plus empty named input region = %v, want %v", got, filterRegion)
			}
		})
	}
}

// Source: filter_primitive_empty_input_subregion_test.go
func TestFilterPrimitiveInputRegionPreservesEmptyNamedResult(t *testing.T) {
	current := image.Rect(1, 1, 5, 5)
	filterRegion := image.Rect(0, 0, 8, 8)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset", attrs: map[string]string{"in": "empty"}}, current, filterRegion, map[string]image.Rectangle{"empty": {}})
	if !got.Empty() { t.Fatalf("empty named input region = %v, want empty", got) }
}

func TestFilterPrimitiveInputRegionUnionsEmptyAndNonEmptyNamedResults(t *testing.T) {
	current := image.Rect(1, 1, 5, 5)
	filterRegion := image.Rect(0, 0, 8, 8)
	named := map[string]image.Rectangle{"empty": {}, "visible": image.Rect(6, 2, 8, 4)}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "visible"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(6, 2, 8, 4)
	if got != want { t.Fatalf("union with empty named input = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionRetainsTransparentResultSubregion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 8)
	transparentButBounded := image.Rect(2, 3, 5, 6)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset", attrs: map[string]string{"in": "transparent"}}, image.Rect(7, 1, 9, 3), filterRegion, map[string]image.Rectangle{"transparent": transparentButBounded})
	if got != transparentButBounded { t.Fatalf("transparent named result region = %v, want declared subregion %v", got, transparentButBounded) }
}

func TestFilterPrimitiveInputRegionUsesCurrentOnlyWhenNoInputResolves(t *testing.T) {
	current := image.Rect(1, 2, 4, 6)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset"}, current, image.Rect(0, 0, 8, 8), nil)
	if got != current { t.Fatalf("implicit current region = %v, want %v", got, current) }
}

// Source: filter_primitive_empty_result_partial_render_test.go
func TestSVGFilterEmptyNamedResultPartialRegionDoesNotExpandToCurrent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="empty-partial-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="0" y="0" width="0" height="5" result="empty"/>
				<feFlood flood-color="red" x="1" y="1" width="6" height="3" result="visible"/>
				<feComposite in="empty" in2="empty" operator="arithmetic" k4="1" x="2"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#empty-partial-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel after partial primitive referencing empty named result at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_input_slot_dispatch_test.go
func TestFilterPrimitiveInputSlotDispatchMatrix(t *testing.T) {
	tests := []struct {
		name       string
		primary    bool
		inputCount int
	}{
		{name: "feBlend", primary: true, inputCount: 2},
		{name: "feColorMatrix", primary: true, inputCount: 1},
		{name: "feComponentTransfer", primary: true, inputCount: 1},
		{name: "feComposite", primary: true, inputCount: 2},
		{name: "feConvolveMatrix", primary: true, inputCount: 1},
		{name: "feDiffuseLighting", primary: true, inputCount: 1},
		{name: "feDisplacementMap", primary: true, inputCount: 2},
		{name: "feDropShadow", primary: true, inputCount: 1},
		{name: "feFlood", primary: false, inputCount: 0},
		{name: "feGaussianBlur", primary: true, inputCount: 1},
		{name: "feImage", primary: false, inputCount: 0},
		{name: "feMerge", primary: false, inputCount: 0},
		{name: "feMorphology", primary: true, inputCount: 1},
		{name: "feOffset", primary: true, inputCount: 1},
		{name: "feSpecularLighting", primary: true, inputCount: 1},
		{name: "feTile", primary: true, inputCount: 1},
		{name: "feTurbulence", primary: false, inputCount: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			primitive := &svgNode{name: tc.name, attrs: map[string]string{
				"in": "primary-input", "in2": "secondary-input",
			}}
			if got := filterPrimitiveUsesPrimaryInput(primitive); got != tc.primary {
				t.Fatalf("filterPrimitiveUsesPrimaryInput() = %v, want %v", got, tc.primary)
			}
			got := filterPrimitiveInputValues(primitive)
			if len(got) != tc.inputCount {
				t.Fatalf("filterPrimitiveInputValues() = %#v (len %d), want %d slots", got, len(got), tc.inputCount)
			}
			switch tc.inputCount {
			case 0:
				if len(got) != 0 {
					t.Fatalf("input-independent primitive returned inputs %#v", got)
				}
			case 1:
				if !reflect.DeepEqual(got, []string{"primary-input"}) {
					t.Fatalf("single-input slots = %#v, want primary only", got)
				}
			case 2:
				if !reflect.DeepEqual(got, []string{"primary-input", "secondary-input"}) {
					t.Fatalf("dual-input slots = %#v, want primary and secondary", got)
				}
			}
		})
	}
}

func TestFilterPrimitiveInputSlotDispatchNilAndMergeChildren(t *testing.T) {
	if filterPrimitiveInputValues(nil) != nil {
		t.Fatal("nil primitive must not expose input slots")
	}
	if filterPrimitiveUsesPrimaryInput(nil) {
		t.Fatal("nil primitive must not consume a primary input")
	}
	merge := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "title"},
		{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
	}}
	if got, want := filterPrimitiveInputValues(merge), []string{"first", "second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("feMerge input slots = %#v, want %#v", got, want)
	}
}

// Source: filter_primitive_merge_empty_input_render_test.go
func TestSVGFilterMergeWithEmptyNamedInputKeepsNonEmptyInputRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<filter id="merge-empty-and-visible" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="0" height="2" result="empty"/>
				<feFlood flood-color="blue" x="7" y="2" width="2" height="2" result="visible"/>
				<feMerge><feMergeNode in="empty"/><feMergeNode in="visible"/></feMerge>
			</filter>
		</defs>
		<rect width="10" height="6" fill="white" filter="url(#merge-empty-and-visible)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 7 && x < 9 && y >= 2 && y < 4
			if inside {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("visible merge input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside non-empty merge input region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_merge_input_subregion_test.go
func TestFilterPrimitiveInputRegionUnionsFeMergeNodeSubregions(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"left": image.Rect(2, 2, 4, 4), "right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "left"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 4)
	if got != want { t.Fatalf("feMerge input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeKeepsEmptyNamedNode(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"empty": {}, "right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(8, 2, 10, 4)
	if got != want { t.Fatalf("feMerge with empty input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeDefaultsOmittedNodeInputToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
		{name: "feMergeNode"},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := current.Union(named["right"])
	if got != want { t.Fatalf("feMerge implicit current input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeWithoutNodesFallsBackToCurrent(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	primitive := &svgNode{name: "feMerge"}
	got := filterPrimitiveInputRegion(primitive, current, image.Rect(0, 0, 12, 8), nil)
	if got != current { t.Fatalf("empty feMerge input list region = %v, want current %v", got, current) }
}

// Source: filter_primitive_merge_subregion_render_test.go
func TestSVGFilterMergeOutputPreservesUnionOfNamedInputSubregions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<filter id="merge-union" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2" result="right"/>
				<feMerge><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
			</filter>
		</defs>
		<rect width="10" height="6" fill="white" filter="url(#merge-union)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y >= 1 && y < 3 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("left merge input at (%d,%d) = %#v, want opaque red", x, y, got) }
			case y >= 1 && y < 3 && x >= 7 && x < 9:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 { t.Errorf("right merge input at (%d,%d) = %#v, want opaque blue", x, y, got) }
			default:
				if got.A != 0 { t.Errorf("pixel outside merge input union at (%d,%d) = %#v, want transparent", x, y, got) }
			}
		}
	}
}

// Source: filter_primitive_multi_input_region_test.go
func TestFilterPrimitiveInputRegionMultiInputUnion(t *testing.T) {
	current := image.Rect(1, 2, 4, 5)
	first := image.Rect(6, 1, 8, 3)
	second := image.Rect(2, 7, 5, 9)
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{"first": first, "second": second}

	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "blend omitted in includes current and in2",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in2": "first"}},
			want: current.Union(first),
		},
		{
			name: "composite explicit inputs union",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first.Union(second),
		},
		{
			name: "displacement omitted in includes current and map",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in2": "second"}},
			want: current.Union(second),
		},
		{
			name: "single input ignores irrelevant in2",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in2": "first"}},
			want: current,
		},
		{
			name: "empty named input does not widen union",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "first"}},
			want: first,
		},
		{
			name: "union is clipped to filter region",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first.Union(second).Intersect(filterRegion),
		},
	}
	named["empty"] = image.Rectangle{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, named)
			if got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionMultiInputUnknownNamedInput(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	filterRegion := image.Rect(0, 0, 8, 8)
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "missing"}}
	if got, want := filterPrimitiveInputRegion(primitive, current, filterRegion, nil), current; got != want {
		t.Fatalf("unknown in2 fallback region = %v, want current input region %v", got, want)
	}
}

// Source: filter_primitive_object_bbox_out_of_range_transform_test.go
// Out-of-range objectBoundingBox primitive coordinates must be transformed
// together with the target element. The matrix cases use exact quarter-turn
// and skew coefficients so the expected outward-rounded bounds are stable.
func TestSVGFilterPrimitiveObjectBoundingBoxOutOfRangeUnderTargetTransforms(t *testing.T) {
	tests := []struct {
		name      string
		transform string
		want      image.Rectangle
	}{
		{
			name:      "quarter turn",
			transform: "matrix(0 1 -1 0 100 0)",
			want:      image.Rect(50, 0, 90, 60),
		},
		{
			name:      "skew",
			transform: "matrix(1 0 0.5 1 0 0)",
			want:      image.Rect(5, 10, 85, 50),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := &svgNode{
				name: "rect",
				attrs: map[string]string{
					"x": "10", "y": "20", "width": "40", "height": "20",
					"transform": tt.transform,
				},
			}
			filter := &svgNode{
				name:  "filter",
				attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
			}
			primitive := &svgNode{
				name: "feImage",
				attrs: map[string]string{
					"x": "-25%", "y": "-50%", "width": "150%", "height": "200%",
				},
			}
			viewport := image.Rect(0, 0, 120, 100)
			got, err := svgFilterPrimitiveRegion(
				viewport, viewport, viewport,
				target, filter, primitive, identity(), nil, 120, 100,
			)
			if err != nil {
				t.Fatalf("svgFilterPrimitiveRegion() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("primitive region = %v, want %v", got, tt.want)
			}
		})
	}
}


// When only x is explicit, y/width/height inherit the input subregion after
// mapping its device-space corners back through the target and object-box
// transforms. The inherited rectangle may extend beyond the target box.
func TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsUnderRotation(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "10", "y": "20", "width": "40", "height": "20",
			"transform": "matrix(0 1 -1 0 100 0)",
		},
	}
	filter := &svgNode{
		name:  "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name:  "feOffset",
		attrs: map[string]string{"x": "25%"},
	}
	viewport := image.Rect(0, 0, 120, 100)
	// This device-space input region inverse-maps to normalized object-box
	// bounds [0,0.5] x [0.5,2.5], extending beyond the target's bottom edge.
	inputRegion := image.Rect(30, 10, 70, 30)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, inputRegion,
		target, filter, primitive, identity(), nil, 120, 100,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() error = %v", err)
	}
	want := image.Rect(30, 20, 70, 40)
	if got != want {
		t.Fatalf("partial primitive region = %v, want %v", got, want)
	}
}

// Source: filter_primitive_object_bbox_partial_render_test.go
func TestSVGFilterObjectBoundingBoxPartialDefaultsRenderWithTargetTransform(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<filter id="object-box-partial-region" filterUnits="userSpaceOnUse" x="-10" y="-10" width="30" height="30" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="small"/>
				<feOffset in="small" dx="0" dy="0" x="50%"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="4" height="2" transform="scale(2 3)" fill="white" filter="url(#object-box-partial-region)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if x >= 6 && x < 10 && y >= 3 && y < 9 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside objectBoundingBox partial region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
