# SVG Engine Architecture

## Non-negotiable constraints
- The parser, SVG object model, style cascade, geometry algorithms, rasterizer, and output encoders are implemented in this repository.
- Runtime dependencies are restricted to the Go standard library. No external SVG parser, renderer, browser, command-line process, CGO binding, or generated JavaScript runtime is permitted.
- SVG standards and public specifications may be consulted, but implementation code and architecture are independently designed.

## Pipeline

```
SVG bytes
  -> bounded XML tokenization (encoding/xml)
  -> validated element tree (svgNode)
  -> viewport and presentation-style resolution
  -> geometry/path parsing
  -> affine coordinate mapping
  -> subpixel coverage scan conversion and stroke rasterization
  -> image.RGBA
  -> PNG / JPEG / GIF / BMP encoder
```

## Current implementation
- XML parsing rejects malformed documents, multiple roots, invalid root elements, and DOCTYPE declarations. Structural budgets cap nesting at 256 levels, total elements at 100,000, attributes per element at 256, and local resource-reference chains at 256.
- The element tree stores attributes and child order; unsupported rendering elements return ErrUnsupportedElement.
- Primitive geometry includes rectangles, circles, ellipses, lines, polygons, and polylines.
- Path parsing supports M/L/H/V/C/S/Q/T/A/Z in absolute and relative forms. Cubic and quadratic curves use recursive de Casteljau subdivision with a geometric flatness tolerance and a hard recursion bound; elliptical arcs use bounded angular subdivision. Path tokenization is capped at 4 million tokens and flattened geometry at 1 million points.
- Solid colors, root/group presentation inheritance, inline style declarations, opacity compositing, 4x4 subpixel coverage for primitive fills and stroke segments; rect, circle, ellipse, polygon, polyline, and Path geometry retain float64 transformed coordinates through fill and stroke rasterization, fill, stroke line caps (butt/round/square), joins (miter/round/bevel), dash arrays and offsets, nonzero/evenodd path fill rules, and preserveAspectRatio alignment modes are implemented.
- Nested affine transform lists (matrix, translate, scale, rotate, skewX, skewY) are applied to geometry. Ellipses are tessellated in transformed coordinates. Raster output uses standard-library image types and PNG/JPEG/GIF encoders; BMP encoding is implemented locally.

## Deliberate gaps
This is an early renderer, not full SVG 1.1 or SVG 2.0 conformance. In particular, the current implementation does not yet provide full CSS cascade, accurate non-uniform stroke scaling, full SVG stroke geometry semantics, including exact non-uniform scaling and dash phase behavior, complete filter-graph semantics, text shaping, embedded image decoding, or external resource resolution.

## Next implementation order

The authoritative phase plan, status, acceptance criteria, and CI gates are in
[ROADMAP.md](ROADMAP.md). The active feature phase is completing Pattern paint
servers: independent `patternUnits` / `patternContentUnits` coordinate
systems, pattern viewBox mapping, and local href inheritance with bounded
cycle detection. GitHub Actions runner allocation is temporarily waived as a
development prerequisite at the user's direction; focused regression tests
remain required and local test/vet results must not be claimed unless run.

After Pattern completion, proceed with the deterministic text-layout and
font-abstraction design, then continue expanding specification-derived
conformance fixtures, fuzz targets, golden images, and benchmarks. Filter and
mask work should address the remaining semantic gaps documented in this file
and the roadmap, rather than reimplementing primitives already listed as
supported.

Do not weaken CI or bypass tests to advance the roadmap.
## Affine stroke geometry
Solid strokes are expanded into outline geometry in element-local coordinates and the outline vertices are then mapped through the complete affine matrix. This preserves the expected anisotropic behavior under non-uniform scale and shear instead of approximating stroke width with the square root of the matrix determinant. Dashed strokes still use the prior transformed-centerline path and are a known follow-up: dash measurement and phase must be made explicit in SVG user space before applying the affine transform.

## Stroke outline union and dash metrics
Stroke segments, joins, and caps are assembled as local-space outline polygons. The polygons are transformed by the complete affine matrix and rasterized as a geometric union, so overlapping pieces contribute coverage only once before alpha compositing. Dash arrays are measured along the untransformed SVG path and split into independent on-runs before their stroke outlines are transformed. This keeps dash lengths and phase in user space under non-uniform scale and shear.

## Adaptive ellipse tessellation
Circle, ellipse, round-cap, and round-join outlines choose their polygon segment count from the maximum transformed radius. The segment count bounds the circular-arc sagitta to approximately 0.25 output pixels, with a minimum of 12 and a defensive maximum of 4096 segments. This avoids visibly faceted large ellipses while avoiding unnecessary geometry for small shapes.


### Exact geometry bounds

