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



// materializeBackgroundSampledSurface maps a device-space Background snapshot
// into an off-screen rendering surface whose pixel coordinates may represent
// a different document-space location (for example, a high-resolution Pattern
// tile). sampleToDevice maps destination pixel centers back to the captured
// Background coordinate system. Pixels outside the captured snapshot remain
// transparent.
func materializeBackgroundSampledSurface(budget *temporarySurfaceBudget, bounds image.Rectangle, backdrop *image.RGBA, sampleToDevice matrix) (*image.RGBA, func(), error) {
	if budget == nil || backdrop == nil || !sampleToDevice.finite() {
		return nil, nil, errors.New("SVG background sample mapping is unavailable")
	}
	dst, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			sx, sy := sampleToDevice.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(sx) || !finiteMatrixValue(sy) {
				release()
				return nil, nil, errors.New("non-finite SVG background sample coordinate")
			}
			sx, sy = math.Floor(sx), math.Floor(sy)
			if sx < float64(backdrop.Bounds().Min.X) || sx >= float64(backdrop.Bounds().Max.X) ||
				sy < float64(backdrop.Bounds().Min.Y) || sy >= float64(backdrop.Bounds().Max.Y) {
				continue
			}
			si := backdrop.PixOffset(int(sx), int(sy))
			di := dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], backdrop.Pix[si:si+4])
		}
	}
	return dst, release, nil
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
	// A new scope starts from the nearest available ancestor Background
	// surface, if any. Do not import dst: it is the caller's already-painted
	// canvas and may contain pixels from before this new scope began. The
	// renderer supplies an isolated transparent destination for this boundary.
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
func makeBackgroundAlphaRasterSurface(context svgFilterSurfaceContext, budget *temporarySurfaceBudget, backdrop *image.RGBA, frames ...*backgroundContext) (*image.RGBA, func(), error) {
	// Keep the pre-frame helper call form source-compatible for existing direct
	// fixtures. Production BackgroundAlpha evaluation passes its frame explicitly.
	if len(frames) > 1 {
		return nil, nil, errors.New("SVG background alpha accepts at most one background context")
	}
	var frame *backgroundContext
	if len(frames) == 1 {
		frame = frames[0]
	}
	if budget == nil || backdrop == nil || backdrop.Bounds() != context.deviceBounds {
		return nil, nil, errors.New("SVG background alpha source does not match filter device bounds")
	}
	dst, release, err := allocateSVGFilterRasterSurface(context, budget)
	if err != nil {
		return nil, nil, err
	}
	// Use the exact same device-to-filterRes sampler as BackgroundImage,
	// then discard RGB. Keeping one resampling implementation guarantees
	// BackgroundAlpha's channel cannot drift from the alpha channel of the
	// corresponding BackgroundImage snapshot at fractional filterRes scales.
	if err := resampleBackgroundFilterSurfaceToRaster(dst, backdrop, context.rasterSpace, frame); err != nil {
		release()
		return nil, nil, err
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = 0, 0, 0
		}
	}
	return dst, release, nil
}
