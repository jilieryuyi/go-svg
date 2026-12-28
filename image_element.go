package svg2image

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"mime"
	"net/url"
	"strings"
	"strconv"
)

// parseSVGDataURIHeader centralizes RFC 2397 metadata parsing for image and
// feImage resources. Resource decoding and budgets remain caller-specific.
func parseSVGDataURIHeader(uri string) (mediaType, payload string, base64Encoded bool, err error) {
	if len(uri) < len("data:") || !strings.EqualFold(uri[:len("data:")], "data:") {
		return "", "", false, errors.New("invalid SVG data URI scheme")
	}
	meta, payload, ok := strings.Cut(uri[len("data:"):], ",")
	if !ok {
		return "", "", false, errors.New("invalid SVG data URI: missing comma separator")
	}
	base64Encoded = strings.HasSuffix(strings.ToLower(meta), ";base64")
	if base64Encoded {
		meta = meta[:len(meta)-len(";base64")]
	}
	mediaType, _, err = mime.ParseMediaType(meta)
	if err != nil {
		return "", "", false, fmt.Errorf("invalid SVG data URI MIME type: %w", err)
	}
	return strings.ToLower(mediaType), payload, base64Encoded, nil
}

// decodeEmbeddedSVGImage accepts bounded RFC 2397 data URIs. The renderer
// never performs network or filesystem access while processing SVG.
func decodeEmbeddedSVGImage(uri string, budget *temporarySurfaceBudget, targetWidth, targetHeight float64) (image.Image, func(), error) {
	if budget == nil {
		return nil, nil, errors.New("nil temporary surface budget for embedded SVG image")
	}
	mediaType, payload, base64Encoded, err := parseSVGDataURIHeader(uri)
	if err != nil {
		if !strings.HasPrefix(strings.ToLower(uri), "data:") {
			return nil, nil, errors.New("external SVG image references are not supported")
		}
		return nil, nil, fmt.Errorf("invalid SVG image data URI: %w", err)
	}
	if offset := strings.IndexAny(payload, "\r\n"); offset >= 0 {
		return nil, nil, fmt.Errorf("invalid SVG image data URI: line breaks are not permitted (byte 0x%02x at payload offset %d)", payload[offset], offset)
	}
	if mediaType == "image/svg+xml" {
		return decodeEmbeddedSVGDocument(payload, base64Encoded, budget, targetWidth, targetHeight)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, nil, fmt.Errorf("unsupported SVG image data MIME type %q", mediaType)
	}
	var decodedPayload string
	if base64Encoded {
		if strings.ContainsAny(payload, "\r\n") {
			return nil, nil, errors.New("invalid SVG image data URI: line breaks are not permitted")
		}
		// Enforce the encoded-input ceiling before validating Base64 structure.
		// Oversized attacker-controlled payloads must consistently report the
		// resource limit even when their final quantum is malformed.
		if embeddedSVGBase64InputExceedsLimit(payload) {
			return nil, nil, ErrInputTooLarge
		}
		decodedSize, sizeErr := embeddedSVGBase64DecodedSize(payload)
		if sizeErr != nil {
			return nil, nil, fmt.Errorf("invalid SVG image data URI: %w", sizeErr)
		}
		if decodedSize > maxEmbeddedSVGResourceBytes {
			return nil, nil, ErrInputTooLarge
		}
	} else {
		if int64(len(payload)) > maxEmbeddedSVGResourceBytes*3 {
			return nil, nil, ErrInputTooLarge
		}
		decodedPayload, err = url.PathUnescape(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid SVG image data URI percent-encoding: %w", err)
		}
		if int64(len(decodedPayload)) > maxEmbeddedSVGResourceBytes {
			return nil, nil, ErrInputTooLarge
		}
	}
	newReader := func() io.Reader {
		if base64Encoded {
			return base64.NewDecoder(base64.StdEncoding.Strict(), strings.NewReader(payload))
		}
		return strings.NewReader(decodedPayload)
	}
	// Validate the complete payload before image decoding. Base64 remains
	// streaming; percent-encoded data is bounded before PathUnescape allocates.
	if _, err := io.Copy(io.Discard, newReader()); err != nil {
		return nil, nil, fmt.Errorf("invalid SVG image data URI: %w", err)
	}
	cfg, format, err := image.DecodeConfig(newReader())
	if err != nil { return nil, nil, fmt.Errorf("inspect embedded SVG image: %w", err) }
	expectedFormat := map[string]string{
		"image/png":  "png",
		"image/jpeg": "jpeg",
		"image/gif":  "gif",
	}[mediaType]
	if format != expectedFormat {
		return nil, nil, fmt.Errorf("embedded SVG image MIME type %q does not match decoded format %q", mediaType, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > (64<<20)/int64(cfg.Height) {
		return nil, nil, errors.New("embedded SVG image exceeds the 64-megapixel decode limit")
	}
	release, err := budget.reservePixels(int64(cfg.Width)*int64(cfg.Height))
	if err != nil { return nil, nil, fmt.Errorf("embedded SVG image exceeds temporary pixel budget: %w", err) }
	decodeReader := newReader()
	img, _, err := image.Decode(decodeReader)
	if err != nil { release(); return nil, nil, fmt.Errorf("decode embedded SVG image: %w", err) }
	// strings.Reader implements io.ByteReader, so the standard image decoders
	// leave any bytes after the image payload unread. Reject suffix data rather
	// than silently accepting a different resource than the data URI contains.
	if reader, ok := decodeReader.(*strings.Reader); ok && reader.Len() != 0 {
		release()
		return nil, nil, errors.New("embedded raster image contains trailing data")
	}
	return img, release, nil
}

// validateEmbeddedSVGDocumentDataURI performs the structural/security preflight for
// an SVG data URI without allocating and rasterizing a 1024px working image.
// Filter preflight runs before primitive execution; rendering here duplicated
// the full embedded-document render and made small feImage resources needlessly
// expensive (the actual primitive decodes/rasterizes the resource once later).
func validateEmbeddedSVGDocumentDataURI(uri string) error {
	mediaType, payload, base64Encoded, err := parseSVGDataURIHeader(uri)
	if err != nil {
		return fmt.Errorf("invalid embedded SVG data URI: %w", err)
	}
	if mediaType != "image/svg+xml" {
		return fmt.Errorf("embedded SVG data URI has MIME type %q, want image/svg+xml", mediaType)
	}
	if offset := strings.IndexAny(payload, "\r\n"); offset >= 0 {
		return fmt.Errorf("invalid embedded SVG data URI: line breaks are not permitted (byte 0x%02x at payload offset %d)", payload[offset], offset)
	}
	var raw []byte
	if base64Encoded {
		if embeddedSVGBase64InputExceedsLimit(payload) {
			return ErrInputTooLarge
		}
		decodedSize, sizeErr := embeddedSVGBase64DecodedSize(payload)
		if sizeErr != nil {
			return fmt.Errorf("invalid embedded SVG data URI: %w", sizeErr)
		}
		if decodedSize > maxEmbeddedSVGResourceBytes {
			return ErrInputTooLarge
		}
		raw, err = base64.StdEncoding.Strict().DecodeString(payload)
	} else {
		if int64(len(payload)) > maxEmbeddedSVGResourceBytes*3 {
			return ErrInputTooLarge
		}
		var decoded string
		decoded, err = url.PathUnescape(payload)
		if err == nil {
			if int64(len(decoded)) > maxEmbeddedSVGResourceBytes {
				return ErrInputTooLarge
			}
			raw = []byte(decoded)
		}
	}
	if err != nil {
		return fmt.Errorf("invalid embedded SVG data URI: %w", err)
	}
	root, err := parseSVG(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("parse embedded SVG document: %w", err)
	}
	var inspect func(*svgNode) error
	inspect = func(node *svgNode) error {
		if node == nil {
			return nil
		}
		if node.name == "image" || node.name == "feImage" {
			return errors.New("nested image references are disabled in embedded SVG documents")
		}
		for _, child := range node.children {
			if err := inspect(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := inspect(root); err != nil {
		return err
	}
	if ratio, ok := svgIntrinsicAspectRatio(root); ok && (ratio <= 0 || !finiteMatrixValue(ratio)) {
		return errors.New("embedded SVG has invalid intrinsic aspect ratio")
	}
	return nil
}

// embeddedSVGOverflowViewBox computes a conservative expanded viewBox for the
// supported overflow:visible subset. It deliberately falls back to the original
// viewport when effects or transforms need paint-bound models not implemented
// by this path. The returned viewport rectangle is kept separate from the
// expanded raster rectangle so intrinsic image sizing remains unchanged.
func embeddedSVGOverflowViewBox(root *svgNode) (floatBounds, floatBounds, bool) {
	if root == nil || !strings.EqualFold(strings.TrimSpace(nodeProperty(root, "overflow")), "visible") {
		return floatBounds{}, floatBounds{}, false
	}
	vx, vy, vw, vh, hasViewBox, err := parseViewBox(root.attrs["viewBox"])
	if err != nil || !hasViewBox || vw <= 0 || vh <= 0 {
		return floatBounds{}, floatBounds{}, false
	}
	// A transformed root needs the inverse mapping of its expanded paint bounds
	// back into viewBox space. Keep this optimization fail-closed for now.
	if strings.TrimSpace(nodeProperty(root, "transform")) != "" {
		return floatBounds{}, floatBounds{}, false
	}
	// Intrinsic width/height ratio and viewBox ratio are independent in SVG.
	// Raster coordinates are mapped from viewBox space with non-uniform scaling
	// (the embedded document is rendered with preserveAspectRatio=none), while
	// the original intrinsic ratio remains authoritative for image sizing.
	viewport := floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}
	ids := make(map[string]*svgNode)
	var collect func(*svgNode)
	collect = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { ids[id] = n }
		for _, child := range n.children { collect(child) }
	}
	collect(root)
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	parent = styleFor(root, parent)

	// Expanding the root viewBox also expands its user-space viewport. That
	// changes percentage geometry inside the document (notably width/height on
	// a <use> that instantiates a symbol). Measure repeatedly against the
	// current expanded viewport until the paint bounds reach a fixed point;
	// a single pass against the original viewBox underestimates such content.
	expanded := viewport
	converged := false
	for iteration := 0; iteration < 128; iteration++ {
		viewportWidth := expanded.maxX - expanded.minX
		viewportHeight := expanded.maxY - expanded.minY
		next := expanded
		for _, child := range root.children {
			switch child.name {
			case "defs", "symbol", "clipPath", "filter", "linearGradient", "radialGradient", "pattern", "mask", "marker", "title", "desc", "metadata", "style":
				continue
			}
			if !svgSubtreeHasSupportedPaintBounds(child, parent, ids, make(map[string]bool)) {
				return floatBounds{}, floatBounds{}, false
			}
			bounds, boundsErr := nodeGeometryBoundsWithViewport(child, ids, make(map[string]bool),
				viewportWidth, viewportHeight, parent.fontSize, rootComputedFontSize(root), nil,
				svgBoundsOptions{parentStyle: parent, includeStroke: true, skipUseHostTransform: true})
			if boundsErr != nil { return floatBounds{}, floatBounds{}, false }
			transform, transformErr := nodeTransform(child)
			if transformErr != nil { return floatBounds{}, floatBounds{}, false }
			var transformed floatBounds
			if boundsErr = transformed.addBoundsChecked(bounds, transform); boundsErr != nil {
				return floatBounds{}, floatBounds{}, false
			}
			if transformed.valid {
				next.addPoint(transformed.minX, transformed.minY)
				next.addPoint(transformed.maxX, transformed.maxY)
			}
		}
		if !next.finite() { return floatBounds{}, floatBounds{}, false }
		close := func(a, b float64) bool {
			return math.Abs(a-b) <= 1e-10*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
		}
		if close(next.minX, expanded.minX) && close(next.minY, expanded.minY) &&
			close(next.maxX, expanded.maxX) && close(next.maxY, expanded.maxY) {
			expanded = next
			converged = true
			break
		}
		expanded = next
	}
	// A percentage-dependent expansion that does not settle within the bounded
	// iteration budget is not safe to rasterize using an incomplete viewport.
	// A fully clipped or transformed subtree can be supported even when its
	// final paint bounds remain inside the original viewBox. Equality here is
	// not evidence of an unsupported overflow model; it only means no raster
	// expansion is necessary. Keep the original viewport as the raster bounds.
	if !converged {
		return floatBounds{}, floatBounds{}, false
	}
	return viewport, expanded, true
}

// embeddedSVGViewBoxPixelCoordinate maps a finite viewBox coordinate into
// the bounded raster grid. The normalized result is clamped before integer
// conversion so rounding at either edge cannot escape the allocated bounds.
func embeddedSVGViewBoxPixelCoordinate(coordinate, minimum, extent float64, pixels int) (int, bool) {
	if pixels <= 0 || !finiteMatrixValue(coordinate) || !finiteMatrixValue(minimum) ||
		!finiteMatrixValue(extent) || extent <= 0 {
		return 0, false
	}
	delta := coordinate - minimum
	if !finiteMatrixValue(delta) {
		return 0, false
	}
	position := 0.0
	switch {
	case delta <= 0:
		position = 0
	case delta >= extent:
		position = float64(pixels)
	default:
		position, _ = rootSVGScaledProductRatio(1, delta, float64(pixels), extent, 1)
		if !finiteMatrixValue(position) {
			return 0, false
		}
	}
	position = math.Max(0, math.Min(float64(pixels), position))
	return int(math.Round(position)), true
}

// embeddedSVGBase64InputExceedsLimit checks the encoded-input ceiling before
// validating Base64 structure. Oversized attacker-controlled input must be
// rejected consistently even when its final quantum is malformed.
func embeddedSVGBase64InputExceedsLimit(payload string) bool {
	maxEncoded := base64.StdEncoding.EncodedLen(int(maxEmbeddedSVGResourceBytes))
	return len(payload) > maxEncoded
}

// embeddedSVGBase64DecodedSize validates the canonical encoded shape and
// reports its exact decoded byte count without allocating the decoded payload.
func embeddedSVGBase64DecodedSize(payload string) (int64, error) {
	if len(payload)%4 != 0 {
		return 0, errors.New("invalid Base64 length")
	}
	padding := 0
	if strings.HasSuffix(payload, "==") {
		padding = 2
	} else if strings.HasSuffix(payload, "=") {
		padding = 1
	}
	body := payload[:len(payload)-padding]
	if strings.Contains(body, "=") {
		return 0, errors.New("invalid Base64 padding")
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') || c == '+' || c == '/') {
			return 0, errors.New("invalid Base64 character")
		}
	}
	decoded := base64.StdEncoding.DecodedLen(len(payload)) - padding
	if decoded < 0 {
		return 0, errors.New("invalid Base64 padding")
	}
	return int64(decoded), nil
}

// decodeEmbeddedSVGDocument parses and rasterizes a data-URI SVG as a separate
// document. It deliberately rejects nested image elements: SVG secure static
// mode does not permit recursive image embedding, external resource loading,
// scripts, or document-to-document resource traversal.
func decodeEmbeddedSVGDocument(payload string, base64Encoded bool, budget *temporarySurfaceBudget, targetWidth, targetHeight float64) (image.Image, func(), error) {
	if budget == nil { return nil, nil, errors.New("nil resource budget for embedded SVG document") }
	var raw []byte
	if base64Encoded {
		if embeddedSVGBase64InputExceedsLimit(payload) {
			return nil, nil, ErrInputTooLarge
		}
		decodedSize, sizeErr := embeddedSVGBase64DecodedSize(payload)
		if sizeErr != nil {
			return nil, nil, fmt.Errorf("invalid embedded SVG data URI: %w", sizeErr)
		}
		if decodedSize > maxEmbeddedSVGResourceBytes {
			return nil, nil, ErrInputTooLarge
		}
		releaseBytes, err := budget.reserveEmbeddedSVGBytes(int64(decodedSize))
		if err != nil {
			return nil, nil, fmt.Errorf("embedded SVG source exceeds resource budget: %w", err)
		}
		defer releaseBytes()
		raw, err = base64.StdEncoding.Strict().DecodeString(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid embedded SVG data URI: %w", err)
		}
	} else {
		if int64(len(payload)) > maxEmbeddedSVGResourceBytes*3 {
			return nil, nil, ErrInputTooLarge
		}
		decoded, err := url.PathUnescape(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid embedded SVG data URI percent-encoding: %w", err)
		}
		if int64(len(decoded)) > maxEmbeddedSVGResourceBytes {
			return nil, nil, ErrInputTooLarge
		}
		releaseBytes, err := budget.reserveEmbeddedSVGBytes(int64(len(decoded)))
		if err != nil {
			return nil, nil, fmt.Errorf("embedded SVG source exceeds resource budget: %w", err)
		}
		defer releaseBytes()
		raw = []byte(decoded)
	}
	identity := fmt.Sprintf("data-svg:%x", sha256.Sum256(raw))
	leaveReference, err := budget.enterEmbeddedSVGReference(identity)
	if err != nil { return nil, nil, err }
	defer leaveReference()
	root, err := parseSVG(bytes.NewReader(raw))
	if err != nil { return nil, nil, fmt.Errorf("parse embedded SVG document: %w", err) }
	var inspect func(*svgNode) error
	inspect = func(node *svgNode) error {
		if node.name == "image" || node.name == "feImage" { return errors.New("nested image references are disabled in embedded SVG documents") }
		for _, child := range node.children { if err := inspect(child); err != nil { return err } }
		return nil
	}
	if err := inspect(root); err != nil { return nil, nil, err }
	ratio, hasRatio := svgIntrinsicAspectRatio(root)
	if !hasRatio {
		if targetWidth <= 0 || targetHeight <= 0 || !finiteMatrixValue(targetWidth) || !finiteMatrixValue(targetHeight) {
			ratio = 1
		} else { ratio = targetWidth / targetHeight }
	}
	if ratio <= 0 || !finiteMatrixValue(ratio) { return nil, nil, errors.New("embedded SVG has invalid intrinsic aspect ratio") }
	// Preserve intrinsic sizing before changing the temporary root viewport
	// used to rasterize overflow-visible paint. The expanded raster viewport
	// must be large enough for the renderer's root viewport clip as well as
	// the expanded viewBox; otherwise paint outside the original root viewport
	// is discarded before the image element can sample the expanded pixels.
	intrinsicWidth, intrinsicHeight, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio :=
		svgEmbeddedIntrinsicSizing(root, ratio, hasRatio)
	// Expand only the explicitly supported overflow:visible subset. The
	// intrinsic viewport remains a sub-rectangle of the allocated raster.
	viewportViewBox, expandedViewBox, expanded := embeddedSVGOverflowViewBox(root)
	if expanded {
		expandedWidth := expandedViewBox.maxX - expandedViewBox.minX
		expandedHeight := expandedViewBox.maxY - expandedViewBox.minY
		root.attrs["viewBox"] = fmt.Sprintf("%.17g %.17g %.17g %.17g",
			expandedViewBox.minX, expandedViewBox.minY, expandedWidth, expandedHeight)
		// Width/height are CSS viewport dimensions, not viewBox user units.
		// Scale each original intrinsic dimension by the corresponding viewBox
		// expansion so a non-square intrinsic ratio remains aligned with the
		// expanded user-space rectangle (for example, 20x10 over a 10x10
		// viewBox becomes 24x10 when the expanded viewBox is 12x10).
		expandedRootWidth, widthOK := rootSVGScaledDimension(intrinsicWidth, expandedWidth, viewportViewBox.maxX-viewportViewBox.minX)
		expandedRootHeight, heightOK := rootSVGScaledDimension(intrinsicHeight, expandedHeight, viewportViewBox.maxY-viewportViewBox.minY)
		if !widthOK || !heightOK {
			return nil, nil, errors.New("embedded SVG overflow produced invalid root viewport dimensions")
		}
		root.attrs["width"] = strconv.FormatFloat(expandedRootWidth, 'g', -1, 64)
		root.attrs["height"] = strconv.FormatFloat(expandedRootHeight, 'g', -1, 64)
	}
	rasterRatio := ratio
	if expanded {
		// Preserve the intrinsic viewport's pixel aspect ratio even when the
		// expanded viewBox has a different aspect ratio. The full raster may
		// therefore use non-square pixel density in viewBox coordinates; its
		// viewportBounds still maps to the intrinsic width/height ratio.
		expandedWidth := expandedViewBox.maxX - expandedViewBox.minX
		expandedHeight := expandedViewBox.maxY - expandedViewBox.minY
		viewportWidth := viewportViewBox.maxX - viewportViewBox.minX
		viewportHeight := viewportViewBox.maxY - viewportViewBox.minY
		// Compute ratio * expandedWidth * viewportHeight /
		// (viewportWidth * expandedHeight) without overflowing an
		// intermediate when the final ratio is representable.
		rasterRatio, _ = rootSVGScaledProductRatio(
			ratio, expandedWidth, viewportHeight, viewportWidth, expandedHeight)
		if rasterRatio <= 0 || !finiteMatrixValue(rasterRatio) {
			return nil, nil, errors.New("embedded SVG overflow produced invalid raster aspect ratio")
		}
	}
	// Rasterize at a bounded working resolution. Expanded content changes
	// allocation dimensions, never the source's intrinsic sizing ratio.
	// Oversample the requested display size, but avoid a megapixel render
	// when the caller has no concrete target dimensions (for example, a
	// standalone decode used by a filter primitive).
	maxSide := 256
	if targetWidth > 0 && targetHeight > 0 &&
		finiteMatrixValue(targetWidth) && finiteMatrixValue(targetHeight) {
		targetSide := math.Ceil(math.Max(targetWidth, targetHeight) * 2)
		// The requested display dimensions are the quality floor. A fixed
		// 64px minimum made a 1x1 feImage decode render 2,048 pixels for a
		// tiny intrinsic SVG even though the caller can only consume one
		// destination pixel. Keep 2x oversampling, with a 2px safety floor.
		if targetSide < 2 {
			targetSide = 2
		}
		if targetSide > 1024 {
			targetSide = 1024
		}
		maxSide = int(targetSide)
	}
	rasterWidth, rasterHeight := maxSide, maxSide
	if rasterRatio >= 1 {
		rasterHeight = max(1, int(math.Round(float64(maxSide)/rasterRatio)))
	} else {
		rasterWidth = max(1, int(math.Round(float64(maxSide)*rasterRatio)))
	}
	if int64(rasterWidth) > maxTemporarySurfacePixels/int64(rasterHeight) { return nil, nil, ErrTemporaryPixelLimit }
	releasePixels, err := budget.reservePixels(int64(rasterWidth)*int64(rasterHeight))
	if err != nil { return nil, nil, fmt.Errorf("embedded SVG raster exceeds temporary pixel budget: %w", err) }
	raster := image.NewRGBA(image.Rect(0, 0, rasterWidth, rasterHeight))
	// SVG 2 treats preserveAspectRatio on an SVG document embedded by image
	// as none; do not let the child document letterbox within its raster.
	originalPAR, hadPAR := root.attrs["preserveAspectRatio"]
	root.attrs["preserveAspectRatio"] = "none"
	_, _, renderErr := renderTreeWithBudget(root, raster, budget)
	if hadPAR { root.attrs["preserveAspectRatio"] = originalPAR } else { delete(root.attrs, "preserveAspectRatio") }
	if renderErr != nil { releasePixels(); return nil, nil, fmt.Errorf("render embedded SVG document: %w", renderErr) }
	viewportBounds := raster.Bounds()
	if expanded {
		expandedWidth := expandedViewBox.maxX - expandedViewBox.minX
		expandedHeight := expandedViewBox.maxY - expandedViewBox.minY
		x0, okX0 := embeddedSVGViewBoxPixelCoordinate(viewportViewBox.minX, expandedViewBox.minX, expandedWidth, rasterWidth)
		y0, okY0 := embeddedSVGViewBoxPixelCoordinate(viewportViewBox.minY, expandedViewBox.minY, expandedHeight, rasterHeight)
		x1, okX1 := embeddedSVGViewBoxPixelCoordinate(viewportViewBox.maxX, expandedViewBox.minX, expandedWidth, rasterWidth)
		y1, okY1 := embeddedSVGViewBoxPixelCoordinate(viewportViewBox.maxY, expandedViewBox.minY, expandedHeight, rasterHeight)
		if !okX0 || !okY0 || !okX1 || !okY1 {
			releasePixels()
			return nil, nil, errors.New("embedded SVG viewport cannot be mapped to raster coordinates")
		}
		viewportBounds = image.Rect(x0, y0, x1, y1).Intersect(raster.Bounds())
	}
	return &embeddedSVGRaster{Image: raster, viewportBounds: viewportBounds,
		intrinsicWidth: intrinsicWidth, intrinsicHeight: intrinsicHeight,
		hasIntrinsicWidth: hasIntrinsicWidth, hasIntrinsicHeight: hasIntrinsicHeight,
		hasIntrinsicRatio: hasIntrinsicRatio}, releasePixels, nil
}

// embeddedSVGRaster separates the referenced document's intrinsic viewport from
// its allocated pixel bounds. They are identical for today's bounded raster,
// but may differ when root overflow:visible is rasterized beyond that viewport.
type embeddedSVGRaster struct {
	image.Image
	viewportBounds image.Rectangle
	intrinsicWidth, intrinsicHeight float64
	hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio bool
}

// svgEmbeddedIntrinsicDimensions computes CSS intrinsic dimensions separately
// from the bounded raster's pixel allocation. A viewBox contributes an aspect
// ratio, not user-unit dimensions. Ratio-only resources use a contain fit
// against the 300x150 default object size.
func svgEmbeddedIntrinsicSizing(root *svgNode, ratio float64, hasRatio bool) (width, height float64, hasWidth, hasHeight, hasIntrinsicRatio bool) {
	if root == nil { return 300, 150, false, false, false }
	// Keep natural dimensions and the natural ratio distinct from the 300x150
	// default object size. The default size is a fallback, not an intrinsic
	// ratio: treating it as 2:1 incorrectly scales a missing axis when only
	// the other axis is specified.
	widthValue := rootSVGDimensionValue(root, "width")
	heightValue := rootSVGDimensionValue(root, "height")
	w := number(widthValue, math.NaN())
	h := number(heightValue, math.NaN())
	wOK := w > 0 && finiteMatrixValue(w)
	hOK := h > 0 && finiteMatrixValue(h)
	switch {
	case wOK && hOK:
		return w, h, true, true, true
	case wOK && hasRatio && ratio > 0 && finiteMatrixValue(ratio):
		derivedHeight, derivedOK := rootSVGScaledDimension(w, 1, ratio)
		if derivedOK {
			return w, derivedHeight, true, true, true
		}
		return w, 150, true, false, false
	case hOK && hasRatio && ratio > 0 && finiteMatrixValue(ratio):
		derivedWidth, derivedOK := rootSVGScaledDimension(h, ratio, 1)
		if derivedOK {
			return derivedWidth, h, true, true, true
		}
		return 300, h, false, true, false
	case wOK:
		return w, 150, true, false, false
	case hOK:
		return 300, h, false, true, false
	case hasRatio && ratio > 0 && finiteMatrixValue(ratio):
		if ratio >= 2 {
			height, ok := rootSVGScaledDimension(300, 1, ratio)
			if !ok { height = 150 }
			return 300, height, false, false, true
		}
		width, ok := rootSVGScaledDimension(150, ratio, 1)
		if !ok { width = 150 }
		return width, 150, false, false, true
	default:
		return 300, 150, false, false, false
	}
}

// svgEmbeddedIntrinsicDimensions is retained as a compact compatibility
// helper for focused tests; sizing code uses the richer metadata above.
func svgEmbeddedIntrinsicDimensions(root *svgNode, ratio float64, hasRatio bool) (float64, float64) {
	width, height, _, _, _ := svgEmbeddedIntrinsicSizing(root, ratio, hasRatio)
	return width, height
}

// svgImageIntrinsicDimensions returns CSS intrinsic dimensions rather than the
// source bitmap's working raster resolution.
func svgImageIntrinsicSizing(src image.Image) (width, height float64, hasWidth, hasHeight, hasRatio bool) {
	if raster, ok := src.(*embeddedSVGRaster); ok {
		return raster.intrinsicWidth, raster.intrinsicHeight,
			raster.hasIntrinsicWidth, raster.hasIntrinsicHeight, raster.hasIntrinsicRatio
	}
	if src == nil { return 0, 0, false, false, false }
	bounds := src.Bounds()
	width, height = float64(bounds.Dx()), float64(bounds.Dy())
	return width, height, width > 0, height > 0, width > 0 && height > 0
}

func svgImageIntrinsicDimensions(src image.Image) (float64, float64) {
	width, height, _, _, _ := svgImageIntrinsicSizing(src)
	return width, height
}

// svgImageIntrinsicBounds returns the source rectangle that determines the
// replaced image's intrinsic dimensions and preserveAspectRatio fitting. The
// full image Bounds may later include painted pixels outside this rectangle.
func svgImageIntrinsicBounds(src image.Image) image.Rectangle {
	if raster, ok := src.(*embeddedSVGRaster); ok {
		// An empty intrinsic viewport is meaningful: the allocated raster may
		// contain painted overflow, but none of it belongs to the source viewport.
		return raster.viewportBounds
	}
	if src == nil {
		return image.Rectangle{}
	}
	return src.Bounds()
}

// svgIntrinsicAspectRatio returns the SVG 2 intrinsic aspect ratio for an
// embedded SVG root. Absolute width and height take precedence; otherwise a
// valid viewBox supplies the ratio. Percentage and auto dimensions are not
// intrinsic dimensions. A false result means the resource has no intrinsic
// aspect ratio and the referencing image must fill its positioning rectangle.
// svgIntrinsicAbsoluteLength converts an absolute CSS/SVG length to CSS px.
// Unitless SVG user units are retained as-is; physical units use the CSS
// reference pixel (96 dpi), so equivalent physical dimensions yield ratio 1.
func svgIntrinsicAbsoluteLength(raw string) (float64, bool) {
	value := strings.TrimSpace(strings.ToLower(raw))
	units := []struct{ suffix string; scale float64 }{
		{"px", 1}, {"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4},
		{"q", 96 / 101.6}, {"pt", 96 / 72}, {"pc", 16},
	}
	for _, unit := range units {
		if strings.HasSuffix(value, unit.suffix) {
			n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, unit.suffix)), 64)
			if err != nil || n <= 0 || !finiteMatrixValue(n) { return 0, false }
			converted := n * unit.scale
			return converted, converted > 0 && finiteMatrixValue(converted)
		}
	}
	n, err := strconv.ParseFloat(value, 64)
	return n, err == nil && n > 0 && finiteMatrixValue(n)
}

