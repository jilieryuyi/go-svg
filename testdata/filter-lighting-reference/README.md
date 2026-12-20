# Filter Lighting reference-renderer fixture corpus

These standalone SVG files are intended for comparison against an independent SVG renderer. They exercise the implemented lighting primitives through the normal document/filter pipeline rather than testing private helpers.

| Fixture | Coverage focus |
|---|---|
| `diffuse-object-bbox.svg` | `feDiffuseLighting`, blurred SourceAlpha height input, objectBoundingBox filter/primitive units, fractional primitive subregion, distant light, linearRGB lighting color. |
| `diffuse-point-named-input.svg` | `feDiffuseLighting` with PointLight, blurred named SourceAlpha height input, userSpaceOnUse bounds, and sRGB. |
| `diffuse-spot-transformed.svg` | `feDiffuseLighting` with SpotLight, named `feFlood` height input, partial primitive-region attributes, linearRGB, and a transformed target. |
| `specular-transformed.svg` | `feSpecularLighting`, blurred SourceAlpha height input, userSpaceOnUse primitive region with viewport percentages, point light, sRGB, transformed target. |
| `spot-named-input-partial-region.svg` | `feSpecularLighting` with SpotLight, a named `feFlood` height input, explicitly supplied x/width and inherited y/height bounds, linearRGB, and a translated target. |
| `diffuse-affine-anisotropic-kernel.svg` | `feDiffuseLighting` with PointLight, fractional anisotropic `kernelUnitLength`, objectBoundingBox primitive units, linearRGB, and a target combining translation, rotation, and skew. |
| `specular-affine-anisotropic-kernel.svg` | `feSpecularLighting` with SpotLight, fractional anisotropic `kernelUnitLength`, objectBoundingBox primitive units, sRGB, spotlight cone/focus, and a target combining translation, rotation, and skew. |

## Reproducible comparison

On Linux with Go 1.23+ and `rsvg-convert` from librsvg installed:

```sh
bash scripts/compare-filter-lighting-reference.sh
```

The harness records the exact librsvg and Go versions, renders each SVG with librsvg and this project at the declared root dimensions, then compares straight-alpha RGBA PNG pixels with `cmd/pngdiff`. Reference images, candidate images, and JSON reports are retained under `/tmp/svg2image-filter-lighting-reference` by default; pass another directory as the first argument to change it.

The default channel tolerance is zero. For exploratory analysis only, set `FILTER_LIGHTING_DIFF_TOLERANCE` to an integer from 0 to 255. A non-zero tolerance is not an automatic acceptance waiver: document the renderer-specific reason before using it to accept behavior. Review image dimensions, alpha-channel differences, per-channel errors, and representative pixel coordinates independently.

This corpus is comparison input, not a normative oracle. librsvg is an independent implementation, but renderer-version differences and color-management behavior must be considered before classifying a mismatch. No comparison result is claimed until the script has actually run in an environment with both tools available.
