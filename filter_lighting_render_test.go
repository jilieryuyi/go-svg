package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterDiffuseLightingFlatSurfaceProducesOpaqueLightColor(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			i := src.PixOffset(x, y)
			// RGB is deliberately unrelated to the expected light color:
			// only alpha is the SVG lighting height field.
			src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = 12, 80, 190, 255
		}
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1,
		lightingColor: "#ff8040",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	i := dst.PixOffset(1, 1)
	if got := dst.Pix[i : i+4]; got[0] != 255 || got[1] != 128 || got[2] != 64 || got[3] != 255 {
		t.Fatalf("flat surface output = %v, want [255 128 64 255]", got)
	}
}

func TestSVGFilterDiffuseLightingBackFacingSurfaceIsOpaqueBlack(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": -90}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			i := dst.PixOffset(x, y)
			if got := dst.Pix[i : i+4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 255 {
				t.Fatalf("back-facing pixel (%d,%d) = %v, want opaque black", x, y, got)
			}
		}
	}
}

func TestSVGFilterDiffuseLightingUsesPointLight(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1.5, "y": 1.5, "z": 10}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	i := dst.PixOffset(1, 1)
	if dst.Pix[i+3] != 255 || dst.Pix[i] == 0 {
		t.Fatalf("point-lit center pixel = %v, want an opaque illuminated pixel", dst.Pix[i:i+4])
	}
}

func TestSVGFilterDiffuseLightingRendersThroughFilterPipeline(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light">
			<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="#ff8040">
				<feDistantLight azimuth="0" elevation="90"/>
			</feDiffuseLighting>
		</filter></defs>
		<rect x="1" y="1" width="6" height="6" fill="#102030" filter="url(#light)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	got, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render diffuse-lighting filter: %v", err)
	}
	pixel := got.RGBAAt(4, 4)
	if pixel.R != 255 || pixel.G < 126 || pixel.G > 130 || pixel.B < 62 || pixel.B > 66 || pixel.A != 255 {
		t.Fatalf("diffuse-lit center pixel = %#v, want opaque #ff8040", pixel)
	}
}

func TestSVGFilterDiffuseLightingSpotLightAndLinearRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 0.5,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#808080",
		light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 1.5, "y": 1.5, "z": 10,
			"pointsAtX": 1.5, "pointsAtY": 1.5, "pointsAtZ": 0,
			"specularExponent": 1,
		}},
	}
	srgb := image.NewRGBA(src.Bounds())
	if err := renderSVGFilterDiffuseLighting(srgb, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	linear := image.NewRGBA(src.Bounds())
	if err := renderSVGFilterDiffuseLighting(linear, src, parameters, identity(), "linearRGB"); err != nil {
		t.Fatal(err)
	}
	si, li := srgb.PixOffset(1, 1), linear.PixOffset(1, 1)
	if srgb.Pix[si+3] != 255 || srgb.Pix[si] < 63 || srgb.Pix[si] > 65 {
		t.Fatalf("sRGB spot-light red = %d (alpha %d), want approximately 64/255", srgb.Pix[si], srgb.Pix[si+3])
	}
	if linear.Pix[li+3] != 255 || linear.Pix[li] < 91 || linear.Pix[li] > 95 {
		t.Fatalf("linearRGB spot-light red = %d (alpha %d), want approximately 93/255", linear.Pix[li], linear.Pix[li+3])
	}
}