func svgIntrinsicAspectRatio(root *svgNode) (float64, bool) {
	if root == nil {
		return 0, false
	}
	// SVG 2 defines the intrinsic ratio from the root sizing properties.
	// Resolve the full CSS cascade so author declarations can override the
	// corresponding presentation attributes before testing for absolute values.
	width := rootSVGDimensionValue(root, "width")
	height := rootSVGDimensionValue(root, "height")
	if width != "" && height != "" {
		w, wOK := svgIntrinsicAbsoluteLength(width)
		h, hOK := svgIntrinsicAbsoluteLength(height)
		if wOK && hOK {
			if ratio, ok := rootSVGScaledDimension(w, 1, h); ok {
				return ratio, true
			}
		}
	}
	_, _, viewWidth, viewHeight, hasViewBox, err := parseViewBox(root.attrs["viewBox"])
	if err != nil || !hasViewBox || viewWidth <= 0 || viewHeight <= 0 {
		return 0, false
	}
	ratio, ok := rootSVGScaledDimension(viewWidth, 1, viewHeight)
	if !ok {
		return 0, false
	}
	return ratio, true
}

// parseImagePreserveAspectRatio handles the image-specific optional defer
// prefix. The generic SVG viewport parser intentionally does not accept defer:
// it is only meaningful on image elements. Embedded SVG documents in this
// renderer do not expose a child-document PAR override, so defer falls back to
// the image element's own alignment value.
func parseImagePreserveAspectRatio(raw string) (align, mode string, err error) {
	fields := strings.Fields(raw)
	if len(fields) > 0 && fields[0] == "defer" {
		fields = fields[1:]
		if len(fields) == 0 {
			return "", "", fmt.Errorf("invalid image preserveAspectRatio value %q: defer requires an alignment", raw)
		}
	}
	return parsePreserveAspectRatio(strings.Join(fields, " "))
}

