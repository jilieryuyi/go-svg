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
		distant, err = svgFilterTransformDistantLightDirection(distant, transform)
		if err != nil {
			return err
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
	kernelUnitX, kernelUnitY, err := svgFilterLightingKernelUnits(parameters, transform)
	if err != nil {
		return err
	}
	if err := validateSVGFilterLightingSampling(parameters.surfaceScale, kernelUnitX, kernelUnitY); err != nil {
		return err
	}
	if parameters.light.kind == "feSpotLight" {
		if err := validateSVGFilterSpotLight(spotExponent, limitingCone, point, spotTarget); err != nil {
			return err
		}
	}

	// Snapshot before the first destination write so overlapping source/output
	// pixel storage cannot corrupt subsequent neighborhood height samples.
	var sourceErr error
	src, sourceErr = prepareSVGFilterLightingSource(src, dst.Bounds(), snapshotSource)
	if sourceErr != nil {
		return sourceErr
	}

	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := dst.PixOffset(x, y)
			// SVG diffuse lighting defines an opaque output; a back-facing or
			// zero-intensity sample is opaque black, not transparent.
			dst.Pix[offset], dst.Pix[offset+1], dst.Pix[offset+2], dst.Pix[offset+3] = 0, 0, 0, 255
			normal, err := svgFilterSurfaceNormalForTransform(src, x, y, parameters.surfaceScale, kernelUnitX, kernelUnitY, transform)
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


// renderSVGFilterLightingLatticeInternal evaluates Diffuse or Specular Lighting
// on the affine sampling lattice. heightMap and latticeOutput are caller-owned
// budgeted surfaces; dst is only modified after the lattice result is complete
// and output-coordinate preflight succeeds.
func renderSVGFilterLightingLatticeInternal(dst, src *image.RGBA, parameters svgFilterLightingParameters, transform matrix, colorSpace string, specular bool, lattice svgFilterLightingSamplingLattice, heightMap, latticeOutput *image.RGBA) error {
	if dst == nil || src == nil || heightMap == nil || latticeOutput == nil {
		return fmt.Errorf("SVG Lighting lattice renderer requires all surfaces")
	}
	rasterBounds := dst.Bounds()
	if rasterBounds.Empty() || heightMap.Bounds() != lattice.bounds ||
		latticeOutput.Bounds() != lattice.bounds || !lattice.latticeToRaster.finite() ||
		!lattice.rasterToLattice.finite() {
		return fmt.Errorf("invalid SVG Lighting lattice renderer geometry")
	}
	if err := validateSVGFilterLightingTransform(transform); err != nil {
		return err
	}
	parsed := parseColor(parameters.lightingColor)
	if parsed == nil {
		return fmt.Errorf("invalid SVG lighting color")
	}
	lightColor := color.NRGBAModel.Convert(parsed).(color.NRGBA)
	lightRGB := [3]float64{float64(lightColor.R) / 255, float64(lightColor.G) / 255, float64(lightColor.B) / 255}
	if colorSpace == "linearRGB" {
		for i := range lightRGB {
			lightRGB[i] = srgbToLinear(lightRGB[i])
		}
	}

	var distant, point, spotTarget svgFilterVector3
	var spotExponent float64
	var limitingCone *float64
	switch parameters.light.kind {
	case "feDistantLight":
		var err error
		distant, err = svgFilterDistantLightDirection(parameters.light.values["azimuth"], parameters.light.values["elevation"])
		if err != nil {
			return err
		}
		distant, err = svgFilterTransformDistantLightDirection(distant, transform)
		if err != nil {
			return err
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
	if specular {
		if err := validateSVGFilterLightingCoefficients(0, parameters.specularConstant, parameters.specularExponent, false); err != nil {
			return err
		}
	} else if err := validateSVGFilterLightingCoefficients(parameters.diffuseConstant, 0, 0, true); err != nil {
		return err
	}
	if parameters.light.kind != "feDistantLight" {
		if err := validateSVGFilterLightPosition(point); err != nil {
			return err
		}
	}
	if parameters.light.kind == "feSpotLight" {
		if err := validateSVGFilterSpotLight(spotExponent, limitingCone, point, spotTarget); err != nil {
			return err
		}
	}
	kernelUnitX, kernelUnitY, err := svgFilterLightingKernelUnits(parameters, transform)
	if err != nil {
		return err
	}
	if err := validateSVGFilterLightingSampling(parameters.surfaceScale, kernelUnitX, kernelUnitY); err != nil {
		return err
	}
	if err := resampleSVGFilterLightingHeightMap(heightMap, src, lattice); err != nil {
		return err
	}

	viewer := svgFilterVector3{z: 1}
	for y := lattice.bounds.Min.Y; y < lattice.bounds.Max.Y; y++ {
		for x := lattice.bounds.Min.X; x < lattice.bounds.Max.X; x++ {
			offset := latticeOutput.PixOffset(x, y)
			if specular {
				latticeOutput.Pix[offset], latticeOutput.Pix[offset+1], latticeOutput.Pix[offset+2], latticeOutput.Pix[offset+3] = 0, 0, 0, 0
			} else {
				latticeOutput.Pix[offset], latticeOutput.Pix[offset+1], latticeOutput.Pix[offset+2], latticeOutput.Pix[offset+3] = 0, 0, 0, 255
			}
			normal, normalErr := svgFilterLightingLatticeSurfaceNormal(heightMap, x, y, parameters.surfaceScale, lattice)
			if normalErr != nil {
				return normalErr
			}
			surface, surfaceErr := svgFilterLightingLatticeSurfacePoint(heightMap, x, y, parameters.surfaceScale, lattice)
			if surfaceErr != nil {
				return surfaceErr
			}
			direction := distant
			spotFactor := 1.0
			if parameters.light.kind != "feDistantLight" {
				var ok bool
				direction, _, ok = svgFilterPointLightDirection(point, surface)
				if !ok {
					continue
				}
				if parameters.light.kind == "feSpotLight" {
					spotFactor, err = svgFilterSpotLightLatticePixelFactor(heightMap, x, y, parameters.surfaceScale, point, spotTarget, spotExponent, limitingCone, lattice)
					if err != nil {
						return err
					}
				}
			}
			if !specular {
				intensity := parameters.diffuseConstant * math.Max(0, normal.dot(direction)) * spotFactor
				if intensity <= 0 {
					continue
				}
				for channel := 0; channel < 3; channel++ {
					value := lightRGB[channel] * intensity
					if colorSpace == "linearRGB" {
						value = linearToSRGB(value)
					}
					latticeOutput.Pix[offset+channel] = filterByte(value * 255)
				}
				latticeOutput.Pix[offset+3] = 255
				continue
			}
			halfVector, ok := (svgFilterVector3{x: direction.x + viewer.x, y: direction.y + viewer.y, z: direction.z + viewer.z}).normalized()
			if !ok {
				continue
			}
			highlight := parameters.specularConstant * math.Pow(math.Max(0, normal.dot(halfVector)), parameters.specularExponent) * spotFactor
			if math.IsNaN(highlight) || highlight <= 0 {
				continue
			}
			var straight [3]float64
			for channel := range straight {
				value := math.Min(1, lightRGB[channel]*highlight)
				if colorSpace == "linearRGB" {
					value = linearToSRGB(value)
				}
				straight[channel] = math.Max(0, math.Min(1, value))
			}
			alpha := math.Max(straight[0], math.Max(straight[1], straight[2]))
			if alpha <= 0 {
				continue
			}
			// S_r/S_g/S_b are the already-scaled specular output
			// channels. Store them directly in premultiplied RGBA; multiplying
			// by S_a here would apply alpha twice.
			for channel := range straight {
				latticeOutput.Pix[offset+channel] = filterByte(straight[channel] * 255)
			}
			latticeOutput.Pix[offset+3] = filterByte(alpha * 255)
		}
	}
	target := dst.SubImage(rasterBounds).(*image.RGBA)
	if err := resampleSVGFilterLightingResult(target, latticeOutput, rasterBounds, lattice); err != nil {
		return err
	}
	if !specular {
		// Diffuse Lighting is opaque even when the interpolated lattice
		// footprint touches transparent samples beyond its rectangular bounds.
		for y := rasterBounds.Min.Y; y < rasterBounds.Max.Y; y++ {
			for x := rasterBounds.Min.X; x < rasterBounds.Max.X; x++ {
				target.Pix[target.PixOffset(x, y)+3] = 255
			}
		}
	}
	return nil
}
