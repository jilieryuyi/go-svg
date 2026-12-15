package svg2image

import (
	"image/color"
	"bytes"
	"image"
	"math"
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

 
func TestSVGFilterDiffuseLightingUsesAlphaDerivedSurfaceHeightForPointLight(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		// At the center pixel the light vector is (1,0,1) only when
		// the surface point's alpha-derived z coordinate is included.
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{
			"x": 2.5, "y": 1.5, "z": 2,
		}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	got := dst.Pix[dst.PixOffset(1, 1)]
	want := uint8(math.Round(255 / math.Sqrt2))
	if delta := int(got) - int(want); delta < -1 || delta > 1 {
		t.Fatalf("point-lit center red = %d, want %d from 3D surface vector (1,0,1)", got, want)
	}
}

 
func TestSVGFilterDiffuseLightingAppliesSpotLightLimitingCone(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 2.5, "y": 2.5, "z": 10,
			"pointsAtX": 2.5, "pointsAtY": 2.5, "pointsAtZ": 0,
			"specularExponent": 1, "limitingConeAngle": 2,
		}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	center := dst.Pix[dst.PixOffset(2, 2):]
	adjacent := dst.Pix[dst.PixOffset(3, 2):]
	if center[0] == 0 || center[3] != 255 {
		t.Fatalf("on-axis spot sample = %v, want opaque illumination", center[:4])
	}
	if adjacent[0] != 0 || adjacent[1] != 0 || adjacent[2] != 0 || adjacent[3] != 255 {
		t.Fatalf("outside-cone spot sample = %v, want opaque black", adjacent[:4])
	}
}


func TestSVGFilterDiffuseLightingRejectsSingularTransformBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix {
		dst.Pix[i] = 0x5a
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	singular := matrix{a: 1, b: 2, c: 2, d: 4}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, singular, "sRGB"); err == nil {
		t.Fatal("expected singular lighting transform to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x5a {
			t.Fatalf("destination byte %d changed to %d after transform validation failed", i, value)
		}
	}
}


func TestSVGFilterDiffuseLightingRejectsInvalidSamplingBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix { dst.Pix[i] = 0x6b }
	parameters := svgFilterLightingParameters{
		surfaceScale: -1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err == nil {
		t.Fatal("expected negative surfaceScale to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x6b { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
	}
}

func TestSVGFilterDiffuseLightingRejectsInvalidSpotlightBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix { dst.Pix[i] = 0x6b }
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 0, "y": 0, "z": 10, "pointsAtX": 0, "pointsAtY": 0, "pointsAtZ": 0,
			"specularExponent": 0,
		}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err == nil {
		t.Fatal("expected invalid spotlight exponent to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x6b { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
	}
}


