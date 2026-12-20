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
[ROADMAP.md](ROADMAP.md). Pattern implementation and regression inventory are
substantially complete; formal acceptance remains open in
[PATTERN_ACCEPTANCE.md](PATTERN_ACCEPTANCE.md) until local Go tests/vet,
specification review, independent renderer comparisons, and resource-lifecycle
validation are recorded. GitHub Actions runner allocation is temporarily
waived at the user's direction; this is not a passing CI result.

The next feature phase is Text layout and font abstraction. Its detailed,
gated plan is in [TEXT_LAYOUT_PLAN.md](TEXT_LAYOUT_PLAN.md). Do not begin
production text rendering before Pattern acceptance. Preserve the pure-Go,
standard-library-only constraint and explicit errors for unsupported shaping,
external fonts, and advanced text features.

Do not weaken CI or bypass tests to advance the roadmap.
## Affine stroke geometry
Solid strokes are expanded into outline geometry in element-local coordinates and the outline vertices are then mapped through the complete affine matrix. This preserves the expected anisotropic behavior under non-uniform scale and shear instead of approximating stroke width with the square root of the matrix determinant. Dashed strokes still use the prior transformed-centerline path and are a known follow-up: dash measurement and phase must be made explicit in SVG user space before applying the affine transform.

## Stroke outline union and dash metrics
Stroke segments, joins, and caps are assembled as local-space outline polygons. The polygons are transformed by the complete affine matrix and rasterized as a geometric union, so overlapping pieces contribute coverage only once before alpha compositing. Dash arrays are measured along the untransformed SVG path and split into independent on-runs before their stroke outlines are transformed. This keeps dash lengths and phase in user space under non-uniform scale and shear.

## Adaptive ellipse tessellation
Circle, ellipse, round-cap, and round-join outlines choose their polygon segment count from the maximum transformed radius. The segment count bounds the circular-arc sagitta to approximately 0.25 output pixels, with a minimum of 12 and a defensive maximum of 4096 segments. This avoids visibly faceted large ellipses while avoiding unnecessary geometry for small shapes.


### Exact geometry bounds

The renderer has a `floatBounds` value for finite, unrounded geometry extents, distinct from integer `image.Rectangle` raster regions. It tracks empty geometry explicitly, rejects non-finite transformed corners in checked bound unions, and computes primitive/path bounds for clipping and masking contexts. Fill and stroke paint sampling now receive exact local geometry bounds; rectangles and ellipses use analytic extents, polygons use their vertices, and paths use analytic curve/arc extrema from `exactPathBounds`. Gradient and Pattern object-bounding-box sampling consume these floating-point bounds, while compatibility wrappers retain the prior integer-rectangle sampling helpers for internal callers and tests. Mixed Pattern content rendering uses these exact bounds to build target-specific tiles through the render-scoped cache.


## Initial SVG filter pipeline

Local filter references are evaluated in isolated RGBA surfaces. Supported primitives are `feGaussianBlur`, `feOffset`, `feFlood`, `feBlend`, `feComposite`, and `feMerge`, applied in document order. Primitive inputs can reference `SourceGraphic`, the alpha-only `SourceAlpha`, or a previously declared `result`; each retained source/result/output surface is reserved through the shared temporary-pixel budget. Blend modes include normal, multiply, screen, darken, and lighten. Composite operators include over, in, out, atop, xor, and arithmetic. `feMerge` combines up to 32 named or previous-result inputs in order. Active filter references are tracked to reject recursive cycles. Gaussian blur is separable, uses a separately budgeted scratch surface, and is capped at 64 user units per axis. The filter pipeline supports `feColorMatrix` matrix, saturate, hueRotate, and luminanceToAlpha modes, plus `feComponentTransfer` with independent channel functions and identity, table, discrete, linear, and gamma modes, `feMorphology` erode/dilate operations using separable neighborhood passes, and `feConvolveMatrix` bounded rectangular kernels with edge handling, divisor, bias, target offsets, and preserveAlpha; matrix parameters are validated and channel processing accounts for premultiplied RGBA storage. Filter chains are limited to 32 primitives. Filter output is clipped to a computed region using `filterUnits="objectBoundingBox"` by default or `userSpaceOnUse`, with percentage coordinates resolved against the target geometry bounds. Explicit primitive subregions are clipped after each primitive; `primitiveUnits` supports `userSpaceOnUse` and `objectBoundingBox`. Background inputs, forward result references, and color-interpolation modes remain follow-up work; unknown primitives and unresolved inputs fail explicitly.

