## DEV-954 — Improve Pattern depth boundary failure diagnostics (2026-12-25)

- The same Mixed and Transitive boundary failures were reported again without the user's local HEAD, so it remains unclear whether DEV-953 was pulled. Do not change production depth logic based on an ambiguous/stale test report.
- Enhanced both failure messages to print `useFrames`, expected dependency edge count (Mixed N+1; Transitive N+2), and `maxSVGReferenceDepth`.
- Commit: `3a552ee096108bceb608179a3a1fdc6470daf97a`.
- Diagnostic-only test change; Go tests not run and no PASS claimed.

## DEV-953 — Correct mixed and transitive Pattern depth fixtures (2026-12-25)

- Latest user failures: mixed use/Paint Server definition-order overflow and cached transitive Pattern overflow both accepted the outer Pattern.
- Recounted actual reference edges. Mixed fixture = N use edges + outer→inner Pattern edge; transitive fixture = N use edges + outer→inner + inner→leaf Pattern edges. The reported “overflow” samples each totaled exactly `maxSVGReferenceDepth`, which is valid under the inclusive boundary.
- Corrected only test fixture inputs: mixed exact/overflow useFrames = max-1/max; transitive exact/overflow = max-2/max-1. No production behavior changed.
- Commit: `8fa3a882dbf78a6ce85d1c2aeac2ed259ad15eb6`.
- Go tests not executable in the remote editing environment; focused local verification pending. No PASS claimed; CI ignored.

## DEV-952 — Pattern CachedSubtree 运行时诊断（2026-12-25）

- 用户复测显示 DEV-951 的 inclusive 深度边界调整仍未解决 CachedSubtree 失败。
- `pattern.go` 新增环境变量 `GO_SVG_PATTERN_DEPTH_DEBUG=1` 控制的临时轨迹：build、深度限制标记、浅层重试、缓存摘要消费、`<use>` / Paint Server 遍历、tile begin/fail/built。默认关闭。
- 提交：`9e3fcc3fcca2b309ba882784d73226606681837d`、`505b4b2c95cfae5620f63be6e988358489aee30a`；日志：`9af1545f8c7510a92923a3c9366c8d0e3434c022`、`8349586317bf613f0da30a3dd13a0e6cf383b25f`。
- 根因与生产修复尚未完成；Go 编译/测试未运行，不标记 PASS。CI 忽略。
- 下一步：本地开启诊断运行 `TestPatternCachedSubtreeContainingUseDepthBoundary`，依据完整轨迹修复具体状态传播/深度预算问题，并在修复后移除临时诊断。

## DEV-951 — Pattern inclusive 深度边界修正（2026-12-25）

- nested Pattern 入口、缓存摘要及 cached/uncached Paint Server 引用统一为“超过上限才拒绝”；父 Pattern 活动帧补充累计本轮新构建子树的最大深度。
- 提交：`4162250f2bf70c250c236068042919397de375d3`；注释澄清：`f5f577d8cc7702cac74e30de798ee93904b833a7`。
- 用户复测仍失败，不能视为完成；DEV-952 负责收集运行时证据。

## DEV-950 — 校准 CachedSubtree / shallow-retry 测试引用边数（2026-12-25）

- CachedSubtree 的完整链条按 outer→inner、inner→use 子树、链尾 Paint Server 边核算；修正 exact/one-over fixture。
- shallow retry 的 deep-consumer fixture 增加一条实际引用边。
- 仅改测试输入；提交 `424a8e98b68974011ad215598514873238b24278`；尚未运行 Go 测试。

## DEV-886 — Pattern transform grammar and reference-depth test isolation (2026-12-25)

- Validate literal CSS transform declarations using the supported CSS transform parser before treating them as the computed winner. Discard invalid literal declarations to expose the SVG `patternTransform` presentation attribute; preserve valid CSS-wide keywords and `none`. Keep invalid post-`var()` substitution values at computed `none`.
- Keep the reference-depth test's XML tree shallow by placing each `g` target as a sibling and linking the chain exclusively through `use`. This isolates reference depth from structural element depth.
- The Pattern → use → Pattern fallback test still fails according to the latest local report and remains open. Do not mark the cycle fix complete until a focused run proves the red fallback and independent sibling behavior.
- Commits: `d8c5b8f33c88a41a30684fc8557baa6ab45839b2`, `422c542ae5f605f07b4eb61ad1ace7385c181685`, `9ec5e8dd1537d9f74a817408beff37256f526173`.
- Runtime validation pending; no PASS claimed. CI ignored.

## DEV-885 — Pattern dependency cycles and CSS transform fallback (2026-12-25)

- Preserve per-paint fallback colors when a Pattern dependency cycle is discovered through `<use>`. A cyclic edge with a usable fallback can be omitted while the containing Pattern still builds; no-fallback cycles remain transparent/closed. Mutual cycles retain fail-closed behavior where their dependency cannot be resolved.
- Align Pattern dependency scanning with rendering: do not count the root Pattern being built as an additional nested reference frame; count descendant `<use>` edges and nested Pattern references. This allows exactly 256 use edges and rejects one extra edge. XML structural depth remains unchanged at 256.
- Distinguish literal invalid CSS `transform` declarations from values invalid after `var()` substitution. The former expose the lower-priority `patternTransform` presentation hint; the latter compute to `none`.
- Commits: `6a4f1046e4a2f81bbe2ff639a7213ddfea53a86b`, `c6f8fb328a37d016ae44be535afa45b02d0ffe3e`, `9425a0b58cf13346d2ba888338b5058c3dd70321`. The temporary XML-depth adjustment was reverted; commit `be146383e336ef124e2da2738a737bc37e3a27c4` leaves the 256-element-depth limit unchanged.
- Runtime validation pending; no PASS claimed. CI ignored.

## DEV-884 — Pattern transform inheritance fixture (2026-12-25)

- Changed the explicit Pattern transform-inherit fixture's parent from non-rendering `<defs>` to transformable `<g>`. CSS `transform` only supplies a meaningful computed transform on a transformable parent; this avoids asserting inheritance from a non-transformable resource container.
- Commit: `a1555b4550a761a1ddb007d4b2b21524291255a8`.
- The repeated clip-revert failure report matches the old test source. Current `resolveSVGClipCascade` maps author `revert` to `auto`; `applyPatternClipRect` skips masking for `auto`. Do not change production behavior without a fresh failure on synchronized main.
- Runtime validation pending; no test PASS claimed. CI ignored.

## DEV-883 — Correct Pattern transform fixture and clip cascade rollback (2026-12-25)