// validatePreserveAspectRatio checks image viewport metadata before decoding the
// embedded payload, so malformed attributes cannot trigger expensive decoding.
// SVG permits meetOrSlice with align=none; that optional value is ignored.
func validatePreserveAspectRatio(n *svgNode) error {
	if n == nil { return nil }
	preserve, hasPreserve := n.attrs["preserveAspectRatio"]
	if !hasPreserve { return nil }
	if _, _, err := parseImagePreserveAspectRatio(preserve); err != nil {
		return fmt.Errorf("invalid image preserveAspectRatio: %w", err)
	}
	return nil
}

// svgImageRenderingOptimizeSpeed resolves the inherited SVG 1.1
// image-rendering hint. optimizeSpeed selects nearest-neighbor sampling;
// auto and optimizeQuality retain the renderer's higher-quality bilinear path.
func svgImageRenderingOptimizeSpeed(n *svgNode) bool {
	if n == nil { return false }
	value, ok := styleProperty(n, "image-rendering")
	if !ok { return svgImageRenderingOptimizeSpeed(n.parent) }
	resolved, err := resolveCSSVariables(n, value)
	if err != nil { return svgImageRenderingOptimizeSpeed(n.parent) }
	switch strings.ToLower(strings.TrimSpace(resolved)) {
	case "optimizespeed":
		return true
	case "auto", "optimizequality", "initial":
		return false
	case "inherit", "unset":
		return svgImageRenderingOptimizeSpeed(n.parent)
	default:
		// Invalid-at-computed-value values behave as unset for this
		// inherited property.
		return svgImageRenderingOptimizeSpeed(n.parent)
	}
}