## Pattern paint servers

Pattern definitions are indexed alongside gradients and exposed through the common paint-server lookup, so fill opacity, geometry coverage, and transformed stroke sampling share the same paint path. Tiles are rasterized at a bounded 4x sampling scale and sampled periodically after inverse mapping through `patternTransform` and the element transform. Transparent tile pixels remain transparent.

The current implementation supports both `patternUnits` coordinate modes and both `patternContentUnits` coordinate modes, including mixed combinations without a `viewBox`. Matching modes use a shared pre-rasterized tile; mixed modes lazily rasterize target-specific content tiles using exact floating-point geometry bounds and the target CTM. Pattern transforms and tile placement remain independent from content-coordinate mapping. `viewBox` with `preserveAspectRatio` takes precedence over `patternContentUnits`. Local `href` and `xlink:href` inheritance covers attributes and drawable children; unresolved, external, wrong-type, cyclic, and over-deep references fail closed. Nested paint-server references and fill/stroke usage are supported.

Pattern x/y/width/height values are parsed with a strict finite-number grammar. User-space values accept supported absolute CSS lengths and percentages resolved against the active viewport (including nested viewBox origins for x/y); object-bounding-box values accept unitless numbers and percentages relative to the painted geometry. Dynamic user-space percentage tiles are resolved at paint-sampling time, with viewport basis included in contextual cache keys. Missing viewport context, malformed suffixes, incomplete exponents, unsupported units, and non-finite conversions are rejected rather than silently falling back to zero.

Tile construction is constrained to 512 pixels per dimension, 64 supported pattern definitions, and a 4-megapixel aggregate tile budget, in addition to the shared temporary-surface budget. Target-context tiles are cached per render operation (maximum 64 entries and 4 million aggregate pixels), keyed by definition identity, exact target bounds, full affine transform, viewport basis, and output scale. Cache insertion is transactional: failed rendering releases its reservation and publishes no partial tile. Cyclic and over-deep inheritance chains and nested paint-server dependencies terminate safely.

The mixed-coordinate renderer is connected to the paint pipeline. It preserves the shared-tile fast path for matching coordinate modes and lazily builds target-specific tiles for mixed modes. The current regression inventory covers nested viewport and transformed-target combinations, percentage/inheritance edges, tile clipping, and cache/failure/budget interactions; formal acceptance evidence and outstanding validation gates are tracked in `docs/PATTERN_ACCEPTANCE.md`. Keep the target-bounds transform confined to Pattern content; tile placement continues to use `patternUnits`, tile coordinates, and `patternTransform`.


### Target-contextual Pattern rendering contract

The target-contextual path is prepared per painted geometry, not during the document-wide `buildPatterns` pass. The paint callback carries finite floating-point geometric bounds separately from integer raster bounds, so object-bounding-box mapping does not inherit floor/ceil expansion from raster iteration.

For a target with local geometric bounds \((x_0,y_0,w,h)\), `patternContentUnits="objectBoundingBox"` maps content coordinates through the target-local box transform \(T(x_0,y_0)S(w,h)\). The complete target CTM then maps this content into device space. Tile placement remains governed independently by `patternUnits`, `x/y/width/height`, and `patternTransform`; do not apply the target box transform to tile placement. A pattern `viewBox` takes precedence and bypasses this content-units mapping.

Implementation sequence completed for the initial mixed-coordinate path:

1. Carry exact `floatBounds` separately from integer raster bounds through fill and stroke paint sampling.
2. Compute local geometry bounds for rect, ellipse, polygon, polyline, and path fills.
3. Preserve resolved immutable Pattern definitions separately from shared or contextual raster tiles.
4. Compose target-local bounds, target CTM, tile-content mapping, and Pattern viewBox precedence independently from tile placement.
5. Allocate contextual surfaces through `temporarySurfaceBudget`, rejecting degenerate, non-finite, oversized, and over-budget targets.
6. Cache by definition identity, exact bounds, affine transform, viewport basis, and output scale, with transactional construction.
7. Add pixel coverage for fractional/non-square bounds, target reuse, non-uniform scale, rotation, shear, and both mixed coordinate-mode directions.

