package svg2image

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
)

// Source: filter_lighting_test.go
// Source: filter_lighting_test.go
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

// Source: filter_lighting_current_color_render_test.go
func renderLightingCurrentColorFixture(t *testing.T, primitive, colorMarkup string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="currentColor" ` + colorMarkup + `><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="currentColor" ` + colorMarkup + `><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<g color="#12a0e0"><defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s currentColor fixture): %v", primitive, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func renderLightingLiteralColorFixture(t *testing.T, primitive, lightingColor string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<g color="#12a0e0"><defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s literal color fixture): %v", primitive, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterDiffuseLightingResolvesCurrentColor(t *testing.T) {
	got := renderLightingCurrentColorFixture(t, "feDiffuseLighting", "")
	want := renderLightingLiteralColorFixture(t, "feDiffuseLighting", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("diffuse lighting currentColor = %v, literal inherited color = %v", got, want)
	}
	styled := renderLightingCurrentColorFixture(t, "feDiffuseLighting", `style="color:#12a0e0; lighting-color:currentColor"`)
	if !bytes.Equal(styled, want) {
		t.Fatalf("diffuse lighting style currentColor = %v, literal inherited color = %v", styled, want)
	}
	localOverride := renderLightingCurrentColorFixture(t, "feDiffuseLighting", `style="color:#e04020; lighting-color:currentColor"`)
	localLiteral := renderLightingLiteralColorFixture(t, "feDiffuseLighting", "#e04020")
	if !bytes.Equal(localOverride, localLiteral) {
		t.Fatalf("diffuse lighting primitive-local color override = %v, literal local color = %v", localOverride, localLiteral)
	}
}

func TestSVGFilterSpecularLightingResolvesCurrentColor(t *testing.T) {
	got := renderLightingCurrentColorFixture(t, "feSpecularLighting", "")
	want := renderLightingLiteralColorFixture(t, "feSpecularLighting", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("specular lighting currentColor = %v, literal inherited color = %v", got, want)
	}
	styled := renderLightingCurrentColorFixture(t, "feSpecularLighting", `style="color:#12a0e0; lighting-color:currentColor"`)
	if !bytes.Equal(styled, want) {
		t.Fatalf("specular lighting style currentColor = %v, literal inherited color = %v", styled, want)
	}
	localOverride := renderLightingCurrentColorFixture(t, "feSpecularLighting", `style="color:#e04020; lighting-color:currentColor"`)
	localLiteral := renderLightingLiteralColorFixture(t, "feSpecularLighting", "#e04020")
	if !bytes.Equal(localOverride, localLiteral) {
		t.Fatalf("specular lighting primitive-local color override = %v, literal local color = %v", localOverride, localLiteral)
	}
}

// Source: filter_lighting_descriptive_light_children_test.go
func TestParseSVGFilterLightingAllowsDescriptiveChildrenInsideLightSource(t *testing.T) {
	for _, kind := range []string{"feDistantLight", "fePointLight", "feSpotLight"} {
		t.Run(kind, func(t *testing.T) {
			light := lightingNode(kind, nil,
				lightingNode("title", nil),
				lightingNode("desc", nil),
				lightingNode("metadata", nil, lightingNode("rdf:RDF", nil, lightingNode("rdf:Description", nil))),
			)
			primitive := lightingNode("feDiffuseLighting", nil, light)
			got, err := parseSVGFilterLighting(primitive)
			if err != nil {
				t.Fatalf("parse descriptive light source children: %v", err)
			}
			if got.light.kind != kind {
				t.Fatalf("light kind = %q, want %q", got.light.kind, kind)
			}
		})
	}
}

func TestParseSVGFilterLightingStillRejectsDynamicLightSourceChildren(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("fePointLight", nil, lightingNode("animate", nil)),
	)
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected dynamic light-source child to remain unsupported")
	}
}

func TestSVGFilterLightingDescriptiveLightSourceChildrenPreservePixels(t *testing.T) {
	render := func(lightChildren string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" width="12" height="12">
			<defs><filter id="f" x="0" y="0" width="100%" height="100%">
				<feDiffuseLighting surfaceScale="2" diffuseConstant="1">` + lightChildren + `</feDiffuseLighting>
			</filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 12
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", lightChildren, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	plain := render(`<fePointLight x="6" y="6" z="12"/>`)
	descriptive := render(`<fePointLight x="6" y="6" z="12"><title>Point light</title><desc>Lighting source</desc><metadata><rdf:RDF><rdf:Description/></rdf:RDF></metadata></fePointLight>`)
	if !bytes.Equal(plain, descriptive) {
		t.Fatal("descriptive light-source children changed rendered pixels")
	}
}

// Source: filter_lighting_directional_overlap_region_render_test.go
func TestSVGFilterLightingInputExtendingPastOutputEdgesPreservesOutputRegion(t *testing.T) {
	cases := []struct {
		name string
		inputX, inputY, inputWidth, inputHeight string
		outputX, outputY, outputWidth, outputHeight string
	}{
		{
			name: "input extends left and top",
			inputX: "1", inputY: "1", inputWidth: "5", inputHeight: "4",
			outputX: "3", outputY: "2", outputWidth: "4", outputHeight: "4",
		},
		{
			name: "input extends right and bottom",
			inputX: "4", inputY: "3", inputWidth: "4", inputHeight: "3",
			outputX: "1", outputY: "1", outputWidth: "4", outputHeight: "4",
		},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
					<defs>
						<filter id="directional-light-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.inputX + `" y="` + tc.inputY + `" width="` + tc.inputWidth + `" height="` + tc.inputHeight + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="` + tc.outputX + `" y="` + tc.outputY + `" width="` + tc.outputWidth + `" height="` + tc.outputHeight + `" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#directional-light-overlap)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				minX, minY := 0, 0
				maxX, maxY := 0, 0
				switch tc.name {
				case "input extends left and top":
					minX, minY, maxX, maxY = 3, 2, 7, 6
				case "input extends right and bottom":
					minX, minY, maxX, maxY = 1, 1, 5, 5
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= minX && x < maxX && y >= minY && y < maxY
						if inside && got.A != 255 {
							t.Errorf("inside output region (%d,%d) = %#v, want opaque", x, y, got)
						} else if !inside && got.A != 0 {
							t.Errorf("outside output region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}

// Source: filter_lighting_disjoint_input_region_render_test.go
func TestSVGFilterLightingInputRegionDisjointFromPrimitiveOutputRegion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
				<defs>
					<filter id="disjoint-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0" y="1" width="2" height="3" result="height-map"/>
						<PRIMITIVE in="height-map" x="4" y="1" width="3" height="3" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect width="8" height="6" fill="black" filter="url(#disjoint-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 6})
			if err != nil {
				t.Fatalf("Render %s with disjoint input and output regions: %v", primitiveTag, err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 8; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 4 && x < 7 && y >= 1 && y < 4
					if inside {
						if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
							t.Errorf("inside disjoint-input lighting output (%d,%d) = %#v, want opaque white from the flat transparent height field", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside disjoint-input lighting output (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_lighting_distant_transform_render_test.go
func TestSVGFilterDistantLightingNestedRotationAndReflectionMatchComposedMatrix(t *testing.T) {
	cases := []struct {
		name       string
		parent     string
		child      string
		composed   string
	}{
		{
			name:     "reflection-with-shear",
			parent:   "matrix(0 1 1 0 0 0)",
			child:    "matrix(1 0.25 0.5 1 0.5 0.25)",
			composed: "matrix(0.25 1 1 0.5 0.25 0.5)",
		},
		{
			name:     "rotation-with-shear",
			parent:   "matrix(0 1 -1 0 20 0)",
			child:    "matrix(1 0.25 0.5 1 0.5 0.25)",
			composed: "matrix(-0.25 1 -1 0.5 19.75 0.5)",
		},
	}

	for _, tc := range cases {
		for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			t.Run(tc.name+"/"+primitive, func(t *testing.T) {
				lighting := `<` + primitive + ` in="height-map" surfaceScale="2" lighting-color="#ffffff"`
				if primitive == "feDiffuseLighting" {
					lighting += ` diffuseConstant="1"><feDistantLight azimuth="35" elevation="45"/></feDiffuseLighting>`
				} else {
					lighting += ` specularConstant="1" specularExponent="8"><feDistantLight azimuth="35" elevation="45"/></feSpecularLighting>`
				}
				filter := `<defs>
					<filter id="distant-transform" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="20" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.1" y="0.1" width="0.8" height="0.8" result="height-map"/>
						` + lighting + `
					</filter>
				</defs>`
				nested := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
					<g transform="` + tc.parent + `">
						<rect x="2" y="2" width="12" height="12" transform="` + tc.child + `" fill="black" filter="url(#distant-transform)"/>
					</g></svg>`
				flat := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
					<rect x="2" y="2" width="12" height="12" transform="` + tc.composed + `" fill="black" filter="url(#distant-transform)"/>
				</svg>`

				gotNested, err := Render([]byte(nested), Options{Width: 24, Height: 20})
				if err != nil {
					t.Fatalf("Render nested transforms: %v", err)
				}
				gotFlat, err := Render([]byte(flat), Options{Width: 24, Height: 20})
				if err != nil {
					t.Fatalf("Render composed matrix: %v", err)
				}
				if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
					t.Fatal("nested rotation/reflection and shear differ from the equivalent composed matrix for DistantLight")
				}

				visible := 0
				for i := 0; i < len(gotNested.Pix); i += 4 {
					if gotNested.Pix[i] != 0 || gotNested.Pix[i+1] != 0 || gotNested.Pix[i+2] != 0 || gotNested.Pix[i+3] != 0 {
						visible++
					}
				}
				if visible == 0 {
					t.Fatal("transformed DistantLight produced no visible contribution")
				}
			})
		}
	}
}

// Source: filter_lighting_fill_stroke_paint_alpha_render_test.go
func renderLightingPaintAlphaInput(t *testing.T, primitive, input, target string) []byte {
	t.Helper()
	lightingAttrs := `surfaceScale="3" lighting-color="#d08040"`
	if primitive == "feDiffuseLighting" {
		lightingAttrs += ` diffuseConstant="1"`
	} else {
		lightingAttrs += ` specularConstant="1" specularExponent="8"`
	}
	filter := `<filter id="lighting" x="0" y="0" width="16" height="12" color-interpolation-filters="linearRGB">
		<` + primitive + ` in="` + input + `" ` + lightingAttrs + `><feDistantLight azimuth="35" elevation="55"/></` + primitive + `>
	</filter>`
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + filter + `</defs>` + target + `</svg>`
	img, err := Render([]byte(svg), Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render %s using %s: %v", primitive, input, err)
	}
	pixels := make([]byte, 0, len(img.Pix))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			p := img.RGBAAt(x, y)
			pixels = append(pixels, p.R, p.G, p.B, p.A)
		}
	}
	return pixels
}

// FillPaint and StrokePaint are paint-source built-ins, but Lighting derives
// its height field from the input alpha. With no competing paint component,
// their alpha must match the corresponding SourceGraphic alpha, including
// element opacity and paint-server stop opacity.
func TestSVGLightingPaintBuiltinsPreserveFillAndStrokeAlpha(t *testing.T) {
	cases := []struct {
		name string
		paintInput string
		target string
	}{
		{
			name: "fill-opacity",
			paintInput: "FillPaint",
			target: `<rect x="2" y="2" width="9" height="7" fill="#e08030" fill-opacity="0.35" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-opacity-and-element-opacity",
			paintInput: "FillPaint",
			target: `<rect x="2" y="2" width="9" height="7" fill="#40a0e0" fill-opacity="0.6" opacity="0.5" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "gradient-stop-opacity",
			paintInput: "FillPaint",
			target: `<defs><linearGradient id="g"><stop offset="0" stop-color="#e04020" stop-opacity="0.2"/><stop offset="1" stop-color="#2040e0" stop-opacity="0.8"/></linearGradient></defs><rect x="2" y="2" width="9" height="7" fill="url(#g)" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-opacity",
			paintInput: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="#30c080" stroke-width="5" stroke-opacity="0.4" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-opacity-and-element-opacity",
			paintInput: "StrokePaint",
			target: `<path d="M2 5H12" fill="none" stroke="#d08040" stroke-width="5" stroke-opacity="0.7" opacity="0.5" filter="url(#lighting)"/>`,
		},
		{
			name: "gradient-stroke-stop-opacity",
			paintInput: "StrokePaint",
			target: `<defs><linearGradient id="sg" gradientUnits="userSpaceOnUse" x1="2" y1="0" x2="12" y2="0"><stop offset="0" stop-color="#e04020" stop-opacity="0.2"/><stop offset="1" stop-color="#2040e0" stop-opacity="0.8"/></linearGradient></defs><path d="M2 5H12" fill="none" stroke="url(#sg)" stroke-width="5" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.paintInput, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting from %s differs from SourceGraphic despite identical effective paint alpha", primitive, tc.paintInput)
				}
			})
		}
	}
}

func TestSVGLightingFillPaintAndStrokePaintRemainIndependent(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-does-not-include-stroke",
			input: "FillPaint",
			target: `<rect x="3" y="2" width="8" height="7" fill="#e04020" fill-opacity="0.4" stroke="#2040e0" stroke-width="4" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-does-not-include-fill",
			input: "StrokePaint",
			target: `<rect x="3" y="2" width="8" height="7" fill="#e04020" fill-opacity="0.4" stroke="#2040e0" stroke-width="4" stroke-opacity="0.6" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				paint := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				source := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if bytes.Equal(paint, source) {
					t.Fatalf("%s should remain distinct from SourceGraphic when the opposite paint component contributes alpha", tc.input)
				}
			})
		}
	}
}

