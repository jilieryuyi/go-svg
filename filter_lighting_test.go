package svg2image

import (
	"bytes"
	"image"
	"math"
	"strings"
	"testing"
)

// Source: filter_lighting_affine_kernel_regression_test.go
// A planar alpha height field has a constant device-space gradient. Sampling
// it through rotated, sheared and non-uniformly scaled kernel vectors must
// recover that same gradient after the inverse-transpose conversion.
func TestSVGFilterSurfaceNormalFractionalKernelUnitsUnderComposedAffineTransform(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 21, 21))
	for y := 0; y < 21; y++ {
		for x := 0; x < 21; x++ {
			setLightingAlpha(src, x, y, uint8(5*x+3*y))
		}
	}

	want, ok := (svgFilterVector3{
		x: -4 * 5.0 / 255,
		y: -4 * 3.0 / 255,
		z: 1,
	}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected planar surface normal")
	}

	transforms := []struct {
		name string
		m    matrix
	}{
		{"rotation and non-uniform scale", matrix{a: 0, b: 2, c: -3, d: 0}},
		{"shear and non-uniform scale", matrix{a: 1.5, b: 0.4, c: 0.7, d: 2}},
		{"reflection and shear", matrix{a: -1.2, b: 0.3, c: 0.5, d: 1.7}},
	}
	for _, test := range transforms {
		t.Run(test.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(
				src, 10, 10, 2, 0.75, 1.4, test.m,
			)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-10 ||
				math.Abs(got.y-want.y) > 1e-10 ||
				math.Abs(got.z-want.z) > 1e-10 {
				t.Fatalf("normal = %+v, want affine-invariant planar normal %+v", got, want)
			}
		})
	}
}


// A planar field has the same analytic normal at every source position. The
// edge/corner stencil selection must therefore remain correct when the
// kernel axes are rotated or reflected, not only when the CTM is identity or
// a mild shear. Use offset image bounds to exercise PixOffset as well.
func TestSVGFilterSurfaceNormalAffineKernelsAtAllOffsetBoundaries(t *testing.T) {
	bounds := image.Rect(-5, 4, 16, 25)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 5.0, 3.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(alphaX*float64(x-bounds.Min.X)+alphaY*float64(y-bounds.Min.Y)))
		}
	}
	want, ok := (svgFilterVector3{
		x: -4 * alphaX / 255,
		y: -4 * alphaY / 255,
		z: 1,
	}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected planar surface normal")
	}

	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 5, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 14},
		{"interior", 5, 14},
		{"right", bounds.Max.X - 1, 14},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 5, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	transforms := []struct {
		name string
		m    matrix
	}{
		{"identity", identity()},
		{"quarter-turn", matrix{a: 0, b: 1, c: -1, d: 0}},
		{"horizontal-reflection", matrix{a: -1, d: 1}},
		{"vertical-reflection", matrix{a: 1, d: -1}},
		{"rotated-reflection", matrix{a: 0, b: 1, c: 1, d: 0}},
		{"30-degree-rotation", matrix{a: 0.8660254037844386, b: 0.5, c: -0.5, d: 0.8660254037844386}},
		{"45-degree-rotation", matrix{a: 0.7071067811865476, b: 0.7071067811865475, c: -0.7071067811865475, d: 0.7071067811865476}},
		{"rotated-anisotropic-scale", matrix{a: 1.7320508075688772, b: 1, c: -0.5, d: 0.8660254037844386}},
		{"rotated-reflection-anisotropic-scale", matrix{a: -1.7320508075688772, b: 1, c: 0.5, d: 0.8660254037844386}},
		{"shear", matrix{a: 1, b: 0.35, c: -0.2, d: 1}},
	}
	kernels := []struct {
		name string
		x, y float64
	}{
		{"fractional-isotropic", 0.5, 0.5},
		{"fractional-anisotropic", 0.5, 1.75},
		{"noninteger-anisotropic", 1.25, 2.5},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			for _, kernel := range kernels {
				t.Run(kernel.name, func(t *testing.T) {
					for _, position := range positions {
						t.Run(position.name, func(t *testing.T) {
							got, err := svgFilterSurfaceNormalForTransform(
								src, position.x, position.y, 2, kernel.x, kernel.y, transform.m,
							)
							if err != nil {
								t.Fatal(err)
							}
							if math.Abs(got.x-want.x) > 0.012 ||
								math.Abs(got.y-want.y) > 0.012 ||
								math.Abs(got.z-want.z) > 0.012 {
								t.Fatalf("normal at (%d,%d), kernelUnitLength=(%v,%v), transform=%+v: got %+v, want %+v",
									position.x, position.y, kernel.x, kernel.y, transform.m, got, want)
							}
						})
					}
				})
			}
		})
	}
}

