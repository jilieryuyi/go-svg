package svg2image

import (
	"bytes"
	"fmt"
	"testing"
)

func TestSVGBoundedMaskFractionalRotatedClipFilterMatchesComposedTransform(t *testing.T) {
	parent, err := parseTransformList("translate(18 8) rotate(17)")
	if err != nil {
		t.Fatal(err)
	}
	child, err := parseTransformList("skewX(11)")
	if err != nil {
		t.Fatal(err)
	}
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil {
		t.Fatal(err)
	}
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)

	defs := `<defs>
		<clipPath id="clip" clipPathUnits="userSpaceOnUse">
			<rect x="1" y="1" width="11" height="7"/>
		</clipPath>
		<filter id="shift"><feOffset dx="0.75" dy="0.5"/></filter>
		<mask id="m" maskUnits="userSpaceOnUse" x="0.25" y="0.25"
			width="13.5" height="8.5" maskContentUnits="userSpaceOnUse" mask-type="alpha">
			<g clip-path="url(#clip)">
				<rect width="14" height="9" fill="white" filter="url(#shift)"/>
			</g>
		</mask>
	</defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="44">` + defs +
		`<g transform="translate(18 8) rotate(17)"><rect width="14" height="9" transform="skewX(11)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="44">` + defs +
		`<rect width="14" height="9" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 56, 44
	gotNested, err := Render(nested, opts)
	if err != nil {
		t.Fatalf("Render nested fractional bounded Mask: %v", err)
	}
	gotFlat, err := Render(flat, opts)
	if err != nil {
		t.Fatalf("Render composed-matrix fractional bounded Mask: %v", err)
	}
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested rotate/skew with fractional bounded Mask, ClipPath, and Filter differs from equivalent composed matrix")
	}

	partial, opaque := 0, 0
	for i := 3; i < len(gotNested.Pix); i += 4 {
		a := gotNested.Pix[i]
		if a > 0 && a < 255 {
			partial++
		}
		if a == 255 {
			opaque++
		}
	}
	if partial == 0 {
		t.Fatal("expected fractional transformed Mask edges to produce partial coverage")
	}
	if opaque == 0 {
		t.Fatal("expected clipped and filtered Mask content to retain opaque interior pixels")
	}
}