// drawSVGImage paints an SVG image element in local user coordinates. Sampling
// follows the inherited image-rendering hint; the element transform is handled
// by inverse mapping.
// drawSVGImage preserves the original package-internal helper signature used by
// focused image-element tests. Production rendering supplies inherited clipping,
// font metrics, and custom-property scopes through drawSVGImageWithContext.
func drawSVGImage(dst *image.RGBA, n *svgNode, m matrix, opacity float64, budget *temporarySurfaceBudget) error {
	return drawSVGImageWithContext(dst, n, m, opacity, "", budget, 16, 16, nil)
}

func drawSVGImageWithContext(dst *image.RGBA, n *svgNode, m matrix, opacity float64, clipValue string, budget *temporarySurfaceBudget, fontSize, rootFontSize float64, customPropertyFallback []cssCustomPropertyScope) error {
	viewportWidth, viewportHeight := 0.0, 0.0
	if budget != nil {
		viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
	}
	if viewportWidth <= 0 || viewportHeight <= 0 {
		viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
	}
	if !finiteMatrixValue(fontSize) || fontSize <= 0 { fontSize = 16 }
	if !finiteMatrixValue(rootFontSize) || rootFontSize <= 0 { rootFontSize = 16 }
	x := svgViewportLength(svgGeometryProperty(n, "x", customPropertyFallback), 0, viewportWidth, fontSize, rootFontSize)
	y := svgViewportLength(svgGeometryProperty(n, "y", customPropertyFallback), 0, viewportHeight, fontSize, rootFontSize)
	rawWidth, rawHeight := svgGeometryProperty(n, "width", customPropertyFallback), svgGeometryProperty(n, "height", customPropertyFallback)
	// SVG image width/height are non-negative geometry dimensions. Reject a
	// negative used value before inspecting href: resource decoding must not
	// mask a geometry error or perform unnecessary work for an invalid image.
	if svgDimensionIsNegative(rawWidth, viewportWidth, fontSize, rootFontSize) ||
		svgDimensionIsNegative(rawHeight, viewportHeight, fontSize, rootFontSize) {
		return errors.New("negative SVG image dimensions")
	}
	widthAuto := svgImageDimensionIsAuto(rawWidth)
	heightAuto := svgImageDimensionIsAuto(rawHeight)
	w := svgViewportLength(rawWidth, 0, viewportWidth, fontSize, rootFontSize)
	h := svgViewportLength(rawHeight, 0, viewportHeight, fontSize, rootFontSize)
	if widthAuto { w = 0 }
	if heightAuto { h = 0 }
	if !widthAuto && w == 0 || !heightAuto && h == 0 { return nil }
	if math.IsNaN(opacity) {
		return errors.New("NaN opacity on SVG image")
	}
	// Opacity is clamped to the SVG range below. Infinite values therefore
	// have well-defined boundary behavior: +Inf is opaque and -Inf is
	// transparent, just like any other value outside [0, 1].
	href, hasHref := n.attrs["href"]
	if !hasHref { href = n.attrs["xlink:href"] }
	href = strings.TrimSpace(href)
	if href == "" { return nil }
	_, hasPreserve := n.attrs["preserveAspectRatio"]
	if err := validatePreserveAspectRatio(n); err != nil { return err }
	inv, ok := newAffineInverse(m)
	if !ok { return errors.New("singular transform on SVG image") }
	src, releaseSource, err := decodeEmbeddedSVGImage(href, budget, w, h)
	if err != nil { return err }
	defer releaseSource()
	sourceViewport := svgImageIntrinsicBounds(src)
	sw, sh := sourceViewport.Dx(), sourceViewport.Dy()
	intrinsicWidth, intrinsicHeight, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio := svgImageIntrinsicSizing(src)
	w, h, err = svgImageConcreteSize(svgGeometryProperty(n, "width", customPropertyFallback), svgGeometryProperty(n, "height", customPropertyFallback), viewportWidth, viewportHeight,
		fontSize, rootFontSize, intrinsicWidth, intrinsicHeight, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio)
	if err != nil { return err }
	w, h = svgImageConstrainConcreteSize(n, svgGeometryProperty(n, "width", customPropertyFallback), svgGeometryProperty(n, "height", customPropertyFallback),
		w, h, viewportWidth, viewportHeight, fontSize, rootFontSize, hasIntrinsicRatio)
	if w <= 0 || h <= 0 { return nil }
	if sw == 0 || sh == 0 { return nil }
	// SVG's default preserveAspectRatio is xMidYMid meet.
	preserve := "xMidYMid meet"
	if hasPreserve {
		preserve = strings.TrimSpace(n.attrs["preserveAspectRatio"])
		if preserve == "" { return errors.New("empty preserveAspectRatio value") }
	}
	align, mode, err := parseImagePreserveAspectRatio(preserve)
	if err != nil { return err }
	ax, ay, aw, ah := x, y, w, h
	if align != "none" && hasIntrinsicRatio {
		sx, sy := w/float64(sw), h/float64(sh)
		scale := math.Min(sx, sy)
		if mode == "slice" { scale = math.Max(sx, sy) }
		aw, ah = float64(sw)*scale, float64(sh)*scale
		if strings.Contains(align, "xMid") { ax += (w-aw)/2 } else if strings.Contains(align, "xMax") { ax += w-aw }
		if strings.Contains(align, "YMid") { ay += (h-ah)/2 } else if strings.Contains(align, "YMax") { ay += h-ah }
	} else { aw, ah = w, h }
	// The intrinsic viewport maps to the image positioning rectangle. If
	// the source raster contains overflow-visible pixels outside that viewport,
// extend the rendering rectangle by the same pixel-to-user-unit scale.
	sourceBounds := src.Bounds()
	renderX, renderY, renderWidth, renderHeight := svgImageRasterViewportRect(sourceBounds, sourceViewport, ax, ay, aw, ah)
	// Validate the far edges before clipping. Finite origins and extents can
	// still overflow when added; treating that rectangle as merely offscreen
	// would silently skip an invalid transformed image.
	renderMaxX, renderMaxY := renderX+renderWidth, renderY+renderHeight
	if !finiteMatrixValue(renderX) || !finiteMatrixValue(renderY) ||
		!finiteMatrixValue(renderWidth) || !finiteMatrixValue(renderHeight) ||
		!finiteMatrixValue(renderMaxX) || !finiteMatrixValue(renderMaxY) {
		return errors.New("SVG image transform produced non-finite bounds")
	}
	corners := [][2]float64{{renderX,renderY},{renderMaxX,renderY},{renderMaxX,renderMaxY},{renderX,renderMaxY}}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range corners {
		px, py := m.point(p[0], p[1])
		if !finiteMatrixValue(px) || !finiteMatrixValue(py) {
			return errors.New("SVG image transform produced non-finite bounds")
		}
		minX = math.Min(minX, px)
		minY = math.Min(minY, py)
		maxX = math.Max(maxX, px)
		maxY = math.Max(maxY, py)
	}
	bounds := dst.Bounds()
	boundsMinX, boundsMinY := float64(bounds.Min.X), float64(bounds.Min.Y)
	boundsMaxX, boundsMaxY := float64(bounds.Max.X), float64(bounds.Max.Y)
	// Clamp in floating-point space before converting to int. SVG transforms
	// can produce finite coordinates far outside the machine integer range;
	// converting those first can wrap and incorrectly discard visible pixels.
	if maxX <= boundsMinX || minX >= boundsMaxX ||
		maxY <= boundsMinY || minY >= boundsMaxY {
		return nil
	}
	x0, y0 := bounds.Min.X, bounds.Min.Y
	x1, y1 := bounds.Max.X, bounds.Max.Y
	if minX > boundsMinX {
		x0 = int(math.Floor(minX))
	}
	if minY > boundsMinY {
		y0 = int(math.Floor(minY))
	}
	if maxX < boundsMaxX {
		x1 = int(math.Ceil(maxX))
	}
	if maxY < boundsMaxY {
		y1 = int(math.Ceil(maxY))
	}
	if opacity < 0 { opacity=0 }; if opacity > 1 { opacity=1 }
	// SVG 2's UA stylesheet gives image overflow:hidden. An author may
	// override it with overflow:visible, in which case slice content can
	// paint beyond the positioning rectangle while remaining inside the
	// transformed image-rendering rectangle.
	clipToPositioningRect := svgImageOverflowClips(n)
	useNearestNeighbor := svgImageRenderingOptimizeSpeed(n)
	// clipValue is the element's already-computed CSS clip value. It is
	// supplied by renderNodeContent so explicit inherit uses the actual
	// computed parent style rather than reconstructing a parent from an empty
	// style context (which loses presentation attributes and ancestor context).
	var imageClip floatBounds
	hasImageClip := false
	if svgNodeDeclaresClip(n) {
		imageClip, hasImageClip = svgImageSVG11ClipBounds(clipValue, x, y, w, h, fontSize)
	}
	for py:=y0; py<y1; py++ { for px:=x0; px<x1; px++ {
		lx, ly, finite := inv.point(m, float64(px)+0.5, float64(py)+0.5)
		if !finite {
			continue
		}
		if (clipToPositioningRect && (lx<x || ly<y || lx>=x+w || ly>=y+h)) ||
			(hasImageClip && (!imageClip.valid || lx < imageClip.minX || ly < imageClip.minY || lx >= imageClip.maxX || ly >= imageClip.maxY)) ||
			lx<renderX || ly<renderY || lx>=renderX+renderWidth || ly>=renderY+renderHeight { continue }
		// Sample the complete allocated raster, not only its intrinsic
		// viewport. Overflow-visible pixels extend renderX/renderWidth beyond
		// the image positioning rectangle; mapping through ax/aw would address
		// those pixels past the source viewport and silently discard them.
		u:=(lx-renderX)/renderWidth*float64(sourceBounds.Dx())-0.5
		v:=(ly-renderY)/renderHeight*float64(sourceBounds.Dy())-0.5
		u,v=svgImageSampleCoordinates(sourceBounds,u,v)
		var c color.Color
		if useNearestNeighbor {
			c = nearestNeighborImageColor(src, u, v)
		} else {
			c = bilinearImageColor(src, u, v)
		}
		if c == nil { continue }
		nrgba:=color.NRGBAModel.Convert(c).(color.NRGBA)
		// Keep element opacity in 16-bit alpha precision until source-over
		// compositing. Quantizing opacity to NRGBA's 8-bit alpha first makes
		// 0.5 become 128/255 and can shift otherwise exact channel results
		// (for example, blue 40 over blue 255) by one.
		source := color.NRGBA64{
			R: uint16(nrgba.R) * 257,
			G: uint16(nrgba.G) * 257,
			B: uint16(nrgba.B) * 257,
			A: uint16(float64(nrgba.A) * opacity * 257 + 0.5),
		}
		blend(dst,px,py,source)
	} }
	return nil
}

