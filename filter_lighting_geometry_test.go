package svg2image

import (
	"image"
	"math"
	"testing"
)

func setLightingAlpha(src *image.RGBA, x, y int, alpha uint8) {
	offset := src.PixOffset(x, y)
	src.Pix[offset+3] = alpha
}

func TestSVGFilterAlphaHeightAndSurfaceNormal(t *testing.T) {
	flat := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(flat, x, y, 255)
		}
	}
	height := svgFilterAlphaHeight(flat, 2, 2, 4)
	if height != 4 {
		t.Fatalf("alpha height = %v, want 4", height)
	}
	normal, err := svgFilterSurfaceNormal(flat, 2, 2, 4, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(normal.x) > 1e-12 || math.Abs(normal.y) > 1e-12 || math.Abs(normal.z-1) > 1e-12 {
		t.Fatalf("flat surface normal = %+v, want (0,0,1)", normal)
	}

	ramp := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(ramp, x, y, uint8(x*50))
		}
	}
	slope, err := svgFilterSurfaceNormal(ramp, 2, 2, 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if slope.x >= 0 || slope.z <= 0 {
		t.Fatalf("increasing alpha ramp normal = %+v, want negative x and positive z", slope)
	}
	if math.Abs(slope.length()-1) > 1e-12 {
		t.Fatalf("surface normal length = %v, want 1", slope.length())
	}
}

func TestSVGFilterSurfaceNormalRejectsInvalidParameters(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	tests := []struct {
		name string
		x, y int
		scale, kx, ky float64
	}{
		{"negative scale", 0, 0, -1, 1, 1},
		{"zero kernel x", 0, 0, 1, 0, 1},
		{"non-finite kernel y", 0, 0, 1, 1, math.Inf(1)},
		{"outside sample", 2, 0, 1, 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := svgFilterSurfaceNormal(src, test.x, test.y, test.scale, test.kx, test.ky); err == nil {
				t.Fatal("expected invalid normal parameters to be rejected")
			}
		})
	}
}

func TestSVGFilterLightDirectionVectors(t *testing.T) {
	distant, err := svgFilterDistantLightDirection(0, 90)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(distant.x) > 1e-12 || math.Abs(distant.y) > 1e-12 || math.Abs(distant.z-1) > 1e-12 {
		t.Fatalf("zenith direction = %+v, want (0,0,1)", distant)
	}

	point, distance, ok := svgFilterPointLightDirection(svgFilterVector3{x: 0, y: 0, z: 10}, svgFilterVector3{x: 0, y: 0, z: 2})
	if !ok || distance != 8 || math.Abs(point.z-1) > 1e-12 {
		t.Fatalf("point-light direction = %+v, distance=%v, ok=%v", point, distance, ok)
	}
	if _, _, ok := svgFilterPointLightDirection(svgFilterVector3{}, svgFilterVector3{}); ok {
		t.Fatal("coincident point light and surface must not produce a direction")
	}
}

func TestSVGFilterSpotLightAngularFactor(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	inside := svgFilterVector3{x: 0, y: 0, z: 0}
	angle := 30.0
	factor, err := svgFilterSpotLightFactor(light, target, inside, 2, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(factor-1) > 1e-12 {
		t.Fatalf("on-axis spot factor = %v, want 1", factor)
	}
	outside := svgFilterVector3{x: 10, y: 0, z: 0}
	factor, err = svgFilterSpotLightFactor(light, target, outside, 2, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if factor != 0 {
		t.Fatalf("outside-cone spot factor = %v, want 0", factor)
	}
}
