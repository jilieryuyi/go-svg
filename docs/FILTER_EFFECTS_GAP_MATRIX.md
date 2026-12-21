

## L2307 — Mixed Pattern coordinate units in spatial FillPaint (2026-12-20)

- Added `TestSVGFilterSpatialPatternObjectBoundingBoxMixedContentUnits` to `filter_test.go`. It combines `patternUnits=objectBoundingBox` with `patternContentUnits=userSpaceOnUse`, a half-width repeating tile, and red/blue child geometry; checks the repeating paint field both outside and inside the filtered target.
- This is test code added, not an executed test result. Exact test commit `8e45281e9e9c7b6b9788050bd27a8cdaa121568c` returned no push Actions run. No compile/test/vet success is claimed.
- Remaining: verify mixed-unit cases by execution; Pattern transform with mixed units and objectBoundingBox; context paint and alpha; exact-head CI and independent renderer parity.

## L2308 — CSS cascade on spatial Pattern paint (2026-12-20)

- Added `TestSVGFilterSpatialPatternCSSCascadeTransform` to `filter_test.go`. The Pattern has a neutral `patternTransform` presentation hint while a stylesheet `pattern { transform: translate(2px, 0px) }` supplies the winning CSS transform; the test checks the translated two-color tile phase across the filter's spatial FillPaint field.
- This records authored coverage only. The exact test commit `9de4a19af36415fea0e57511b067ac47d9380cfa` has no push workflow run returned. No test, compile, vet or renderer-parity success is claimed.
- Remaining: mixed-unit plus transform combinations, contextual paint, opacity/alpha, actual CI execution and independent renderer comparison.


## L2361 — feConvolveMatrix kernelUnitLength XML whitespace boundary (2026-12-20)

- Audited parseConvolveKernelUnitLength: the actual numeric parser already uses SVG whitespace/token parsing, but its empty-value guard used Go's Unicode-aware strings.TrimSpace, unlike adjacent feConvolveMatrix attributes.
- Aligned the empty-value guard with trimConvolveSVGWhitespace and added grouped parser tests to the existing filter_test.go for NBSP prefix/suffix, inter-value and post-comma NBSP, NBSP-only input, and valid XML whitespace.
- This locks down rejection behavior; it does not claim a previously accepted non-empty NBSP numeric token (the strict number parser already rejected those).
- Source/test authored on main; gofmt, go test, go vet and exact-HEAD Actions execution remain unverified. No SVG coverage percentage advanced.


## L2362 — Shared SVG/XML whitespace trimming for Filter numeric attributes (2026-12-20)

- Generalized the existing feConvolveMatrix XML-whitespace trimming helper to trimSVGWhitespace and reused it for stdDeviation, kernelUnitLength, divisor, and bias empty-token guards.
- Added one grouped test in filter_test.go: XML-whitespace-only and NBSP-only attribute values are rejected consistently across the four numeric attribute paths.
- This is parser-boundary consistency hardening; the underlying numeric parsers already reject non-XML whitespace in non-empty tokens. No protocol coverage percentage advanced.
- Source/test authored on main; gofmt, go test, go vet and exact-HEAD Actions execution remain unverified.


## L2363 — feConvolveMatrix divisor zero edition dispatch (2026-12-20)

- Corrected a real SVG edition mismatch: SVG 1.1 treats an explicitly specified zero divisor as an error, while Filter Effects Level 1 uses the computed default (kernel sum, or 1 when the sum is zero).
- `parseConvolveMatrix` now accepts an optional SVGVersion (default SVG 2) and the filter validation/render path passes the render budget's selected version. SVG 1.1 rejection remains explicit.
- Grouped parser regressions cover non-zero kernel sum, zero-sum fallback, and SVG 1.1 rejection in the existing filter_test.go.
- Authored only; gofmt, go test, go vet and exact-HEAD Actions remain unverified. No protocol coverage percentage advanced.


## L2364 — feConvolveMatrix version dispatch integration regression (2026-12-20)

- Added a Render-level regression using a real filtered SVG document: SVGVersion2 accepts explicit divisor=0 using the kernel-sum default, while SVGVersion11 rejects it.
- This supplements parser-level cases and checks that the selected Options.SVGVersion reaches filter validation/render execution; tests remain grouped in filter_test.go.
- Authored only; gofmt, go test, go vet and GitHub Actions execution remain unverified. No protocol coverage percentage advanced.


## L2365 — feConvolveMatrix mirror edgeMode edition gate (2026-12-20)

- Resolved the earlier mirror-mode ambiguity against the published Filter Effects Level 1 Recommendation and the current CSSWG editor's draft: the Recommendation lists duplicate/wrap/none, while the current draft includes mirror.
- `parseConvolveMatrix` now accepts mirror in the SVG 2 profile and rejects it in the SVG 1.1 profile; the existing implementation's edge-inclusive reflection behavior is retained.
- Reworked the grouped parser regression to assert both edition outcomes and corrected the implementation comment to distinguish published Recommendation text from the live draft.
- This is a profile-aware implementation choice, not a claim that mirror is part of SVG 1.1. Tests and vet remain unexecuted; no coverage percentage advanced.