// svgImageRasterViewportRect maps the complete allocated raster rectangle
// into user space while keeping viewportBounds aligned with the image element's
// positioning rectangle. Painted pixels outside the intrinsic viewport extend
// the rendering rectangle rather than changing intrinsic image sizing.
func svgImageRasterViewportRect(sourceBounds, viewportBounds image.Rectangle, x, y, width, height float64) (float64, float64, float64, float64) {
	if sourceBounds.Empty() || viewportBounds.Empty() ||
		!finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 {
		return x, y, 0, 0
	}
	// Convert each endpoint before subtracting. Subtracting integer rectangle
	// coordinates first can overflow when an expanded raster straddles zero.
	sourceWidth := float64(sourceBounds.Max.X) - float64(sourceBounds.Min.X)
	sourceHeight := float64(sourceBounds.Max.Y) - float64(sourceBounds.Min.Y)
	viewportWidth := float64(viewportBounds.Max.X) - float64(viewportBounds.Min.X)
	viewportHeight := float64(viewportBounds.Max.Y) - float64(viewportBounds.Min.Y)
	if sourceWidth <= 0 || sourceHeight <= 0 || viewportWidth <= 0 || viewportHeight <= 0 {
		return x, y, 0, 0
	}
	scaleX, scaleY := width/viewportWidth, height/viewportHeight
	renderX := x + (float64(sourceBounds.Min.X)-float64(viewportBounds.Min.X))*scaleX
	renderY := y + (float64(sourceBounds.Min.Y)-float64(viewportBounds.Min.Y))*scaleY
	renderWidth, renderHeight := sourceWidth*scaleX, sourceHeight*scaleY
	if !finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) ||
		!finiteMatrixValue(renderX) || !finiteMatrixValue(renderY) ||
		!finiteMatrixValue(renderWidth) || !finiteMatrixValue(renderHeight) {
		return x, y, 0, 0
	}
	return renderX, renderY, renderWidth, renderHeight
}