The remaining work is broader conformance coverage, especially nested viewport combinations, inheritance of tile geometry/transforms, tile-edge clipping, and cache invalidation/rollback under adversarial inputs.


`feTurbulence` uses deterministic, independently seeded gradient-noise generators for all four RGBA channels, with bounded octave accumulation for the SVG `turbulence` and `fractalNoise` modes. Its permutation shuffle now uses the SVG Park–Miller random-number recurrence and seed normalization. One continuous random stream initializes normalized per-channel gradient vectors in RGBA order, then a shared lattice selector is shuffled; the noise lookup uses channel-specific gradient dot products. This is an intermediate conformance step: per-channel normalized gradient-vector generation, a single continuous random stream across channels, the full lattice selector, and the specified noise interpolation are still outstanding. Generated RGB values are premultiplied by the independently generated alpha channel before entering the renderer's RGBA surfaces. The implementation validates frequency, seed, octave count, and stitch mode inputs.


`feDisplacementMap` samples a source surface at channel-derived displaced coordinates from a second input. Channel selection is independently configurable for X and Y, sampling is bilinear, out-of-bounds pixels are transparent, and scale is bounded relative to the viewport.


`feTile` identifies the non-transparent bounds of its input surface and repeats that rectangular source subregion over the primitive output surface. Pixel alpha and transparent holes are copied unchanged; an empty source region yields transparent output.


`feImage` currently resolves internal fragment references only. The referenced SVG node is rendered into a budget-accounted intermediate surface using the active style, transform, gradient, pattern, and reference context. A dedicated reference-stack key prevents recursive `feImage` cycles. External URLs and missing fragment IDs fail explicitly; no network or filesystem resource loading is attempted.


Raster `feImage` Data URIs support Base64-encoded PNG, JPEG, and GIF. The decoder checks the declared MIME type, actual decoded format, encoded and decoded byte sizes, and image dimensions before allocating the filter output surface. Decoded images are mapped to the filter surface using bounded nearest-neighbor sampling. SVG Data URIs, non-Base64 payloads, and other formats are rejected; external resources are never fetched.


### Pattern content-coordinate context

Each resolved Pattern definition records `patternContentUnits` independently from `patternUnits`. A target-context mapping helper now maps `objectBoundingBox` content through the exact local target box (`T(min) * S(size)`) and then through the target CTM; `userSpaceOnUse` content uses the target CTM directly. This mapping is intentionally separate from tile placement and `patternTransform`. It is used by the mixed-mode contextual tile builder and is covered for fractional bounds, shear/non-uniform target transforms, user-space passthrough, degenerate bounds, and invalid contexts.


### Bounded target-context Pattern tile cache

The Pattern subsystem uses a render-operation-scoped cache for target-specific content tiles. Its key includes the resolved definition identity, exact float64 target bounds, all six target affine coefficients, viewport origin and extent, and output scale; floating-point values are keyed by their IEEE-754 bit patterns to avoid rounded-bound collisions. The cache is capped at 64 entries and 4 million aggregate pixels, allocates through the existing temporary-surface budget, reuses immutable-after-preparation tiles, and releases all reservations at close. Mixed-mode Pattern paint resolution requests these tiles lazily.

The cache also validates the requested raster rectangle against the rectangle stored with an existing key. A mismatched size fails closed rather than returning an incompatible tile, even if a future caller accidentally constructs an incomplete key. This invariant has a dedicated regression test.

A dedicated key-completeness test mutates each of the 16 geometric inputs independently (four target-bound coordinates, six affine coefficients, four viewport values, and two output scales) and verifies that every mutation changes the key.

Cache-key construction also rejects finite endpoints whose subtraction overflows, because a nominally positive target width or height must itself remain finite before it can describe a usable geometry context. Both axes have explicit regression coverage.

The target-relative Pattern content transform applies the same finite-derived-width/height guard as the contextual cache key, rejecting finite endpoints whose bounding-box extent overflows before composing the objectBoundingBox mapping.