// Source: filter_lighting_alpha_height_rgb_independence_render_test.go
func TestSVGFilterLightingSurfaceHeightDependsOnAlphaNotSourceRGB(t *testing.T) {
	bounds := image.Rect(-2, 3, 5, 10)
	withRGB := image.NewRGBA(bounds)
	withoutRGB := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := withRGB.PixOffset(x, y)
			alpha := uint8(35 + (x-bounds.Min.X)*19 + (y-bounds.Min.Y)*13)
			withRGB.Pix[i], withRGB.Pix[i+1], withRGB.Pix[i+2], withRGB.Pix[i+3] = uint8(x*31+17), uint8(y*23+9), uint8(x*y*7+101), alpha
			j := withoutRGB.PixOffset(x, y)
			withoutRGB.Pix[j], withoutRGB.Pix[j+1], withoutRGB.Pix[j+2], withoutRGB.Pix[j+3] = 0, 0, 0, alpha
		}
	}

	for _, specular := range []bool{false, true} {
		name := "diffuse"
		if specular {
			name = "specular"
		}
		t.Run(name, func(t *testing.T) {
			parameters := svgFilterLightingParameters{
				surfaceScale: 2.25, kernelUnitX: 0.75, kernelUnitY: 1.25,
				lightingColor: "#c08050",
				light: svgFilterLightSource{kind: "fePointLight", values: map[string]float64{
					"x": 1.5, "y": 7, "z": 13,
				}},
			}
			if specular {
				parameters.specularConstant, parameters.specularExponent = 0.85, 7
			} else {
				parameters.diffuseConstant = 0.9
			}
			render := func(src *image.RGBA) *image.RGBA {
				dst := image.NewRGBA(bounds)
				var err error
				if specular {
					err = renderSVGFilterSpecularLighting(dst, src, parameters, identity(), "sRGB")
				} else {
					err = renderSVGFilterDiffuseLighting(dst, src, parameters, identity(), "sRGB")
				}
				if err != nil {
					t.Fatalf("render %s lighting: %v", name, err)
				}
				return dst
			}
			got, want := render(withRGB), render(withoutRGB)
			for y := bounds.Min.Y + 1; y < bounds.Max.Y-1; y++ {
				for x := bounds.Min.X + 1; x < bounds.Max.X-1; x++ {
					gi, wi := got.PixOffset(x, y), want.PixOffset(x, y)
					for channel := 0; channel < 4; channel++ {
						if got.Pix[gi+channel] != want.Pix[wi+channel] {
							t.Fatalf("pixel (%d,%d) channel %d = %d with source RGB, want %d with identical alpha and zero RGB", x, y, channel, got.Pix[gi+channel], want.Pix[wi+channel])
						}
					}
				}
			}
		})
	}
}

