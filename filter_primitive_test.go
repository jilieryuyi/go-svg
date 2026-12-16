package svg2image

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"
)

// Source: filter_primitive_test.go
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

// Source: filter_primitive_partial_region_safety_test.go
func TestSVGFilterPartialPrimitiveRejectsNonInvertibleExtremeTransform(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "1"}}
	extreme := matrix{a: 1e308, d: 1e308}
	_, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 100),
		image.Rect(0, 0, 100, 100),
		image.Rect(1, 1, 3, 3),
		target, filter, primitive, extreme, nil, 100, 100,
	)
	if err == nil {
		t.Fatal("expected extreme transform with omitted primitive dimensions to be rejected")
	}
	if !errors.Is(err, ErrUnsupportedTransform) && err.Error() != "cannot map filter input subregion through a non-invertible primitive transform" {
		t.Fatalf("unexpected error for extreme transform: %v", err)
	}
}

func TestSVGFilterPartialPrimitiveRejectsOverflowingTransformComposition(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "10", "height": "10", "transform": "scale(2)",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "1"}}
	extreme := matrix{a: 1e308, d: 1}
	_, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 100),
		image.Rect(0, 0, 100, 100),
		image.Rect(1, 1, 3, 3),
		target, filter, primitive, extreme, nil, 100, 100,
	)
	if err == nil {
		t.Fatal("expected overflowing target/viewport transform composition to be rejected")
	}
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("composition error = %v, want ErrUnsupportedTransform", err)
	}
}

func TestSVGFilterPartialPrimitiveValidRenderAfterInvalidTransform(t *testing.T) {
	invalid := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="invalid-partial-transform" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" result="input"/>
				<feOffset in="input" x="1"/>
			</filter>
		</defs>
		<rect width="4" height="4" transform="matrix(1e308 0 0 1e308 0 0)" filter="url(#invalid-partial-transform)"/>
	</svg>`
	if _, err := Render([]byte(invalid), Options{Width: 4, Height: 4}); err == nil {
		t.Fatal("expected invalid extreme transform render to fail")
	}

	valid := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<rect width="2" height="2" fill="red"/>
	</svg>`
	img, err := Render([]byte(valid), Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("valid Render() after invalid transform = %v", err)
	}
	if got := img.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("valid render pixel = %#v, want opaque red", got)
	}
}


func TestSVGFilterPartialPrimitiveRejectsOverflowingInverseMappedCorner(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0"}}

	// The affine inverse is finite, but mapping the right-hand input-region
	// corners overflows. Reject before deriving omitted y/width/height.
	extreme := matrix{a: 1e-308, d: 1}
	_, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 100),
		image.Rect(0, 0, 100, 100),
		image.Rect(2, 1, 3, 2),
		target, filter, primitive, extreme, nil, 100, 100,
	)
	if err == nil {
		t.Fatal("expected overflowing inverse-mapped input corner to be rejected")
	}
	if err.Error() != "non-finite filter input subregion inverse transform" {
		t.Fatalf("inverse-mapped corner error = %v, want non-finite inverse-transform error", err)
	}
}

func TestSVGFilterPartialPrimitiveRejectsOverflowingTransformedBounds(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{
		"x": "1e308", "width": "1e308",
	}}

	// Both explicit values are finite, but x+width overflows. y/height remain
	// omitted so the partial-default path is exercised as well.
	_, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 100),
		image.Rect(0, 0, 100, 100),
		image.Rect(1, 1, 3, 3),
		target, filter, primitive, identity(), nil, 100, 100,
	)
	if err == nil {
		t.Fatal("expected overflowing transformed primitive bounds to be rejected")
	}
	if err.Error() != "non-finite SVG filter primitive region" {
		t.Fatalf("transformed primitive bounds error = %v, want non-finite region error", err)
	}
}


