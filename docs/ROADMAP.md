# SVG 协议覆盖开发计划

> 主线：直接在 `main` 开发；以可追溯的规范条款矩阵、可重复的回归测试和独立渲染对照作为完成依据。不得用测试数量、代码行数或未经验证的实现声明 100% 覆盖。

## 验收口径

- 基线：SVG 1.1 Full 与 SVG 2 中适用于静态 SVG 文档的规范条款；逐项记录条款、实现入口、测试位置、状态及证据。
- 状态定义：`未开始`、`进行中`、`待 CI`、`已验证`、`不适用/明确不支持`。只有实现、正反向测试、边界/错误处理、CI 和规范对照均通过才可标记“已验证”。
- 100% 目标必须同时报告“规范条款覆盖率”和“已验证覆盖率”；不把动画、脚本、外部资源安全策略等未实现能力伪装成已覆盖。
- 同一模块的测试优先合并到现有 `*_test.go` 文件；只有测试域或依赖明显独立时才新增文件。
- 每个里程碑记录提交 SHA、精确 HEAD 的 CI 状态及失败修复；CI 未完成时保持“待 CI”。

## 开发阶段与当前状态

| 阶段 | 范围 | 完成标准 | 状态 |
|---|---|---|---|
| P0 | 基线与 CI | 固定 main HEAD；Go test、vet、Actions 全绿；失败逐项修复 | **进行中 / 未通过**：Run #18672（`50700778515`，HEAD `f23a7a5`）Test FAIL / Vet PASS，3,562 条失败记录。Run #18676（`50702332340`）及 #18677（`50702697391`）均已 cancelled；Run #18678（`50702703504`，HEAD `c0a93bf`）当前 queued，Test 尚未启动。L2506/L2507 仍待精确 HEAD 验证。BackgroundAlpha 失败集中于 Filter invocation allocation/ownership、预算错误传播及 alpha 输出；其他失败簇包括嵌套 feImage/Pattern、ClipPath、Marker、Geometry、Use/Viewport。协议覆盖率冻结。 |
| P1 | Pattern / Paint Server | patternUnits/contentUnits、href/XLink、transform/cascade/origin、opacity、context paint、循环/深度/资源限制及错误处理 | 进行中：L2307–L2317 已有实现与分组回归；transform-box、完整 href/继承边界、独立渲染对照及精确 HEAD CI 仍待闭环。 |
| P2 | Gradient / Paint | linear/radial gradient、spreadMethod、gradientTransform、继承、stop、context-fill/stroke、色彩与透明度 | 进行中：L2321–L2330 覆盖 userSpaceOnUse 单位/百分比、径向半径边界及可选 SVG 1.1/SVG 2 profile；零半径 edition 差异、剩余条款、CI 和独立渲染对照未完成。 |
| P3 | Filter Effects | filter region/units、全部基元与输入输出、颜色空间、边界、资源预算、链式与引用行为 | 持续审计；Run #18672 在最新 SHA 仍复现 BackgroundAlpha 输出 alpha=0、临时像素预算错误未触发、背景快照/嵌套 Pattern 与 feImage 隔离失败。下一步从 `applySVGFilter` 的 primary primitive graph、背景帧 pinning 和 filter invocation ownership 建立最小复现；不以单个 alpha 重采样 helper 视为根因修复。 |
| P4 | Text | text/tspan/textPath、字体度量、基线、锚定、空白、双向/垂直文字、引用与布局边界 | 待全面条款审计；当前明确记录不支持项，不以占位实现计入覆盖。 |
| P5 | Geometry / Transform / Viewport | 基本图形、path 全命令与弧线、嵌套 viewport、viewBox、preserveAspectRatio、百分比/单位、矩阵与数值边界 | 待全面条款审计；L2331 修复了相关测试文件中的重复声明，但尚未获得编译验证。 |
| P6 | Paint / Clip / Mask / Marker | fill/stroke、dash/cap/join、clipPath、mask、marker、opacity、混合与引用 | 待全面条款审计；保留模块化测试归档，避免重复声明及单例文件膨胀。 |
| P7 | DOM / CSS / Resource / Error | XML 解析、CSS 级联/选择器/变量、use、IRI、数据 URI、外部资源策略、错误恢复与安全限制 | 待全面条款审计；明确外部资源与动态运行时限制。 |
| P8 | 规范收口与互操作 | SVG 1.1/2 条款矩阵清零；独立浏览器/渲染器对照；跨平台 CI；公开限制清单 | 未开始。 |

## 本轮执行顺序

1. Run #18327 artifact 已下载并检查：`go test ./...` 在 `filter_test.go` 编译失败，`go vet ./...` 同样被该编译失败阻断。诊断明确列出 Render 要求 `[]byte`、`baseline` 被误吞进注释、`svgFilterRegion`/`svgFilterPrimitiveRegion` 测试调用未跟上新签名。已提交两批兼容修复：`d5c36aa...` 与 `9b4d47b...`。下一步必须为后续精确 HEAD 取得 CI；若未自动触发，先确认 push workflow 状态，不制造无关代码变更。
2. Workflow 已配置 `workflow_dispatch` 且处于 active，但当前连接器只有读取与 retry 工具，没有 workflow-dispatch 写入工具；Run #18298 retry 已被 GitHub 以 HTTP 403 拒绝。Run #18302 仍为 pending 且 Jobs 为空。不要通过无意义代码变更制造重复 run，也不要推测 runner 排队原因。Test/Vet 一旦启动，读取完整日志；若有编译或断言失败，先修复并重新验证。
3. 编译与全套测试通过后，继续 P2 径向渐变 SVG 1.1/SVG 2 零半径与 focal-circle edition 边界，并与独立 SVG 渲染器比较。
4. 随后按规范条款推进 P1 Pattern 与 P3 Filter Effects；同一模块测试继续放入既有测试文件。
5. 只有实现、正反向/边界测试、CI、规范对照及互操作证据全部闭环，才更新条款状态和覆盖率；不得把 pending/cancelled 当作通过。

---


## L2307 — Mixed Pattern coordinate-system regression (2026-12-20)

- Added grouped `filter_test.go` coverage for objectBoundingBox tile placement combined with userSpaceOnUse pattern content, verifying alternating tile colors repeat across the spatial FillPaint field outside the target geometry.
- Commit: `8e45281e9e9c7b6b9788050bd27a8cdaa121568c`. The push workflow lookup returned no run; tests remain unexecuted/unverified. Next: exercise Pattern transform with mixed units, then contextual paint/opacity and exact-head CI.

## L2308 — Pattern CSS transform cascade in filter paint (2026-12-20)

- Added a spatial FillPaint regression where stylesheet CSS `transform` overrides the Pattern's `patternTransform` presentation hint, and verifies the translated repeating tile phase outside target geometry.
- Test commit `9de4a19af36415fea0e57511b067ac47d9380cfa` returned no push Actions run. Test execution remains unverified. Next: contextual paint/opacity, mixed-unit transform combinations and exact-head CI.


## L2309 — Pattern computed CSS transform cascade matrix (2026-12-20)

- Added one grouped regression to existing `pattern_test.go` covering stylesheet-over-presentation precedence, important stylesheet-over-inline precedence, inline-over-normal-stylesheet precedence, CSS `initial`, invalid custom-property substitution, and valid custom-property transforms.
- The assertions sample the tile origin and translated position, so the test exercises the public `Render` path rather than only the transform resolver.
- No new test file. This commit is intentionally a single checkpoint across test and progress documents to avoid producing several competing Actions runs.
- **Status:** authored and committed; exact-HEAD execution is pending. No SVG protocol acceptance percentage is advanced.
- **Next:** obtain exact-HEAD Go Test/Vet results; then cover explicit `inherit` and href-derived Pattern transform behavior, followed by transform-origin/transform-box applicability and mixed-unit filter paint combinations.


## L2310 — Preserve Pattern parent context through href resolution (2026-12-20)

- Updated the resolved Pattern template node to retain the referencing element's original parent pointer. This keeps CSS computed-value inheritance (notably `transform: inherit`) anchored to the real parent chain instead of an artificial detached clone.
- Added two grouped public-render tests in the existing `pattern_test.go`: inherited CSS transform from the original parent, and a derived Pattern's own CSS transform while inheriting tile content/geometry from its href template.
- **Status:** implementation and regressions committed; exact-HEAD CI execution pending. This is not yet counted as verified protocol coverage.
- **Next:** inspect exact-HEAD CI. If green, continue CSS transform-origin/transform-box applicability and mixed-unit transform combinations; if red, fix the failing path before adding scope.


## L2311 — Pattern transform-origin reference box (2026-12-20)

- CSS Transforms Level 1 explicitly includes SVG paint servers among transformable elements and specifies that a Pattern has no own bounding box; percentage `transform-origin` resolves against the referencing graphics element's reference box.
- Updated Pattern sampling to resolve the origin against the target bounds already passed through the shared paint pipeline, then compose the pivot around the implicit Pattern-units conversion and Pattern transform.
- Added a public-render regression to existing `pattern_test.go` comparing `0 0` with `50% 50%` on a rotated Pattern; no new test file.
- **Status:** implementation and regression committed; exact-HEAD CI pending. `transform-box` keyword-specific reference-box selection remains a separate follow-up and is not claimed complete.


## L2312 — Pattern transform coordinate-space ordering (2026-12-20)

- Corrected Pattern sampling composition: `patternTransform` is applied in the referencing user coordinate system; the `objectBoundingBox` tile-coordinate mapping is composed afterward.
- This prevents a translation in user units from being multiplied by the referencing object's width/height when `patternUnits="objectBoundingBox"`.
- Added `TestPatternTransformObjectBoundingBoxUsesReferencingUserSpace` to existing `pattern_test.go`; no new test file.
- **Status:** code and regression committed; exact-HEAD CI pending. This does not close the broader `transform-box` coverage item.


## L2313 — Correct Pattern transform post-multiplication (2026-12-20)

- Reconciled affine order with SVG 2 Paint Servers: `patternTransform` is post-multiplied to the implicit `objectBoundingBox`-to-user-space conversion. With this renderer's column-vector convention the composition is `objectBox * patternTransform`.
- Corrected the L2312 regression input from a unit translation to 0.125 normalized units for an 8-unit-wide target, which yields the intended one-user-unit displacement.
- Reused the existing Pattern test file. This corrects the prior L2312 implementation/order statement; no coverage percentage is claimed.
- **Status:** committed; exact-HEAD CI pending.


## L2314 — Align objectBoundingBox transform fixture with SVG units (2026-12-20)

- Corrected the L2312 pixel fixture: a normalized Pattern translation of 0.125 on an 8-unit-wide objectBoundingBox maps to one user unit after the implicit bounding-box conversion.
- The implementation's affine order remains `objectBox * patternTransform`, matching SVG 2's post-multiplication wording.
- Test remains grouped in `pattern_test.go`; exact-HEAD CI pending.


## L2315 — Verify normalized Pattern transform regression input (2026-12-20)

- Tightened the L2312 fixture edit to the named test function so its objectBoundingBox translation is explicitly `translate(0.125 0)` (8-unit target width → one user unit).
- This supersedes the earlier L2314 bookkeeping entry, whose broad replacement did not modify the intended test fixture.
- Exact-HEAD CI remains pending.


## L2321 — Resolve font-relative radial-gradient radii (2026-12-20)

- SVG 1.1 §13.2.3 defines radial-gradient `r` as a length; SVG 2 defines `fr` as a length extension. Added font-relative `em`/`ex` resolution for `r` and `fr` when `gradientUnits="userSpaceOnUse"`, using the computed font size and the available x-height (falling back to 0.5em when no x-height is available).
- Added `TestUserSpaceRadialGradientFontRelativeRadii` to the existing `gradient_test.go`; no new test file.
- Added the initial Chapter 13 clause mapping to `docs/SVG11_STATIC_CLAUSE_LEDGER.md`, with SVG 1.1 and SVG 2 radial-focus behavior explicitly separated.
- **Status:** source and regression authored; exact-HEAD CI and independent-renderer comparison pending. No coverage percentage is claimed.
- **Next:** validate the new code on the new main HEAD, then continue SVG 1.1/SVG 2 coordinate grammar and radial geometry boundary audit.


## L2322 — Repair CI test-source syntax in stroke regressions (2026-12-20)

- Run #18167 executed on `cb773d46` and failed before package tests because `stroke_test.go:1024` used invalid Go slice syntax `Pix[3::4]` to attempt a strided slice.
- Replaced the invalid expression with an explicit four-byte RGBA stride loop; the assertion still counts non-transparent alpha bytes.
- **Status:** syntax correction committed; exact-HEAD Test/Vet for the new main revision remains pending.
- **Next:** wait for Run #18168; fix any newly reproduced failure before adding more feature scope.


## L2323 — CI checkpoint after stroke test syntax repair (2026-12-20)

- Rechecked GitHub Actions after L2322. Run #18167 executed against `cb773d4686b03ee8973ac7b8e9e70788aaf85637` and failed in both Test and Vet before package tests because `stroke_test.go:1024` used invalid three-index slice syntax. The failure was a compile-time test-source error, not a renderer assertion.
- L2322 replaced the invalid strided slice with an explicit RGBA alpha-stride loop. The fix is present on `main`.
- Exact current HEAD `4922b29dcace7aa8e19b6ef65d8443340562c0ed` has Run #18169 (`50592091371`), currently `pending` with no jobs reported yet. Therefore the repair is committed but not yet CI-verified; do not mark P0 complete.
- The preceding Run #18168 was cancelled; cancellation is not a passing result. The workflow configuration now has `cancel-in-progress: false` to avoid cancelling main validation runs.
- **Next:** poll Run #18169 until jobs appear and finish; inspect logs on failure. Do not expand Pattern/Gradient feature scope until the exact-HEAD Test/Vet result is known.


## L2324 — Resolve font-relative units for all user-space Gradient coordinates (2026-12-20)

- Extended the existing Gradient length resolver from radial `r`/`fr` to all coordinate attributes: linear `x1/y1/x2/y2` and radial `cx/cy/fx/fy/r/fr`.
- For `gradientUnits="userSpaceOnUse"`, `em` and `ex` now resolve against the computed font metrics of the Gradient definition; existing absolute CSS length and percentage handling remains in the shared coordinate path. `objectBoundingBox` keeps normalized number/percentage behavior.
- Added one grouped regression to the existing `gradient_test.go` covering both linear and radial coordinates; no new test file.
- Commits: implementation `78e5b548`; regression `b4907e1c`. Code/test HEAD `b4907e1` Run #18172 is now cancelled with no jobs; the subsequent `f554c4c` commit only updates this roadmap and has no status checks. The new test is authored but not CI-verified.
- **Next:** obtain exact-HEAD Test/Vet results; then add negative/boundary cases for malformed and negative font-relative lengths, and verify percentage/physical-unit behavior against an independent SVG renderer.


## L2325 — Enforce Gradient coordinate grammar by gradientUnits (2026-12-20)

- Tightened `parseGradientLength`: `userSpaceOnUse` accepts CSS absolute lengths and font-relative em/ex; `objectBoundingBox` accepts only SVG numbers and percentages. Absolute/font-relative dimensions are rejected in object-bounding-box coordinates instead of being accidentally converted by the generic CSS length helper.
- Added grouped tests in the existing `gradient_test.go` for in/cm/mm/pt/pc conversion, normalized numbers and percentages, rejected px/em in objectBoundingBox, malformed dimensions, and x-height fallback.
- Updated GRA-006/GRA-009 ledger mapping. No new test file.
- Commits: parser `b9f8f43d`, tests `eea96722`, clause ledger `7af3c613`; percentage preservation correction `7f6e897f` with regression `a4cd0bdb`.
- **Status:** implementation and regressions committed; exact-HEAD CI remains unverified because recent workflow runs are being cancelled or left queued without a runner.
- **Next:** validate on an executable CI run; then audit percentage reference bases and radial negative/zero boundaries against the normative SVG 1.1/SVG 2 edition split.


## L2326 — Cover Gradient viewport percentage reference bases (2026-12-20)

- Added one grouped regression to the existing `gradient_test.go` for non-square `userSpaceOnUse` viewports: linear X/Y percentages resolve against width/height respectively; radial centers/focal points use their respective axes; radial `r`/`fr` use `sqrt(width²+height²)/sqrt(2)`.
- The same test confirms `objectBoundingBox` percentages remain normalized and are not multiplied by viewport dimensions.
- Commit: `74713d821c63597695f1b045f358947ec574c5ff`. No new test file.
- **Status:** regression authored; exact-HEAD CI is not verified. Run #18182 for the prior HEAD was cancelled and returned no jobs; the new HEAD's run must be checked independently.
- **Next:** investigate the repeated Actions cancellation/runner availability; once executable, run Test and Vet on this exact HEAD. Then compare percentage behavior with an independent renderer and continue radial zero-radius/focal-circle edition-specific cases.


## L2327 — Exercise parsed zero-radius radial-gradient boundaries (2026-12-20)

- Added `TestParsedZeroRadiusRadialGradientBoundary` to the existing `gradient_test.go`, exercising real SVG parsing for `r="0" fr="0"` and `r="0" fr=".1"`.
- The regression checks that a zero-radius/zero-focal-radius gradient paints the final stop (including its alpha), while a positive focal circle larger than the zero end radius produces no paint.
- Commit: `6499811a62c17ba96a3d74a532e1b8160060e5c3`. No new test file.
- **Status:** test authored; execution remains unverified pending an available CI runner. Run #18184 for the preceding main HEAD was pending with no jobs reported.
- **Next:** verify this exact HEAD with Go Test/Vet; then inspect radial-gradient negative/zero behavior and SVG 1.1 versus SVG 2 wording against normative sources. Do not infer conformance from tests alone.


## L2328 — Cover parsed radial radius sign and equal-circle containment (2026-12-20)