func TestSVGFilterDiffuseLightingRejectsNonFiniteValuesBeforeMutatingOutput(t *testing.T) {
	cases := []struct {
		name string
		parameters svgFilterLightingParameters
	}{
		{name: "diffuse constant", parameters: svgFilterLightingParameters{
			surfaceScale: 1, diffuseConstant: math.NaN(), kernelUnitX: 1, kernelUnitY: 1,
			lightingColor: "white", light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
		}},
		{name: "point-light coordinate", parameters: svgFilterLightingParameters{
			surfaceScale: 1, diffuseConstant: 1, kernelUnitX: 1, kernelUnitY: 1,
			lightingColor: "white", light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": math.NaN(), "y": 1, "z": 10}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, 2, 2))
			dst := image.NewRGBA(src.Bounds())
			for i := range dst.Pix { dst.Pix[i] = 0x73 }
			if err := renderSVGFilterDiffuseLighting(dst, src, tc.parameters, identity(), "sRGB"); err == nil {
				t.Fatal("expected invalid lighting value to be rejected")
			}
			for i, value := range dst.Pix {
				if value != 0x73 { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
			}
		})
	}
}


func TestSVGFilterDiffuseLightingSnapshotsAliasedSource(t *testing.T) {
	inPlace := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			i := inPlace.PixOffset(x, y)
			inPlace.Pix[i], inPlace.Pix[i+1], inPlace.Pix[i+2] = byte(x*31), byte(y*29), 90
			inPlace.Pix[i+3] = byte(40 + x*25 + y*15)
		}
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 2, diffuseConstant: 1, kernelUnitX: 1, kernelUnitY: 1,
		lightingColor: "#d08040",
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 2.5, "y": 2.5, "z": 12}},
	}
	referenceSource := cloneSVGFilterLightingSource(inPlace)
	want := image.NewRGBA(inPlace.Bounds())
	if err := renderSVGFilterDiffuseLighting(want, referenceSource, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	if err := renderSVGFilterDiffuseLighting(inPlace, inPlace, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	for i, value := range want.Pix {
		if inPlace.Pix[i] != value {
			t.Fatalf("in-place output byte %d = %d, want independent-source result %d", i, inPlace.Pix[i], value)
		}
	}
}


func TestSVGFilterDiffuseLightingHandlesOverlappingSubImages(t *testing.T) {
	backing := image.NewRGBA(image.Rect(0, 0, 8, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			i := backing.PixOffset(x, y)
			backing.Pix[i], backing.Pix[i+1], backing.Pix[i+2] = byte(x*11), byte(y*17), 80
			backing.Pix[i+3] = byte(25 + x*19 + y*13)
		}
	}
	source := backing.SubImage(image.Rect(0, 0, 6, 5)).(*image.RGBA)
	destination := backing.SubImage(image.Rect(2, 0, 8, 5)).(*image.RGBA)
	parameters := svgFilterLightingParameters{
		surfaceScale: 2, diffuseConstant: 1, kernelUnitX: 1, kernelUnitY: 1,
		lightingColor: "#c08040",
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 3, "y": 2.5, "z": 12}},
	}
	referenceSource := cloneSVGFilterLightingSource(source)
	want := image.NewRGBA(destination.Bounds())
	if err := renderSVGFilterDiffuseLighting(want, referenceSource, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	if err := renderSVGFilterDiffuseLighting(destination, source, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	bounds := destination.Bounds().Intersect(source.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := destination.Pix[destination.PixOffset(x, y):]
			expected := want.Pix[want.PixOffset(x, y):]
			for channel := 0; channel < 4; channel++ {
				if got[channel] != expected[channel] {
					t.Fatalf("pixel (%d,%d) channel %d = %d, want %d", x, y, channel, got[channel], expected[channel])
				}
			}
		}
	}
}


func TestCloneSVGFilterLightingSourcePreservesNonZeroSubImageBounds(t *testing.T) {
	parent := image.NewRGBA(image.Rect(-5, 7, 3, 12))
	for y := parent.Bounds().Min.Y; y < parent.Bounds().Max.Y; y++ {
		for x := parent.Bounds().Min.X; x < parent.Bounds().Max.X; x++ {
			i := parent.PixOffset(x, y)
			parent.Pix[i], parent.Pix[i+1], parent.Pix[i+2], parent.Pix[i+3] = byte(x+9), byte(y*3), byte(x-y), byte((x+5)*(y-4))
		}
	}
	source := parent.SubImage(image.Rect(-3, 8, 2, 11)).(*image.RGBA)
	snapshot := cloneSVGFilterLightingSource(source)
	if got, want := snapshot.Bounds(), source.Bounds(); got != want {
		t.Fatalf("snapshot bounds = %v, want %v", got, want)
	}
	if snapshot.Stride != snapshot.Bounds().Dx()*4 {
		t.Fatalf("snapshot stride = %d, want compact stride %d", snapshot.Stride, snapshot.Bounds().Dx()*4)
	}
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			got := snapshot.Pix[snapshot.PixOffset(x, y):]
			want := source.Pix[source.PixOffset(x, y):]
			for channel := 0; channel < 4; channel++ {
				if got[channel] != want[channel] {
					t.Fatalf("pixel (%d,%d) channel %d = %d, want %d", x, y, channel, got[channel], want[channel])
				}
			}
		}
	}
}