For `stitchTiles="stitch"`, the base frequencies are adjusted to integer cycle counts over the primitive tile using the nearest relative-frequency candidate. Each octave doubles the adjusted frequency, and the corresponding lattice periods are precomputed for the tile dimensions.


The Perlin lookup adds the 4096 lattice offset before integer-cell selection. In stitch mode, `nWrapX` and `nWrapY` include the tile origin, and lattice coordinates at or beyond those thresholds subtract the octave's stitch width or height before applying the 255 mask. Per octave, stitch dimensions double and wrap thresholds update with `2 * wrap - 4096`; this is deliberately different from modulo-wrapping raster coordinates.


The octave accumulator follows the SVG reference without dividing by the sum of amplitudes. `turbulence` accumulates absolute Perlin noise at amplitudes 1, 1/2, 1/4, and so on, then converts the raw sum to a channel. `fractalNoise` accumulates signed noise and converts with `sum * 0.5 + 0.5`; channel-byte conversion clamps out-of-range values.


`feTurbulence` `baseFrequency` is parsed as an SVG number-optional-number pair rather than by splitting on whitespace and commas. This preserves adjacent signed-number syntax and exponent notation while rejecting malformed list separators and trailing values.


The turbulence tests pin deterministic reference vectors for seed 17: selected shuffled-lattice entries, representative normalized gradients from each RGBA channel, and `noise2` output at a fractional coordinate. These regression vectors guard the random-stream consumption and channel sampling sequence; independent renderer pixel comparisons remain a separate conformance task.


The turbulence regression suite also pins complete rendered RGBA pixels for both `turbulence` and `fractalNoise` with a fixed seed, anisotropic base frequencies, and multiple octaves. The expected values include the renderer's premultiplied-alpha storage representation; they are regression fixtures rather than independent cross-renderer conformance evidence.


An end-to-end stitch regression renders a 16×16 tile at a non-zero origin with four octaves, then compares the rendered premultiplied RGBA samples at opposite horizontal and vertical tile boundaries. This complements scalar Perlin periodicity checks by exercising the complete channel accumulation and output path.


Color-space regression tests cover `feTurbulence`'s inherited `color-interpolation-filters` resolution and the premultiplied surface conversion between sRGB and linearRGB. They pin representative transfer-function values, verify alpha preservation and transparent-pixel clearing, and allow one byte of round-trip error for partial-alpha quantization. These helper-level tests do not replace full-document comparisons with an independent SVG renderer.


Document-level `feTurbulence` tests render the same SVG under different filter and primitive `color-interpolation-filters` declarations. They verify default `linearRGB`, filter-level inheritance, primitive overrides in both directions, and the `inherit` keyword, while confirming that the final rendered pixels differ between sRGB and linearRGB.


The `feTurbulence` color-interpolation regression suite also checks inheritance from the outer SVG root and an intermediate group, equivalence with an explicit filter-level declaration, primitive-level `inherit`, and a primitive `linearRGB` override. These are end-to-end rendered-pixel comparisons; they complement the filter/primitive lookup and color-space conversion unit tests. The fixtures are committed source coverage and remain unverified until the Go test suite is executed.


CSS presentation coverage for `feTurbulence` now includes rendered-pixel checks for `color-interpolation-filters` declared in `style` attributes at the SVG root, group, filter, and primitive levels. A separate case checks primitive CSS override precedence over inherited group CSS. These fixtures compare against presentation-attribute output and are committed but not runtime-verified in this environment.


### Filter interpolation inheritance scope

Parsed SVG nodes retain their parent link so inherited `color-interpolation-filters` is computed along the filter definition tree (`svg` → ancestor containers → `filter`), not from the element to which the filter happens to be applied. The resolved ancestor value is the fallback after primitive and filter declarations; primitive declarations retain precedence. Regression fixtures compare rendered pixels when target styles conflict with filter-definition ancestor styles, preventing accidental style leakage from the filtered element. These fixtures are committed but have not been runtime-verified here.


