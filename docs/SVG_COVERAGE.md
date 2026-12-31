# SVG coverage index

## Purpose

This file is the repository-facing entry point for SVG standards coverage. It is an index, not a conformance percentage and not a substitute for clause-level evidence.

## Normative ledgers

- SVG 2 primary baseline: [SVG2_CONFORMANCE_LEDGER.md](SVG2_CONFORMANCE_LEDGER.md).
- SVG 1.1 compatibility baseline: [SVG11_CONFORMANCE_LEDGER.md](SVG11_CONFORMANCE_LEDGER.md).
- Historical/source feature inventories: [SVG_FEATURE_COVERAGE.md](SVG_FEATURE_COVERAGE.md) and [SVG_PROTOCOL_COVERAGE.md](SVG_PROTOCOL_COVERAGE.md), where present. These inventories are evidence pointers, not normative denominators.

## Status rules

- Keep SVG 2 and SVG 1.1 classifications separate.
- Do not mark a requirement verified because source code or a test exists.
- A verified visual requirement needs executed regression evidence and an independent rendering oracle where visual interoperability is relevant.
- Record unsupported and out-of-profile behavior explicitly; do not count it as implemented.
- Do not calculate a percentage until the applicable normative clause denominator has been enumerated and every counted row has evidence.

## Current checkpoint (2026-12-28)

- SVG 2 and SVG 1.1 ledgers exist and both explicitly distinguish implementation from verification.
- The SVG 1.1 ledger states that the clause-level denominator and accepted-clause count are not yet complete; it does not claim full Static SVG Viewer conformance.
- The current P0 verification focus is nested Background / feImage snapshot cleanup and resource rollback. See `docs/TESTING.md` and the latest `TEST-*` entry in `docs/DEVELOPMENT_PLAN.md`.
- No SVG coverage percentage is asserted by this index. Runtime test evidence on Go 1.26.5 is still required before any relevant clause can be upgraded.

## Maintenance

When a requirement changes, update the appropriate normative ledger with its exact clause, implementation path, test names, execution evidence, compatibility notes, and remaining gaps. Keep this index synchronized with the two ledgers.

## Verification note (2026-12-29)

- The user reported PASS for the focused Background rollback/snapshot lifecycle group and `TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks`.
- This is supporting runtime evidence for Filter Effects / feImage / enable-background resource-lifecycle regressions only. It does not independently verify a normative SVG clause or visual interoperability, and no SVG 2 or SVG 1.1 ledger row or coverage percentage is upgraded.
- Nested feImage retry allocation and multi-level BackgroundImage/BackgroundAlpha isolation remain open; see `DEVELOPMENT_STATUS.md` DEV-1041 / DEV-1064 and `docs/TESTING.md`.

## Additional verification evidence (2026-12-29)

- The user reported successful `go build`, `go vet`, and the seven-test Background/feImage callback and rollback lifecycle group.
- This strengthens implementation-level regression evidence for resource cleanup and snapshot restoration. It does not establish clause-level SVG 2 or SVG 1.1 conformance, visual interoperability, full-suite status, or a coverage percentage. No normative ledger entry is upgraded.
- Nested feImage retry pixel-budget and multi-level caller-backdrop isolation defects remain open.


## Additional verification evidence (2026-12-29, mixed-scope retry)

- The user reported PASS for `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`. Its intentional first-attempt pixel-budget rejection is followed by successful rollback assertions and a successful retry under the same nested mixed New/Accumulate scopes.
- This adds regression evidence for feImage failure recovery and Background scope/resource restoration. It does not prove multi-level BackgroundAlpha retry, dual-backdrop isolation, visual interoperability, full-suite status, or any individual SVG 2 / SVG 1.1 normative clause. No coverage percentage or conformance ledger row is upgraded.


## Additional verification evidence (2026-12-29, BackgroundImage publication)

- The user reported PASS for the paired nested-group BackgroundImage publication and BackgroundAlpha/backdrop regression tests.
- This supports the implementation behavior that a final `feComposite` result consuming BackgroundImage is a foreground contribution rather than a full backdrop replacement. It does not establish a normative SVG clause, independent visual interoperability, full-suite status, or any coverage percentage. No SVG 2 or SVG 1.1 ledger row is upgraded.
- Nested feImage retry allocation and multi-level dual-backdrop isolation remain open; see `docs/TESTING.md`.


