# Optional x/image font adapter

This is a separate Go module. It is intentionally excluded from the root module's
standard-library-only dependency graph:

```sh
cd adapters/ximage
go test ./...
```

The adapter uses `golang.org/x/image/font/opentype` v0.49.0 to parse trusted
TTF/OTF data and rasterize individual glyphs. It copies the source bytes,
serializes access to the non-concurrent-safe face, returns detached alpha masks,
and enforces source, point-size, DPI, and glyph-raster limits.

## Security boundary

**Only call `OpenTrusted` with font bytes that your application already trusts.**
The upstream SFNT/OpenType parser explicitly states that it is not hardened
against malicious or corrupt font input. The size limits in this adapter bound
ordinary resource use; they do not make hostile font parsing safe or sandbox it.
Do not pass font bytes embedded in an SVG or supplied by an untrusted user.

The adapter does not provide shaping, bidi, font discovery, variable-font
selection, or complete color-glyph rendering. It is a backend prototype and is
not yet wired into the root renderer's `foreignObject` paint path. The root
module remains standard-library-only, and text painting remains fail-closed.

The adapter module currently requires Go 1.26.0, matching the go directive in the pinned x/image v0.49.0 dependency. This does not raise the root module's Go 1.23.0 requirement.


## Public renderer interface

The adapter implements `svg2image.FontFace` and `svg2image.FontProvider`. Use
`NewProvider` with explicit `svg2image.FontResource` entries. Each successful
`Resolve` returns a fresh caller-owned face; close every returned face. Call
`Provider.Close` when the provider is no longer needed to clear its private
font-source snapshots. Matching is exact after case normalization of family
and normalization of weight/style descriptors.

The root package currently defines the bridge contract but does not yet accept
a provider in `Render(Options)` or paint foreignObject text through it. This
adapter is therefore usable for explicit glyph access and integration testing,
not yet as a complete SVG text-rendering backend.
