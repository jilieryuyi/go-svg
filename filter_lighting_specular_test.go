package svg2image

import (
	"image/color"
	"bytes"
	"image"
	"math"
	"testing"
)

func TestSVGFilterSpecularLightingProducesPremultipliedHighlight(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 0.5, specularExponent: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#804020",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
	i := dst.PixOffset(1, 1)
	got := dst.Pix[i:i+4]
	// Straight highlight color is #402010 and alpha is its maximum channel
	// (64/255); stored RGB must be premultiplied by that alpha.
	if got[0] != 16 || got[1] != 8 || got[2] != 4 || got[3] != 64 {
		t.Fatalf("specular highlight = %v, want premultiplied [16 8 4 64]", got)
	}
}

func TestSVGFilterSpecularLightingExponentShapesHighlight(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	render := func(exponent float64) uint8 {
		dst := image.NewRGBA(src.Bounds())
		parameters := svgFilterLightingParameters{
			surfaceScale: 1, specularConstant: 1, specularExponent: exponent,
			kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
			light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 0}},
		}
		if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
		return dst.Pix[dst.PixOffset(1, 1)+3]
	}
	soft, sharp := render(1), render(8)
	if soft <= sharp { t.Fatalf("specular exponent did not sharpen highlight: exponent 1 alpha=%d, exponent 8 alpha=%d", soft, sharp) }
}

func TestSVGFilterSpecularLightingZeroConstantIsTransparent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 0, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
	for i := 3; i < len(dst.Pix); i += 4 {
		if dst.Pix[i] != 0 { t.Fatalf("zero-constant output alpha = %d, want 0", dst.Pix[i]) }
	}
}

func TestSVGFilterSpecularLightingRendersThroughFilterPipeline(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light">
			<feSpecularLighting surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="#804020">
				<feDistantLight azimuth="0" elevation="90"/>
			</feSpecularLighting>
		</filter></defs>
		<rect x="1" y="1" width="6" height="6" fill="#102030" filter="url(#light)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	got, err := Render(source, opts)
	if err != nil { t.Fatalf("Render specular-lighting filter: %v", err) }
	pixel := got.RGBAAt(4, 4)
	if pixel.R < 15 || pixel.R > 17 || pixel.G < 7 || pixel.G > 9 || pixel.B < 3 || pixel.B > 5 || pixel.A < 62 || pixel.A > 66 {
		t.Fatalf("specular-lit center pixel = %#v, want premultiplied approximately [16 8 4] at alpha 64", pixel)
	}
}

func TestSVGFilterSpecularLightingSupportsPointAndSpotSources(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	cases := []struct {
		name string
		light svgFilterLightSource
	}{
		{name: "point", light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1.5, "y": 1.5, "z": 10}}},
		{name: "spot", light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 1.5, "y": 1.5, "z": 10, "pointsAtX": 1.5, "pointsAtY": 1.5, "pointsAtZ": 0, "specularExponent": 1,
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			parameters := svgFilterLightingParameters{
				surfaceScale: 1, specularConstant: 1, specularExponent: 8,
				kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white", light: tc.light,
			}
			if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
			if alpha := dst.Pix[dst.PixOffset(1, 1)+3]; alpha == 0 {
				t.Fatal("center sample received no specular contribution")
			}
		})
	}
}

 
func TestSVGFilterSpecularLightingAppliesSpotLightLimitingCone(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 2.5, "y": 2.5, "z": 10,
			"pointsAtX": 2.5, "pointsAtY": 2.5, "pointsAtZ": 0,
			"specularExponent": 1, "limitingConeAngle": 2,
		}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	center := dst.Pix[dst.PixOffset(2, 2):]
	adjacent := dst.Pix[dst.PixOffset(3, 2):]
	if center[3] == 0 {
		t.Fatalf("on-axis specular spot sample = %v, want a highlight", center[:4])
	}
	if adjacent[3] != 0 {
		t.Fatalf("outside-cone specular spot sample = %v, want transparent output", adjacent[:4])
	}
}