// svgImageSampleCoordinates maps normalized image-viewport coordinates to
// the source image's intrinsic viewport coordinate space. An expanded raster
// may have pixels outside this rectangle; its offset is preserved while the
// intrinsic viewport continues to control replaced-element sizing.
func svgImageSampleCoordinates(bounds image.Rectangle, u, v float64) (float64, float64) {
	return u + float64(bounds.Min.X), v + float64(bounds.Min.Y)
}

// nearestNeighborImageColor samples the closest source pixel center.
// Coordinates use the image's absolute bounds, matching bilinearImageColor;
// convert to bounds-relative coordinates before clamping and indexing.
func nearestNeighborImageColor(src image.Image, x, y float64) color.Color {
	b := src.Bounds()
	if b.Empty() || math.IsNaN(x) || math.IsNaN(y) { return color.RGBA{} }
	x -= float64(b.Min.X)
	y -= float64(b.Min.Y)
	maxX, maxY := float64(b.Dx()-1), float64(b.Dy()-1)
	if x < 0 { x = 0 } else if x > maxX { x = maxX }
	if y < 0 { y = 0 } else if y > maxY { y = maxY }
	return src.At(b.Min.X+int(math.Floor(x+0.5)), b.Min.Y+int(math.Floor(y+0.5)))
}
func bilinearImageColor(src image.Image, x, y float64) color.Color {
	b := src.Bounds()
	if b.Empty() || math.IsNaN(x) || math.IsNaN(y) {
		// Match nearestNeighborImageColor's transparent sentinel type so
		// callers comparing the returned color value see a consistent result.
		return color.RGBA{}
	}
	// Sampling coordinates are in the image's absolute coordinate space.
	// Convert to bounds-relative coordinates before clamping/interpolation;
	// Bounds.Min is then added only when addressing the underlying image.
	x -= float64(b.Min.X)
	y -= float64(b.Min.Y)
	maxX, maxY := float64(b.Dx()-1), float64(b.Dy()-1)
	if x < 0 { x = 0 } else if x > maxX { x = maxX }
	if y < 0 { y = 0 } else if y > maxY { y = maxY }
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	sample := func(px, py int) [4]float64 {
		if px < 0 { px = 0 }; if px >= b.Dx() { px = b.Dx()-1 }
		if py < 0 { py = 0 }; if py >= b.Dy() { py = b.Dy()-1 }
		r, g, bl, a := src.At(b.Min.X+px, b.Min.Y+py).RGBA()
		return [4]float64{float64(r), float64(g), float64(bl), float64(a)}
	}
	c00, c10 := sample(x0, y0), sample(x0+1, y0)
	c01, c11 := sample(x0, y0+1), sample(x0+1, y0+1)
	var out [4]uint16
	for i := 0; i < 4; i++ {
		top := c00[i]*(1-fx) + c10[i]*fx
		bottom := c01[i]*(1-fx) + c11[i]*fx
		v := top*(1-fy) + bottom*fy
		if v < 0 { v = 0 }; if v > 65535 { v = 65535 }
		out[i] = uint16(v + 0.5)
	}
	return color.RGBA64{R: out[0], G: out[1], B: out[2], A: out[3]}
}

