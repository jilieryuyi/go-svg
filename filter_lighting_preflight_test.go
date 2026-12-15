package svg2image

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestSVGFilterLightingValidationRunsBeforeEmptyRegionSkip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" x="0" y="0" width="0" height="0">
			<feDiffuseLighting surfaceScale="-1"><fePointLight x="1"/></feDiffuseLighting>
		</filter></defs>
		<rect width="4" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	_, err := Render(src, opts)
	if err == nil || !strings.Contains(err.Error(), "surfaceScale") {
		t.Fatalf("Render error = %v, want lighting surfaceScale validation even for empty region", err)
	}
}


func TestSVGFilterLightingSnapshotUsesTemporarySurfaceBudget(t *testing.T) {
	for _, primitiveName := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveName, func(t *testing.T) {
			primitive := &svgNode{
				name: primitiveName,
				attrs: map[string]string{"lighting-color": "#ffffff"},
				children: []*svgNode{{
					name: "feDistantLight",
					attrs: map[string]string{"azimuth": "0", "elevation": "90"},
				}},
			}
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
				},
				children: []*svgNode{primitive},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			for i := range dst.Pix {
				dst.Pix[i] = byte(i*7 + 3)
			}
			before := append([]byte(nil), dst.Pix...)
			// SourceGraphic and the lighting output consume eight pixels.
			// The snapshot is a third surface and must be rejected.
			baseline := maxTemporarySurfacePixels - 8
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			err := applySVGFilter(
				dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{"lighting": filter},
				make(map[string]bool), make(map[string]bool), budget, "lighting",
			)
			if err != ErrTemporaryPixelLimit {
				t.Fatalf("applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("destination changed after lighting snapshot budget rejection")
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixel budget after failure = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter stack after failure = %v, want empty", budget.filterStack)
			}
		})
	}
}


func TestSVGFilterLightingSnapshotReleasesTemporarySurfaceBudget(t *testing.T) {
	for _, primitiveName := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveName, func(t *testing.T) {
			primitive := &svgNode{
				name: primitiveName,
				attrs: map[string]string{"lighting-color": "#ffffff"},
				children: []*svgNode{{
					name: "feDistantLight",
					attrs: map[string]string{"azimuth": "0", "elevation": "90"},
				}},
			}
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
				},
				children: []*svgNode{primitive},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			baseline := maxTemporarySurfacePixels - 12
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			if err := applySVGFilter(
				dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{"lighting": filter},
				make(map[string]bool), make(map[string]bool), budget, "lighting",
			); err != nil {
				t.Fatalf("applySVGFilter() = %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixel budget after success = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter stack after success = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatalf("lighting output = %#v, want visible output", got)
			}
		})
	}
}