func TestSVGFilterPrimitiveRegionRoundsFractionalDeviceBoundsOutward(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "8", "height": "8",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"primitiveUnits": "userSpaceOnUse",
	}}
	tests := []struct {
		name string
		attrs map[string]string
		want image.Rectangle
	}{
		{
			name: "fractional interior edges",
			attrs: map[string]string{"x": "1.25", "y": "2.5", "width": "2.5", "height": "1.25"},
			want: image.Rect(1, 2, 4, 4),
		},
		{
			name: "negative left edge clipped to filter region",
			attrs: map[string]string{"x": "-1.25", "y": "1.2", "width": "3", "height": "2"},
			want: image.Rect(0, 1, 2, 4),
		},
		{
			name: "right edge clipped to filter region",
			attrs: map[string]string{"x": "6.5", "y": "1", "width": "3", "height": "2"},
			want: image.Rect(6, 1, 8, 3),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feFlood", attrs: tt.attrs}
			got, err := svgFilterPrimitiveRegion(
				image.Rect(0, 0, 8, 8),
				image.Rect(0, 0, 8, 8),
				image.Rect(0, 0, 8, 8),
				target, filter, primitive, identity(), nil, 8, 8,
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

// Source: filter_primitive_partial_subregion_render_test.go
func TestSVGFilterPartialPrimitiveRegionInheritsNamedInputSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="small"/>
				<feOffset in="small" dx="2" x="3"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="blue" filter="url(#chain)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 3 && x < 5 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel inside inherited primitive region at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside inherited primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_partial_subregion_test.go
func TestFilterPrimitiveDefaultBoundsMapsAxisAlignedInput(t *testing.T) {
	got, err := filterPrimitiveDefaultBounds(image.Rect(20, 30, 60, 70), matrix{a: 2, d: 4, e: 10, f: 10})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: 5, minY: 5, maxX: 25, maxY: 15, valid: true}
	if got != want { t.Fatalf("default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsMapsRotatedInputCorners(t *testing.T) {
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 0}
	got, err := filterPrimitiveDefaultBounds(image.Rect(70, 10, 90, 30), transform)
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: 10, minY: 10, maxX: 30, maxY: 30, valid: true}
	if got != want { t.Fatalf("rotated default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsMapsSkewedInputCorners(t *testing.T) {
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	got, err := filterPrimitiveDefaultBounds(image.Rect(10, 10, 30, 30), transform)
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX: -20, minY: 10, maxX: 20, maxY: 30, valid: true}
	if got != want { t.Fatalf("skewed default bounds = %#v, want %#v", got, want) }
}

func TestFilterPrimitiveDefaultBoundsRejectsNonInvertibleTransform(t *testing.T) {
	_, err := filterPrimitiveDefaultBounds(image.Rect(1, 2, 3, 4), matrix{a: 1, d: 0})
	if err == nil { t.Fatal("expected non-invertible transform error") }
}

func TestSVGFilterPrimitivePartialAttributesDefaultFromInputSubregion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x":"0", "y":"0", "width":"100", "height":"100"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits":"userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x":"50"}}
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0,0,120,120), image.Rect(0,0,120,120), image.Rect(20,30,60,70),
		target, filter, primitive, identity(), nil, 120, 120,
	)
	if err != nil { t.Fatal(err) }
	// Explicit x replaces only x. y/width/height are inherited from the
	// input region (30, 40, 40), then clipped by the filter region.
	want := image.Rect(50,30,90,70)
	if got != want { t.Fatalf("partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsUseNormalizedInputBounds(t *testing.T) {
	target := &svgNode{name:"rect", attrs:map[string]string{"x":"10","y":"20","width":"40","height":"20"}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"primitiveUnits":"objectBoundingBox"}}
	primitive := &svgNode{name:"feOffset", attrs:map[string]string{"x":"25%"}}
	// The object-box transform maps normalized coordinates into this target.
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0,0,100,100), image.Rect(0,0,100,100), image.Rect(20,25,40,35),
		target, filter, primitive, identity(), nil, 100, 100,
	)
	if err != nil { t.Fatal(err) }
	want := image.Rect(20,25,40,35)
	if got != want { t.Fatalf("objectBoundingBox partial region = %v, want %v", got, want) }
}