- Corrected the Pattern explicit-inherit fixture so the defs parent supplies CSS transform through style="transform: translate(2px, 0px)"; the Pattern still declares style="transform: inherit". This isolates CSS computed-value inheritance rather than relying on the defs XML presentation attribute.
- Corrected the clip:auto tile assertion: CSS named green is #008000 (G=128), so a minimum channel threshold of 150 rejected valid opaque green. Lowered the threshold to 100 while retaining the opaque-alpha check.
- Fixed resolveSVGClipCascade: CSS revert rolls back the author origin, including the presentation hint, and therefore computes to auto. revert-layer remains distinct and can reveal the presentation hint from the lower cascade layer.
- Commits: ab94ddaa7dee364174b51e550ebfc3c9d6366ee7 (tests); b90d5194f1c84f9e87b98c2bde98d9f467db1c7e (implementation).
- Existing files only; no new tests. Static patch review complete; runtime validation pending; no PASS claimed. CI ignored.

## DEV-882 — Audit Pattern computed opacity and transform inheritance chain (2026-12-25)

- Rechecked current main sources. The reported old assertion text is absent from current pattern_test.go; the current file contains the premultiplied-alpha assertions and CSS style="transform: inherit" fixture (blob 6ea9726a7e993d78f4942dd5c3cdb54bfd20c32c).
- Static opacity trace: parent computed style is captured during Pattern definition collection, Pattern opacity is resolved via resolveSVGOpacityCascade, and the Pattern opacity is composed at sampling. The 25%/50% reported samples are correct premultiplied RGBA values.
- Static transform trace: resolved Pattern retains its original parent pointer; explicit CSS inherit resolves through styleProperty; patternComputedTransformValue parses the inherited transform; sampleWithBounds uses p.transform in the placement matrix.
- No production change is justified without a fresh runtime failure. Static review complete; runtime validation pending on synchronized main. No PASS claimed. CI ignored.
- Next acceptance: execute the focused Pattern tests after syncing to origin/main and report the exact commit SHA if any case remains failing.

## DEV-881 — Correct Pattern opacity assertions and CSS transform inheritance fixture (2026-12-25)

- Corrected two Pattern opacity assertions to respect Go `image.RGBA` premultiplied channel storage. The reported `(64,0,0,64)` and `(128,0,0,128)` samples are valid red pixels at 25% and 50% opacity respectively; alpha assertions remain unchanged.
- Corrected the Pattern transform inheritance fixture from the unsupported host XML spelling `transform="inherit"` to the CSS declaration `style="transform: inherit"`. Pattern's legacy XML attribute is `patternTransform`; CSS transform inheritance is exercised through the style declaration. Existing transformable `<g>` parent remains.
- Existing `pattern_test.go` only; no new test file. No production renderer code changed.
- Commit: `82e030ed24c3bbb1c784e689757f6267a21ae10e`.
- **Status:** committed and statically reviewed; focused runtime execution pending because this session has no local Go runner. No PASS claimed. CI ignored.
- **Next:** execute the opacity cascade/inherit and transform inherit/cascade group on synchronized main. If the transform test still fails, trace computed parent value and final sample matrix before touching implementation.

## DEV-880 — Correct Pattern test preconditions (2026-12-25)

- Corrected three Pattern regression preconditions: premultiplied RGBA expectation for derived opacity, transform inheritance from a transformable ancestor inside defs, and explicit objectBoundingBox content units for normalized tile coordinates.
- Test-only change; no production behavior changed and no new test file added.
- Commit: 0873c52a636381494d4b015780a378df7ea33133.
- **Status:** source committed; focused runtime execution and full-suite validation pending. No test pass claimed. CI ignored.
- **Next execution slice:** validate the derived-opacity/revert-layer, transform-inheritance, and objectBoundingBox Pattern cases against this exact main revision. A remaining failure after the fixture correction is implementation evidence; do not reintroduce the previous unpremultiplied channel expectation.

# Development plan addendum

This file records incremental plan entries that are appended without rewriting the large historical DEVELOPMENT_PLAN.md. The active branch remains main. CI results are ignored; a test is marked passed only after local execution.

## Current priority snapshot

## DEV-783 — Fail closed on repeated ClipPath child edges (2026-12-25)

- A repeated ClipPath reference encountered while painting a child silhouette now contributes no geometry. Previously, the general unavailable-clip fallback painted that child's raw geometry into the mask, leaking pixels from self/mutual cycles.
- Normal host elements outside ClipPath geometry retain the existing behavior: paint normally when their clip effect is unavailable. This distinction prevents the cycle fix from suppressing unrelated host geometry.
- Commit: `b108707363573e66929e543c6e6d072c53421a10`.
- **Status:** source fix committed; local focused tests pending; no PASS claimed. CI ignored.
- **Next:** verify transformed ClipPath rendering, self/mutual resource cycles, mixed child/resource cycles, and sibling reuse after a cycle.


## DEV-782 — Preserve fractional ClipPath edge coverage (2026-12-25)

- ClipPath geometry now uses the shared 4×4 subpixel coverage rasterizer instead of binary pixel-center membership. This restores partial alpha at fractional clip boundaries and aligns clip geometry with normal SVG paint coverage.
- Removed the obsolete center-only rasterizer. Updated the prior subpixel-boundary test to assert quarter/three-quarter AA coverage on the common sample grid.
- Existing test files only; no new test file.
- Commits: `b04bb4f03634eb03ba237022c5e424a644f0e08e`, `c361a04640330de7720297823eb8989ef3cf2d87`, `e7496da2855a7b93925613343c3ed9f710dfdc6a`.
- **Status:** implementation and tests committed; local Go test execution pending; no PASS claim. CI ignored.
- **Next:** validate fractional ClipPath edges, pixel-center edge coverage, and transformed/nested clip regressions.


## DEV-781 — Honor explicit CSS inherit for non-inherited clip-path (2026-12-25)

- Explicit `clip-path: inherit` was incorrectly grouped with `initial` and `unset` in `styleProperty`, returning none without consulting the parent.
- Narrowed that early-return condition to `initial` and `unset`. The general CSS-wide inherit resolver now walks the parent chain; default clip-path inheritance remains disabled.
- Existing direct-parent and nested-SVG inheritance tests retained; no new test file.
- Commit: `e8945455c0a700340bf7472aa8fadac3a244351a`.
- **Status:** production fix committed; focused local test execution pending; no pass claimed. CI ignored.
- **Next:** run direct-parent, nested-SVG explicit-inherit, unset, and CSS cascade regressions.


