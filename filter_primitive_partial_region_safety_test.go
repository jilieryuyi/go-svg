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