## Verification boundary (2026-12-30, DEV-1075)

- The user's latest log confirms both composed-affine BackgroundAlpha/BackgroundImage device-raster cases pass, while the corresponding 8×8 and 13×11 filterRes cases fail in a focused run. This is implementation-level regression evidence for a filterRes sampling defect, not a normative clause pass.
- SVG 1.1 legacy `enable-background` compatibility remains under investigation. No SVG 2 or SVG 1.1 ledger row is upgraded, no conformance percentage is calculated, and the focused run does not establish independent visual interoperability.


## Verification boundary update (2026-12-31, DEV-1075)

- The latest root `debug.log` on main HEAD `241988838c79ff7cdcff2b6defd5220aece91fa7` records repeatable failures in the 8×8 and 13×11 filterRes variants of the composed-affine BackgroundAlpha integration test. The device-raster variant was not listed as failing.
- The current evidence isolates a mismatch between continuous filterRes sample-center membership and discrete source-pixel-center tap eligibility. It does not yet establish the standards-correct reconstruction/coverage rule.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 ledger row is upgraded; no conformance percentage is calculated. The log does not provide full-suite, race, coverage, fuzz, benchmark, or independent-renderer verification.


## Verification boundary update (2026-12-31, DEV-1075 full trace)

- The latest complete composed-affine BackgroundAlpha test still passes only the device-raster control; both 8×8 and 13×11 filterRes variants fail their expected pixel assertion. The detailed input/background and output-resampling trace is recorded in `docs/TESTING.md`.
- The trace strengthens the implementation-level diagnosis of missing/partial source support at the transformed `enable-background` boundary. It does not establish the normative reconstruction model or independent renderer interoperability.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 normative ledger row is upgraded, no conformance percentage is calculated, and no broader test/build/race/coverage/fuzz/benchmark result is inferred.


## Verification update (2026-12-31, DEV-1075 composed-affine filterRes)

- The latest root `debug.log` records `go vet` exit 0 but the focused composed-affine BackgroundAlpha/BackgroundImage test command exit 1.
- Both device-raster control subtests pass. Both filterRes sizes (8×8 and anisotropic 13×11) fail for both BackgroundAlpha and BackgroundImage; the recorded pixels differ from their explicit expected values.
- The trace identifies a likely boundary-reconstruction problem: filterRes sample centers are checked against the transformed region, then bilinear taps are independently rejected by source pixel-center region membership. This can leave partial or empty tap support near a rotated/sheared boundary. This is an implementation-level diagnosis only; the correct SVG/Filter Effects sampling semantics still need confirmation.
- DEV-1075 remains OPEN/P0. No normative SVG 2 or SVG 1.1 row is upgraded, and no conformance percentage is calculated. No full-suite, race, coverage, fuzz, benchmark, or independent-renderer result is inferred.


## Verification update (2026-12-31, DEV-1075 latest detailed trace)

- Latest root debug.log blob SHA 9b0ce7c155b3d104863ec8922eafc3e45f769be4 on main HEAD 3b54011c77df0ff555dcaf09550865e0c8ad8fb6: go vet exit 0; focused composed-affine BackgroundAlpha/BackgroundImage tests exit 1.
- Device-raster controls pass; both 8×8 and 13×11 filterRes variants fail for both inputs. The new trace shows the final device-pixel reconstruction mixing filterRes taps whose values were already affected by transformed Background-region input gating. This confirms an implementation-level multi-stage sampling defect, not a normative rule or conformance pass.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 ledger row is upgraded, no coverage percentage is calculated, and no independent-renderer interoperability or full-suite verification is claimed.


## Verification boundary update (2026-12-31, latest DEV-1075 tap trace)