// Source: filter_primitive_partial_transform_render_test.go
func TestSVGFilterPartialPrimitiveDefaultsRenderThroughTransforms(t *testing.T) {
	tests := []struct {
		name string
		transform string
		want map[[2]int]bool
	}{
		{
			name: "rotation",
			transform: "translate(6 0) rotate(90)",
			want: map[[2]int]bool{{3, 2}: true, {4, 2}: true},
		},
		{
			name: "skew",
			transform: "skewX(45)",
			want: map[[2]int]bool{{3, 1}: true, {4, 1}: true, {5, 1}: true, {3, 2}: true, {4, 2}: true, {5, 2}: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<defs>
					<filter id="transformed-partial-region" filterUnits="userSpaceOnUse" x="-10" y="-10" width="30" height="30" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="small"/>
						<feOffset in="small" dx="0" dy="0" x="2"/>
					</filter>
				</defs>
				<rect x="0" y="0" width="10" height="10" transform="` + tt.transform + `" fill="white" filter="url(#transformed-partial-region)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					got := img.RGBAAt(x, y)
					if tt.want[[2]int{x, y}] {
						if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
							t.Errorf("pixel at (%d,%d) = %#v, want opaque red", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside transformed partial primitive region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_primitive_partial_transform_test.go
func TestSVGFilterPartialPrimitiveDefaultsMapThroughRotation(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0"}}
	rotation := matrix{a: 0, b: 1, c: -1, d: 0}
	got, err := svgFilterPrimitiveRegion(image.Rect(-100, -100, 100, 100), image.Rect(-100, -100, 100, 100), image.Rect(-30, 10, -10, 30), target, filter, primitive, rotation, nil, 100, 100)
	if err != nil { t.Fatal(err) }
	want := image.Rect(-30, 0, -10, 20)
	if got != want { t.Fatalf("rotated partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterPartialPrimitiveDefaultsMapThroughSkew(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "0"}}
	skew := matrix{a: 1, b: 0, c: 1, d: 1}
	got, err := svgFilterPrimitiveRegion(image.Rect(-100, -100, 100, 100), image.Rect(-100, -100, 100, 100), image.Rect(20, 10, 60, 30), target, filter, primitive, skew, nil, 100, 100)
	if err != nil { t.Fatal(err) }
	want := image.Rect(10, 10, 90, 30)
	if got != want { t.Fatalf("skewed partial primitive region = %v, want %v", got, want) }
}

func TestSVGFilterObjectBoundingBoxPartialDefaultsMapThroughNonUniformTargetTransform(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "40", "height": "20"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}
	primitive := &svgNode{name: "feOffset", attrs: map[string]string{"x": "50%"}}
	nonUniformScale := matrix{a: 2, d: 3}
	got, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 120, 140), image.Rect(0, 0, 120, 140), image.Rect(40, 75, 80, 105), target, filter, primitive, nonUniformScale, nil, 120, 140)
	if err != nil { t.Fatal(err) }
	want := image.Rect(60, 75, 100, 105)
	if got != want { t.Fatalf("objectBoundingBox partial primitive region = %v, want %v", got, want) }
}

// Source: filter_primitive_partial_union_render_test.go
func TestSVGFilterPartialBlendRegionInheritsUnionOfNamedInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-blend" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feBlend in="left" in2="right" x="0"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-blend)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y >= 1 && y < 3 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("left named input at (%d,%d) = %#v, want opaque red", x, y, got) }
			case y >= 1 && y < 3 && x == 6:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 { t.Errorf("right named input at (%d,%d) = %#v, want opaque blue", x, y, got) }
			default:
				if got.A != 0 { t.Errorf("pixel outside partial blend region at (%d,%d) = %#v, want transparent", x, y, got) }
			}
		}
	}
}

func TestSVGFilterPartialTileRegionUsesFilterRegionDefaults(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="tile"/>
				<feTile in="tile" x="2"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-tile)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("tiled pixel at (%d,%d) = %#v, want opaque red", x, y, got) }
			} else if got.A != 0 {
				t.Errorf("pixel before partial tile region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterPartialMergeRegionInheritsNamedInputUnion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="top"/>
				<feFlood flood-color="blue" x="5" y="3" width="2" height="2" result="bottom"/>
				<feMerge x="0">
					<feMergeNode in="top"/>
					<feMergeNode in="bottom"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-merge)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("top merge input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 5 && x < 7 && y >= 3 && y < 5:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("bottom merge input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside partial merge region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

func TestSVGFilterPartialCompositeRegionInheritsNamedInputUnion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="top"/>
				<feFlood flood-color="blue" x="5" y="3" width="2" height="2" result="bottom"/>
				<feComposite in="top" in2="bottom" operator="over" width="6"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-composite)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("top composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 5 && x < 7 && y >= 3 && y < 5:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("bottom composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside partial composite region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_primitive_region_union_override_empty_render_test.go
func TestSVGFilterTwoNamedInputsUseUnionAsDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left input pixel = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside union pixel = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right input pixel = %#v, want opaque blue", right) }
}

func TestSVGFilterExplicitPrimitiveSubregionOverridesInputUnion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feComposite in="left" in2="right" operator="arithmetic" k4="0.25" x="0" y="0" width="5" height="1"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for x := 0; x < 5; x++ {
		got := img.RGBAAt(x, 0)
		if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 62 || got.B > 66 || got.A < 62 || got.A > 66 {
			t.Errorf("explicit-region pixel x=%d = %#v, want approximately rgba(64,64,64,64)", x, got)
		}
	}
}

