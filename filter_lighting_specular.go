package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// renderSVGFilterSpecularLighting evaluates the SVG specular-lighting
// primitive. The output is a premultiplied highlight surface: its alpha is
// the maximum straight-color component, as required by SVG lighting filters.
func renderSVGFilterSpecularLighting(dst, src *image.RGBA, parameters svgFilterLightingParameters, transform matrix, colorSpace string) error {
	return renderSVGFilterSpecularLightingInternal(dst, src, parameters, transform, colorSpace, true)
}

// The internal variant can skip cloning only when the caller supplies a stable source
// snapshot whose allocation is accounted for by the filter pipeline.
func renderSVGFilterSpecularLightingInternal(dst, src *image.RGBA, parameters svgFilterLightingParameters, transform matrix, colorSpace string, snapshotSource bool) error {
	if dst == nil || src == nil {
		return fmt.Errorf("SVG specular lighting requires input and output surfaces")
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
		for i := range lightRGB { lightRGB[i] = srgbToLinear(lightRGB[i]) }
	}

	var distant, point, spotTarget svgFilterVector3
	var spotExponent float64
	var limitingCone *float64
	switch parameters.light.kind {
	case "feDistantLight":
		var err error
		distant, err = svgFilterDistantLightDirection(parameters.light.values["azimuth"], parameters.light.values["elevation"])
		if err != nil { return err }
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
			if angle, ok := values["limitingConeAngle"]; ok { limitingCone = &angle }
		}
	default:
		return fmt.Errorf("unsupported SVG lighting source %q", parameters.light.kind)
	}

	if err := validateSVGFilterLightingCoefficients(0, parameters.specularConstant, parameters.specularExponent, false); err != nil {
		return err
	}
	if parameters.light.kind != "feDistantLight" {
		if err := validateSVGFilterLightPosition(point); err != nil {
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
	viewer := svgFilterVector3{z: 1}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := dst.PixOffset(x, y)
			dst.Pix[offset], dst.Pix[offset+1], dst.Pix[offset+2], dst.Pix[offset+3] = 0, 0, 0, 0
			normal, err := svgFilterSurfaceNormalForTransform(src, x, y, parameters.surfaceScale, kernelUnitX, kernelUnitY, transform)
			if err != nil { return err }
			surface := svgFilterVector3{x: float64(x) + 0.5, y: float64(y) + 0.5, z: svgFilterAlphaHeightAt(src, float64(x)+0.5, float64(y)+0.5, parameters.surfaceScale)}
			direction := distant
			spotFactor := 1.0
			if parameters.light.kind != "feDistantLight" {
				var ok bool
				direction, _, ok = svgFilterPointLightDirection(point, surface)
				if !ok { continue }
				if parameters.light.kind == "feSpotLight" {
					spotFactor, err = svgFilterSpotLightPixelFactor(src, x, y, parameters.surfaceScale, point, spotTarget, spotExponent, limitingCone)
					if err != nil { return err }
				}
			}
			halfVector, ok := (svgFilterVector3{x: direction.x+viewer.x, y: direction.y+viewer.y, z: direction.z+viewer.z}).normalized()
			if !ok { continue }
			highlight := parameters.specularConstant * math.Pow(math.Max(0, normal.dot(halfVector)), parameters.specularExponent) * spotFactor
			// A very large but finite specularConstant can overflow the
			// intermediate highlight to +Inf. That represents a saturated
			// highlight, not an invalid/transparent sample. NaN remains invalid.
			if math.IsNaN(highlight) || highlight <= 0 { continue }
			var straight [3]float64
			for channel := range straight {
				value := math.Min(1, lightRGB[channel]*highlight)
				if colorSpace == "linearRGB" { value = linearToSRGB(value) }
				straight[channel] = math.Max(0, math.Min(1, value))
			}
			alpha := math.Max(straight[0], math.Max(straight[1], straight[2]))
			if alpha <= 0 { continue }
			// The specular equations already produce the premultiplied
			// output channels S_r/S_g/S_b (each is <= S_a). Do not multiply
			// them by S_a again: doing so double-premultiplies the highlight.
			for channel := range straight {
				dst.Pix[offset+channel] = filterByte(straight[channel] * 255)
			}
			dst.Pix[offset+3] = filterByte(alpha * 255)
		}
	}
	return nil
}