- Latest root `debug.log` blob `b87bcfba8f8c2835b1fd55edcaee218bce9d31f7` records `go vet` exit 0 and the composed-affine BackgroundAlpha/BackgroundImage focused tests exit 1. Device-raster controls pass; both 8×8 and 13×11 filterRes variants fail.
- The detailed trace shows both input Background tap gating/weight renormalization and output filterRes bilinear reconstruction contribute to the observed boundary-adjacent pixel values. This is implementation-level diagnostic evidence only; the normative sampling model remains unresolved.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 normative ledger row is upgraded; no conformance percentage, full-suite result, or independent-renderer interoperability is claimed.


## Verification boundary update (2026-12-31, repeated DEV-1075 failure)

- Latest main HEAD `92fddcab09b145aa6183260ac787caefd59088c8`; root `debug.log` blob `d3673ebcecad5cc45d7618fa0b7ad5c345f670fe`. The latest commit changed only the log, not implementation or tests.
- Recorded `go vet` passed, while the composed-affine BackgroundAlpha/BackgroundImage focused tests failed. Device-raster controls pass; both filterRes sizes fail for both cases.
- The repeated trace shows Background input tap rejection/weight renormalization followed by output filterRes reconstruction of partially or wholly unsupported samples. This is diagnostic evidence for an implementation defect, not proof of a normative sampling model.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 ledger row is upgraded; no conformance percentage, full-suite result, or independent-renderer interoperability is claimed.


## Verification boundary update (2026-12-31, DEV-1075 feComposite trace)

- Latest main HEAD `87277f840e12c0f76e1d144be0d8eaf8c9b87dd2`; root `debug.log` blob `f8af9371da51f68372015c074dbb9c1008f3191a`. The log records `go vet` exit 0 and focused composed-affine BackgroundAlpha/BackgroundImage tests exit 1; device-raster controls pass while both filterRes sizes fail.
- New feComposite `in` traces show boundary values in the primitive output raster (8×8 Alpha samples include red/alpha 128, 128, 121, and 0), followed by raster-to-device interpolation. Background input tap gating remains visible earlier in the trace. This refines the implementation diagnosis but does not establish a normative filterRes reconstruction model or prove the composite arithmetic is defective.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 normative row is upgraded, no conformance percentage is calculated, and no full-suite or independent-renderer result is claimed.


## Verification boundary update (2026-12-31, filterRes edge support)

- Latest main HEAD `dabb3e9c611abac42c96c10fe4255c0f84eb14f0`; root `debug.log` blob `c76edffa37d378abd0336d8614344f96358ad09a`. Only the debug log changed since the previous documentation checkpoint. Recorded `go vet` passes; focused BackgroundAlpha/BackgroundImage integration tests fail for both filterRes sizes, while device-raster controls pass.
- The 8×8 trace shows Background source-tap support sums below 1 and a raster sample with both positive taps excluded, yielding transparent input to feComposite `in`. The primitive output then contains alpha samples 128, 128, 121, and 0; output reconstruction produces alpha 117. This points to filterRes input sample support at the enable-background boundary and subsequent reconstruction, not evidence of an incorrect feComposite formula.
- BackgroundImage also receives non-target edge colors during output reconstruction. DEV-1075 remains OPEN/P0. No SVG 2/SVG 1.1 conformance row or percentage is upgraded; no full-suite or independent-renderer verification is claimed.


## Verification boundary update (2026-12-31, DEV-1075 repeated run at d895de8)

- Latest main HEAD `d895de860fccc72eb23c7f308c610dda8f3d175a`; root `debug.log` blob `b556ae8babf8a3e1539e2e5a313aac4327b27c8b`. The commit updates the diagnostic log only; no implementation or test source changed.
- The recorded composed-affine BackgroundAlpha and BackgroundImage tests fail for both 8×8 and 13×11 filterRes configurations, while their device-raster controls pass. Alpha outputs are `RGBA(117,69,0,186)` and `RGBA(100,77,0,178)` versus `RGBA(128,64,0,192)`; BackgroundImage outputs are `RGBA(0,21,5,255)` and `RGBA(0,53,12,255)` versus opaque black.
- Traces show Background source-tap eligibility/weight support at input resampling and subsequent filterRes-to-device reconstruction both affect the boundary result. This is implementation-level diagnostic evidence only; no normative SVG 2 or SVG 1.1 clause is verified, no coverage percentage is asserted, and no independent-renderer or full-suite result is claimed.
- DEV-1075 remains OPEN/P0. Do not change a conformance-ledger status based on this log.