// Source: filter_lighting_filter_region_clip_render_test.go
func TestSVGFilterLightingOutputIsClippedToFilterRegion(t *testing.T) {
	cases := []struct {
		name string
		filterX, filterY, filterWidth, filterHeight string
		primitiveX, primitiveY, primitiveWidth, primitiveHeight string
		wantVisible bool
	}{
		{
			name: "filter region partially clips primitive output",
			filterX: "2", filterY: "1", filterWidth: "3", filterHeight: "3",
			primitiveX: "0", primitiveY: "0", primitiveWidth: "8", primitiveHeight: "8",
			wantVisible: true,
		},
		{
			name: "filter region and primitive output are disjoint",
			filterX: "2", filterY: "1", filterWidth: "3", filterHeight: "3",
			primitiveX: "0", primitiveY: "0", primitiveWidth: "1", primitiveHeight: "1",
			wantVisible: false,
		},
	}

	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="white"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="lighting-clip" filterUnits="userSpaceOnUse"
						x="` + tc.filterX + `" y="` + tc.filterY + `" width="` + tc.filterWidth + `" height="` + tc.filterHeight + `"
						primitiveUnits="userSpaceOnUse">
						<PRIMITIVE in="SourceGraphic" x="` + tc.primitiveX + `" y="` + tc.primitiveY + `"
							width="` + tc.primitiveWidth + `" height="` + tc.primitiveHeight + `" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect width="8" height="8" fill="black" filter="url(#lighting-clip)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				visible := false
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						pixel := img.RGBAAt(x, y)
						insideFilter := x >= 2 && x < 5 && y >= 1 && y < 4
						insidePrimitive := x >= 0 && x < 8 && y >= 0 && y < 8
						if tc.name == "filter region and primitive output are disjoint" {
							insidePrimitive = x >= 0 && x < 1 && y >= 0 && y < 1
						}
						wantVisible := insideFilter && insidePrimitive
						if wantVisible && pixel.A != 0 {
							visible = true
						}
						if !wantVisible && pixel.A != 0 {
							t.Errorf("pixel outside filter/primitive intersection at (%d,%d) = %#v, want transparent", x, y, pixel)
						}
					}
				}
				if visible != tc.wantVisible {
					t.Fatalf("visible output = %v, want %v", visible, tc.wantVisible)
				}
			})
		}
	}
}

// Source: filter_lighting_fractional_anisotropic_kernel_normal_test.go
func TestSVGFilterSurfaceNormalFractionalAnisotropicKernelsPreservePlanarGradient(t *testing.T) {
	bounds := image.Rect(7, 11, 14, 18)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 15, 10
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(20+(x-bounds.Min.X)*alphaX+(y-bounds.Min.Y)*alphaY))
		}
	}

	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", bounds.Min.X + 3, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, bounds.Min.Y + 3},
		{"interior", bounds.Min.X + 3, bounds.Min.Y + 3},
		{"right", bounds.Max.X - 1, bounds.Min.Y + 3},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", bounds.Min.X + 3, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}

	const surfaceScale = 1.7
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			// A planar alpha field has a constant gradient. Changing the
			// sampling distance must therefore leave its normal unchanged.
			// The fractional, anisotropic offsets exercise bilinear samples
			// while the integer-unit result provides a metamorphic baseline.
			fractional, err := svgFilterSurfaceNormal(src, position.x, position.y, surfaceScale, 0.65, 1.35)
			if err != nil {
				t.Fatal(err)
			}
			unit, err := svgFilterSurfaceNormal(src, position.x, position.y, surfaceScale, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(fractional.x-unit.x) > 1e-12 ||
				math.Abs(fractional.y-unit.y) > 1e-12 ||
				math.Abs(fractional.z-unit.z) > 1e-12 {
				t.Fatalf("fractional anisotropic normal = %+v, unit-kernel normal = %+v", fractional, unit)
			}
		})
	}
}