## P0 — Global test-package compilation blocks Filter Effects verification (2026-12-20)

- Actions Run #18286 at exact HEAD `0e2deeaf732f803909bde83734d61f65443c2ac5` executed on a provisioned runner and failed before test execution because the root package test files do not compile. The same compile error blocks `go vet ./...`.
- Initial diagnostics span Background, Clip, CSS selector, and nested SVG viewport tests; see `docs/ROADMAP.md` P0 inventory and `docs/INCREMENTAL_PROGRESS.md` for exact file/line details.
- Filter Effects entries L2361-L2365 remain source-authored only. No filter clause is accepted and no coverage percentage advances until global test compilation, `go test ./...`, `go vet ./...`, and normative review succeed.


## L2374 — feConvolveMatrix order parsing gap

- Fixed SVG 2 fractional `order` truncation while retaining the required `comma-wsp` separator between optional order dimensions; SVG 1.1 keeps integer-only validation.
- Removed the arbitrary 9-per-axis cap; 10×1 is accepted within the existing 81-coefficient safety budget.
- Remaining limitation: 81-coefficient total cap and absolute kernel coefficient cap are implementation resource restrictions, not normative SVG order/value limits. Keep this clause partially covered until resource budgets are made proportional to actual renderer budgets or explicitly surfaced as implementation limits.
- Verification: source/test changes committed; exact-head CI pending.


## L2375 — order separator grammar correction

- SVG 1.1 basic data types define `number-optional-number` as `number` or `number comma-wsp number`; no-separator signed adjacency is not valid. Reverted L2374's erroneous acceptance of `3+2` and added a regression.
- SVG 2 fractional truncation remains; SVG 1.1 integer-only handling remains.
- Exact-head CI pending.


## L2377 — feGaussianBlur edgeMode edition coverage

- Published Filter Effects Level 1 Recommendation values: `duplicate`, `wrap`, `none`; current CSSWG editor's draft additionally lists `mirror`.
- Renderer validation now edition-gates `mirror`: accepted for SVG 2 profile, rejected for SVG 1.1. Existing mirror pixel implementation remains shared.
- Grouped Render regression added for SVG 2 mirror, SVG 1.1 mirror rejection, and SVG 1.1 duplicate acceptance.
- Runtime/CI pending; no conformance percentage advanced.


## L2378 — feMorphology radius profile split

- SVG 1.1 §15.20: negative radius is an error; zero radius disables the primitive to transparent black. Filter Effects Level 1: negative or zero radius disables the primitive with the input image as result.
- Implementation and grouped tests now dispatch by SVG profile; one non-positive axis disables the entire primitive. This corrects the previous unconditional SVG 1.1 behavior.
- Exact-head test/vet and independent renderer parity pending.


## L2379 — Disabled morphology still validates independent attributes

- Non-positive radius skips only neighborhood work; `operator` and color-interpolation attributes are still validated. Regression covers invalid operator with SVG 2 negative radius.
- Exact-head CI pending.


## L2380 — feDropShadow default deviation correction

- Filter Effects Level 1 §9.12 defines the initial `stdDeviation` as `2`; omitted value must not be treated as zero.
- Validation, execution, and dependency-bound analysis now share the same default-aware parser. Regression compares omitted vs explicit `2` and explicit `0`.
- CI/runtime verification pending; protocol coverage percentage unchanged.


## L2381 — Morphology fractional radius interop

- Renderer quantizes positive fractional radii to nearest device pixel (`math.Round`) after coordinate mapping, based on established resvg interoperability behavior; Filter Effects Level 1 does not specify a fractional rounding algorithm.
- Bounds analysis intentionally retains `ceil` as a conservative dependency footprint, not as the applied morphology radius.
- Grouped erode/dilate tests cover 0.49, 0.5, 1.49 and 1.5 against equivalent integer radii.
- Cross-renderer parity and exact-head CI pending.


## L2382 — Test harness status

- Exact HEAD Run #18321 failed at compile time in `engine_viewport_test.go` due to stale helper call signatures. The call sites are updated in L2382; rerun required before any protocol coverage claims.


## L2383 — feDropShadow offset defaults

- §9.12 initial values: `dx=2`, `dy=2`; current validation, execution and dependency-bound paths already apply these defaults.
- Added a rendering regression comparing omitted offsets against explicit `(2,2)` and `(0,0)`. No runtime change; exact-head CI pending.


## L2384 — Test harness compile follow-up

- Run #18322 reported remaining compile errors outside the first batch of helper calls. Corrected those test call sites; no SVG runtime behavior or coverage percentage changed. New exact-head CI run required.


## L2385 — Filter test harness API alignment

- Updated tests to match the current filter-region and turbulence-noise APIs; retained grouped coverage in `filter_test.go` and `engine_viewport_test.go`.
- No protocol implementation changes; CI compile and behavioral validation pending.


## L2386 — Filter test compilation follow-up

- Updated legacy tests to the current URI reference and image APIs; no Filter Effects runtime behavior or protocol coverage claim changed. CI validation pending.


