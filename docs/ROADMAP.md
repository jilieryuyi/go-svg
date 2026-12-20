

## L2307 — Mixed Pattern coordinate-system regression (2026-12-20)

- Added grouped `filter_test.go` coverage for objectBoundingBox tile placement combined with userSpaceOnUse pattern content, verifying alternating tile colors repeat across the spatial FillPaint field outside the target geometry.
- Commit: `8e45281e9e9c7b6b9788050bd27a8cdaa121568c`. The push workflow lookup returned no run; tests remain unexecuted/unverified. Next: exercise Pattern transform with mixed units, then contextual paint/opacity and exact-head CI.

## L2308 — Pattern CSS transform cascade in filter paint (2026-12-20)

- Added a spatial FillPaint regression where stylesheet CSS `transform` overrides the Pattern's `patternTransform` presentation hint, and verifies the translated repeating tile phase outside target geometry.
- Test commit `9de4a19af36415fea0e57511b067ac47d9380cfa` returned no push Actions run. Test execution remains unverified. Next: contextual paint/opacity, mixed-unit transform combinations and exact-head CI.