// Source: filter_lighting_alpha_step_sheared_fractional_sampling_test.go
func TestSVGFilterLightingAlphaStepFractionalSamplesAcrossShearedBoundary(t *testing.T) {
	// A hand-authored vertical alpha step: the two columns on the left are
	// transparent and the two on the right are opaque. Both rows are equal,
	// making the independently calculated bilinear edge samples unambiguous.
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 2; x < 4; x++ {
			i := src.PixOffset(x, y)
			src.Pix[i+3] = 255
		}
	}

	// These are pixel-edge coordinates after mapping device-space sample
	// positions through the inverse of a shear. The mapped x coordinates
	// straddle the alpha discontinuity at the boundary between columns 1 and 2.
	// y is held at a pixel center so the expected values reduce to 1-D lerps.
	cases := []struct {
		name string
		x    float64
		want float64
	}{
		{name: "transparent side", x: 1.25, want: 0},
		{name: "quarter across step", x: 1.75, want: 0.5},
		{name: "middle of step", x: 2.0, want: 1},
		{name: "three quarters across step", x: 2.25, want: 1.5},
		{name: "opaque side", x: 2.75, want: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgFilterAlphaHeightAt(src, tc.x, 0.5, 2)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("height at sheared fractional sample (%v,0.5) = %.15f, want %.15f", tc.x, got, tc.want)
			}
		})
	}
}

// Source: filter_lighting_alpha_step_sheared_svg_render_test.go
func TestSVGFilterLightingAlphaStepUnderShearedTargetTransform(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="2.5" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="5"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="alpha-step-light" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<PRIMITIVE in="SourceGraphic" x="2" y="2" width="8" height="6" ` + lightingAttrs + `>
							<feDistantLight azimuth="35" elevation="55"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<g transform="matrix(1 0 0.35 1 0.25 0.5)" filter="url(#alpha-step-light)">
					<rect x="2" y="2" width="4" height="6" fill="black" opacity="0.25"/>
					<rect x="6" y="2" width="4" height="6" fill="black"/>
				</g>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with sheared SVG alpha step: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					p := img.RGBAAt(x, y)
					if p.A == 0 {
						continue
					}
					// The transformed group bounds are [2.95,12.35] x
					// [2.5,8.5]. Keep the assertion conservative at fractional edges.
					if x < 2 || x >= 13 || y < 2 || y >= 9 {
						t.Errorf("%s leaked beyond transformed alpha-step target at (%d,%d): %#v", primitiveTag, x, y, p)
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 255 {
						t.Errorf("diffuse output alpha at (%d,%d) = %d, want 255", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("specular output alpha at (%d,%d) = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
					seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
				}
			}
			if len(seen) < 2 {
				t.Fatalf("%s did not preserve distinct lighting responses across the source alpha step: %d colors", primitiveTag, len(seen))
			}
		})
	}
}

// Source: filter_lighting_background_affine_transform_render_test.go
// The enable-background rectangle is expressed in the transformed group's
// user coordinate system. Compare it with an equivalent local filter region;
// the group transform must affect both identically.
func TestSVGLightingBackgroundInputsHonorAffineTransformedEnableBackgroundRegion(t *testing.T) {
	transforms := []struct {
		name string
		value string
	}{
		{name: "translate", value: "translate(1.25 0.5)"},
		{name: "non-uniform-scale", value: "scale(0.75 1.25)"},
		{name: "rotate", value: "rotate(12 2 2)"},
		{name: "shear-and-translate", value: "matrix(0.9 0.2 -0.15 1.1 1.25 0.5)"},
	}
	for _, transform := range transforms {
		for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
				t.Run(transform.name+"/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
					lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
					if primitiveTag == "feDiffuseLighting" {
						lightingAttrs += ` diffuseConstant="1"`
					} else {
						lightingAttrs += ` specularConstant="1" specularExponent="6"`
					}
					render := func(useBackdrop bool) []byte {
						t.Helper()
						heightSource := `<feFlood flood-color="white" flood-opacity="0.5" x="-1.5" y="0.5" width="5.25" height="3.5" result="height-map"/>`
						scope := ""
						if useBackdrop {
							heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>`
							scope = `<g transform="` + transform.value + `" enable-background="new -1.5 0.5 5.25 3.5"><rect width="6" height="4" fill="#804020" opacity="0.5"/>`
						} else {
							scope = `<g transform="` + transform.value + `">`
						}
						filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">` + heightSource + `
							<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
						</filter>`
						svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + scope + `
							<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
						</g></svg>`
						svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
						img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
						if err != nil {
							t.Fatalf("Render affine-transformed enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
						}
						return append([]byte(nil), img.Pix...)
					}
					if got, want := render(true), render(false); !bytes.Equal(got, want) {
						t.Fatalf("Lighting from %s differs from equivalent transformed local height map", backdropInput)
					}
				})
			}
		}
	}
}