// Source: filter_lighting_fractional_edge_height_sampling_test.go
func TestSVGFilterAlphaHeightAtFractionalSamplesAcrossAllBoundaries(t *testing.T) {
	bounds := image.Rect(7, 11, 9, 13)
	src := image.NewRGBA(bounds)
	setLightingAlpha(src, 7, 11, 255)
	setLightingAlpha(src, 8, 11, 64)
	setLightingAlpha(src, 7, 12, 128)
	setLightingAlpha(src, 8, 12, 0)

	// Coordinates are in pixel-edge space. Expected values below are computed
	// from the four source alpha values and transparent samples outside bounds;
	// they intentionally do not call the production interpolation helper.
	cases := []struct {
		name string
		x, y float64
		want float64
	}{
		{name: "top-left corner", x: 7, y: 11, want: 0.5},
		{name: "top edge fractional x", x: 7.75, y: 11, want: (255*0.75+64*0.25)/255},
		{name: "top-right corner", x: 9, y: 11, want: 64*0.25*2/255},
		{name: "left edge fractional y", x: 7, y: 11.75, want: (255*0.75+128*0.25)/255},
		{name: "interior fractional x and y", x: 7.75, y: 11.75, want: 2*(255*0.75*0.75+64*0.25*0.75+128*0.75*0.25)/255},
		{name: "right edge fractional y", x: 9, y: 11.75, want: 64*0.5*0.75*2/255},
		{name: "bottom-left corner", x: 7, y: 13, want: 128*0.25*2/255},
		{name: "bottom edge fractional x", x: 7.75, y: 13, want: 128*0.75/255},
		{name: "bottom-right corner", x: 9, y: 13, want: 0},
		{name: "outside left", x: 6.25, y: 12, want: 0},
		{name: "outside bottom", x: 8, y: 13.75, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgFilterAlphaHeightAt(src, tc.x, tc.y, 2)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("height at (%v,%v) = %.15f, want %.15f", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

// Source: filter_lighting_fractional_input_output_overlap_render_test.go
func TestSVGFilterLightingFractionalInputOutputOverlapEdges(t *testing.T) {
	cases := []struct {
		name, inputX, inputY, inputWidth, inputHeight string
		outputX, outputY, outputWidth, outputHeight string
		minX, minY, maxX, maxY int
	}{
		{
			name: "fractional input extends past output left and top",
			inputX: "1.25", inputY: "0.5", inputWidth: "3.5", inputHeight: "3.25",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
		},
		{
			name: "fractional input extends past output right and bottom",
			inputX: "3.25", inputY: "2.25", inputWidth: "3.5", inputHeight: "3.5",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
		},
		{
			name: "fractional input clips across all output edges",
			inputX: "0.75", inputY: "0.5", inputWidth: "6.5", inputHeight: "5.75",
			outputX: "2", outputY: "1", outputWidth: "4", outputHeight: "4",
			minX: 2, minY: 1, maxX: 6, maxY: 5,
		},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
					<defs>
						<filter id="fractional-light-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.inputX + `" y="` + tc.inputY + `" width="` + tc.inputWidth + `" height="` + tc.inputHeight + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="` + tc.outputX + `" y="` + tc.outputY + `" width="` + tc.outputWidth + `" height="` + tc.outputHeight + `" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#fractional-light-overlap)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= tc.minX && x < tc.maxX && y >= tc.minY && y < tc.maxY
						if inside {
							if got.A != 255 {
								t.Errorf("inside fractional-overlap output (%d,%d) = %#v, want opaque output", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside fractional-overlap output (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}

// Source: filter_lighting_fractional_negative_subregion_filter_clip_test.go
func TestSVGFilterLightingFractionalNegativePrimitiveRegionIntersectsFilterClip(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
				<defs><filter id="fractional-negative-clip" filterUnits="userSpaceOnUse"
					x="0.5" y="0.5" width="3" height="3" primitiveUnits="userSpaceOnUse">
					<PRIMITIVE in="SourceGraphic" x="-0.75" y="1.25" width="3.5" height="2.5" ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="8" height="7" fill="black" filter="url(#fractional-negative-clip)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
			if err != nil {
				t.Fatalf("Render %s with negative/fractional primitive region and filter clip: %v", primitiveTag, err)
			}

			visible := false
			for y := 0; y < 7; y++ {
				for x := 0; x < 8; x++ {
					pixel := img.RGBAAt(x, y)
					// Intersection of primitive [-0.75,2.75)×[1.25,3.75)
					// and filter [0.5,3.5)×[0.5,3.5), conservatively
					// raster-bounded to x=[0,3), y=[1,4).
					insideIntersection := x >= 0 && x < 3 && y >= 1 && y < 4
					if insideIntersection && pixel.A != 0 {
						visible = true
					}
					if !insideIntersection && pixel.A != 0 {
						t.Errorf("outside fractional primitive/filter intersection at (%d,%d) = %#v, want transparent", x, y, pixel)
					}
				}
			}
			if !visible {
				t.Fatal("expected visible Lighting output within the clipped intersection")
			}
		})
	}
}

// Source: filter_lighting_fractional_transform_inherited_input_region_render_test.go
func TestSVGFilterLightingInheritedNamedInputBoundsUnderFractionalAndScaledTransforms(t *testing.T) {
	transforms := []struct {
		name, value string
		minX, minY, maxX, maxY int
	}{
		{name: "fractional translation", value: "translate(0.5 0.25)", minX: 4, minY: 4, maxX: 9, maxY: 9},
		{name: "non-uniform scale", value: "scale(1.5 1.25)", minX: 6, minY: 5, maxX: 12, maxY: 10},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, transform := range transforms {
			t.Run(primitiveTag+"/"+transform.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
					<defs>
						<filter id="transformed-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
							<PRIMITIVE in="height-map" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect x="2" y="2" width="8" height="8" transform="` + transform.value + `" fill="black" filter="url(#transformed-light-input)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, transform.name, err)
				}
				for y := 0; y < 16; y++ {
					for x := 0; x < 16; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= transform.minX && x < transform.maxX && y >= transform.minY && y < transform.maxY
						if inside {
							if got.A != 255 {
								t.Errorf("inside %s inherited input region (%d,%d) = %#v, want opaque output", transform.name, x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside %s inherited input region (%d,%d) = %#v, want transparent", transform.name, x, y, got)
						}
					}
				}
			})
		}
	}
}

// Source: filter_lighting_geometry_test.go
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

 
func TestSVGFilterSurfaceNormalUsesFullAffineInverseTranspose(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			setLightingAlpha(src, x, y, uint8(x*31))
		}
	}
	// The device-space alpha gradient points along +X. Under this shear,
	// both user-space basis directions have an X component. Applying the
	// inverse transpose must recover a device normal with no Y component.
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	normal, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, 1, 1, transform)
	if err != nil { t.Fatal(err) }
	want := (svgFilterVector3{x: -1, z: 1})
	want, _ = want.normalized()
	if math.Abs(normal.x-want.x) > 0.015 || math.Abs(normal.y-want.y) > 0.015 || math.Abs(normal.z-want.z) > 0.015 {
		t.Fatalf("sheared surface normal = %+v, want approximately %+v", normal, want)
	}
}

func TestSVGFilterSurfaceNormalRejectsSingularAffineTransform(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	transform := matrix{a: 1, b: 2, c: 2, d: 4}
	if _, err := svgFilterSurfaceNormalForTransform(src, 1, 1, 1, 1, 1, transform); err == nil {
		t.Fatal("expected singular affine transform to be rejected")
	}
}

 
func TestSVGFilterAlphaHeightAtUsesBilinearTransparentBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	setLightingAlpha(src, 0, 0, 255)
	setLightingAlpha(src, 1, 0, 0)
	if got := svgFilterAlphaHeightAt(src, 1, 0.5, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("halfway alpha sample = %v, want 0.5", got)
	}
	if got := svgFilterAlphaHeightAt(src, 0, 0.5, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("transparent-edge alpha sample = %v, want 0.5", got)
	}
	if got := svgFilterAlphaHeightAt(src, 1e300, 0.5, 1); got != 0 {
		t.Fatalf("far out-of-bounds alpha sample = %v, want 0", got)
	}
}

 
func TestSVGFilterSpotLightFocusExponentAndConeBoundary(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	cone := 30.0
	angle := cone * math.Pi / 180
	surfaceAtBoundary := svgFilterVector3{x: 10 * math.Tan(angle), y: 0, z: 0}

	factor, err := svgFilterSpotLightFactor(light, target, surfaceAtBoundary, 2, &cone)
	if err != nil {
		t.Fatal(err)
	}
	want := math.Pow(math.Cos(angle), 2)
	if math.Abs(factor-want) > 1e-12 {
		t.Fatalf("spot factor at cone boundary = %.15f, want %.15f", factor, want)
	}

	outside := svgFilterVector3{x: 10 * math.Tan((cone+0.1) * math.Pi / 180), y: 0, z: 0}
	factor, err = svgFilterSpotLightFactor(light, target, outside, 2, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if factor != 0 {
		t.Fatalf("spot factor outside cone = %v, want 0", factor)
	}

	wideConeFactor, err := svgFilterSpotLightFactor(light, target, surfaceAtBoundary, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(wideConeFactor-math.Cos(angle)) > 1e-12 {
		t.Fatalf("focus exponent 1 factor = %.15f, want %.15f", wideConeFactor, math.Cos(angle))
	}
	if !(factor < wideConeFactor) {
		t.Fatal("outside-cone sample should receive less light than an unbounded-cone sample")
	}
}

func TestSVGFilterSpotLightRejectsInvalidFocusAndTarget(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 1}
	surface := svgFilterVector3{x: 0, y: 0, z: 0}
	if _, err := svgFilterSpotLightFactor(light, svgFilterVector3{}, surface, 1, nil); err == nil {
		t.Fatal("expected coincident light and target to be rejected")
	}
	if _, err := svgFilterSpotLightFactor(light, svgFilterVector3{x: 0, y: 0, z: 0}, surface, 0, nil); err == nil {
		t.Fatal("expected invalid focus exponent to be rejected")
	}
}

 
func TestSVGFilterSpotLightSupportsWideLimitingCone(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	surface := svgFilterVector3{x: 100, y: 0, z: 0}
	angle := 120.0
	factor, err := svgFilterSpotLightFactor(light, target, surface, 1, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if factor <= 0 {
		t.Fatalf("wide 120-degree cone factor = %v, want positive forward-hemisphere illumination", factor)
	}
}

 
func TestSVGFilterSpotLightPixelFactorAntialiasesConeBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	light := svgFilterVector3{x: 2.5, y: 2.5, z: 10}
	target := svgFilterVector3{x: 2.5, y: 2.5, z: 0}
	cone := 2.0
	factor, err := svgFilterSpotLightPixelFactor(src, 2, 2, 1, light, target, 1, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if factor <= 0 || factor >= 1 {
		t.Fatalf("partially covered pixel spotlight factor = %v, want fractional coverage", factor)
	}
	outside, err := svgFilterSpotLightPixelFactor(src, 3, 2, 1, light, target, 1, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Fatalf("fully outside pixel spotlight factor = %v, want 0", outside)
	}
}

 
func TestSVGFilterSpotLightPixelFactorWithoutConeUsesCenterSample(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	light := svgFilterVector3{x: 0.5, y: 0.5, z: 4}
	target := svgFilterVector3{x: 0.5, y: 0.5, z: 0}
	surface := svgFilterVector3{x: 1.5, y: 1.5, z: 1}
	want, err := svgFilterSpotLightFactor(light, target, surface, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svgFilterSpotLightPixelFactor(src, 1, 1, 1, light, target, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("unbounded spot pixel factor = %.15f, want center sample %.15f", got, want)
	}
}

 
func TestSVGFilterSurfaceNormalUsesNormativeSobelKernelsAtEdges(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(src, x, y, uint8(x*20+y*30))
		}
	}
	// SVG 1.1's Sobel tables produce a factor of two for a linear ramp:
	// FACTOR=1/4 and the interior Sobel weights sum to eight samples.
	dx := 2 * 2 * 20.0 / 255
	dy := 2 * 2 * 30.0 / 255
	want, ok := (svgFilterVector3{x: dx, y: dy, z: 1}).normalized()
	if !ok { t.Fatal("failed to normalize expected normal") }
	positions := []struct{name string; x,y int}{
		{"top-left",0,0}, {"top",2,0}, {"top-right",4,0},
		{"left",0,2}, {"interior",2,2}, {"right",4,2},
		{"bottom-left",0,4}, {"bottom",2,4}, {"bottom-right",4,4},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, matrix{a:1,d:1})
			if err != nil { t.Fatal(err) }
			if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at %s = %+v, want Sobel plane normal %+v", position.name, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalHandlesSingletonDimensions(t *testing.T) {
	t.Run("single column preserves vertical slope", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 5))
		for y := 0; y < 5; y++ { setLightingAlpha(src, 0, y, uint8(y*40)) }
		got, err := svgFilterSurfaceNormal(src, 0, 2, 2, 1, 1)
		if err != nil { t.Fatal(err) }
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{y:-slope,z:1}).normalized()
		if math.Abs(got.x-want.x)>1e-12 || math.Abs(got.y-want.y)>1e-12 || math.Abs(got.z-want.z)>1e-12 {
			t.Fatalf("single-column normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single row preserves horizontal slope", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 5, 1))
		for x := 0; x < 5; x++ { setLightingAlpha(src, x, 0, uint8(x*40)) }
		got, err := svgFilterSurfaceNormal(src, 2, 0, 2, 1, 1)
		if err != nil { t.Fatal(err) }
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{x:-slope,z:1}).normalized()
		if math.Abs(got.x-want.x)>1e-12 || math.Abs(got.y-want.y)>1e-12 || math.Abs(got.z-want.z)>1e-12 {
			t.Fatalf("single-row normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single pixel is flat", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 1))
		setLightingAlpha(src, 0, 0, 255)
		got, err := svgFilterSurfaceNormal(src, 0, 0, 8, 1, 1)
		if err != nil { t.Fatal(err) }
		if math.Abs(got.x)>1e-12 || math.Abs(got.y)>1e-12 || math.Abs(got.z-1)>1e-12 {
			t.Fatalf("single-pixel normal = %+v, want (0,0,1)", got)
		}
	})
}


