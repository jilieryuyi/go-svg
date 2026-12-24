package svg2image

import (
	"image"
	"image/color"
	"math"
)

// svgPaint is the common sampling contract for SVG fill sources. Coordinates
// passed to colorAt are in output pixel space; bounds and transform retain the
// geometry context required by objectBoundingBox and userSpaceOnUse paints.
type svgPaint interface {
	colorAt(x, y float64, bounds floatBounds, transform matrix) color.Color
}

type solidSVGPaint struct{ color color.Color }

func (p solidSVGPaint) colorAt(_, _ float64, _ floatBounds, _ matrix) color.Color {
	return p.color
}

// svgPaintSolidColor unwraps a spatially constant paint. Contextual paint
// wrappers preserve their coordinate frame but do not change the wrapped
// paint's spatial character.
func svgPaintSolidColor(paint svgPaint) (color.Color, bool) {
	switch p := paint.(type) {
	case solidSVGPaint:
		return p.color, p.color != nil
	case *solidSVGPaint:
		if p == nil {
			return nil, false
		}
		return p.color, p.color != nil
	case contextualSVGPaint:
		return svgPaintSolidColor(p.paint)
	case *contextualSVGPaint:
		if p == nil {
			return nil, false
		}
		return svgPaintSolidColor(p.paint)
	default:
		return nil, false
	}
}

func svgPaintIsSolid(paint svgPaint) bool {
	_, ok := svgPaintSolidColor(paint)
	return ok
}

type gradientSVGPaint struct{ gradient *svgGradient }

func (p gradientSVGPaint) colorAt(x, y float64, bounds floatBounds, transform matrix) color.Color {
	if p.gradient == nil {
		return nil
	}
	return p.gradient.sampleWithBounds(x, y, bounds, transform)
}

// contextualSVGPaint pins a context-fill/context-stroke paint server to the
// referencing use element's geometry frame. The painted descendant still uses
// its own geometry for coverage; only paint-server coordinate resolution is
// redirected to this frame.
type contextualSVGPaint struct {
	paint svgPaint
	bounds floatBounds
	transform matrix
	userSpaceTransform matrix
	contextStyle svgStyle
}

func (p contextualSVGPaint) colorAt(x, y float64, sampleBounds floatBounds, sampleTransform matrix) color.Color {
	transform := p.transform
	// Keep the resolved geometry frame local to this paint sample. It may
	// fall back to the painted descendant's bounds when the captured context
	// has no usable objectBoundingBox.
	sampleFrame := p.bounds
	// userSpaceOnUse paints do not need an objectBoundingBox. For contextual
	// paints whose captured frame is degenerate (notably context-stroke on
	// zero-area host geometry), use the painted descendant's bounds as the
	// validation/cache frame while preserving the captured user-space CTM.
	usedFallbackBounds := false
	if !sampleFrame.usable() && sampleBounds.usable() {
		sampleFrame = sampleBounds
		usedFallbackBounds = true
	}
	if !transform.finite() && sampleTransform.finite() {
		transform = sampleTransform
	}
	switch paint := p.paint.(type) {
	case gradientSVGPaint:
		if paint.gradient != nil {
			if paint.gradient.units == "userSpaceOnUse" {
				transform = p.userSpaceTransform
			} else if usedFallbackBounds {
				// Fallback bounds belong to the consuming geometry's coordinate
				// frame. Keep an objectBoundingBox paint in that same frame rather
				// than pairing Marker-local bounds with the degenerate host CTM.
				transform = sampleTransform
			}
		}
	case patternSVGPaint:
		if paint.pattern != nil {
			if paint.pattern.units == "userSpaceOnUse" {
				transform = p.userSpaceTransform
			} else if usedFallbackBounds {
				// ObjectBoundingBox tile placement uses the fallback descendant
				// bounds, so its transform must use the same local coordinate frame.
				transform = sampleTransform
			}
		}
	}
	if pattern, ok := p.paint.(patternSVGPaint); ok && pattern.pattern != nil {
		return pattern.pattern.sampleWithContext(x, y, sampleFrame, transform, &p.contextStyle)
	}
	return p.paint.colorAt(x, y, sampleFrame, transform)
}

