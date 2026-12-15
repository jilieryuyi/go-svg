package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// renderSVGFilterDiffuseLighting evaluates the SVG 1.1 diffuse-lighting
// primitive into a premultiplied RGBA surface. Light coordinates are mapped
// through the target transform; alpha, rather than source RGB, is the height
// field. The caller applies the primitive subregion after this function.
func renderSVGFilterDiffuseLighting(dst, src *image.RGBA, parameters svgFilterLightingParameters, transform matrix, colorSpace string) error {
	return renderSVGFilterDiffuseLightingInternal(dst, src, parameters, transform, colorSpace, true)
}

// The internal variant can skip cloning only when the caller supplies a stable source
// snapshot whose allocation is accounted for by the filter pipeline.
func renderSVGFilterDiffuseLightingInternal(dst, src *image.RGBA, parameters svgFilterLightingParameters, transform matrix, colorSpace string, snapshotSource bool) error {
	if dst == nil || src == nil {
		return fmt.Errorf("SVG diffuse lighting requires input and output surfaces")
	}
	if err := validateSVGFilterLightingTransform(transform); err != nil {
		return err
	}
	parsed := parseColor(parameters.lightingColor)
	if parsed == nil {
		return fmt.Errorf("invalid SVG lighting color")
	}
	lightColor := color.NRGBAModel.Convert(parsed).(color.NRGBA)
	lightRGB := [3]float64{
		float64(lightColor.R) / 255,
		float64(lightColor.G) / 255,
		float64(lightColor.B) / 255,
	}
	if colorSpace == "linearRGB" {
		for i := range lightRGB {
			lightRGB[i] = srgbToLinear(lightRGB[i])
		}
	}

	var distant svgFilterVector3
	var point, spotTarget svgFilterVector3
	var spotExponent float64
	var limitingCone *float64
	switch parameters.light.kind {
	case "feDistantLight":
		var err error
		distant, err = svgFilterDistantLightDirection(
			parameters.light.values["azimuth"],
			parameters.light.values["elevation"],
		)
		if err != nil {
			return err
		}
		distant = svgFilterVector3{
			x: transform.a*distant.x + transform.c*distant.y,
			y: transform.b*distant.x + transform.d*distant.y,
			z: distant.z,
		}
		var ok bool
		distant, ok = distant.normalized()
		if !ok {
			return fmt.Errorf("invalid transformed SVG distant-light direction")
		}
	case "fePointLight", "feSpotLight":
		values := parameters.light.values
		px, py := transform.point(values["x"], values["y"])
		point = svgFilterVector3{x: px, y: py, z: values["z"]}
		if parameters.light.kind == "feSpotLight" {
			tx, ty := transform.point(values["pointsAtX"], values["pointsAtY"])
			spotTarget = svgFilterVector3{x: tx, y: ty, z: values["pointsAtZ"]}
			spotExponent = values["specularExponent"]
			if angle, ok := values["limitingConeAngle"]; ok {
				limitingCone = &angle
			}
		}
	default:
		return fmt.Errorf("unsupported SVG lighting source %q", parameters.light.kind)
	}

	if err := validateSVGFilterLightingCoefficients(parameters.diffuseConstant, 0, 0, true); err != nil {
		return err
	}
	if parameters.light.kind != "feDistantLight" {
		if err := validateSVGFilterLightPosition(point); err != nil {
			return err
		}
	}

	// Convert kernel-unit distances from user units to device-pixel spacing.
	// Separate axis magnitudes preserve non-uniform scale without pretending
	// that the transformed raster grid is isotropic.
	if err := validateSVGFilterLightingSampling(parameters.surfaceScale, parameters.kernelUnitX, parameters.kernelUnitY); err != nil {
		return err
	}
	if parameters.light.kind == "feSpotLight" {
		if err := validateSVGFilterSpotLight(spotExponent, limitingCone, point, spotTarget); err != nil {
			return err
		}
	}

	// Snapshot before the first destination write so overlapping source/output
	// pixel storage cannot corrupt subsequent neighborhood height samples.
	if snapshotSource {
		src = cloneSVGFilterLightingSource(src)
	}

	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := dst.PixOffset(x, y)
			// SVG diffuse lighting defines an opaque output; a back-facing or
			// zero-intensity sample is opaque black, not transparent.
			dst.Pix[offset], dst.Pix[offset+1], dst.Pix[offset+2], dst.Pix[offset+3] = 0, 0, 0, 255
			normal, err := svgFilterSurfaceNormalForTransform(src, x, y, parameters.surfaceScale, parameters.kernelUnitX, parameters.kernelUnitY, transform)
			if err != nil {
				return err
			}
			surface := svgFilterVector3{x: float64(x) + 0.5, y: float64(y) + 0.5, z: svgFilterAlphaHeightAt(src, float64(x)+0.5, float64(y)+0.5, parameters.surfaceScale)}
			var direction svgFilterVector3
			spotFactor := 1.0
			if parameters.light.kind == "feDistantLight" {
				direction = distant
			} else {
				var ok bool
				direction, _, ok = svgFilterPointLightDirection(point, surface)
				if !ok {
					// A coincident point light has no defined direction and
					// contributes no diffuse energy at this sample.
					continue
				}
				if parameters.light.kind == "feSpotLight" {
					spotFactor, err = svgFilterSpotLightPixelFactor(src, x, y, parameters.surfaceScale, point, spotTarget, spotExponent, limitingCone)
					if err != nil {
						return err
					}
				}
			}
			intensity := parameters.diffuseConstant * math.Max(0, normal.dot(direction)) * spotFactor
			if intensity <= 0 {
				continue
			}
			intensity = math.Min(1, intensity)
			for channel := 0; channel < 3; channel++ {
				value := lightRGB[channel] * intensity
				if colorSpace == "linearRGB" {
					value = linearToSRGB(value)
				}
				dst.Pix[offset+channel] = filterByte(value * 255)
			}
			dst.Pix[offset+3] = 255
		}
	}
	return nil
}