func TestSVGFilterDiffuseLightingClampsAfterMultiplyingLightColor(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 2,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#808080",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	got := dst.Pix[dst.PixOffset(1, 1):]
	if got[0] != 255 || got[1] != 255 || got[2] != 255 || got[3] != 255 {
		t.Fatalf("diffuse output with diffuseConstant > 1 = %v, want saturated opaque white", got[:4])
	}
}


func TestSVGFilterDiffusePointLightHasNoDistanceAttenuation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	render := func(z float64) []byte {
		dst := image.NewRGBA(src.Bounds())
		parameters := svgFilterLightingParameters{
			surfaceScale: 1, diffuseConstant: 1,
			kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
			light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1.5, "y": 1.5, "z": z}},
		}
		if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
		i := dst.PixOffset(1, 1)
		return append([]byte(nil), dst.Pix[i:i+4]...)
	}
	near, far := render(10), render(20)
	if string(near) != string(far) {
		t.Fatalf("point-light output changed with distance along the same ray: near=%v far=%v", near, far)
	}
}


func TestSVGFilterDiffuseLightingTransformsPointAndSpotCoordinates(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	transform := matrix{a: 1.7, b: 0.4, c: -0.6, d: 1.3, e: 2.5, f: -1.25}
	lightX, lightY := transform.point(2.5, 2.5)
	targetX, targetY := transform.point(1.5, 2.0)
	cases := []struct {
		name string
		light svgFilterLightSource
		identityLight svgFilterLightSource
	}{
		{
			name: "point",
			light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 2.5, "y": 2.5, "z": 9}},
			identityLight: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": lightX, "y": lightY, "z": 9}},
		},
		{
			name: "spot",
			light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
				"x": 2.5, "y": 2.5, "z": 9, "pointsAtX": 1.5, "pointsAtY": 2.0, "pointsAtZ": 0,
				"specularExponent": 3, "limitingConeAngle": 80,
			}},
			identityLight: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
				"x": lightX, "y": lightY, "z": 9, "pointsAtX": targetX, "pointsAtY": targetY, "pointsAtZ": 0,
				"specularExponent": 3, "limitingConeAngle": 80,
			}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(light svgFilterLightSource, transform matrix) *image.RGBA {
				dst := image.NewRGBA(src.Bounds())
				parameters := svgFilterLightingParameters{
					surfaceScale: 1, diffuseConstant: 1, kernelUnitX: 1, kernelUnitY: 1,
					lightingColor: "#d0b080", light: light,
				}
				if err := renderSVGFilterDiffuseLighting(dst, src, parameters, transform, "sRGB"); err != nil { t.Fatal(err) }
				return dst
			}
			got, want := render(tc.light, transform), render(tc.identityLight, identity())
			// Compare the center pixel: its full Sobel support lies inside the
			// opaque fixture, so this assertion isolates light-coordinate
			// transformation from edge-normal sampling behavior.
			x, y := 2, 2
			gi, wi := got.PixOffset(x,y), want.PixOffset(x,y)
			for c := 0; c < 4; c++ {
				if got.Pix[gi+c] != want.Pix[wi+c] {
					t.Fatalf("center pixel channel %d = %d, want %d from equivalent device-space light", c,got.Pix[gi+c],want.Pix[wi+c])
				}
			}
		})
	}
}