## DEV-780 — Exercise ClipPath scope rollback on a real descendant failure (2026-12-25)

- The prior fixture contained only a valid SVG `g` with a valid `rect`. Since groups are accepted ClipPath geometry and the child is supported, nil was the correct renderer result; the fixture did not induce a failure.
- Retained the valid rect and appended an unsupported SVG `text` descendant. This forces an error after partial temporary-mask painting and meaningfully checks clip/use reference-stack restoration, temporary pixel-budget release, and unchanged destination.
- Production code unchanged; no new test file.
- Commit: `b98b98f0887b2dcbfe56949d2851218e71e16024`.
- **Status:** fixture correction committed; focused local test execution pending; no pass claimed. CI ignored.
- **Next:** run focused rollback and adjacent unsupported ClipPath descendant tests.


## DEV-779 — Correct explicit transform-origin comparison for offset viewBox (2026-12-25)

- The explicit comparison in `TestClipPathDefaultTransformBoxUsesNonzeroViewBoxOrigin` used `transform-origin:0 0`. CSS lengths are offsets from the reference-box top-left, so with viewBox origin `(-10,5)`, this pivot is `(-10,5)`, not global `(0,0)`.
- Corrected the explicit equivalent to `transform-origin:10px -5px`, which resolves to global user-space `(0,0)`; retained the expected `translate(55px,-5px) rotate(90deg)` matrix. Production implementation unchanged.
- No new test file.
- Commit: `744fe91e94afabd519417186e08750228fafef6e`.
- **Status:** fixture math corrected; local focused test execution pending; no pass claimed. CI ignored.
- **Next:** run focused and neighboring transform-origin equivalence tests.


## DEV-778 — Verify mixed-sign shear clip failure against sampling fix (2026-12-25)

- The reported opaque green sibling (expected alpha 143 / 9⁄16) matches the previously identified fixed-sample-count defect.
- Existing main commit `5711b1c987c0c8978370c10f98178325c5e30f54` already fixes this: `rasterizeFloatPaintWithSamples` honors its `samples` parameter. Current `paint.go` confirms the clip center-sampling path passes 1 and normal paint passes 4.
- No duplicate production change or test expectation change is justified from this failure report alone.
- **Status:** current-main source audit complete; local focused execution unavailable; test result remains unverified against the current source. CI ignored.
- **Next:** rerun the focused test after synchronizing the latest main checkout and clearing stale build artifacts; if reproducible, inspect exact source revision and transformed sibling coverage.


## DEV-777 — Correct partial filter-surface intersection assertion (2026-12-25)

- The test surface bounds are `[3,8) × [4,7)`; clip rectangle `[1,5) × [5,9)` intersects it as `[3,5) × [5,7)`. Thus pixel (3,6) must be retained; the old test predicate incorrectly allowed only y=5.
- Updated the existing test predicate to cover both rows and both columns in the intersection. The production `clipFilterSurface` implementation was left unchanged.
- No additional test files.
- Commit: `f9390aebd69422122e12a9906fb96b409b41bf68`.

## DEV-784 — Align filter raster compositor test calls with the current signature (2026-12-25)

- **Reported compiler error:** `background_test.go:18734:157` passed an untyped `false` where the compositor now expects `*backgroundContext`. The current argument order is `..., float64, func(float64,float64) bool, bool, *backgroundContext, ...bool`.
- **Correction:** the four stale direct call sites were updated: three in `filter_test.go` and one in `background_test.go`. They now pass `nil` for the absent background frame followed by the explicit `false` backdrop-replacement option. No expected pixels or production behavior changed.
- **Commits:** `06e54683025af6af989c78cb8016b2851af20dc9` (`filter_test.go`), `bb4c7a3ce3dbae3a6dd00e812fe011b45f44f1eb` (`background_test.go`), `4ad288a6ed5fd90e17d54a797211e6116046cf60` (development log).
- **Test organization:** reused existing compositor tests; no new test file.
- **Status:** all four source call sites statically matched to the current signature; local Go compile/test execution remains pending. This is not marked PASS. CI ignored.
- **Next:** run `go test ./... -json -timeout=300s` against the latest `main`; fix the first current-source compiler/test failure, then continue the pending ClipPath protocol regressions from DEV-783.


## DEV-785 — Cover SVG 2 CSS transform on ClipPath resources (2026-12-25)

- Added a grouped regression to the existing `clip_test.go`; no new test file.
- The test compares a ClipPath translated through the legacy `transform` presentation attribute with the equivalent SVG 2 CSS `transform` declaration, then checks representative interior and exterior pixels.
- **Scope:** conformance coverage only; no production implementation changed. The renderer already routes ClipPath resource transforms through the shared computed transform resolver, so this test guards that integration against future regressions.
- Commit: `58835bd504aaeab90ea94671f5d549505b7a70ff`.
- **Status:** regression committed; local focused execution pending; no PASS claimed. CI ignored.
- **Next:** run `go test -count=1 -run '^TestClipPathCSSTransformMatchesTransformAttribute$' -v -timeout=60s .`; if it passes, extend to stylesheet cascade, CSS-wide keywords, and transform-origin/transform-box interactions on ClipPath resources.


## DEV-786 — Preserve ClipPath geometry when a resource edge is invalid (2026-12-25)

- **Reported regressions:** `TestUseCircularClipPathReferencesAreIgnored` failed for self and mutual resource cycles because the renderer returned before painting the current ClipPath geometry. `TestUseClipPathRejectsIndirectUseReferences` surfaced an error instead of ignoring the invalid ClipPath resource.
- **Implementation:** cyclic resource-level `clip-path` chains now suppress only the repeated resource edge while retaining the current ClipPath's child silhouette. An indirect `<use>` child makes that ClipPath unavailable; the referencing graphics element is rendered without that clipping effect rather than failing the whole document.
- **Test organization:** reused the existing `use_test.go` regressions; no new test file.
- **Commits:** `436c0a62f4de1ce64691ab048ea9df59a426cc43` (behavior); `395f4f599dfae78d276cfaf7aadf7a79b6818ff0` (cycle semantics comment).
- **Validation:** changes are matched to the three reported expectations by source inspection. Local Go execution is unavailable in this session; no PASS claimed. CI ignored.
- **Next:** run the three focused tests, then `go test ./... -json -timeout=300s`. Continue with any newly exposed failures; specifically inspect all ClipPath resource cycles involving `<use>`, CSS-resolved URLs, and nested resource intersections.


## DEV-787 — Preserve the non-cyclic prefix of mutual ClipPath chains (2026-12-25)