// Source: filter_lighting_background_alpha_explicit_scope_region_render_test.go
func TestSVGLightingBackgroundAlphaHonorsExplicitEnableBackgroundRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run(primitiveTag+"/"+backdropInput, func(t *testing.T) {
			lightingAttrs := `surfaceScale="3" lighting-color="#f0c080"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="8"`
			}
			render := func(useBackdrop bool) []byte {
				t.Helper()
				heightSource := `<feFlood flood-color="white" flood-opacity="0.5"
					x="2" y="1" width="4" height="3" result="height-map"/>`
				scope := ""
				if useBackdrop {
					heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic"
						operator="in" result="height-map"/>`
					scope = `<g enable-background="new 2 1 4 3">
						<rect width="8" height="5" fill="#804020" opacity="0.5"/>`
				}
				filter := `<filter id="lighting" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse"
					color-interpolation-filters="sRGB">` + heightSource + `
					<PRIMITIVE in="height-map" x="0" y="0" width="8" height="5" ` + lightingAttrs + `>
						<feDistantLight azimuth="25" elevation="40"/>
					</PRIMITIVE>
				</filter>`
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
					<defs>` + filter + `</defs>` + scope + `
					<rect width="8" height="5" fill="#204060" filter="url(#lighting)"/>
					` + func() string {
						if useBackdrop {
							return `</g>`
						}
						return ""
					}() + `
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 5})
				if err != nil {
					t.Fatalf("Render explicit enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
				}
				return append([]byte(nil), img.Pix...)
			}

			got := render(true)
			want := render(false)
			if !bytes.Equal(got, want) {
				t.Fatalf("Lighting from %s differs from an equivalent half-alpha height map clipped to the explicit enable-background region", backdropInput)
			}
			})
		}
	}
}

// Source: filter_lighting_background_fractional_negative_region_render_test.go
// Fractional and negative enable-background bounds are rasterized in the
// same user-space region as an equivalent explicit filter height map.
func TestSVGLightingBackgroundInputsHonorFractionalNegativeEnableBackgroundRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run(primitiveTag+"/"+backdropInput, func(t *testing.T) {
				lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="6"`
				}
				render := func(useBackdrop bool) []byte {
					t.Helper()
					heightSource := `<feFlood flood-color="white" flood-opacity="0.5" x="-1.5" y="0.5" width="5.25" height="3.5" result="height-map"/>`
					scope := ""
					if useBackdrop {
						heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>`
						scope = `<g enable-background="new -1.5 0.5 5.25 3.5"><rect width="6" height="4" fill="#804020" opacity="0.5"/>`
					}
					filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">` + heightSource + `
						<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
					</filter>`
					closeScope := ""
					if useBackdrop {
						closeScope = `</g>`
					}
					svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4"><defs>` + filter + `</defs>` + scope + `
						<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>` + closeScope + `
					</svg>`
					svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
					img, err := Render([]byte(svg), Options{Width: 6, Height: 4})
					if err != nil {
						t.Fatalf("Render fractional/negative enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
					}
					return append([]byte(nil), img.Pix...)
				}

				if got, want := render(true), render(false); !bytes.Equal(got, want) {
					t.Fatalf("Lighting from %s differs from equivalent height map clipped to fractional negative enable-background region", backdropInput)
				}
			})
		}
	}
}

// Source: filter_lighting_background_transform_order_scope_render_test.go
// SVG transform lists are order-sensitive. The list and matrix fixtures below
// encode the same affine transforms; nested groups additionally verify that
// the enable-background owner inherits the complete ancestor transform.
func TestSVGLightingBackgroundTransformListOrderAndNestedScopeComposition(t *testing.T) {
	cases := []struct {
		name string
		group string
	}{
		{
			name: "translate-then-scale",
			group: `<g transform="translate(1 0) scale(0.75 1.25)" enable-background="new -1.5 0.5 5.25 3.5">`,
		},
		{
			name: "scale-then-translate",
			group: `<g transform="scale(0.75 1.25) translate(1 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
		},
	}
	matrixGroups := []string{
		`<g transform="matrix(0.75 0 0 1.25 1 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
		`<g transform="matrix(0.75 0 0 1.25 0.75 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
	}
	for i, tc := range cases {
		for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
				t.Run(tc.name+"/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
					render := func(group, nestedPrefix, nestedSuffix string) []byte {
						t.Helper()
						lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
						if primitiveTag == "feDiffuseLighting" {
							lightingAttrs += ` diffuseConstant="1"`
						} else {
							lightingAttrs += ` specularConstant="1" specularExponent="6"`
						}
						filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>
							<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
						</filter>`
						svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + nestedPrefix + group + `
							<rect width="6" height="4" fill="#804020" opacity="0.5"/>
							<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
						` + nestedSuffix + `</g></svg>`
						svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
						img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
						if err != nil {
							t.Fatalf("Render transform-list Lighting fixture: %v", err)
						}
						return append([]byte(nil), img.Pix...)
					}
					got := render(tc.group, "", "")
					want := render(matrixGroups[i], "", "")
					if !bytes.Equal(got, want) {
						t.Fatalf("transform list output differs from its equivalent affine matrix for %s", backdropInput)
					}
				})
			}
		}
	}

	// The nested transform product translate(1,0) * scale(0.75,1.25)
	// is matrix(0.75,0,0,1.25,1,0) under SVG's transform-list rules.
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run("nested-scope/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
				render := func(nested bool) []byte {
					t.Helper()
					lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
					if primitiveTag == "feDiffuseLighting" {
						lightingAttrs += ` diffuseConstant="1"`
					} else {
						lightingAttrs += ` specularConstant="1" specularExponent="6"`
					}
					filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>
						<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
					</filter>`
					prefix, group, suffix := "", "", ""
					if nested {
						prefix = `<g transform="translate(1 0)">`
						group = `<g transform="scale(0.75 1.25)" enable-background="new -1.5 0.5 5.25 3.5">`
						suffix = `</g>`
					} else {
						group = `<g transform="matrix(0.75 0 0 1.25 1 0)" enable-background="new -1.5 0.5 5.25 3.5">`
					}
					svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + prefix + group + `
						<rect width="6" height="4" fill="#804020" opacity="0.5"/>
						<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
					</g>` + suffix + `</svg>`
					svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
					img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
					if err != nil {
						t.Fatalf("Render nested transformed Lighting scope: %v", err)
					}
					return append([]byte(nil), img.Pix...)
				}
				if got, want := render(true), render(false); !bytes.Equal(got, want) {
					t.Fatalf("nested transformed enable-background scope differs from equivalent flattened matrix for %s", backdropInput)
				}
			})
		}
	}
}