func TestSVGFilterSurfaceNormalHandlesNonZeroOriginSingletonBounds(t *testing.T) {
	t.Run("single column", func(t *testing.T) {
		bounds := image.Rect(7, 11, 8, 16)
		src := image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			setLightingAlpha(src, bounds.Min.X, y, uint8((y-bounds.Min.Y)*40))
		}
		got, err := svgFilterSurfaceNormal(src, bounds.Min.X, bounds.Min.Y+2, 2, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{y: -slope, z: 1}).normalized()
		if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
			t.Fatalf("non-zero-origin single-column normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single row", func(t *testing.T) {
		bounds := image.Rect(7, 11, 12, 12)
		src := image.NewRGBA(bounds)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, bounds.Min.Y, uint8((x-bounds.Min.X)*40))
		}
		got, err := svgFilterSurfaceNormal(src, bounds.Min.X+2, bounds.Min.Y, 2, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{x: -slope, z: 1}).normalized()
		if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
			t.Fatalf("non-zero-origin single-row normal = %+v, want %+v", got, want)
		}
	})
}


func TestSVGFilterSurfaceNormalSupportsFractionalAnisotropicKernelUnits(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			// A planar alpha ramp has a constant analytic gradient. Fractional
			// bilinear samples should preserve that gradient for every kernel
			// spacing, including independent X and Y distances.
			setLightingAlpha(src, x, y, uint8(x*20+y*10))
		}
	}

	tests := []struct {
		name string
		kernelX, kernelY float64
		transform matrix
	}{
		{name: "fractional isotropic", kernelX: 0.5, kernelY: 0.5, transform: matrix{a: 1, d: 1}},
		{name: "fractional anisotropic", kernelX: 0.5, kernelY: 1.75, transform: matrix{a: 1, d: 1}},
		{name: "non-integer anisotropic", kernelX: 1.25, kernelY: 2.5, transform: matrix{a: 1, d: 1}},
		{name: "fractional under nonuniform scale", kernelX: 0.5, kernelY: 1.25, transform: matrix{a: 2, d: 3}},
	}
	var reference svgFilterVector3
	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 2, test.kernelX, test.kernelY, test.transform)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				reference = got
			}
			want := reference
			if test.transform.a != 1 || test.transform.d != 1 {
				// A device-space ramp has a correspondingly steeper
				// user-space gradient under scale. The inverse-transpose
				// mapping must preserve that expected scale dependence.
				want, _ = (svgFilterVector3{x: reference.x / reference.z * test.transform.a, y: reference.y / reference.z * test.transform.d, z: 1}).normalized()
			}
			if math.Abs(got.x-want.x) > 0.01 || math.Abs(got.y-want.y) > 0.01 || math.Abs(got.z-want.z) > 0.01 {
				t.Fatalf("normal = %+v, want analytic affine normal %+v", got, want)
			}
			if math.Abs(got.length()-1) > 1e-12 {
				t.Fatalf("normal length = %v, want 1", got.length())
			}
		})
	}
}

func TestParseSVGFilterLightingKernelUnitLengthPreservesAxisValues(t *testing.T) {
	tests := []struct {
		name, raw string
		wantX, wantY float64
	}{
		{name: "single value applies to both axes", raw: "0.5", wantX: 0.5, wantY: 0.5},
		{name: "two values remain anisotropic", raw: "0.5 1.75", wantX: 0.5, wantY: 1.75},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", map[string]string{"kernelUnitLength": test.raw}, lightingNode("feDistantLight", nil)))
			if err != nil {
				t.Fatal(err)
			}
			if got.kernelUnitX != test.wantX || got.kernelUnitY != test.wantY {
				t.Fatalf("kernel units = (%v,%v), want (%v,%v)", got.kernelUnitX, got.kernelUnitY, test.wantX, test.wantY)
			}
		})
	}
}


func TestSVGFilterSpotLightLimitingConeExtremeAngles(t *testing.T) {
	light := svgFilterVector3{}
	target := svgFilterVector3{z: 1}
	tests := []struct {
		name   string
		surface svgFilterVector3
		angle  float64
		want   float64
	}{
		{name: "zero angle on axis", surface: svgFilterVector3{z: 2}, angle: 0, want: 1},
		{name: "zero angle off axis", surface: svgFilterVector3{x: 0.01, z: 2}, angle: 0, want: 0},
		{name: "180 degrees forward hemisphere", surface: svgFilterVector3{x: 1, z: 0.01}, angle: 180, want: math.Pow(0.01/math.Sqrt(1.0001), 2)},
		{name: "180 degrees does not illuminate behind source", surface: svgFilterVector3{z: -2}, angle: 180, want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			angle := test.angle
			got, err := svgFilterSpotLightFactor(light, target, test.surface, 2, &angle)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-test.want) > 1e-12 {
				t.Fatalf("spot factor = %.15f, want %.15f", got, test.want)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionNormalizesExtremeFiniteDistances(t *testing.T) {
	tests := []struct {
		name string
		light, surface svgFilterVector3
		wantDistance float64
		want svgFilterVector3
	}{
		{
			name: "very small nonzero vector",
			light: svgFilterVector3{x: 1e-15, y: 2e-15, z: 2e-15},
			surface: svgFilterVector3{},
			wantDistance: 3e-15,
			want: svgFilterVector3{x: 1.0 / 3, y: 2.0 / 3, z: 2.0 / 3},
		},
		{
			name: "very large finite vector",
			light: svgFilterVector3{x: 1e200, y: 2e200, z: 2e200},
			surface: svgFilterVector3{},
			wantDistance: 3e200,
			want: svgFilterVector3{x: 1.0 / 3, y: 2.0 / 3, z: 2.0 / 3},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			direction, distance, ok := svgFilterPointLightDirection(test.light, test.surface)
			if !ok { t.Fatal("expected finite nonzero light vector to have a direction") }
			if math.Abs(distance/test.wantDistance-1) > 1e-12 {
				t.Fatalf("distance = %g, want approximately %g", distance, test.wantDistance)
			}
			if math.Abs(direction.x-test.want.x) > 1e-12 ||
				math.Abs(direction.y-test.want.y) > 1e-12 ||
				math.Abs(direction.z-test.want.z) > 1e-12 {
				t.Fatalf("direction = %+v, want %+v", direction, test.want)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionAvoidsSubtractionOverflow(t *testing.T) {
	direction, distance, ok := svgFilterPointLightDirection(
		svgFilterVector3{x: 1e308, y: 1e308, z: 1e308},
		svgFilterVector3{x: -1e308, y: -1e308, z: -1e308},
	)
	if !ok { t.Fatal("finite coordinates with a nonzero direction must remain usable") }
	want := 1 / math.Sqrt(3)
	if math.Abs(direction.x-want) > 1e-12 ||
		math.Abs(direction.y-want) > 1e-12 ||
		math.Abs(direction.z-want) > 1e-12 {
		t.Fatalf("direction = %+v, want equal positive components near %v", direction, want)
	}
	if !math.IsInf(distance, 1) {
		t.Fatalf("unrepresentable distance = %v, want +Inf while retaining direction", distance)
	}
}

func TestSVGFilterSpotLightDirectionAvoidsSubtractionOverflow(t *testing.T) {
	light := svgFilterVector3{x: -1e308, y: -1e308, z: -1e308}
	target := svgFilterVector3{x: 1e308, y: 1e308, z: 1e308}
	surface := svgFilterVector3{x: 1e308, y: 1e308, z: 1e308}
	factor, err := svgFilterSpotLightFactor(light, target, surface, 4, nil)
	if err != nil { t.Fatal(err) }
	if math.Abs(factor-1) > 1e-12 {
		t.Fatalf("spot factor = %v, want 1 for aligned extreme finite vectors", factor)
	}
}


func TestSVGFilterLightingNormalTransformAcceptsExtremeFiniteScales(t *testing.T) {
	tests := []struct {
		name string
		scale float64
	}{
		{name: "very small", scale: 1e-200},
		{name: "very large", scale: 1e200},
		{name: "small nonzero determinant", scale: 1e-14},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			transform := matrix{a: tc.scale, d: tc.scale}
			if err := validateSVGFilterLightingTransform(transform); err != nil {
				t.Fatalf("valid finite uniform scale %g rejected: %v", tc.scale, err)
			}
		})
	}
}

func TestSVGFilterSurfaceNormalIsInvariantAcrossExtremeUniformScales(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			setLightingAlpha(src, x, y, uint8(x*31))
		}
	}
	want, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, 1, 1, identity())
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-200, 1e200} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			transform := matrix{a: scale, d: scale}
			kernel := 1 / scale
			got, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, kernel, kernel, transform)
			if err != nil {
				t.Fatalf("normal calculation rejected scale %g: %v", scale, err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at scale %g = %+v, want %+v", scale, got, want)
			}
		})
	}
}


func TestSVGFilterLightingSurfaceNormalHandlesNearSingularTransform(t *testing.T) {
	determinant := 1e-320
	normal, ok := svgFilterLightingSurfaceNormal(1, 0, 1, determinant, 0, 0, 1, determinant)
	if !ok {
		t.Fatal("near-singular but invertible transform should produce a finite normal")
	}
	if math.Abs(normal.x+1) > 1e-12 || math.Abs(normal.y) > 1e-12 || normal.z > 1e-12 {
		t.Fatalf("near-singular transformed normal = %+v, want approximately (-1,0,0)", normal)
	}
}


