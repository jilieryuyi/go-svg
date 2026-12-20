package svg2image

import (
	"errors"
	"image"
)

// nearestBackgroundNewFrame finds the nearest new scope without applying
// its availability flag. Callers must not skip an unavailable frame and fall
// through to a more distant ancestor.
func nearestBackgroundNewFrame(budget *temporarySurfaceBudget) *backgroundContext {
	if budget == nil {
		return nil
	}
	for frame := budget.background; frame != nil; frame = frame.parent {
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
		// A nearer new scope may own no initialized surface yet (for
		// example, when its backdrop input is unavailable). Keep walking
		// until the nearest ancestor with an actual captured canvas is found.
		if parent.mode == enableBackgroundNew && parent.surface != nil {
			ancestor = parent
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