// svgPaintUsesUserSpace reports whether a paint server consumes the current
// user-space CTM rather than the geometry object's objectBoundingBox frame.
// Contextual paints carry their own captured coordinate frame in colorAt.
func svgPaintUsesUserSpace(paint svgPaint) bool {
	switch p := paint.(type) {
	case gradientSVGPaint:
		return p.gradient != nil && p.gradient.units == "userSpaceOnUse"
	case patternSVGPaint:
		return p.pattern != nil && p.pattern.units == "userSpaceOnUse"
	case contextualSVGPaint:
		return false
	case *contextualSVGPaint:
		return false
	default:
		return false
	}
}

// svgPaintNeedsDeviceSampleCoordinates identifies paints whose sampling
// contract expects x/y in the final device coordinate space. Context paints
// always carry a captured reference frame; ordinary spatial paints need it
// only when their units are userSpaceOnUse.
func svgPaintNeedsDeviceSampleCoordinates(paint svgPaint) bool {
	switch paint.(type) {
	case contextualSVGPaint, *contextualSVGPaint:
		return true
	default:
		return svgPaintUsesUserSpace(paint)
	}
}

func resolveSVGPaint(style svgStyle, gradients map[string]*svgGradient, patterns map[string]*svgPattern) svgPaint {
	var paint svgPaint
	if style.fillRef != "" {
		if gradient := gradients[style.fillRef]; gradient != nil {
			paint = gradientSVGPaint{gradient: gradient}
		} else if pattern := patterns[style.fillRef]; pattern != nil {
			paint = patternSVGPaint{pattern: pattern}
		}
	}
	if paint == nil && style.fill != nil {
		paint = solidSVGPaint{color: style.fill}
	}
	if paint != nil && style.fillPaintContext && style.fillPaintTransform.finite() && style.fillPaintUserTransform.finite() &&
		(style.fillPaintBounds.usable() || svgPaintUsesUserSpace(paint)) {
		return contextualSVGPaint{paint: paint, bounds: style.fillPaintBounds, transform: style.fillPaintTransform, userSpaceTransform: style.fillPaintUserTransform, contextStyle: style}
	}
	return paint
}

// rasterizeFloatPaint shares one coverage calculation between solid colors,
// gradients, and future paint servers. Sampling is performed once per output
// pixel after the 4x4 geometry coverage estimate.
func rasterizeFloatPaint(dst *image.RGBA, paths [][]pathPoint, rule string, sample func(x, y float64) color.Color) {
	if sample == nil { return }
	_ = rasterizeFloatPaintWithError(dst, paths, rule, func(x, y float64) (color.Color, error) { return sample(x, y), nil })
}

func rasterizeFloatPaintWithError(dst *image.RGBA, paths [][]pathPoint, rule string, sample func(x, y float64) (color.Color, error)) error {
	return rasterizeFloatPaintWithSamples(dst, paths, rule, sample, 4)
}

// rasterizeFloatPaintAtPixelCentersWithError is used for SVG clip geometry:
// clip membership is evaluated at the device pixel center, not estimated by
// supersampling the shape's area. Ordinary painted geometry keeps antialiasing.
func rasterizeFloatPaintAtPixelCentersWithError(dst *image.RGBA, paths [][]pathPoint, rule string, sample func(x, y float64) (color.Color, error)) error {
	return rasterizeFloatPaintWithSamples(dst, paths, rule, sample, 1)
}