// Source: filter_lighting_builtin_inputs_render_test.go
func renderLightingBuiltinInput(t *testing.T, primitive, input, target string, background bool) []byte {
	t.Helper()
	lightingAttrs := `surfaceScale="2" lighting-color="#d08040"`
	if primitive == "feDiffuseLighting" {
		lightingAttrs += ` diffuseConstant="1"`
	} else {
		lightingAttrs += ` specularConstant="1" specularExponent="8"`
	}
	filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="10" color-interpolation-filters="linearRGB">
		<` + primitive + ` in="` + input + `" ` + lightingAttrs + `><feDistantLight azimuth="35" elevation="55"/></` + primitive + `>
	</filter>`
	prefix := ""
	if background {
		prefix = `<g enable-background="new"><rect x="1" y="1" width="8" height="6" fill="white" opacity="0.65"/>`
	}
	suffix := ""
	if background {
		suffix = `</g>`
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>` + filter + `</defs>` + prefix + target + suffix + `
	</svg>`
	img, err := Render([]byte(svg), Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render %s with %s: %v", primitive, input, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGLightingBuiltinInputAlphaEquivalence(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			cases := []struct {
				name string
				a, b string
				target string
				background bool
			}{
				{name: "SourceGraphic and SourceAlpha", a: "SourceGraphic", b: "SourceAlpha", target: `<rect x="2" y="2" width="5" height="4" fill="white" opacity="0.7" filter="url(#lighting)"/>`},
				{name: "BackgroundImage and BackgroundAlpha", a: "BackgroundImage", b: "BackgroundAlpha", target: `<rect x="2" y="2" width="5" height="4" fill="black" filter="url(#lighting)"/>`, background: true},
				{name: "FillPaint and SourceGraphic", a: "FillPaint", b: "SourceGraphic", target: `<rect x="2" y="2" width="5" height="4" fill="white" stroke="none" filter="url(#lighting)"/>`},
				{name: "StrokePaint and SourceGraphic", a: "StrokePaint", b: "SourceGraphic", target: `<path d="M2 4H8" fill="none" stroke="white" stroke-width="3" filter="url(#lighting)"/>`},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					got := renderLightingBuiltinInput(t, primitive, tc.a, tc.target, tc.background)
					want := renderLightingBuiltinInput(t, primitive, tc.b, tc.target, tc.background)
					if !bytes.Equal(got, want) {
						t.Fatalf("%s and %s must produce identical Lighting because only input alpha defines the height field", tc.a, tc.b)
					}
				})
			}
		})
	}
}