func TestSVGFilterDistantLightDirectionTransformsAffineLinearPart(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		transform matrix
		want svgFilterVector3
	}{
		{
			name: "rotation",
			transform: matrix{a: 0, b: 1, c: -1, d: 0, e: 40, f: -20},
			want: svgFilterVector3{x: -direction.y, y: direction.x, z: direction.z},
		},
		{
			name: "reflection",
			transform: matrix{a: -1, d: 1, e: 100, f: 50},
			want: svgFilterVector3{x: -direction.x, y: direction.y, z: direction.z},
		},
		{
			name: "non-uniform scale and shear",
			transform: matrix{a: 2, b: 0.5, c: 1.25, d: 0.75, e: -300, f: 900},
			want: svgFilterVector3{
				x: 2*direction.x + 1.25*direction.y,
				y: 0.5*direction.x + 0.75*direction.y,
				z: direction.z,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want, ok := tc.want.normalized()
			if !ok {
				t.Fatal("invalid expected direction")
			}
			got, err := svgFilterTransformDistantLightDirection(direction, tc.transform)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("transformed distant-light direction = %+v, want %+v", got, want)
			}
		})
	}
}

func TestSVGFilterDistantLightDirectionIgnoresTranslation(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(120, 15)
	if err != nil {
		t.Fatal(err)
	}
	first, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 0, f: 0})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 1e6, f: -1e6})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(first.x-second.x) > 1e-12 ||
		math.Abs(first.y-second.y) > 1e-12 ||
		math.Abs(first.z-second.z) > 1e-12 {
		t.Fatalf("translation changed distant-light direction: %+v vs %+v", first, second)
	}
}


func TestSVGFilterDistantLightDirectionIsStableAcrossExtremeAffineScales(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	want, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1, d: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			got, err := svgFilterTransformDistantLightDirection(direction, matrix{a: scale, d: scale})
			if err != nil {
				t.Fatalf("finite invertible scale %g rejected: %v", scale, err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("direction at scale %g = %+v, want %+v", scale, got, want)
			}
		})
	}
}

func TestSVGFilterDistantLightDirectionPreservesZAtExtremeXYScale(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		got, err := svgFilterTransformDistantLightDirection(direction, matrix{a: scale, d: scale})
		if err != nil {
			t.Fatal(err)
		}
		if !finiteMatrixValue(got.x) || !finiteMatrixValue(got.y) || !finiteMatrixValue(got.z) {
			t.Fatalf("non-finite transformed direction at scale %g: %+v", scale, got)
		}
		if scale < 1 && got.z < 0.99 {
			t.Fatalf("tiny XY transform should leave Z dominant, got %+v", got)
		}
		if scale > 1 && math.Abs(got.z) > 1e-299 {
			t.Fatalf("huge XY transform should make Z negligible, got %+v", got)
		}
	}
}


func TestSVGFilterDistantLightDirectionHandlesExtremeAnisotropicAndShearedTransforms(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(41, 32)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		transform matrix
	}{
		{
			name:      "extreme anisotropic scale",
			transform: matrix{a: 1e300, d: 1e-20},
		},
		{
			name:      "large sheared reflection",
			transform: matrix{a: -8e299, b: 2e299, c: 3e299, d: 7e299},
		},
		{
			name:      "small sheared reflection",
			transform: matrix{a: -8e-250, b: 2e-250, c: 3e-250, d: 7e-250},
		},
		{
			name:      "near singular but representable determinant",
			transform: matrix{a: 1, b: 1, c: 1, d: 1 + 1e-12},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svgFilterTransformDistantLightDirection(direction, tc.transform)
			if err != nil {
				t.Fatalf("valid finite transform rejected: %v", err)
			}
			if !finiteMatrixValue(got.x) || !finiteMatrixValue(got.y) || !finiteMatrixValue(got.z) {
				t.Fatalf("non-finite direction: %+v", got)
			}
			length := got.length()
			if math.Abs(length-1) > 1e-12 {
				t.Fatalf("direction length = %.17g, want 1", length)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionPreservesAdjacentLargeCoordinates(t *testing.T) {
	surfaceX := 1e308
	lightX := math.Nextafter(surfaceX, math.Inf(1))
	direction, distance, ok := svgFilterPointLightDirection(
		svgFilterVector3{x: lightX, y: -2e307, z: 3e307},
		svgFilterVector3{x: surfaceX, y: -2e307, z: 3e307},
	)
	if !ok {
		t.Fatal("adjacent representable finite coordinates must retain their non-zero direction")
	}
	if direction.x < 1-1e-12 || math.Abs(direction.y) > 1e-12 || math.Abs(direction.z) > 1e-12 {
		t.Fatalf("direction = %+v, want +X", direction)
	}
	wantDistance := lightX - surfaceX
	if math.Abs(distance/wantDistance-1) > 1e-12 {
		t.Fatalf("distance = %g, want %g", distance, wantDistance)
	}
}

func TestSVGFilterSpotLightFactorIsInvariantAcrossCoordinateScales(t *testing.T) {
	baseLight := svgFilterVector3{}
	baseTarget := svgFilterVector3{x: 0, y: 0, z: 10}
	baseSurface := svgFilterVector3{x: 3, y: 0, z: 4}
	want, err := svgFilterSpotLightFactor(baseLight, baseTarget, baseSurface, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			multiply := func(v svgFilterVector3) svgFilterVector3 {
				return svgFilterVector3{x: v.x * scale, y: v.y * scale, z: v.z * scale}
			}
			got, err := svgFilterSpotLightFactor(
				multiply(baseLight), multiply(baseTarget), multiply(baseSurface), 3, nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-want) > 1e-12 {
				t.Fatalf("spot factor at scale %g = %.17g, want %.17g", scale, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesNormativeSobelKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-3, 5, 2, 10)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8((x-bounds.Min.X)*20+(y-bounds.Min.Y)*30))
		}
	}
	dx := 2 * 2 * 20.0 / 255
	dy := 2 * 2 * 30.0 / 255
	want, ok := (svgFilterVector3{x: dx, y: dy, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 7},
		{"interior", -1, 7},
		{"right", bounds.Max.X - 1, 7},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, identity())
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at (%d,%d) = %+v, want %+v", position.x, position.y, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesAffineSobelKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-4, 3, 5, 12)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 12.0, 17.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			alpha := alphaX*float64(x-bounds.Min.X) + alphaY*float64(y-bounds.Min.Y)
			setLightingAlpha(src, x, y, uint8(alpha))
		}
	}
	// A mild shear exercises both affine kernel basis vectors without
	// collapsing the edge/corner support onto a different image boundary.
	transform := matrix{a: 1, b: 0, c: 0.2, d: 1}
	gradientX, gradientY := alphaX/255, alphaY/255
	want, ok := (svgFilterVector3{x: -gradientX, y: -gradientY, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected device-space normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 7},
		{"interior", 0, 7},
		{"right", bounds.Max.X - 1, 7},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, transform)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 0.01 ||
				math.Abs(got.y-want.y) > 0.01 ||
				math.Abs(got.z-want.z) > 0.01 {
				t.Fatalf("affine normal at (%d,%d) = %+v, want device-space plane normal %+v", position.x, position.y, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesAnisotropicKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-5, 4, 6, 15)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 9.0, 13.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(alphaX*float64(x-bounds.Min.X)+alphaY*float64(y-bounds.Min.Y)))
		}
	}
	want, ok := (svgFilterVector3{x: -alphaX / 255, y: -alphaY / 255, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 9},
		{"interior", 0, 9},
		{"right", bounds.Max.X - 1, 9},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	kernels := []struct {
		name string
		x, y float64
	}{
		{"fractional-isotropic", 0.5, 0.5},
		{"fractional-anisotropic", 0.5, 1.75},
		{"noninteger-anisotropic", 1.25, 2.5},
	}
	for _, kernel := range kernels {
		t.Run(kernel.name, func(t *testing.T) {
			for _, position := range positions {
				t.Run(position.name, func(t *testing.T) {
					got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, kernel.x, kernel.y, identity())
					if err != nil {
						t.Fatal(err)
					}
					if math.Abs(got.x-want.x) > 0.01 ||
						math.Abs(got.y-want.y) > 0.01 ||
						math.Abs(got.z-want.z) > 0.01 {
						t.Fatalf("normal at (%d,%d) with kernelUnitLength (%v,%v) = %+v, want %+v", position.x, position.y, kernel.x, kernel.y, got, want)
					}
				})
			}
		})
	}
}