func TestSVGFilterDiffuseLightingTransformsPointAndSpotCoordinatesAcrossAffineCases(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 7, 7))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	transforms := []struct {
		name string
		matrix matrix
	}{
		{name: "quarter-turn rotation", matrix: matrix{a: 0, b: 1, c: -1, d: 0, e: 7, f: 0}},
		{name: "reflection", matrix: matrix{a: -1, d: 1, e: 7, f: 0}},
		{name: "shear and non-uniform scale", matrix: matrix{a: 1.5, b: 0.25, c: 0.75, d: 2, e: -1, f: 0.5}},
	}
	for _, transformCase := range transforms {
		for _, kind := range []string{"fePointLight", "feSpotLight"} {
			t.Run(transformCase.name+"/"+kind, func(t *testing.T) {
				transform := transformCase.matrix
				lightX, lightY := transform.point(3.5, 3.5)
				targetX, targetY := transform.point(2.5, 2.5)
				values := map[string]float64{"x": 3.5, "y": 3.5, "z": 11}
				deviceValues := map[string]float64{"x": lightX, "y": lightY, "z": 11}
				if kind == "feSpotLight" {
					values["pointsAtX"], values["pointsAtY"], values["pointsAtZ"] = 2.5, 2.5, 1
					values["specularExponent"], values["limitingConeAngle"] = 4, 75
					deviceValues["pointsAtX"], deviceValues["pointsAtY"], deviceValues["pointsAtZ"] = targetX, targetY, 1
					deviceValues["specularExponent"], deviceValues["limitingConeAngle"] = 4, 75
				}
				render := func(lightValues map[string]float64, ctm matrix) *image.RGBA {
					dst := image.NewRGBA(src.Bounds())
					parameters := svgFilterLightingParameters{
						surfaceScale: 1, diffuseConstant: 1, kernelUnitX: 1, kernelUnitY: 1,
						lightingColor: "#d0b080",
						light: svgFilterLightSource{kind: kind, values: lightValues},
					}
					if err := renderSVGFilterDiffuseLighting(dst, src, parameters, ctm, "sRGB"); err != nil {
						t.Fatal(err)
					}
					return dst
				}
				got := render(values, transform)
				want := render(deviceValues, identity())
				center := image.Pt(3, 3)
				gi, wi := got.PixOffset(center.X, center.Y), want.PixOffset(center.X, center.Y)
				for channel := 0; channel < 4; channel++ {
					if got.Pix[gi+channel] != want.Pix[wi+channel] {
						t.Fatalf("center pixel channel %d = %d, want %d for equivalent device-space light", channel, got.Pix[gi+channel], want.Pix[wi+channel])
					}
				}
			})
		}
	}
}


func TestSVGFilterSpecularLightingTransformsPointAndSpotCoordinatesAcrossAffineCases(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 7, 7))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	transforms := []struct {
		name string
		matrix matrix
	}{
		{name: "quarter-turn rotation", matrix: matrix{a: 0, b: 1, c: -1, d: 0, e: 7, f: 0}},
		{name: "reflection", matrix: matrix{a: -1, d: 1, e: 7, f: 0}},
		{name: "shear and non-uniform scale", matrix: matrix{a: 1.5, b: 0.25, c: 0.75, d: 2, e: -1, f: 0.5}},
	}
	for _, transformCase := range transforms {
		for _, kind := range []string{"fePointLight", "feSpotLight"} {
			t.Run(transformCase.name+"/"+kind, func(t *testing.T) {
				transform := transformCase.matrix
				lightX, lightY := transform.point(3.5, 3.5)
				targetX, targetY := transform.point(2.5, 2.5)
				values := map[string]float64{"x": 3.5, "y": 3.5, "z": 11}
				deviceValues := map[string]float64{"x": lightX, "y": lightY, "z": 11}
				if kind == "feSpotLight" {
					values["pointsAtX"], values["pointsAtY"], values["pointsAtZ"] = 2.5, 2.5, 1
					values["specularExponent"], values["limitingConeAngle"] = 4, 75
					deviceValues["pointsAtX"], deviceValues["pointsAtY"], deviceValues["pointsAtZ"] = targetX, targetY, 1
					deviceValues["specularExponent"], deviceValues["limitingConeAngle"] = 4, 75
				}
				render := func(lightValues map[string]float64, ctm matrix) *image.RGBA {
					dst := image.NewRGBA(src.Bounds())
					parameters := svgFilterLightingParameters{
						surfaceScale: 1, specularConstant: 1, specularExponent: 8,
						kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#d0b080",
						light: svgFilterLightSource{kind: kind, values: lightValues},
					}
					if err := renderSVGFilterSpecularLighting(dst, src, parameters, ctm, "sRGB"); err != nil {
						t.Fatal(err)
					}
					return dst
				}
				got := render(values, transform)
				want := render(deviceValues, identity())
				center := image.Pt(3, 3)
				gi, wi := got.PixOffset(center.X, center.Y), want.PixOffset(center.X, center.Y)
				for channel := 0; channel < 4; channel++ {
					if got.Pix[gi+channel] != want.Pix[wi+channel] {
						t.Fatalf("center pixel channel %d = %d, want %d for equivalent device-space light", channel, got.Pix[gi+channel], want.Pix[wi+channel])
					}
				}
			})
		}
	}
}


