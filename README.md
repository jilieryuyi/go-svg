# go-svg

[English](README.md) | [简体中文](README.zh-CN.md)

> **Experimental Project — Under Active Development and Testing**
>
> This project is experimental and is still under active development and testing. It is not yet stable. SVG feature coverage, rendering output, APIs, and behavior may change between releases, and some features may be incomplete or insufficiently tested. Do not consider the current version a complete, stable, or production-ready SVG implementation. Please validate the output and assess the risks before using it in important applications.

A self-contained, pure-Go SVG-to-raster converter. The renderer is implemented in this repository and uses only the Go standard library. It does not invoke browsers, Node.js, ImageMagick, Inkscape, CGO, or third-party SVG engines.

## Output formats

PNG, JPEG, GIF, and BMP. The rendering API returns a standard-library `*image.RGBA`. CSS color parsing supports short/long hexadecimal forms, CSS named colors (including `rebeccapurple`), `rgb()`/`rgba()` numeric and percentage channels, and `hsl()`/`hsla()` with degree, radian, and turn hue units, including slash alpha syntax.

## Current SVG support

The initial native renderer supports SVG documents with `svg`, `g`, `rect`, `circle`, `ellipse`, `line`, `polygon`, `polyline`, and `path` elements (M/L/H/V/C/S/Q/T/A/Z commands), inherited fill/stroke styles, solid colors, linear and radial gradients for both fill and stroke (`linearGradient`, `radialGradient` including SVG 2 focal-circle radius `fr`, gradient stops, `objectBoundingBox`/`userSpaceOnUse`, `gradientTransform`, `href` inheritance, and pad/repeat/reflect spread), opacity, SVG `display`, inherited `visibility`, inherited `currentColor`, CSS paint `initial`/`inherit`/`unset` handling, line caps/joins, dash arrays, rounded rectangles (`rx`/`ry`), and viewBox fitting. Local `<use href="#id">` references can instantiate supported shapes and groups with `x`/`y` translation and inherited presentation properties. Absolute CSS physical length units (`in`, `cm`, `mm`, `Q`, `pt`, and `pc`) are converted to CSS pixels at 96 dpi; unitless values and `px` are unchanged. Embedded raster images in `<image>` elements are supported for base64 `data:` URIs containing PNG, JPEG, or GIF data; external image URLs and non-base64 data URIs return an explicit error. Unsupported elements (including text and unsupported filter primitives) return an explicit error; they are not silently dropped. SVG filter references support bounded primitive chains including `feGaussianBlur`, `feDropShadow`, `feOffset`, `feFlood`, `feBlend`, `feComposite`, `feMerge`, `feColorMatrix`, `feComponentTransfer`, `feImage`, `feTile`, `feDisplacementMap`, `feTurbulence`, `feConvolveMatrix`, `feMorphology`, `feDiffuseLighting`, and `feSpecularLighting` (with `feDistantLight`, `fePointLight`, and `feSpotLight` light sources); embedded `feImage` data is restricted to size-limited base64 PNG, JPEG, and GIF payloads, while external image URLs are rejected. Basic alpha and luminance SVG masks are supported for local mask references.

This is an incremental implementation, not a claim of complete SVG 1.1/2.0 compatibility. Solid-color and gradient fills and strokes now share a common internal Paint sampling contract; stroke outlines are union-rasterized before per-pixel paint sampling, keeping paint evaluation separate from geometry coverage and providing an extension point for pattern paints. The native engine now supports elliptical arc (`A`) commands, adaptively flattened cubic/quadratic curves, and nested affine transforms (`matrix`, `translate`, `scale`, `rotate`, `skewX`, `skewY`), `preserveAspectRatio` alignment modes, transformed ellipse geometry, nonzero/evenodd path fill rules, alpha compositing, adaptively flattened Bezier curves and ellipses with output-scale-aware tolerance, stroke caps and joins, stroke dash arrays, rounded rectangle corner radii with SVG radius inheritance and clamping, and 4x4 subpixel coverage sampling for primitive, path-fill, and line-stroke edges; Primitive and Path geometry retain floating-point transformed coordinates through fill and stroke rasterization. Gradient inheritance and local `<use>` references are implemented for the supported element subset. Basic `clipPath` rendering supports geometry-based masks in `userSpaceOnUse` and `objectBoundingBox`, target geometry bounds for supported primitive/path/group shapes and local `<use>` instances, transforms, `clip-rule`, and CSS/presentation `clip-path` references. Clip masks use filled geometry rather than stroke outlines. Isolated group and root SVG opacity are composited once and compose with clip masks. Text remains planned; the supported SVG filter primitives and their current limits are listed above.

## Go version

The module supports Go 1.23.0 and newer. The GitHub Actions workflow reads the minimum version from `go.mod`.

## Install

```sh
go get github.com/jilieryuyi/go-svg
```

## Quick start

```go
source, err := os.ReadFile("input.svg")
if err != nil { panic(err) }
opts := svg2image.DefaultOptions()
opts.Width, opts.Height = 512, 512
pngData, err := svg2image.Convert(source, "png", opts)
if err != nil { panic(err) }
if err := os.WriteFile("output.png", pngData, 0644); err != nil { panic(err) }
```

## API

- `Render([]byte, Options) (*image.RGBA, error)`
- `RenderReader(io.Reader, Options) (*image.RGBA, error)`
- `Convert([]byte, format, Options) ([]byte, error)`
- `ConvertReader(io.Reader, format, Options) ([]byte, error)`
- `ToPNG([]byte, width, height) ([]byte, error)`

`Options.SVGVersion` selects edition-specific static rendering behavior. Its zero value (`SVGVersion2`) preserves the existing SVG 2-capable behavior. Set it to `SVGVersion11` to apply SVG 1.1 radial-gradient focal-point relocation and ignore the SVG 2-only `fr` attribute. This selector currently covers this radial-gradient edition boundary; it is not a claim that the renderer has complete edition-wide SVG 1.1 or SVG 2 conformance.

Set one output dimension to zero to derive it from the SVG viewport aspect ratio. A nil Background preserves transparency. Default limits are 16 MiB input and 64 megapixels output. Defensive parser budgets also cap XML nesting at 256 levels, the document at 100,000 elements, each element at 256 attributes, local `<use>`, gradient-inheritance, and nested `clipPath` reference chains at 256 levels, path tokenization at 4 million tokens, flattened path geometry at 1 million points, and stroke dash arrays at 4,096 values. Inputs that exceed a structural budget return `ErrDocumentTooComplex`.

## Development direction

The staged implementation plan, current phase status, CI release gates, and
acceptance criteria are maintained in [docs/ROADMAP.md](docs/ROADMAP.md). The latest
incremental plan/status addendum is [docs/DEVELOPMENT_PLAN_ADDENDUM.md](docs/DEVELOPMENT_PLAN_ADDENDUM.md). The concise current progress and per-increment validation status are
summarized in [docs/INCREMENTAL_PROGRESS.md](docs/INCREMENTAL_PROGRESS.md). The
current clause-level implementation status and next work items are tracked in
[docs/SVG11_STATIC_CLAUSE_LEDGER.md](docs/SVG11_STATIC_CLAUSE_LEDGER.md) and
[docs/SVG_PROTOCOL_COVERAGE.md](docs/SVG_PROTOCOL_COVERAGE.md). The broader SVG 1.1 /
SVG 2 clause-level coverage inventory and staged conformance workstreams are
defined in [docs/SVG_CONFORMANCE_PLAN.md](docs/SVG_CONFORMANCE_PLAN.md). The
legacy `clip` property now has focused viewport handling for nested SVG, Marker,
Pattern, and Image paths. Symbol instances have grouped regression coverage for
`clip:auto` and `clip:rect()` through the existing `use` viewport compositor;
Zero-sized `foreignObject` viewports are non-rendering. Ordered XHTML fragment content is retained and a bounded XHTML layout-tree foundation is in place; positive-sized foreign HTML content remains unsupported pending box layout and raster integration in `docs/ROADMAP.md`.
Pattern slice clipping follow-up coverage is tracked in [docs/PATTERN_SLICE_CLIPPING.md](docs/PATTERN_SLICE_CLIPPING.md). Pattern implementation and regression inventory are substantially complete,
but formal acceptance remains pending the local and reference-renderer gates
in [docs/PATTERN_ACCEPTANCE.md](docs/PATTERN_ACCEPTANCE.md). Local Go test/vet execution and independent-renderer comparisons are tracked
in [docs/INCREMENTAL_PROGRESS.md](docs/INCREMENTAL_PROGRESS.md). Per the current
development instruction, GitHub Actions runs and results are ignored and are not
a development gate. The next major phase after Pattern acceptance
remains Text layout and font abstraction, specified in
[docs/TEXT_LAYOUT_PLAN.md](docs/TEXT_LAYOUT_PLAN.md). The current incremental
SVG 1.1 `enable-background` / `BackgroundImage` compatibility track is being
advanced separately and is documented, including its limitations and
acceptance sequence, in
[docs/ENABLE_BACKGROUND_ACCEPTANCE.md](docs/ENABLE_BACKGROUND_ACCEPTANCE.md).

## SVG markers

Local `marker-start`, `marker-mid`, and `marker-end` references are rendered for supported path-based geometry. Marker orientation supports fixed SVG angles (`deg`, `grad`, `rad`, and `turn`), `auto` tangent alignment, and `auto-start-reverse`; automatic orientation uses command-vertex tangents, including curve endpoints, joins, closed subpaths, and zero-length segments. Marker placement supports the default `strokeWidth` units and `userSpaceOnUse`, `markerWidth`/`markerHeight`, `refX`/`refY` including percentage and SVG 2 positional keywords, marker `viewBox` and `preserveAspectRatio`, viewport clipping, opacity, and `context-fill`/`context-stroke` paint. Markers attached to `vector-effect="non-scaling-stroke"` geometry are placed in host coordinates so their size and orientation do not inherit the element's scale or shear.

## SVG masks

Basic local SVG masks are rendered in isolated intermediate surfaces and support `mask-type="alpha"` and `mask-type="luminance"` (luminance is the default), `maskUnits` and `maskContentUnits` in `userSpaceOnUse` or `objectBoundingBox`, target and mask-content transforms, bounded default/explicit mask regions, opacity, and composition with `clipPath`. Mask reference cycles terminate safely. Mask layers share the renderer temporary-surface pixel budget; unsupported mask coordinate units and invalid mask references return explicit errors.

## SVG filters

The local filter pipeline supports `feGaussianBlur`, `feDropShadow`, `feOffset`, `feFlood`, `feColorMatrix`, `feComponentTransfer`, `feMorphology`, `feConvolveMatrix`, `feTurbulence`, `feBlend`, `feComposite`, and `feMerge` in document order. Primitive `in`/`in2` references can read `SourceGraphic`, `SourceAlpha`, `FillPaint`, `StrokePaint`, or a previously named `result`; `SourceAlpha` exposes the source graphic's alpha channel as an alpha-only input. `FillPaint` and `StrokePaint` lazily render only the target's corresponding paint onto its geometry, excluding the opposite paint and the target Filter/opacity; their temporary surfaces are cached for the Filter invocation and charged to the shared pixel budget. Filter output is clipped to the configured filter region; `filterUnits` supports `objectBoundingBox` (the default) and `userSpaceOnUse`, including percentage coordinates. Intermediate surfaces remain charged to the shared temporary pixel budget. `feDiffuseLighting` has an initial raster implementation for distant, point, and spot light sources, using input alpha as the height map and honoring the effective filter color space; this implementation is still pending local test execution and independent-renderer acceptance. `feSpecularLighting` also has an initial Phong-style raster implementation for distant, point, and spot lights, with premultiplied highlight output. Both lighting paths now calculate surface normals using transformed kernel vectors and the affine inverse transpose, including shear and non-uniform transforms. Focused tests are committed but remain pending local execution and independent-renderer acceptance. Blend modes include normal, multiply, screen, darken, and lighten. Composite operators include over, in, out, atop, xor, and arithmetic. The inherited `color-interpolation-filters` property supports `linearRGB` (the SVG default) and `sRGB` for color-sensitive filter primitives, including Porter-Duff and arithmetic `feComposite` operations. `feMerge` combines up to 32 named or previous-result inputs in order. `feColorMatrix` supports matrix, saturate, hueRotate, and luminanceToAlpha modes with bounded, validated parameters. `feComponentTransfer` supports independent R/G/B/A functions using identity, table, discrete, linear, and gamma transfer modes. `feMorphology` supports erode and dilate operators with independently configurable horizontal and vertical radii. Its separable sliding-window implementation uses linear-time monotonic deques and reuses per-operation line and deque workspaces to avoid radius-proportional scans and per-line deque allocations. `feConvolveMatrix` supports bounded rectangular kernels, divisor, bias, target offsets, duplicate/wrap/none edge modes (`duplicate`, `wrap`, `none`, plus the SVG 2 Filter Effects editor-draft `mirror` extension), and alpha preservation. Color transforms operate on unpremultiplied channels and return premultiplied RGBA surfaces. Gaussian blur uses separable kernels with a maximum deviation of 64 user units per axis and supports `duplicate`, `wrap`, and `none` edge modes, plus the SVG 2 Filter Effects editor-draft `mirror` extension (default `none`); filter chains are limited to 32 primitives. Explicit primitive subregions are clipped after each primitive; `primitiveUnits` supports `userSpaceOnUse` and `objectBoundingBox`. BackgroundImage and BackgroundAlpha have partial runtime support under the SVG 1.1 enable-background="new" scope, including lazy snapshot materialization and transparent-black fallback when no usable scope exists. Nested feImage/Pattern isolation, transformed-region edge behavior, resource-failure recovery, full-suite validation, and independent-renderer parity remain open; this is not yet a claim of complete Background input conformance. Filter-result forward references and external filter references are not implemented; unsupported or unresolved inputs fail explicitly.

## SVG pattern paint servers

The renderer has a pure-Go pattern paint path for both `patternUnits` coordinate modes and both `patternContentUnits` coordinate modes, including mixed coordinate systems without a `viewBox`. Matching modes use a shared bounded RGBA tile; mixed modes lazily build target-specific content tiles from exact floating-point geometry bounds and the target transform. Tiles are sampled through the shared paint pipeline for fills and strokes, and can contain supported solid colors, gradients, and nested pattern paints. `patternTransform`, tile repetition, transparent tile regions, opacity composition, clipping, and resource budgets are covered by pixel-level tests.

Pattern `x`/`y`/`width`/`height` support strict user-space absolute lengths and viewport-relative percentages, including nested viewport origins; object-bounding-box coordinates accept unitless fractions and percentages relative to painted geometry bounds. `viewBox` and `preserveAspectRatio` establish the tile content coordinate system and override `patternContentUnits`. Local pattern `href`/`xlink:href` references inherit missing attributes and drawable children, with explicit derived values taking precedence; unresolved, external, wrong-type, cyclic, and over-deep references fail closed. Target-specific tiles are cached per render operation using exact target bounds, affine transform, viewport basis, and output scale. Tile rasterization is bounded to 64 definitions, 512 pixels per tile dimension, and a 4-megapixel aggregate budget, in addition to the shared temporary-surface budget.
## Validation

Run the deterministic test and static-analysis suite:

```sh
go test ./...
go vet ./...
```

Run the renderer fuzz targets (for example, for 30 seconds each):

```sh
go test -run=^$ -fuzz=FuzzParseGradientReference -fuzztime=30s
go test -run=^$ -fuzz=FuzzRenderSmallSVG -fuzztime=30s
```

Measure gradient-stroke rendering cost and allocations:

```sh
go test -run=^$ -bench=BenchmarkRenderGradientStroke -benchmem
```

The fuzz targets are regression guards for malformed paint references and small SVG documents. The benchmark is a baseline for future rasterizer optimizations; it is not a performance claim.

## License

MIT

### Affine stroke behavior
Solid and dashed stroke outlines are constructed in local SVG coordinates and transformed as geometry. Non-uniform scaling and shear therefore affect the stroke normal and dash geometry consistently. Dash lengths and offsets are measured along the original SVG path.

Stroke outlines are rasterized as a union before compositing, avoiding repeated alpha accumulation where segment, join, and cap geometry overlap. Dash lengths and offsets are measured in SVG user space before affine transformation.


`feTurbulence` generates deterministic procedural turbulence or fractal noise from `baseFrequency`, `numOctaves`, and `seed`; octave counts and frequency ranges are bounded for predictable rendering.


`feDisplacementMap` supports bounded `scale` values, independent R/G/B/A channel selectors, and bilinear sampling of the source graphic using a second named filter input. Out-of-bounds samples are transparent; omitted channel selectors default to alpha.


`feTile` repeats the non-transparent input subregion across the filter primitive region. The source tile's transparent pixels are retained, and empty inputs produce transparent output.


`feImage` supports internal SVG fragment references (`href="#element-id"`) by rendering the referenced SVG element as a filter input. External URLs and unresolved fragment references are rejected; external resource loading is intentionally not performed. Raster PNG, JPEG, and GIF images embedded as Base64 Data URIs are also supported, with encoded-byte and decoded-pixel limits; raster images are fitted into the primitive subregion using the default `xMidYMid meet` behavior or an explicit `preserveAspectRatio` value.

Dynamic SVG and animated output (SMIL, time-sampled rendering, and SVG-to-GIF) are tracked separately in [docs/SVG_ANIMATION_PLAN.md](docs/SVG_ANIMATION_PLAN.md); this is a planned workstream, not current functionality.