func TestSVGFilterEmptyNamedResultKeepsEmptyDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="1" y="0" width="0" height="1" result="empty"/>
			<feColorMatrix in="empty" type="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0"/>
		</filter></defs>
		<rect width="3" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for x := 0; x < 3; x++ {
		if got := img.RGBAAt(x, 0); got.A != 0 { t.Errorf("empty-result consumer pixel x=%d = %#v, want transparent", x, got) }
	}
}

// Source: filter_primitive_reused_result_cross_type_render_test.go
func TestSVGFilterRepeatedResultNameAcrossPrimitiveTypesReplacesSurfaceAndRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="replace-named-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="reused"/>
				<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k4="1" x="5" y="1" width="2" height="2" result="reused"/>
				<feTile in="reused"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#replace-named-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G < 240 || got.B < 240 || got.A < 240 {
				t.Errorf("pixel from latest reused result at (%d,%d) = %#v, want opaque white from the replacement surface", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_subregion_override_render_test.go
func TestSVGFilterPrimitiveExplicitSubregionClipsFloodOutput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="4" width="2"/>
		</filter></defs>
		<rect width="10" height="10" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x >= 4 && x < 6 {
				if got.G < 240 || got.A < 240 || got.R > 8 || got.B > 8 {
					t.Fatalf("pixel (%d,%d) = %#v, want opaque lime inside explicit primitive subregion", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside explicit primitive subregion", x, y, got)
			}
		}
	}
}

func TestSVGFilterPrimitiveZeroWidthSubregionDisablesOutput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="2" y="1" width="0" height="4"/>
		</filter></defs>
		<rect width="6" height="6" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent output from disabled zero-width primitive", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_transparent_result_subregion_render_test.go
func TestSVGFilterTransparentNamedResultRetainsDeclaredSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="transparent-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0" x="2" y="1" width="3" height="2" result="transparent"/>
				<feComposite in="transparent" in2="transparent" operator="arithmetic" k4="1"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#transparent-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 5 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G < 240 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside transparent named result's declared region at (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside transparent named result's declared region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_primitive_user_space_percentage_test.go
