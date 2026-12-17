[object Object]

## L716 — non-scaling stroke transform reference box (2026-12-17)

Implemented the per-element transform reference-box adjustment: when computed vector-effect is non-scaling-stroke, transform-box stroke-box/border-box selects fill-box. The computed vector-effect honors CSS cascade precedence and explicit inheritance. Added grouped regressions to engine_viewport_test.go for presentation/CSS/inheritance cases and for geometry plus raster equivalence against explicit fill-box. Source-level implementation only; local Go execution and independent browser/WPT validation are pending. Interoperability tracking references CSSWG issue 9640.