func TestSVGFilterLightingUsesNonFlatHeightFieldWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-3, 5, 4, 12)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := src.PixOffset(x, y)
			src.Pix[i], src.Pix[i+1], src.Pix[i+2] = byte(20+x*7), byte(30+y*5), 90
			// A deterministic non-flat alpha field exercises Sobel gradients
			// rather than only the constant-normal flat-surface case.
			src.Pix[i+3] = byte(80 + (x-bounds.Min.X)*13 + (y-bounds.Min.Y)*9)
		}
	}
	transform := matrix{a: 0.8, b: 0.35, c: -0.2, d: 1.1, e: 2.75, f: -1.5}
	lightX, lightY := transform.point(0.5, 8.5)
	targetX, targetY := transform.point(-0.5, 7.5)
	for _, kind := range []string{"fePointLight", "feSpotLight"} {
		for _, specular := range []bool{false, true} {
			name := kind + "/diffuse"
			if specular {
				name = kind + "/specular"
			}
			t.Run(name, func(t *testing.T) {
				values := map[string]float64{"x": 0.5, "y": 8.5, "z": 13}
				deviceValues := map[string]float64{"x": lightX, "y": lightY, "z": 13}
				if kind == "feSpotLight" {
					values["pointsAtX"], values["pointsAtY"], values["pointsAtZ"] = -0.5, 7.5, 1
					deviceValues["pointsAtX"], deviceValues["pointsAtY"], deviceValues["pointsAtZ"] = targetX, targetY, 1
					values["specularExponent"], values["limitingConeAngle"] = 3, 80
					deviceValues["specularExponent"], deviceValues["limitingConeAngle"] = 3, 80
				}
				render := func(lightValues map[string]float64, ctm matrix) *image.RGBA {
					dst := image.NewRGBA(bounds)
					parameters := svgFilterLightingParameters{
						surfaceScale: 2, kernelUnitX: 1, kernelUnitY: 1,
						lightingColor: "#c08050",
						light: svgFilterLightSource{kind: kind, values: lightValues},
					}
					if specular {
						parameters.specularConstant, parameters.specularExponent = 0.8, 6
						if err := renderSVGFilterSpecularLighting(dst, src, parameters, ctm, "sRGB"); err != nil {
							t.Fatal(err)
						}
					} else {
						parameters.diffuseConstant = 0.9
						if err := renderSVGFilterDiffuseLighting(dst, src, parameters, ctm, "sRGB"); err != nil {
							t.Fatal(err)
						}
					}
					return dst
				}
				got, want := render(values, transform), render(deviceValues, identity())
				for _, point := range []image.Point{{0, 8}, {-1, 9}, {1, 7}} {
					gi, wi := got.PixOffset(point.X, point.Y), want.PixOffset(point.X, point.Y)
					for channel := 0; channel < 4; channel++ {
						if got.Pix[gi+channel] != want.Pix[wi+channel] {
							t.Fatalf("pixel %v channel %d = %d, want %d for equivalent device-space light", point, channel, got.Pix[gi+channel], want.Pix[wi+channel])
						}
					}
				}
			})
		}
	}
}