Filter color-space inheritance is now passed to the execution-time resolver for each color-sensitive primitive, not only to filter preflight validation. A combined `feTurbulence` → `feDisplacementMap` render regression checks that the filter definition tree controls both stages and that conflicting styles on the target element do not leak into the filter. The fixture is committed but remains unverified until Go tests are run.


The combined `feTurbulence` → `feDisplacementMap` inheritance regression uses non-uniform source artwork, making map-channel and displacement differences visible in the final pixels. It checks both `sRGB` and `linearRGB`: an ancestor declaration must match an equivalent filter-level declaration even when the target element specifies the opposite interpolation space, and the two resulting renders must differ. This is a regression fixture; runtime verification remains pending.


For `feDisplacementMap`, RGB channel selectors are evaluated from the map surface after conversion into the primitive's resolved `color-interpolation-filters` space. Thus a linearRGB primitive uses linear-light RGB values when deriving displacement vectors. Alpha is not gamma-transformed; selecting the alpha channel must produce the same displacement before and after RGB color-space conversion. `filter_displacement_map_test.go` covers both behaviors using a semi-transparent map surface.


A multi-primitive color-space regression now exercises `feFlood` → named result → `feColorMatrix` → `feDisplacementMap`. The matrix-generated map is consumed by the displacement primitive, verifying that each primitive applies its own resolved interpolation space and that the filter definition's inherited value remains independent of the referencing target's style. This is integration coverage; independent renderer comparison and runtime execution remain pending.


A further rendered regression covers `feFlood` → `feColorMatrix` → `feComponentTransfer` → `feDisplacementMap`. The map is first adjusted by a matrix, then its red channel is gamma-transferred before it drives displacement. This exercises consecutive color-sensitive primitives that each resolve the filter-definition inherited interpolation value, while the filtered target intentionally declares the opposite value. The fixture is committed but not runtime-verified; an independent renderer comparison is still pending.


`feComponentTransfer` operates on straight (unpremultiplied) RGB values and alpha independently. Its output RGB channels are then premultiplied by the transformed alpha before being stored in the RGBA filter surface. Regression tests pin this behavior for a semi-transparent input whose alpha is reduced, and ensure zero-alpha input remains fully transparent even when RGB transfer functions have non-zero offsets. These tests are committed but have not been runtime-verified here.


`feColorMatrix` follows the same premultiplied-surface boundary as component transfer: matrix evaluation receives straight RGB values plus the independent alpha component, then the output RGB is premultiplied by the matrix-produced alpha. Tests cover a matrix that halves the alpha of a semi-transparent pixel and RGB offsets applied to a fully transparent input; the latter must not expose color because the resulting alpha remains zero. These tests are committed but have not been runtime-verified here.


Component-transfer alpha coverage now includes both `table` interpolation and `discrete` bucket selection. The tests apply these functions to a semi-transparent pixel, verify that the transformed alpha—not the original alpha—controls output RGB premultiplication, and pin the expected 8-bit quantization. The discrete case specifically exercises selection in the upper bucket for an alpha value just above the midpoint. The new tests are committed but not runtime-verified here.


## URI reference resolution and XML Base — staged design (2026-12-20)

### Scope and compatibility

The renderer currently indexes in-document IDs and resolves local fragment references. The XML parser preserves the expanded-name xml:base attribute on each node, but does not compute effective inherited base URIs. Relative and external IRIs are not fetched; paint-server references retain unresolved URI text so SVG 2 paint fallback can be applied. feImage supports its separately bounded raster Data-URI path and in-document fragment rendering; this design does not broaden that behavior.

Treat XML Base and URI resolution as a separate cross-cutting capability. Do not count arbitrary external-resource loading as an automatic SVG 1.1 static-rendering requirement. The clause ledger must classify each consumer against the selected SVG 1.1/SVG 2 target profile before implementation or coverage changes.

### Proposed API boundary (design only; not yet implemented)