- Extended the existing `TestParsedZeroRadiusRadialGradientBoundary` fixture in `gradient_test.go` with three SVG-parsed cases: coincident focal/end circles of equal positive radius; negative outer radius; and negative focal radius.
- Assertions check that coincident equal circles and negative radius inputs do not produce paint. The implementation's existing negative-radius rejection and focal-circle containment branch are exercised without adding another test file.
- Commit: `9aebc32220b42eda7ddb5e48ad6f6fd02e8a8a88`.
- Normative distinction recorded for follow-up: SVG 1.1 Second Edition §13.2.3 defines `r` and treats a negative value as an error; SVG 2 adds `fr` and also defines negative `fr` as an error. Keep SVG 2's focal-circle behavior outside the SVG 1.1 coverage denominator.
- **Status:** regression authored; CI has no executable jobs yet (Run #18187 was pending/no jobs at last check). Do not mark as passed.
- **Next:** verify this test on an executable runner, then audit how invalid negative attributes affect fallback/inheritance and confirm the SVG 1.1 focal-point adjustment versus SVG 2 focal-cone behavior with independent renderers.


## L2329 — Separate SVG 1.1 radial focal-point clipping from SVG 2 focal-circle geometry (2026-12-20)

- Normative re-audit found that the current shared sampler calls `radialGradientFocalCircleParameter` directly for radial gradients. That solver implements SVG 2's outside-cone/untouched-region model; it does not first move an out-of-circle focal point onto the end-circle perimeter as required by SVG 1.1 Second Edition §13.2.3.
- The existing ledger already lists these as separate edition behaviors, but the implementation has no explicit profile/dispatch boundary. Therefore the SVG 1.1 focal-point clause must remain **open**, even though SVG 2 focal-circle tests exist.
- A second edge conflict was identified: the sampler's `r == 0 && fr == 0` fast path returns the final stop color, matching SVG 1.1's zero-radius rule, while SVG 2 §14.2.3.2 says fully overlapping start/end circles produce no gradient. A single unconditional branch cannot claim both behaviors.
- Do not infer a normative edition from whether `fr` is explicitly present: SVG 2 also defines an initial `fr=0`. Before changing behavior, define an explicit renderer compatibility/profile boundary (or clearly scope the package to one edition) and add paired regression cases.
- Official references: W3C SVG 1.1 Second Edition radial-gradient focal-point rule; W3C SVG 2 §14.2.3.2 focal-circle notes.
- **Status:** specification gap identified; no behavior change made pending profile decision. Local `git clone`/test attempt was unavailable because the execution environment could not resolve github.com; GitHub Actions Run #18190 remained pending with no jobs. No Go Test/Vet pass is claimed.
- **Next:** define SVG 1.1 vs SVG 2 compatibility selection, add paired tests in `gradient_test.go`, then run Test/Vet on an executable CI runner.


## L2330 — Implement the first selectable radial-gradient edition boundary (2026-12-20)

- Repository API audit: `svg2image.Options` currently has no SVG edition/profile selector. README explicitly advertises SVG 2 focal-circle `fr` support; the renderer is therefore an SVG 2-capable hybrid, not an exposed SVG 1.1-only mode.
- Normative confirmation: SVG 1.1 Second Edition §13.2.3 requires relocating an out-of-circle focal point to the end-circle perimeter. SVG 2 §14.2.3.2 explicitly records this as a changed rule and permits the focal point/start circle outside the end circle, leaving the exterior of the cone untouched.
- Decision for coverage accounting: keep the SVG 1.1 focal-point clause **open** until the package exposes a selectable compatibility profile and tests both behaviors through the public Render API. Do not silently change the default renderer to SVG 1.1 or infer edition from `fr` presence.
- Implementation scope for the next increment: add an explicit edition enum to `Options` (default remains current SVG 2-compatible behavior for backward compatibility); thread it through render-scoped gradient sampling; implement SVG 1.1 focal-point relocation only in that profile; keep SVG 2 focal-circle/cone behavior unchanged. Reject unknown profile values explicitly.
- Tests must cover focal point inside, exactly on, and outside the end circle; a positive `fr` case; zero radius; and public `Render` pixels in both profiles. Keep cases in `gradient_test.go`.
- **Status:** policy and acceptance matrix authored; implementation 0%, tests 0%, execution 0%, independent-renderer comparison 0%. This is a plan checkpoint, not a completed conformance claim.
- Normative sources: W3C SVG 1.1 Second Edition §13.2.3 and SVG 2 §14.2.3.2.


### L2330 implementation checkpoint (2026-12-20)

- Added public `SVGVersion` with `SVGVersion2` as the zero/default value and `SVGVersion11` as an explicit opt-in through `Options.SVGVersion`. Unknown values return `ErrInvalidSVGVersion`.
- Threaded the selected version through the render-scoped resource budget so root gradients, nested SVG gradients, `<use>` shadow-tree gradients, and embedded SVG documents use the same selected compatibility profile.
- SVG 1.1 radial sampling now projects an out-of-circle focal point onto the end-circle perimeter without mutating shared gradient state. The SVG 2-only `fr` radius is ignored in the SVG 1.1 profile.
- Added grouped regressions in the existing `gradient_test.go`: focal-point inside/on/outside projection, invalid option validation, profile metadata, and a public Render comparison.
- README now documents the limited scope of the selector. It must not be described as a complete SVG edition switch: edition-specific differences elsewhere in the renderer remain outside this increment.
- **Status:** API and first radial focal-point behavior implemented; tests authored; formatting/compile/runtime execution 0%; full SVG 1.1 radial boundary acceptance 0%; independent-renderer comparison 0%. In particular, zero-radius edition semantics remain a separate open item and are not claimed complete.


## L2331 — Repair duplicate test declarations and stale BackgroundAlpha fixture (2026-12-20)

- Inspected failed Actions run #18194 (commit `5b22e49c`). Both `go test ./...` and `go vet ./...` stopped at compile time; diagnostics included duplicate test/helper declarations across `engine_viewport_test.go`, `filter_test.go`, `feimage_reference_target_type_test.go`, `marker_test.go`, `nested_test.go`, `paint_test.go`, `stroke_test.go`, `svg2image_test.go`, and `viewbox_parser_test.go`, plus a stale `makeBackgroundAlphaSurface` call passing `*backgroundContext` where the current API requires `*image.RGBA`.
- Corrected the test inventory on `main`: gave distinct scenarios unique names, removed redundant duplicate declarations (including the duplicate path fuzz target and duplicate CSS math test), renamed the colliding `alphaAt` helper, and passed the actual backdrop surface to the BackgroundAlpha helper. Existing module test files were reused; no new test files or production behavior changes were introduced.
- Repair commits: `6262fd0b`, `5b2e81df`, `99863c53`, `a1a02173`, `d249eab7`, `7f824389`, `8e355a1e`, `f8e6a22e`, `b66c4620`.
- Source-level verification after the edits confirms the known within-file duplicate declarations are gone and the stale BackgroundAlpha call is corrected. This is not a Go compile/test pass.
- Exact latest repair HEAD `b66c46206eb285d483bf67f9af45498629eae24d` has Actions run #18214 (`50593497521`) pending with no jobs assigned at the time of inspection. The preceding run #18194 failed on compile errors; runs #18205–#18213 were cancelled while successive main commits superseded pending validations.
- **Status:** source repair committed; gofmt, compilation, focused/full tests, vet, race checks, and independent-renderer comparison remain pending. No protocol coverage percentage is advanced.
- **Next:** allow the exact-HEAD Actions run to acquire a runner; inspect Test and Vet logs. Fix only reproduced diagnostics before resuming the SVG 1.1 clause-by-clause implementation queue.


### L2333 — Gradient SVG whitespace token boundary

- GRA-009 follow-up now rejects non-XML Unicode whitespace at gradient numeric, percentage, stop-offset, `gradientUnits`, and `spreadMethod` token boundaries.
- Regression cases are grouped in the existing `gradient_test.go`; no additional test file.
- **Status:** implementation and test authored; CI execution and independent renderer evidence pending. Do not advance conformance percentages until verified.
- **Next:** execute exact-HEAD CI, then finish the coordinate invalid-value and radial edition-profile matrices.


### L2334 — Preserve URI whitespace by syntax context

- The shared URI classifier no longer strips arbitrary Unicode whitespace. SVG URI attributes trim only XML whitespace; CSS URL tokens preserve quoted content and use CSS whitespace only when validating the remainder after url().
- Gradient href inheritance no longer performs an extra Unicode-aware trim before URI classification.
- Regression coverage is grouped in the existing reference_test.go; no new test file.
- **Status:** implementation and regression authored; exact-HEAD CI and runtime verification pending. GRA-009 remains unverified; no protocol coverage percentage is advanced.


### L2335 — Pattern coordinate token whitespace and viewport resolver alignment

- Pattern numeric/percentage attributes now use XML whitespace boundaries, reject NBSP, and do not accept whitespace between a number and its unit or percent suffix.
- Stale tests using the removed five-argument viewport resolver were aligned with the current extent-only API and current viewBox transform semantics. Fuzz seeds/signature updated.
- **Status:** implementation and tests authored; formatting/compile/runtime and exact-HEAD CI pending. Pattern conformance percentage is unchanged.


### L2336 — Pattern viewBox XML whitespace grammar

- Pattern viewBox number-list splitting and preserveAspectRatio tokenization now use XML whitespace rather than Go's Unicode-wide whitespace classification.
- NBSP is explicitly rejected as a separator in viewBox and preserveAspectRatio values; XML whitespace and comma-wsp forms remain covered.
- **Status:** authored in pattern.go/pattern_test.go; runtime validation and exact-HEAD CI pending. No protocol coverage percentage advanced.

- Follow-up: NBSP tokenizer behavior is tested directly; malformed viewBox cases test end-to-end rejection. Invalid preserveAspectRatio values retain the renderer's current default-value recovery behavior.

- Regression review correction: NBSP-containing viewBox values are classified as invalid inputs; the shared tokenizer test exercises actual Unicode NBSP and XML tab separators.


## L2337 — Verify Pattern viewBox precedence over patternContentUnits (2026-12-20)

- Extended the existing `TestPatternViewBoxOverridesPatternContentUnits` into a grouped table covering `userSpaceOnUse`, `objectBoundingBox`, and an unrecognized token. Each case verifies that a valid Pattern `viewBox` establishes the child content coordinate system and the `patternContentUnits` value does not alter rendering.
- Reused `pattern_test.go`; no new test file and no production behavior change. The invalid-token case is scoped specifically to the viewBox override rule; it does not assert general invalid-enumeration recovery semantics.
- **Status:** regression committed; gofmt, compilation, focused/full tests, Vet, and exact-HEAD CI remain unverified. No Pattern or overall SVG coverage percentage is advanced.
- **Next:** establish executable CI for the exact main HEAD; separately audit invalid `patternUnits` / `patternContentUnits` fallback semantics before changing parser behavior.


## L2338 — Recover invalid Pattern coordinate-unit keywords to initial values (2026-12-20)

- SVG 2 §14.3.1 defines the initial value of `patternUnits` as `objectBoundingBox` and `patternContentUnits` as `userSpaceOnUse`.
- Updated `buildPatternTile` to normalize any unsupported keyword to the corresponding initial value before selecting tile/content coordinate transforms. This avoids incorrectly dropping an otherwise valid Pattern solely because an enumerated unit keyword is unrecognized.
- Added grouped public-Render pixel-equivalence regressions in the existing `pattern_test.go`: invalid `patternUnits`, invalid `patternContentUnits`, and both invalid, each compared with omitted-attribute initial-value behavior.
- No new test file.
- **Status:** implementation and regression committed on `main`; gofmt, focused/full tests, Vet, and exact-HEAD CI are pending. No conformance percentage advanced until executable validation.
- **Next:** inspect href-template attribute copying and invalid-value behavior together; verify that an invalid specified value is not accidentally replaced by a valid template value contrary to the SVG paint-server template algorithm. Then resume Pattern error-processing and coordinate boundary matrix.


## L2339 — Invalid Pattern units override href-template values (2026-12-20)

- Audited `resolvePatternDefinition`: template attributes are copied first, then explicitly specified attributes on the derived Pattern overwrite them. The L2338 normalization therefore correctly applies the initial value to an explicitly invalid keyword instead of retaining the template's valid keyword.
- Added one grouped regression in the existing `pattern_test.go`: a template supplies valid but non-default coordinate units; the derived Pattern explicitly supplies invalid values individually and together; output is compared against the two SVG initial values.
- This locks down the distinction between a missing attribute (eligible for template inheritance) and an explicitly present invalid keyword (uses the attribute's initial value).
- **Status:** regression committed on `main`; execution, gofmt, full tests, Vet, and exact-HEAD CI remain unverified. No conformance percentage advanced.
- **Next:** run/inspect CI; then continue Pattern value parsing and geometry edge cases.


## L2340 — Reject invalid negative-extent Pattern viewBox (2026-12-20)

- Found a fallback bug: a present `viewBox` with a negative width or height was treated as if `viewBox` were absent. That allowed content to render using `patternContentUnits`, although the specified viewBox is invalid.
- Changed both shared-tile and contextual-tile paths to treat every non-empty `viewBox` as specified and route it through `patternViewBoxTransform`; the transform validator rejects negative and zero extents. Invalid viewBox no longer silently falls back to contentUnits.
- Removed the now-obsolete negative-extent pre-probe helper.
- Added grouped regressions in existing `pattern_test.go` for negative width/height across shared and contextual tile modes. No new test file.
- **Status:** code and regression committed on `main`; gofmt, tests, Vet, and exact-HEAD CI pending. Coverage percentage unchanged.
- **Next:** validate the negative/zero/malformed viewBox matrix and audit preserveAspectRatio fallback behavior for invalid tokens.


## L2341 — Pattern preserveAspectRatio grammar and invalid-value fallback (2026-12-20)

- Audited SVG 2 §8.7: the value grammar is `<align> <meetOrSlice>?` with initial value `xMidYMid meet`; `defer` is not part of this SVG 2 grammar. The spec explicitly says the optional meet/slice token is ignored when align is `none`.
- Corrected Pattern parsing so `none meet` and `none slice` are equivalent to `none`; unknown second tokens on `none` now invalidate the whole attribute and use the initial value.
- Invalid tokens, extra tokens, and legacy `defer` forms now resolve to the initial `xMidYMid meet` transform instead of accidentally accepting malformed `none` forms or rejecting rendering.
- Updated the existing grouped grammar matrix and added transform-equivalence regressions for invalid-value fallback and `none` with meet/slice. No new test file.
- **Status:** implementation and tests committed on `main`; gofmt, test execution, Vet, and exact-HEAD CI pending. Coverage percentage unchanged.
- **Next:** inspect current queued Actions runs; then expand Pattern geometry/coordinate boundary coverage.


## L2342 — Correct contradictory Pattern viewBox whitespace cases (2026-12-20)

- Audited the grouped comma/whitespace parser tests and found the same NBSP-containing token sequence listed in both the malformed-input rejection table and the valid-separator acceptance table.
- Kept NBSP in the rejection matrix and removed the contradictory acceptance entries. Pattern XML whitespace remains exactly space, tab, carriage return, and line feed; no parser behavior was broadened.
- Status: test-only correction committed on main; gofmt, test execution, Vet, and exact-HEAD CI pending. No conformance percentage advanced.
- Next: continue Pattern viewBox numeric grammar and edge-case audit, then validate through Actions.


## L2343 — Align Pattern preserveAspectRatio tests with initial-value fallback (2026-12-20)

- Rechecked SVG 2 §8.7 and the actual parser behavior. Invalid align/mode tokens and legacy `defer` prefixes are invalid attribute values and resolve to the initial `xMidYMid meet`; they do not make the Pattern transform itself invalid.
- Corrected the existing grammar matrix, which incorrectly expected the transform call to fail for unknown alignment, unknown mode, and case-mismatched keywords. Renamed legacy `defer` cases to explicitly assert fallback semantics.
- No production change and no new test file. This is a test expectation correction; no coverage percentage increase.
- Status: committed on `main`; gofmt, focused/full tests, Vet, and exact-HEAD CI pending.


## L2344 — Strengthen Pattern viewBox non-finite numeric regressions (2026-12-20)

- Expanded the existing Pattern viewBox transform test to reject `NaN`, positive/negative infinity spellings, and a finite lexical input whose derived scale overflows to infinity.
- Replaced the previous weak conditional assertion (which could pass if an invalid transform was returned finite) with an explicit rejection assertion for every case.
- No production change and no new test file. Test execution, gofmt, Vet, and exact-HEAD CI remain pending; no coverage percentage increase until verified.


## L2345 — Parse Pattern viewBox numbers using SVG number-list grammar (2026-12-20)

- Replaced whitespace/comma token splitting with a dedicated four-number scanner.
- Supports SVG-valid adjacent signed numbers (for example `0-1 4 4`), decimal forms, exponents, and comma-wsp separators.
- Rejects hexadecimal floats, malformed exponents, repeated/trailing separators, extra tokens, and non-finite/overflowing values.
- Added valid and invalid cases to the existing `pattern_test.go`; no new test file.
- Formatting, focused/full tests, Vet, and exact-HEAD CI are pending; protocol coverage percentage remains unverified.

## L2346 — Exact-main-head CI queue checkpoint (2026-12-20)

- Re-read the repository branch and confirmed the current main HEAD is `78b98b8dda966ae6c82bc2f6d22ec6dac90a9f2d` (commit: `docs: track Pattern viewBox numeric grammar`).
- The push workflow is Run #18261 (ID `50598316680`) for that exact SHA. Its state is `pending`, conclusion is null, and the Jobs endpoint currently returns an empty list; this is a queue/allocation wait, not a Test/Vet pass or failure.
- The workflow retains `cancel-in-progress: false`; Test and Vet are configured to run, with Vet using `if: always()`. No CI configuration was weakened and no feature coverage percentage was changed.
- **Status:** P0 remains in progress / waiting for exact-HEAD CI. Local Go execution and independent-renderer comparisons are not established by this remote GitHub check.
- **Next:** poll Run #18261; once jobs are assigned, inspect both Test and Vet results and fetch full logs for any failure. Fix the first reproduced failure before adding another feature increment.

## L2347 — Refresh CI queue state after documentation commits (2026-12-20)

- Current main HEAD is `ebf9d2211ab2b73fbcd218af06eefb3be9f83a85`; its exact push run is #18263 (ID `50598420205`), currently `pending` with no jobs assigned.
- Runs #18261 and #18262 for the preceding documentation/code checkpoints are now `cancelled`; cancellation is not a passing result. Although the workflow has `cancel-in-progress: false`, the observed run conclusions are recorded as returned and no cause is inferred.
- No Test/Vet result exists for the current HEAD. P0 remains open; do not expand implementation scope until the exact-head validation starts and its first failure, if any, is repaired.
- **Next:** monitor Run #18263 and inspect both job logs after assignment.

## L2348 — Trigger validation for the latest main documentation checkpoint (2026-12-20)

- Main advanced to `e05576f9d5a3b6b4433202477ebd3958419ba7b7` through a compare-and-swap Git ref update after the two tracking documents were synchronized. No Actions run for this exact SHA was returned by the run-list endpoint; the preceding #18263 for `ebf9d221` is now cancelled.
- The current SHA therefore has no Test/Vet evidence. This checkpoint updates the plan through the normal contents API to create a fresh push-triggered validation opportunity; it does not claim a passing build.
- **Next:** inspect the newly triggered exact-SHA run, wait for job assignment, and address concrete failures before implementation resumes.

## L2349 — Correct CI waiver record and Pattern phase status (2026-12-20)

- Rechecked exact main HEAD `a018ec36ff1a06b4fc027685d6319715d52f33a8` and push Run #18265 (`50598483504`): `pending`, no jobs assigned, no conclusion.
- Corrected the validation record: the user has not authorized a CI waiver. Runner allocation / queued status is not a passing result and is not waived; keep the CI release gate active.
- Pattern acceptance remains open. Source-level regression inventory is extensive, including transformed multi-host Marker context-paint cases, but the required executed test, Vet, and independent-renderer evidence is still absent.
- Do not create repeated documentation-only commits merely to force workflow restarts; monitor the existing exact-SHA run and proceed with code changes only when there is a concrete implementation gap or reproducible failure.

## L2350 — XML Base and URI reference coverage increment (2026-12-20)

- Source review verified `assignEffectiveBaseURIs` is wired into `Render` after XML parsing. It computes inherited relative/absolute `xml:base` values and retains `documentBaseURI`; URI consumers avoid treating a fragment as local when its effective resource identity differs from the current document.
- Added tree-level and public-Render tests in the existing `reference_test.go` for nested relative base resolution, standalone relative bases, invalid whitespace, same-document `<use>` resolution, and fail-closed behavior when `xml:base` points to another resource.
- This increment adds regression source only; no local execution, CI pass, or independent-renderer result is claimed. The exact-main CI gate remains open.
- External resource fetching remains deliberately unsupported. Do not implement a loader until its scheme/origin/redirect policy, recursion limits, byte and decompression budgets, and failure semantics are specified.

## L2351 — feImage relative XML Base identity cases (2026-12-20)

- Extended the existing `TestSVGFilterFeImageUsesDocumentURIIdentity` table in `feimage_reference_target_type_test.go`; no new test file was created.
- Added a relative `xml:base="drawing.svg"` case that must resolve `#target` to the current document, and a relative `xml:base="assets/"` case that must reject the same fragment as belonging to another resource.
- This closes an end-to-end consumer gap beyond the generic URI helper and the prior absolute-XML-Base case. Tests are authored only; no local execution or CI pass is claimed.
- Exact-main CI is still required before acceptance. External resource fetching remains disabled.

## L2352 — Gradient and Pattern XML Base href consumer regressions (2026-12-20)

- Added public-Render cases to the existing gradient_test.go and pattern_test.go; no new test files.
- Each module now covers a relative XML Base that normalizes back to the current SVG document (drawing.svg) and a relative XML Base that changes resource identity (assets/). Gradient checks template stop inheritance versus its own fallback stops; Pattern checks inherited content versus fail-closed transparency.
- These cases exercise the module-specific href consumers, not just the shared URI classifier. Tests are authored only; no local Go execution or CI pass is claimed.
- Keep exact-head CI as a hard gate; do not advance protocol coverage percentages until execution and normative/independent comparison evidence exist.

## L2353 — Marker XML Base reference consumer regression (2026-12-20)

- Added a public-Render regression table to the existing marker_test.go; no new test file.
- Covers relative xml:base resolving to the current SVG document (Marker renders) and to another resource (local Marker is not incorrectly selected).
- The shared CSS url() URI identity helper is exercised through the actual marker-end rendering path. Test source is authored only; local Go execution and exact-head CI evidence are still outstanding.

## L2354 — ClipPath and Mask XML Base reference consumer regressions (2026-12-20)

- Added public-Render pixel regressions to the existing clip_test.go and mask_test.go; no new test files.
- Both cover relative xml:base resolving to the current document (local half-region applies) and changing resource identity (local resource is not selected; target remains fully painted).
- Tests exercise CSS url() consumers end-to-end. Source is authored only; local Go execution and exact-head CI success are not claimed.

## L2355 — CSS custom-property Paint Server stroke URI context (2026-12-20)

- Added a companion public-Render regression to the existing paint_test.go for stroke: var(--paint) with a same-document absolute Gradient URI and an external XML Base.
- The test compares rendered output against direct local-fragment and missing-resource fallback references, keeping the fill/stroke Paint Server matrix together without adding a file.
- Test source is authored only; no local execution or exact-head CI success is claimed.

## L2356 — Nested SVG XML Base reference inheritance (2026-12-20)

- Added a public-Render regression table to existing reference_test.go for a nested SVG viewport containing a local <use> reference.
- Covers nested xml:base resolving back to the document URI and resolving to a different resource; the former must render the referenced target and the latter must not resolve against the local document.
- No new test file. Source is authored only; local execution and exact-head CI success remain outstanding.


## L2357 — Enforce SVG number-token whitespace in user-space Gradient lengths (2026-12-20)

- Source audit found a remaining GRA-009 hole: `parseGradientLength` used the generic CSS `number` helper for `userSpaceOnUse` values. That helper applies Unicode `strings.TrimSpace`, so NBSP at token boundaries could be silently accepted even though SVG/XML numeric grammar only permits XML whitespace.
- Replaced the permissive conversion with `parseSVGNumberAt` plus an explicit, finite-checked unit table. Percentage parsing now requires the complete SVG number token; absolute unit conversion remains unchanged for px/in/cm/mm/q/pt/pc.
- Added grouped regressions in the existing `gradient_test.go` for NBSP prefix/suffix, NBSP before units, invalid inter-token whitespace, valid XML whitespace, percentages, and absolute units. No new test file.
- **Status:** source and tests authored on main; not yet gofmt/test/vet/CI executed. GRA-009 remains open until executable validation and normative review. No coverage percentage advanced.
- **Next:** obtain an executable exact-HEAD CI run; fix any compile/test/Vet failures, then continue the SVG 1.1/SVG 2 clause audit.


## P0 — repair compile failures exposed by executable CI (2026-12-20)

- Retrieved the complete failed job log from Actions run #18258 (`3c06f346`). `go test ./...` and `go vet ./...` both failed before test execution because `pattern_test.go` declared `TestPatternInvalidPreserveAspectRatioUsesInitialValue` twice, while `background_test.go` referenced an out-of-scope `accumulate` variable in two consolidated snapshot tests and declared an unused one in another test.
- Renamed the second Pattern helper-level regression to distinguish it from the render-level regression. Added the missing local frame aliases immediately after `pushBackgroundScope` in the two Background tests, corrected the malformed indentation, and removed the unused alias.
- These fixes target test compilation only; no protocol behavior or coverage percentage is claimed as improved. Await exact-HEAD CI before closing P0.
- The failed historical run used an earlier commit; current `main` retained the same compile defects, confirmed by source inspection before this repair.


## L2358 — Exact-main-head validation after consolidated test compile repairs (2026-12-20)

- Reconciled the plan's P0 status with the current repository state. Run #18258 exposed a duplicate Pattern test function name and Background `accumulate` scope/unused-variable compile errors; the targeted test fixes are present in commit `18ce565fa1cdcf9393d0e1dd2bb99e0136201aa0`.
- The exact current main HEAD is `18ce565fa1cdcf9393d0e1dd2bb99e0136201aa0`; its push workflow is Run #18277 (ID `50602375996`). Latest poll: `pending`, no jobs assigned. This is not a passing Test/Vet result.
- No SVG protocol coverage percentage is advanced. Hold new feature work until this exact HEAD has executable Test/Vet evidence; then fix any first reproduced failure before resuming the Pattern/Gradient/Filter clause sequence.


## L2359 — CI queue recheck and exact-head correction (2026-12-20)

- Re-polled Actions after the previous checkpoint. The current exact `main` HEAD is `69218f8ee8f10d938d07251392ac4928643759db`; Run #18278 (ID `50602558712`) remains `pending` with no jobs assigned.
- The older Run #18274 (ID `50599716581`, source commit `7a03ea3`) remains `queued`; its `test` job is also `queued`. Run #18277 was cancelled. No test or vet process has been observed for the current HEAD.
- Inspected `.github/workflows/go.yml`: push to `main` triggers one `test` job; the job runs `go test ./...`, then `go vet ./...` with `if: always()`. Workflow concurrency uses `cancel-in-progress: false`. Available evidence does not identify why runner allocation is delayed; do not guess or change concurrency policy without evidence.
- Corrected the P0 checkpoint to the actual current HEAD. Protocol implementation and coverage percentages remain unchanged while executable validation is unavailable.


## L2360 — Exact HEAD after CI checkpoint documentation (2026-12-20)

- The two progress-record commits advanced `main` to `1e26560e0904a8ce6de9a737009dcd3017f0f843`. Its Run #18280 (ID `50602696573`) is `pending` with no jobs.
- Runs #18279, #18278, and #18277 are cancelled; older Run #18274 remains queued with its test job queued. No current-head test/vet logs exist.
- This entry only reconciles the exact HEAD and CI evidence; protocol implementation and coverage status are unchanged.


## L2361 — Filter convolve kernelUnitLength token boundary (2026-12-20)

- Continued P3 Filter Effects audit in the existing filter.go / filter_test.go module files.
- Standardized the kernelUnitLength empty-token check on SVG/XML whitespace and added grouped positive/negative parser regressions, including NBSP around numbers and valid XML whitespace.
- The number parser already rejected non-XML whitespace inside non-empty values; this change makes the guard consistent and documents that behavior rather than claiming a newly fixed accepted-token bug.
- Status: authored, not executed. Exact-head CI remains blocked; no clause acceptance or global coverage percentage is advanced.


## L2362 — Filter numeric whitespace helper consolidation (2026-12-20)

- Consolidated Filter's SVG/XML whitespace trimming into trimSVGWhitespace; retained existing strict number parsing and applied the helper to the empty-value guards for stdDeviation, kernelUnitLength, divisor, and bias.
- Added grouped tests to filter_test.go for XML-whitespace-only and NBSP-only values across all four attributes.
- Status: authored, not executed; no coverage percentage or clause acceptance advanced.


## L2363 — Filter Effects divisor edition compatibility (2026-12-20)

- P3: made feConvolveMatrix explicit divisor=0 behavior edition-aware. SVG 1.1 continues to reject it; SVG 2 / Filter Effects Level 1 falls back to kernel sum or 1 when the sum is zero.
- Propagated `budget.svgVersion` into filter validation and rendering; added grouped regression cases to filter_test.go.
- Status: authored, not executed. CI queue remains pending; do not advance coverage until tests, vet and clause review pass.


## L2364 — Filter Effects edition dispatch integration test (2026-12-20)

- P3: added an end-to-end Render regression for feConvolveMatrix divisor=0 across SVGVersion2 and SVGVersion11, complementing parser-only tests.
- Status: test authored, not executed. Keep P3 verification blocked until exact-HEAD tests and vet complete.


## L2365 — Filter Effects mirror mode profile compatibility (2026-12-20)

- P3: gate `feConvolveMatrix edgeMode=mirror` by SVG profile. SVGVersion11 rejects it; SVGVersion2 accepts the current Filter Effects Level 1 editor-draft value. Published Recommendation text still lists duplicate/wrap/none.
- Added a grouped dual-version parser regression and corrected mirror algorithm documentation.
- Status: authored, not executed; no protocol coverage increase until CI and conformance review.

## P0 — Exact-HEAD CI compile regression inventory (2026-12-20)

- Exact `main` HEAD `0e2deeaf732f803909bde83734d61f65443c2ac5` ran Actions #18286 (ID `50603594727`); the runner successfully checked out the exact commit and installed Go 1.23.0. This is a source/test compile failure, not a runner-allocation failure.
- `go test ./...` fails to build the root test package. Reported diagnostics: `background_test.go:12196` int64/int addition; `background_test.go:14252` assignment arity mismatch; `background_test.go:14904` unused `ownerPixels`; `clip_test.go:1220` compares `svg11ClipRect` with `[4]svg11ClipLength`; `color_test.go:1125` expects 2 values from 4-result `cssSpecificity`; `color_test.go:1486,1616-1617` references undefined `matchCSSCompound`; `engine_viewport_test.go:876,880` calls nested viewport helpers with obsolete argument counts. Compiler reports additional errors after these first diagnostics.
- `go vet ./...` is blocked by the same root test-package compile error (`background_test.go:12196`), so it is not an independent vet finding.
- **P0 status: BLOCKED / repair required.** Fix all compile diagnostics in existing module test files, rerun exact-head Actions, then resume P3 Filter Effects verification. Do not mark any authored-but-unexecuted regression as complete and do not advance protocol coverage percentages.
- No speculative workflow/runner changes: the job ran normally; the failure is reproducible source compilation.

## P0 — First compile-repair pass submitted (2026-12-20)

- On `main`, repaired the first ten diagnostics reported by Actions #18286: converted `cache.pixels` to int64 for the pixel-budget assertion; split the sibling-scope fixture into distinct `left` and `right` group literals; removed the unused `ownerPixels` local; changed the SVG 1.1 clip test expectation to the actual `svg11ClipRect{values: ...}` result shape; updated malformed CSS specificity validation to consume all four return values; routed CSS compound matching tests through the existing `matchCSSCompoundWithin(..., nil)` helper; and supplied font/root-font sizes to nested SVG viewport helpers.
- Four code commits, all directly on `main`; latest exact HEAD `6e576d723192c14bd5e43736852387b81286fcf6`.
- Actions Run #18293 (ID `50606086287`) was created for that exact HEAD and is currently `pending`; no test or vet result is available yet.
- **P0 status: IN PROGRESS / CI pending.** These edits address the ten known compiler diagnostics from Run #18286; they are not yet verified, and further compiler diagnostics may appear after the initial batch is cleared. Do not resume Filter coverage or claim CI green until the run completes and any newly exposed errors are repaired.

## CI follow-up — Run #18293 cancelled before job creation (2026-12-20)

- The workflow run for code HEAD `6e576d723192c14bd5e43736852387b81286fcf6` (`50606086287`, Run #18293) later reached `completed/cancelled`; the jobs endpoint returned an empty job list. There are no test/vet logs for this run, so it provides no evidence that the compile repairs pass or fail.
- The workflow definition `.github/workflows/go.yml` runs on pushes to `main`, pull requests to `main`, and manual dispatch. The GitHub integration exposed no workflow-dispatch action; retrying the cancelled run was rejected by GitHub because it was not retryable.
- Current documentation commits are later than the tested code HEAD; no run was returned for the latest docs-only HEAD. **P0 remains unverified.** Do not mark compile repair complete. Obtain a fresh push-triggered CI run on the final code HEAD before Filter Effects work resumes.

## P0 — CI queue follow-up (2026-12-20)

- Latest code HEAD remains `15eef38e754148b9d132fb66646a04deee663438` (the only subsequent code change was a test diagnostic wording correction; no protocol behavior or coverage claim changed).
- Push-triggered Go workflow Run #18298 / ID `50606292940` is still reported as `pending`; the Jobs endpoint returns an empty list. There are no test or vet logs to inspect yet. This is not a pass or a failure result.
- The previous ten compile-error fixes have been rechecked against the current source signatures: `cssSpecificity` returns four values; `matchCSSCompoundWithin` accepts the boundary argument; nested viewport helpers require parent dimensions plus font/root-font sizes; the SVG 1.1 clip parser returns `svg11ClipRect`. Source-level signature review is not a substitute for compilation.
- **P0 remains IN PROGRESS / CI QUEUED.** Continue to monitor the exact-head run; when a job starts, inspect its complete compiler diagnostics and iterate. No SVG protocol coverage percentage advances until tests execute.

## CI cancellation follow-up (2026-12-20)

- Run #18298 / ID `50606292940` has now completed with conclusion `cancelled` (not `success` or `failure`). Its Jobs endpoint still returns no jobs, so there are no Go test/vet logs. GitHub rejected the retry request with HTTP 403: `This workflow run cannot be retried`. No workflow-dispatch action is exposed by the connected GitHub tools. Do not treat this run as validation; P0 remains blocked pending a fresh executable CI run.


## L2366 — Exact-main-head CI recheck after compile-repair pass (2026-12-20)

- Inspected current main HEAD `74c3fe1fc3e0a4726aed810874987883ade5f960`; the latest source tree contains the P0 test-compile repair pass and subsequent P3 Filter Effects authoring checkpoints L2361–L2365. The latest commit is documentation-only and does not alter Go source.
- Actions Run #18303 (ID `50606638905`) targets this exact HEAD and remains `pending`; the Jobs endpoint returns an empty list. Earlier nearby runs #18294–#18302 are cancelled or pending without an executable job. No Test/Vet logs exist for the current HEAD.
- A local clone/test attempt could not resolve `github.com` in this execution environment, so no local Go execution is available either. This is an environment/network limitation, not evidence of a source pass or failure.
- **P0 remains BLOCKED / unverified.** Do not mark compile repairs complete, accept L2361–L2365, or advance any protocol coverage percentage until an actual runner executes `go test ./...` and `go vet ./...` on the exact source HEAD. If CI starts, inspect complete logs and fix concrete diagnostics before expanding scope.
- Next: recheck Run #18303; if it remains pending with no jobs, preserve the blocker and avoid creating no-op commits merely to generate more runs. Resume P3 only after Test/Vet evidence is available.


## L2367 — Runner queue and exact-head evidence checkpoint (2026-12-20)

- Rechecked current `main` HEAD `5775ab7f322207d0dc40c567b081c53f57a74347`; no source changes have occurred since the prior checkpoint.
- Audited `.github/workflows/go.yml`: it runs `go test ./...` then `go vet ./...`, uploads diagnostics, and sets `concurrency.cancel-in-progress: false`. Therefore repeated cancellations are not explained by this workflow's concurrency policy; do not change workflow behavior or weaken gates speculatively.
- Run #18297 (ID `50606214823`) still has a single `test` job in `queued` state with no steps/logs. Run #18304 (ID `50606775450`) remains `pending` with no jobs. Current HEAD has no completed Test/Vet evidence. The observed state is runner/job queue blockage, not a newly demonstrated code failure.
- Earlier compile-repair source signatures were rechecked, but compilation is still unverified. P0 remains BLOCKED. No protocol coverage percentage or clause acceptance advances; Filter Effects L2361–L2365 remain authored/unverified.
- Next: monitor the queued Test job; once assigned, inspect full logs and fix only reproducible diagnostics. Do not create more documentation-only pushes or change CI concurrency merely to provoke another run. After a green exact-head Test/Vet baseline, resume grouped Filter Effects and remaining SVG 1.1/SVG 2 clause audits.


### Lighting child content-model conformance (2026-12-20)

- [x] Align Lighting primitive and light-source child acceptance with SVG 1.1 §15.14 / §15.22.
- [x] Keep related parser regressions consolidated in `filter_test.go`.
- [ ] Obtain runner-backed `go test ./...` and `go vet ./...` results; compare valid Lighting fixtures against an independent SVG renderer.


### feConvolveMatrix kernel orientation (2026-12-20)

- [x] Apply the normative 180-degree kernel rotation in ordinary raster convolution.
- [x] Apply the same orientation in the independent `kernelUnitLength` lattice path.
- [x] Add asymmetric horizontal and 2D regressions to the existing `filter_test.go`.
- [ ] Execute exact-head Go tests and vet; compare asymmetric fixtures with an independent SVG renderer.


### feConvolveMatrix orientation regression maintenance

- [x] Migrate legacy edge-mode and affine sampling fixtures to coefficient placement consistent with the normative 180-degree rotation.
- [x] Retain an explicit asymmetric 2D test for both execution paths.
- [ ] Validate all migrated expected pixels with exact-head CI and independent renderer output.


### feConvolveMatrix legacy regression alignment

- [x] Update legacy fixtures whose asymmetric kernels encoded forward correlation.
- [x] Preserve the intended edge, alpha, affine, and public-render sample locations after coefficient reversal.
- [ ] Confirm the migrated expectations with exact-head CI and independent renderer comparisons.


- [x] Align the public-render 2D edge-mode fixture with the rotated kernel coefficient mapping.


## L2373 — feConvolveMatrix normative formula and edgeMode audit (2026-12-20)

- Compared current ordinary and kernelUnitLength convolution loops with Filter Effects Module Level 1 §9.9: source sampling offsets are target-relative and kernel coefficients are rotated 180 degrees. Both code paths currently reverse the row and column coefficient indices.
- Confirmed the published Recommendation defines edgeMode as duplicate/wrap/none with initial value duplicate. The parser defaults to duplicate; the SVG 2 editor-draft mirror extension is separately version-gated and rejected in the SVG 1.1 profile.
- Existing grouped regressions in filter_test.go cover default edgeMode, non-zero-origin boundaries, asymmetric kernel orientation, and the mirror edition gate. No extra test file is needed.
- **Status:** source/test mapping reviewed; exact-head Go test, vet, and independent renderer comparison remain pending. No coverage percentage or clause acceptance advances.
- **Next:** restore an executable exact-head CI run; then compare asymmetric convolution and edge fixtures with an independent renderer before accepting §15.13 / Filter Effects §9.9.


## L2374 — feConvolveMatrix order grammar and edition handling

- SVG 2 `order` values now truncate toward zero; SVG 1.1 remains integer-only. The optional second number still requires comma-wsp; adjacent signed form (e.g. `3+2`) is rejected.
- The per-axis 1–9 restriction was removed. A 10×1 matrix is accepted within the existing 81-entry safety cap.
- The 81-entry cap and ±16 coefficient cap remain implementation restrictions, not normative SVG maxima; track them as partial coverage/resource-policy gaps.
- Source and grouped tests committed; exact-head runtime/CI remains pending.


## L2375 — Corrected order separator rule

- Confirmed SVG number-optional-number requires comma-wsp between values. The erroneous L2374 acceptance of adjacent signed order tokens was reverted and regression coverage added.
- SVG 2 fractional truncation and SVG 1.1 integer-only behavior remain.
- Exact-head CI pending.


## L2377 — feGaussianBlur mirror edition gate

- `mirror` is a current editor-draft extension, not part of the published Filter Effects Level 1 Recommendation value set. Validation is now SVG 2 profile-only; SVG 1.1 accepts only `duplicate`, `wrap`, and `none`.
- Regression tests grouped in `filter_test.go`; exact-head CI pending.


## L2378 — Morphology radius edition semantics

- Implemented distinct SVG 1.1 vs SVG 2 / Filter Effects Level 1 behavior for non-positive `feMorphology` radius values, with grouped profile regressions.
- Runtime verification remains blocked by the pending Actions runner; Go test/vet not independently executed.


## L2379 — Morphology disabled-path validation

- Independent `operator` and color-interpolation validation remains active when non-positive radius disables morphology.
- Exact-head Actions pending; Go test/vet not yet verified.


## L2380 — Drop-shadow default deviation

- Corrected omitted `feDropShadow stdDeviation` to the normative initial value 2 in validation, execution and dependency bounds; added omitted-vs-explicit regression.
- Exact-head Actions pending; Go test/vet not independently verified.


## L2381 — Morphology fractional-radius quantization

- Applied nearest-device-pixel rounding for fractional `feMorphology` radii; kept bounds expansion conservative with ceil. Grouped regressions cover values around half-pixel boundaries.
- Current Actions runner remains pending; Go test/vet not independently verified.


## L2382 — Restore viewport test compilation (2026-12-20)

- Run #18321 exposed stale test call sites after production helper signatures gained viewport/budget/intrinsic-size arguments. Updated `engine_viewport_test.go` test calls to pass explicit default viewport context, nil geometry budget, and intrinsic image metadata flags.
- This is test-harness maintenance only; no SVG runtime behavior or protocol coverage percentage is claimed. Awaiting exact-HEAD Actions Test/Vet results.


## L2383 — feDropShadow default offset regression (2026-12-20)

- Filter Effects Level 1 §9.12 defines `dx` and `dy` initial values as 2, alongside `stdDeviation` 2. Existing execution and preflight parsing already default both offsets to 2; added a grouped rendering regression that compares omitted offsets with explicit `(2,2)` and ensures explicit `(0,0)` differs.
- This is a regression guard, not a runtime behavior change. Current CI remains queued; no exact-HEAD Go test/vet success is claimed.


## L2384 — Resolve remaining viewport test compile errors (2026-12-20)

- Run #18322 logs identified remaining compile blockers in `engine_viewport_test.go`: `validUseViewportDimensionOverride` missing viewport/font arguments; missing SVG namespace constant references; invalid type assertion on `Render`'s concrete `*image.RGBA`; `Rectangle.In` passed a Point instead of using `Point.In(Rectangle)`; and `foreignNodeMetrics` calls missing the temporary-surface budget argument.
- Updated these test call sites using the existing `svgNamespaceURI`, explicit viewport context, concrete return type, correct geometry containment API, and nil budget where no temporary allocations are exercised.
- This is test-only compile repair; exact-head CI is required to reveal any further issues. No local test/vet success is claimed.


## L2385 — Align filter and viewport tests with current APIs (2026-12-20)

- Run #18324 advanced compilation and exposed stale tests in `engine_viewport_test.go` and `filter_test.go`: Go `math.Sqrt5/Sqrt6` do not exist; `foreignNestedSVGFixedViewport` returns three values; filter region helpers now take a temporary-surface budget variadically and primitive-region calculation requires explicit filter/default regions and viewport dimensions; `Render` returns `*image.RGBA`; turbulence now uses `turbulenceNoiseTable` plus channel and optional stitch metadata.
- Updated existing tests to the current signatures, using `math.Sqrt(5/6)`, explicit empty/default filter regions, the concrete image return, and a stitch descriptor whose wrap offsets match the requested 4×3 period. Kept tests in existing files.
- Runtime code unchanged. CI is required for further compiler diagnostics and behavioral validation.


## L2386 — Repair remaining filter-test API drift (2026-12-20)

- Run #18325 exposed remaining compile errors in consolidated `filter_test.go`: a local render helper returned four scalars but callers expected one value; `*image.RGBA` has `Set` rather than `SetNRGBA`; URI fragment parsing is now node/base-aware via `svgNodeLocalFragmentReference` and returns an ID string rather than `(string,bool)`; and two SVG snippets are strings, so use `strings.ReplaceAll` instead of `bytes.ReplaceAll`.
- Updated existing tests to the current APIs, preserving grouped tests and avoiding new files. Production code unchanged. Exact-head CI remains pending.


## L2387 — L2386 修复回查与 CI 验收状态（2026-12-20）

- 回查 Run #18325（ID `50611550059`）完整日志：失败点为 `filter_test.go` 仍引用已移除的 `svgSameDocumentFragmentID`，以及对字符串变量调用 `bytes.ReplaceAll` 后赋值类型不匹配。
- 对照当前 `main`：相关用例已改用 `svgNodeLocalFragmentReference`；相关 SVG 片段替换已改用 `strings.ReplaceAll`；`engine.go` 中存在新 helper，未发现旧 helper 的残留引用。修复源码已核实，但这不是编译或测试通过证据。
- 当前 `main` 仍只有 `main` 分支。已知针对代码基线 `15eef38e754148b9d132fb66646a04deee663438` 的 Run #18298 已取消，未提供 Test/Vet 结果。Run #18325 属于修复前失败，不可用于判定修复后的状态。
- **状态：P0 待 CI；L2386 源码修复已回查、运行未验证。** 不推进协议覆盖率，不扩展新功能以免叠加在未验证基线上；下一步取得修复后精确 HEAD 的 Test/Vet 结果，按新日志继续修复。


## L2388 — Run #18327 诊断与 Filter 测试 API 对齐（2026-12-20）

- 已下载并解压 Run #18327 的 `go-ci-diagnostics` artifact。`go test ./...` 的首批编译错误：`Render` 收到 string 而非 `[]byte`；一段包含字面 `\\n` 的行注释吞掉 `baseline` 声明；多处旧 `svgFilterRegion` / `svgFilterPrimitiveRegion` 测试调用未传 `ids`、viewport 尺寸和新增 `defaultRegion`。
- `go vet ./...` 同样因 `filter_test.go` 编译失败而中止，不是独立 vet 告警。
- 已提交 `d5c36aaeb65548357f662f33e2f4011e1f376c2d`：修正两处 Render 输入类型、baseline 注释及首批 helper 调用。
- 已提交 `9b4d47bcffb6d6fafe80438a80c608586d9c09c1`：修正另外三处 Filter region 测试调用签名。
- **状态：P0 仍未通过。** 后续两个提交尚未获得可验证的 Actions 结果；本轮不把源码修复视为测试通过。继续以新一轮诊断中的首个错误为准，逐批修复，不扩张测试文件数量。


## L2389 — 修复 Run #18329 暴露的 Filter 测试编译错误（2026-12-20）

- Run #18329（ID `50612444239`）诊断 artifact：`baseline` 声明仍位于含字面 `\\n` 的注释行；一处 `svgFilterPrimitiveRegion` 调用少传 `defaultRegion`；turbulence stitch 测试将非整数常量 `8.5` / `12.5` 直接转换为 `int`。
- 已在 `filter_test.go` 统一修复：拆开注释与 baseline 声明；为该测试调用补充 viewport default region；以 `int(math.Floor(value+0.5))` 进行最近整数周期取整。
- 提交：`033812be6fc4a3ffa4b55fc8426acf74215610da`。
- Run #18331（ID `50612600929`）对应上述精确源码提交；本次记录时 `Test` 正在执行，`Vet` 尚 pending。**不得据此宣称 P0 通过。**


## L2390 — 修复 Run #18339–#18341 暴露的 Image / Marker 测试编译错误（2026-12-20）

- Run #18339（ID `50613335126`）的诊断 artifact 显示：`image_element_test.go` 五处把含动态 `href` 拼接的 SVG 字符串声明为 `const`；`marker_test.go` 仍有对 `Render` 返回值 `*image.RGBA` 的类型断言、未定义的 `markerAttribute`，以及把 `Color.RGBA()` 的四返回值当作结构体字段读取。
- 已修复 Image 测试中的动态 fixture 声明；修复 Marker 测试以直接使用 `Render` 返回值，并以 `markerProperty="url(#m)"` 构造 marker 属性。
- Run #18340（ID `50613494868`）进一步确认 Marker 测试剩余错误；Run #18341（ID `50613502158`）对应 Marker 属性修复前的提交，诊断仍显示 `Color.RGBA()` 用法错误。已改为通过 `color.RGBAModel.Convert(...).(color.RGBA)` 读取 alpha。
- 提交：`5e16dd0b18e009f653f5296b8a7405900cdc0fb9`、`9f36e0e50962eebb8f54c8807b6539797875cf26`、`04e6b90de00a284c8d961a0dc84ee6527bc55548`。
- 最新精确 HEAD 的 Run #18342（ID `50613603564`）已启动；本记录时 Test in_progress、Vet pending。**P0 仍未通过，不得推进已验证覆盖率。** 下一步以 Run #18342 的完整诊断为准继续处理。


## L2391 — 修复 Run #18342 暴露的 Marker / Mask / Nested SVG 测试编译错误（2026-12-20）

- Run #18342（ID `50613603564`，HEAD `04e6b90de00a284c8d961a0dc84ee6527bc55548`）诊断 artifact 显示：`marker_test.go` 一处测试把局部参数 `markerAttribute` 错写成 `markerProperty`；另一处仍对具体 `*image.RGBA` 做类型断言；`mask_test.go` 使用 `image.NewRGBA/image.Rect` 却未导入 `image`；`nested_test.go` 调用 `nestedSVGViewportMatrix` 时缺少 `fontSize/rootFontSize` 参数。
- 已在既有测试文件中修复：Marker 使用正确的属性片段参数并直接读取 Render 返回的 RGBA；Mask 补齐标准库 image import；Nested SVG 测试补入显式 font context（16,16）。
- 提交：`9e393a3a9957929f1c7609f6729b10cd379bb249`、`932614a0bbd99fd7ba885c2829d6f34849867c64`、`80540e6ba950690eeafe79c71ba5f2aef0f9f4bb`。
- 最新提交目前未发现对应 push Actions run/status；不能把修复提交视为编译通过。**P0 继续阻塞，等待最新 main HEAD 的 CI 结果后再处理下一批诊断。**


## L2392 — 修复 Run #18348 暴露的 Paint / CSS cascade 测试 API 漂移（2026-12-20）

- Run #18348（ID `50613885890`，HEAD `f29c0e724214fcc311989cda8ec67a7f5f0da490`）artifact 显示 `paint_test.go` 中 `resolveSVGPaint` 已新增 Pattern map 参数，但旧用例仍只传 gradients；CSS cascade 测试用例新增了复杂 selector 的 `target` fixture，却未在匿名测试结构体中声明该字段，且 Render 输入仍硬编码普通 rect，导致这些 selector fixture 不生效。
- 已将相关 resolver 调用统一对齐为 gradients/patterns 双 map 参数；为 CSS cascade 表格补齐 `target` 字段，并在缺省时保留原有 rect fixture、显式 target 时渲染对应节点。
- 提交：`62058e8fba872c4fe4d210db439532a0f396cd98`、`6b49da875e782cb0a8c3d21a8d7472b31c0013fa`。
- 另在 `f29c0e724214fcc311989cda8ec67a7f5f0da490` 修正两处 Marker 测试 fixture 的参数名错配。
- 最新 Run #18350（ID `50614019285`）对应 `6b49da8`，状态 queued；尚无 Test/Vet 结论。**P0 未通过，SVG 协议覆盖率不推进。**


## L2393 — 修复 Run #18350 暴露的 CSS escape 与属性适用性测试错误（2026-12-20）

- Run #18350（ID `50614019285`，HEAD `6b49da875e782cb0a8c3d21a8d7472b31c0013fa`）artifact 显示 `paint_test.go`：`consumeCSSStringEscape` 实际返回两个值，测试却接收三个；SVG 1.1 属性适用性表格的匿名结构体要求 `name/node/property/wantOK`，用例却省略了 `property` 并将 bool 放入 string 字段。
- 已修正 helper 返回值接收；逐项补齐 `color-interpolation`、`filter`、`lighting-color`、`color-profile` 对应属性名，保留正反向适用性断言。
- 提交：`f25f7aa6dde1f76a88a5ff83919ba5dbca02abb7`。
- Run #18352（ID `50614192510`）已为该提交排队。**P0 仍未通过；等待 Test/Vet 和后续完整诊断，不将编译修复计为规范覆盖验收。**


## L2394 — 补齐 SVG 1.1 viewport 属性适用性矩阵的测试输入（2026-12-20）

- Run #18352（ID `50614192510`，HEAD `f25f7aa6dde1f76a88a5ff83919ba5dbca02abb7`）诊断显示 `TestSVG11ViewportPropertyApplicability` 的表格仍遗漏 `property` 字段，导致 overflow、clip、color-profile 用例的 bool 被赋给 string 字段。
- 已逐项补齐属性名：SVG、Pattern、Marker、Symbol、Image、foreignObject 与普通 Rect 的 `overflow` 适用性；Symbol/Image/foreignObject/Pattern/Marker/Mask/Path 的 `clip` 适用性；Image 的 `color-profile`。
- 提交：`d502d5617b4b273b3ecd8c7bc8f135b58666aa25`。Run #18354（ID `50614305963`）已排队，等待 Test/Vet。
- **P0 仍未通过。** 继续以 CI 编译诊断驱动修复，不把测试矩阵补齐误报为规范条款验收完成。


## L2395 — 修复 Run #18354 暴露的 Path / Pattern 测试编译错误（2026-12-20）

- Run #18354（ID `50614305963`，HEAD `d502d5617b4b273b3ecd8c7bc8f135b58666aa25`）artifact 显示：
  - `path_parser_test.go` 中 Bézier 采样循环以 float64 变量 `t` 遮蔽测试参数 `*testing.T)，导致 `t.Fatalf` 编译失败；
  - CSS custom property 测试结构体漏掉 `parentStyle`；`stylesheetProperty` 已返回 8 项，测试仍接收 7 项；
  - `pattern_test.go` 仍访问已移除的 `patternContextCache.releases`，但释放回调现存于各 entry；多个 alpha 比较以 uint8 对 int。
- 已修复：采样变量改为 `paramT`；补齐 parent style 与第八返回值；增加基于 entry.release 的测试辅助计数；alpha 比较显式转换为 int。测试仍留在原有 Path/Pattern 文件中。
- 提交：`72c1154866b53196ea86987cf58bce8bf4ffd04c`、`0bff5a6a28f29f447bff263648993e384a1aa4b7`。
- Run #18357（ID `50614470838`）已为最新 Pattern 测试提交创建；当前尚未返回 Job/Test/Vet 结果。**P0 未通过，继续逐批修复编译问题。**


## L2396 — 修复 Run #18357 暴露的 Pattern cache / Rounded Rect 测试编译错误（2026-12-20）

- Run #18357（ID `50614470838`，HEAD `0bff5a6a28f29f447bff263648993e384a1aa4b7`）Test/Vet artifact 显示：
  - Pattern cache 像素预算为 int64，而 cache.pixels 为 int，测试比较需显式转换；
  - 一项失败后恢复测试在声明 cache 之前引用 cache；
  - 旧 `patternContextCache.releases` 字段已删除，release callback 由 entry 持有；
  - 新增 Unicode whitespace 测试使用 reflect.DeepEqual，缺少 reflect import；
  - Pattern alpha 与 int 阈值比较需显式转换；
  - `rounded_rect_test.go` 使用 bytes.Equal 缺少 bytes import。
- 已修复：移动 cache 获取位置；增加 `patternContextReleaseCount` 测试辅助函数，遍历 entry.release；补齐 imports 和数值类型转换。测试仍集中在既有文件。
- 提交：`f2207f69555c87a28864f9d9b885b16082a33e8a`、`a9c9ea67849a79f73f432af1201160fca1604946`。
- Run #18360（ID `50614761839`）已为最新 HEAD 创建，目前 pending。**P0 未通过，等待精确 HEAD 的 Test/Vet 结果。**

## L2397 — 更新精确 HEAD 的 CI 基线并冻结功能扩张（2026-12-20）

- 当前 `main` HEAD：`5d4d2681fb7e7e021279f297e8dbb3bb530c451c`；对应 GitHub Actions Run #18388（ID `50617992777`），状态 `pending`，Jobs 为空。该状态仅表示排队/尚未分配任务，不是通过。
- Run #18376（ID `50616998461`，HEAD `198ed6537de9b0f23ec8213599430f9678355578`）已执行：`go test ./...` 失败，`go vet ./...` 成功。测试失败集中在 nested SVG / use viewport bounds 与百分比几何、CSS transform 的 `rotate(...deg)` 解析、`clip:auto` 的像素断言，以及 foreignObject 有序混合内容、XHTML layout tree 和空 children panic。
- 后续已出现对应修订：`f31330c` 修正 foreignObject XHTML local-name；Run #18377（ID `50617203770`，HEAD `f31330c5fb6bf8b079c267a4045058eb53f79de7`）最近查询仍在 Test 阶段运行，暂时没有可下载日志。随后 #18378–#18386 的中间 push runs 多数被取消；取消不等于成功。
- 本轮没有新增协议实现，也没有把源代码或测试数量折算为覆盖率。当前优先级保持 P0：等待并读取 #18377 的完整 Test/Vet 结果，再检查当前精确 HEAD #18388；针对可复现失败逐项修复，避免在验证门未闭合时继续叠加 Pattern、Filter、Viewport 等新范围。
- 继续复用现有模块测试文件；仅当新的测试域具有独立依赖/运行方式时才允许新增文件。
- **状态：P0 阻塞；SVG 1.1 / SVG 2 协议覆盖率不更新。**


## L2398 — Run #18377 / #18389 失败诊断与 P0 阻塞更新（2026-12-20）

- 精确复核：Run #18377（ID `50617203770`，代码 HEAD `f31330c5fb6bf8b079c267a4045058eb53f79de7`）已结束为 `failure`；Test job 执行失败，Vet 步骤成功。已下载并检查 `go-ci-diagnostics`，测试在 10 分钟后触发 timeout。
- Run #18388（ID `50617992777`，HEAD `5d4d2681fb7e7e021279f297e8dbb3bb530c451c`）实际结论为 `cancelled`，Jobs 为空；先前记录的 pending 已过期，不能作为当前状态。
- 最新文档提交 HEAD `aeb9e011365b01a6ce0ddf601341917b8e226916` 对应 Run #18389（ID `50618238025`），Test job 再次失败、Vet 成功。该提交只修改文档，代码基线仍是 `5d4d2681fb7e7e021279f297e8dbb3bb530c451c`，因此 #18389 是对当前代码的有效复验，不是新代码验证。
- #18389 的主要失败簇：nested SVG / `<use>` viewport 尺寸与 preserveAspectRatio/overflow 几何；CSS transform cascade、transform-origin/transform-box 与 SVG transform 单位/语法；ClipPath/Mask 变换与裁剪边界；SVG 1.1 `clip:auto`；foreignObject/XHTML namespace、ordered mixed content、layout/clip/font-provider fail-closed 行为；跨引用类型深度限制。测试最终在 `TestAlternatingSVGReferenceChainRejectsImmediatelyBeyondBoundary` 附近超时。
- #18377 还明确复现 CSS `rotate(...deg)` 被错误解析为 invalid number separator；foreignObject layout source identity / paint order / nested SVG delegation 以及错误回滚断言也失败。不能把所有失败简单归因于一个 parser 问题，必须按模块逐项缩小。
- **当前状态：P0 = Test FAIL / Vet PASS / Actions FAIL；SVG 1.1 与 SVG 2 已验证覆盖率不增加。** 本轮没有修改生产代码，也不以失败的旧日志推断当前代码中每个问题仍然存在。
- 下一步顺序：先把超时引用链用例改成有界、快速的边界验证并定位共享深度计数；然后按既有 `engine_viewport_test.go` 分组修复 viewport/use/preserveAspectRatio 与 CSS transform；再处理 ClipPath/Mask 与 foreignObject 的可复现问题。每批修复后只以最新精确 HEAD 的 CI 日志决定下一批；继续复用现有测试文件，不拆成大量新文件。独立渲染器对照仍是最终验收门槛。


## L2399 — CSS transform 单位解析修复（2026-12-20）

- Run #18377 / #18389 的 viewport 与 CSS transform 回归中，`resolveSVGTransform` 和旧 `nodeTransform` 仍将统一计算后的 `transform` 值直接交给 SVG 专用 `parseTransformList`；该解析器只接受无单位数字，因此合法 CSS `rotate(45deg)` / `translate(10px, 0)` 被误报为 number separator 错误。
- 复用现有 `parseCSSPatternTransform`，新增 `parseSVGTransformOrCSS`：优先解析 CSS 2D 角度/长度单位，失败后回退 SVG 传统无单位参数语法，保留 `translate(10 20)`、`rotate(45)` 等既有 SVG 属性输入。
- 在既有 `transform_test.go` 增加 CSS 单位与传统 SVG 语法的成组回归；未新增测试文件。此修复只针对一个明确复现的解析缺陷，不代表其余 viewport/use/ClipPath/Mask/foreignObject 失败已解决。
- **状态：代码与测试已提交；等待精确 HEAD CI。**
- 实际提交：`1d9bda4`（CSS/SVG transform 双语法解析）、`e2c74fe`（`transform_test.go` 分组回归）、`74ff0ba`（旧 `nodeTransform` 调用点同步改用新解析器）。代码 HEAD `74ff0ba5ce88eb6efe9d291ed51931b35a37c95b` 的 Run #18396（ID `50621075100`）已创建，当前 `pending` 且 Jobs 为空；Test/Vet 尚未执行，不得标记通过。
 不推进 SVG 协议覆盖率；继续先处理 P0。


## L2400 — Transform 修复提交的 CI 取消状态回查（2026-12-20）

- Run #18396（ID `50621075100`，代码 HEAD `74ff0ba5ce88eb6efe9d291ed51931b35a37c95b`）后续已结束为 `cancelled`，Jobs 仍为空；没有 Test/Vet 日志，不能作为解析修复的通过或失败证据。
- 当前 `main` 文档 HEAD 为 `b8e58f0b0715e03f06252bc0db80bbf62407bb48`，尚未查询到对应 push run。不要通过无关代码改动反复触发 CI；待出现可执行 run 后再验证 CSS transform 修复及完整测试。
- **状态：L2399 源码修复已提交、CI 未验证；P0 仍阻塞。** 下一步仍是恢复可执行的精确 HEAD Test/Vet，而非继续叠加新协议实现。


## L2401 — Mask 引用作用域未入账修复（2026-12-20）

- 重新检查 Run #18389 的超时堆栈与引用深度失败用例后，定位到 `renderNode` 的 Mask 分支：代码检查了 `budget.maskStack[ref]`，但从未将当前 Mask ref 写入该 map，也未在退出时释放。
- 该缺口使 Mask 自循环检测失效，且 `activeSVGReferenceDepth` 无法统计正在渲染的 Mask 层；因此跨 use/ClipPath/Mask/Filter/Pattern 的共享深度保护会漏算 Mask，相关深度边界测试失败，并可能使递归引用链持续展开。
- 已在同一 Mask 分支加入 `budget.maskStack[ref] = true` 与 `defer delete(budget.maskStack, ref)`，覆盖完整 Mask 子树渲染生命周期；沿用 `engine_viewport_test.go` 现有 Mask 深度与嵌套回滚测试，没有新建测试文件。
- 提交：`7ce4e4e`（`fix: track active SVG mask reference scopes`）。
- **状态：明确代码缺陷已修复，待最新 HEAD CI 验证。** 不把历史 #18389 的失败直接当作当前结果；下一步检查同一提交的 Test/Vet，重点观察 `TestMaskReferenceRejectsDepthAtSharedBoundary`、`TestNestedMaskReferenceStackUnwindsAfterDescendantFailure` 与交替引用链测试。
- SVG 协议覆盖率暂不增加；P0 的其余 viewport/use、ClipPath、foreignObject 问题仍未关闭。继续在 `engine_viewport_test.go` 中按模块归并测试。


## L2402 — 共享引用深度计数二次审计（2026-12-20）

- 对照历史失败用例重新检查当前 `engine.go` / `filter.go`：ClipPath 分支在进入资源子树前调用共享深度检查，并通过 `enterSVGReferenceStackWithBudget(clipStack, ref, budget)` 登记及释放 ClipPath 作用域；Filter 分支也通过 `budget.filterStack` 做循环检测、共享深度检查和 defer 清理。两者当前源码均存在作用域登记逻辑。
- `activeSVGReferenceDepth` 会合并 use、clipPath、mask、filter 和 contextual Pattern 的活动层数。Mask 分支此前未登记活动引用，导致跨类型组合时 ClipPath/Filter 检查看到的深度偏小；`7ce4e4e` 修复该公共计数输入后，应优先重新验证相关历史失败用例，而不是重复改写已有正确的 ClipPath/Filter 作用域。
- 当前精确 HEAD `41f0a30f34eddd676a4b82e8cb8d2c8d247af92a` 的 Run #18403（ID `50621391242`）仍为 `pending` 且 Jobs 为空；没有新的 Test/Vet 证据。本地运行也受执行环境 DNS/网络限制，未能完成。
- **状态：源码审计完成；Mask 修复、共享深度边界及交替引用链仍待可执行 CI 验证。** 在取得结果前不标记 P0 关闭，不宣称协议覆盖率 100%。


## L2403 — Mask 引用统一作用域前移（2026-12-20）

- 二次检查 `renderNode` 的 Mask 分支时发现：Mask ref 在分支入口先通过手动 `maskStack[ref]` 登记；随后到真正渲染目标子树时，又调用 `enterSVGReferenceStackWithBudget` 对同一 ref 再登记一次。虽然 map 键不会重复计数，但活动作用域分散在两个位置，且 bounds / transform 解析阶段没有纳入 helper 的 `activeReferenceScopes` 统一计数。
- 已将 `enterSVGReferenceStackWithBudget(budget.maskStack, ref, budget)` 前移到 Mask 分支入口，覆盖循环检查之后的 bounds 计算、transform 解析、临时图层分配及目标/Mask 内容渲染；移除原来靠近 `renderNode(layer, ...)` 的重复登记。defer 在整个 Mask 处理返回时统一释放。
- 沿用 `engine_viewport_test.go` 中的共享深度边界、Mask 栈回滚、交替 use/ClipPath/Mask/Filter/Pattern 引用链和逐层失败回滚测试，没有新建测试文件。
- 代码提交：`18137d8`（`fix: scope mask references across resource processing`）。
- **状态：作用域统一修复已提交，待精确 HEAD Test/Vet 验证。** 上一轮精确 HEAD `8b554d30e318f0e04dc2a70c6a2f40e629fc9f2e` 的 Run #18404（ID `50621640807`）仍为 pending 且 Jobs 为空；本轮代码提交后的 CI 尚待查询。SVG 协议覆盖率仍不得标记为 100%。


## L2404 — 恢复 Main 分支 CI 调度（2026-12-20）

- 检查当前 .github/workflows/go.yml 发现 workflow 级 concurrency.cancel-in-progress 实际仍为 false，与此前 L2291 记录的“已改为 true”不一致。该设置可能让旧的同组 main 验证运行长期占住并发槽，导致新提交仅显示 pending 且 Jobs 为空。
- 已将其修正为 true。保留 main push / PR / 手动触发、同一 concurrency group、go test ./...、go vet ./... 和诊断 artifact；不改动测试命令、不屏蔽失败、不降低质量门槛。此 workflow 仅做验证，没有部署/发布步骤。
- 代码/CI 配置提交：7fcf4e3（ci: let newer main validation supersede stale runs）。
- 验证状态：需要检查新 HEAD 的 Actions 是否获得 runner，以及旧队列是否被新运行替代。设置修改本身不代表 CI 已恢复或测试通过。
- 协议验收：不增加任何 SVG 1.1/2 覆盖率或条款验收状态。先恢复精确 HEAD 的 Test/Vet 证据，再继续修复已观察到的功能失败。

## L2405 — 将交替 SVG 引用深度边界测试改为有界二分搜索（2026-12-20）

- 复核 Run #18413 的 Test 长时间未结束后，定位到 `TestAlternatingSVGReferenceChainRejectsImmediatelyBeyondBoundary`：该测试逐层调用真实 `Render`，最多扫描 1 到 `maxSVGReferenceDepth=256` 的所有链长，且每次重新构造并渲染整条 use/ClipPath/Mask/Filter/Pattern 引用链。
- 保留真实渲染的已接受下界与拒绝上界，并将线性扫描替换为二分搜索；仍验证相邻接受/拒绝边界、接受链末端红色像素、拒绝后再次接受的状态恢复。复杂度从最多 O(N) 次完整渲染降为 O(log N)，没有放宽深度限制或跳过行为断言。
- 修改仅在既有 `engine_viewport_test.go`，未新增测试文件。
- 提交：`b048d2ab3bb30574d021d6c030248c790d1d199a`。
- **状态：测试成本优化已提交；等待该精确 HEAD 的 Actions Test/Vet。** 旧 HEAD Run #18413 的状态不能替代新提交验证；若新 run 仍长时间停留在 Test，继续从诊断日志定位下一个耗时用例。
- SVG 1.1 / SVG 2 协议覆盖率及条款验收状态不变。

## L2406 — 径向渐变焦点半径的 SVG 1.1 / SVG 2 渲染对照（2026-12-20）

- 复核 `gradient.go`：SVG 1.1 profile 通过 `svg11FocalPointRelocation` 将采样用的 `fr` 归零；SVG 2 保留解析得到的 `fr`。既有测试覆盖了版本配置标志和 SVG 1.1 焦点位置迁移，但没有对同一份含 `fr` 的 SVG 文档进行双版本公共 `Render` 像素对照。
- 在既有 `gradient_test.go` 增加 `TestRenderRadialGradientFocalRadiusDiffersBySVGVersion`：同一径向渐变设定 `fr=5`，在焦点圆与外圆之间的采样点比较两个版本；SVG 2 使用非零焦点半径得到红色占优的插值，SVG 1.1 忽略该属性、从零半径焦点采样得到蓝色占优的插值。初稿曾选在 SVG 2 焦点圆内，复核算法后将采样点移至圆间区域，以确保两种版本的预期结果有明确区分。
- 未新增测试文件；本次只增加测试，不改生产实现。该测试尚未执行，不能记录为通过。
- 提交：`0ffee0bc336ba38c5f5410b6d2f435236a3053d3`。
- **状态：版本差异回归已补充，等待精确 HEAD Actions。** P0 仍未关闭；SVG 1.1 / SVG 2 条款覆盖率和已验证覆盖率均不增加，直至 Test/Vet 与独立渲染对照完成。


## L2409 — 修复 Gradient 极端尺度采样测试的零值变换夹具（2026-12-20）

- Run #18421（ID `50626261339`，HEAD `42b11cdef2396fe123f9872647f7fb2ba292f99d`）完整 Test 日志显示，测试在 64.993 秒后失败；Vet 通过。末尾 `TestLinearGradientSampleAvoidsSquaredLengthOverflowAndUnderflow` 对 `g.sample(...)` 的 nil 结果调用 `color.NRGBAModel.Convert`，触发 panic。
- 检查 `svgGradient.sampleWithBounds`：采样路径会将 `g.transform` 合入坐标矩阵并求逆。该测试直接构造 `svgGradient`，却省略 transform 字段，得到 Go 零值矩阵；这不是规范中的默认渐变变换（应为 identity），导致矩阵奇异、采样返回 nil。解析器创建的生产渐变会初始化有效变换。
- 已在既有 `gradient_test.go` 的极端尺度采样 fixture 显式设置 `transform: identity()`，保留 1e-200、1 和 1e200 三种尺度断言；未修改生产采样逻辑、未新增测试文件。
- 提交：`a797b361015a3347ccc614468bc0313fbbcaed3c`。
- **状态：测试 fixture 修复已提交；新 HEAD Test/Vet 待 CI 验证。** 此修复仅移除错误夹具引发的 panic，不关闭日志中其他失败簇，不增加 SVG 1.1 / SVG 2 协议覆盖率。


## L2413 — Exact-main CI failure audit and coverage freeze (2026-12-20)

- Exact `main` HEAD `230a94835dc9e8c8d62f92e85bf00b505ce2df50` completed GitHub Actions Run #18435 (ID `50628176160`). The Test step failed after 78.357 seconds; Vet completed successfully; diagnostics artifact ID `17366318591` was downloaded and inspected.
- The failure report contains multiple independent-looking clusters: BackgroundAlpha/BackgroundImage snapshots and scope publication; ClipPath and nested viewport clipping/mapping; Filter/Lighting raster behavior and allocation/error paths; Gradient/CSS cascade and computed geometry; opacity/conditional processing; image sizing, overflow and preserveAspectRatio. A panic also occurs in `TestImageInlineCascadeInheritedConstraintsAndVariables` at `image_element_test.go:4608`, which currently obscures the intended assertion. These are triage groups, not confirmed shared root causes.
- The workflow currently uses `concurrency.cancel-in-progress: true` (latest-main-run-wins); this matches the latest-commit priority change in `230a948`. Keep the existing Test/Vet commands and diagnostics artifact. Do not change CI pass criteria or infer a pass from Vet alone.
- **Status:** P0 blocked; Test FAIL / Vet PASS. No SVG 1.1 or SVG 2 clause is promoted to accepted, and no protocol coverage percentage is increased. The latest failures overlap earlier unresolved clusters, so adding more feature scope before reducing the baseline failures would make the verification signal worse.
- **Next:** (1) triage the earliest Background scope/snapshot failures against `background_filter_inputs.go` and the nested viewport path; (2) fix one confirmed root cause at a time and add/adjust tests in existing module files; (3) guard the image sizing regression test so it reports a useful failure instead of panicking, without masking the production defect; (4) rerun focused module tests, then exact-HEAD `go test ./...` and `go vet ./...`; (5) resume P1/P2 clause work only after the baseline is stable. Keep all work on `main` and avoid extra commits while an exact-head run is active.


## L2414 — 修正 Image CSS 测试节点定位并等待精确 HEAD CI (2026-12-20)

- Run #18435 的 `go-test.log` 进一步确认 `TestImageSizingCascadeAndConstraintRendering` 与 `TestImageInlineCascadeInheritedConstraintsAndVariables` 在解析树中直接取 `root.children[0]`，但文档先声明 `<style>`，该节点实际为样式节点而非目标图形元素；后者随后访问不存在的子节点并 panic。
- 已在现有 `image_element_test.go` 将两个测试的节点定位调整为 `<style>` 之后的 `<image>` / `<g><image>`，并增加结构断言，避免错误节点被静默使用。提交：`396345848d0e5cc96cb27c6817d16b9ecdc60080`。没有新增测试文件，也未修改生产渲染逻辑。
- 该修复只处理测试夹具错误，不代表 Image 功能实现正确；Run #18435 中 image overflow、intrinsic sizing、preserveAspectRatio 等真实像素失败仍保留为待修项。
- **状态：测试定位修复已提交；该提交的 Actions 查询尚未返回 workflow run / status，故仍为待 CI。** P0 仍未通过，SVG 1.1 / SVG 2 覆盖率与接受条款均不增加。
- **下一步：** 取得包含 `3963458` 的精确 HEAD CI；随后先处理 Background scope / snapshot 的共享失败簇，再按 ClipPath/viewport、Filter/Lighting、Gradient/CSS、Image 几何分组修复。所有同模块用例继续归并在现有测试文件中。


## L2415 — 保留正在执行的 Main CI 验证 (2026-12-20)

- Run #18438（HEAD `396345848d0e5cc96cb27c6817d16b9ecdc60080`）在 Test step 执行期间被后续文档提交触发的 Run #18439 取消；Vet 当时仍在执行。取消不是测试失败，也不是通过，但它再次证明 `cancel-in-progress: true` 会丢失完整验证证据。
- 已将 `.github/workflows/go.yml` 恢复为 `cancel-in-progress: false`。保留完整 `go test ./...`、`go vet ./...` 和诊断 artifact；不改变任何测试门槛。后续待运行任务仍可被同组更新的 pending run 替换，但已经启动的 run 不应被文档提交中断。
- **状态：CI 调度修复待新 HEAD 验证。** 不将 Run #18438 的取消计作结果；P0 仍阻塞，SVG 1.1 / SVG 2 覆盖率不变。
- **下一步：** 等待本次配置修复提交的精确 HEAD Actions 运行，期间不再推送无关文档/代码提交；读取 Test/Vet 结果及失败日志后再处理真实代码问题。


## L2416 — Exact-head CI failure triage and percentage-use fixture repair (2026-12-20)

- Exact main HEAD `7088575b9f125f8e8d2f142b513d8c3c19c5a43b` Run #18446 completed with Test FAIL (115.997s) / Vet PASS. Failures remain across Background Inputs/backdrop publication, ClipPath, nested SVG/viewport, Pattern, Gradient and `use` rendering.
- Fixed a test-only panic in the existing `use_test.go`: the percentage-dimension fixture contains `defs` and `use` as its two root children, but indexed them as if a leading style element existed. The test now asserts the tree shape and uses the correct child indices. Commit `aebdc3f97222a6253423a572bc8f255eb1ce87da`; Run #18447 is queued and not yet evidence of success.
- P0 remains blocked. This fixture correction does not resolve the renderer failure clusters and does not increase SVG 1.1/SVG 2 coverage or verified-coverage percentages.
- Next: await exact-HEAD #18447, verify panic removal, inspect all remaining failure groups and fix one confirmed module-level cause at a time. Keep tests consolidated in existing module files.


## L2418 — Repair absolute-length Use fixture indexing after Run #18460 (2026-12-20)

- Run #18460 (HEAD `6057e7245253a8b44c05b4d9e816f6fb2991ffcd`) completed with Test FAIL / Vet PASS. Its test log reports 2,121 top-level failure headings across Background, Filter, ClipPath, Pattern, Gradient, Use, and Viewport areas, followed by a panic in `TestUseXMLGeometryCustomPropertiesAbsoluteLengthsAndTransformedBounds` at `use_test.go:5518`.
- The panic was a fixture-indexing defect: the parsed root has `defs` at `root.children[0]` and the referencing `use` at `root.children[1]`; the test incorrectly indexed `root.children[1].children[0]` and `root.children[2]`.
- Corrected the grouped test in the existing `use_test.go`; commit: `dd4c2cf95a3188885704f2e98f135312c179df86`. No new test file was added.
- Exact-HEAD push workflow lookup for `dd4c2cf` has not yet returned a run. This repair is authored, not CI-verified. All other failure clusters remain open; do not treat this fixture repair as a product-code fix or advance protocol coverage.
- **Next:** obtain exact-head Test/Vet results; use the diagnostics to triage the highest-impact common failure roots (especially Filter/Background scope and ClipPath geometry) before adding further feature scope. Keep tests grouped in existing module files.


## L2419 — Restore legacy bare-root SVG namespace compatibility (2026-12-20)

- Failure triage found that many existing render fixtures intentionally use the library's legacy shorthand `<svg>...</svg>` without an `xmlns` declaration. The parser retained empty `namespaceURI` for those unqualified nodes; namespace-sensitive geometry/resource helpers then treated them as non-SVG, contributing to broad rasterization failures (for example, the basic-shape regression).
- Updated `parseSVG` to synthesize the SVG default namespace only when the root is an unqualified `svg` element and no default namespace declaration exists. Explicit `xmlns=""` remains a namespace reset; foreign-prefixed elements retain their expanded namespace identity.
- Extended the existing `TestParseSVGRetainsLegacyNoNamespaceDocumentCompatibility` in `xml_test.go` to assert normalized namespace identity and a successful rendered pixel. No new test file was added.
- Commit: `7a7414b2088545547cf82401fb91aba729d6c42e`. Run #18463 targets this exact HEAD but is currently pending behind Run #18461; runtime result is not yet available.
- This is a compatibility fix, not a declaration of SVG conformance. No protocol coverage percentage is advanced until exact-head tests/vet and independent reference comparisons pass.
- **Next:** inspect Run #18461 and #18463, verify the Use panic is gone and quantify which namespace-sensitive failures are resolved; then isolate remaining common failure roots (Background/Filter, ClipPath, CSS color/transform, path geometry) one module at a time.


## L2420 — Re-triage exact-head CI and isolate Marker crash (2026-12-20)

- Run #18461 exact HEAD `dd4c2cf95a3188885704f2e98f135312c179df86`: Test FAIL, Vet PASS. The captured log contains 4,240 top-level/subtest `--- FAIL: Test...` headings; the largest clusters include Background/Filter and Marker/Path. Three Marker test cases report renderer panics with `index out of range [0] with length 0`, including `TestPolygonMarkerEndUsesClosingVertex` (`marker_test.go:1082`) and two cases around `marker_test.go:4379`. Artifact: `17371107933`.
- The prior Use fixture panic is no longer present in the extracted Run #18461 panic lines; do not infer that all Use behavior is fixed.
- Marker code audit confirms the polygon path intentionally appends its first point to model the implicit closing segment and supplies nil analytic tangent arrays; `renderMarkers` has fallback geometric tangent logic. The exact panic site is not exposed by the public error wrapper, so no speculative code change was made. Next diagnosis must capture a stack or isolate the minimal failing marker fixture before modifying the algorithm.
- Run #18463 for `7a7414b` was cancelled by a newer push. Run #18464 for `a65dfac52e820b49915acd87b8c3d4d9cb13665d` was observed still in Test at last poll; its live job log endpoint was not yet available. Await exact-head evidence before evaluating the namespace compatibility patch.
- **Next:** obtain Run #18464 completion and compare its failure clusters against #18461; isolate Marker polygon panic separately from orientation correctness; then address common Background/Filter failures. Keep all Marker regression cases in `marker_test.go`; no protocol coverage is advanced from failed runs.


## L2421 — Add temporary panic-stack diagnostics for Marker crash (2026-12-20)

- Run #18461 failure evidence isolates runtime panic to Marker rendering: `TestPolygonMarkerEndUsesClosingVertex` and the rect/polygon subtests of `TestRenderClosedBasicShapeMarkerEndUsesStartSeam` report `index out of range [0] with length 0`. Other Marker tests fail endpoint placement and closed-seam orientation assertions.
- The public `Render` recovery currently suppresses the stack, preventing source-level diagnosis from CI logs. Added temporary `runtime/debug.Stack()` output to the wrapped `ErrRenderPanic` error; commit `56e08b9a82a7c5accc436a67f060bdebe80e0a58`, Run #18466 queued.
- **Temporary diagnostic only:** do not retain stack traces in public errors. Once the failing frame is identified, fix the underlying indexing/geometry defect, add a regression in `marker_test.go`, then remove the `runtime/debug` import and stack output in a follow-up commit.
- Run #18464 (namespace patch HEAD `a65dfac`) remained in progress at the last poll; Run #18465 (roadmap-only HEAD `8e7ad26`) was pending. Their results must be checked separately; a newer push may cancel them.
- **Next:** inspect #18466's exact-head test output and stack; correct only the demonstrated root cause; rerun Marker tests and full CI; then audit closed-path start/end tangents and zero-length segments. Do not advance SVG protocol coverage until exact-head CI and reference comparisons pass.


## L2422 — Fix closed Marker tangent fallback bounds panic (2026-12-20)

- Run #18467 exact source (diagnostic ancestor 56e08b9, HEAD 3d19ed4a136ca8b816e0563dde806dcc776cfb62) completed Test FAIL / Vet PASS. The captured stack proves the panic at marker.go:54 in markerOrientation, reached by TestPolygonMarkerEndUsesClosingVertex and the closed basic-shape marker-end cases.
- Root cause: when a closed endpoint has no analytic outgoing tangent array (Polygon/Rect fallback path), the wraparound loop used i < index but indexed outgoing[i] without also requiring i < len(outgoing). With nil/empty tangents this panicked.
- Fixed the loop bound to i < index && i < len(outgoing) and added TestClosedMarkerOrientationWithMissingOutgoingTangentsDoesNotPanic to the existing marker_test.go. No new test file.
- Removed temporary runtime/debug.Stack() output and restored the stable public ErrRenderPanic message format in the same change.
- Run #18467 still has 4,214 test failure headings; this targeted fix addresses the demonstrated panic only. The remaining Marker orientation/raster assertions and Background/Filter/ClipPath/Pattern/Gradient/Use failures remain open.
- Status: code + focused regression committed; exact-HEAD CI is pending. No SVG protocol coverage percentage is advanced.
- Next: verify the panic regression on exact HEAD; then fix the independent closed-seam tangent selection and marker placement failures one proven group at a time. Keep Marker tests in marker_test.go.


## L2423 — Use the SVG vertex tangent bisector for closed endpoint markers (2026-12-20)

- Audit of the existing Marker regression suite found an independent logic defect after the panic fix: markerOrientation selected only the outgoing tangent for marker-start and only the incoming tangent for marker-end, even when both tangents exist at a closed subpath seam.
- Existing regression cases in marker_test.go (including L468/L469 and closed-seam wrap tests) specify the bisector of incoming and outgoing unit tangents for a vertex with both directions. Open endpoints remain correct because they naturally have only one available tangent.
- Removed the position-specific tangent selection and consistently compute the bisector when both tangents are available; opposite directions retain the existing incoming-tangent fallback.
- Existing tests remain colocated in marker_test.go; no additional test file is created.
- Status: implementation committed; Run #18469 for the preceding panic fix was still pending behind #18468 when this change was pushed, so the new exact-HEAD CI run is the required validation for both changes. SVG protocol coverage is not marked complete.
- Next: validate exact HEAD; then isolate remaining Marker raster/placement failures separately from tangent math.


## L2424 — Run #18470 audit and image sampling repair (2026-12-20)

- Exact HEAD `e8d386c3115c3bc68a9fc09c91204397f5e096d1` (Run #18470 / `50639763508`) completed **Test FAIL / Vet PASS**. The marker tangent changes no longer produced the earlier closed-path panic in the reported failures; remaining failures span Use instance clipping/viewport transforms, viewBox and preserveAspectRatio expectations, XML namespace/base resolution, and image sampling.
- The image sampling failure group was isolated to two independent defects in `image_element.go`: SVG-local sampling coordinates were incorrectly treated as absolute `image.Image` coordinates for non-zero Bounds.Min, and the interpolator quantized 16-bit premultiplied channel values through 8-bit `color.RGBA`.
- Fixed the coordinate convention for nearest-neighbor and bilinear sampling: clamp local coordinates to [0,Dx) × [0,Dy), and apply Bounds.Min only when calling `src.At`. Bilinear output now uses `color.RGBA64` to preserve full 16-bit channel precision.
- Added `TestBilinearImageColorPreservesRGBA64PrecisionAndNonZeroBounds` and retained the existing fuzz seed coverage in `image_element_test.go`. No new test file.
- Commits: `4d7cce4` (16-bit precision), `97e6440` (local coordinate mapping), `33e10f1` (regression coverage). Exact-head CI for these follow-up commits is pending; do not mark this group complete until its fuzz seeds and full suite pass.
- **Next:** verify the image fix on exact HEAD; then isolate XML namespace/base failures from SVG viewport parser expectation conflicts, and continue Use clip-instance state debugging. SVG 1.1/SVG 2 clause acceptance and verified coverage percentages remain frozen.


## L2425 — Image-local sampler regression matrix and viewport test audit (2026-12-20)

- Added `TestNearestNeighborImageColorUsesLocalCoordinatesWithNonZeroBounds` to the existing `image_element_test.go`. It covers local origin, second pixel, and both edge clamps for an image whose Bounds.Min is negative/non-zero. No new test file.
- The existing bilinear fuzz target explicitly compares local sampler coordinates against absolute source pixel access; the RGBA64 regression checks preservation of 16-bit premultiplied channels.
- Audited the current viewBox implementation in `engine.go`: negative extents are treated as an absent viewBox; zero extents remain present and disable rendering; `preserveAspectRatio=none` ignores optional meet/slice. The corresponding parser and nested viewport cases are now represented in `viewbox_parser_test.go`.
- Latest known exact-HEAD workflow `50640653293` (HEAD `a7afd2b`) remained queued/pending without jobs when inspected; earlier workflow `50640546565` was still running an older commit and cannot validate the later commits. New nearest-neighbor regression commit `146aa59` has its own CI pending.
- **Status:** sampler changes are committed but not accepted until the newest HEAD's complete test, vet, and race jobs finish. XML namespace/XML Base and Use/Background/Filter failures remain open; no coverage percentage is advanced.
- **Next:** inspect exact-head CI for `146aa59`; use the failing XML fixtures to isolate namespace-scope resolution and XML Base behavior; then address Use instance viewport/clip state and Background/Filter scope lifecycle. Do not rewrite parser expectations to mask production failures.


## L2426 — XML reserved-prefix conformance fixture repair (2026-12-20)

- Corrected `xml_test.go`: XML namespace URI cannot be rebound to an alias prefix, so the former alternate-prefix acceptance test now asserts rejection.
- Corrected the XML Base inheritance fixture to use the reserved `xml:base` spelling rather than an illegal alias.
- No production parser change was necessary: `validateXMLAttributes` already enforces this reserved namespace rule.
- **Status:** fixture correction committed; exact-head CI pending. No coverage percentage change.
- **Next:** inspect the running Image sampler workflow and the current HEAD workflow, then continue XML Base URI-reference edge cases and Use/Background/Filter failure clusters.


## L2427 — XML Base URI-reference regression coverage (2026-12-20)

- Added `TestAssignEffectiveBaseURIsResolvesAbsoluteAndQueryReferences` to the existing `xml_test.go`.
- The grouped cases cover an absolute root base with query/fragment, a parent-relative directory reference, query-only and fragment-only descendant references, and an empty reference inheriting the parent base.
- No production URI resolver change was made: the current implementation delegates URI-reference resolution to Go's `net/url` `ResolveReference`; this test records the expected behavior before considering any production adjustment.
- **Status:** regression coverage committed as `b77e8de`; exact-head CI pending. Protocol acceptance and coverage percentages remain unchanged.
- **Next:** await exact-head CI, then use actual failing XML Base and namespace cases to guide production fixes; continue Background/Filter and Use failure triage.


## L2428 — CI #18475 failure triage and XML Base follow-up (2026-12-20)

- Run #18475 (`50640867969`, code HEAD `146aa59`) completed **Test FAIL / Vet PASS**. This run predates the XML Base regression matrix commit `b77e8de`; it cannot validate that new test.
- The test log exposes multiple independent failure clusters, not one shared failure: BackgroundAlpha/BackgroundImage scope publication, snapshot/cache lifetime and allocation rollback; composed nested-SVG background-region mapping; Filter input/result and mask/clip composition; ClipPath transforms and Use-instance geometry; Pattern/feImage contextual rendering.
- Example diagnostics include transformed-region pixels leaking outside the expected region, missing or stale BackgroundAlpha values across siblings, incorrect completed-group backdrop publication, and allocation-failure paths unexpectedly succeeding. These are implementation failures and remain open; do not weaken the expected tests to silence them.
- Added XML Base query/fragment/empty-reference regression coverage in `xml_test.go` (`b77e8de`). Its workflow `50641163096` was still running when inspected. The latest documentation HEAD workflow `50641188915` was pending without jobs.
- **Status:** no new protocol clause accepted and no coverage percentage advanced. Vet passed on the older run; package tests failed.
- **Next:** obtain exact-head CI for `75afe4f`; then isolate the first BackgroundAlpha region/publication failure using the smallest failing fixture before touching scope ownership, and separately track ClipPath/Use geometry. Avoid broad refactors until one reproducible root cause is established.


## L2429 — XML Base relative resolution and namespace reset corrections (2026-12-20)

- CI `50641163096` for `b77e8de` completed **Test FAIL / Vet PASS**. The newly added XML Base query/fragment cases did not fail; existing failures showed (a) the relative-base test expectation for an inherited child was one directory too high, and (b) relative-only XML Base resolution incorrectly acquired a leading slash when resolving `assets/` + `../shared/`.
- Updated the inherited-child expectation to `https://example.test/docs/shared/`; added relative-path-aware resolution in `resolveXMLBaseReference` while retaining `net/url` resolution for absolute bases and absolute references.
- Corrected XML namespace representation: SVG elements retain their local `name` for renderer dispatch and their namespace URI in `namespaceURI`; unqualified descendants after an SVG default-namespace reset are now explicitly marked `foreignNamespace` and skipped by rendering rather than being renamed to a synthetic `{}` expanded name.
- Added a render regression ensuring a no-namespace subtree cannot paint as SVG after `xmlns=""`.
- Commits: `9d48690` (relative XML Base resolution), `c3a9c9a` (correct inherited-base expectation), `00e44c0` (namespace reset rendering guard), `d0f500a` (namespace identity test alignment), plus the default-namespace render regression.
- **Status:** source/test changes committed; exact-head CI pending. No protocol coverage percentage advanced.
- **Next:** verify these XML fixes at one exact HEAD, then isolate BackgroundAlpha publication/region failures and ClipPath's first failing geometry case.


## L2430 — Fix XML Base resolver build break (2026-12-20)

- Exact-head CI for `66a5436` (`50641774739`) failed before running package tests because `resolveXMLBaseReference` used `path.Clean` / `path.Join` without importing the standard-library `path` package. The same compile error caused `go vet` to fail.
- Added the missing `path` import in `uri.go` (`841e7cd`). This is a compile fix only; it does not establish XML Base conformance.
- **Status:** fix committed to `main`; exact-head CI pending. The previous run's test/vet failure was a build failure, not a runtime regression result.
- **Next:** verify the new HEAD builds, then inspect actual XML Base, namespace, BackgroundAlpha and ClipPath test failures independently.


## L2431 — Preserve namespace identity in ClipPath shadow geometry (2026-12-20)

- Prior CI diagnostics showed ClipPath interiors fully transparent across basic shapes, objectBoundingBox mapping, transforms, and nested clipping.
- Root cause: `clipGeometryNode` cloned only local names and attributes, dropping `namespaceURI`. SVG presentation-attribute and geometry-property applicability checks then treated cloned `rect`/`circle` nodes as non-SVG, so geometry and fill attributes were ignored.
- Updated the clone to preserve namespace identity, foreign-namespace state, effective/document base URIs, text state, and source ancestry; cloned descendants now point to their cloned parent.
- Existing consolidated ClipPath tests in `clip_test.go` exercise the behavior; no new test file added.
- **Status:** fix committed as `dbb122e`; exact-head CI pending. Coverage acceptance remains frozen until CI confirms the regression matrix.


## L2432 — Correct ClipPath clone base-URI field types (2026-12-20)

- Exact-head CI for `1e88b35` caught a compile error in the new `clipGeometryNode` clone: `svgNode.effectiveBaseURI` and `documentBaseURI` are strings, not `*url.URL`.
- The clone now copies these immutable string values directly. Namespace and parent-chain preservation from `dbb122e` is unchanged.
- **Status:** compile correction committed as `9e6609b`; awaiting exact-head test and vet results. No coverage increase.


## L2433 — Reconcile latest ClipPath clone checkpoint and exact-HEAD CI (2026-12-20)

- Current branch: `main` only. Exact inspected HEAD: `3296276f0f96554da7b09b6d01ebc5f8c49e205d` (`test: cover ClipPath geometry clone XML context`).
- The previous ClipPath clone change first failed CI at `1e88b35` because the clone copied string base-URI fields using an incorrect pointer type. The type correction is committed as `9e6609b`; the grouped XML-context regression is committed as `3296276` in the existing `clip_test.go`.
- Run #18501 (ID `50642697088`) targets `9e6609b` and was still in Test at the latest inspection; it does not validate the current HEAD. Run #18504 (ID `50643027112`) targets exact HEAD `3296276`, is pending, and has no assigned jobs. Run #18500 for `1e88b35` completed Test FAIL / Vet FAIL; it is a prior compile/type failure, not evidence about the corrected source.
- No local Go toolchain execution is available in this GitHub connector workflow. Do not claim gofmt, compile, `go test ./...`, `go vet ./...`, race/resource checks, or independent-renderer acceptance until exact evidence exists.
- **Status:** ClipPath clone source/test correction committed; exact-head CI pending. P0 remains open; no SVG 1.1/SVG 2 clause is promoted to verified and no coverage percentage changes.
- **Next:** inspect #18501 and #18504 job/log outcomes. If #18504 fails, classify compile errors separately from test assertions, repair the demonstrated root cause, keep ClipPath tests in `clip_test.go`, and continue development without treating the failed run as a reason to stop.


## L2434 — Correct preserveAspectRatio attribute semantics and align namespace tests (2026-12-20)

- Run #18501 exact HEAD `9e6609b` completed Test FAIL / Vet PASS with 3,895 failure headings. The log contains several independent clusters (Background/Filter scope and allocation, ClipPath/Use/viewport transforms, Marker/Pattern/Gradient, and XML). Do not compress these into a single defect or infer that a broad module is accepted.
- Three XML namespace tests still expected the old expanded-name string representation for no-namespace elements and expected foreign/no-namespace subtrees to raise `ErrUnsupportedElement`. The current parser deliberately keeps local element names separate from `namespaceURI` and `foreignNamespace`, while `renderNode` ignores foreign namespace subtrees. Updated the existing `xml_test.go` tests to assert namespace identity and ignored rendering, including restoration of the SVG default namespace after a nested `xmlns=""`. Commit: `ee36b52`.
- A separate viewport matrix failure exposed that `computedPreserveAspectRatio` read through `styleProperty`, causing the XML attribute to fall back to `xMidYMid meet` for every alignment. SVG 2 §8.7 defines `preserveAspectRatio` as an attribute, not a presentation attribute/CSS property. The helper now reads `n.attrs["preserveAspectRatio"]`, validates the attribute, and uses the initial value for absent/invalid values. Added grouped tests proving CSS declarations with the same spelling are ignored. Commits: `f79d757` and `5dbde8d`.
- Run #18504 (HEAD `3296276`, before the namespace and preserveAspectRatio fixes) was still in Test at latest poll. Run #18509 targets current code HEAD `5dbde8d` and is pending with no jobs assigned; #18508 was superseded/cancelled before execution. Exact-head acceptance is pending.
- **Status:** XML test semantics and preserveAspectRatio attribute handling corrected in source/tests; no test/vet pass claimed. P0 remains open, SVG 1.1/SVG 2 verified coverage percentages unchanged. Next: obtain exact-head CI, assess whether the preserveAspectRatio correction collapses the viewport/Use/ClipPath failure cluster, then isolate the remaining first failing Background/Filter and Marker cases independently.


## L2435 — Correct preserveAspectRatio conformance tests; CI remains open (2026-12-20)

- Inspected exact-head Run #18510 (`129beb5`): Test failed, Vet passed, with 3,881 failure headings. The log showed the previous `engine_viewport_test.go` suite expected root and nested `preserveAspectRatio` to participate in CSS selectors, inline declarations, !important, CSS-wide keywords, and inherited computed values. These expectations conflict with SVG 2 §8.7, which defines `preserveAspectRatio` as an XML attribute, not a CSS property. W3C sources: SVG 2 §8.7 and rendering/clip model. The helper was corrected in the prior checkpoint; this pass removes the invalid CSS-cascade tests and replaces them with root/nested XML-attribute, CSS-isolation, invalid-attribute fallback, and SVG 2 grammar tests.
- Kept the independent nested SVG default-value/sibling-isolation and nested viewport overflow tests. Did not change the ClipPath child content model: SVG 2 clipping paths are based on paths, text, and basic shapes; nested `svg` is not a valid clip geometry. Existing tests expecting nested `svg` directly under `clipPath` are flagged for separate spec reconciliation rather than loosening conformance.
- Updated the `computedPreserveAspectRatio` comment to accurately describe attribute semantics. Related tests remain grouped in `engine_viewport_test.go` and `viewbox_parser_test.go`; no extra test files added.
- Commit `eddfece` replaces the contradictory CSS-cascade test block; `a864d33` corrects the helper comment. Run #18511 targets `eddfece` and is queued. Current exact main HEAD at documentation checkpoint: `a864d33cc6dccc90f262492a0ed77421bc1d474b`.
- **Status:** source semantics and test expectations now agree with SVG 2 attribute semantics; CI verification pending. P0 remains open. The 3,881 failures from #18510 are not all attributed to this one issue; Background/Filter, Marker, ClipPath, Viewport and other independent failures must be triaged from logs.
- **Next:** inspect #18511 on the exact latest HEAD; compare failed test clusters against #18510, then fix the first independently reproducible implementation defect without weakening spec assertions. Do not advance protocol coverage percentages until tests and external oracle checks pass.


## L2436 — CI failure-cluster triage checkpoint (2026-12-20)

- Re-read the full failing Test job log for Run #18510 (129beb5). The failures are not merely a large count: multiple independent clusters are observable. Background/filter cases fail across backdrop region membership, alpha snapshots, named-result subregions, cache/budget cleanup, nested feImage, mask/clip composition, and painter-order publication; Pattern contextual-cache and nested-viewport interactions also fail. Separate Use/nested-SVG overflow cases fail to paint expected visible overflow, a three-level Use percentage render differs from explicit expansion, clamp() viewport override parsing rejects a valid expression, and XML accepts a surrogate character reference.
- Representative assertions include TestComposedAffineNestedSVGRegionScopesBackgroundAlpha leaking alpha outside its transformed region; TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop producing a different pixel result from the explicit-opacity reference; TestUseNestedSVGViewportOverflowDefaultAndCSSOverrides not painting expected visible overflow; and TestParseSVGRejectsInvalidEntityAndCharacterReferences accepting &#xD800;.
- These observations identify triage targets, not proven common root causes. No broad code change was made from the log alone; avoid speculative changes to complex rendering scopes. The next code pass should reproduce one smallest failing case, inspect its call path, and add/retain its regression in the existing module test file.
- At inspection, Run #18511 (eddfece) remained in progress and Run #18513 for exact current HEAD 5348775 was pending with no jobs. Thus no exact-current-HEAD CI result exists yet. P0 stays **in progress / not passed**; protocol coverage percentages remain frozen.


## L2437 — CSS clamp() viewport override parser fix (2026-12-20)

- Run #18511 (commit eddfece) reproduced `TestUseViewportDimensionOverrideCSSMath/clamp`: valid `clamp(2px, 50%, 12px)` was rejected. Root cause was confirmed in `svgCSSMathParser.primary`: `readBound` returned `(value, ok, false)` while callers destructured `(value, hasBound, ok)`, so every ordinary clamp bound marked the parse invalid. Changed it to return `(value, true, ok)`; the `none` sentinel continues to return `(zero, false, true)`.
- Added adjacent table cases in the existing `use_test.go` for ordinary clamp bounds, missing lower bound, missing upper bound, and both bounds `none`. No new test file.
- Commits: `4b8cb56` implementation; `f6dabe0` regression coverage. CI for these commits is queued/pending at this checkpoint; do not mark the fix verified until the matching test job completes.
- This is one isolated failure only. The broader BackgroundAlpha/BackgroundImage, ClipPath/viewport, nested Use and XML failure clusters remain open. P0 remains **in progress / not passed**; protocol coverage percentages remain unchanged.


## L2438 — Exact-head CI failure analysis (2026-12-21)

- Exact HEAD `745203922016fa6026e07313ffc41cab1b3153a7`, Run #18519: Test **FAIL**, Vet **PASS**. The complete Test job log was retrieved and inspected.
- The run contains 3,818 `--- FAIL:` headings (including nested subtests). The failures remain broad and must not be treated as one regression or one root cause. Prominent clusters include BackgroundAlpha/BackgroundImage and nested feImage/pattern snapshot behavior; Use/nested-SVG viewport sizing, overflow, clip intersections and percentage scope; plus the XML surrogate numeric-reference rejection case.
- The targeted `TestUseViewportDimensionOverrideCSSMath` table (ordinary clamp and all three `none` boundary forms) does not appear in the failed test headings. This is evidence that those specific parser regression cases passed in Run #18519, but the full Test job failed and the fix is not an overall CI pass.
- The XML failure is explicit: `TestParseSVGRejectsInvalidEntityAndCharacterReferences/surrogate_character_reference` accepts `<svg id="&#xD800;"/>`. No XML scanner patch is claimed.
- Next: select one independent failure cluster, reproduce and fix its smallest root cause, keep regression tests grouped in existing module test files, then rerun exact-head CI. P0 remains open; do not advance protocol coverage percentages.


## L2439 — Restore project tree after destructive commit (2026-12-21)

- Detected that commit `8dcdb81e2ef93789bc8a74543de2abe7c4b0fc45` removed 279,561 lines, including all Go source/tests, the Actions workflow, README and LICENSE; its tree contained only `docs/`.
- Restored the complete tracked project tree from its verified parent tree `320d154c776394c817f918d97d63db5c650b1972`, while retaining the latest `docs/ROADMAP.md` and `docs/INCREMENTAL_PROGRESS.md` blobs. Recovery commit: `15be2844228f7b3ebb34863fa27af2d53cd48052`, pushed to `main` with an expected-HEAD lease.
- Verified the restored tree contains 150 entries, including Go source/tests, `.github/workflows/go.yml`, README and LICENSE. GitHub Actions Run #18520 targets the recovery HEAD and is queued; exact-HEAD validation is not yet complete.
- The prior Run #18519 (`7452039`) remains Test FAIL / Vet PASS, with 3,818 failure headings. Do not mistake tree restoration for a test pass. Resume by obtaining Run #18520 results, then fix the first isolated failing cluster and keep tests grouped in existing module files.


## L2440 — XML numeric character reference validation (2026-12-21)

- Fixed the XML 1.0 conformance gap where Go `encoding/xml` silently replaced surrogate numeric references (for example `&#xD800;`) with U+FFFD before the existing token-level character validation could inspect them.
- Added a bounded-lookahead streaming reader in `engine.go` that validates numeric character references before passing decoded UTF-8 to `encoding/xml`. Invalid XML 1.0 code points are rejected; valid tab, space and supplementary-plane references remain accepted.
- Added grouped regression tests in the existing `xml_test.go` for surrogate, out-of-range, BMP noncharacter rejection and valid reference acceptance. No new test file was created.
- Commit: `e1a8152fae109aff9d4397d238e35e9d93fa90db` on `main`. Local test execution is not available in this session; exact-HEAD GitHub Actions has not yet reported a result. Coverage percentages remain unchanged pending CI and broader conformance verification.


## L2441 — Bound XML numeric-reference scanning (2026-12-21)

- Follow-up review found the first streaming validator could accumulate a buffer proportional to the caller's requested read size and handled chunk boundaries less explicitly than intended.
- Reworked the reader to emit ordinary bytes in caller-sized chunks, retain only a bounded numeric reference (maximum 21 bytes), and validate the complete reference before forwarding it to encoding/xml.
- Added grouped tests in existing xml_test.go for valid and invalid references straddling the internal 4096-byte bufio boundary. No additional test file created.
- Commit: 483149face7fa5fe321de35b98cfeef0b95cb99e on main. Await exact-HEAD CI before marking validated. Coverage percentage unchanged.


## L2442 — XML numeric-reference lexical compatibility (2026-12-21)

- Removed the arbitrary maximum-length restriction on numeric references. XML permits leading-zero numeric references of arbitrary lexical length; the validator now accumulates the scalar value with constant memory, checks overflow and XML 1.0 character validity, then forwards a canonical equivalent reference to encoding/xml.
- Added regression coverage for long decimal and hexadecimal references with leading zeroes in the existing xml_test.go. This preserves streaming memory bounds without narrowing valid XML input.
- Commit: dc9bf72532ee88fe928618464a96afb31d4ab602 on main. Await CI; no coverage percentage increase claimed.


## L2443 — CI triage checkpoint (2026-12-21)

- Retrieved the completed recovery validation Run #18520 for HEAD 15be284: Test FAILED after 203.084s; Vet PASSED. The log confirms the previously tracked XML surrogate-reference regression (TestParseSVGRejectsInvalidEntityAndCharacterReferences/surrogate_character_reference) and multiple existing rendering regressions in BackgroundAlpha/Filter and Use nested viewport/clip behavior.
- The XML regression is addressed by commits dc9bf72/e8ac871 with a pre-decoder numeric-reference validator; the exact latest-head run #18527 is queued, so this fix is not yet CI-verified.
- Existing rendering failures remain open and are not masked or marked complete. Priority clusters: (1) Use nested SVG viewport/overflow and preserveAspectRatio; (2) per-instance userSpaceOnUse clip transform isolation; (3) BackgroundAlpha sibling snapshots and transformed region bounds; (4) Filter composition.
- No SVG coverage percentage increase claimed. Continue fixing the smallest reproducible cluster and run focused tests plus full go test ./... and go vet ./... before closure.


## L2444 — Standalone geometry bounds resolve use references (2026-12-21)

- CI failure triage exposed a deterministic defect in direct geometry queries: nodeGeometryBoundsWithViewport accepted a nil ID index, then <use href="#..."> instances silently measured as empty even when the referenced target existed in the supplied SVG subtree.
- When the index is omitted, the geometry entry point now builds the document-local ID map once from the supplied subtree. Recursive calls share the map; callers that provide an explicit index retain their existing behavior. Duplicate IDs follow the existing renderer convention: the last traversed element wins.
- Existing grouped regression coverage in engine_viewport_test.go includes referenced SVG affine transforms, preserveAspectRatio, overflow and use viewport geometry. No new test file created. The exact-head CI run is queued; full renderer and BackgroundAlpha/Filter failures remain separate open clusters.
- Commit: e8692264bb3e066be430b9bf0f39037afe74085f on main. No SVG coverage percentage increase claimed.


## L2445 — SVG 2 group content in clipPath (2026-12-21)

- CI log review found clipPath subtrees containing nested <g> were rejected by the SVG 1.1-only child classifier, despite SVG 2 permitting container graphics elements in clipPath content. This blocked inherited clip-rule, descendant overrides, and nested clip-path composition tests.
- Extended the clipPath child classifier to accept SVG <g>. Existing renderNode traversal now handles the group subtree, preserving its inherited style, transform, clip-rule, and nested clipping behavior. Kept SVG 1.1's direct-use target restriction unchanged.
- Existing regression tests in clip_test.go cover nested group inheritance, sibling overrides, and nested group clip intersection. No new test file created. Exact-head CI pending.
- Commit: 8a4e91aed39254e2015901310b1180e6bdf84bb9 on main. No coverage percentage increase claimed.


## L2446 — Reject surrogate numeric references before rune conversion (2026-12-21)

- Exact CI log for Run #18528 (HEAD 6244991) showed the XML numeric-reference validator accepted U+D800/U+DFFF. Root cause: converting a surrogate scalar to Go `rune` and then to `string` replaces it with U+FFFD before XML 1.0 validation, losing the original scalar value. Validation now explicitly rejects U+D800–U+DFFF before conversion.
- The same run exposed an incorrect regression expectation: the bounded validator canonicalizes numeric references (including hex case and leading zeroes), so the chunk-boundary test now compares against the canonical equivalent rather than requiring byte-for-byte lexical preservation.
- Existing `xml_test.go` remains the single location for these grouped tests. Code commit: d9b9937cd6eb5b515e4a78b6fcd44db80b04f1c3 on main. Run #18532 is testing an earlier HEAD; exact-head CI for this fix is pending.
- Run #18528 Test failed and Vet passed. Other rendering failures, especially BackgroundAlpha/Filter, remain open. No coverage percentage increase claimed.


## L2447 — Correct ClipPath content model against CSS Masking (2026-12-21)

- Re-audited the prior L2445 assumption against the current W3C SVG 2 Candidate Recommendation and CSS Masking Level 1 §6.1. The normative ClipPath content model lists descriptive/animation elements, shape elements, text, use, and script; it does not permit a direct <g> container child. SVG 2's rendering overview likewise describes clipping paths as combinations of path, text, and basic shapes. The earlier statement that SVG 2 permits group containers in clipPath was incorrect.
- Reverted direct <g> acceptance in svgClipPathChildIsGeometry. Preserved the valid nested clipping feature by moving the nested clip-path property onto the direct <rect> child, as explicitly allowed by CSS Masking §6.1. Direct <use> reference restrictions remain unchanged.
- Updated the existing clip_test.go regression in place; no new test file. This is a specification-conformance correction, not a coverage-completion claim. W3C references: https://www.w3.org/TR/css-masking-1/#ClipPathElement and https://www.w3.org/TR/2026/CR-SVG2-20261006/single-page.html.
- The exact-head CI for the preceding XML fix was still running when this correction was prepared; the new commit will require its own CI run.


## L2448 — Correct synthetic SVG namespaces and ClipPath fixture conformance (2026-12-21)

- CI #18534/#18535 showed that several direct-AST tests in engine_viewport_test.go and clip_test.go constructed SVG nodes without namespaceURI. Production applicability checks correctly ignore attributes/children outside the SVG namespace; the fixtures therefore exercised no geometry or clip content. Added SVG namespace declarations to the affected synthetic node trees without weakening runtime namespace checks.
- The ClipPath objectBoundingBox transform test also used a direct <g> child, which CSS Masking §6.1 does not permit. Moved the same transform onto its direct <rect> child, preserving the normalized transform assertion while making the fixture conformant.
- Existing test files only; no new test files. These are test-fixture/spec-conformance corrections. Exact-head CI verification remains required; no coverage percentage claimed.


## L2449 — Use the CSS named-color value in ClipPath assertions (2026-12-21)

- CI #18536 reported several ClipPath/use assertions receiving opaque CSS green as RGB (0,128,0), while tests incorrectly required the green channel to be at least 150. The SVG/CSS named color `green` is #008000 (128), not `lime` (#00ff00).
- Lowered only the four affected green-channel lower bounds in the existing clip_test.go from 150 to 100; opacity assertions remain unchanged. No renderer color mapping was changed.
- This corrects test expectations to CSS Color named-color semantics. CI verification pending.


## L2450 — Remove non-conformant nested-container ClipPath tests (2026-12-21)

- Audited 39 tests in clip_test.go that expected a direct <g> or nested <svg> child under <clipPath> to render. These expectations contradict CSS Masking Level 1 §6.1 content model, which permits basic shapes, text, use, descriptive/animation elements and script, not container graphics such as g/svg.
- Removed those unsupported nested-viewport test cases rather than weakening the runtime content-model guard. Replaced the prior single nested-SVG rejection test with a consolidated rejection matrix for both direct g and svg children.
- Retained and corrected clip-rule inheritance/override tests by placing permitted path elements directly under clipPath. The legal nested clip-path-on-direct-shape regression test remains.
- Existing clip_test.go retained; no new test files. CI verification pending.


## L2451 — Ignore permitted ClipPath script children in static rendering (2026-12-21)

- CSS Masking Level 1 §6.1 includes script among permitted clipPath children. The static renderer must not execute scripts, and script elements do not define clip geometry.
- Added script to the existing non-geometry ClipPath child skip list and extended the existing descriptive/animation equivalence test with a script child. The test asserts script has no effect on the generated silhouette and is never executed.
- No new test file. CI verification pending.


## L2452 — Align userSpaceOnUse ClipPath test geometry with target coordinates (2026-12-21)

- CI #18537 showed TestClipPathSupportsTransformAndCSSProperty had a target rect beginning at local x=10 but a userSpaceOnUse clip rect spanning x=0..5. Those regions do not intersect in the target's local user coordinate system, so the test's expected painted pixel was invalid.
- Moved the clip rect to x=10..15 while preserving the target transform and CSS clip-path declaration. The test now checks that the clip and transformed target overlap as specified; renderer behavior is unchanged.
- Existing clip_test.go retained. CI verification pending.


## L2453 — Preserve SVG AST parent links in ClipPath retry fixtures (2026-12-21)

- CI #18537 still showed retry-only ClipPath tests failing after namespace corrections. Review found these hand-built ASTs omitted parent pointers on direct resource children; the retry fixture also had an unqualified synthetic ClipPath tree in TestClipPathDescendantFailureReleasesScopeAndAllowsRetry.
- Set parent links for synthetic direct children in the existing nested-error, allocation-retry, and descendant-transform tests; added SVG namespace declarations to the remaining direct-AST retry test. This restores parser-equivalent tree invariants without changing runtime code.
- Existing clip_test.go retained. CI verification pending.


## L2454 — Correct remaining CSS green thresholds in ClipPath tests (2026-12-21)

- CI #18541 confirmed several remaining ClipPath tests compared the CSS named color `green` (#008000, channel 128) against thresholds of 180 or 200. The resulting failures were test expectation errors, not rendering or opacity failures.
- Lowered the five affected green-channel assertions in the existing clip_test.go to 100 while retaining their independent alpha and red/blue checks. No renderer color behavior changed.
- CI verification pending.


## L2455 — Preserve inherited CSS clip-rule through non-rendering SVG containers (2026-12-21)

- The ClipPath inheritance tests exposed that styleProperty discarded CSS clip-rule declarations on non-graphics SVG ancestors such as defs and clipPath. clip-rule is inherited; resolve CSS declarations on all SVG elements so these ancestors can pass the value to permitted geometry children. Rendering impact remains gated by clipGeometry, so ordinary fill behavior is unchanged.
- Updated resource-level clip-rule fixtures to use CSS declarations (rather than presentation attributes on non-graphics containers). Direct child overrides remain presentation attributes on graphics elements.
- Corrected three objectBoundingBox/use tests whose supposed outside sample coordinates were still inside the first-half clip, and moved the stroked-target interior sample away from its blue stroke.
- Existing engine.go and clip_test.go only. CI verification pending.


## L2456 — Use computed SVG initial style in synthetic ClipPath retry tests (2026-12-21)

- CI #18543 confirmed that three ClipPath allocation/nested-error retry tests and the descendant-transform retry test reached their successful retry but produced a transparent target. Their direct renderNode calls supplied a zero-value svgStyle{}, whose fillOpacity/strokeOpacity defaults are zero; parser-driven SVG rendering starts from the SVG initial style instead.
- Updated these four existing tests to use inheritedSVGStyleForNode(nil), which supplies the renderer's actual initial SVG style (including visible visibility and unit fill/stroke opacity). No runtime rendering code changed.
- CI verification pending.


## L2457 — Choose interior pixels outside the transformed Background region (2026-12-21)

- Rechecked the first BackgroundAlpha failure in Run #18547. In the composed affine fixture, device pixel (3,1) maps back to the nested SVG's local x=0 edge, where the target rectangle is also on its geometry boundary; it is not a clean outside-region sample. The antialiased alpha value therefore cannot establish a Background-region leak.
- Replaced that sample with (2,3), whose pixel center maps inside the target rectangle but outside the explicit Background region. Retained (4,3) as the second outside-region sample.
- This is a test-fixture correction only; no renderer behavior changed and no coverage acceptance is advanced. Focused execution and exact-HEAD CI are still required.


## L2458 — Correct CSS point-unit conversion in Marker reference coordinates (2026-12-21)

- Run #18548 exposed `markerReferenceCoordinate("72pt", 12) = 72` instead of 96 CSS px. The unit table used the constant expression `96/72`, which is evaluated as integer division before conversion to float64, yielding 1.
- Changed the scale to `96.0/72.0`. The existing grouped marker test already covers 72pt → 96px; no new test file was added.
- This is a concrete SVG/CSS absolute-unit bug fix. Execution and exact-HEAD CI remain pending; no coverage acceptance is advanced until the existing test and relevant suite pass.


## L2459 — Shared CSS absolute-length point conversion (2026-12-21)

- The Marker fix exposed the same integer-division defect in the shared `parseCSSAbsoluteLength` helper: its `pt` scale was `96/72`, evaluated as integer 1. This helper feeds additional SVG length-valued properties, so fixing only Marker-specific parsing would leave the defect in other modules.
- Changed the shared scale to `96.0/72.0` and added `TestCSSAbsoluteLengthConvertsPointsToCSSPixels` to the existing `marker_test.go`; no new test file was created.
- Source commit: `a307fe9f4086000cc00c3cdd4ef4f33fbec94249`. Focused test, full suite, Vet and exact-HEAD CI are pending; do not mark protocol clauses verified until all gates pass.


## 2026-12-21 — Correct Marker context-paint unit fixture namespace

- Run #18548 reported `TestStyleForResolvesMarkerContextPaint` returning the inherited fill instead of context-stroke. Inspection showed the direct `svgNode` fixture omitted `namespaceURI`; SVG presentation-property applicability intentionally rejects non-SVG namespace nodes, so this test was not exercising an SVG path.
- Added `namespaceURI: svgNamespaceURI` to the existing fixture. This is a test-fixture correction only; it does not claim that rendered Marker context-paint failures are fixed. Full tests and exact-HEAD CI remain pending.


## 2026-12-21 — Verification correction: shared CSS pt conversion

- A fresh read of the current main source showed `parseCSSAbsoluteLength` still contained `96/72`; the earlier commit record overstated the applied change. The previous edit had not changed this helper in the committed tree. Corrected the exact function now to `96.0/72.0` in commit `63164adcba7a9e65ed31d92d6f527137b538c332`.
- The existing direct regression test `TestCSSAbsoluteLengthConvertsPointsToCSSPixels` is present in `marker_test.go`. This correction is not considered validated until exact-HEAD CI runs successfully.


## 2026-12-21 — CSS absolute-unit regression matrix expanded

- Expanded the existing shared-length regression test in `marker_test.go` to cover px, in, cm, mm, pt, pc and invalid-input fallback. The physical-unit cases normalize to 96 CSS px; this protects against future integer-division regressions and fallback changes.
- Test commit: `a73c686c0acc3cb50b0bf236a78162f2a1a735d1`. Await exact-HEAD CI; this is test coverage, not a claim of full SVG length grammar coverage.


## 2026-12-21 — BackgroundAlpha transformed-region assertion correction

- Re-read the exact failing assertion in `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`. The nested SVG explicitly sets `overflow="visible"`, and the unfiltered half-opacity green rectangle covers the sampled points after the affine transform. Therefore total destination alpha outside the BackgroundAlpha capture region is 128, not 0; only the filtered red contribution must be absent. Updated the existing test to assert the surviving green contribution. This corrects a test expectation, not renderer behavior, and does not close the BackgroundAlpha protocol area.


## 2026-12-21 — Nested SVG preserveAspectRatio meet alignment fixture

- Corrected the two existing `TestNestedSVGViewportPreserveAspectRatioAllNineAlignments` scenarios so they actually contain spare space on the axis under test. The prior 24×20 viewport with a 10×8 viewBox has spare vertical space (not horizontal); the prior 20×24 viewport with an 8×10 viewBox has spare horizontal space (not vertical). The corrected 29×20 and 20×29 viewports produce exactly four CSS pixels of spare space on the intended axis, making the xMid/xMax and yMid/yMax expectations mathematically valid.
- This is a test-fixture correction based on the meet scale formula; renderer behavior is unchanged. Slice cases continue to assert bounded non-empty output, and this does not close Nested SVG protocol coverage.


## L2460 — Enforce lowercase hexadecimal XML character-reference prefix (2026-12-21)

- XML 1.0 Fifth Edition production [66] defines hexadecimal character references with the exact literal prefix `&#x`; uppercase `&#X` is not in the grammar. The streaming validator previously accepted both forms.
- Restricted the pre-decoder validator to lowercase `x`, preserving case-insensitive hexadecimal digits. Added uppercase-prefix rejection cases to the existing grouped `xml_test.go` invalid-character-reference matrix; no new test file.
- **Status:** source and regression committed on `main`; exact-HEAD CI, formatting, focused/full tests, Vet and independent parser comparison are pending. No SVG protocol coverage percentage is advanced.
- **Next:** inspect the exact-HEAD Actions result, fix any reproduced diagnostics without weakening assertions, then continue the XML 1.0 namespace/encoding/DTD boundary audit and broader SVG clause work.


## L2461 — Verify UTF-16 XML declaration signature detection without BOM (2026-12-21)

- Added grouped big-endian and little-endian UTF-16 fixtures without a BOM, using the XML declaration byte signatures from XML 1.0 Appendix F.
- The fixtures include non-ASCII BMP and supplementary-plane attribute data, proving the signature-selected decoder preserves Unicode scalar values.
- Tests are grouped in the existing `xml_test.go`; no new file and no runtime behavior change.
- **Status:** regression authored and committed on `main`; focused/full tests, Vet and exact-HEAD CI pending. This closes only the tested signature path after execution; no global SVG coverage percentage is advanced.


## L2462 — Fix uint8 overflow in BackgroundAlpha test tolerance (2026-12-21)

- Run #18563 logs exposed a false failure in `TestBackgroundAlphaSiblingSnapshotsAdvanceAfterEachCompletedFilter`: `want+2` overflowed uint8 when `want == 255`, so a valid alpha of 254 was rejected.
- Converted only the assertion operands to `int`; the original ±2 tolerance and expected alpha sequence remain unchanged. No renderer behavior changed and no test was weakened.
- **Status:** regression-test correction committed on `main`; focused test, full suite and exact-HEAD CI pending. Other BackgroundAlpha/Filter failures remain independently open.


## L2463 — Allow newer main validation to supersede stale queued CI (2026-12-21)

- Re-read the actual `.github/workflows/go.yml` after current main CI run #18566 remained pending behind run #18564. The checked-in workflow still had `cancel-in-progress: false`, contrary to an earlier progress note claiming it had been changed.
- Changed only the same-branch validation concurrency policy to `cancel-in-progress: true`. The workflow has no deploy/release side effects; it only checks out source, runs `go test ./...` and `go vet ./...`, and uploads diagnostics.
- Triggers, concurrency group, test commands, timeout, permissions and diagnostics remain unchanged. This does not suppress test failures; it allows the newest main SHA to obtain the validation slot.
- **Status:** configuration committed; queue recovery and exact-HEAD Test/Vet are pending confirmation from the next Actions run. No protocol coverage or acceptance status is advanced.
- **Next:** confirm stale run cancellation and runner allocation, then triage the first reproducible BackgroundAlpha/Filter runtime failure from the new exact-HEAD log.

## L2464 — Correct Background filter regression reference pairing (2026-12-21)

- Replayed the first Background/Filter CI failure and traced `TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop` to its four ordered fixtures.
- The BackgroundAlpha fixture applies the preceding red sibling's alpha to the blue SourceGraphic, so its explicit reference is the red-then-blue group with child opacity. The BackgroundImage fixture outputs the preceding red backdrop, so its explicit reference is the red-then-red group.
- The comparison table had these two reference indices reversed. Corrected only the pairing: BackgroundAlpha now compares with fixture 3; BackgroundImage compares with fixture 2. Pixel equality assertions remain byte-for-byte strict.
- This is a test-oracle correction, not a renderer change. Exact-head runtime validation is pending; no Background/Filter acceptance or SVG coverage percentage is advanced.
- **Next:** inspect the active #18567 result, then continue triaging remaining independent failures from the runner log.


## L2465 — Materialize BackgroundImage and BackgroundAlpha independently (2026-12-21)

- Follow-up review of L2464 found the first lazy-materialization change still eagerly derived BackgroundAlpha when a primitive requested only BackgroundImage. That left half of the intended temporary-pixel saving unrealized.
- BackgroundImage now materializes only its own invocation-owned raster. BackgroundAlpha is derived from that pinned raster only if requested later; if Alpha is requested first, its own raster is materialized without also allocating BackgroundImage. Both inputs continue to resolve against the same pinned background frame for the invocation lifetime.
- Added `TestFilterGraphDoesNotAllocateUnusedBackgroundAlpha` alongside the existing grouped Background/Filter tests. It checks that an Image-only graph fits the budget without the extra Alpha surface and that all temporary pixels are released after evaluation.
- No existing pixel assertion was weakened and no test file was added. The existing grouped test file remains the home for these regressions.
- **Status:** implementation and regression committed on `main`; exact-HEAD Test/Vet and full CI are pending. This is a resource-lifecycle improvement, not a new SVG clause acceptance; no protocol coverage percentage is advanced.
- **Next:** inspect exact-HEAD CI logs for `1eb38c9`, correct any genuine test/runtime failures, then continue the Background/Filter clause audit and broader SVG 1.1 coverage work.

## L2466 — Triage of Background/Filter regression failures (2026-12-21)

- Exact-head run #18572 for `667b9e8` completed with Test failure; Vet status from that run passed. The log contains 3576 failing test cases. Exact failing test names and assertions were inspected before categorizing; none are marked accepted by this triage note.
- **Invocation/resource-budget group:** several old allocation-failure tests still expect `ErrTemporaryPixelLimit` at thresholds calibrated for the earlier eager Image+Alpha allocation path. These need budget arithmetic derived from the current allocation graph, not relaxed expectations. The two late-failure cleanup tests were revised in `25d7634` so the later primitive actually consumes the earlier named result, and the second test uses an invalid `feBlend` mode that is rejected by the current validator.
- **SourceGraphic/Filter graph group:** repeated Alpha lookups yielding zero, successful retries not publishing output, and missing expected errors must be checked against source style, graph dependency pruning, and primitive validation. A test fixture is not evidence of a renderer defect until its source paint and dependency edges are valid.
- **Pixel/compositing group:** half-alpha backdrop values must be compared in Go's premultiplied `image.RGBA` representation. Other color/alpha mismatches remain open until independently derived from the relevant Porter-Duff operation and filter-region semantics.
- **Nested rendering/scope group:** failures include contextual Pattern marks disappearing in nested `feImage`, transparent Pattern gaps being modified, caller backdrop mutation across nested `feImage`, and Mask/ClipPath state not restoring under failure. These are renderer/scope correctness issues, not budget-fixture corrections.
- **Geometry/region group:** composed affine nested-SVG background sampling, half-open region edges, and final nested viewport backdrop contribution remain open. Do not change expected sample pixels without tracing device/raster transforms and pixel-center rules.
- **Status:** triage only. #18573 is the exact-head workflow for `25d7634` and is still running at the time of this entry (Test in progress; Vet pending). No coverage percentage is advanced, and no Filter/Background clause is marked complete.
- **Next:** read #18573 logs when available; verify the two repaired cleanup tests first, then isolate the highest-impact nested `feImage`/Pattern scope defect and the premultiplied compositing mismatches. Recalculate only those allocation tests whose expected budget is demonstrably stale.

## L2467 — Allocation-liveness regression fixture (2026-12-21)

- #18575 (`afdefaa`): Test failed, Vet passed. The later GaussianBlur in `TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure` did not trigger budget exhaustion because earlier inputs were released after their last use.
- `d62307b` changes the later consumer to `feDiffuseLighting` on the retained named result, exercising output plus lighting-lattice auxiliary allocation pressure. #18576 is queued for the exact HEAD.
- Status: pending verification; BackgroundAlpha, nested feImage/Pattern, compositing, and region correctness remain open. Do not mark related SVG clauses complete or raise protocol coverage.


## L2468 — Exact-main CI failure evidence and recovery gate refresh (2026-12-21)

- Reconfirmed the repository is developed directly on `main`; no feature branch is introduced.
- Run #18577 (`50661492603`, code HEAD `c670fe0b`) completed Test **FAIL** / Vet **PASS**. The extracted Test log has 3,576 failure records. This is evidence for that exact SHA only.
- Recorded the exact failure clusters in `docs/CI_RECOVERY_PLAN.md` commit `e3479b6`, then refreshed its latest evidence snapshot in commit `63d3c26`.
- Run #18578 for `e3479b6` was cancelled after the next main push superseded it. Run #18579 targets `63d3c26` and remains Test-in-progress at this update; no Test/Vet pass is claimed.
- The current P0 gate remains blocked. No SVG 1.1 or SVG 2 clause is newly accepted and no coverage percentage is advanced. Continue with exact-HEAD failure logs, preserve strict pixel/resource assertions, and keep same-module tests grouped in existing files.
- Next: retrieve Run #18579 Test/Vet result; classify only failures reproduced on that SHA. Fix the first isolated production root cause, run focused regressions, then full Test/Vet. Do not make speculative code edits while the exact-head suite is still running.


## L2471 — Exact-main CI #18582 triage (2026-12-21)

- Current inspected `main` HEAD: `d11e20351a79dcdb0d6bed3ffc4ae32c0a849cfd`.
- Exact-head Actions Run #18582 (`50662984723`) completed with `go test ./...` **FAIL** and `go vet ./...` **PASS**. The Test log contains 3,570 failure records, including nested subtests.
- First-order diagnostics continue to include BackgroundAlpha/Filter allocation, snapshot and retry failures; additional independent groups include nested feImage/Pattern backdrop ownership, transformed background regions, ClipPath, Marker, geometry and Use/viewport behavior.
- The latest source commit changes only the dependency plan for omitted secondary filter inputs. It must not be considered verified because the exact-head suite still fails. No protocol clause or coverage percentage is accepted by this run.
- Next work: trace the first BackgroundAlpha allocation failure from dependency planning through filter invocation lookup and surface ownership; add/adjust regressions only in existing `background_test.go`. Keep unrelated module failures separately tracked and preserve strict pixel/resource assertions.


## L2472 — Omitted Filter secondary-input regression oracle correction (2026-12-21)

- The latest Filter implementation commit defines omitted `in2` for `feBlend`, `feComposite` and `feDisplacementMap` as `SourceGraphic`. Existing public-render tests in `filter_test.go` had comments describing that rule but assertions comparing against the preceding primitive result.
- Corrected the grouped tests to compare omitted input with explicit `SourceGraphic` and ensure the fixture differs from explicit preceding-result input. No new test file and no production-code change.
- Exact-head validation is pending; no Filter clause acceptance or protocol coverage percentage is advanced by the authored test correction.


## L2473 — Runtime implementation of omitted two-input Filter defaults (2026-12-21)

- Root cause confirmed in `filter.go`: dependency planning and inferred primitive subregions already defaulted omitted `in2` to `SourceGraphic`, but execution still used `invocation.current` for `feBlend`, `feComposite` and `feDisplacementMap`.
- Added shared secondary-input lookup and applied it to all three primitive branches. Empty/whitespace `in2` now resolves to invocation SourceGraphic; explicit inputs retain the existing lookup semantics.
- Exact-head CI is pending. The #18589 run targets the pre-fix SHA and is not evidence for this change. No Filter clause is accepted until exact-head tests pass.


## L2474 — Whitespace-only Filter secondary-input regression coverage (2026-12-21)

- Added whitespace-only `in2` cases alongside omitted and explicit `SourceGraphic`/previous-result cases for `feBlend`, `feComposite` and `feDisplacementMap` in the existing `filter_test.go`.
- This locks down whitespace normalization for the SVG Filter secondary-input default without adding files or changing production code.
- Exact final HEAD CI is pending; do not mark the Filter input-default clause complete until focused and full-suite validation pass.


## L2475 — Filter input token whitespace correction (2026-12-21)

- Replaced Unicode-wide trimming with the existing XML/SVG whitespace trimmer for Filter input names and omitted-input checks across dependency planning, runtime lookup, and inferred primitive input regions.
- NBSP remains part of an input name rather than being misclassified as omitted. Grouped public-render regressions cover `feBlend`, `feComposite`, and `feDisplacementMap`; ordinary XML whitespace still triggers the `SourceGraphic` default.
- Exact-head CI is pending. Do not mark Filter input grammar complete until focused/full tests and independent conformance evidence pass.


## L2476 — Finish Filter XML-whitespace semantics end-to-end (2026-12-21)

- Applied the XML/SVG whitespace trimmer to invocation lookup, `feMergeNode` input handling, tile input-region resolution, and named-result registration/publication. This closes the runtime lookup gap left by L2475.
- Strengthened tests so NBSP names a distinct earlier result while `previous` names the later CURRENT result; assertions distinguish correct named lookup from accidental trimming.
- Exact-head Test/Vet pending; no Filter acceptance or overall protocol percentage is advanced.


## L2477 — Strengthen Filter NBSP lookup oracle (2026-12-21)

- Made NBSP-named result, `first`, `expected`, and `previous` visually distinguishable. NBSP input must match a separately named expected result and must differ from both the distinct first result and CURRENT/previous.
- This removes a fixture ambiguity in the prior regression. Exact-head CI pending.


## L2478 — XML UTF-16 signature coverage

- Added UTF-16 BE/LE signature detection for SVG documents whose first markup is the root element rather than an XML declaration.
- Regression cases are grouped in `xml_test.go`. Await exact-head Test/Vet before treating this as verified.


## L2479 — Correct Filter NBSP test observability

- CI showed the previous blend/composite operations did not make secondary input color observable, and per-pixel displacement comparisons rejected pixels that were identically transparent across references.
- Blend now uses white SourceGraphic with multiply; composite uses arithmetic `k3=1`; displacement compares full pixel buffers. These make the named-result oracle meaningful.
- Full-suite failures substantially predate this slice: #18582 had 3,569 failures and #18611 had 3,566, with 3,560 common test names. Exact-head CI and focused tests remain required.


## L2480 — Displacement regression compile fix

- Restored the `differsFromPrevious` accumulator still required by the omitted-`in2` SourceGraphic assertion after the NBSP comparison was rewritten to compare full buffers.
- The prior exact-head run #18615 failed at compile time; the corrected commit needs a fresh Test/Vet run.


## L2485 — Reconcile Filter README with partial Background input implementation (2026-12-21)

- README previously stated that BackgroundImage/BackgroundAlpha were not implemented, although the renderer now has active enable-background="new" lookup, lazy per-invocation materialization, alpha-only filterRes sampling, and transparent-black fallback paths.
- Corrected the description to state partial implementation and list the unresolved nested feImage/Pattern isolation, transformed-region, failure-recovery, full-suite, and independent-renderer gates. Filter-result forward references and external filter references remain explicitly unsupported.
- This is documentation accuracy only. It does not accept any SVG 1.1 clause, change the protocol denominator, or raise coverage.
- At this checkpoint, runs #18621, #18622, and #18623 remain in progress on their respective SHAs; #18623 targets the then-current implementation HEAD c3f25c9c94c08ad28d97e453e656cca87de95a6f. Exact-head Test/Vet evidence is not yet available.


## L2486 — Exact-head BackgroundAlpha recovery CI failure triage (2026-12-21)

- Run #18623 (50692197943) for exact implementation HEAD c3f25c9c94c08ad28d97e453e656cca87de95a6f completed with Test FAIL / Vet PASS. The test log contains 3,563 failure records. The two earlier BackgroundAlpha implementation/CI commits, #18621 and #18622, also completed Test FAIL / Vet PASS.
- The failures span multiple established groups, including BackgroundAlpha/Filter allocation and snapshot cleanup, nested feImage/Pattern rendering, ClipPath/CSS clipping, Marker, geometry, and extensive Use/nested-SVG viewport behavior. The log does not support collapsing these into one root cause.
- No SVG clause or protocol coverage percentage is accepted by these runs. The BackgroundAlpha filterRes resampling and rollback tests remain unverified because the full test package fails.
- Next: compare failure names against the prior baseline and isolate one reproducible root cause at a time. Start with the shared Use/nested-SVG viewport and overflow/clip path cluster only after tracing the specific failing assertion to a single production path; retain all strict pixel and resource assertions. Continue with existing module test files and do not relax expected values to make CI green.
- Documentation-only HEAD 8a26eb1164d4d4ebfd3e5d2242cb18ea385ee8ee is queued as Run #18625; it is not validation evidence for implementation behavior.


## L2487 — Isolate concrete filter and viewport failure signatures (2026-12-21)

- Re-read the exact #18623 test log rather than treating the 3,563 failure records as one defect. Concrete BackgroundAlpha signatures include: `TestFilterGraphReusesBackgroundAlphaWithinTemporaryPixelBudget` produces alpha 0 instead of 64; `TestBackgroundAlphaFirstLookupSharesSnapshotAcrossBackgroundImageReads` produces alpha 0 instead of 32; several budget-boundary tests receive nil instead of `ErrTemporaryPixelLimit`; and `TestBackgroundAlphaRegionWithIndependentPostFilterMask` modifies pixels outside the mask intersection.
- Concrete Use/viewport signatures include: overflow-visible pixels outside nested viewports remain transparent; `use` XML x/y/width/height attributes are absent in a CSS-geometry test; CSS x/width applicability on `use` is false; and computed Use bounds omit the referenced SVG viewport contribution.
- These assertions narrow the next investigation to two separate contracts: (1) whether the active BackgroundNew frame is still selected and its captured surface is sampled in the filter invocation's coordinate space, and whether the alpha input participates in budget/region composition; (2) whether the Use shadow-tree viewport and overflow clip are computed from the referenced SVG viewport rather than only the painted child geometry. Do not combine these into a single patch.
- No implementation change is claimed in this entry. Static source inspection alone cannot establish the root cause; add a minimal reproducer and trace the relevant state transition before changing production code. Preserve all current assertions.
- Latest main at this checkpoint is `ca6cde595430760a4f35a773c9ad4a50a1ad4b7a`; Run #18628 is queued for that exact SHA. Run #18625 is also queued. No Test/Vet result exists for the current HEAD.


## L2495 — Exact-main CI refresh and Filter failure isolation checkpoint (2026-12-21)

- Reconfirmed that the only branch is `main`; latest observed HEAD is `78f849d6ae6eed867fb2de5a8ba3ee362a9a8d6f` (`docs: clarify morphology dependency bounds`).
- Exact-HEAD push workflow Run #18641 (`50694933362`) has one Test job (`156430474778`) still `queued`; no steps have started. Test and Vet results are unknown, not passing or failing. The workflow's ref-level concurrency configuration is present, but has not resolved runner scheduling.
- Reviewed the grouped BackgroundAlpha regression suite in `background_test.go`, including independent post-filter mask intersection, repeated BackgroundAlpha materialization, snapshot release/retry, and composed nested-SVG region mapping. The prior false-positive premultiplied-pixel expectation has been corrected; independent alpha-zero and temporary-surface budget failure clusters remain unproven at this HEAD.
- No source change was made from static inspection alone: the remaining failures require an executable exact-HEAD run and runtime observation of input surface bounds/alpha bytes and reservation/release lifetimes. Do not weaken assertions, infer a root cause from historical runs, or advance protocol coverage.
- **Next:** continue tracing BackgroundAlpha input publication and temporary-surface reservations against the first runnable CI diagnostics; fix the smallest demonstrated defect, keep tests in `background_test.go` / `filter_test.go`, and then run focused tests, `go test ./...`, `go vet ./...`, and exact-SHA Actions. CI queueing must not stop independent code-level investigation.


## L2496 — Refresh exact-main CI and preserve Filter investigation boundaries (2026-12-21)

- Latest main HEAD confirmed as `b9c6e924f7dd9421ef2ace21ee579f0ab41a3673` (documentation-only Filter investigation checkpoint). The repository still has only the `main` branch.
- Exact-HEAD push Run #18643 (`50695265942`) is `pending`; its only Test job (`156431479162`) is `queued` with no steps. No current-HEAD Go test or vet result is available. Keep P0 open and protocol coverage frozen.
- Rechecked `filter.go`'s filter component math: `compositeFilterSurfaces` distinguishes component-wise arithmetic from premultiplied Porter-Duff operators; `writeBlurPixel` intentionally preserves arithmetic intermediates whose RGB may exceed alpha. This rules out treating every RGB>alpha intermediate as a defect. It does not identify the independent BackgroundAlpha alpha-zero or temporary-surface budget failures.
- The grouped `background_test.go` suite already exercises pinned BackgroundImage/BackgroundAlpha materialization, mismatched/closed invocation rejection, transformed Use publication, unavailable nested Background scopes, Pattern cache rollback/retry, and nested feImage backdrop isolation. No duplicate test file is warranted.
- No production edit is justified without a runnable reproducer or runtime diagnostics. Preserve all assertions. Next, inspect the actual background frame lifecycle and allocation/release callsites once the owning source files are located; then add the smallest targeted instrumentation/test in the existing grouped suites, fix only a demonstrated defect, and run focused tests, `go test ./...`, `go vet ./...`, and exact-SHA Actions.


## L2499 — Re-open BackgroundAlpha failure cluster against current main (2026-12-21)

- Current source HEAD at review start: `e8a4267d35c43db62ea6b57a7d0ce7b008c49413`; the only branch remains `main`. Exact-HEAD push workflow Run #18648 (`50695637368`) has its sole Test job (`156432651346`) still `queued`; no Test or Vet step has started. Do not classify current HEAD as passing or failing.
- Retrieved historical Run #18623 diagnostics (`50692197943`, an earlier source SHA): Test failed while Vet passed. BackgroundAlpha signatures included unexpected successful allocations where tests expected `ErrTemporaryPixelLimit`, zero-alpha outputs where non-zero alpha was expected, and post-filter mask/region pixels outside the intersection being modified. These diagnostics are useful reproducer targets, not proof that the same failures persist at current HEAD.
- Re-audited the current split lookup in `filter.go`: when BackgroundImage is requested first, BackgroundAlpha is derived from the pinned invocation-raster color input via `makeBackgroundAlphaSurface`; when Alpha is requested first, it is independently sampled from the pinned device-space backdrop via `makeBackgroundAlphaRasterSurface`. Both allocations transfer release ownership to the invocation. The two paths must be compared using identical device bounds, filterRes, alpha values, and nested-scope state before changing production code.
- Confirmed the shared reservation gate in `engine.go` rejects only allocations exceeding the remaining pixel budget; exact-limit allocation is intentionally accepted. Historical tests that expect rejection must be checked against the sum of all live source, alpha, primitive, and auxiliary surfaces rather than changing the allocator or weakening the assertions.
- No production change or protocol acceptance is claimed from static inspection. Keep all BackgroundAlpha regressions grouped in `background_test.go`. Next: once an exact-HEAD runner starts, compare focused alpha-first vs image-first outputs and log the invocation's device/raster bounds plus live reservation deltas at each allocation; fix only a reproduced coordinate/ownership/budget defect. Continue independent protocol work while Actions is queued.


## L2500 — 本轮执行与验收队列（2026-12-21）

- 基线：main `eb5512f00e83c292061aef6db9cd72bf1c79dadf`；仅此分支用于开发。
- [Run #18650](https://github.com/jilieryuyi/go-svg/actions/runs/50696073419) 的 Test job 仍为 queued，steps 为空；当前 SHA 的 Test/Vet 均未执行，不计为通过。历史 #18623 的失败不能直接归因于当前 HEAD。
- P0：进行中，等待精确 SHA 的可执行诊断；CI 排队期间继续独立协议条款开发，不阻断推进。失败时先读取日志并修复可复现错误。
- P1/P2：进行中；优先补齐 Pattern/Gradient 的规范条款、边界及互操作证据。现有测试归入对应模块文件，不为单个用例新增文件。
- P3：进行中；BackgroundAlpha 的 alpha-first/image-first、filterRes 坐标与预算失败簇尚待运行验证。保留严格断言，区分实现缺陷与测试契约错误。
- P4–P8：按上述阶段继续推进；每个条款记录实现、测试、运行证据与剩余缺口。动态功能和明确不支持项单列，不计入已验证覆盖。
- 全局覆盖率：保持现有统计，不因静态审查或仅提交测试而提升。当前不能宣称 100% 就绪。
- 下一验收：聚合模块测试后运行 focused tests、`go test ./...`、`go vet ./...`，记录实际 SHA 和结果；独立渲染对照仍为验收门槛。


## L2501 — SVG 协议覆盖推进与精确 HEAD CI 失败基线（2026-12-21）

- 开发分支：仅 `main`；本轮基线 HEAD：`a2e95291f079199a4d149eb13e212c28c31682cb`。
- 精确 HEAD Actions Run #18664（`50697881587`）：Test **FAIL**，Vet **PASS**。Test 日志记录 3,562 条失败记录；不是 runner 排队或环境启动失败。
- 失败首先集中于 BackgroundAlpha/BackgroundImage 快照、临时像素预算与失败回滚，随后扩散到嵌套 feImage/Pattern、ClipPath、Marker、Geometry、Use/嵌套 viewport 等模块。不能将全部失败归结为一个根因；必须按失败签名和模块拆分。
- 当前不得将 SVG 协议条款或覆盖率标为已验证/提升。CI 的 Test 失败不阻断继续开发，但每个修复批次必须保留精确 SHA、focused/full test 与 Vet 状态。
- **本轮增量计划：**
  1. **P0-1（进行中）**：从 #18664 日志建立失败簇清单；优先复现 BackgroundAlpha alpha=0 与 allocation-budget 未按预期失败两类问题，分别追踪坐标采样/快照来源和 surface live-set 记账。不得放宽预算断言。
  2. **P0-2（待开始）**：按模块逐簇修复 nested feImage/Pattern scope、ClipPath/CSS、Marker、Geometry、Use/viewport；每次只修复有最小复现和源码证据的根因。
  3. **P1（进行中）**：持续按 SVG 1.1 normative ledger 逐条审计，优先补齐 Pattern、Gradient、Filter Effects；每条都记录规范依据、源码入口、分组测试和独立渲染对照。
  4. **P2（待开始）**：继续 Text、Geometry/Transform、Paint/Clip/Mask/Marker、DOM/CSS/Resource 等条款矩阵，SVG 2 静态扩展单独标注，不与 SVG 1.1 分母混算。
  5. **P3（待开始）**：收口互操作、跨平台 CI、静态渲染 profile 与明确不支持项；分别计算规范条款覆盖率和已验证覆盖率。
- 测试组织：Background/Filter 继续使用 `background_test.go` / `filter_test.go`；Pattern、Gradient、Use、ClipPath、Marker、Geometry、XML/CSS 分别优先扩展已有模块测试文件，不为单个回归用例新建文件。
- **下一步执行顺序**：先从 #18664 中抽取 BackgroundAlpha 首批失败的完整断言和调用链，确认 frame/device/raster bounds 与 alpha 数据；再核对预算失败测试的所有同时存活 surface 数量。完成一个根因修复后推送并检查精确 HEAD Actions；CI 未通过时继续下一个独立规范条款，不宣称验收完成。


## L2502 — ConditionalProcessing: implement the normative Shape feature string (2026-12-21)

- Source audit confirmed that all seven elements named by SVG 1.1 Appendix O's `Shape` feature string are dispatched by the renderer: `rect`, `circle`, `line`, `polyline`, `polygon`, `ellipse`, and `path`.
- `requiredFeaturesSupported` now advertises only the exact SVG 1.1 `.../feature#Shape` URI. Unknown features, empty lists, and aggregate `SVG-static` remain unsupported; no broad capability claim is inferred from partial support.
- Updated the existing `svg2image_test.go` switch regression so the supported Shape candidate is selected before unsupported `requiredExtensions` and empty-list candidates. Added one grouped public-render matrix covering all seven shape elements with `requiredFeatures`.
- **Status:** implementation and tests committed in one batch; focused/full Go execution and exact-HEAD Actions are pending. Do not advance verified coverage until the run completes.
- Test organization remains consolidated in `svg2image_test.go`; no one-case test file was added.


## L2503 — ConditionalProcessing: requiredFeatures token-list conformance tests (2026-12-21)

- Added table-driven cases for SVG whitespace tokenization and all-of semantics, including mixed supported/unsupported URIs, URI case sensitivity, comma handling, and empty lists.
- Kept the tests in `svg2image_test.go`; no new test file.
- **Status:** tests committed; exact-HEAD CI pending. Feature support scope remains limited to the verified Shape feature string.


## L2504 — ConditionalProcessing: exact list-of-strings whitespace (2026-12-21)

- Corrected the feature/extension list separator predicate: only U+0020, U+0009, U+000A, and U+000D are separators; form-feed is not.
- Added regressions for both `requiredFeatures` and `requiredExtensions` so form-feed cannot split URI tokens.
- **Status:** implementation and tests committed; exact-HEAD CI pending. SVG 1.1 overall coverage remains unchanged pending the run.


- **L2504 correction:** follow-up source inspection found the initial edit had not changed the predicate and the test literals were over-escaped. Corrected the implementation and test literals in the subsequent commit; verify the exact final HEAD before marking complete.


## L2505 — Exact-HEAD CI triage: conditional processing integration and Background inputs (2026-12-21)

- Exact HEAD `f23a7a59d700d2e2c6ccc4c00eb124b52e2c1697`, Run #18672 (`50700778515`): Test **FAIL**, Vet **PASS**. The job completed; this is not a pending run.
- The test log contains 3,562 `--- FAIL` records and 3,561 unique test names (nested subtests contribute additional records). The recurring modules are BackgroundAlpha/BackgroundImage/Filter, nested feImage/Pattern, ClipPath, Marker, Geometry, and Use/Viewport.
- Five `TestSVG11ConditionalProcessing*` integration tests also fail, including existing language-selection coverage and the new Shape Feature Render checks. The direct table-driven `requiredFeatures` token semantics test passes, but this does not validate end-to-end rendering. L2502 stays **待 CI / integration failure**, not completed.
- L2504's implementation now uses exactly XML list-of-strings whitespace (space, tab, LF, CR); its direct helper coverage passes in this run. Keep this separate from the unresolved renderer integration failures.
- **Next:** construct a minimal public-Render fixture for `switch` with no conditions, systemLanguage, and requiredFeatures, then trace the root-to-child render path before changing feature capability declarations. In parallel, isolate one BackgroundAlpha direct invocation with explicit frame/surface and budget accounting; do not batch speculative changes across modules.


## L2506 — Make conditional-processing integration fixtures namespace-conformant (2026-12-21)

- Exact-HEAD Run #18672 exposed five failures in public-Render conditional-processing integration cases. Source audit found the fixtures used unqualified `<svg>` elements without the required SVG namespace declaration, while this renderer intentionally applies SVG presentation-attribute semantics only to SVG-namespace elements.
- Updated the grouped conditional-processing fixtures (including switch, Shape, language, direct gating, and use-shadow-tree cases) to declare `xmlns="http://www.w3.org/2000/svg"`. No production behavior was changed in this batch.
- This is a fixture correction, not evidence that the feature implementation is correct; exact-HEAD CI must verify the corrected cases before L2502 can be accepted.


## L2507 — Preserve legacy unnamespaced SVG document compatibility (2026-12-21)

- CI #18672 showed widespread rendering failures across legacy fixtures, many of which use an unqualified root SVG element and unqualified descendants. Parser audit found those nodes retained an empty namespace identity, while SVG presentation-attribute/property applicability requires SVG namespace identity.
- Add a narrowly scoped compatibility mode only when the document root is an unqualified SVG root: unqualified elements in that legacy document are assigned the SVG namespace identity internally. Explicit foreign namespaces remain foreign. For a namespaced SVG root, an empty-namespace descendant remains unqualified/foreign and is not rendered as SVG.
- Add paired parser/public-Render regression tests in the existing svg2image_test.go. This is a compatibility extension, not a relaxation of namespace processing for namespace-qualified SVG documents. Acceptance depends on exact-HEAD CI.


### L2507 refinement — Preserve explicit namespace reset in legacy documents

The legacy-root compatibility is now represented as a synthetic default SVG namespace on the unqualified root, rather than relabeling every unqualified descendant after parsing. This preserves XML namespace reset semantics: a descendant that explicitly declares `xmlns=""` remains unqualified/foreign even when the root omitted `xmlns`. Added a third regression test for this case. The previous L2507 CI evidence remains pending; this refinement must be validated with the new exact-HEAD run.


## L2508 — Legacy namespace compatibility and exact-head validation checkpoint (2026-12-21)

- Current main HEAD: `0e2935218e73e0758f5dc77912ee9c17bc58b663`; exact-head Run #18676 (`50702332340`) is running Test, with Vet pending.
- L2507 implements the missing root default namespace as a synthetic SVG namespace declaration, preserving XML namespace reset semantics for descendants with explicit `xmlns=""`. L2506 corrects the conditional-processing fixtures to use SVG namespace-qualified elements.
- Acceptance remains **pending CI**. The previous exact-head Run #18672 had Test FAIL / Vet PASS and 3,562 failure records; broad module failures remain open. Do not advance protocol coverage on source inspection alone.
- Next: inspect #18676, then take one reproducible BackgroundAlpha snapshot/budget failure as the next implementation slice. Keep tests in `background_test.go`; fix root causes, not expected outputs or workflow gates.


## L2509 — CI cancellation correction and BackgroundAlpha investigation (2026-12-21)

- Active branch: `main`; current exact HEAD `c0a93bf35dec6a984b3a66ace4ecedd721168be7`.
- Correct status: #18676 and #18677 are cancelled; #18678 is queued and has not started its test job. Do not describe any as running or passing.
- Run #18672 logs provide reproducible evidence: multiple integration tests expected `ErrTemporaryPixelLimit` but received nil; other BackgroundAlpha graph cases output alpha 0. Direct alpha-surface helper tests are not sufficient to validate the public Filter execution path.
- Next: trace `applySVGFilter` invocation setup, budget reservation, BackgroundAlpha lookup and cleanup against the failing grouped tests. Fix the root cause; keep regressions in `background_test.go`; run exact-HEAD Actions and report test/vet independently. No coverage credit until verified.
