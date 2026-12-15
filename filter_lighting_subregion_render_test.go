package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterDiffuseLightingHonorsNamedInputAndPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="white" result="height"/>
			<feDiffuseLighting in="height" x="2" y="2" width="3" height="3" surfaceScale="1" diffuseConstant="1" lighting-color="#ff8040">
				<feDistantLight azimuth="0" elevation="90"/>
			</feDiffuseLighting>
		</filter></defs>
		<rect width="8" height="8" fill="black" filter="url(#light)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render diffuse lighting with named input and subregion: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 5 && y >= 2 && y < 5
			if inside {
				if got.R != 255 || got.G < 126 || got.G > 130 || got.B < 62 || got.B > 66 || got.A != 255 {
					t.Errorf("inside diffuse-lighting subregion (%d,%d) = %#v, want opaque #ff8040", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("outside diffuse-lighting subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="white" result="height"/>
			<feSpecularLighting in="height" x="2" y="2" width="3" height="3" surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="#ffffff">
				<feDistantLight azimuth="0" elevation="90"/>
			</feSpecularLighting>
		</filter></defs>
		<rect width="8" height="8" fill="black" filter="url(#light)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render specular lighting with named input and subregion: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 5 && y >= 2 && y < 5
			if inside {
				if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
					t.Errorf("inside specular-lighting subregion (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("outside specular-lighting subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


func TestSVGFilterDiffuseLightingPreservesFractionalPrimitiveRegionBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="white" result="height"/>
			<feDiffuseLighting in="height" x="2.25" y="1.5" width="3.5" height="4.25" surfaceScale="1" diffuseConstant="1" lighting-color="#ffffff">
				<feDistantLight azimuth="0" elevation="90"/>
			</feDiffuseLighting>
		</filter></defs>
		<rect width="8" height="8" fill="black" filter="url(#light)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render diffuse lighting with fractional primitive region: %v", err)
	}
	// The transformed floating-point region [2.25,5.75) × [1.5,5.75)
	// is conservatively raster-bounded with floor(min) and ceil(max).
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 6 && y >= 1 && y < 6
			if inside {
				if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
					t.Errorf("inside fractional diffuse subregion (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("outside fractional diffuse subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterSpecularLightingPreservesFractionalPrimitiveRegionBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="white" result="height"/>
			<feSpecularLighting in="height" x="2.25" y="1.5" width="3.5" height="4.25" surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="#ffffff">
				<feDistantLight azimuth="0" elevation="90"/>
			</feSpecularLighting>
		</filter></defs>
		<rect width="8" height="8" fill="black" filter="url(#light)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render specular lighting with fractional primitive region: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 6 && y >= 1 && y < 6
			if inside {
				if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
					t.Errorf("inside fractional specular subregion (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("outside fractional specular subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


func TestSVGFilterLightingPrimitiveRegionObjectBoundingBoxAndPercentages(t *testing.T) {
	tests := []struct {
		name, primitiveUnits, x, y, width, height string
		minX, minY, maxX, maxY int
	}{
		{
			name: "objectBoundingBox fractions", primitiveUnits: "objectBoundingBox",
			x: "0.25", y: "0.25", width: "0.5", height: "0.5",
			minX: 2, minY: 2, maxX: 6, maxY: 6,
		},
		{
			name: "objectBoundingBox percentages", primitiveUnits: "objectBoundingBox",
			x: "25%", y: "25%", width: "50%", height: "50%",
			minX: 2, minY: 2, maxX: 6, maxY: 6,
		},
		{
			name: "userSpaceOnUse percentages", primitiveUnits: "userSpaceOnUse",
			x: "25%", y: "12.5%", width: "50%", height: "62.5%",
			minX: 2, minY: 1, maxX: 6, maxY: 6,
		},
	}

	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range tests {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="` + tc.primitiveUnits + `">
						<feFlood flood-color="white" result="height"/>
						<PRIMITIVE in="height" x="` + tc.x + `" y="` + tc.y + `" width="` + tc.width + `" height="` + tc.height + `" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect x="1" y="1" width="6" height="6" fill="black" filter="url(#light)"/>
				</svg>`)
				// Keep the fixture's primitive name explicit while sharing the
				// expected region matrix between the two lighting implementations.
				svg := strings.ReplaceAll(string(source), "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render %s with %s primitive region: %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= tc.minX && x < tc.maxX && y >= tc.minY && y < tc.maxY
						if inside {
							if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
								t.Errorf("inside region (%d,%d) = %#v, want opaque white", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}


func TestSVGFilterLightingObjectBoundingBoxPrimitiveRegionUnderTargetTransforms(t *testing.T) {
	transforms := []struct {
		name, value string
		minX, minY, maxX, maxY int
	}{
		{name: "translation", value: "translate(2 1)", minX: 6, minY: 5, maxX: 10, maxY: 9},
		{name: "quarter-turn", value: "translate(16 0) rotate(90)", minX: 8, minY: 4, maxX: 12, maxY: 8},
		{name: "non-uniform-scale", value: "scale(1.5 1.25)", minX: 6, minY: 5, maxX: 12, maxY: 10},
		{name: "shear", value: "matrix(1 0.25 0.5 1 0 0)", minX: 6, minY: 5, maxX: 12, maxY: 10},
		{name: "fractional-translation", value: "translate(0.5 0.25)", minX: 4, minY: 4, maxX: 9, maxY: 9},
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
					<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox">
						<feFlood flood-color="white" result="height"/>
						<PRIMITIVE in="height" x="0.25" y="0.25" width="0.5" height="0.5" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect x="2" y="2" width="8" height="8" transform="` + transform.value + `" fill="black" filter="url(#light)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
				if err != nil {
					t.Fatalf("Render %s with %s target transform: %v", primitiveTag, transform.name, err)
				}
				for y := 0; y < 16; y++ {
					for x := 0; x < 16; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= transform.minX && x < transform.maxX && y >= transform.minY && y < transform.maxY
						if inside {
							if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
								t.Errorf("inside transformed region (%d,%d) = %#v, want opaque white", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside transformed region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}


func TestSVGFilterLightingOmittedPrimitiveRegionInheritsNamedInputUnderTransform(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox">
					<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height"/>
					<PRIMITIVE in="height" ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect x="2" y="2" width="8" height="8" transform="translate(2 1)" fill="black" filter="url(#light)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with omitted region inheriting named input: %v", primitiveTag, err)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 6 && x < 10 && y >= 5 && y < 9
					if inside {
						if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
							t.Errorf("inside inherited named-input region (%d,%d) = %#v, want opaque white", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside inherited named-input region (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

func TestSVGFilterLightingOmittedPrimitiveRegionInheritsCurrentInputUnderTransform(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox">
					<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5"/>
					<PRIMITIVE ` + lightingAttrs + `>
						<feDistantLight azimuth="0" elevation="90"/>
					</PRIMITIVE>
				</filter></defs>
				<rect x="2" y="2" width="8" height="8" transform="translate(2 1)" fill="black" filter="url(#light)"/>
			</svg>`
			svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
			img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render %s with omitted region inheriting current input: %v", primitiveTag, err)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 6 && x < 10 && y >= 5 && y < 9
					if inside {
						if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
							t.Errorf("inside inherited current-input region (%d,%d) = %#v, want opaque white", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("outside inherited current-input region (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}


func TestSVGFilterLightingPartiallyOmittedPrimitiveRegionInheritsInputBounds(t *testing.T) {
	tests := []struct {
		name string
		attrs string
		minX, minY, maxX, maxY int
	}{
		{name: "only x explicit", attrs: `x="0"`, minX: 4, minY: 5, maxX: 8, maxY: 9},
		{name: "only y explicit", attrs: `y="0"`, minX: 6, minY: 3, maxX: 10, maxY: 7},
		{name: "only width explicit", attrs: `width="0.25"`, minX: 6, minY: 5, maxX: 8, maxY: 9},
		{name: "only height explicit", attrs: `height="0.25"`, minX: 6, minY: 5, maxX: 10, maxY: 7},
		{name: "x and width explicit", attrs: `x="0" width="0.25"`, minX: 4, minY: 5, maxX: 6, maxY: 9},
		{name: "y and height explicit", attrs: `y="0" height="0.25"`, minX: 6, minY: 3, maxX: 10, maxY: 5},
	}
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, tc := range tests {
			t.Run(primitiveTag+"/"+tc.name, func(t *testing.T) {
				lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
				if primitiveTag == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
					<defs><filter id="light" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16" primitiveUnits="objectBoundingBox">
						<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height"/>
						<PRIMITIVE in="height" ` + tc.attrs + ` ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect x="2" y="2" width="8" height="8" transform="translate(2 1)" fill="black" filter="url(#light)"/>
				</svg>`
				svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
				img, err := Render([]byte(svg), Options{Width: 16, Height: 16})
				if err != nil {
					t.Fatalf("Render %s with partially omitted region (%s): %v", primitiveTag, tc.name, err)
				}
				for y := 0; y < 16; y++ {
					for x := 0; x < 16; x++ {
						got := img.RGBAAt(x, y)
						inside := x >= tc.minX && x < tc.maxX && y >= tc.minY && y < tc.maxY
						if inside {
							if got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
								t.Errorf("inside partial inherited region (%d,%d) = %#v, want opaque white", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside partial inherited region (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			})
		}
	}
}
