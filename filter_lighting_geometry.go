package svg2image

import (
	"fmt"
	"image"
	"math"
)


type svgFilterLightingSamplingLattice struct {
	bounds image.Rectangle
	rasterToLattice matrix
	latticeToRaster matrix
}

// newSVGFilterLightingSamplingLattice anchors lattice pixel centers to the
// first input-raster pixel center. Its axes follow the transformed primitive
// X/Y kernel vectors, so rotation, shear, reflection, and anisotropic filterRes
// are represented without collapsing the grid back onto device X/Y axes.
func newSVGFilterLightingSamplingLattice(rasterBounds image.Rectangle, rasterTransform matrix, kernelUnitX, kernelUnitY float64) (svgFilterLightingSamplingLattice, error) {
	if rasterBounds.Empty() {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("invalid SVG Lighting sampling lattice input")
	}
	return newSVGFilterSamplingLatticeAtAnchor(
		rasterBounds, rasterTransform, kernelUnitX, kernelUnitY,
		float64(rasterBounds.Min.X)+0.5, float64(rasterBounds.Min.Y)+0.5,
	)
}

// newSVGFilterSamplingLatticeAtAnchor builds an affine sampling grid whose
// first lattice pixel center maps to the supplied raster-space anchor. The
// anchor is independent of the raster allocation origin: filterRes rasters
// are commonly oversampled relative to device pixels, so anchoring at the
// first raster pixel center changes the sampling phase and causes KUL
// convolution to interpolate between neighboring device pixels.
func newSVGFilterSamplingLatticeAtAnchor(rasterBounds image.Rectangle, rasterTransform matrix, kernelUnitX, kernelUnitY, anchorX, anchorY float64) (svgFilterLightingSamplingLattice, error) {
	if rasterBounds.Empty() || !rasterTransform.finite() ||
		!finiteMatrixValue(kernelUnitX) || !finiteMatrixValue(kernelUnitY) ||
		!finiteMatrixValue(anchorX) || !finiteMatrixValue(anchorY) ||
		kernelUnitX <= 0 || kernelUnitY <= 0 {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("invalid SVG sampling lattice input")
	}
	latticeToRaster := matrix{
		a: rasterTransform.a * kernelUnitX,
		b: rasterTransform.b * kernelUnitX,
		c: rasterTransform.c * kernelUnitY,
		d: rasterTransform.d * kernelUnitY,
	}
	latticeToRaster.e = anchorX - 0.5*(latticeToRaster.a+latticeToRaster.c)
	latticeToRaster.f = anchorY - 0.5*(latticeToRaster.b+latticeToRaster.d)
	if !latticeToRaster.finite() {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("non-finite SVG Lighting sampling lattice transform")
	}
	inverse, ok := newAffineInverse(latticeToRaster)
	if !ok {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("singular SVG Lighting sampling lattice transform")
	}
	corners := [4][2]float64{
		{float64(rasterBounds.Min.X), float64(rasterBounds.Min.Y)},
		{float64(rasterBounds.Max.X), float64(rasterBounds.Min.Y)},
		{float64(rasterBounds.Min.X), float64(rasterBounds.Max.Y)},
		{float64(rasterBounds.Max.X), float64(rasterBounds.Max.Y)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y, valid := inverse.point(latticeToRaster, corner[0], corner[1])
		if !valid {
			return svgFilterLightingSamplingLattice{}, fmt.Errorf("invalid SVG Lighting lattice bounds")
		}
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
	}
	minInt, maxInt := float64(-int(^uint(0)>>1)-1), math.Nextafter(float64(int(^uint(0)>>1)), math.Inf(-1))
	if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) ||
		!finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
		minX < minInt || minY < minInt || maxX > maxInt || maxY > maxInt {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("SVG Lighting sampling lattice bounds overflow")
	}
	floorMinX, floorMinY := math.Floor(minX), math.Floor(minY)
	ceilMaxX, ceilMaxY := math.Ceil(maxX), math.Ceil(maxY)
	if floorMinX < minInt || floorMinY < minInt ||
		ceilMaxX > maxInt || ceilMaxY > maxInt {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("SVG Lighting sampling lattice bounds overflow")
	}
	widthFloat, heightFloat := ceilMaxX-floorMinX, ceilMaxY-floorMinY
	if !finiteMatrixValue(widthFloat) || !finiteMatrixValue(heightFloat) ||
		widthFloat <= 0 || heightFloat <= 0 ||
		widthFloat > float64(maxTemporarySurfacePixels) ||
		heightFloat > float64(maxTemporarySurfacePixels) ||
		widthFloat*heightFloat > float64(maxTemporarySurfacePixels) {
		return svgFilterLightingSamplingLattice{}, ErrTemporaryPixelLimit
	}
	bounds := image.Rect(int(floorMinX), int(floorMinY), int(ceilMaxX), int(ceilMaxY))
	if bounds.Empty() {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("empty SVG Lighting sampling lattice")
	}
	rasterToLattice, ok := newAffineInverse(latticeToRaster)
	if !ok {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("singular SVG Lighting sampling lattice transform")
	}
	// Store the inverse as an affine matrix for cheap point mapping.
	inverseMatrix := matrix{
		a: (rasterToLattice.d / rasterToLattice.det) * rasterToLattice.invScaleX,
		b: (-rasterToLattice.b / rasterToLattice.det) * rasterToLattice.invScaleY,
		c: (-rasterToLattice.c / rasterToLattice.det) * rasterToLattice.invScaleX,
		d: (rasterToLattice.a / rasterToLattice.det) * rasterToLattice.invScaleY,
	}
	inverseMatrix.e = -(inverseMatrix.a*latticeToRaster.e + inverseMatrix.c*latticeToRaster.f)
	inverseMatrix.f = -(inverseMatrix.b*latticeToRaster.e + inverseMatrix.d*latticeToRaster.f)
	if !inverseMatrix.finite() {
		return svgFilterLightingSamplingLattice{}, fmt.Errorf("non-finite inverse SVG Lighting sampling lattice transform")
	}
	return svgFilterLightingSamplingLattice{
		bounds: bounds, rasterToLattice: inverseMatrix, latticeToRaster: latticeToRaster,
	}, nil
}

