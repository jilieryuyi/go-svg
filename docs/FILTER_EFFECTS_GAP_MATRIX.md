

## L2307 — Mixed Pattern coordinate units in spatial FillPaint (2026-12-20)

- Added `TestSVGFilterSpatialPatternObjectBoundingBoxMixedContentUnits` to `filter_test.go`. It combines `patternUnits=objectBoundingBox` with `patternContentUnits=userSpaceOnUse`, a half-width repeating tile, and red/blue child geometry; checks the repeating paint field both outside and inside the filtered target.
- This is test code added, not an executed test result. Exact test commit `8e45281e9e9c7b6b9788050bd27a8cdaa121568c` returned no push Actions run. No compile/test/vet success is claimed.
- Remaining: verify mixed-unit cases by execution; Pattern transform with mixed units and objectBoundingBox; context paint and alpha; exact-head CI and independent renderer parity.

## L2308 — CSS cascade on spatial Pattern paint (2026-12-20)

- Added `TestSVGFilterSpatialPatternCSSCascadeTransform` to `filter_test.go`. The Pattern has a neutral `patternTransform` presentation hint while a stylesheet `pattern { transform: translate(2px, 0px) }` supplies the winning CSS transform; the test checks the translated two-color tile phase across the filter's spatial FillPaint field.
- This records authored coverage only. The exact test commit `9de4a19af36415fea0e57511b067ac47d9380cfa` has no push workflow run returned. No test, compile, vet or renderer-parity success is claimed.
- Remaining: mixed-unit plus transform combinations, contextual paint, opacity/alpha, actual CI execution and independent renderer comparison.