func TestSVGFilterLightingRendersWithinClippedDestinationBounds(t *testing.T) {
	bounds := image.Rect(-2, 4, 5, 11)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := src.PixOffset(x, y)
			src.Pix[i], src.Pix[i+1], src.Pix[i+2] = 40, 70, 100
			src.Pix[i+3] = byte(60 + (x-bounds.Min.X)*17 + (y-bounds.Min.Y)*11)
		}
	}
	clip := image.Rect(-1, 5, 3, 9)
	for _, kind := range []string{"fePointLight", "feSpotLight"} {
		for _, specular := range []bool{false, true} {
			name := kind + "/diffuse"
			if specular {
				name = kind + "/specular"
			}
			t.Run(name, func(t *testing.T) {
				values := map[string]float64{"x": 1, "y": 8, "z": 14}
				if kind == "feSpotLight" {
					values["pointsAtX"], values["pointsAtY"], values["pointsAtZ"] = -1, 7, 1
					values["specularExponent"], values["limitingConeAngle"] = 5, 90
				}
				parameters := svgFilterLightingParameters{
					surfaceScale: 1.5, kernelUnitX: 1, kernelUnitY: 1,
					lightingColor: "#a0c080",
					light: svgFilterLightSource{kind: kind, values: values},
				}
				if specular {
					parameters.specularConstant, parameters.specularExponent = 0.7, 9
				} else {
					parameters.diffuseConstant = 0.8
				}
				render := func(dst *image.RGBA) error {
					if specular {
						return renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB")
					}
					return renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB")
				}
				full := image.NewRGBA(bounds)
				if err := render(full); err != nil {
					t.Fatal(err)
				}
				backing := image.NewRGBA(image.Rect(-4, 2, 7, 13))
				for i := range backing.Pix {
					backing.Pix[i] = 0x5a
				}
				clipped := backing.SubImage(clip).(*image.RGBA)
				if err := render(clipped); err != nil {
					t.Fatal(err)
				}
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						got := backing.Pix[backing.PixOffset(x, y):]
						if image.Pt(x, y).In(clip) {
							want := full.Pix[full.PixOffset(x, y):]
							for channel := 0; channel < 4; channel++ {
								if got[channel] != want[channel] {
									t.Fatalf("clipped pixel (%d,%d) channel %d = %d, want %d", x, y, channel, got[channel], want[channel])
								}
							}
						} else {
							for channel := 0; channel < 4; channel++ {
								if got[channel] != 0x5a {
									t.Fatalf("pixel outside destination clip (%d,%d) channel %d was modified to %d", x, y, channel, got[channel])
								}
							}
						}
					}
				}
			})
		}
	}
}