// svgImageSVG11ClipBounds resolves the legacy SVG clip property against
// the image element's local positioning viewport. The rectangle coordinates
// remain in the containing SVG user coordinate system, before the image
// element transform is applied by drawSVGImage's inverse mapping.
func svgImageSVG11ClipBounds(raw string, x, y, width, height, fontSize float64) (floatBounds, bool) {
	parsed, auto, ok := parseSVG11ClipValue(raw)
	if !ok || auto {
		return floatBounds{minX: x, minY: y, maxX: x + width, maxY: y + height, valid: true}, true
	}
	if fontSize <= 0 || !finiteMatrixValue(fontSize) {
		fontSize = 16
	}
	resolve := func(value svg11ClipLength, fallback float64) float64 {
		if value.auto {
			return fallback
		}
		switch value.unit {
		case "", "px":
			return value.value
		case "em":
			return value.value * fontSize
		case "ex":
			return value.value * fontSize * 0.5
		default:
			return parseCSSAbsoluteLength(strconv.FormatFloat(value.value, 'g', -1, 64)+value.unit, math.NaN())
		}
	}
	top := y + resolve(parsed.values[0], 0)
	right := x + resolve(parsed.values[1], width)
	bottom := y + resolve(parsed.values[2], height)
	left := x + resolve(parsed.values[3], 0)
	if !finiteMatrixValue(top) || !finiteMatrixValue(right) ||
		!finiteMatrixValue(bottom) || !finiteMatrixValue(left) ||
		right <= left || bottom <= top {
		return floatBounds{}, true
	}
	return floatBounds{minX: left, minY: top, maxX: right, maxY: bottom, valid: true}, true
}