## L2387 — feConvolveMatrix arbitrary order dimensions and kernel size

- Removed the fixed 81-coefficient product limit and the per-axis 81 cap. The parser now accepts larger valid order/kernel pairs, including 10×10 and 12×9, while preserving exact coefficient-count validation.
- Added architecture-safe integer conversion and order-product overflow checks. Kernel slice capacity is bounded by the actual attribute byte length and expected coefficient count; it is never preallocated from an untrusted huge order. Excess coefficients are rejected before append.
- Grouped regressions remain in `filter_test.go`; malformed/overflowing dimensions and too few/many coefficients remain rejected.
- Source and tests are authored on `main`; gofmt, focused tests, full tests, vet, CI and renderer-performance validation remain pending. No protocol coverage percentage advanced.


## L2388 — feConvolveMatrix kernelMatrix count mismatch behavior by SVG profile

- Normative review found an edition-specific conformance question: SVG 1.1 §15.13 states the coefficient count must equal `orderX × orderY` but does not specify a recovery result in the cited text; Filter Effects Level 1 §9.9 explicitly says a mismatched list makes the primitive a pass-through filter.
- Implemented on `main`: SVG 2 / Filter Effects Level 1 now treats a syntactically valid coefficient list whose count differs from `orderX × orderY` as pass-through; SVG 1.1 compatibility mode retains the prior strict parse error.
- The mismatch is represented by a zero-dimension internal sentinel. Preflight validation skips convolution-only kernelUnitLength validation for this no-op; dependency planning requests only the output region; required-input bounds return the output rectangle; execution copies the selected primary input into the primitive's own output surface so normal subregion clipping and named-result propagation still occur.
- Regression coverage in `filter_test.go`: too-few and too-many parser cases, SVG 2 vs SVG 1.1 parser profile, public Render identity comparisons for both too-few and excess coefficients, and chained feOffset result comparison.
- Verification remains pending: gofmt, focused tests, full tests, vet and exact-HEAD CI. The test additions have not yet been executed; no coverage percentage advanced.
- References: https://www.w3.org/TR/SVG11/REC-SVG11-20110816.pdf#page=452 and https://www.w3.org/TR/filter-effects-1/#elementdef-feConvolveMatrix.


## L2389 — feConvolveMatrix CPU work budgeting after removing arbitrary kernel cap

- The protocol recommends small convolution orders but does not impose the former fixed 81-coefficient cap. Removing that cap must not allow a document to trigger unbounded pixel-by-coefficient loops.
- Added a render-scoped cumulative work counter with a 128 Mi sample-operation ceiling. The counter is charged before convolution in both the ordinary raster path and the explicit `kernelUnitLength` sampling-lattice path. Pixel-count multiplication and cumulative addition are checked before arithmetic can overflow.
- This is an implementation resource policy, not an SVG protocol order limit; coefficient parsing remains bounded by the actual document attribute size and surface budget.
- Regression in `filter_test.go` covers normal work, exact budget exhaustion, cumulative overrun, coefficient/pixel product overflow, invalid zero coefficient count, extreme signed-coordinate rectangle spans, and public Render rejection for both implicit raster and explicit kernelUnitLength lattice paths. Execution and CI remain pending.


## L2390 — feConvolveMatrix enum grammar regression matrix

- Added grouped tests for `edgeMode` and `preserveAlpha` under SVG 1.1 and SVG 2 profiles.
- Covers the default and normative edge modes, XML whitespace handling, case-sensitive rejection, empty values, and the profile-gated mirror extension; preserveAlpha covers omitted/true/false and invalid lexical forms.
- Tests are grouped in `filter_test.go`; no production changes or additional test files. This is regression coverage only and does not advance protocol coverage.
- Exact-head CI Run #19199 is pending; execution and gofmt remain unverified.

## L2391 — feTurbulence default primitive subregion is the filter region

- Filter Effects Level 1 §9.4: primitives without referenced inputs, including feTurbulence, default to 0%, 0%, 100%, 100% relative to the filter region. This makes the default primitive subregion equal to the complete filter region, not the SourceGraphic/previous input region.
- The production resolver already special-cases feTurbulence to the filter region. Corrected the stale regression expectation that compared an explicit userSpaceOnUse filter region (5,4,10,8) against the entire viewport (0,0,20,16).
- Renamed the regression and corrected its omitted-component explicit references; clarified neighboring fractional/objectBoundingBox Stitch test names and comments. Tests remain grouped in filter_test.go. Main commits: `17469d88298b7f53478c5f356759d4c8b9d2441b`, `7475c9dcccdef769742a90535a1fd66e48e88945`; source comments: `9213880540e0055d821337cc57d59975b8dd3c9f`, `9e81baa1e2dc2f5bd0b92ee53c29be5e446db976`.
- No production behavior changed. A final stale function-header comment was corrected in `filter_test.go` (commit `4249a15b4060cc3113714e1e76f07bf3e41561ad`); the exact-head Run #19234 is pending with no jobs yet. Focused/full tests, vet and conformance validation remain pending; no coverage percentage advanced.
- Reference: https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion
