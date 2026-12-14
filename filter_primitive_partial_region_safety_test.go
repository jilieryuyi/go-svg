package svg2image

import (
	"errors"
	"image"
	"testing"
)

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
