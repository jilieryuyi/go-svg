

## L2307 — Mixed-unit Pattern spatial test (2026-12-20)

- Added `TestSVGFilterSpatialPatternObjectBoundingBoxMixedContentUnits` to existing `filter_test.go`: objectBoundingBox tile units + userSpaceOnUse content units, periodic red/blue child geometry, sampling inside/outside target.
- Test commit `8e45281e9e9c7b6b9788050bd27a8cdaa121568c`; no push Actions run was returned for that exact SHA. No local Go toolchain execution is available in this connector workflow, so formatting, compile, test, vet, race/resource checks and renderer parity are not marked passed.