// Source: filter_lighting_color_alpha_semantics_render_test.go
func renderLightingAlphaFixture(t *testing.T, primitive, lightingColor string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="0.5" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s lighting-color=%q): %v", primitive, lightingColor, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterDiffuseLightingIgnoresLightingColorAlpha(t *testing.T) {
	opaque := renderLightingAlphaFixture(t, "feDiffuseLighting", "#ff8040")
	translucent := renderLightingAlphaFixture(t, "feDiffuseLighting", "#ff804080")
	if !bytes.Equal(opaque, translucent) {
		t.Fatalf("feDiffuseLighting must use lighting-color RGB while retaining opaque output: opaque=%v translucent=%v", opaque, translucent)
	}
	if opaque[3] != 255 {
		t.Fatalf("feDiffuseLighting alpha = %d, want opaque 255", opaque[3])
	}
}

func TestSVGFilterSpecularLightingIgnoresLightingColorAlpha(t *testing.T) {
	opaque := renderLightingAlphaFixture(t, "feSpecularLighting", "#ff8040")
	translucent := renderLightingAlphaFixture(t, "feSpecularLighting", "#ff804080")
	if !bytes.Equal(opaque, translucent) {
		t.Fatalf("feSpecularLighting must derive output alpha from maximum specular RGB, not lighting-color alpha: opaque=%v translucent=%v", opaque, translucent)
	}
	if opaque[3] != opaque[0] {
		t.Fatalf("feSpecularLighting alpha = %d, want max RGB %d", opaque[3], opaque[0])
	}
}

// Source: filter_lighting_color_interpolation_pipeline_test.go
func renderLightingColorInterpolationFixture(t *testing.T, primitive, filterAttrs, primitiveAttrs string) []byte {
	return renderLightingColorInterpolationFixtureWithColor(t, primitive, filterAttrs, primitiveAttrs, "#808080")
}

func renderLightingColorInterpolationFixtureWithColor(t *testing.T, primitive, filterAttrs, primitiveAttrs, lightingColor string) []byte {
	t.Helper()
	lighting := ""
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="0.5" lighting-color="` + lightingColor + `" ` + primitiveAttrs + `><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="` + lightingColor + `" ` + primitiveAttrs + `><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting fixture %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" ` + filterAttrs + `>` + lighting + `</filter></defs>
		<rect x="1" y="1" width="7" height="7" fill="#204060" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 9, 9
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(%s, filterAttrs=%q, primitiveAttrs=%q): %v", primitive, filterAttrs, primitiveAttrs, err)
	}
	pixel := img.RGBAAt(4, 4)
	return []byte{pixel.R, pixel.G, pixel.B, pixel.A}
}