func TestSVGFilterSpecularLightingUsesAlphaDerivedSurfaceHeightForPointLight(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 1, specularExponent: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		// The center surface is at z=1 because its alpha is fully opaque.
		// The light vector is therefore (1,0,1), not (1,0,2).
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{
			"x": 2.5, "y": 1.5, "z": 2,
		}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	halfZ := math.Sqrt((1 + 1/math.Sqrt2) / 2)
	wantAlpha := uint8(math.Round(halfZ * 255))
	wantPremultiplied := uint8(math.Round(halfZ * halfZ * 255))
	got := dst.Pix[dst.PixOffset(1, 1):]
	if delta := int(got[3]) - int(wantAlpha); delta < -1 || delta > 1 {
		t.Fatalf("point-lit specular alpha = %d, want %d from alpha-derived surface height", got[3], wantAlpha)
	}
	for channel := 0; channel < 3; channel++ {
		if delta := int(got[channel]) - int(wantPremultiplied); delta < -1 || delta > 1 {
			t.Fatalf("point-lit premultiplied channel %d = %d, want %d", channel, got[channel], wantPremultiplied)
		}
	}
}


func TestSVGFilterSpecularLightingRejectsSingularTransformBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix {
		dst.Pix[i] = 0x5a
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	singular := matrix{a: 1, b: 2, c: 2, d: 4}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, singular, "sRGB"); err == nil {
		t.Fatal("expected singular lighting transform to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x5a {
			t.Fatalf("destination byte %d changed to %d after transform validation failed", i, value)
		}
	}
}


func TestSVGFilterSpecularLightingRejectsInvalidSamplingBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix { dst.Pix[i] = 0x6b }
	parameters := svgFilterLightingParameters{
		surfaceScale: -1, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err == nil {
		t.Fatal("expected negative surfaceScale to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x6b { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
	}
}

func TestSVGFilterSpecularLightingRejectsInvalidSpotlightBeforeMutatingOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(src.Bounds())
	for i := range dst.Pix { dst.Pix[i] = 0x6b }
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
		light: svgFilterLightSource{kind: "feSpotLight", values: map[string]float64{
			"x": 0, "y": 0, "z": 10, "pointsAtX": 0, "pointsAtY": 0, "pointsAtZ": 0,
			"specularExponent": 0,
		}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err == nil {
		t.Fatal("expected invalid spotlight exponent to be rejected")
	}
	for i, value := range dst.Pix {
		if value != 0x6b { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
	}
}


func TestSVGFilterSpecularLightingRejectsNonFiniteValuesBeforeMutatingOutput(t *testing.T) {
	cases := []struct {
		name string
		parameters svgFilterLightingParameters
	}{
		{name: "specular constant", parameters: svgFilterLightingParameters{
			surfaceScale: 1, specularConstant: math.NaN(), specularExponent: 8, kernelUnitX: 1, kernelUnitY: 1,
			lightingColor: "white", light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
		}},
		{name: "specular exponent", parameters: svgFilterLightingParameters{
			surfaceScale: 1, specularConstant: 1, specularExponent: math.Inf(1), kernelUnitX: 1, kernelUnitY: 1,
			lightingColor: "white", light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
		}},
		{name: "point-light coordinate", parameters: svgFilterLightingParameters{
			surfaceScale: 1, specularConstant: 1, specularExponent: 8, kernelUnitX: 1, kernelUnitY: 1,
			lightingColor: "white", light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1, "y": 1, "z": math.Inf(1)}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, 2, 2))
			dst := image.NewRGBA(src.Bounds())
			for i := range dst.Pix { dst.Pix[i] = 0x73 }
			if err := renderSVGFilterSpecularLighting(dst, src, tc.parameters, identity(), "sRGB"); err == nil {
				t.Fatal("expected invalid lighting value to be rejected")
			}
			for i, value := range dst.Pix {
				if value != 0x73 { t.Fatalf("destination byte %d changed to %d after preflight failure", i, value) }
			}
		})
	}
}