## Verification boundary update (2026-12-31, latest BackgroundAlpha input-tap trace)

- Latest main HEAD at log capture: `8da0170ea0eba0dd0e0f352066fc2e33f29e184e`; root `debug.log` blob `acb788cc34ad95af9877b45e29b3838a4072bf4b`. The subsequent documentation-only commit records this evidence; no implementation or test source was changed.
- Recorded `go build` and `go vet` exited 0. The only focused runtime test in the log was `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`, which exited 1: device-raster control did not fail; 8×8 and 13×11 filterRes variants failed. BackgroundImage was not run in this latest log.
- The 8×8 trace contains an in-region filterRes sample center whose two positive-weight source taps (0.25 and 0.75) are both rejected by source pixel-center region membership, leaving a transparent input sample. Other samples retain only partial tap-weight support. Output reconstruction then mixes four filterRes taps, including the transparent sample, into device pixel (4,1). This supports an implementation-level two-stage sampling defect hypothesis, not a verified normative reconstruction rule.
- DEV-1075 remains OPEN/P0. No SVG 2 or SVG 1.1 ledger row is upgraded, no protocol coverage percentage is calculated, and no full-suite, race, coverage, fuzz, benchmark, or independent-renderer verification is claimed.


## Verification boundary update (2026-12-31, paired DEV-1075 regression)

- Latest log commit HEAD `8a602212ef5a7e6fdcb59c622c3c89ce86465548`; root `debug.log` blob `b49ac18a6204d5edda8e13379a65b06eab709656`. The log commit changed only the diagnostic log, not production or test source.
- Recorded `go build` and `go vet` exited 0. The paired composed-affine BackgroundAlpha/BackgroundImage focused test command exited 1. Device-raster controls did not fail; both 8×8 and 13×11 filterRes variants failed for both cases.
- Alpha actual pixels: `RGBA(117,69,0,186)` and `RGBA(100,77,0,178)`, expected `RGBA(128,64,0,192)`. BackgroundImage actual pixels: `RGBA(0,21,5,255)` and `RGBA(0,53,12,255)`, expected opaque black. The new Image trace shows blue/green edge taps mixed into the final output reconstruction; Alpha trace again shows a zero-support input raster sample subsequently mixed into the output pixel.
- This confirms a reproducible implementation-level filterRes boundary defect across both Background inputs. The correct normative sampling/reconstruction model remains unresolved. DEV-1075 remains OPEN/P0; no SVG 2 or SVG 1.1 ledger row is upgraded, no protocol coverage percentage is calculated, and no full-suite or independent-renderer verification is claimed.


## Verification boundary update (2026-12-31, repeated paired run and sampler inspection)

- Latest root log commit HEAD `c75f0ce6854908cb67d2c7e11194f4d2af383fd0`; `debug.log` blob `93f004f31520105dd00713738299dd96201df1de`. The log commit changed only the log; no source changed.
- The same paired BackgroundAlpha/BackgroundImage filterRes test command was rerun and again exited 1 with identical four pixel mismatches. Recorded build and vet exited 0; device-raster controls did not fail.
- Source inspection identifies the current two-stage policy in `filter.go:9680-9828`: require the filterRes sample center to be inside the region, then discard each bilinear source tap whose pixel center is outside, renormalizing surviving weights. Existing test oracle `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap` (`background_test.go:19763-19809`) measures the relevant (3,3) source cell as 0.5 area overlap although its center is on the excluded boundary. This is a geometric fact, not proof that SVG 2 or SVG 1.1 mandates area-weighted sampling.
- DEV-1075 remains OPEN/P0. No conformance ledger status is upgraded, no protocol coverage percentage is calculated, and no normative sampling rule or independent-renderer verification is claimed. No implementation change has been validated.


## Verification boundary update (2026-12-31, geometry oracle pass with integration failures)