The renderer has a `floatBounds` value for finite, unrounded geometry extents, distinct from integer `image.Rectangle` raster regions. It tracks empty geometry explicitly, rejects non-finite transformed corners in checked bound unions, and computes primitive/path bounds for clipping and masking contexts. Fill and stroke paint sampling now receive exact local geometry bounds; rectangles and ellipses use analytic extents, polygons use their vertices, and paths use analytic curve/arc extrema from `exactPathBounds`. Gradient and Pattern object-bounding-box sampling consume these floating-point bounds, while compatibility wrappers retain the prior integer-rectangle sampling helpers for internal callers and tests. Mixed Pattern content rendering remains disabled until target-contextual content rasterization is implemented.


## Initial SVG filter pipeline

Local filter references are evaluated in isolated RGBA surfaces. Supported primitives are `feGaussianBlur`, `feOffset`, `feFlood`, `feBlend`, `feComposite`, and `feMerge`, applied in document order. Primitive inputs can reference `SourceGraphic`, the alpha-only `SourceAlpha`, or a previously declared `result`; each retained source/result/output surface is reserved through the shared temporary-pixel budget. Blend modes include normal, multiply, screen, darken, and lighten. Composite operators include over, in, out, atop, xor, and arithmetic. `feMerge` combines up to 32 named or previous-result inputs in order. Active filter references are tracked to reject recursive cycles. Gaussian blur is separable, uses a separately budgeted scratch surface, and is capped at 64 user units per axis. The filter pipeline supports `feColorMatrix` matrix, saturate, hueRotate, and luminanceToAlpha modes, plus `feComponentTransfer` with independent channel functions and identity, table, discrete, linear, and gamma modes, `feMorphology` erode/dilate operations using separable neighborhood passes, and `feConvolveMatrix` bounded rectangular kernels with edge handling, divisor, bias, target offsets, and preserveAlpha; matrix parameters are validated and channel processing accounts for premultiplied RGBA storage. Filter chains are limited to 32 primitives. Filter output is clipped to a computed region using `filterUnits="objectBoundingBox"` by default or `userSpaceOnUse`, with percentage coordinates resolved against the target geometry bounds. Explicit primitive subregions are clipped after each primitive; `primitiveUnits` supports `userSpaceOnUse` and `objectBoundingBox`. Background inputs, forward result references, and color-interpolation modes remain follow-up work; unknown primitives and unresolved inputs fail explicitly.

## Pattern paint servers

Pattern definitions are indexed alongside gradients and exposed through the common paint-server lookup, so fill opacity, geometry coverage, and transformed stroke sampling share the same paint path. Tiles are rasterized at a bounded 4x sampling scale and sampled periodically after inverse mapping through `patternTransform` and the element transform. Transparent tile pixels remain transparent.

The current implementation supports `patternUnits=userSpaceOnUse` and `patternUnits=objectBoundingBox` when the content coordinate mode is compatible, object-bounding-box-relative tile coordinates and percentages, pattern transforms, `viewBox` with `preserveAspectRatio` alignment, local `href` and `xlink:href` attribute/child inheritance, nested pattern references, and pattern paints for fills and strokes. A pattern `viewBox` establishes the content coordinate system and overrides `patternContentUnits`.

Pattern x/y/width/height values are parsed with a strict finite-number grammar. User-space values accept supported absolute CSS lengths and percentages resolved against the active root viewport (including its viewBox origin for x/y); object-bounding-box values accept unitless numbers and percentages. Missing viewport context, malformed suffixes, incomplete exponents, unsupported units, and non-finite conversions are rejected rather than silently falling back to zero.

Tile construction is constrained to 512 pixels per dimension, 64 supported pattern definitions, and a 4-megapixel aggregate tile budget, in addition to the shared temporary-surface budget. Cyclic and over-deep inheritance chains are rejected; cyclic nested paint-server dependencies terminate without unbounded recursion. Mixed `patternUnits` / `patternContentUnits` combinations without a `viewBox` remain unsupported rather than being approximated.

The remaining mixed-coordinate implementation cannot be achieved by changing the shared tile's single content transform: `patternContentUnits=objectBoundingBox` depends on each painted target's geometric bounding box, while the current tile is rasterized once before target geometry is known. The next architecture step is a bounded, target-contextual pattern-content rendering path (or an equivalent cached representation keyed by target bounds and transform). It must preserve the existing shared-tile fast path for matching coordinate modes, apply the target-bounds transform only to pattern content (not tile placement), clip content to the tile viewport, and account every contextual surface in the shared temporary-pixel budget. Add tests for two differently sized targets sharing one pattern before enabling the mixed mode.


### Target-contextual Pattern rendering contract

The target-contextual path must be prepared per painted geometry, not during the document-wide `buildPatterns` pass. The current paint callback receives an integer `image.Rectangle`; that rectangle is suitable for raster iteration but is not a standards-accurate object bounding box because `localBounds` floors minima and ceils maxima. Before enabling mixed coordinate modes, introduce a finite floating-point geometric-bounds value and carry it separately from raster bounds through fill and stroke paint resolution.