func TestSVGFilterSpecularLightingSnapshotsAliasedSource(t *testing.T) {
	inPlace := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			i := inPlace.PixOffset(x, y)
			inPlace.Pix[i], inPlace.Pix[i+1], inPlace.Pix[i+2] = 30, byte(x*17), byte(y*19)
			inPlace.Pix[i+3] = byte(35 + x*27 + y*13)
		}
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 2, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#e0a060",
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 2.5, "y": 2.5, "z": 12}},
	}
	referenceSource := cloneSVGFilterLightingSource(inPlace)
	want := image.NewRGBA(inPlace.Bounds())
	if err := renderSVGFilterSpecularLighting(want, referenceSource, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	if err := renderSVGFilterSpecularLighting(inPlace, inPlace, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	for i, value := range want.Pix {
		if inPlace.Pix[i] != value {
			t.Fatalf("in-place output byte %d = %d, want independent-source result %d", i, inPlace.Pix[i], value)
		}
	}
}


func TestSVGFilterSpecularLightingHandlesOverlappingSubImages(t *testing.T) {
	backing := image.NewRGBA(image.Rect(0, 0, 8, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			i := backing.PixOffset(x, y)
			backing.Pix[i], backing.Pix[i+1], backing.Pix[i+2] = 70, byte(x*13), byte(y*15)
			backing.Pix[i+3] = byte(30 + x*17 + y*11)
		}
	}
	source := backing.SubImage(image.Rect(0, 0, 6, 5)).(*image.RGBA)
	destination := backing.SubImage(image.Rect(2, 0, 8, 5)).(*image.RGBA)
	parameters := svgFilterLightingParameters{
		surfaceScale: 2, specularConstant: 1, specularExponent: 8,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#e0a060",
		light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 3, "y": 2.5, "z": 12}},
	}
	referenceSource := cloneSVGFilterLightingSource(source)
	want := image.NewRGBA(destination.Bounds())
	if err := renderSVGFilterSpecularLighting(want, referenceSource, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	if err := renderSVGFilterSpecularLighting(destination, source, parameters, identity(), "sRGB"); err != nil {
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


func TestSVGFilterSpecularLightingClampsAfterMultiplyingLightColor(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	dst := image.NewRGBA(src.Bounds())
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 2, specularExponent: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#804020",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 90}},
	}
	if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	got := dst.Pix[dst.PixOffset(1, 1):]
	// The straight highlight is #804020 with alpha 128. The stored pixel
	// is premultiplied by that alpha.
	want := []uint8{64, 32, 16, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("specular output channel %d = %d, want %d (pixel %v)", channel, got[channel], want[channel], got[:4])
		}
	}
}


func TestSVGFilterSpecularLightingLinearRGBUsesLinearLightColor(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 0.5, specularExponent: 1,
		kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#808080",
		light: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 0}},
	}
	srgb := image.NewRGBA(src.Bounds())
	if err := renderSVGFilterSpecularLighting(srgb, src, parameters, identity(), "sRGB"); err != nil {
		t.Fatal(err)
	}
	linear := image.NewRGBA(src.Bounds())
	if err := renderSVGFilterSpecularLighting(linear, src, parameters, identity(), "linearRGB"); err != nil {
		t.Fatal(err)
	}
	si, li := srgb.PixOffset(1, 1), linear.PixOffset(1, 1)
	// N·H = 1/sqrt(2), so the straight highlight is 0.5/sqrt(2)
	// times the lighting-color channel. In linearRGB, encode that result
	// back to sRGB only after the lighting equation has been evaluated.
	if srgb.Pix[si+3] < 44 || srgb.Pix[si+3] > 46 {
		t.Fatalf("sRGB specular alpha = %d, want approximately 45", srgb.Pix[si+3])
	}
	if linear.Pix[li+3] < 77 || linear.Pix[li+3] > 79 {
		t.Fatalf("linearRGB specular alpha = %d, want approximately 78", linear.Pix[li+3])
	}
	if linear.Pix[li+3] <= srgb.Pix[si+3] {
		t.Fatalf("linearRGB specular alpha %d should exceed sRGB alpha %d", linear.Pix[li+3], srgb.Pix[si+3])
	}
	wantPremultiplied := uint8((uint16(linear.Pix[li+3])*uint16(linear.Pix[li+3]) + 127) / 255)
	if delta := int(linear.Pix[li]) - int(wantPremultiplied); delta < -1 || delta > 1 {
		t.Fatalf("linearRGB premultiplied channel = %d, want approximately %d for alpha %d", linear.Pix[li], wantPremultiplied, linear.Pix[li+3])
	}
}


func TestSVGFilterSpecularPointLightHasNoDistanceAttenuation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 { src.Pix[i] = 255 }
	render := func(z float64) []byte {
		dst := image.NewRGBA(src.Bounds())
		parameters := svgFilterLightingParameters{
			surfaceScale: 1, specularConstant: 1, specularExponent: 8,
			kernelUnitX: 1, kernelUnitY: 1, lightingColor: "white",
			light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{"x": 1.5, "y": 1.5, "z": z}},
		}
		if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB"); err != nil { t.Fatal(err) }
		i := dst.PixOffset(1, 1)
		return append([]byte(nil), dst.Pix[i:i+4]...)
	}
	near, far := render(10), render(20)
	if string(near) != string(far) {
		t.Fatalf("point-light specular output changed with distance along the same ray: near=%v far=%v", near, far)
	}
}


func TestSVGFilterSpecularLightingTransformsPointAndSpotCoordinates(t *testing.T) {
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
					surfaceScale: 1, specularConstant: 1, specularExponent: 8,
					kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#d0b080", light: light,
				}
				if err := renderSVGFilterSpecularLighting(dst, src, parameters, transform, "sRGB"); err != nil { t.Fatal(err) }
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