- **Follow-up correction to DEV-786:** a mutual chain A -> B -> A must retain B's geometry (the last non-repeated resource) and intersect it with A. Skipping A's entire resource-level edge would incorrectly retain only A's wider geometry.
- **Implementation:** preflight now treats a detected cycle as a traversal boundary, not a reason to discard the resource. Raster traversal follows each non-repeated resource edge; when renderNode reaches the repeated edge, it ignores only that edge and renders the current element's geometry. The same guard now applies when a direct geometry child's use target closes the cycle.
- **Regression target:** existing TestUseCircularClipPathReferencesAreIgnored expects the self-cycle to retain its own 10-unit geometry and the mutual cycle to retain the 4-unit nested geometry. Existing tests are reused.
- **Commits:** 1f3cb6343d91354c7515f062bc35cccfcb6e8fe1 and 05db0bdf36e93489acb63ac66f847eda47460a43.
- **Validation:** source control flow now preserves the non-cyclic prefix and stops at the repeated edge. No local Go test execution available; no PASS claimed. CI ignored.
- **Next:** run go test -count=1 -run '^(TestUseCircularClipPathReferencesAreIgnored|TestUseClipPathRejectsIndirectUseReferences)$' -v -parallel=1 -timeout=60s ., then rerun the full suite.


## DEV-788 — Make ClipPath cycle and invalid-use fallbacks explicit (2026-12-25)

- **Repeat failures:** the same three user-reported regressions remained after DEV-786/787, showing that the generic renderNode cycle guard was not reliably handling the aggregate resource-intersection path and the later raster loop still contained an unconditional indirect-use error.
- **Implementation:** before creating the synthetic aggregate intersection, resolve the resource-level clip URL and compare it directly with the active ClipPath reference stack. Omit only an edge whose target is already active. Thus A -> A keeps A's own child geometry; A -> B -> A keeps B's geometry and omits only B -> A. Also make the raster child loop return the host element's normal content when it encounters an indirect <use>, matching the invalid-resource fallback even if earlier prevalidation did not catch it.
- **Tests:** reuses TestUseCircularClipPathReferencesAreIgnored and TestUseClipPathRejectsIndirectUseReferences in use_test.go; no new test file.
- **Commit:** e42cd6c6089635369e4a8395a75d5a3e24948165.
- **Validation:** source paths updated; focused Go tests and full suite have not been run in this environment. No PASS claimed. CI ignored.
- **Next:** run the two focused tests first. If pixels remain transparent, instrument the active ClipPath stack and the aggregate mask bounds in the local test process; do not expand to unrelated failures until these regressions are resolved.


## DEV-789 — Restrict CSS geometry properties to SVG 2 and align wide-gamut gradient output (2026-12-25)

- **Reported regressions:** SVG 1.1 `line` CSS geometry declarations (`x2`/`y2`) were incorrectly accepted; a Display-P3 gradient stop rendered differently from its equivalent mapped sRGB stop.
- **SVG version correction:** `svgGeometryCSSPropertyApplies` now rejects CSS geometry properties for SVG 1.1 nodes. XML geometry attributes continue through the independent presentation-attribute path. SVG 2 geometry-property behavior remains unchanged.
- **Gradient color correction:** after wide-gamut conversion and sRGB gamut mapping, quantize mapped RGB channels to the renderer's 8-bit sRGB output precision before stop opacity and interpolation. This aligns the high-precision gradient-stop path with ordinary paint parsing and the actual compositing surface.
- **Tests:** reuse `TestSVG11GeometryAttributesDoNotUseSVG2CSSGeometryProperties` and `TestSVGWideGamutGradientStopMapsBeforeOpacityAndInterpolation`; no new test files.
- **Validation:** source changes committed. Local Go test execution is unavailable in this session; no PASS claimed. CI ignored.
- **Next:** run the two focused tests, then `go test ./... -json -timeout=300s` and address the next reported failure cluster.


## DEV-790 — Use canonical sRGB paint mapping for wide-gamut gradient stops (2026-12-25)

- **Regression:** `TestSVGWideGamutGradientStopMapsBeforeOpacityAndInterpolation` still reports a mismatch after the initial float-channel quantization change.
- **Root cause refinement:** the precise gradient-stop parser and ordinary paint parser perform separate wide-gamut conversion/rounding. Rounding the float conversion independently is not guaranteed to match the canonical paint conversion byte-for-byte.
- **Correction:** for non-sRGB CSS `color()` gradient stop values, resolve the stop through `parsePaintColor` and use its canonical 8-bit sRGB channels in the precise stop record. Stop opacity is still applied afterward, and interpolation still operates on normalized channel values.
- **Validation:** not run locally; no PASS claimed. CI ignored.
- **Version-gate note:** remote `engine.go` at `main` contains the SVG 1.1 early-return guard added in DEV-789. The reported direct helper failure at `svg2image_test.go:3151` is incompatible with that source and indicates the test runner has not executed the current `main` revision. Confirm local `HEAD` before diagnosing that failure further.


## DEV-791 — Preserve fractional gradient precision while reconciling paint gamut mapping (2026-12-25)

- **Regression found during follow-up review:** DEV-789 quantized every wide-gamut float channel, conflicting with existing `TestGradientDisplayP3StopPreservesFractionalConversion` and CSS Color 4's need to preserve fractional stop values during interpolation. The initial DEV-790 canonical-byte shortcut also discarded alpha/fractional precision unconditionally.
- **Correction:** restore unquantized wide-gamut conversion in `parseCSSColorFunctionFloat`. In the precise gradient-stop path, retain fractional RGB values when they round to the same sRGB byte as ordinary paint parsing; substitute the canonical paint byte only for channels where the two conversion paths actually disagree. Preserve the precise parsed alpha in all cases.
- **SVG 1.1 status:** the committed early return remains correct; the user's direct-helper failure cannot occur against the current `main` source and requires a synchronized checkout to diagnose.
- **Validation:** not run locally; no PASS claimed. CI ignored.


## DEV-792 — Correct regression-test failure attribution and compressed SVG fixture viewport (2026-12-25)

