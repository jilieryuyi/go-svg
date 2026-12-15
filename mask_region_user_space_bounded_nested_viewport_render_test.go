package svg2image

import (
	"bytes"
	"fmt"
	"testing"
)

func TestSVGBoundedMaskSurfaceWithRotatedSkewedTargetAndNestedViewport(t *testing.T) {
	parent, err := parseTransformList("translate(18 8) rotate(17)")
	if err != nil { t.Fatal(err) }
	child, err := parseTransformList("skewX(11)")
	if err != nil { t.Fatal(err) }
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil { t.Fatal(err) }
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)
	defs := `<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="14" height="9" maskContentUnits="userSpaceOnUse">
		<svg x="-2" y="-2" width="18" height="13" viewBox="0 0 18 13" opacity="0.8">
			<rect x="-20" y="-20" width="60" height="60" fill="white"/>
		</svg>
	</mask></defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">` + defs +
		`<g transform="translate(18 8) rotate(17)"><rect width="14" height="9" transform="skewX(11)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">` + defs +
		`<rect width="14" height="9" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	gotNested, err := Render(nested, opts)
	if err != nil { t.Fatalf("Render nested rotated/skewed bounded mask: %v", err) }
	gotFlat, err := Render(flat, opts)
	if err != nil { t.Fatalf("Render composed-matrix bounded mask: %v", err) }
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested rotation/skew with nested SVG mask viewport differs from equivalent composed matrix")
	}
}