func TestSVGFilterSpecularLightingUsesAnalyticAffineDistantHalfVector(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	parameters := svgFilterLightingParameters{
		surfaceScale: 1, specularConstant: 1, specularExponent: 4,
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
	direction := svgFilterVector3{
		x: linear.a*userDirection.x + linear.c*userDirection.y,
		y: linear.b*userDirection.x + linear.d*userDirection.y,
		z: userDirection.z,
	}
	direction, ok := direction.normalized()
	if !ok {
		t.Fatal("invalid expected transformed DistantLight direction")
	}
	half, ok := (svgFilterVector3{x: direction.x, y: direction.y, z: direction.z + 1}).normalized()
	if !ok {
		t.Fatal("invalid expected specular half vector")
	}
	highlight := math.Pow(math.Max(0, half.z), parameters.specularExponent)
	wantAlpha := uint8(math.Round(highlight * 255))
	wantPremultiplied := uint8(math.Round(highlight * highlight * 255))

	first := image.NewRGBA(src.Bounds())
	second := image.NewRGBA(src.Bounds())
	withTranslation := linear
	withTranslation.e, withTranslation.f = -1e6, 1e6
	if err := renderSVGFilterSpecularLighting(first, src, parameters, linear, "sRGB"); err != nil {
		t.Fatalf("render affine specular DistantLight: %v", err)
	}
	if err := renderSVGFilterSpecularLighting(second, src, parameters, withTranslation, "sRGB"); err != nil {
		t.Fatalf("render translated affine specular DistantLight: %v", err)
	}

	center := first.PixOffset(1, 1)
	got := first.Pix[center : center+4]
	if got[3] != wantAlpha || got[0] != wantPremultiplied || got[1] != wantPremultiplied || got[2] != wantPremultiplied {
		t.Fatalf("specular affine pixel = %v, want premultiplied [%d %d %d %d] from analytic half vector", got, wantPremultiplied, wantPremultiplied, wantPremultiplied, wantAlpha)
	}
	if !bytes.Equal(first.Pix, second.Pix) {
		t.Fatal("affine translation changed specular DistantLight output")
	}
}


func TestSVGFilterSpecularLightingLinearRGBColorSpaceAcrossAllLightSources(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	lights := []struct {
		name string
		source svgFilterLightSource
	}{
		{name: "distant", source: svgFilterLightSource{kind: "feDistantLight", values: map[string]float64{"azimuth": 0, "elevation": 0}}},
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
				surfaceScale: 1, specularConstant: 0.5, specularExponent: 1,
				kernelUnitX: 1, kernelUnitY: 1, lightingColor: "#808080",
				light: light.source,
			}
			render := func(colorSpace string) []byte {
				t.Helper()
				dst := image.NewRGBA(src.Bounds())
				if err := renderSVGFilterSpecularLighting(dst, src, parameters, identity(), colorSpace); err != nil {
					t.Fatalf("render %s: %v", colorSpace, err)
				}
				i := dst.PixOffset(1, 1)
				return append([]byte(nil), dst.Pix[i:i+4]...)
			}
			srgb := render("sRGB")
			linear := render("linearRGB")
			if srgb[3] == 0 || linear[3] == 0 {
				t.Fatalf("expected visible specular output in both spaces; sRGB=%v linearRGB=%v", srgb, linear)
			}
			if linear[3] <= srgb[3] {
				t.Fatalf("linearRGB alpha %d should exceed sRGB alpha %d for this mid-gray light color", linear[3], srgb[3])
			}
			for _, pixel := range [][]byte{srgb, linear} {
				if pixel[0] > pixel[3] || pixel[1] > pixel[3] || pixel[2] > pixel[3] {
					t.Fatalf("specular output is not premultiplied: %v", pixel)
				}
			}
		})
	}
}


func TestSVGFilterSpecularLightingPipelineInputAndColorSpaceMatrix(t *testing.T) {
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
						<feSpecularLighting in="` + input + `" surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="#808080">` + light.markup + `</feSpecularLighting>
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

func TestSVGFilterSpecularLightingUsesNonUniformAlphaHeightThroughFilterPipeline(t *testing.T) {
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
					<feSpecularLighting in="SourceGraphic" surfaceScale="2" specularConstant="1" specularExponent="4" lighting-color="white">` + light.markup + `</feSpecularLighting>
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

func TestSVGFilterSpecularLightingHonorsPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
			<feSpecularLighting x="2" y="2" width="3" height="3" surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>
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