- **CSS test harness:** `TestCSSCustomPropertyImportanceInlineAndInvalidWinner` captured the parent test's `*testing.T` in helper closures. Calling `Fatal` inside a subtest therefore invoked `FailNow` on the parent, producing Go's misleading `test executed panic(nil) or runtime.Goexit` message. Pass the active `*testing.T` explicitly through render/baseline/assert helpers so a real render error is reported by the correct subtest.
- **Compressed SVG fixture:** `testSVG` has an intrinsic 2:1 viewport (20×10), but the compressed-stream test sampled pixel (5,5) after rendering to `DefaultOptions`'s 256×256 output. That samples the vertical letterbox, not the red viewport. Render the compressed and reader variants at 20×10 so the assertion checks actual document content.
- **Implementation note:** compressed decoding itself already routes both gzip and zlib through bounded decompression before SVG parsing. This change corrects the regression test's viewport mismatch rather than masking a decoder failure.
- **Validation:** not run locally; no PASS claimed. CI ignored.


## DEV-955 — Pattern depth failure diagnostics

The mixed-use paint-server boundary and cached transitive-depth tests now rerun only a failing fixture with `GO_SVG_PATTERN_DEPTH_DEBUG=1`. This preserves quiet successful runs while capturing the exact dependency traversal, cache summary, and depth-limit decisions needed for the next production fix. No production behavior changed; local Go verification remains pending.


## DEV-956 — Pattern regression fixture calibration

Three reported Pattern failures were traced to invalid or ambiguous regression expectations rather than demonstrated production defects: (1) the CSS transform test compared translations differing by exactly one tile period, so both paint phases were identical; (2) the viewport-origin fixture placed content outside its declared tile and expected painting from a non-zero-origin viewBox where the tile coordinates did not overlap; (3) the href fixture used CSS named color `green` (`#008000`) but asserted a channel value of at least 200. The tests are corrected to use distinguishable tile phases, overlapping content/tile coordinates with explicit sibling cache isolation, and `lime` for bright green. No production behavior changed. Local Go verification is pending.


DEV-956 follow-up: refined the non-zero-origin sibling expectation. With viewBox origin (10,20), the repeating user-space Pattern phase intersects the viewport at user x=15..17 (device x=30); device x=27 and x=33 remain transparent. The test now checks this phase explicitly, distinguishing valid periodic painting from cross-viewport cache leakage. Test-only adjustment; production code unchanged.


## DEV-973 — Pattern 坐标映射回归复核与运行时观测（2026-12-25）

- **最新反馈**：用户全量测试失败 1519 项；最近三项仍为 `TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder`、`TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement`、`TestPatternPercentagesResolveBeforeAncestorViewportTransform`。
- **与既有工作关系**：前两项正是 DEV-972 的验收用例；DEV-972 已将 PatternTransform 从内容栅格映射中剥离，只保留在采样/放置矩阵中，但当前反馈说明该修复尚未获得用户本地验证，不能据此判定已解决。第三项属于 DEV-971 未解决的动态 viewport 百分比问题。
- **本轮源码复核**：
  - `contentTransformForTile` 的内容映射当前使用 `inverse(tileUnits) * contentUnits`，不再将 `patternTransform` 混入内容栅格；
  - `sampleWithContext` 的采样路径使用 `objectBox * patternTransform`（或 userSpaceOnUse 下直接使用 patternTransform），之后再与目标 CTM 组合；
  - 动态百分比在采样阶段读取当前 budget viewport，并由 contextual cache key 区分 viewport origin/extent。
- **当前判断**：这三条静态路径本身仍不能解释“全部采样透明”及“只缺失特定像素”的运行结果。尤其不能继续重复修改 DEV-972 的矩阵乘法方向，也不能通过增加固定像素偏移掩盖问题。需先确认用户运行的 main HEAD，并在运行时采集 Pattern 的 resolved x/y/w/h、bounds、target matrix、tileUnits/contentUnits、content raster transform、tile bounds、inverse-mapped sample 坐标和最终 px/py。
- **本轮改动**：仅更新开发计划与状态，不改生产逻辑、不调整既有测试期望；避免在没有运行时证据时制造第三次坐标补偿回归。
- **验证**：GitHub 远程文件接口不能执行 Go；未运行 gofmt、编译或测试；不标记 PASS；CI 忽略。
- **进度**：失败簇归类 100%；静态调用链复核 75%；运行时根因确认 0%；生产修复 0%；本轮整体 35%。

建议同步到当前 main 后执行：

```sh
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test -count=1 -run '^(TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder|TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternPercentagesResolveBeforeAncestorViewportTransform)$' -v -parallel=1 -timeout=180s .
```

若三个用例仍失败，请保留完整输出并附 `git rev-parse HEAD`；下一轮将基于实际执行版本加入短期、默认关闭的采样矩阵诊断，再做单点生产修复。


## DEV-974 — 修复 Pattern 内容矩阵重复短声明导致的编译错误（2026-12-25）

- **用户反馈**：包级编译失败，`pattern.go:563:30: no new variables on left side of :=`，失败用例数为 0（测试尚未进入执行阶段）。
- **根因**：`contentTransformForTile` 中 `contentInTile` 与 `transformErr` 已在前文声明，后续调用 `multiplyFiniteMatrices` 时再次使用短变量声明 `:=`，不符合 Go 变量声明规则。
- **修复**：将该处 `contentInTile, transformErr := ...` 改为 `contentInTile, transformErr = ...`。只修复编译语法，不改变矩阵乘法顺序、PatternTransform 职责边界或运行时坐标语义。
- **提交**：`99ed788faa0363e5252948a8fd489e0b01c59c62`。
- **验证**：远程 GitHub 文件编辑接口无法执行 gofmt、编译或 Go 测试；不标记 PASS；CI 忽略。
- **进度**：编译错误源码修复 100%；本地编译验证 0%；三个 Pattern 回归用例验证 0%；DEV-974 整体 50%。

