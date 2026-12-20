

## L2307 — Mixed Pattern coordinate units in spatial FillPaint (2026-12-20)

- Added `TestSVGFilterSpatialPatternObjectBoundingBoxMixedContentUnits` to `filter_test.go`. It combines `patternUnits=objectBoundingBox` with `patternContentUnits=userSpaceOnUse`, a half-width repeating tile, and red/blue child geometry; checks the repeating paint field both outside and inside the filtered target.
- This is test code added, not an executed test result. Exact test commit `8e45281e9e9c7b6b9788050bd27a8cdaa121568c` returned no push Actions run. No compile/test/vet success is claimed.
- Remaining: verify mixed-unit cases by execution; Pattern transform with mixed units and objectBoundingBox; context paint and alpha; exact-head CI and independent renderer parity.