func TestSVGFilterDistantLightAzimuthWrapAndElevationEndpoints(t *testing.T) {
	base, err := svgFilterDistantLightDirection(45, 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, azimuth := range []float64{405, -315, 1125} {
		got, err := svgFilterDistantLightDirection(azimuth, 30)
		if err != nil {
			t.Fatalf("azimuth %v: %v", azimuth, err)
		}
		if math.Abs(got.x-base.x) > 1e-12 || math.Abs(got.y-base.y) > 1e-12 || math.Abs(got.z-base.z) > 1e-12 {
			t.Fatalf("azimuth %v direction = %+v, want equivalent to %+v", azimuth, got, base)
		}
	}

	for _, tc := range []struct {
		elevation float64
		wantZ     float64
	}{
		{elevation: -90, wantZ: -1},
		{elevation: 90, wantZ: 1},
	} {
		got, err := svgFilterDistantLightDirection(137, tc.elevation)
		if err != nil {
			t.Fatalf("elevation %v: %v", tc.elevation, err)
		}
		if math.Abs(got.x) > 1e-12 || math.Abs(got.y) > 1e-12 || math.Abs(got.z-tc.wantZ) > 1e-12 {
			t.Fatalf("elevation %v direction = %+v, want (0,0,%v)", tc.elevation, got, tc.wantZ)
		}
	}
}

// Source: filter_lighting_larger_input_region_render_test.go
func TestSVGFilterLightingLargerInputRegionDoesNotExpandPrimitiveOutput(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
				<defs>
					<filter id="large-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0" y="0" width="8" height="6" result="height-map"/>
						<PRIMITIVE in="height-map" x="3" y="2" width="2" height="2" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect width="8" height="6" fill="black" filter="url(#large-light-input)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 6})
			if err != nil {
				t.Fatalf("Render %s with input region larger than output region: %v", primitiveTag, err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 8; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 3 && x < 5 && y >= 2 && y < 4
					if inside {
						if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
							t.Errorf("inside lighting output (%d,%d) = %#v, want opaque white", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside lighting output (%d,%d) = %#v, want transparent; larger input must not expand primitive output", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_lighting_named_nonuniform_height_subregion_render_test.go
func TestSVGFilterLightingNamedTurbulenceHeightAndPrimitiveSubregion(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="4" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="8"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
				<defs><filter id="noise-light" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="12" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feTurbulence type="fractalNoise" baseFrequency="0.19 0.13" numOctaves="2" seed="7" result="height-field"/>
					<PRIMITIVE in="height-field" x="3" y="2" width="7" height="7" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="14" height="12" fill="black" filter="url(#noise-light)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 14, Height: 12})
			if err != nil {
				t.Fatalf("Render %s with named non-uniform alpha height field: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 12; y++ {
				for x := 0; x < 14; x++ {
					p := img.RGBAAt(x, y)
					inside := x >= 3 && x < 10 && y >= 2 && y < 9
					if !inside {
						if p.A != 0 {
							t.Errorf("outside %s primitive subregion (%d,%d) = %#v, want transparent", primitiveTag, x, y, p)
						}
						continue
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 255 {
						t.Errorf("inside diffuse subregion (%d,%d) alpha = %d, want 255", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("inside specular subregion (%d,%d) alpha = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
					seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
				}
			}
			if len(seen) < 3 {
				t.Fatalf("%s output has only %d distinct pixels in clipped region; expected non-uniform height-driven lighting", primitiveTag, len(seen))
			}
		})
	}
}

// Source: filter_lighting_named_result_reuse_render_test.go
func TestSVGFilterLightingReadsLatestReusedNamedResultAfterInterveningPrimitives(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><filter id="lighting-result-reuse" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
					<feFlood flood-color="white" x="0" y="0" width="2" height="4" result="height"/>
					<feFlood flood-color="red" x="2" y="0" width="2" height="4" result="intervening"/>
					<feFlood flood-color="white" x="5" y="0" width="2" height="4" result="height"/>
					<PRIMITIVE in="height" x="0" y="0" width="8" height="4" ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect width="8" height="4" fill="black" filter="url(#lighting-result-reuse)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render %s reading a redefined named result: %v", primitiveTag, err)
			}

			latestResultVisible := false
			for y := 0; y < 4; y++ {
				for x := 0; x < 8; x++ {
					pixel := img.RGBAAt(x, y)
					inLatestResult := x >= 5 && x < 7
					if inLatestResult && pixel.A != 0 {
						latestResultVisible = true
					}
					if !inLatestResult && pixel.A != 0 {
						t.Errorf("%s output outside latest height result at (%d,%d) = %#v, want transparent", primitiveTag, x, y, pixel)
					}
				}
			}
			if !latestResultVisible {
				t.Fatalf("%s produced no output from the most recent result named height", primitiveTag)
			}
		})
	}
}

// Source: filter_lighting_named_result_scope_render_test.go
func TestSVGLightingNamedResultCaseSensitivityAndFilterLocalScope(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="2"`
			}
			render := func(defs, target string) []byte {
				t.Helper()
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
					<defs>` + defs + `</defs>` + target + `
				</svg>`
				img, err := Render([]byte(svg), Options{Width: 12, Height: 8})
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}
			makeFilter := func(id, input string) string {
				return `<filter id="` + id + `" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
					<feFlood flood-color="white" x="0" y="0" width="3" height="8" result="Height"/>
					<PRIMITIVE in="` + input + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="25" elevation="60"/>
					</PRIMITIVE>
				</filter>`
			}
			t.Run("result names are case-sensitive", func(t *testing.T) {
				defs := makeFilter("case-sensitive", "height")
				defs = strings.ReplaceAll(defs, "PRIMITIVE", primitiveTag)
				target := `<rect x="0" y="0" width="12" height="8" fill="black" filter="url(#case-sensitive)"/>`
				got := render(defs, target)
				baselineDefs := makeFilter("case-sensitive", "")
				baselineDefs = strings.ReplaceAll(baselineDefs, "PRIMITIVE", primitiveTag)
				want := render(baselineDefs, target)
				if !bytes.Equal(got, want) {
					t.Fatal("lowercase height unexpectedly resolved the result named Height; result identifiers must be case-sensitive")
				}
			})
			t.Run("named results do not leak between filter invocations", func(t *testing.T) {
				producer := `<filter id="producer" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
					<feFlood flood-color="white" result="private-height"/>
					<feOffset dx="0" dy="0"/>
				</filter>`
				consumer := makeFilter("consumer", "private-height")
				consumer = strings.ReplaceAll(consumer, "PRIMITIVE", primitiveTag)
				baseline := makeFilter("consumer", "")
				baseline = strings.ReplaceAll(baseline, "PRIMITIVE", primitiveTag)
				target := `<rect x="0" y="0" width="5" height="8" fill="white" filter="url(#producer)"/>
					<rect x="6" y="0" width="5" height="8" fill="black" filter="url(#consumer)"/>`
				got := render(producer+consumer, target)
				want := render(producer+baseline, target)
				if !bytes.Equal(got, want) {
					t.Fatal("consumer filter resolved a named result created by a different filter invocation")
				}
			})
		})
	}
}

// Source: filter_lighting_negative_fractional_input_origin_render_test.go
func TestSVGFilterLightingNegativeFractionalNamedInputOrigins(t *testing.T) {
	cases := []struct {
		name, x, y, width, height string
	}{
		{name: "negative x origin", x: "-0.75", y: "1.25", width: "3.5", height: "2.5"},
		{name: "negative y origin", x: "1.25", y: "-0.5", width: "2.5", height: "3.5"},
		{name: "negative x and y origins", x: "-0.75", y: "-0.5", width: "3.5", height: "3.5"},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
					<defs>
						<filter id="negative-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="7" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feFlood flood-color="white" x="` + tc.x + `" y="` + tc.y + `" width="` + tc.width + `" height="` + tc.height + `" result="height-map"/>
							<PRIMITIVE in="height-map" x="0" y="0" width="4" height="4" ` + lightingAttrs + `>
								<feDistantLight azimuth="0" elevation="90"/>
							</PRIMITIVE>
						</filter>
					</defs>
					<rect width="8" height="7" fill="black" filter="url(#negative-light-input)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 7; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x < 4 && y < 4
						if inside && got.A != 255 {
							t.Errorf("inside output region (%d,%d) = %#v, want opaque lighting output", x, y, got)
						} else if !inside && got.A != 0 {
							t.Errorf("outside output region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}

// Source: filter_lighting_nested_feimage_background_scope_render_test.go
func TestSVGLightingKeepsCallerBackdropAcrossNestedFeImageFilter(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="2" lighting-color="#e0c080"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="6"`
			}
			render := func(nestedBackdropRead bool) []byte {
				t.Helper()
				innerFilter, nestedFilter := "", ""
				if nestedBackdropRead {
					innerFilter = `<filter id="inner-backdrop">
						<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
						<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
					</filter>`
					nestedFilter = `filter="url(#inner-backdrop)"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
					<defs>
						` + innerFilter + `
						<filter id="outer-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8">
							<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-backdrop"/>
							<feImage href="#nested-target" x="0" y="0" width="10" height="8" result="nested-image"/>
							<PRIMITIVE in="BackgroundAlpha" ` + lightingAttrs + `>
								<feDistantLight azimuth="35" elevation="55"/>
							</PRIMITIVE>
						</filter>
						<rect id="nested-target" width="10" height="8" fill="#80c0e0" ` + nestedFilter + `/>
					</defs>
					<g enable-background="new">
						<rect width="10" height="8" fill="#d04020" opacity="0.55"/>
						<rect width="10" height="8" fill="#204080" filter="url(#outer-filter)"/>
					</g>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 10, Height: 8})
				if err != nil {
					t.Fatalf("Render nested backdrop Lighting fixture: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}

			withNestedBackdropRead := render(true)
			withoutNestedBackdropRead := render(false)
			if !bytes.Equal(withNestedBackdropRead, withoutNestedBackdropRead) {
				t.Fatal("nested feImage filter changed the caller's pinned BackgroundAlpha used by Lighting")
			}
		})
	}
}

// Source: filter_lighting_nested_feimage_scope_render_test.go
func TestSVGLightingNamedResultsAreIsolatedAcrossNestedFeImageFilters(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="white"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="3"`
			}
			render := func(outerLightingInput, innerLightingInput string) []byte {
				t.Helper()
				inner := `<filter id="inner" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
					<PRIMITIVE in="` + innerLightingInput + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
					<feFlood flood-color="white" result="inner-secret"/>
				</filter>`
				outer := `<filter id="outer" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
					<feFlood flood-color="white" result="outer-secret"/>
					<feImage href="#nested-shape" x="0" y="0" width="8" height="8"/>
					<feFlood flood-color="white" result="outer-secret-copy"/>
					<PRIMITIVE in="` + outerLightingInput + `" ` + lightingAttrs + `>
						<feDistantLight azimuth="35" elevation="55"/>
					</PRIMITIVE>
				</filter>`
				inner = strings.ReplaceAll(inner, "PRIMITIVE", primitiveTag)
				outer = strings.ReplaceAll(outer, "PRIMITIVE", primitiveTag)
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs>` + inner + outer + `</defs>
					<rect id="nested-shape" width="8" height="8" fill="#80a0c0" filter="url(#inner)"/>
					<rect width="8" height="8" fill="#406080" filter="url(#outer)"/>
				</svg>`
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render nested feImage filter: %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}

			t.Run("inner filter cannot resolve outer result", func(t *testing.T) {
				got := render("", "outer-secret")
				want := render("", "")
				if !bytes.Equal(got, want) {
					t.Fatal("nested filter resolved a named result belonging to its outer filter invocation")
				}
			})
			t.Run("outer filter cannot resolve inner result", func(t *testing.T) {
				got := render("inner-secret", "")
				want := render("", "")
				if !bytes.Equal(got, want) {
					t.Fatal("outer filter resolved a named result created by nested feImage rendering")
				}
			})
			t.Run("outer result survives nested filter invocation", func(t *testing.T) {
				got := render("outer-secret", "")
				want := render("outer-secret-copy", "")
				if !bytes.Equal(got, want) {
					t.Fatal("nested filter invocation displaced an outer named result that should remain available")
				}
			})
		})
	}
}

// Source: filter_lighting_nonplanar_fractional_anisotropic_reference_test.go
// lightingTestBilinearAlpha independently evaluates a pixel-center bilinear
// sample. The fixture keeps every requested coordinate inside the source.
func lightingTestBilinearAlpha(src *image.RGBA, x, y float64) float64 {
	fx, fy := x-0.5, y-0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	alpha := func(px, py int) float64 {
		return float64(src.RGBAAt(px, py).A) / 255
	}
	a := alpha(x0, y0)*(1-tx) + alpha(x0+1, y0)*tx
	b := alpha(x0, y0+1)*(1-tx) + alpha(x0+1, y0+1)*tx
	return a*(1-ty) + b*ty
}

