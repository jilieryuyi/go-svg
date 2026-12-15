package svg2image

import (
	"fmt"
	"image"
	"math"
)

type svgFilterVector3 struct {
	x, y, z float64
}

func (v svgFilterVector3) dot(other svgFilterVector3) float64 {
	return v.x*other.x + v.y*other.y + v.z*other.z
}

func (v svgFilterVector3) length() float64 {
	return math.Sqrt(v.dot(v))
}

func (v svgFilterVector3) normalized() (svgFilterVector3, bool) {
	length := v.length()
	if !finiteMatrixValue(length) || length <= 1e-12 {
		return svgFilterVector3{}, false
	}
	return svgFilterVector3{x: v.x / length, y: v.y / length, z: v.z / length}, true
}

func subtractSVGFilterVectors(a, b svgFilterVector3) svgFilterVector3 {
	return svgFilterVector3{x: a.x - b.x, y: a.y - b.y, z: a.z - b.z}
}

// svgFilterAlphaHeight samples the alpha channel as a normalized height map.
// Coordinates outside the source use transparent black, matching filter input
// sampling rather than clamping the edge to an opaque pixel.
func svgFilterAlphaHeight(src *image.RGBA, x, y int, surfaceScale float64) float64 {
	if src == nil || !finiteMatrixValue(surfaceScale) || surfaceScale < 0 || !image.Pt(x, y).In(src.Bounds()) {
		return 0
	}
	offset := src.PixOffset(x, y)
	return float64(src.Pix[offset+3]) / 255 * surfaceScale
}

// svgFilterSurfaceNormal computes a normalized normal from central alpha
// differences. kernelUnitLength is expressed in user-space units per sample.
func svgFilterSurfaceNormal(src *image.RGBA, x, y int, surfaceScale, kernelUnitX, kernelUnitY float64) (svgFilterVector3, error) {
	if src == nil {
		return svgFilterVector3{}, fmt.Errorf("nil SVG filter height map")
	}
	if !finiteMatrixValue(surfaceScale) || surfaceScale < 0 ||
		!finiteMatrixValue(kernelUnitX) || !finiteMatrixValue(kernelUnitY) ||
		kernelUnitX <= 0 || kernelUnitY <= 0 {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG filter surface-normal parameters")
	}
	if !image.Pt(x, y).In(src.Bounds()) {
		return svgFilterVector3{}, fmt.Errorf("SVG filter normal sample outside source bounds")
	}
	left := svgFilterAlphaHeight(src, x-1, y, surfaceScale)
	right := svgFilterAlphaHeight(src, x+1, y, surfaceScale)
	top := svgFilterAlphaHeight(src, x, y-1, surfaceScale)
	bottom := svgFilterAlphaHeight(src, x, y+1, surfaceScale)
	dx := (right - left) / (2 * kernelUnitX)
	dy := (bottom - top) / (2 * kernelUnitY)
	normal, ok := (svgFilterVector3{x: -dx, y: -dy, z: 1}).normalized()
	if !ok {
		return svgFilterVector3{}, fmt.Errorf("unable to normalize SVG filter surface normal")
	}
	return normal, nil
}

func svgFilterDistantLightDirection(azimuthDegrees, elevationDegrees float64) (svgFilterVector3, error) {
	if !finiteMatrixValue(azimuthDegrees) || !finiteMatrixValue(elevationDegrees) ||
		elevationDegrees < -90 || elevationDegrees > 90 {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG distant-light angles")
	}
	azimuth := azimuthDegrees * math.Pi / 180
	elevation := elevationDegrees * math.Pi / 180
	direction := svgFilterVector3{
		x: math.Cos(azimuth) * math.Cos(elevation),
		y: math.Sin(azimuth) * math.Cos(elevation),
		z: math.Sin(elevation),
	}
	result, ok := direction.normalized()
	if !ok {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG distant-light direction")
	}
	return result, nil
}

func svgFilterPointLightDirection(light, surface svgFilterVector3) (svgFilterVector3, float64, bool) {
	delta := subtractSVGFilterVectors(light, surface)
	distance := delta.length()
	direction, ok := delta.normalized()
	return direction, distance, ok && finiteMatrixValue(distance)
}

// svgFilterSpotLightFactor returns angular attenuation for a spot light.
// The factor is zero outside the forward hemisphere or an optional limiting
// cone, and follows the SVG spot focus exponent inside the cone.
func svgFilterSpotLightFactor(light, target, surface svgFilterVector3, focusExponent float64, limitingConeAngle *float64) (float64, error) {
	if !finiteMatrixValue(focusExponent) || focusExponent < 1 || focusExponent > 128 {
		return 0, fmt.Errorf("invalid SVG spot-light focus exponent")
	}
	axis, ok := subtractSVGFilterVectors(target, light).normalized()
	if !ok {
		return 0, fmt.Errorf("invalid SVG spot-light target direction")
	}
	toSurface, ok := subtractSVGFilterVectors(surface, light).normalized()
	if !ok {
		return 0, nil
	}
	cosine := axis.dot(toSurface)
	if cosine <= 0 {
		return 0, nil
	}
	if limitingConeAngle != nil {
		if !finiteMatrixValue(*limitingConeAngle) || *limitingConeAngle < 0 || *limitingConeAngle > 90 {
			return 0, fmt.Errorf("invalid SVG spot-light limiting cone angle")
		}
		minimumCosine := math.Cos(*limitingConeAngle * math.Pi / 180)
		if cosine < minimumCosine {
			return 0, nil
		}
	}
	return math.Pow(math.Min(1, cosine), focusExponent), nil
}