// resampleSVGFilterLightingHeightMap maps source alpha coverage onto the
// independent affine lattice. Destination pixel centers are mapped back into
// source edge coordinates and use the same transparent-black bilinear alpha
// sampler as the existing Lighting height-map path.
func resampleSVGFilterLightingHeightMap(dst, src *image.RGBA, lattice svgFilterLightingSamplingLattice) error {
	if dst == nil || src == nil {
		return fmt.Errorf("SVG Lighting height-map resampling requires input and output surfaces")
	}
	if dst.Bounds().Empty() || src.Bounds().Empty() || lattice.bounds.Empty() ||
		dst.Bounds() != lattice.bounds || !lattice.rasterToLattice.finite() ||
		!lattice.latticeToRaster.finite() {
		return fmt.Errorf("invalid SVG Lighting height-map resampling geometry")
	}
	// An affine coordinate reaches its extrema over a rectangle at one of
	// the four corners. Validate those four edge corners before writing any
	// pixels: this preserves the no-partial-update guarantee without a second
	// full-raster traversal. Pixel centers lie strictly inside this rectangle,
	// so finite corner mappings also bound every sample mapping.
	bounds := dst.Bounds()
	corners := [4][2]float64{
		{float64(bounds.Min.X) + 0.5, float64(bounds.Min.Y) + 0.5},
		{float64(bounds.Max.X) - 0.5, float64(bounds.Min.Y) + 0.5},
		{float64(bounds.Min.X) + 0.5, float64(bounds.Max.Y) - 0.5},
		{float64(bounds.Max.X) - 0.5, float64(bounds.Max.Y) - 0.5},
	}
	for _, corner := range corners {
		rasterX, rasterY := lattice.latticeToRaster.point(corner[0], corner[1])
		if !finiteMatrixValue(rasterX) || !finiteMatrixValue(rasterY) {
			return fmt.Errorf("non-finite SVG Lighting height-map sample coordinate")
		}
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			rasterX, rasterY := lattice.latticeToRaster.point(float64(x)+0.5, float64(y)+0.5)
			alpha := svgFilterAlphaHeightAt(src, rasterX, rasterY, 1)
			offset := dst.PixOffset(x, y)
			dst.Pix[offset], dst.Pix[offset+1], dst.Pix[offset+2] = 0, 0, 0
			dst.Pix[offset+3] = filterByte(alpha * 255)
		}
	}
	return nil
}

// svgFilterLightingLatticeSurfaceNormal evaluates the normative Sobel
// neighborhood in lattice pixel coordinates, then transforms that gradient
// into raster/device space with the inverse transpose of the lattice basis.
// Keeping sampling and normal transforms separate is essential: Sobel taps
// are adjacent lattice pixels, not affine offsets in the source raster.
func svgFilterLightingLatticeSurfaceNormal(src *image.RGBA, x, y int, surfaceScale float64, lattice svgFilterLightingSamplingLattice) (svgFilterVector3, error) {
	if src == nil || src.Bounds().Empty() || !image.Pt(x, y).In(src.Bounds()) ||
		src.Bounds() != lattice.bounds || !lattice.latticeToRaster.finite() {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG Lighting lattice normal input")
	}
	latticeNormal, err := svgFilterSurfaceNormalForTransform(src, x, y, surfaceScale, 1, 1, matrix{a: 1, d: 1})
	if err != nil {
		return svgFilterVector3{}, err
	}
	if latticeNormal.z == 0 || !finiteMatrixValue(latticeNormal.z) {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG Lighting lattice normal")
	}
	du, dv := -latticeNormal.x/latticeNormal.z, -latticeNormal.y/latticeNormal.z
	scale, a, b, c, d, determinant, err := svgFilterLightingNormalTransform(lattice.latticeToRaster)
	if err != nil {
		return svgFilterVector3{}, err
	}
	normal, ok := svgFilterLightingSurfaceNormalForScale(du, dv, 1, scale, a, b, c, d, determinant)
	if !ok {
		return svgFilterVector3{}, fmt.Errorf("unable to transform SVG Lighting lattice normal")
	}
	return normal, nil
}

// svgFilterLightingLatticeSurfacePoint returns the device-space XY position and
// alpha-derived Z height for one lattice pixel center. Positional light sources
// are expressed in device coordinates, so renderers must not use lattice x/y
// directly when constructing their surface-to-light vectors.
func svgFilterLightingLatticeSurfacePoint(heightMap *image.RGBA, x, y int, surfaceScale float64, lattice svgFilterLightingSamplingLattice) (svgFilterVector3, error) {
	if heightMap == nil || heightMap.Bounds().Empty() || heightMap.Bounds() != lattice.bounds ||
		!image.Pt(x, y).In(lattice.bounds) || !finiteMatrixValue(surfaceScale) ||
		!lattice.latticeToRaster.finite() {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG Lighting lattice surface point input")
	}
	rasterX, rasterY := lattice.latticeToRaster.point(float64(x)+0.5, float64(y)+0.5)
	if !finiteMatrixValue(rasterX) || !finiteMatrixValue(rasterY) {
		return svgFilterVector3{}, fmt.Errorf("non-finite SVG Lighting lattice surface position")
	}
	height := svgFilterAlphaHeight(heightMap, x, y, surfaceScale)
	if !finiteMatrixValue(height) {
		return svgFilterVector3{}, fmt.Errorf("non-finite SVG Lighting lattice surface height")
	}
	return svgFilterVector3{x: rasterX, y: rasterY, z: height}, nil
}