func TestSVGFilterSurfaceNormalNonPlanarFractionalAnisotropicReference(t *testing.T) {
	bounds := image.Rect(3, 5, 14, 16)
	src := image.NewRGBA(bounds)
	// The cross term makes the local gradient position-dependent.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			u, v := float64(x-bounds.Min.X), float64(y-bounds.Min.Y)
			alpha := 30 + 3*u + 2*v + u*v
			setLightingAlpha(src, x, y, uint8(alpha))
		}
	}

	const (
		x, y        = 8, 10
		kx, ky      = 0.65, 1.35
		surfaceScale = 2.25
	)
	transforms := []struct {
		name string
		m    matrix
	}{
		{"identity", matrix{a: 1, d: 1}},
		{"rotation", matrix{a: 0, b: 1, c: -1, d: 0}},
		{"non-uniform-scale", matrix{a: 2, d: 0.5}},
		{"shear", matrix{a: 1, b: 0.4, c: 0.7, d: 1}},
	}
	for _, test := range transforms {
		t.Run(test.name, func(t *testing.T) {
			m := test.m
			var sumX, sumY float64
			for row := -1; row <= 1; row++ {
				for col := -1; col <= 1; col++ {
					sx := float64(x) + 0.5 + float64(col)*m.a*kx + float64(row)*m.c*ky
					sy := float64(y) + 0.5 + float64(col)*m.b*kx + float64(row)*m.d*ky
					sample := lightingTestBilinearAlpha(src, sx, sy)
					wx := []float64{1, 2, 1}[row+1] * []float64{-1, 0, 1}[col+1]
					wy := []float64{-1, 0, 1}[row+1] * []float64{1, 2, 1}[col+1]
					sumX += wx * sample
					sumY += wy * sample
				}
			}
			du := surfaceScale * sumX / (4 * kx)
			dv := surfaceScale * sumY / (4 * ky)
			got, err := svgFilterSurfaceNormalForTransform(src, x, y, surfaceScale, kx, ky, m)
			if err != nil {
				t.Fatal(err)
			}
			det := m.a*m.d - m.b*m.c
			gx := (m.d*du - m.b*dv) / det
			gy := (-m.c*du + m.a*dv) / det
			want, ok := (svgFilterVector3{x: -gx, y: -gy, z: 1}).normalized()
			if !ok {
				t.Fatal("failed to normalize independently calculated normal")
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal = %+v, independent reference = %+v (du=%v dv=%v)", got, want, du, dv)
			}
		})
	}
}

// Source: filter_lighting_nonuniform_sheared_fractional_height_render_test.go
func TestSVGFilterLightingNonuniformAlphaAcrossShearedFractionalBoundary(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="3" lighting-color="#d08040"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="4"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
				<defs>
					<filter id="sheared-fractional-height" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
						<feTurbulence type="fractalNoise" baseFrequency="0.31 0.23" numOctaves="2" seed="19" result="noise"/>
						<feComponentTransfer in="noise" result="height-map"><feFuncA type="discrete" tableValues="0 0.25 1"/></feComponentTransfer>
						<PRIMITIVE in="height-map" x="0.24" y="0.22" width="0.52" height="0.56" ` + lightingAttrs + `>
							<feDistantLight azimuth="35" elevation="55"/>
						</PRIMITIVE>
					</filter>
				</defs>
				<rect x="2" y="2" width="10" height="8" transform="matrix(1 0 0.35 1 0.25 0.5)" fill="black" filter="url(#sheared-fractional-height)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with non-uniform sheared fractional height field: %v", primitiveTag, err)
			}

			seen := make(map[[4]uint8]bool)
			for y := 0; y < 16; y++ {
				for x := 0; x < 20; x++ {
					p := img.RGBAAt(x, y)
					// The target's sheared bounding box is [2.95,15.75] x
					// [2.5,10.5]. The primitive subregion is strictly inside
					// that box; assert clipping to the target's conservative
					// raster bounds without overfitting fractional edge rounding.
					if p.A != 0 {
						if x < 2 || x >= 16 || y < 2 || y >= 11 {
							t.Errorf("%s leaked outside transformed target bounds at (%d,%d): %#v", primitiveTag, x, y, p)
						}
						seen[[4]uint8{p.R, p.G, p.B, p.A}] = true
					}
					if primitiveTag == "feDiffuseLighting" && p.A != 0 && p.A != 255 {
						t.Errorf("diffuse alpha at (%d,%d) = %d, want opaque when covered", x, y, p.A)
					}
					if primitiveTag == "feSpecularLighting" && p.A != max(p.R, max(p.G, p.B)) {
						t.Errorf("specular alpha at (%d,%d) = %d, want max RGB %d", x, y, p.A, max(p.R, max(p.G, p.B)))
					}
				}
			}
			if len(seen) < 3 {
				t.Fatalf("%s produced %d distinct nontransparent pixels; want height-field variation", primitiveTag, len(seen))
			}
		})
	}
}

// Source: filter_lighting_paint_clip_mask_render_test.go
func TestSVGLightingPaintBuiltinsRespectClipAndMaskAlpha(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-clip-path",
			input: "FillPaint",
			target: `<defs><clipPath id="c"><rect x="2" y="2" width="5" height="7"/></clipPath></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" clip-path="url(#c)" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-alpha-mask",
			input: "StrokePaint",
			target: `<defs><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="5" height="7" fill="white" fill-opacity="0.5"/></mask></defs><path d="M2 5H12" fill="none" stroke="#30b080" stroke-width="5" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-luminance-mask",
			input: "FillPaint",
			target: `<defs><mask id="m" mask-type="luminance" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="5" height="7" fill="#808080"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-clip-and-alpha-mask",
			input: "FillPaint",
			target: `<defs><clipPath id="c"><rect x="2" y="2" width="8" height="7"/></clipPath><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="5" y="2" width="5" height="7" fill="white" fill-opacity="0.4"/></mask></defs><rect x="2" y="2" width="10" height="7" fill="#d06030" stroke="none" clip-path="url(#c)" mask="url(#m)" filter="url(#lighting)"/>`,
		},
		{
			name: "transformed-stroke-alpha-mask",
			input: "StrokePaint",
			target: `<defs><mask id="m" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12"><rect x="2" y="2" width="7" height="7" fill="white" fill-opacity="0.6"/></mask></defs><g transform="translate(1 0) scale(0.9 1)"><path d="M2 5H12" fill="none" stroke="#30b080" stroke-width="5" mask="url(#m)" filter="url(#lighting)"/></g>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting paint input differs from SourceGraphic after clip/mask composition", tc.input)
				}
			})
		}
	}
}