func TestSVGFilterDiffuseLightingColorInterpolationPipeline(t *testing.T) {
	defaultResult := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", "", "")
	explicitLinear := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="sRGB"`, "")
	primitiveOverride := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatalf("feDiffuseLighting default = %v, explicit linearRGB = %v", defaultResult, explicitLinear)
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatalf("feDiffuseLighting primitive linearRGB override = %v, default = %v", primitiveOverride, defaultResult)
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatalf("feDiffuseLighting sRGB output %v must differ from default linearRGB %v", explicitSRGB, defaultResult)
	}
	if defaultResult[3] != 255 || explicitSRGB[3] != 255 {
		t.Fatalf("diffuse lighting must produce opaque pixels: default=%v sRGB=%v", defaultResult, explicitSRGB)
	}
	if defaultResult[0] < 90 || defaultResult[0] > 96 || explicitSRGB[0] < 63 || explicitSRGB[0] > 65 {
		t.Fatalf("unexpected diffuse lighting transfer results: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
}

func TestSVGFilterSpecularLightingColorInterpolationPipeline(t *testing.T) {
	defaultResult := renderLightingColorInterpolationFixture(t, "feSpecularLighting", "", "")
	explicitLinear := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="sRGB"`, "")
	primitiveOverride := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatalf("feSpecularLighting default = %v, explicit linearRGB = %v", defaultResult, explicitLinear)
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatalf("feSpecularLighting primitive linearRGB override = %v, default = %v", primitiveOverride, defaultResult)
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatalf("feSpecularLighting sRGB output %v must differ from default linearRGB %v", explicitSRGB, defaultResult)
	}
	if defaultResult[3] == 0 || explicitSRGB[3] == 0 {
		t.Fatalf("specular lighting should produce a visible highlight: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
	if defaultResult[0] <= explicitSRGB[0] {
		t.Fatalf("linearRGB specular output should be brighter: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
}

func TestSVGFilterLightingColorInterpolationPreservesColoredChannelRatios(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			linear := renderLightingColorInterpolationFixtureWithColor(t, primitive, `color-interpolation-filters="linearRGB"`, "", "#804020")
			srgb := renderLightingColorInterpolationFixtureWithColor(t, primitive, `color-interpolation-filters="sRGB"`, "", "#804020")
			if len(linear) != 4 || len(srgb) != 4 {
				t.Fatalf("unexpected pixel sizes: linear=%v sRGB=%v", linear, srgb)
			}
			// A flat, front-facing height field gives equal scalar lighting
			// intensity to each channel. The selected color space changes the
			// transfer curve, but must not collapse the authored RGB ratios.
			for name, pixel := range map[string][]byte{"linearRGB": linear, "sRGB": srgb} {
				if pixel[0] == 0 || pixel[1] == 0 || pixel[2] == 0 {
					t.Fatalf("%s colored lighting pixel has a zero channel: %v", name, pixel)
				}
				if !(pixel[0] > pixel[1] && pixel[1] > pixel[2]) {
					t.Fatalf("%s colored lighting channels lost #804020 ordering: %v", name, pixel)
				}
			}
			if primitive == "feDiffuseLighting" {
				if linear[3] != 255 || srgb[3] != 255 {
					t.Fatalf("diffuse lighting must remain opaque: linear=%v sRGB=%v", linear, srgb)
				}
			} else {
				if linear[3] <= linear[0] || srgb[3] <= srgb[0] {
					t.Fatalf("specular alpha must be the maximum straight channel and exceed premultiplied red: linear=%v sRGB=%v", linear, srgb)
				}
			}
		})
	}
}