// resampleSVGFilterLightingResult maps premultiplied lattice output pixels
// back onto the requested raster bounds. Samples outside the lattice use
// transparent black, matching filter-surface sampling semantics.
func resampleSVGFilterLightingResult(dst, src *image.RGBA, rasterBounds image.Rectangle, lattice svgFilterLightingSamplingLattice) error {
	if dst == nil || src == nil {
		return fmt.Errorf("SVG Lighting output resampling requires input and output surfaces")
	}
	if rasterBounds.Empty() || dst.Bounds() != rasterBounds || src.Bounds() != lattice.bounds ||
		lattice.bounds.Empty() || !lattice.rasterToLattice.finite() {
		return fmt.Errorf("invalid SVG Lighting output resampling geometry")
	}
	sample := func(x, y float64, channel int) float64 {
		px, py := x-0.5, y-0.5
		bounds := src.Bounds()
		if px < float64(bounds.Min.X)-1 || px > float64(bounds.Max.X) ||
			py < float64(bounds.Min.Y)-1 || py > float64(bounds.Max.Y) {
			return 0
		}
		x0, y0 := int(math.Floor(px)), int(math.Floor(py))
		fx, fy := px-float64(x0), py-float64(y0)
		at := func(ix, iy int) float64 {
			if !image.Pt(ix, iy).In(bounds) {
				return 0
			}
			return float64(src.Pix[src.PixOffset(ix, iy)+channel])
		}
		top := at(x0, y0)*(1-fx) + at(x0+1, y0)*fx
		bottom := at(x0, y0+1)*(1-fx) + at(x0+1, y0+1)*fx
		return top*(1-fy) + bottom*fy
	}
	// Preflight all output mappings before touching dst. This keeps the
	// resampler transactional even when finite affine coefficients overflow
	// at a later raster coordinate.
	for y := rasterBounds.Min.Y; y < rasterBounds.Max.Y; y++ {
		for x := rasterBounds.Min.X; x < rasterBounds.Max.X; x++ {
			latticeX, latticeY := lattice.rasterToLattice.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(latticeX) || !finiteMatrixValue(latticeY) {
				return fmt.Errorf("non-finite SVG Lighting output sample coordinate")
			}
		}
	}
	for y := rasterBounds.Min.Y; y < rasterBounds.Max.Y; y++ {
		for x := rasterBounds.Min.X; x < rasterBounds.Max.X; x++ {
			latticeX, latticeY := lattice.rasterToLattice.point(float64(x)+0.5, float64(y)+0.5)
			offset := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				dst.Pix[offset+channel] = filterByte(sample(latticeX, latticeY, channel))
			}
		}
	}
	return nil
}

// cloneSVGFilterLightingSource snapshots the source pixels before rendering.
// SVG lighting repeatedly samples neighboring alpha values; dst may alias src
// (including through overlapping subimages), so writes must not affect later
// height-map reads.
func cloneSVGFilterLightingSource(src *image.RGBA) *image.RGBA {
	snapshot := image.NewRGBA(src.Bounds())
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		srcOffset := src.PixOffset(bounds.Min.X, y)
		dstOffset := snapshot.PixOffset(bounds.Min.X, y)
		rowBytes := bounds.Dx() * 4
		copy(snapshot.Pix[dstOffset:dstOffset+rowBytes], src.Pix[srcOffset:srcOffset+rowBytes])
	}
	return snapshot
}
 
// prepareSVGFilterLightingSource keeps the complete height field needed by the
// primitive output. Filter input and primitive subregion are independent: a
// lighting primitive must still evaluate every output pixel when its input
// raster ends before that output region. Missing source pixels are transparent
// black, but remain valid samples for the Sobel neighborhood.
// prepareSVGFilterLightingSource keeps the complete height field needed by the
// primitive output. Filter input and primitive subregion are independent: a
// lighting primitive must still evaluate every output pixel when its input
// raster ends before that output region. Missing source pixels are transparent
// black, but remain valid samples for the Sobel neighborhood.
func prepareSVGFilterLightingSource(src *image.RGBA, outputBounds image.Rectangle, snapshot bool) (*image.RGBA, error) {
	if src == nil {
		return nil, fmt.Errorf("nil SVG Lighting source")
	}
	sourceBounds := src.Bounds()
	if outputBounds.Empty() {
		if snapshot {
			return cloneSVGFilterLightingSource(src), nil
		}
		return src, nil
	}
	if !sourceBounds.Empty() && sourceBounds.Min.X <= outputBounds.Min.X && sourceBounds.Min.Y <= outputBounds.Min.Y &&
		sourceBounds.Max.X >= outputBounds.Max.X && sourceBounds.Max.Y >= outputBounds.Max.Y {
		if snapshot {
			return cloneSVGFilterLightingSource(src), nil
		}
		return src, nil
	}
	bounds := sourceBounds.Union(outputBounds)
	width, height := float64(bounds.Max.X)-float64(bounds.Min.X), float64(bounds.Max.Y)-float64(bounds.Min.Y)
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 ||
		width > float64(maxTemporarySurfacePixels) || height > float64(maxTemporarySurfacePixels) ||
		width*height > float64(maxTemporarySurfacePixels) {
		return nil, ErrTemporaryPixelLimit
	}
	padded := image.NewRGBA(bounds)
	for y := sourceBounds.Min.Y; y < sourceBounds.Max.Y; y++ {
		srcOffset := src.PixOffset(sourceBounds.Min.X, y)
		dstOffset := padded.PixOffset(sourceBounds.Min.X, y)
		rowBytes := sourceBounds.Dx() * 4
		copy(padded.Pix[dstOffset:dstOffset+rowBytes], src.Pix[srcOffset:srcOffset+rowBytes])
	}
	return padded, nil
}


type svgFilterVector3 struct {
	x, y, z float64
}

func (v svgFilterVector3) dot(other svgFilterVector3) float64 {
	return v.x*other.x + v.y*other.y + v.z*other.z
}

func (v svgFilterVector3) length() float64 {
	return math.Hypot(math.Hypot(v.x, v.y), v.z)
}