// Source: filter_lighting_paint_fallback_current_color_render_test.go
func TestSVGLightingPaintFallbackCurrentColorMatchesSourceGraphic(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-currentColor-fallback",
			input: "FillPaint",
			target: `<g color="#8040c0"><rect x="2" y="2" width="10" height="7" fill="url(#missing-fill) currentColor" stroke="none" filter="url(#lighting)"/></g>`,
		},
		{
			name: "stroke-currentColor-fallback",
			input: "StrokePaint",
			target: `<g color="#20a060"><path d="M2 5H12" fill="none" stroke="url('#missing-stroke') currentColor" stroke-width="5" filter="url(#lighting)"/></g>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s Lighting %s fallback differs from SourceGraphic", primitive, tc.name)
				}
			})
		}
	}
}

// Source: filter_lighting_paint_fallback_reference_render_test.go
func TestSVGLightingPaintFallbackWithCyclicServersMatchesSourceGraphic(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-cyclic-gradient",
			input: "FillPaint",
			target: `<defs><linearGradient id="a" href="#b"/><linearGradient id="b" href="#a"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#a) #d05030" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-cyclic-gradient",
			input: "StrokePaint",
			target: `<defs><linearGradient id="a" href="#b"/><linearGradient id="b" href="#a"/></defs><path d="M2 5H12" fill="none" stroke="url(#a) #30b080" stroke-width="5" filter="url(#lighting)"/>`,
		},
		{
			name: "fill-cyclic-pattern",
			input: "FillPaint",
			target: `<defs><pattern id="a" href="#b"/><pattern id="b" href="#a"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#a) #d05030" stroke="none" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s fallback paint input differs from SourceGraphic for %s", tc.input, tc.name)
				}
			})
		}
	}
}


func TestSVGLightingResolvedPaintServersOverrideFallback(t *testing.T) {
	cases := []struct {
		name string
		input string
		target string
	}{
		{
			name: "fill-inherited-gradient",
			input: "FillPaint",
			target: `<defs><linearGradient id="base"><stop offset="0" stop-color="#d05030"/><stop offset="1" stop-color="#d05030"/></linearGradient><linearGradient id="paint" href="#base"/></defs><rect x="2" y="2" width="10" height="7" fill="url(#paint) blue" stroke="none" filter="url(#lighting)"/>`,
		},
		{
			name: "stroke-inherited-pattern",
			input: "StrokePaint",
			target: `<defs><pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="#30b080"/></pattern><pattern id="paint" href="#base"/></defs><path d="M2 5H12" fill="none" stroke="url(#paint) blue" stroke-width="5" filter="url(#lighting)"/>`,
		},
	}
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				got := renderLightingPaintAlphaInput(t, primitive, tc.input, tc.target)
				want := renderLightingPaintAlphaInput(t, primitive, "SourceGraphic", tc.target)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s resolved server did not preserve its paint over fallback for %s", tc.input, tc.name)
				}
			})
		}
	}
}

// Source: filter_lighting_parse_test.go
func lightingNode(name string, attrs map[string]string, children ...*svgNode) *svgNode {
	if attrs == nil { attrs = map[string]string{} }
	return &svgNode{name: name, attrs: attrs, children: children}
}

func TestParseSVGFilterLightingDefaultsAndLightSources(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		wantKind string
	}{
		{
			name: "diffuse distant light",
			primitive: lightingNode("feDiffuseLighting", nil,
				lightingNode("metadata", nil, lightingNode("rdf:RDF", nil, lightingNode("rdf:Description", nil))),
				lightingNode("feDistantLight", nil)),
			wantKind: "feDistantLight",
		},
		{
			name: "diffuse point light",
			primitive: lightingNode("feDiffuseLighting", map[string]string{"surfaceScale":"2.5", "diffuseConstant":"0.8", "kernelUnitLength":"2 3"},
				lightingNode("fePointLight", map[string]string{"x":"10", "y":"20", "z":"30"})),
			wantKind: "fePointLight",
		},
		{
			name: "specular spot light",
			primitive: lightingNode("feSpecularLighting", map[string]string{"specularConstant":"0.7", "specularExponent":"24", "lighting-color":"#abcdef"},
				lightingNode("title", nil), lightingNode("feSpotLight", map[string]string{"x":"1", "y":"2", "z":"3", "pointsAtX":"4", "pointsAtY":"5", "pointsAtZ":"6", "specularExponent":"8", "limitingConeAngle":"45"})),
			wantKind: "feSpotLight",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(test.primitive)
			if err != nil { t.Fatal(err) }
			if got.light.kind != test.wantKind { t.Fatalf("light kind = %q, want %q", got.light.kind, test.wantKind) }
			if got.lightingColor == "" { t.Fatal("lighting-color default was not populated") }
		})
	}
}

func TestParseSVGFilterLightingRejectsInvalidContent(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		want string
	}{
		{"missing light", lightingNode("feDiffuseLighting", nil), "requires exactly one"},
		{"duplicate lights", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil), lightingNode("feDistantLight", nil)), "exactly one"},
		{"unknown child", lightingNode("feDiffuseLighting", nil, lightingNode("feUnknownLight", nil)), "lighting child"},
		{"nested light child", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil, lightingNode("g", nil))), "must not contain child"},
		{"negative surface scale", lightingNode("feDiffuseLighting", map[string]string{"surfaceScale":"-1"}, lightingNode("fePointLight", nil)), "surfaceScale"},
		{"negative diffuse constant", lightingNode("feDiffuseLighting", map[string]string{"diffuseConstant":"-0.1"}, lightingNode("fePointLight", nil)), "diffuseConstant"},
		{"specular exponent too high", lightingNode("feSpecularLighting", map[string]string{"specularExponent":"129"}, lightingNode("fePointLight", nil)), "specularExponent"},
		{"zero kernel unit", lightingNode("feDiffuseLighting", map[string]string{"kernelUnitLength":"0"}, lightingNode("fePointLight", nil)), "kernelUnitLength"},
		{"invalid lighting color", lightingNode("feDiffuseLighting", map[string]string{"lighting-color":"not-a-color"}, lightingNode("fePointLight", nil)), "lighting-color"},
		{"distant elevation range", lightingNode("feDiffuseLighting", nil, lightingNode("feDistantLight", map[string]string{"elevation":"91"})), "elevation"},
		{"spot exponent range", lightingNode("feSpecularLighting", nil, lightingNode("feSpotLight", map[string]string{"specularExponent":"0"})), "specularExponent"},
		{"spot cone range", lightingNode("feDiffuseLighting", nil, lightingNode("feSpotLight", map[string]string{"limitingConeAngle":"181"})), "limitingConeAngle"},
		{"non-finite coordinate", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", map[string]string{"x":"NaN"})), "invalid SVG"},
		{"non-SVG hexadecimal number", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", map[string]string{"x":"0x1p2"})), "invalid SVG"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseSVGFilterLighting(test.primitive)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("parseSVGFilterLighting error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestParseSVGFilterLightingRequiresLightingPrimitive(t *testing.T) {
	if _, err := parseSVGFilterLighting(lightingNode("feOffset", nil)); err == nil {
		t.Fatal("expected non-lighting primitive to be rejected")
	}
}

 
func TestParseSVGFilterLightingAcceptsWideSpotCone(t *testing.T) {
	got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
		lightingNode("feSpotLight", map[string]string{"limitingConeAngle": "120"})))
	if err != nil {
		t.Fatal(err)
	}
	if angle := got.light.values["limitingConeAngle"]; angle != 120 {
		t.Fatalf("limitingConeAngle = %v, want 120", angle)
	}
}


func TestParseSVGFilterLightingAppliesNormativeDefaults(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		wantKind string
		wantValues map[string]float64
	}{
		{
			name: "diffuse distant light",
			primitive: lightingNode("feDiffuseLighting", nil, lightingNode("feDistantLight", nil)),
			wantKind: "feDistantLight",
			wantValues: map[string]float64{"azimuth": 0, "elevation": 0},
		},
		{
			name: "diffuse point light",
			primitive: lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil)),
			wantKind: "fePointLight",
			wantValues: map[string]float64{"x": 0, "y": 0, "z": 0},
		},
		{
			name: "specular spot light",
			primitive: lightingNode("feSpecularLighting", nil, lightingNode("feSpotLight", nil)),
			wantKind: "feSpotLight",
			wantValues: map[string]float64{
				"x": 0, "y": 0, "z": 0,
				"pointsAtX": 0, "pointsAtY": 0, "pointsAtZ": 0,
				"specularExponent": 1,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(tc.primitive)
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.surfaceScale != 1 {
				t.Errorf("surfaceScale = %v, want default 1", got.surfaceScale)
			}
			if got.kernelUnitX != 1 || got.kernelUnitY != 1 {
				t.Errorf("kernelUnitLength defaults = (%v,%v), want (1,1)", got.kernelUnitX, got.kernelUnitY)
			}
			if got.lightingColor != "white" {
				t.Errorf("lighting-color default = %q, want white", got.lightingColor)
			}
			if got.light.kind != tc.wantKind {
				t.Fatalf("light kind = %q, want %q", got.light.kind, tc.wantKind)
			}
			for key, want := range tc.wantValues {
				if value, ok := got.light.values[key]; !ok || value != want {
					t.Errorf("light %s = %v (present %v), want %v", key, value, ok, want)
				}
			}
			if _, exists := got.light.values["limitingConeAngle"]; exists {
				t.Error("omitted limitingConeAngle must remain absent, not become an explicit zero-degree cone")
			}
			if tc.primitive.name == "feDiffuseLighting" {
				if got.diffuseConstant != 1 {
					t.Errorf("diffuseConstant default = %v, want 1", got.diffuseConstant)
				}
			}
			if tc.wantKind == "feSpecularLighting" {
				if got.specularConstant != 1 || got.specularExponent != 1 {
					t.Errorf("specular defaults = constant %v, exponent %v; want (1,1)", got.specularConstant, got.specularExponent)
				}
			}
		})
	}
}


func TestParseSVGFilterLightingDistinguishesOmittedAndZeroLimitingCone(t *testing.T) {
	parse := func(attrs map[string]string) svgFilterLightingParameters {
		t.Helper()
		got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
			lightingNode("feSpotLight", attrs)))
		if err != nil {
			t.Fatalf("parseSVGFilterLighting(%v): %v", attrs, err)
		}
		return got
	}

	omitted := parse(nil)
	if _, exists := omitted.light.values["limitingConeAngle"]; exists {
		t.Fatal("omitted limitingConeAngle must not create a limiting cone")
	}

	explicitZero := parse(map[string]string{"limitingConeAngle": "0"})
	if angle, exists := explicitZero.light.values["limitingConeAngle"]; !exists || angle != 0 {
		t.Fatalf("explicit limitingConeAngle=0 stored as (%v, present %v), want (0, true)", angle, exists)
	}

	explicitMaximum := parse(map[string]string{"limitingConeAngle": "180"})
	if angle, exists := explicitMaximum.light.values["limitingConeAngle"]; !exists || angle != 180 {
		t.Fatalf("explicit limitingConeAngle=180 stored as (%v, present %v), want (180, true)", angle, exists)
	}
}


func TestParseSVGFilterLightingExpandsKernelUnitLengthComponents(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX, wantY float64
	}{
		{name: "single value expands to both axes", raw: "1.25", wantX: 1.25, wantY: 1.25},
		{name: "comma-separated anisotropic values", raw: "0.5, 2.75", wantX: 0.5, wantY: 2.75},
		{name: "whitespace-separated anisotropic values", raw: "0.75 3.5", wantX: 0.75, wantY: 3.5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting",
				map[string]string{"kernelUnitLength": tc.raw},
				lightingNode("feDistantLight", nil)))
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.kernelUnitX != tc.wantX || got.kernelUnitY != tc.wantY {
				t.Fatalf("kernelUnitLength = (%v,%v), want (%v,%v)", got.kernelUnitX, got.kernelUnitY, tc.wantX, tc.wantY)
			}
		})
	}
}


func TestParseSVGFilterDistantLightAcceptsAzimuthWrapAndElevationEndpoints(t *testing.T) {
	tests := []struct {
		name string
		azimuth, elevation string
		wantAzimuth, wantElevation float64
	}{
		{name: "negative multi-turn azimuth and lower elevation endpoint", azimuth: "-720", elevation: "-90", wantAzimuth: -720, wantElevation: -90},
		{name: "wrapped azimuth and upper elevation endpoint", azimuth: "450", elevation: "90", wantAzimuth: 450, wantElevation: 90},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
				lightingNode("feDistantLight", map[string]string{
					"azimuth": tc.azimuth, "elevation": tc.elevation,
				})))
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.light.values["azimuth"] != tc.wantAzimuth || got.light.values["elevation"] != tc.wantElevation {
				t.Fatalf("DistantLight angles = (%v,%v), want (%v,%v)",
					got.light.values["azimuth"], got.light.values["elevation"], tc.wantAzimuth, tc.wantElevation)
			}
		})
	}
}


func TestParseSVGFilterLightingAcceptsInertAnimationChildrenOnLightSource(t *testing.T) {
	for _, name := range []string{"feDistantLight", "fePointLight", "feSpotLight"} {
		t.Run(name, func(t *testing.T) {
			light := lightingNode(name, nil,
				lightingNode("title", nil),
				lightingNode("animate", map[string]string{"attributeName": "x"}),
				lightingNode("script", nil),
				lightingNode("set", map[string]string{"attributeName": "y"}))
			primitive := lightingNode("feDiffuseLighting", nil, light)
			if _, err := parseSVGFilterLighting(primitive); err != nil {
				t.Fatalf("expected permitted inert light-source children: %v", err)
			}
		})
	}
}

func TestParseSVGFilterLightingRejectsUnsupportedLightSourceChild(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("fePointLight", nil, lightingNode("feOffset", nil)))
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected unsupported light-source child to be rejected")
	}
}

func TestParseSVGFilterLightingRejectsAnimationDirectlyOnPrimitive(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("animate", nil),
		lightingNode("fePointLight", nil))
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected animation directly inside lighting primitive to be rejected")
	}
}