func TestSVGFilterDiffuseLightingUsesAnalyticAffineDistantDirectionAndIgnoresTranslation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, diffuseConstant: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{
			"azimuth": 35, "elevation": 25,
		}},
	}

	azimuth := 35 * math.Pi / 180
	elevation := 25 * math.Pi / 180
	userDirection := svgFilterVector3{
		x: math.Cos(azimuth) * math.Cos(elevation),
		y: math.Sin(azimuth) * math.Cos(elevation),
		z: math.Sin(elevation),
	}
	linear := matrix{a: -1.25, b: 0.5, c: 0.75, d: 2}
	transformed := svgFilterVector3{
		x: linear.a*userDirection.x + linear.c*userDirection.y,
		y: linear.b*userDirection.x + linear.d*userDirection.y,
		z: userDirection.z,
	}
	length := transformed.length()
	if length == 0 {
		t.Fatal("invalid expected transformed direction")
	}
	wantRed := uint8(math.Round(255 * transformed.z / length))

	first := image.NewRGBA(src.Bounds())
	second := image.NewRGBA(src.Bounds())
	withTranslation := linear
	withTranslation.e, withTranslation.f = 1e6, -1e6
	if err := renderSVGFilterDiffuseLighting(first, src, parameters, linear, "sRGB"); err != nil {
		t.Fatalf("render affine distant light: %v", err)
	}
	if err := renderSVGFilterDiffuseLighting(second, src, parameters, withTranslation, "sRGB"); err != nil {
		t.Fatalf("render translated affine distant light: %v", err)
	}

	center := first.PixOffset(1, 1)
	if got := first.Pix[center : center+4]; got[0] != wantRed || got[1] != wantRed || got[2] != wantRed || got[3] != 255 {
		t.Fatalf("affine distant-light pixel = %v, want opaque gray %d from analytic transformed Z component", got, wantRed)
	}
	if !bytes.Equal(first.Pix, second.Pix) {
		t.Fatal("affine translation changed DistantLight output; translation must not affect a direction vector")
	}
}


func TestSVGFilterDiffuseLightingLinearRGBColorSpaceAcrossAllLightSources(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	lights := []struct {
		name string
		source svgFilterLightSource
	}{
		{name: "distant", source: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}}},
		{name: "point", source: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1.5, "y": 1.5, "z": 10}}},
		{name: "spot", source: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 1.5, "y": 1.5, "z": 10,
			"pointsAtX": 1.5, "pointsAtY": 1.5, "pointsAtZ": 0,
			"specularExponent": 1,
		}}},
	}
	for _, light := range lights {
		t.Run(light.name, func(t *testing.T) {
			parameters := svgFilterLightingParameters{
				surfaceScale: 1, diffuseConstant: 0.5,
				kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#808080",
				light: light.source,
			}
			render := func(colorSpace string) []byte {
				t.Helper()
				dst := image.NewRGBA(src.Bounds())
				if err := renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), colorSpace); err != nil {
					t.Fatalf("render %s: %v", colorSpace, err)
				}
				i := dst.PixOffset(1, 1)
				return append([]byte(nil), dst.Pix[i:i+4]...)
			}
			srgb := render("sRGB")
			linear := render("linearRGB")
			if srgb[3] != 255 || srgb[0] < 63 || srgb[0] > 65 {
				t.Fatalf("sRGB center pixel = %v, want opaque channel near 64", srgb)
			}
			if linear[3] != 255 || linear[0] < 91 || linear[0] > 95 {
				t.Fatalf("linearRGB center pixel = %v, want opaque encoded channel near 93", linear)
			}
			if linear[0] <= srgb[0] {
				t.Fatalf("linearRGB channel %d should exceed sRGB channel %d", linear[0], srgb[0])
			}
		})
	}
}