func svgImageOverflowClips(n *svgNode) bool {
	// Resolve an explicit presentation-attribute inherit against the parent
	// before applying the image element's SVG 2 UA default. The generic
	// styleProperty lookup can report "unspecified" when the inherited parent
	// computes to its initial auto value; treating that as absent here would
	// incorrectly re-apply image { overflow: hidden }.
	if n != nil {
		if raw, ok := n.attrs["overflow"]; ok && strings.EqualFold(strings.TrimSpace(raw), "inherit") {
			return svgOverflowValueClips(n.parent)
		}
	}
	value, specified := styleProperty(n, "overflow")
	if !specified && n != nil {
		// Keep overflow declarations available to the image viewport resolver
		// even when the generic presentation-property applicability gate has
		// discarded the value. CSS declarations still outrank the XML
		// presentation hint; inline declarations win over normal stylesheet
		// declarations, while an important stylesheet declaration wins over a
		// normal inline declaration.
		sheet, sheetOK, sheetImportant, _, _, _, _, _ := stylesheetProperty(n, "overflow")
		inline, inlineOK, inlineImportant := cssDeclarationValue(n.attrs["style"], "overflow")
		// Cascade rollback keywords expose the lower origin. In this
		// renderer's image UA model that lower-origin overflow is hidden;
		// do not resurrect the rolled-back author value or presentation hint.
		if inlineOK && (strings.EqualFold(strings.TrimSpace(inline), "revert") ||
			strings.EqualFold(strings.TrimSpace(inline), "revert-layer")) {
			return true
		}
		if sheetOK && (strings.EqualFold(strings.TrimSpace(sheet), "revert") ||
			strings.EqualFold(strings.TrimSpace(sheet), "revert-layer")) {
			return true
		}
		switch {
		case inlineOK && (!sheetOK || inlineImportant || !sheetImportant):
			value, specified = inline, true
		case sheetOK:
			value, specified = sheet, true
		case inlineOK:
			value, specified = inline, true
		case n.attrs["overflow"] != "":
			value, specified = n.attrs["overflow"], true
		}
	}
	if !specified {
		// SVG 2 user-agent stylesheet: image { overflow: hidden }.
		return true
	}
	return svgOverflowValueClipsValue(n, value)
}

// svgOverflowValueClips returns the parent's computed overflow behavior for
// the explicit inherit keyword. Ordinary SVG elements use their initial auto
// value unless a modeled user-agent rule overrides it.
func svgOverflowValueClips(n *svgNode) bool {
	if n == nil {
		return false
	}
	value, specified := styleProperty(n, "overflow")
	if !specified {
		if n.name == "image" {
			return true
		}
		if n.name == "svg" && n.parent != nil {
			return true
		}
		return false
	}
	return svgOverflowValueClipsValue(n, value)
}

func svgOverflowValueClipsValue(n *svgNode, value string) bool {
	resolved, err := resolveCSSVariables(n, value)
	if err != nil {
		// An invalid-at-computed-value declaration on this non-inherited
		// property behaves as unset, which resolves to the initial auto value.
		return false
	}
	value = strings.ToLower(strings.TrimSpace(resolved))
	switch value {
	case "inherit":
		if n != nil && n.parent != nil {
			return svgOverflowValueClips(n.parent)
		}
		return false
	case "initial", "unset", "auto", "visible":
		return false
	case "hidden", "scroll", "clip":
		return true
	default:
		// Invalid computed values use the initial auto value.
		return false
	}
}
