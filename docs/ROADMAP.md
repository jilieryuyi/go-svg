

## L2307 — Mixed Pattern coordinate-system regression (2026-12-20)

- Added grouped `filter_test.go` coverage for objectBoundingBox tile placement combined with userSpaceOnUse pattern content, verifying alternating tile colors repeat across the spatial FillPaint field outside the target geometry.
- Commit: `8e45281e9e9c7b6b9788050bd27a8cdaa121568c`. The push workflow lookup returned no run; tests remain unexecuted/unverified. Next: exercise Pattern transform with mixed units, then contextual paint/opacity and exact-head CI.