- Latest log commit `cb0f618fb9339571562105fd30a9267ead2ab8f8`; root `debug.log` blob `234a9caad816b9ef185895a685436313137335fc`. The log commit changed only the diagnostic log.
- Logged combined command included `TestBackgroundAffineCoverageOracleUsesExactPolygonPixelOverlap` and the BackgroundAlpha/Image composed-affine integration tests. It exited 1; the geometry oracle was not listed as failing, while both integration tests failed with the same four filterRes pixels as before. Build/vet were recorded as successful.
- This separates a passing geometric overlap calculation from a still-failing end-to-end rendering result. It does not establish that area-weighted sampling is the normative SVG behavior or identify the complete provenance of the BackgroundImage blue/green edge taps.
- DEV-1075 remains OPEN/P0. No SVG conformance ledger row or protocol coverage rate is promoted; no implementation fix or independent renderer verification is claimed.


## DEV-1075 trace refinement (2026-12-31)

- Latest `debug.log` commit `c3ae0c4b744f3adbffaec59e93da82649629cc93` changes only the diagnostic log. The run executed the paired BackgroundAlpha/Image integration tests, not the geometry oracle-inclusive command; it exited 1 with unchanged pixel mismatches.
- New 13×11 BackgroundImage trace: SourceGraphic at blend raster `(2,2)` is green with alpha 243/255, while the backdrop is opaque blue. Multiply produces blue value 12 in an otherwise opaque result, consistent with the uncovered 12/255 SourceGraphic contribution revealing the blue backdrop. Output reconstruction subsequently interpolates that sample into the final device pixel.
- This narrows the immediate blue contribution to the partial SourceGraphic alpha at filterRes blend input, rather than proving an error in BackgroundImage sampling or output reconstruction alone. The correctness of that partial alpha remains unresolved: it may be transformed-edge coverage, a sampling defect, or an expectation issue.
- DEV-1075 remains OPEN/P0. No normative SVG conclusion, source fix, or protocol coverage/conformance status change is claimed.


## DEV-1075 source-alpha provenance update (2026-12-31)

- Latest log commit `19877b7135d823e989640256cda3169dfc59a8c1` modifies only `debug.log`. The geometry oracle plus paired integration command ran: oracle was not listed as failing; both integration tests still failed.
- The 13×11 SourceGraphic filterRes sample at raster (2,2) maps to source coordinate (3.772727, 0.534965). Its bilinear taps include source pixel (3,0), weight 0.105690, whose green alpha is 143/255; the other three positive-weight taps are opaque green. Their weighted alpha explains the later filterRes alpha 243/255.
- Therefore the partial SourceGraphic alpha is already present in the device-space input surface and is propagated by bilinear resampling. The next unresolved question is why source pixel (3,0) has partial coverage under this fixture's transformed rectangle and nested viewport. This does not yet prove a filterRes resampling defect or validate changing the expected output.
- DEV-1075 remains OPEN/P0. No protocol coverage/conformance status change is claimed.


## DEV-1075 source-edge interpretation correction (2026-12-31)

- Latest log `debug.log` (commit `78a052ad4a6df9e61b7ca9071da2def3a265d735`) includes the geometry oracle and paired integration tests. The oracle was not listed as failing; both integration tests still fail with unchanged pixels.
- SourceGraphic tap (3,0) has alpha 143/255 and contributes weight 0.105690 to the 13×11 filterRes sample, producing alpha about 243/255. The BackgroundImage fixture's transformed rectangle edge crosses this source pixel cell, so its partial alpha plausibly represents actual geometric edge coverage. The fixture declares `overflow="visible"`; current evidence does not establish a nested viewport clip defect.
- The extra bilinear filterRes resampling propagates this legitimate edge coverage into an interior sample. Whether that is correct SVG filter sampling behavior remains to be checked against the applicable specification or independent renderer oracle. No implementation or conformance status change is claimed; DEV-1075 remains OPEN/P0.



## DEV-1075 isolated filterRes sampler test added (2026-12-31)

- Added `TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage` in the consolidated `filter_test.go`. It supplies one known alpha-143 edge pixel and three opaque green taps to the exact anisotropic 13×11 affine mapping from the latest trace; raster sample (2,2) is expected to be premultiplied green/alpha 243.
- This test characterizes the current bilinear input-resampling behavior only. It does not establish normative SVG filterRes reconstruction, fix the integration mismatch, or justify changing conformance status. DEV-1075 remains OPEN/P0.
