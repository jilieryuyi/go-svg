# svg2image

A self-contained, pure-Go SVG-to-raster converter. The renderer is implemented in this repository and uses only the Go standard library. It does not invoke browsers, Node.js, ImageMagick, Inkscape, CGO, or third-party SVG engines.

## Output formats

PNG, JPEG, GIF, and BMP. The rendering API returns a standard-library `*image.RGBA`. CSS color parsing supports short/long hexadecimal forms, CSS named colors (including `rebeccapurple`), `rgb()`/`rgba()` numeric and percentage channels, and `hsl()`/`hsla()` with degree, radian, and turn hue units, including slash alpha syntax.

## Current SVG support

The initial native renderer supports SVG documents with `svg`, `g`, `rect`, `circle`, `ellipse`, `line`, `polygon`, `polyline`, and `path` elements (M/L/H/V/C/S/Q/T/A/Z commands), inherited fill/stroke styles, solid colors, linear and radial gradients for both fill and stroke (`linearGradient`, `radialGradient`, gradient stops, `objectBoundingBox`/`userSpaceOnUse`, `gradientTransform`, `href` inheritance, and pad/repeat/reflect spread), opacity, SVG `display`, inherited `visibility`, inherited `currentColor`, CSS paint `initial`/`inherit`/`unset` handling, line caps/joins, dash arrays, rounded rectangles (`rx`/`ry`), and viewBox fitting. Local `<use href="#id">` references can instantiate supported shapes and groups with `x`/`y` translation and inherited presentation properties. Absolute CSS physical length units (`in`, `cm`, `mm`, `Q`, `pt`, and `pc`) are converted to CSS pixels at 96 dpi; unitless values and `px` are unchanged. Embedded raster images in `<image>` elements are supported for base64 `data:` URIs containing PNG, JPEG, or GIF data; external image URLs and non-base64 data URIs return an explicit error. Unsupported elements (including text, filters, and masks) return an explicit error; they are not silently dropped.

This is an incremental implementation, not a claim of complete SVG 1.1/2.0 compatibility. Solid-color and gradient fills and strokes now share a common internal Paint sampling contract; stroke outlines are union-rasterized before per-pixel paint sampling, keeping paint evaluation separate from geometry coverage and providing an extension point for pattern paints. The native engine now supports elliptical arc (`A`) commands, adaptively flattened cubic/quadratic curves, and nested affine transforms (`matrix`, `translate`, `scale`, `rotate`, `skewX`, `skewY`), `preserveAspectRatio` alignment modes, transformed ellipse geometry, nonzero/evenodd path fill rules, alpha compositing, adaptively flattened Bezier curves and ellipses with output-scale-aware tolerance, stroke caps and joins, stroke dash arrays, rounded rectangle corner radii with SVG radius inheritance and clamping, and 4x4 subpixel coverage sampling for primitive, path-fill, and line-stroke edges; Primitive and Path geometry retain floating-point transformed coordinates through fill and stroke rasterization. Gradient inheritance and local `<use>` references are implemented for the supported element subset. Basic `clipPath` rendering supports geometry-based masks in `userSpaceOnUse` and `objectBoundingBox`, target geometry bounds for supported primitive/path/group shapes and local `<use>` instances, transforms, `clip-rule`, and CSS/presentation `clip-path` references. Clip masks use filled geometry rather than stroke outlines. Isolated group and root SVG opacity are composited once and compose with clip masks. Text and filters remain planned as independent engine milestones.

## Install

```sh
go get github.com/jilieryuyi/svg2image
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

Set one output dimension to zero to derive it from the SVG viewport aspect ratio. A nil Background preserves transparency. Default limits are 16 MiB input and 64 megapixels output. Defensive parser budgets also cap XML nesting at 256 levels, the document at 100,000 elements, each element at 256 attributes, local reference chains at 256 levels, path tokenization at 4 million tokens, and flattened path geometry at 1 million points. Inputs that exceed a structural budget return `ErrDocumentTooComplex`.

## Development direction

1. Validate remaining SVG path grammar edge cases and improve arc flattening tolerance.
2. Improve non-uniform transform stroke scaling and optimize adaptive coverage sampling.
3. Improve stroke geometry precision and closed-path dash continuity.
4. Analytic cubic/quadratic Bezier and elliptical-arc extrema are used for path geometry bounds; improve nested clip composition and broader SVG conformance fixtures.
5. Add text shaping and font handling, beginning with deterministic text layout and a self-contained glyph-outline strategy.
6. Add embedded raster image support for `<image>` using standard-library decoders; external resource loading remains intentionally disabled for deterministic, network-free rendering.\n7. Expand conformance fixtures, fuzz testing, golden images, and benchmarks.

## SVG pattern paint servers

The renderer has an initial pure-Go pattern paint path for patterns that explicitly use `patternUnits="userSpaceOnUse"` and either omit `patternContentUnits` or set it to `userSpaceOnUse`. It rasterizes each tile into a bounded RGBA surface, then samples that tile through the shared paint pipeline for fills and strokes. Pattern tile content can itself use supported solid colors and gradients. `patternTransform`, tile repetition, transparent tile regions, fill/stroke opacity, and resource budgets are covered by tests.

This first slice intentionally does not claim support for advanced pattern features: `objectBoundingBox` units, `viewBox`, pattern `href` inheritance, and nested pattern paint servers are not implemented yet. Unsupported patterns remain unpainted rather than being silently interpreted in a different coordinate system. Pattern rasterization is bounded to 64 definitions, 512 pixels per tile dimension, and a 4-megapixel aggregate tile budget.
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

## Development direction

1. Add pattern paint servers with explicit handling of patternUnits, patternContentUnits, patternTransform, viewBox, and reference inheritance.
2. Implement alpha/luminance masks and nested mask composition.
3. Add a filter graph with a bounded intermediate-surface budget and a first set of standard filter primitives.
4. Improve non-uniform transform stroke scaling, closed-path dash continuity, and adaptive coverage performance.
5. Add text layout and glyph-outline rendering with deterministic font resolution.
6. Expand SVG conformance fixtures, fuzz coverage, golden images, and benchmarks.
## License

MIT

### Affine stroke behavior
Solid and dashed stroke outlines are constructed in local SVG coordinates and transformed as geometry. Non-uniform scaling and shear therefore affect the stroke normal and dash geometry consistently. Dash lengths and offsets are measured along the original SVG path.

Stroke outlines are rasterized as a union before compositing, avoiding repeated alpha accumulation where segment, join, and cap geometry overlap. Dash lengths and offsets are measured in SVG user space before affine transformation.
