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
  -> scan conversion and stroke rasterization
  -> image.RGBA
  -> PNG / JPEG / GIF / BMP encoder
```

## Current implementation
- XML parsing rejects malformed documents, multiple roots, invalid root elements, and DOCTYPE declarations.
- The element tree stores attributes and child order; unsupported rendering elements return ErrUnsupportedElement.
- Primitive geometry includes rectangles, circles, ellipses, lines, polygons, and polylines.
- Path parsing supports M/L/H/V/C/S/Q/T/Z in absolute and relative forms. Curves are currently flattened to fixed subdivisions; elliptical arcs are not implemented.
- Solid colors, basic presentation attributes, inline style declarations, opacity, fill, stroke, and a centered meet-style viewport fit are implemented.
- Raster output uses standard-library image types and standard-library PNG/JPEG/GIF encoders. BMP encoding is implemented locally.

## Deliberate gaps
This is an early renderer, not full SVG 1.1 or SVG 2.0 conformance. In particular, the current implementation does not yet provide complete CSS cascade/inheritance, transform attributes, exact fill-rule handling, stroke joins/caps/dashes, antialiasing, gradients, patterns, clipping, masks, filters, text shaping, embedded image decoding, or external resource resolution.

## Next implementation order
1. Finish path grammar, including elliptical arcs, robust number tokenization, and malformed-input tests.
2. Implement SVG transform lists and preserveAspectRatio.
3. Add antialiased scan conversion, nonzero/evenodd fill rules, and stroke caps/joins/dashes.
4. Add gradient paint servers and clipping.
5. Add text layout and font abstractions without CGO.
6. Add filters, masks, patterns, and embedded raster images with strict resource budgets.
7. Build a specification-derived conformance fixture suite, fuzz targets, golden images, and benchmarks.