- Add an optional Options.BaseURI string representing the absolute URI of the input SVG document. Empty preserves current standalone-document behavior.
- Do not add implicit HTTP, HTTPS, file, or other scheme loading. This first stage is resolution-only and has no network or filesystem side effects.
- Validate a non-empty document BaseURI as an absolute URI before rendering. Reject malformed values deterministically; do not silently reinterpret an invalid base as a local path.
- During a single tree walk, compute each node's effective base URI: the document base inherited by the root, then each element's xml:base resolved against its parent's effective base. An absent xml:base inherits unchanged. Keep original parsed attributes intact; do not synthesize inherited attributes into attrs.
- Use the XML namespace expanded name for xml:base, never lexical-prefix matching. The parser already normalizes XML attributes to expanded names.
- Centralize URI-reference resolution for href/xlink:href, CSS url(...) consumers (paint, gradient/pattern inheritance, clip, mask, filter, marker, and feImage), and any later resource references. Consumers must receive a classified result rather than independently stripping # or parsing paths.

### Resolution and lookup contract

1. Parse a reference as a URI-reference, preserving query and fragment distinctions. Resolve it against the referring node's effective base with RFC 3986 reference resolution.
2. Normalize and decode a fragment exactly once. Preserve literal + as plus; reject malformed percent escapes and invalid UTF-8 consistently with the existing fragment decoder.
3. A reference is eligible for the in-document ID map only when resolution identifies the current document resource (or, when no BaseURI is supplied and no absolute/authority/path component is present, the existing standalone #id compatibility form). A fragment on a different resource is external, not a local ID.
4. Empty, malformed, unsupported, external, and unresolved references remain distinguishable. Each consumer applies its specification-defined invalid-reference behavior; SVG 2 paint fallback remains available for a valid paint declaration whose server cannot be resolved.
5. Query-only, path-relative, absolute-path, scheme-relative, and absolute-URI references must not be accidentally treated as local merely because they contain a fragment. Fragment-only references must not lose the referring element's effective base.
6. A data: URI is not automatically accepted by this generic resolver. Existing feImage raster Data-URI validation remains a separate, bounded decoder path until it is explicitly integrated.

### Security and resource-loading boundary

- Resolution alone never opens a URI.
- Any later external loader must be explicitly supplied by the caller and must have deterministic close/error semantics.
- Before enabling a loader, specify allowed schemes and origin policy, redirect policy, maximum resource count, per-resource and aggregate encoded/decoded byte limits, image dimensions/pixel budget, SVG nesting/reference depth, cycle detection, timeouts/cancellation, and whether the loader may access local files.
- Reject or fail closed on disallowed schemes, recursive document graphs, resource-budget exhaustion, and malformed response formats. Never use the process working directory as an implicit base.

### Implementation sequence and acceptance gates

- URI-1: land the API/contract and tests for absolute BaseURI validation, inherited xml:base, alternate XML namespace prefixes, nested relative/absolute bases, URI-reference classification, fragment decoding once, and unchanged behavior when BaseURI is empty. No I/O.
- URI-2: route existing local-reference consumers through one resolver and prove pixel parity for existing #id and percent-encoded fragment fixtures. Confirm references whose resolved resource is not the current document do not hit the local ID map.
- URI-3 (separate scope decision): only if external resources are part of the chosen profile, design and implement an opt-in loader with the security/budget contract above. Add fixtures and independent renderer comparisons per resource type.
- Each stage requires focused tests, full go test ./..., go vet ./..., relevant race/budget tests, and independent renderer comparisons where semantics are externally observable. Do not mark acceptance from source inspection or test declarations alone.

Current state: design proposal only. No Options field, URI resolver, external loader, or new conformance claim is implemented by this entry.

## URI-1 implementation status reconciliation — 2026-12-20

The preceding URI-1 section records the original design proposal and its then-current state. The implementation has since landed: Options.BaseURI and ErrInvalidBaseURI are exposed in svg2image.go; uri.go validates the absolute document URI, computes effective xml:base inheritance without mutating parsed attributes, classifies references against document identity, and decodes fragments once. The Render path invokes this resolver without network or filesystem I/O.

Existing regression coverage is grouped in xml_test.go and reference_test.go. Resource consumers inspected in engine.go, gradient.go, pattern.go, filter.go, and marker.go route through the shared node-aware reference helpers. This source-level reconciliation does not constitute runtime validation or normative acceptance: gofmt/compiler, focused/full tests, vet, race/resource-budget checks, and independent browser/WPT comparison remain required. External resource loading remains a separate opt-in scope and is not implemented.
