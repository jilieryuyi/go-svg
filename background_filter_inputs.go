package svg2image

import (
	"errors"
	"image"
	"math"
)

// nearestBackgroundNewFrame finds the nearest new scope without applying
// its availability flag. Callers must not skip an unavailable frame and fall
// through to a more distant ancestor.
func nearestBackgroundNewFrame(budget *temporarySurfaceBudget) *backgroundContext {
	if budget == nil {
		return nil
	}
	return nearestBackgroundNewFrameIn(budget.background)
}

// nearestBackgroundNewFrameIn walks an already captured background-context
// chain. Snapshot publication uses this form because its parent is a frame,
// not the mutable temporary-surface budget.
func nearestBackgroundNewFrameIn(frame *backgroundContext) *backgroundContext {
	for ; frame != nil; frame = frame.parent {
		if frame.mode == enableBackgroundNew {
			return frame
		}
	}
	return nil
}

// activeBackgroundFrame resolves BackgroundImage/BackgroundAlpha against the
// nearest SVG 1.1 new scope. An unavailable nearest scope disables access;
// accumulate scopes share their ancestor's frame and never shadow it.
func activeBackgroundFrame(budget *temporarySurfaceBudget) *backgroundContext {
	frame := nearestBackgroundNewFrame(budget)
	if frame == nil || !frame.available {
		return nil
	}
	return frame
}



// makeBackgroundAlphaSurface materializes only the backdrop alpha channel.
// Pixels outside the captured surface remain transparent; the allocation is
// charged to the same temporary-surface budget as every other filter input.
func makeBackgroundAlphaSurface(budget *temporarySurfaceBudget, bounds image.Rectangle, backdrop *image.RGBA) (*image.RGBA, func(), error) {
	if budget == nil || backdrop == nil {
		return nil, nil, errors.New("SVG background alpha source is unavailable")
	}
	dst, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	copyBounds := bounds.Intersect(backdrop.Bounds())
	for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
		for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
			si, di := backdrop.PixOffset(x, y), dst.PixOffset(x, y)
			dst.Pix[di+3] = backdrop.Pix[si+3]
		}
	}
	return dst, release, nil
}
// seedCurrentBackgroundScope initializes a new scope with the backdrop that
// was already painted when the scope was entered. Nested new scopes inherit
// the ancestor's captured backdrop and then overlay their current destination.
func (b *temporarySurfaceBudget) seedCurrentBackgroundScope(dst *image.RGBA) error {
	if b == nil || dst == nil || b.background == nil {
		return nil
	}
	frame := b.background
	if frame.mode != enableBackgroundNew || frame.surface != nil {
		return nil
	}
	surface, release, err := b.allocate(dst.Bounds())
	if err != nil {
		return err
	}
	var ancestor *backgroundContext
	for parent := frame.parent; parent != nil; parent = parent.parent {
		// The nearest ancestor new scope is a hard backdrop boundary even
		// when it is unavailable or has not initialized its surface yet.
		// Never expose a more distant ancestor through that scope.
		if parent.mode == enableBackgroundNew {
			if parent.available && parent.surface != nil {
				ancestor = parent
			}
			break
		}
	}
	// Every new buffer starts transparent. A nested new scope composes the
	// nearest ancestor's accumulated buffer with any earlier content already
	// present in its transactional destination; pixels painted before the
	// outermost new scope are deliberately not imported.
	if ancestor != nil && ancestor.surface != nil {
		copyBounds := surface.Bounds().Intersect(ancestor.surface.Bounds())
		if frame.hasRegion {
			copyBounds = copyBounds.Intersect(frame.regionDeviceBounds)
		}
		for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
			for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
				if !backgroundPixelInRegion(frame, x, y) {
					continue
				}
				si, di := ancestor.surface.PixOffset(x, y), surface.PixOffset(x, y)
				copy(surface.Pix[di:di+4], ancestor.surface.Pix[si:si+4])
			}
		}
		compositeSurfaceOverBackground(surface, dst, 1, frame)
	}
	frame.surface = surface
	frame.release = release
	frame.generation++
	return nil
}

// materializeBackgroundInputs pins one device-space backdrop snapshot into the
// invocation raster and derives BackgroundAlpha from that exact raster. Both
// results are invocation-owned, so nested rendering cannot replace the frame
// observed by later primitives and cleanup remains centralized.
func (invocation *svgFilterRasterInvocation) materializeBackgroundInputs(backdrop *image.RGBA) (*image.RGBA, *image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, nil, errors.New("SVG filter raster invocation is closed")
	}
	if backdrop == nil || backdrop.Bounds() != invocation.context.deviceBounds {
		return nil, nil, errors.New("SVG filter backdrop bounds do not match invocation")
	}
	backgroundImage, err := invocation.materializeDeviceInput(backdrop)
	if err != nil {
		return nil, nil, err
	}
	backgroundAlpha, release, err := makeBackgroundAlphaSurface(invocation.budget, invocation.context.rasterBounds(), backgroundImage)
	if err != nil {
		return nil, nil, err
	}
	if err := invocation.ownSurface(backgroundAlpha, release); err != nil {
		release()
		return nil, nil, err
	}
	return backgroundImage, backgroundAlpha, nil
}

// makeBackgroundAlphaRasterSurface resamples only the backdrop alpha channel
// into the active filterRes raster. It intentionally uses one budgeted
// allocation, so requesting BackgroundAlpha does not materialize the full
// BackgroundImage surface as a side effect.
func makeBackgroundAlphaRasterSurface(context svgFilterSurfaceContext, budget *temporarySurfaceBudget, backdrop *image.RGBA) (*image.RGBA, func(), error) {
	if budget == nil || backdrop == nil || backdrop.Bounds() != context.deviceBounds {
		return nil, nil, errors.New("SVG background alpha source does not match filter device bounds")
	}
	dst, release, err := allocateSVGFilterRasterSurface(context, budget)
	if err != nil {
		return nil, nil, err
	}
	space := context.rasterSpace
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			ux, uy := space.rasterToUser.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(ux) || !finiteMatrixValue(uy) {
				release()
				return nil, nil, errors.New("non-finite SVG background alpha raster sample")
			}
			sx, sy := ux-0.5, uy-0.5
			bounds := backdrop.Bounds()
			if bounds.Empty() || math.IsNaN(sx) || math.IsNaN(sy) || math.IsInf(sx, 0) || math.IsInf(sy, 0) {
				continue
			}
			// Keep BackgroundAlpha's edge sampling identical to
			// resampleFilterSurfaceToRaster, which clamps the filterRes sample
				// center to the nearest outer device pixel before bilinear sampling.
			// This clamp applies only to the allocated device-surface boundary;
			// transparent pixels inside the captured backdrop remain transparent.
			sx = math.Max(float64(bounds.Min.X), math.Min(float64(bounds.Max.X-1), sx))
			sy = math.Max(float64(bounds.Min.Y), math.Min(float64(bounds.Max.Y-1), sy))
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			alpha := 0.0
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(bounds) {
						continue
					}
					weight := 1.0
					if ox == 0 { weight *= 1-fx } else { weight *= fx }
					if oy == 0 { weight *= 1-fy } else { weight *= fy }
					alpha += float64(backdrop.Pix[backdrop.PixOffset(px, py)+3]) * weight
				}
			}
			dst.Pix[dst.PixOffset(x, y)+3] = filterByte(alpha)
		}
	}
	return dst, release, nil
}