func TestSVGFilterDiffuseLightingPipelineInputAndColorSpaceMatrix(t *testing.T) {
	inputs := []string{"SourceGraphic", "SourceAlpha", "height-map"}
	lights := []struct {
		name string
		markup string
	}{
		{name: "distant", markup: `<feDistantLight azimuth="0" elevation="90"/>`},
		{name: "point", markup: `<fePointLight x="4" y="4" z="10"/>`},
		{name: "spot", markup: `<feSpotLight x="4" y="4" z="10" pointsAtX="4" pointsAtY="4" pointsAtZ="0" specularExponent="1"/>`},
	}
	for _, light := range lights {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			var reference []byte
			for _, input := range inputs {
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="light" color-interpolation-filters="` + colorSpace + `">
						<feFlood flood-color="white" flood-opacity="0.5" result="height-map"/>
						<feDiffuseLighting in="` + input + `" surfaceScale="1" diffuseConstant="1" lighting-color="#808080">` + light.markup + `</feDiffuseLighting>
					</filter></defs>
					<rect x="1" y="1" width="6" height="6" fill="white" fill-opacity="0.5" filter="url(#light)"/>
				</svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 8, 8
				got, err := Render(source, opts)
				if err != nil {
					t.Fatalf("Render %s/%s with %s: %v", light.name, colorSpace, input, err)
				}
				pixel := got.RGBAAt(4, 4)
				if pixel.A == 0 || (pixel.R == 0 && pixel.G == 0 && pixel.B == 0) {
					t.Fatalf("%s/%s with %s produced no visible lighting contribution: %#v", light.name, colorSpace, input, pixel)
				}
				current := []byte{pixel.R, pixel.G, pixel.B, pixel.A}
				if reference == nil {
					reference = current
				} else if !bytes.Equal(reference, current) {
					t.Fatalf("%s/%s input %s pixel %v differs from equivalent alpha-height input %v", light.name, colorSpace, input, current, reference)
				}
			}
		}
	}
}

func TestSVGFilterDiffuseLightingUsesNonUniformAlphaHeightThroughFilterPipeline(t *testing.T) {
	lights := []struct { name string; markup string }{
		{name: "distant", markup: `<feDistantLight azimuth="0" elevation="45"/>`},
		{name: "point", markup: `<fePointLight x="6" y="4" z="12"/>`},
		{name: "spot", markup: `<feSpotLight x="6" y="4" z="12" pointsAtX="6" pointsAtY="4" pointsAtZ="0" specularExponent="1" limitingConeAngle="90"/>`},
	}
	for _, light := range lights {
		t.Run(light.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs><linearGradient id="alpha-ramp" x1="0" y1="0" x2="1" y2="0">
					<stop offset="0" stop-color="white" stop-opacity="0.05"/><stop offset="1" stop-color="white" stop-opacity="1"/>
				</linearGradient><filter id="light" color-interpolation-filters="linearRGB">
					<feDiffuseLighting in="SourceGraphic" surfaceScale="2" diffuseConstant="1" lighting-color="white">` + light.markup + `</feDiffuseLighting>
				</filter></defs><rect x="0" y="0" width="12" height="8" fill="url(#alpha-ramp)" filter="url(#light)"/>
			</svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 12, 8
			got, err := Render(source, opts)
			if err != nil { t.Fatalf("Render non-uniform alpha height with %s: %v", light.name, err) }
			left, right := got.RGBAAt(2, 4), got.RGBAAt(9, 4)
			if left.A == 0 && right.A == 0 { t.Fatalf("%s produced no lighting output on the non-uniform alpha surface", light.name) }
			if left == right { t.Fatalf("%s output did not respond to the non-uniform alpha-derived surface normal: left=%#v right=%#v", light.name, left, right) }
		})
	}
}

func TestSVGFilterDiffuseLightingHonorsPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
			<feDiffuseLighting x="2" y="2" width="3" height="3" surfaceScale="1" diffuseConstant="1" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>
		</filter></defs><rect width="8" height="8" fill="black" filter="url(#light)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	got, err := Render(source, opts)
	if err != nil { t.Fatalf("Render lighting primitive subregion: %v", err) }
	inside := got.RGBAAt(3, 3)
	if inside.A == 0 || (inside.R == 0 && inside.G == 0 && inside.B == 0) { t.Fatalf("inside primitive subregion = %#v, want visible lighting", inside) }
	for _, point := range []struct{x,y int}{{1,1},{6,3},{3,6}} {
		pixel := got.RGBAAt(point.x, point.y)
		if pixel != (color.RGBA{}) { t.Fatalf("pixel outside lighting subregion at (%d,%d) = %#v, want transparent", point.x, point.y, pixel) }
	}
}
