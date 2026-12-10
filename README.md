# svg2image

Pure-Go SVG to raster image conversion. It renders SVG in-process and does not invoke browsers, Node.js, ImageMagick, Inkscape, or external commands. CGO is not required.

## Supported output

PNG, JPEG, GIF, and BMP. Rendering returns a standard-library `*image.RGBA`.

The rasterizer is backed by [svgx](https://github.com/ironpark/svgx), a pure-Go SVG parser and CPU renderer. Its SVG feature coverage is a documented subset, not the entire SVG specification. SVG text, filters, patterns, embedded images, and foreign content are not currently supported by the backend; unsupported constructs return parse errors instead of being silently ignored.

## Install

```sh
go get github.com/jilieryuyi/svg2image
```

## Quick start

```go
package main

import (
    "os"

    "github.com/jilieryuyi/svg2image"
)

func main() {
    source, err := os.ReadFile("input.svg")
    if err != nil { panic(err) }

    opts := svg2image.DefaultOptions()
    opts.Width, opts.Height = 512, 512
    pngData, err := svg2image.Convert(source, "png", opts)
    if err != nil { panic(err) }

    if err := os.WriteFile("output.png", pngData, 0644); err != nil { panic(err) }
}
```

## API

- `Render([]byte, Options) (*image.RGBA, error)`
- `RenderReader(io.Reader, Options) (*image.RGBA, error)`
- `Convert([]byte, format, Options) ([]byte, error)`
- `ConvertReader(io.Reader, format, Options) ([]byte, error)`
- `ToPNG([]byte, width, height) ([]byte, error)`

Set one of Width or Height to zero to derive it from the SVG viewBox aspect ratio. Set Background to a `color.Color` to composite onto an opaque background; leave it nil to preserve transparency.

Default resource limits are 16 MiB of SVG source and 64 megapixels of output. Adjust `MaxInputBytes` and `MaxPixels` when constructing Options. Reader-based APIs enforce the input limit while reading. Renderer panics are recovered and returned as `ErrRenderPanic`, so malformed input cannot take down the caller process.

## Scope and roadmap

The project exposes a stable conversion API first. The API currently has regression coverage for aspect-ratio sizing, PNG encoding, background compositing, empty/oversized input, reader limits, and early output-format validation. The next engineering stages are broader SVG compatibility fixtures, improved font/text support, filter support, and a CLI. SVG compatibility will be tracked by feature rather than claiming full SVG 1.1/2.0 compliance.

## License

MIT