建议执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go
go test -count=1 -run '^(TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder|TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternPercentagesResolveBeforeAncestorViewportTransform)$' -v -parallel=1 -timeout=180s .
```


## DEV-975 — 消除 Pattern 内容映射处的重复短声明歧义（2026-12-25）

- **反馈复核**：用户再次报告 pattern.go:563:30: no new variables on left side of :=。读取当前远程 main 后确认，该行实际已经是普通赋值 =，与报错中的旧源码不一致。
- **防御性调整**：将内容矩阵计算拆分为 mappedContent, mapErr := multiplyFiniteMatrices(...)、错误检查、再赋值 contentInTile = mappedContent。该位置不再复用已声明的 transformErr。
- **边界**：这是编译错误防御性重构，不改变矩阵乘法顺序或坐标语义；用户本地若仍编译旧工作区，仍需同步最新 main。
- **提交**：50050b93a55c7ef13a87c06c6b9eabf6e6cd3d3a
- **验证**：远程文件接口无法执行 Go 编译或测试；不标记 PASS；CI 忽略。
- **进度**：源码防御性调整 100%；用户环境同步确认 0%；本地编译与 Pattern 回归验证 0%；DEV-975 整体 40%。

建议执行：

```sh
git fetch origin
git switch main
git reset --hard origin/main
git rev-parse HEAD
grep -n -A5 -B2 'mappedContent, mapErr' pattern.go
go test -count=1 -run '^(TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder|TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternPercentagesResolveBeforeAncestorViewportTransform)$' -v -parallel=1 -timeout=180s .
```


## DEV-976 — 增加按 Pattern ID 与设备像素筛选的坐标诊断（2026-12-25）

- **背景**：DEV-972 的 objectBoundingBox 内容映射修复仍缺少用户环境的回归结果；DEV-971 的动态 viewport 百分比也仍有像素缺失。静态矩阵审查不足以判断透明样本发生在 tile 构建、反向坐标映射还是采样索引阶段。
- **实现**：在 pattern.go 增加默认关闭的诊断开关。设置 GO_SVG_PATTERN_TRACE_ID 为 Pattern 的 id，可输出 contextual tile 构建时的原始/解析坐标、活动 viewport、target bounds/CTM、raster scale、tile bounds、content transform 与 patternTransform；再设置 GO_SVG_PATTERN_TRACE_POINT 为设备像素 x,y，可只输出该像素的 local/base/inverse 矩阵、反向映射坐标、phase、tile 坐标、采样比例、像素索引及 tile 像素颜色。
- **安全边界**：默认不输出；仅精确匹配指定 Pattern ID 才记录构建信息；像素采样日志还要求精确指定整数像素坐标。没有改变渲染矩阵或像素结果。
- **提交**：e490f66a923e55e673c7044ef8181c1c31df5d61（诊断实现）；c780aa30b2a9ba8f01065c7d51d4712a6f422640（日志格式修正）。
- **验证**：远程接口不能运行 gofmt、编译或测试；需本地执行定向用例并启用 trace；不标记 PASS；CI 忽略。
- **进度**：诊断代码 100%；本地编译/格式化验证 0%；三个回归用例诊断 0%；DEV-976 整体 45%。

建议本地同步 main 后，先对前两个 fixture 的 Pattern ID p 采样：

```powershell
$env:GO_SVG_PATTERN_TRACE_ID = 'p'
$env:GO_SVG_PATTERN_TRACE_POINT = '6,2'
go test -count=1 -run '^TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder$' -v -parallel=1 -timeout=180s .
Remove-Item Env:GO_SVG_PATTERN_TRACE_POINT
$env:GO_SVG_PATTERN_TRACE_POINT = '2,2'
go test -count=1 -run '^TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement$' -v -parallel=1 -timeout=180s .
Remove-Item Env:GO_SVG_PATTERN_TRACE_ID,Env:GO_SVG_PATTERN_TRACE_POINT
```

第三个测试请用 GO_SVG_PATTERN_TRACE_ID=p 与 GO_SVG_PATTERN_TRACE_POINT=20,8 单独运行，以观察动态 viewport 下解析的百分比和采样坐标。


## DEV-977 — 补齐动态 viewport 早退路径的 Pattern 诊断（2026-12-25）

- **复核发现**：三个失败用例中的 Pattern ID 均为 `p`，先前诊断开关使用的 ID 正确。此前 `sampleWithContext` 只有在动态百分比解析成功、矩阵构建及 tile 采样流程走到后段时才输出 sample 日志；若在解析/尺寸校验阶段提前返回，日志会缺失，无法区分 viewport 值错误、百分比解析失败与后续 tile 构建失败。
- **实现**：将指定像素的 trace 匹配提前到动态 viewport 解析之前；输出活动 viewport 尺寸/原点、context-paint viewport 是否覆盖、原始百分比属性、解析结果及有效标志；对缺失 budget、坐标/尺寸校验失败、栅格尺寸超限分别记录原因。修正日志换行转义。
- **边界**：仅在 `GO_SVG_PATTERN_TRACE_ID` 与 `GO_SVG_PATTERN_TRACE_POINT` 同时匹配时输出；不改变任何渲染计算和失败处理。
- **提交**：`0051a37b0de84825f98e0920cb460d37b8003d99`（诊断）；`d8c1300a6da48b45e83293d49aa3f3617b76495f`（日志转义修正）。
- **验证**：远程 GitHub 文件接口不能运行 gofmt、编译或 Go 测试；本地验证待执行；不标记 PASS；CI 忽略。
- **进度**：早退诊断代码 100%；本地格式/编译验证 0%；三个失败用例的运行时根因确认 0%；DEV-977 整体 45%。

建议本地同步后分别运行三个失败用例，并保留标准错误输出；当前 trace 会额外显示动态百分比解析是否成功，便于区分“解析失败”与“解析成功但后续采样错位”。


## DEV-978 — Make Pattern sample tracing discoverable without output-pixel coordinate assumptions (2026-12-25)

- Repeated reports for the three Pattern transform/viewport regressions still contained only test assertion summaries, not the requested trace. The prior point filter compared caller sample coordinates directly with test output-pixel coordinates, which are not guaranteed to be the same coordinate space and could silently suppress all useful traces.
- Changed an empty `GO_SVG_PATTERN_TRACE_POINT` to mean “trace every sample for the selected `GO_SVG_PATTERN_TRACE_ID`”. An explicit `x,y` filter remains supported.
- Diagnostic-only change; no rendering behavior changed.
- Commit: `95e8ec252f0399d58930194ad0ba2cddd7ca5ee6`.
- Go formatting, compilation, and tests have not been run in this environment. No PASS claimed; CI ignored.


## DEV-991 — Pattern tile-local phase trace and protocol decision gate (2026-12-25)

- **Scope:** continue the active DEV-955/DEV-956 investigation; do not reopen the completed reference-depth work or change unrelated modules.
- **Current failing cluster carried forward from the latest local report:** `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip`, `TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox`, and `TestPatternPercentagesResolveBeforeAncestorViewportTransform`. The full-suite failure count is historical input only and is not treated as a current baseline.
- **Source audit:** `sampleWithContext` resolves dynamic percentages from the active viewport and reduces the resolved tile origin to a canonical phase before sampling. `contentTransformForTile` separately maps Pattern child coordinates into the tile raster; its `userSpaceOnUse/userSpaceOnUse` path applies a pixel offset of `-x/-y`. These are distinct coordinate transformations and must be compared as one mapping chain, not independently removed.
- **Evidence gap:** the existing `GO_SVG_PATTERN_TRACE_ID` trace is sufficient to capture resolve/build/sample matrices and tile pixels. The previous suggested commands included point filters; for this round omit `GO_SVG_PATTERN_TRACE_POINT` so no sample is accidentally filtered out. No production change is justified until the complete trace establishes whether the mismatch is in viewport resolution, child-to-tile rasterization, inverse sampling/phase, or nested viewport clipping.
- **Required local runs (PowerShell):**
  ```powershell
  $env:GO_SVG_PATTERN_TRACE_ID='p'
  Remove-Item Env:GO_SVG_PATTERN_TRACE_POINT -ErrorAction SilentlyContinue
  go test -count=1 -run '^TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip$' -v -parallel=1 -timeout=180s .
  go test -count=1 -run '^TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox$' -v -parallel=1 -timeout=180s .
  go test -count=1 -run '^TestPatternPercentagesResolveBeforeAncestorViewportTransform$' -v -parallel=1 -timeout=180s .
  Remove-Item Env:GO_SVG_PATTERN_TRACE_ID
  ```
- **Acceptance:** first prove each failed sample's resolved viewport, tile origin/size, child transform, raster coverage, inverse matrix, canonical phase, sampled pixel and active clip. Then fix the shared mapping path and add/adjust grouped regression cases in `pattern_test.go`; include nonzero positive/negative origins, percentages under nested viewBox, skew/ancestor transforms, and a no-transform control. Re-run the three focused tests before broader validation.
- **Progress:** source-path inventory 100%; runtime trace acquisition 0%; normative coordinate decision 0%; root cause 0%; production fix 0%; focused Go verification 0%; reference-renderer comparison 0%. No test is marked PASS. GitHub Actions/CI is ignored by instruction.
- **Branch:** main. **Next action:** obtain the unfiltered trace from the exact local checkout; report `git rev-parse HEAD` with the trace so stale-source output is not mistaken for current evidence.


## DEV-992 — Pattern content mapping and viewport/clip trace instrumentation (2026-12-25)

- Added opt-in trace output in `pattern.go`, gated by the existing `GO_SVG_PATTERN_TRACE_ID`; no default rendering behavior or output changes.
- New `content-map` record exposes the child raster transform, target/bounds, tile raster bounds, user-space content transform, inverse raster transform, and nested paint sample transform. This fills a gap in the previous trace, which showed the child transform but not the paint-server coordinate bridge.
- New `content-viewport` record captures the active viewport dimensions/origin after Pattern content viewport setup, along with Pattern viewBox and clip declaration. New `content-complete` record marks completion after Pattern clip application. These records distinguish viewport-stack selection from tile-child rendering and post-render clipping.
- **No root cause is asserted:** the three target tests still have no current unfiltered runtime trace in the repository conversation. The instrumentation is intended to make that evidence actionable, not to substitute for it.
- **Validation:** static edit review only; Go tests not run in the remote GitHub editing environment. No PASS claimed. CI ignored.
- **Progress:** trace instrumentation 100%; local trace acquisition 0%; SVG coordinate/viewport decision 0%; root cause 0%; functional fix 0%; focused verification 0%. Keep tests grouped in `pattern_test.go`; no new test file.


## DEV-993 — Make Pattern trace records line-oriented and independently parseable (2026-12-25)

- Corrected the three DEV-992 trace format strings (`content-map`, `content-viewport`, `content-complete`) to emit actual newline terminators rather than the two-character literal backslash+n sequence.
- The previous form concatenated records and made automated/manual comparison of matrix and viewport snapshots unnecessarily fragile. This is a diagnostic correctness fix only; it does not alter rendering, sampling, cache keys, or SVG semantics.
- **Validation:** inspected the exact three source lines after the edit; Go formatting, compilation, and tests were not run in this remote editing environment. No PASS claimed. CI ignored.
- **Progress:** trace record framing fix 100%; compile/test confirmation 0%; runtime trace acquisition 0%; coordinate semantics/root cause/functional fix 0%. Continue using the three focused DEV-991 tests and the unfiltered trace.


## DEV-994 — Defer userSpaceOnUse Pattern percentage resolution to the referencing viewport (2026-12-25)

- **Failure cluster:** `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip`, `TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox`, and `TestPatternPercentagesResolveBeforeAncestorViewportTransform` all report fully transparent expected Pattern marks. Their common path is a `userSpaceOnUse` Pattern with percentage x/y/width/height referenced from root and nested SVG viewports.
- **Root cause identified by static control-flow analysis:** `buildPatternTile` parsed all four coordinates immediately using the shared budget viewport while indexing definitions, then returned `nil` if any percentage could not be resolved against that viewport. This happens before per-reference sampling and can discard the Pattern before the existing `sampleWithContext` viewport-aware resolution is reached. The same definition also cannot safely freeze percentage values because it may be referenced from multiple viewports.
- **Production change:** dynamic user-space percentage Patterns now receive finite structural placeholders during definition indexing and skip premature coordinate validation. The existing `sampleWithContext` path resolves all raw coordinates against the active referencing viewport, creates the resolved Pattern copy, and only then calls `contextualTile`. Non-dynamic Patterns retain their previous eager parsing and validation path. This also preserves per-reference viewport behavior for a shared Pattern definition.
- **Regression coverage:** the three reported integration tests already reside together in `pattern_test.go`; no extra test file was created. Their expected coverage is retained.
- **Validation:** static source review only. Go tests were not run in the remote GitHub editing environment; no PASS claimed. The supplied full-suite result remains failing at 1472 cases. CI ignored.
- **Progress:** failure-cluster analysis 100%; premature-resolution fix committed 100%; focused Go verification 0%; full-suite verification 0%; additional SVG renderer comparison 0%.


## DEV-995 — Trace shared Pattern tile mapping for skewed nested-viewport failures (2026-12-25)

- **Scope correction:** the reported `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip` uses fixed numeric Pattern coordinates; it is not covered by DEV-994's dynamic-percentage deferral. The two other reported tests exercise dynamic `userSpaceOnUse` percentages.
- **Diagnostic gap:** DEV-992 traces contextual tile construction, but the skewed test can use the shared pre-rasterized tile path. Without tracing that path, its content mapping, phase normalization, and definition-time viewport cannot be compared with the later sample transform.
- **Instrumentation:** added opt-in `static-content-map` and `static-content-complete` records under the existing `GO_SVG_PATTERN_TRACE_ID` gate. The map record captures coordinate units, raw/resolved tile coordinates, canonical phase, definition-time viewport and origin, tile bounds, content transform, and viewBox. The completion record confirms the shared tile render/clip stage completed.
- **No rendering semantics changed.** The trace is intended to distinguish an empty shared tile from a non-empty tile sampled at an incorrect phase or clipped later by the nested SVG viewport.
- **Validation:** source inspection only; Go tests were not run here. CI ignored.
- **Progress:** trace instrumentation 100%; runtime trace collection 0%; root-cause confirmation 0%; functional correction 0%; focused tests 0%.


## DEV-996 — Expose contextual Pattern rejection and build-failure stages (2026-12-25)

- **Input status:** the latest user report repeats the same three failing tests and 1472 full-suite failures, but does not include the requested `GO_SVG_PATTERN_TRACE_ID=p` output. Therefore the DEV-995 shared-tile runtime branch and DEV-994 percentage-resolution runtime behavior remain unobserved.
- **Static review:** confirmed nested SVG rendering scopes the shared budget viewport around descendant painting via `pushViewport` in `renderNodeContent`. Dynamic Pattern percentages are resolved in `sampleWithContext` from that active viewport before `contextualTile` is called. This supports the intended deferred-resolution architecture but does not prove why the observed pixels remain transparent.
- **Diagnostic change:** added `contextual-rejected` for invalid contextual tile preconditions and `contextual-build-failed` for a failed tile build, including the active viewport, resolved tile coordinates, bounds, target transform, tile bounds, and failure generation. This distinguishes early context rejection from a child-render/cache build failure; successful builds continue to emit the existing `content-map` / `content-complete` records.
- **No rendering semantics changed.**
- **Validation:** static source review only; no Go tests run in this remote editing environment. CI ignored.
- **Progress:** failure stage instrumentation 100%; runtime trace acquisition 0%; root-cause confirmation 0%; functional correction 0%; focused test verification 0%.


## DEV-997 — Rasterize userSpaceOnUse Pattern content in the referencing viewport (2026-12-25)

- **Static candidate (not yet runtime-confirmed):** a Pattern with `patternUnits=userSpaceOnUse`, `patternContentUnits=userSpaceOnUse`, and no `viewBox` was classified as a shared static tile. `buildPatternTile` therefore rasterized its children while definitions were indexed, before the eventual nested SVG viewport (including a non-zero viewBox origin) was active. The renderer resolves child geometry against the active viewport origin, so the shared raster could permanently bake in the wrong coordinate frame. This is a plausible contributor to viewport-sensitive content, but does not yet prove the fixed-coordinate skewed failure: the contextual and shared paths still use the same child-to-tile mapping formula. Runtime trace or focused test output is required before calling this the confirmed root cause.
- **Functional correction:** classify this case as contextual. The tile is now built at paint time under the actual referencing viewport, with its viewport frame participating in the contextual cache key. Patterns with an explicit `viewBox` retain their independent content coordinate system; dynamic percentages, mixed coordinate modes, objectBoundingBox, backdrop filters, and context paints retain their existing contextual paths.
- **Diagnostics:** corrected the DEV-996 key-failure record so it does not reference tile bounds before they exist; added a distinct post-`getOrBuild` failure record with the now-known tile bounds and failure error. Corrected the invalid-context trace argument list and newline framing.
- **Validation:** static source inspection only. Go tests were not run in this remote editing environment. The existing `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip` is the direct regression test; percentage tests remain unverified pending execution. CI ignored.
- **Progress:** static candidate identified 100%; root cause runtime confirmation 0%; contextualization change committed 100%; focused runtime verification 0%; full-suite verification 0%.




## DEV-998 — Report rendered Pattern tile coverage (2026-12-25)
- **Input status:** the latest user report repeats the same three failing tests and 1472 full-suite failures. It does not include `git rev-parse HEAD`, the focused test command, or any `[pattern-trace]` output; it therefore cannot establish whether the DEV-997 code was tested or which rendering stage fails.
- **Static review:** dynamic percentage resolution reads the active viewport pushed by nested `<svg>` traversal. The resulting values are copied into the sampled Pattern before contextual tile construction. The three failing fixtures exercise two different paths: fixed numeric tile coordinates (skewed viewport test) and deferred percentage coordinates (the other two tests). They should not be treated as one confirmed root cause.
- **Diagnostic improvement:** `content-complete` now reports the number of non-transparent tile pixels and their aggregate alpha bounds. Combined with the existing `build`, `content-viewport`, and `sample` records, this separates an empty rendered tile from a sampling/phase mismatch.
- **Rendering semantics unchanged.**
- **Validation:** static source review only; Go tests not run in this remote editing environment. CI ignored.
- **Progress:** tile-coverage instrumentation committed 100%; runtime evidence 0%; root-cause confirmation 0%; functional verification 0%.


## DEV-999 — Define Pattern tile bounds before diagnostic use (2026-12-25)
- **Reported blocker:** package compilation fails in `svgPattern.contextualTile` with `undefined: tileBounds` at the contextual-key diagnostic path.
- **Fix:** calculate and validate `tileBounds` immediately after the rasterized Pattern copy is prepared, before cache-key generation and its failure trace. The key-failure diagnostic now includes the already-defined bounds. This also keeps invalid tile dimensions rejected before cache-key work.
- **Validation:** fetched the updated source and inspected declaration/use ordering. Go compilation/tests were not executable in this remote GitHub editing workflow; do not treat this as a verified build. CI ignored.


## DEV-1000 — Keep fixed user-space Pattern content pre-rasterizable (2026-12-25)
- **Reported regressions:** ancestor-inherited nested Pattern stroke references render transparent in two cases; `TestPatternTilesShareTemporarySurfaceBudget` reports zero reserved pixels instead of 1024.
- **Root-cause candidate confirmed by source:** DEV-997's `contextualUserSpaceContent` classified every Pattern with `patternUnits=userSpaceOnUse`, `patternContentUnits=userSpaceOnUse`, and no viewBox as contextual, even when its tile and child geometry are fixed numeric coordinates. This bypasses definition-time tile allocation and changes nested paint-server composition to runtime contextual rendering. It directly explains the 0-pixel reservation regression and is a plausible common cause for the inherited nested-stroke failures.
- **Change:** removed the blanket condition. Fixed user-space content can use the shared pre-rasterized tile again. Existing contextual paths remain for dynamic viewport percentages, objectBoundingBox, mixed units, backdrop-reading filters, and context-paint content.
- **Validation:** source-level inspection only; Go tests not run in this remote editing environment. This is a targeted regression fix, not a claim that the three user-reported failures are verified resolved. CI ignored.