func rasterizeFloatPaintWithSamples(dst *image.RGBA, paths [][]pathPoint, rule string, sample func(x, y float64) (color.Color, error), samples int) error {
	if dst == nil || sample == nil || len(paths) == 0 {
		return nil
	}
	minX, minY := float64(dst.Bounds().Max.X), float64(dst.Bounds().Max.Y)
	maxX, maxY := float64(dst.Bounds().Min.X), float64(dst.Bounds().Min.Y)
	for _, points := range paths {
		for _, point := range points {
			minX = math.Min(minX, point.x)
			maxX = math.Max(maxX, point.x)
			minY = math.Min(minY, point.y)
			maxY = math.Max(maxY, point.y)
		}
	}
	// Clamp in floating-point space before converting to int. Converting
	// arbitrary SVG coordinates first can overflow int on 32-bit platforms
	// (or wrap on other architectures) even though the destination is small.
	bounds := dst.Bounds()
	if math.IsNaN(minX) || math.IsNaN(minY) || math.IsNaN(maxX) || math.IsNaN(maxY) ||
		math.IsInf(minX, 0) || math.IsInf(minY, 0) || math.IsInf(maxX, 0) || math.IsInf(maxY, 0) {
		return nil
	}
	minXF, minYF := math.Max(minX, float64(bounds.Min.X)), math.Max(minY, float64(bounds.Min.Y))
	maxXF, maxYF := math.Min(maxX, float64(bounds.Max.X-1)), math.Min(maxY, float64(bounds.Max.Y-1))
	if minXF > maxXF || minYF > maxYF {
		return nil
	}
	x0 := int(math.Floor(minXF))
	x1 := int(math.Ceil(maxXF))
	y0 := int(math.Floor(minYF))
	y1 := int(math.Ceil(maxYF))
	x0 = max(bounds.Min.X, x0)
	x1 = min(bounds.Max.X-1, x1)
	y0 = max(bounds.Min.Y, y0)
	y1 = min(bounds.Max.Y-1, y1)
	if samples < 1 {
		return nil
	}
	total := samples * samples
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			hits := 0
			for sy := 0; sy < samples; sy++ {
				py := float64(y) + (float64(sy)+0.5)/float64(samples)
				for sx := 0; sx < samples; sx++ {
					px := float64(x) + (float64(sx)+0.5)/float64(samples)
					winding, crossings := 0, 0
					for _, points := range paths {
						if len(points) < 2 {
							continue
						}
						for i, a := range points {
							b := points[(i+1)%len(points)]
							if (a.y > py) == (b.y > py) {
								continue
							}
							if scanlineCrossesRight(a, b, px, py) {
								crossings++
								if b.y > a.y {
									winding++
								} else {
									winding--
								}
							}
						}
					}
					inside := winding != 0
					if rule == "evenodd" {
						inside = crossings%2 == 1
					}
					if inside {
						hits++
					}
				}
			}
			if hits == 0 {
				continue
			}
			c, err := sample(float64(x)+0.5, float64(y)+0.5)
			if err != nil { return err }
			if c != nil { blendCoverage(dst, x, y, c, float64(hits)/float64(total)) }
		}
	}
	return nil
}
func renderStrokePaint(dst *image.RGBA, points []pathPoint, closed bool, style svgStyle, transform matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern) {
	paint := resolveStrokeSVGPaint(style, gradients, patterns)
	if paint == nil || len(points) == 0 || (len(points) < 2 && !closed) {
		return
	}
	bounds, ok := geometryFloatBounds([][]pathPoint{points})
	if !ok { return }
	affineStrokePaintPolygon(dst, points, closed, paint, bounds, style.opacity*style.strokeOpacity, style.strokeWidth, style, transform)
}


// scanlineCrossesRight reports whether the edge intersects the horizontal
// ray to the right of (px, py). Scaling each axis before interpolation avoids
// overflowing coordinate differences for otherwise finite SVG geometry.
func scanlineCrossesRight(a, b pathPoint, px, py float64) bool {
	yScale := math.Max(1, math.Max(math.Abs(a.y), math.Abs(b.y)))
	ay, by, sampleY := a.y/yScale, b.y/yScale, py/yScale
	t := (sampleY - ay) / (by - ay)
	if math.IsNaN(t) || math.IsInf(t, 0) {
		return false
	}
	xScale := math.Max(1, math.Max(math.Abs(px), math.Max(math.Abs(a.x), math.Abs(b.x))))
	intersection := (1-t)*(a.x/xScale) + t*(b.x/xScale)
	return intersection > px/xScale
}