For a target with local geometric bounds \((x_0,y_0,w,h)\), `patternContentUnits="objectBoundingBox"` maps content coordinates through the target-local box transform \(T(x_0,y_0)S(w,h)\). The complete target CTM then maps this content into device space. Tile placement remains governed independently by `patternUnits`, `x/y/width/height`, and `patternTransform`; do not apply the target box transform to tile placement. A pattern `viewBox` takes precedence and bypasses this content-units mapping.

Implementation sequence:

1. Add a finite `floatBounds` representation to the paint sampling contract while retaining integer rectangles only for clipping and raster iteration.
2. Compute exact local geometry bounds for rect, ellipse, polygon, polyline, and path fills; ensure stroke paint uses the SVG geometry bounds rather than expanded stroke outline bounds.
3. Preserve a shared immutable pattern definition (resolved href attributes and children) separately from any raster tile.
4. Add a per-target content preparation path that composes target-local bounds, target CTM, tile-content mapping, and pattern viewBox precedence in a documented order.
5. Allocate and release contextual tile surfaces through `temporarySurfaceBudget`; reject degenerate, non-finite, oversized, or over-budget targets before rasterization.
6. Cache only when the cache key includes the resolved definition, exact geometric bounds, relevant transform, viewport basis, and output scale. Otherwise render per target and avoid stale cross-target reuse.
7. Add pixel tests using fractional non-square bounds, two differently sized targets sharing one definition, nested transforms, rotation/shear, and both mixed coordinate-mode directions. Keep mixed modes disabled until these tests pass.

This is a deliberate prerequisite rather than a cosmetic refactor: deriving objectBoundingBox from integer raster bounds would create scale- and translation-dependent errors for fractional geometry.


`feTurbulence` uses deterministic, independently seeded gradient-noise generators for all four RGBA channels, with bounded octave accumulation for the SVG `turbulence` and `fractalNoise` modes. Generated RGB values are premultiplied by the independently generated alpha channel before entering the renderer's RGBA surfaces. The implementation validates frequency, seed, octave count, and stitch mode inputs.


`feDisplacementMap` samples a source surface at channel-derived displaced coordinates from a second input. Channel selection is independently configurable for X and Y, sampling is bilinear, out-of-bounds pixels are transparent, and scale is bounded relative to the viewport.


`feTile` identifies the non-transparent bounds of its input surface and repeats that rectangular source subregion over the primitive output surface. Pixel alpha and transparent holes are copied unchanged; an empty source region yields transparent output.


`feImage` currently resolves internal fragment references only. The referenced SVG node is rendered into a budget-accounted intermediate surface using the active style, transform, gradient, pattern, and reference context. A dedicated reference-stack key prevents recursive `feImage` cycles. External URLs and missing fragment IDs fail explicitly; no network or filesystem resource loading is attempted.


Raster `feImage` Data URIs support Base64-encoded PNG, JPEG, and GIF. The decoder checks the declared MIME type, actual decoded format, encoded and decoded byte sizes, and image dimensions before allocating the filter output surface. Decoded images are mapped to the filter surface using bounded nearest-neighbor sampling. SVG Data URIs, non-Base64 payloads, and other formats are rejected; external resources are never fetched.


### Pattern content-coordinate context

Each resolved Pattern definition records `patternContentUnits` independently from `patternUnits`. A target-context mapping helper now maps `objectBoundingBox` content through the exact local target box (`T(min) * S(size)`) and then through the target CTM; `userSpaceOnUse` content uses the target CTM directly. This mapping is intentionally separate from tile placement and `patternTransform`. The helper is covered for fractional bounds, shear/non-uniform target transforms, user-space passthrough, and invalid contexts. It is not yet wired to rasterize mixed-mode content; those modes remain unsupported until bounded target-specific surfaces and cache lifecycle are integrated.


### Bounded target-context Pattern tile cache

The Pattern subsystem now has a render-operation-scoped cache primitive for target-specific content tiles. Its key includes the resolved definition identity, exact float64 target bounds, all six target affine coefficients, viewport origin and extent, and output scale; floating-point values are keyed by their IEEE-754 bit patterns to avoid rounded-bound collisions. The cache is capped at 64 entries and 4 million aggregate pixels, allocates through the existing temporary-surface budget, reuses immutable-after-preparation tiles, and releases all reservations at close. This is infrastructure only: it is not yet connected to Pattern paint resolution or mixed-mode rendering.

The cache also validates the requested raster rectangle against the rectangle stored with an existing key. A mismatched size fails closed rather than returning an incompatible tile, even if a future caller accidentally constructs an incomplete key. This invariant has a dedicated regression test.

A dedicated key-completeness test mutates each of the 16 geometric inputs independently (four target-bound coordinates, six affine coefficients, four viewport values, and two output scales) and verifies that every mutation changes the key.

Cache-key construction also rejects finite endpoints whose subtraction overflows, because a nominally positive target width or height must itself remain finite before it can describe a usable geometry context. Both axes have explicit regression coverage.

The target-relative Pattern content transform applies the same finite-derived-width/height guard as the contextual cache key, rejecting finite endpoints whose bounding-box extent overflows before composing the objectBoundingBox mapping.