// Source: filter_lighting_composed_ancestor_element_transform_render_test.go
func TestSVGFilterLightingInheritedInputBoundsComposeAncestorAndElementTransforms(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="composed-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
						<PRIMITIVE in="height-map" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<g transform="matrix(1 0.5 0.75 1 0.5 0.25)">
					<rect x="2" y="2" width="8" height="8" transform="translate(0.5 0.25)" fill="black" filter="url(#composed-light-input)"/>
				</g>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with composed ancestor and element transforms: %v", primitiveTag, err)
			}
			// The named height-map occupies local [4,8] x [4,8] in the
			// target's objectBoundingBox. The element translation is applied
			// before the ancestor shear, producing device bounds
			// [8.1875,15.1875] x [6.75,12.75].
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 8 && x < 16 && y >= 6 && y < 13
					if inside {
						if got.A != 255 {
							t.Errorf("inside composed inherited input region (%d,%d) = %#v, want opaque output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside composed inherited input region (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_lighting_composed_transform_matrix_equivalence_test.go
func TestSVGFilterLightingComposedTransformsMatchEquivalentMatrix(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			filter := `<defs>
				<filter id="composed-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
					<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
					<PRIMITIVE in="height-map" ` + lightingAttrs + `><feDistantLight azimuth="0" elevation="90"/></PRIMITIVE>
				</filter>
			</defs>`
			nested := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + filter + `
				<g transform="matrix(1 0.5 0.75 1 0.5 0.25)">
					<rect x="2" y="2" width="8" height="8" transform="translate(0.5 0.25)" fill="black" filter="url(#composed-light-input)"/>
				</g></svg>`
			flat := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + filter + `
				<rect x="2" y="2" width="8" height="8" transform="matrix(1 0.5 0.75 1 1.1875 0.75)" fill="black" filter="url(#composed-light-input)"/>
			</svg>`
			nested = bytes.ReplaceAll([]byte(nested), []byte("PRIMITIVE"), []byte(primitiveTag))
			flat = bytes.ReplaceAll([]byte(flat), []byte("PRIMITIVE"), []byte(primitiveTag))
			gotNested, err := Render(nested, Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render nested transform form: %v", err)
			}
			gotFlat, err := Render(flat, Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render equivalent matrix form: %v", err)
			}
			if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
				t.Errorf("nested ancestor/element transforms differ from equivalent composed matrix")
			}
		})
	}
}

// Source: filter_lighting_css_wide_keywords_render_test.go
func renderLightingPropertyFixture(t *testing.T, primitive, lightingColor, style, parentStyle string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="` + lightingColor + `" style="` + style + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="` + lightingColor + `" style="` + style + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" style="` + parentStyle + `"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s lighting-color=%q style=%q parentStyle=%q): %v", primitive, lightingColor, style, parentStyle, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterLightingColorCSSWideKeywords(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			parent := "lighting-color:#12a0e0"
			inherited := renderLightingPropertyFixture(t, primitive, "inherit", "", parent)
			literal := renderLightingPropertyFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(inherited, literal) {
				t.Fatalf("inherit = %v, parent computed color = %v", inherited, literal)
			}

			for _, keyword := range []string{"initial", "unset"} {
				got := renderLightingPropertyFixture(t, primitive, keyword, "", parent)
				want := renderLightingPropertyFixture(t, primitive, "white", "", "")
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %v, initial white = %v", keyword, got, want)
				}
			}
		})
	}
}

func TestSVGFilterLightingColorStyleOverridesPresentationAttribute(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			got := renderLightingPropertyFixture(t, primitive, "#ff0000", "lighting-color:#12a0e0", "")
			want := renderLightingPropertyFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(got, want) {
				t.Fatalf("style declaration did not override presentation attribute: got %v, want %v", got, want)
			}
		})
	}
}

func TestSVGFilterLightingColorAcceptsCSSColorFunction(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			got := renderLightingPropertyFixture(t, primitive, "color(srgb 1 0 0)", "", "")
			want := renderLightingPropertyFixture(t, primitive, "#ff0000", "", "")
			if !bytes.Equal(got, want) {
				t.Fatalf("color(srgb 1 0 0) = %v, literal red = %v", got, want)
			}
		})
	}
}

func TestSVGFilterLightingAcceptsLabColorFunctions(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, input := range []string{"lab(100% 0 0)", "lch(100% 0 120)", "oklab(1 0 0)", "oklch(100% 0 240)"} {
			got := renderLightingPropertyFixture(t, primitive, input, "", "")
			want := renderLightingPropertyFixture(t, primitive, "#ffffff", "", "")
			if !bytes.Equal(got, want) { t.Errorf("%s %s = %v, white = %v", primitive, input, got, want) }
		}
	}
}