func TestSVGFilterPrimitiveUserSpacePercentagesUseViewportExtentsWithoutTargetOrigin(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "1", "y": "1", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"x": "50%", "y": "25%", "width": "20%", "height": "25%",
		},
	}

	// A non-zero viewBox minimum is represented by the current transform.
	// Percentage-derived coordinates must not add the target's (1,1) bounds.
	viewBoxTransform := matrix{a: 1, d: 1, e: -10, f: -20}
	got, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 80), image.Rect(0, 0, 100, 80),
		image.Rect(0, 0, 100, 80), target, filter, primitive, viewBoxTransform, nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(40, 0, 60, 20)
	if got != want {
		t.Fatalf("primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxPercentagesRemainTargetRelative(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "20", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"x": "10%", "y": "20%", "width": "80%", "height": "60%",
		},
	}

	got, err := svgFilterPrimitiveRegion(
		image.Rect(0, 0, 100, 80), image.Rect(0, 0, 100, 80),
		image.Rect(0, 0, 100, 80), target, filter, primitive, identity(), nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(12, 22, 28, 28)
	if got != want {
		t.Fatalf("objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceNegativeFractionalSubregionClipsToFilterRegion(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "-1.25", "y": "2.5", "width": "4.5", "height": "3.25",
		},
	}

	got, err := svgFilterPrimitiveRegion(
		image.Rect(-20, -20, 100, 80),
		image.Rect(0, 0, 50, 50),
		image.Rect(0, 0, 100, 80),
		target, filter, primitive, identity(), nil, 100, 80,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// The fractional bounds are rounded outward, then clipped to the
	// filter region. The negative fractional x edge therefore clips to 0.
	want := image.Rect(0, 2, 4, 6)
	if got != want {
		t.Fatalf("negative fractional primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceNegativeOffsetPreservesNegativeViewportCoordinates(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{"x": "-8", "y": "-6", "width": "12", "height": "10"},
	}
	viewport := image.Rect(-20, -20, 20, 20)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, image.Rect(-10, -10, 10, 10),
		target, filter, primitive, identity(), nil, 40, 40,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	want := image.Rect(-8, -6, 4, 4)
	if got != want {
		t.Fatalf("negative-coordinate primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveUserSpaceFractionalPercentagesRoundOutward(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "3", "y": "4", "width": "12", "height": "9"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "12.5%", "y": "7.5%", "width": "33.3%", "height": "25.5%",
		},
	}
	viewport := image.Rect(0, 0, 101, 83)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, identity(), nil, 101, 83,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// 12.5%*101=12.625, 7.5%*83=6.225,
	// 33.3%*101=33.633, and 25.5%*83=21.165.
	// The floating rectangle is rounded outward to integer pixel bounds.
	want := image.Rect(12, 6, 47, 28)
	if got != want {
		t.Fatalf("fractional percentage primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxUsesNonUniformScaleAndSkew(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "25%", "y": "20%", "width": "50%", "height": "40%",
		},
	}
	// Apply a non-uniform scale combined with x/y skew and translation.
	// The objectBoundingBox mapping is composed before this device transform.
	transform := matrix{a: 2, b: 0.5, c: 0.75, d: 3, e: 4, f: -2}
	viewport := image.Rect(0, 0, 200, 200)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, transform, nil, 200, 200,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// Object-relative region: (17.5,23) through (32.5,29).
	// Transforming all four corners yields device bounds [56.25,90.75] x
	// [75.75,101.25], which must be rounded outward.
	want := image.Rect(56, 75, 91, 102)
	if got != want {
		t.Fatalf("transformed objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

func TestSVGFilterPrimitiveObjectBoundingBoxUsesRotation(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "10", "y": "20", "width": "30", "height": "15"},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
	}
	primitive := &svgNode{
		name: "feImage",
		attrs: map[string]string{
			"x": "25%", "y": "20%", "width": "50%", "height": "40%",
		},
	}
	// A quarter-turn rotation around the device origin, followed by x translation.
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 0}
	viewport := image.Rect(0, 0, 200, 200)
	got, err := svgFilterPrimitiveRegion(
		viewport, viewport, viewport,
		target, filter, primitive, transform, nil, 200, 200,
	)
	if err != nil {
		t.Fatalf("svgFilterPrimitiveRegion() failed: %v", err)
	}
	// The object-relative rectangle is (17.5,23)-(32.5,29).
	// After rotation, its bounds are x=[71,77], y=[17.5,32.5].
	want := image.Rect(71, 17, 77, 33)
	if got != want {
		t.Fatalf("rotated objectBoundingBox primitive region = %v, want %v", got, want)
	}
}

// Source: filter_primitive_visibility_does_not_suppress_rendering_test.go
// SVG 2 Rendering Model §3.2.3 limits visibility's direct effect to graphics
// elements, text content elements, and the relevant text-child links. Filter
// primitive elements are not graphics elements: visibility:hidden/collapse
// must not remove a primitive from the filter primitive list.
func TestSVGFilterPrimitiveVisibilityHiddenDoesNotSuppressPrimitive(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" visibility="hidden"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red; visibility on a filter primitive does not suppress its filter operation", got)
	}
}

func TestSVGFilterPrimitiveInlineVisibilityCollapseDoesNotSuppressPrimitive(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" style="visibility: collapse"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 5 || got.G > 5 || got.B < 250 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque blue; inline visibility on a filter primitive does not suppress its filter operation", got)
	}
}