func (v svgFilterVector3) normalized() (svgFilterVector3, bool) {
	length := v.length()
	// Only the exact zero vector has no direction. A fixed epsilon incorrectly
	// rejects valid SVG light vectors at very small coordinate scales, while
	// the scaled Hypot implementation avoids overflow for large finite values.
	if !finiteMatrixValue(length) || length == 0 {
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
	if src == nil || !finiteMatrixValue(surfaceScale) || !image.Pt(x, y).In(src.Bounds()) {
		return 0
	}
	offset := src.PixOffset(x, y)
	return float64(src.Pix[offset+3]) / 255 * surfaceScale
}

// svgFilterSurfaceNormal computes an SVG lighting surface normal using the
// normative Sobel kernels with an identity user-to-device transform.
func svgFilterSurfaceNormal(src *image.RGBA, x, y int, surfaceScale, kernelUnitX, kernelUnitY float64) (svgFilterVector3, error) {
	return svgFilterSurfaceNormalForTransform(src, x, y, surfaceScale, kernelUnitX, kernelUnitY, matrix{a: 1, d: 1})
}


func validateSVGFilterLightPosition(position svgFilterVector3) error {
	if !finiteMatrixValue(position.x) || !finiteMatrixValue(position.y) || !finiteMatrixValue(position.z) {
		return fmt.Errorf("invalid SVG point-light position")
	}
	return nil
}

func validateSVGFilterLightingCoefficients(diffuseConstant, specularConstant, specularExponent float64, diffuse bool) error {
	if diffuse {
		if !finiteMatrixValue(diffuseConstant) || diffuseConstant < 0 {
			return fmt.Errorf("invalid SVG diffuse-lighting constant")
		}
		return nil
	}
	if !finiteMatrixValue(specularConstant) || specularConstant < 0 {
		return fmt.Errorf("invalid SVG specular-lighting constant")
	}
	if !finiteMatrixValue(specularExponent) || specularExponent < 1 || specularExponent > 128 {
		return fmt.Errorf("invalid SVG specular-lighting exponent")
	}
	return nil
}

func validateSVGFilterLightingSampling(surfaceScale, kernelUnitX, kernelUnitY float64) error {
	if !finiteMatrixValue(surfaceScale) {
		return fmt.Errorf("invalid SVG lighting surface scale")
	}
	if !finiteMatrixValue(kernelUnitX) || !finiteMatrixValue(kernelUnitY) ||
		kernelUnitX <= 0 || kernelUnitY <= 0 {
		return fmt.Errorf("invalid SVG lighting kernel unit")
	}
	return nil
}

func validateSVGFilterSpotLight(spotExponent float64, limitingCone *float64, light, target svgFilterVector3) error {
	if !finiteMatrixValue(spotExponent) || spotExponent < 1 || spotExponent > 128 {
		return fmt.Errorf("SVG spot-light specularExponent must be between 1 and 128")
	}
	if limitingCone != nil && !finiteMatrixValue(*limitingCone) {
		return fmt.Errorf("invalid SVG spot-light limiting cone angle")
	}
	if _, _, ok := svgFilterVectorDirection(target, light); !ok {
		return fmt.Errorf("invalid SVG spot-light target direction")
	}
	return nil
}

// svgFilterTransformDistantLightDirection maps a user-space directional
// light through the affine linear transform. Translation does not affect a
// direction, and the filter's Z axis remains independent of the 2D matrix.
func svgFilterTransformDistantLightDirection(direction svgFilterVector3, transform matrix) (svgFilterVector3, error) {
	if !finiteMatrixValue(direction.x) || !finiteMatrixValue(direction.y) || !finiteMatrixValue(direction.z) {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG distant-light direction")
	}
	if err := validateSVGFilterLightingTransform(transform); err != nil {
		return svgFilterVector3{}, err
	}
	// Normalize the complete transformed vector by a shared scale before
	// multiplying. Scaling only the 2D matrix would change the relative Z
	// component; multiplying first can overflow for large CTMs or underflow
	// for tiny but invertible ones.
	direction, ok := direction.normalized()
	if !ok {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG distant-light direction")
	}
	scale := math.Max(
		math.Max(math.Abs(transform.a), math.Abs(transform.b)),
		math.Max(math.Abs(transform.c), math.Max(math.Abs(transform.d), math.Abs(direction.z))),
	)
	if scale == 0 || !finiteMatrixValue(scale) {
		return svgFilterVector3{}, fmt.Errorf("invalid transformed SVG distant-light direction")
	}
	transformed := svgFilterVector3{
		x: (transform.a/scale)*direction.x + (transform.c/scale)*direction.y,
		y: (transform.b/scale)*direction.x + (transform.d/scale)*direction.y,
		z: direction.z / scale,
	}
	result, ok := transformed.normalized()
	if !ok {
		return svgFilterVector3{}, fmt.Errorf("invalid transformed SVG distant-light direction")
	}
	return result, nil
}

func svgFilterDistantLightDirection(azimuthDegrees, elevationDegrees float64) (svgFilterVector3, error) {
	if !finiteMatrixValue(azimuthDegrees) || !finiteMatrixValue(elevationDegrees) {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG distant-light angles")
	}
	// Reduce finite degree values before converting to radians. This is
	// mathematically equivalent for trigonometric directions and prevents
	// large but finite SVG <number> values from overflowing during conversion.
	azimuth := math.Mod(azimuthDegrees, 360) * math.Pi / 180
	elevation := math.Mod(elevationDegrees, 360) * math.Pi / 180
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

// svgFilterVectorDirection computes the direction from b to a without
// overflowing when subtracting large, finite coordinates. The returned
// distance may be +Inf when the true distance exceeds float64's range; the
// direction remains usable because it is normalized before rescaling.
func svgFilterVectorDirection(a, b svgFilterVector3) (svgFilterVector3, float64, bool) {
	// Subtract first whenever the component differences are representable.
	// Scaling both endpoints before subtraction can round distinct, adjacent
	// large float64 coordinates to the same quotient and erase a real vector.
	delta := svgFilterVector3{x: a.x - b.x, y: a.y - b.y, z: a.z - b.z}
	if finiteMatrixValue(delta.x) && finiteMatrixValue(delta.y) && finiteMatrixValue(delta.z) {
		scale := math.Max(math.Abs(delta.x), math.Max(math.Abs(delta.y), math.Abs(delta.z)))
		if scale == 0 {
			return svgFilterVector3{}, 0, false
		}
		scaled := svgFilterVector3{x: delta.x / scale, y: delta.y / scale, z: delta.z / scale}
		length := scaled.length()
		if !finiteMatrixValue(length) || length == 0 {
			return svgFilterVector3{}, 0, false
		}
		direction := svgFilterVector3{x: scaled.x / length, y: scaled.y / length, z: scaled.z / length}
		return direction, scale * length, true
	}

	// Opposite-sign extreme coordinates can overflow during direct
	// subtraction. In that case normalize endpoints by their shared maximum
	// magnitude before subtracting; the direction remains representable even
	// when the true distance exceeds float64.
	scale := math.Max(
		math.Max(math.Abs(a.x), math.Abs(a.y)),
		math.Max(math.Max(math.Abs(a.z), math.Abs(b.x)),
			math.Max(math.Abs(b.y), math.Abs(b.z))),
	)
	if !finiteMatrixValue(scale) || scale == 0 {
		return svgFilterVector3{}, 0, false
	}
	delta = svgFilterVector3{
		x: a.x/scale - b.x/scale,
		y: a.y/scale - b.y/scale,
		z: a.z/scale - b.z/scale,
	}
	length := delta.length()
	if !finiteMatrixValue(length) || length == 0 {
		return svgFilterVector3{}, 0, false
	}
	direction := svgFilterVector3{x: delta.x / length, y: delta.y / length, z: delta.z / length}
	return direction, scale * length, true
}

func svgFilterPointLightDirection(light, surface svgFilterVector3) (svgFilterVector3, float64, bool) {
	return svgFilterVectorDirection(light, surface)
}

// svgFilterSpotLightFactor returns angular attenuation for a spot light.
// The factor is zero outside the forward hemisphere or an optional limiting
// cone, and follows the SVG spot focus exponent inside the cone.
func svgFilterSpotLightFactor(light, target, surface svgFilterVector3, focusExponent float64, limitingConeAngle *float64) (float64, error) {
 	if !finiteMatrixValue(focusExponent) {
		return 0, fmt.Errorf("invalid SVG spot-light focus exponent")
	}
	axis, _, ok := svgFilterVectorDirection(target, light)
	if !ok {
		return 0, fmt.Errorf("invalid SVG spot-light target direction")
	}
	toSurface, _, ok := svgFilterVectorDirection(surface, light)
	if !ok {
		return 0, nil
	}
	cosine := axis.dot(toSurface)
	if cosine < 0 {
		return 0, nil
	}
	if limitingConeAngle != nil {
		if !finiteMatrixValue(*limitingConeAngle) {
			return 0, fmt.Errorf("invalid SVG spot-light limiting cone angle")
		}
		// SVG 1.1 defines limitingConeAngle as an unrestricted <number>.
		// Reduce degrees before converting to radians so every finite value,
		// including very large magnitudes, remains safe for trigonometry.
		normalizedAngle := math.Mod(*limitingConeAngle, 360)
		minimumCosine := math.Cos(normalizedAngle * math.Pi / 180)
		// cos(pi/2) is a small positive floating-point residue, but the
		// mathematical threshold at exactly 90 degrees is zero. Normalize
		// this cardinal-angle case instead of adding a broad epsilon that
		// could incorrectly admit samples just outside narrow cones.
		switch normalizedAngle {
		case 0:
			// Independently normalized but exactly collinear vectors can
			// produce a dot product a few ULPs below one. Keep the zero-angle
			// boundary inclusive without widening ordinary narrow cones.
			minimumCosine = 1
			for i := 0; i < 4; i++ {
				minimumCosine = math.Nextafter(minimumCosine, 0)
			}
		case 90:
			minimumCosine = 0
		}
		if cosine < minimumCosine {
			return 0, nil
		}
	}
	factor := math.Pow(math.Min(1, cosine), focusExponent)
	// A negative focus exponent can overflow for a valid forward-facing
	// sample. Lighting coefficients are bounded by maxSVGFilterLightCoordinate,
	// and cone antialiasing accumulates at most 16 samples before averaging.
	// Keep later coefficient multiplication and cone-sample accumulation
	// finite; the downstream color conversion saturates values beyond its range.
	const maxSpotLightFactor = math.MaxFloat64 / (maxSVGFilterLightCoordinate * 16)
	if math.IsInf(factor, 1) || factor > maxSpotLightFactor {
		factor = maxSpotLightFactor
	}
	return factor, nil
}

 
// svgFilterSpotLightPixelFactor estimates per-pixel spotlight coverage by
// evaluating the angular falloff at a regular subpixel grid. This smooths the
// limiting-cone boundary instead of making a single center-sample decision.
func svgFilterSpotLightPixelFactor(src *image.RGBA, x, y int, surfaceScale float64, light, target svgFilterVector3, focusExponent float64, limitingConeAngle *float64) (float64, error) {
	if src == nil {
		return 0, fmt.Errorf("nil SVG spot-light height map")
	}
	// Without a limiting cone there is no cone edge to antialias. Preserve
	// the renderer's center-sample focus evaluation and avoid needless work.
	if limitingConeAngle == nil {
		sampleX, sampleY := float64(x)+0.5, float64(y)+0.5
		surface := svgFilterVector3{
			x: sampleX,
			y: sampleY,
			z: svgFilterAlphaHeightAt(src, sampleX, sampleY, surfaceScale),
		}
		return svgFilterSpotLightFactor(light, target, surface, focusExponent, nil)
	}
	const samplesPerAxis = 4
	total := 0.0
	for sy := 0; sy < samplesPerAxis; sy++ {
		for sx := 0; sx < samplesPerAxis; sx++ {
			sampleX := float64(x) + (float64(sx)+0.5)/samplesPerAxis
			sampleY := float64(y) + (float64(sy)+0.5)/samplesPerAxis
			surface := svgFilterVector3{
				x: sampleX,
				y: sampleY,
				z: svgFilterAlphaHeightAt(src, sampleX, sampleY, surfaceScale),
			}
			factor, err := svgFilterSpotLightFactor(light, target, surface, focusExponent, limitingConeAngle)
			if err != nil {
				return 0, err
			}
			total += factor
		}
	}
	return total / (samplesPerAxis * samplesPerAxis), nil
}

 
// svgFilterSpotLightLatticePixelFactor evaluates the spotlight at a lattice
// pixel. Subpixel coverage samples stay in lattice coordinates for height
// lookup, while every surface XY position is mapped back to device space
// before the light/target vectors are evaluated.
func svgFilterSpotLightLatticePixelFactor(heightMap *image.RGBA, x, y int, surfaceScale float64, light, target svgFilterVector3, focusExponent float64, limitingConeAngle *float64, lattice svgFilterLightingSamplingLattice) (float64, error) {
	if heightMap == nil || heightMap.Bounds().Empty() || heightMap.Bounds() != lattice.bounds ||
		!image.Pt(x, y).In(lattice.bounds) || !finiteMatrixValue(surfaceScale) ||
		!lattice.latticeToRaster.finite() {
		return 0, fmt.Errorf("invalid SVG spot-light lattice input")
	}
	if limitingConeAngle == nil {
		surface, err := svgFilterLightingLatticeSurfacePoint(heightMap, x, y, surfaceScale, lattice)
		if err != nil {
			return 0, err
		}
		return svgFilterSpotLightFactor(light, target, surface, focusExponent, nil)
	}
	const samplesPerAxis = 4
	total := 0.0
	for sy := 0; sy < samplesPerAxis; sy++ {
		for sx := 0; sx < samplesPerAxis; sx++ {
			latticeX := float64(x) + (float64(sx)+0.5)/samplesPerAxis
			latticeY := float64(y) + (float64(sy)+0.5)/samplesPerAxis
			rasterX, rasterY := lattice.latticeToRaster.point(latticeX, latticeY)
			if !finiteMatrixValue(rasterX) || !finiteMatrixValue(rasterY) {
				return 0, fmt.Errorf("non-finite SVG spot-light lattice sample position")
			}
			surface := svgFilterVector3{
				x: rasterX,
				y: rasterY,
				z: svgFilterAlphaHeightAt(heightMap, latticeX, latticeY, surfaceScale),
			}
			factor, err := svgFilterSpotLightFactor(light, target, surface, focusExponent, limitingConeAngle)
			if err != nil {
				return 0, err
			}
			total += factor
		}
	}
	return total / (samplesPerAxis * samplesPerAxis), nil
}

// svgFilterAlphaHeightAt bilinearly samples the alpha height field. Samples
// beyond the source rectangle contribute transparent black, as required for
// filter inputs; coordinates are expressed in pixel-edge space.
func svgFilterAlphaHeightAt(src *image.RGBA, x, y, surfaceScale float64) float64 {
	if src == nil || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(surfaceScale) {
		return 0
	}
	// Pixel centers are at n+0.5. Convert edge-space coordinates to the
	// integer-index coordinate system used by PixOffset.
	px, py := x-0.5, y-0.5
	bounds := src.Bounds()
	// Avoid converting enormous finite coordinates to int; all four
	// bilinear taps are transparent once the footprint is beyond this range.
	if px < float64(bounds.Min.X)-1 || px > float64(bounds.Max.X) ||
		py < float64(bounds.Min.Y)-1 || py > float64(bounds.Max.Y) {
		return 0
	}
	x0, y0 := int(math.Floor(px)), int(math.Floor(py))
	fx, fy := px-float64(x0), py-float64(y0)
	sample := func(ix, iy int) float64 {
		if !image.Pt(ix, iy).In(src.Bounds()) { return 0 }
		return float64(src.Pix[src.PixOffset(ix, iy)+3]) / 255 * surfaceScale
	}
	top := sample(x0, y0)*(1-fx) + sample(x0+1, y0)*fx
	bottom := sample(x0, y0+1)*(1-fx) + sample(x0+1, y0+1)*fx
	return top*(1-fy) + bottom*fy
}

// svgFilterSurfaceNormalForTransform calculates a device-space surface normal
// while honoring the full affine transform. Kernel offsets are first mapped
// from user space into device space; the resulting user-space height gradient
// is then transformed by the inverse transpose of the affine linear part.
// svgFilterSurfaceNormalForTransform calculates a device-space surface normal
// using the SVG 1.1 lighting Sobel kernels. The specification defines distinct
// kernels and scale factors for interior, edge, and corner pixels.
// svgFilterLightingNormalTransform returns a scale-normalized linear
// transform and determinant. Keeping the common scale separate avoids both
// overflow in a*d-b*c for large matrices and underflow for small matrices.
func svgFilterLightingNormalTransform(transform matrix) (scale, a, b, c, d, determinant float64, err error) {
	if !transform.finite() {
		return 0, 0, 0, 0, 0, 0, fmt.Errorf("invalid SVG filter normal transform")
	}
	scale = math.Max(math.Max(math.Abs(transform.a), math.Abs(transform.b)),
		math.Max(math.Abs(transform.c), math.Abs(transform.d)))
	if scale == 0 {
		return 0, 0, 0, 0, 0, 0, fmt.Errorf("singular SVG filter normal transform")
	}
	a, b, c, d = transform.a/scale, transform.b/scale, transform.c/scale, transform.d/scale
	determinant = a*d - b*c
	if !finiteMatrixValue(determinant) || determinant == 0 {
		return 0, 0, 0, 0, 0, 0, fmt.Errorf("singular SVG filter normal transform")
	}
	return scale, a, b, c, d, determinant, nil
}

func validateSVGFilterLightingTransform(transform matrix) error {
	_, _, _, _, _, _, err := svgFilterLightingNormalTransform(transform)
	return err
}

// svgFilterLightingSurfaceNormalForScale rescales the complete normal vector
// before applying the surface height multiplier. surfaceScale is an unrestricted
// finite SVG number; dividing all components by max(1, |surfaceScale|) preserves
// direction while avoiding overflow for very large finite height scales.
func svgFilterLightingSurfaceNormalForScale(du, dv, surfaceScale, scale, a, b, c, d, determinant float64) (svgFilterVector3, bool) {
	factor := 1.0
	if magnitude := math.Abs(surfaceScale); magnitude > 1 {
		factor = 1 / magnitude
	}
	du *= surfaceScale * factor
	dv *= surfaceScale * factor
	return svgFilterLightingSurfaceNormal(du, dv, scale*factor, a, b, c, d, determinant)
}

func svgFilterLightingSurfaceNormal(du, dv, scale, a, b, c, d, determinant float64) (svgFilterVector3, bool) {
	numeratorX := d*du - b*dv
	numeratorY := -c*du + a*dv
	absDeterminant := math.Abs(determinant)
	var candidate svgFilterVector3
	if absDeterminant < 1 {
		// Multiply the entire inverse-transpose result by |det| rather
		// than dividing by a tiny determinant, which could overflow.
		sign := math.Copysign(1, determinant)
		candidate = svgFilterVector3{
			x: -numeratorX * sign,
			y: -numeratorY * sign,
			z: scale * absDeterminant,
		}
	} else {
		candidate = svgFilterVector3{
			x: -numeratorX / determinant,
			y: -numeratorY / determinant,
			z: scale,
		}
	}
	return candidate.normalized()
}


// svgFilterLightingKernelUnits resolves omitted Lighting sampling distances to
// one active filter-raster pixel along each transformed primitive-unit basis
// vector. The supplied transform must therefore include filterRes mapping.
// SVG 1.1 permits implementations to use an offscreen pixel as the implicit
// sampling interval; explicit kernelUnitLength values remain in primitive
// user units and are never rewritten.
func svgFilterLightingKernelUnits(parameters svgFilterLightingParameters, transform matrix) (float64, float64, error) {
	if err := validateSVGFilterLightingTransform(transform); err != nil {
		return 0, 0, err
	}
	x, y := parameters.kernelUnitX, parameters.kernelUnitY
	if !parameters.kernelUnitXSpecified {
		x = 1 / math.Hypot(transform.a, transform.b)
	}
	if !parameters.kernelUnitYSpecified {
		y = 1 / math.Hypot(transform.c, transform.d)
	}
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x <= 0 || y <= 0 {
		return 0, 0, fmt.Errorf("invalid resolved SVG lighting sampling interval")
	}
	return x, y, nil
}


func svgFilterSurfaceNormalForTransform(src *image.RGBA, x, y int, surfaceScale, kernelUnitX, kernelUnitY float64, transform matrix) (svgFilterVector3, error) {
	if src == nil { return svgFilterVector3{}, fmt.Errorf("nil SVG filter height map") }
	if err := validateSVGFilterLightingTransform(transform); err != nil {
		return svgFilterVector3{}, err
	}
	if !finiteMatrixValue(surfaceScale) ||
		!finiteMatrixValue(kernelUnitX) || !finiteMatrixValue(kernelUnitY) ||
		kernelUnitX <= 0 || kernelUnitY <= 0 {
		return svgFilterVector3{}, fmt.Errorf("invalid SVG filter surface-normal parameters")
	}
	scale, normalA, normalB, normalC, normalD, determinant, err := svgFilterLightingNormalTransform(transform)
	if err != nil {
		return svgFilterVector3{}, err
	}
	bounds := src.Bounds()
	if !image.Pt(x, y).In(bounds) {
		return svgFilterVector3{}, fmt.Errorf("SVG filter normal sample outside source bounds")
	}

	// The normative 3x3 tables assume at least two samples along each
	// device axis. For a singleton raster dimension, estimate each user-space
	// derivative independently along its transformed kernel vector. A rotated
	// or sheared user axis can still have measurable support in the other
	// device dimension, so width/height must not decide whether du/dv exists.
	if bounds.Dx() == 1 || bounds.Dy() == 1 {
		cx, cy := float64(x)+0.5, float64(y)+0.5
		center := svgFilterAlphaHeightAt(src, cx, cy, 1)
		derivative := func(offsetX, offsetY, distance float64) float64 {
			beforeX, beforeY := cx-offsetX, cy-offsetY
			afterX, afterY := cx+offsetX, cy+offsetY
			inside := func(px, py float64) bool {
				return px >= float64(bounds.Min.X) && px <= float64(bounds.Max.X) &&
					py >= float64(bounds.Min.Y) && py <= float64(bounds.Max.Y)
			}
			hasBefore, hasAfter := inside(beforeX, beforeY), inside(afterX, afterY)
			before, after := center, center
			if hasBefore { before = svgFilterAlphaHeightAt(src, beforeX, beforeY, 1) }
			if hasAfter { after = svgFilterAlphaHeightAt(src, afterX, afterY, 1) }
			switch {
			case hasBefore && hasAfter:
				return (after-before)/(2*distance)
			case hasAfter:
				return (after-center)/distance
			case hasBefore:
				return (center-before)/distance
			default:
				return 0
			}
		}
		du := derivative(transform.a*kernelUnitX, transform.b*kernelUnitX, kernelUnitX)
		dv := derivative(transform.c*kernelUnitY, transform.d*kernelUnitY, kernelUnitY)
		normal, ok := svgFilterLightingSurfaceNormalForScale(du, dv, surfaceScale, scale,
			normalA, normalB, normalC, normalD, determinant)
		if !ok { return svgFilterVector3{}, fmt.Errorf("unable to normalize transformed SVG filter surface normal") }
		return normal, nil
	}


	// Sobel coefficients are the normative SVG 1.1 15.14 tables. The
	// factors account for the different support available at image edges.
	var kx, ky [3][3]float64
	factorX, factorY := 1/(4*kernelUnitX), 1/(4*kernelUnitY)
	cx, cy := float64(x)+0.5, float64(y)+0.5
	dxX, dxY := transform.a*kernelUnitX, transform.b*kernelUnitX
	dyX, dyY := transform.c*kernelUnitY, transform.d*kernelUnitY
	// Select edge tables in the transformed sampling lattice. A negative
	// user-X sample can cross a device top/right edge after rotation or shear;
	// the corresponding user-Y sample can cross a device left/bottom edge.
	insideSampleCenters := func(px, py float64) bool {
		return px >= float64(bounds.Min.X)+0.5 && px <= float64(bounds.Max.X)-0.5 &&
			py >= float64(bounds.Min.Y)+0.5 && py <= float64(bounds.Max.Y)-0.5
	}
	left := !insideSampleCenters(cx-dxX, cy-dxY)
	right := !insideSampleCenters(cx+dxX, cy+dxY)
	top := !insideSampleCenters(cx-dyX, cy-dyY)
	bottom := !insideSampleCenters(cx+dyX, cy+dyY)

	// Under a rotated or sheared transform, even a single clipped lattice
	// axis can have a support pattern that differs from the eight axis-aligned
	// Sobel edge tables. A corner sample may cross two unrelated device edges
	// without either complete lattice axis being outside. For every clipped
	// affine neighborhood, fit the local height plane to the valid lattice
	// taps instead of selecting an edge table based only on four booleans.
	// This preserves exact gradients for planar fields at all transformed edges.
	const affineSupportEpsilon = 1e-12
	affineKernel := math.Abs(transform.b) > affineSupportEpsilon ||
		math.Abs(transform.c) > affineSupportEpsilon
	if affineKernel && (left || right || top || bottom) {
		var count int
		var sumU, sumV, sumH float64
		var samples [9][3]float64
		index := 0
		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				u, v := float64(col-1), float64(row-1)
				sampleX := cx + u*dxX + v*dyX
				sampleY := cy + u*dxY + v*dyY
				if !insideSampleCenters(sampleX, sampleY) {
					continue
				}
				h := svgFilterAlphaHeightAt(src, sampleX, sampleY, 1)
				samples[index] = [3]float64{u, v, h}
				index++
				count++
				sumU += u
				sumV += v
				sumH += h
			}
		}
		if count >= 3 {
			meanU, meanV, meanH := sumU/float64(count), sumV/float64(count), sumH/float64(count)
			var uu, uv, vv, uh, vh float64
			for i := 0; i < index; i++ {
				u := samples[i][0] - meanU
				v := samples[i][1] - meanV
				h := samples[i][2] - meanH
				uu += u * u
				uv += u * v
				vv += v * v
				uh += u * h
				vh += v * h
			}
			covarianceDeterminant := uu*vv - uv*uv
			if finiteMatrixValue(covarianceDeterminant) && covarianceDeterminant > 1e-12 {
				slopeU := (uh*vv - vh*uv) / covarianceDeterminant
				slopeV := (vh*uu - uh*uv) / covarianceDeterminant
				// The normative Sobel tables have a factor-of-two gain for a
				// linear ramp; retain that normalization when fitting the
				// truncated affine boundary neighborhood.
				du, dv := 2*slopeU/kernelUnitX, 2*slopeV/kernelUnitY
				normal, ok := svgFilterLightingSurfaceNormalForScale(du, dv, surfaceScale, scale,
					normalA, normalB, normalC, normalD, determinant)
				if ok {
					return normal, nil
				}
			}
		}
	}

	switch {
	case top && left:
		factorX, factorY = 2/(3*kernelUnitX), 2/(3*kernelUnitY)
		kx = [3][3]float64{{0,0,0},{0,-2,2},{0,-1,1}}
		ky = [3][3]float64{{0,0,0},{0,-2,-1},{0,2,1}}
	case top && right:
		factorX, factorY = 2/(3*kernelUnitX), 2/(3*kernelUnitY)
		kx = [3][3]float64{{0,0,0},{-2,2,0},{-1,1,0}}
		ky = [3][3]float64{{0,0,0},{-1,-2,0},{1,2,0}}
	case bottom && left:
		factorX, factorY = 2/(3*kernelUnitX), 2/(3*kernelUnitY)
		kx = [3][3]float64{{0,-1,1},{0,-2,2},{0,0,0}}
		ky = [3][3]float64{{0,-2,-1},{0,2,1},{0,0,0}}
	case bottom && right:
		factorX, factorY = 2/(3*kernelUnitX), 2/(3*kernelUnitY)
		kx = [3][3]float64{{-1,1,0},{-2,2,0},{0,0,0}}
		ky = [3][3]float64{{-1,-2,0},{1,2,0},{0,0,0}}
	case top:
		factorX, factorY = 1/(3*kernelUnitX), 1/(2*kernelUnitY)
		kx = [3][3]float64{{0,0,0},{-2,0,2},{-1,0,1}}
		ky = [3][3]float64{{0,0,0},{-1,-2,-1},{1,2,1}}
	case bottom:
		factorX, factorY = 1/(3*kernelUnitX), 1/(2*kernelUnitY)
		kx = [3][3]float64{{-1,0,1},{-2,0,2},{0,0,0}}
		ky = [3][3]float64{{-1,-2,-1},{1,2,1},{0,0,0}}
	case left:
		factorX, factorY = 1/(2*kernelUnitX), 1/(3*kernelUnitY)
		kx = [3][3]float64{{0,-1,1},{0,-2,2},{0,-1,1}}
		ky = [3][3]float64{{0,-2,-1},{0,0,0},{0,2,1}}
	case right:
		factorX, factorY = 1/(2*kernelUnitX), 1/(3*kernelUnitY)
		kx = [3][3]float64{{-1,1,0},{-2,2,0},{-1,1,0}}
		ky = [3][3]float64{{-1,-2,0},{0,0,0},{1,2,0}}
	default:
		kx = [3][3]float64{{-1,0,1},{-2,0,2},{-1,0,1}}
		ky = [3][3]float64{{-1,-2,-1},{0,0,0},{1,2,1}}
	}

	var sumX, sumY float64
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			sampleX := cx + float64(col-1)*dxX + float64(row-1)*dyX
			sampleY := cy + float64(col-1)*dxY + float64(row-1)*dyY
			alpha := svgFilterAlphaHeightAt(src, sampleX, sampleY, 1)
			sumX += kx[row][col] * alpha
			sumY += ky[row][col] * alpha
		}
	}
	du := factorX * sumX
	dv := factorY * sumY

	// Convert the user-space height gradient to device space with the
	// inverse transpose of the affine linear transform.
	normal, ok := svgFilterLightingSurfaceNormalForScale(du, dv, surfaceScale, scale,
		normalA, normalB, normalC, normalD, determinant)
	if !ok { return svgFilterVector3{}, fmt.Errorf("unable to normalize transformed SVG filter surface normal") }
	return normal, nil
}

