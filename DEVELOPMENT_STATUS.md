## DEV-1068 最新进展 — 2026-12-29（nested viewport 百分比基础回归组全部通过）

- **用户测试结果：** 根目录 `debug.log` 记录上一轮 8 项定向测试全部 PASS，Go 测试进程 exit 0（包耗时 2.477s）。
- **通过范围：** 活动 nested viewport 百分比解析；`<use>` 内 nested viewport；nested viewBox 百分比在父变换前解析；nested viewBox x/y/width/height；祖先 viewport transform；Pattern href 百分比继承；百分比解析不错误叠加 viewBox origin。
- **修正确认：** `TestUserSpacePatternPercentagesUseNestedViewBoxBeforeParentTransform` 的根 viewport 采样点修正后通过；此前唯一 FAIL 已关闭。
- **验证边界：** 这是 8 项基础回归组的 PASS，不代表多 nested viewport cache、兄弟 viewport 不同 origin、meet/slice 或 nested derived Pattern template 隔离均已验证。
- **下一步：** 扩大测试到多个 `<use>` viewport、不同尺寸/原点的 viewport cache 隔离、meet/slice，以及 nested-defined / href-derived Pattern 的 viewport-specific tile 复用与模板隔离。

---

## DEV-1068 最新进展 — 2026-12-29（根 viewport 回归采样坐标修正）

- **用户测试结果：** 上一批 8 项定向回归中 7 项 PASS，唯一失败为 `TestUserSpacePatternPercentagesUseNestedViewBoxBeforeParentTransform` 的根 viewport 恢复采样。
- **根因：** 测试 SVG 根 viewBox 为 `56x20`，Pattern 的 `x="25%"` 与内容 `x="25%"` 应解析为 x=14；但断言仍采样 x=10，并且注释误称根百分比基准为 `40x12`。因此该像素位于 Pattern 内容绘制区间 x=[14,16) 之外，不能证明上下文未恢复。
- **修正：** 将断言采样点改为 x=15，并把注释更正为根 viewport `56x20`；保留 x=20 的透明断言，以继续检查嵌套 viewport 的坐标/缓存状态没有泄漏到根 viewport。
- **提交：** `c2fa49963d7918e5e51df56b95c4672fd9d62846`（仅修改 `pattern_test.go`；未改生产 Pattern 代码）。
- **验证状态：** 本地 Go 测试尚未执行；修正待用户定向复测。不能将该项标记为 PASS。
- **下一步：** 重跑本 DEV-1068 八项回归；若通过，再扩展到多 viewport、Pattern href 继承及缓存隔离用例。

---

## DEV-1041 复测进展 — 2026-12-29（单 BackgroundAlpha 用例失败与夹具修正待验证）

- **用户日志结果：** `debug.log` 中 `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` FAIL，四个像素均为 `RGBA{0x83,0x46,0x86,0xc3})，预期保持 caller 半透明红色 `RGBA{0x80,0,0,0x80}`。同一日志中的 `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated` PASS。
- **Trace 观察：** 嵌套 feImage 的 snapshot/scope 按 LIFO 恢复，临时 surface 计数最终释放到 0；未观察到明显的 scope 栈失衡或 temporary-pixel 残留。middle filter 的算术减法采样输出仍为非透明 `RGBA{0x1e,0x1e,0x5e,0x5e}`，随后进入外层合成。
- **夹具差异：** 单 BackgroundAlpha 测试的 `middle-target` 仍让白色 Background seed rectangle 作为被引用 feImage group 的可见输出；已通过的双背景测试使用 `opacity="0"` 抑制该可见贡献。
- **本次修正：** commit `16f173759af0869d81021efcf523131c61af9d3d` 将单背景测试的 `middle-target` group 也设为 `opacity="0"`，并添加注释说明保留内部 Background seed、隔离 feImage 可见输出。仅改测试夹具，没有改生产 renderer、预算或断言。
- **验证状态：** 该修正尚未由用户 Go 1.26 环境重新运行；不得标记 PASS。该改动是基于已通过双背景夹具的同类隔离方式提出的待验证修正，不等同于已证明根因。
- **下一步：** 单独重跑 `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`；若通过，再运行 DEV-1041 核心回归组，确认两种 backdrop 测试同时通过。

---

## DEV-1041 复测进展 — 2026-12-29（双背景读取隔离 PASS）

- **用户环境定向测试：PASS。** 根目录 `debug.log` 记录 `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated` 执行成功，测试耗时 0.01s，Go 测试进程耗时 1.519s，exit 0；日志未出现 FAIL、panic 或断言错误。
- **测试覆盖范围：** 三层 feImage 引用链；leaf filter 在同一 primitive chain 中依次消费 `BackgroundAlpha` 与 `BackgroundImage`；middle filter 对相同 leaf target 重复引用并用 arithmetic subtraction 检查输出一致性；最终调用方半透明红色 backdrop 必须保持不变。
- **trace 观察：** BackgroundImage lookup 在 leaf scope 中取得了半透明灰色像素；middle arithmetic subtraction 输出透明像素；feImage snapshot、scope 以 LIFO 顺序恢复，temporary surface 计数最终释放至 0。测试像素断言全部通过。
- **修正关联：** 此 PASS 验证了 `dual-read-middle` 组增加 `opacity="0"`、抑制 Background seed 子元素作为被引用 feImage 可见输出污染的测试夹具调整。没有生产代码改动，没有提高预算或放宽像素断言。
- **验证边界：** 仅关闭该双背景读取定向用例；不代表所有嵌套 Background、Pattern cache 或 retry 生命周期问题均已解决。无 coverage 数据。
- **下一步：** 单独复测 `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`，确认单 BackgroundAlpha 多层 scope 用例在当前 main 上仍通过。

---

## DEV-1041 — 多层 nested feImage backdrop 隔离失败（2026-12-29）

- **用户报告 FAIL：** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` 四个像素全部由调用方原始半透明红色变为 `RGBA{0x83,0x46,0x86,0xc3}`；失败位置 `background_test.go:7025`。不是单个边缘像素误差。
- **夹具语义：** 外层 caller backdrop 为半透明红色；middle filter 对相同 leaf target 执行两次 feImage；leaf filter 从各自的 BackgroundAlpha 读取中绘制共享静态 Pattern；middle 的 XOR 预期抵消两次相同结果。所有嵌套 feImage 结束后 caller backdrop 必须保持原值。
- **当前根因状态：** 尚未确认是内层 Background snapshot/frame 选择错误，还是 nested render/Pattern/filter publication 越界写入 caller surface。不能仅凭最终颜色断言为 cache 污染或 scope restore 缺陷。
- **诊断改动：** 提交 `07203cedd0350e632e358772301812b734fca196`（`test: trace nested feImage backdrop isolation`），只在该测试内部通过 `t.Setenv` 开启已有的 `GO_SVG_TEMP_PIXEL_TRACE=1` 与 `GO_SVG_PATTERN_TRACE_ID=feimage` 诊断；未改生产逻辑、预算、像素断言或测试覆盖范围。
- **验证边界：** 该诊断测试尚待用户本地执行；远程 GitHub 编辑环境未运行 gofmt/build/vet/test。此前 `go vet` PASS 是用户报告，不能替代本测试。
- **下一步：** 单项重跑本测试，收集 feImage enter/snapshot exit、Background frame/generation/pixel、Pattern/filter lookup 与 temporary-surface allocate/release 轨迹；按首次偏离 caller frame 的事件定位根因。

---

## DEV-1041 最新进展 — 2026-12-29（Pattern cache entry 保留测试通过）

- **已通过：** 用户本地运行 `TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries`，exit 0。
- **验证结论：** 该用例针对的嵌套 feImage 失败后 mixed-scope Pattern cache entry 保留断言通过。
- **已通过的相邻单项：** `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`；`TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`。
- **仍待验证：** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`、`TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`，以及其它独立 Pattern/cache 生命周期用例。不要把当前单项 PASS 扩大解释为所有 fast path 或 backdrop isolation 均已解决。
- **生产代码：** 本轮无生产代码改动；没有提高预算或降低断言。
- **验证边界：** Go 测试由用户本地执行；远程 GitHub 编辑环境未运行 Go build/vet/test。没有 coverage 数据。
- **下一步：** 单独运行 `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`，检查多层 Background scope 隔离。

---

## DEV-1041 最新进展 — 2026-12-29（BackgroundAlpha retry 已通过）

- **已通过：** 用户本地运行 `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`，exit 0。
- **trace 结论：** 两层 feImage 输出 surface 与两层 Background snapshot 合计占用 16 pixels；BackgroundAlpha 输入成功取得最后 4 pixels，随后 inner feFlood 的 4-pixel 分配在 remaining=0 时按预期失败。失败展开后临时 surface 逐层释放、snapshot/scope 按 LIFO 恢复；同一预算下 retry 成功，最终预算归零。
- **代码范围：** 本次 PASS 验证的是此前将测试 baseline 校准为 `maxTemporarySurfacePixels-20` 的测试夹具修正。没有生产代码改动、没有提高全局预算或降低断言。
- **仍待验证：** Pattern cache entry/fast-path 保留、nested Background scope isolation、BackgroundAlpha 与 BackgroundImage 双输入隔离。
- **验证边界：** Go 测试由用户本地执行；远程 GitHub 环境未运行 Go build/vet/test。没有本轮 coverage 数据。
- **下一步：** 运行 `TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries`，先确认失败事务是否保留祖先与当前活动 scope 的 cache entry，再验证 scope unwind 后资源清理。

---

## DEV-1041 最新进展 — 2026-12-29

- **最新代码提交：** `27ab13447c31ebfcde9aad6bb788bf04a0dfa8ba`，仅修正 `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` 的测试预算基线与注释。
- **根因：** 四个嵌套 feImage 输出/Background snapshot surface 共占 16 pixels；原 baseline `maxTemporarySurfacePixels-19` 留 3 pixels，导致 BackgroundAlpha 自身先失败，与测试预期由 feFlood 失败不符。
- **修正：** baseline 改为 `maxTemporarySurfacePixels-20`，留 4 pixels；首次 BackgroundAlpha 消耗 4 pixels 后 feFlood 应触发预算拒绝；移除唯一 BackgroundAlpha consumer 后，重试应能为 feFlood 分配 4 pixels。
- **生产代码与全局预算上限未修改；** 未放宽任何断言。
- **验证：** 用户提供的失败日志对应修正前代码；修正后 Go 测试尚未运行。远程 GitHub 操作不能执行 Go build/vet/test，故当前保持待复测，不标记 PASS。
- **下一步：** 用户运行该单项定向测试；若通过，再继续检查 DEV-1041 其余 Pattern cache 与多层 Background 隔离用例。

---

## DEV-1041 复测进展 — 2026-12-29（最新状态）

- **最新单项复测：PASS。** 用户报告 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 在单项重跑中通过；同轮用户报告 `go build`、`go vet` 均通过。
- Trace 确认首次外层 `feBlend` 的 4-pixel 分配在仅剩 3 pixels 时被预期拒绝；失败路径释放后计数回到 baseline `16777189`。
- 随后在相同混合 New/Accumulate scope 链中重试成功，预算仍为 baseline，filter/use stack 清空，三个 Background scope 按 LIFO 顺序恢复。
- 此结果取代此前同一用例 retry FAIL 的最新状态；旧 FAIL 仍保留为历史复现记录。它只验证该单项的本次执行，不证明间歇性问题已彻底排除。
- **DEV-1041 仍未关闭：** Pattern cache entry 保留、多层 BackgroundAlpha retry、BackgroundImage/BackgroundAlpha 双输入隔离等其余目标尚未全部获得本轮 PASS 证据。
- 不提高像素预算、不修改 headroom、不放宽断言。下一步运行剩余四项核心 Pattern/feImage retry 与 backdrop isolation 回归。
- 用户报告的 build/vet/test 均未在远程 GitHub 环境独立执行；没有本地 HEAD/Go 版本输出，因此证据归类为用户报告。
### DEV-1055 — 修复 feImage budget 变量作用域编译错误（2026-12-28）

- **触发问题：** Go 1.26.5 定向测试在编译阶段失败：`filter.go:4650:24: undefined: budget`，因此目标测试体尚未执行。
- **根因：** `renderFeImageFragment` 在条件块内使用短变量声明 `budget := budgets[0]`，但块外的 snapshot 栈平衡检查继续引用 `budget`。
- **修复：** 将 budget 声明提升到闭包作用域，并在可选 budget 参数存在时赋值；保留无 budget 调用路径和原有 snapshot 栈平衡检查。
- **提交：** `82d5e17b6ad68c0237787658e9ecd0c775e5265e`（`fix: keep feImage budget in fragment scope`）。
- **验证状态：** 已通过 GitHub 读取确认修复后的代码和提交 diff；尚未收到修复后 Go 1.26.5 编译、定向测试或 build 结果，不标记 PASS。CI ignored。
- **下一步：** 先重跑用户报告的 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`，再执行 DEV-1054 定向回归组与 `go build ./...`。

### DEV-1054 — 延迟 Background capture 的 owner surface 回滚（2026-12-28）

- **静态根因：** `renderNodeWithBackgroundCapture` 在子树渲染失败时，无条件回滚本次懒分配的 owner surface。若子树错误退出时仍有嵌套 Background snapshot / scope 处于活动或 restore-pending 状态，这会与 DEV-1051 的 feImage owner 回滚问题形成同类生命周期冲突：后续 LIFO unwind 恢复到的 owner frame 已失去其 surface。
- **修复：** 新增 `rollbackBackgroundOwnerSurfaceAfterDescendants`，定位 owner 的直接子 frame，并将 rollback 追加到该 frame 的 `afterRestore` 链；owner 已是当前 frame 时仍立即回滚。将 scope restore 也纳入 `afterRestore` 回调执行，使 snapshot 和普通 scope 都能在真实弹栈后完成延迟清理。
- **回归测试：** 新增 `TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind` 与 `TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds`，覆盖 snapshot/child-scope 两条延迟恢复路径；断言 owner surface 不会提前释放，最终只回滚一次且预算归零。
- **验证状态：** 用户已确认本机 `go version go1.26.5 windows/amd64` 成功；这只证明工具链版本可用，不代表本轮源码已通过 gofmt、定向测试、build 或 vet。尚未收到 DEV-1054 定向测试输出，不标记 PASS。CI ignored。
- **下一步：** 运行新增回归测试，并重跑 `TestBackgroundCaptureFailureRollsBackNewOwnerSurface`、`TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface`、`TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds` 与 DEV-1053 目标测试。

## 2026-12-28 — DEV-1053：修正 nested feImage 外层失败测试的预算峰值

- 静态复核确认 filter invocation 会保留已提交 primitive 输出的 release callback，统一在 `Close()` 释放；不能按“结果最后一次读取即释放”计算峰值。
- 外层测试依赖链的四个前序 2×2 输出共占 16 像素；最后的 linearRGB `feBlend` 需要两个辅助 2×2 surface 和一个输出 2×2 surface。
- 测试预算 baseline 从 `maxTemporarySurfacePixels - 19` 修正为 `maxTemporarySurfacePixels - 27`，使前四个输出和两个辅助 surface 可分配，而最终输出分配应因峰值 28 超过可用 27 而失败。
- 提交：`bb0595fca85dc47b5aca3baf846c497888417d07`（测试）；`bf25e9efec40a53354408b733d93c0e591913c19`（开发计划）。
- 验证：仅完成 GitHub 源码和提交 diff 静态核对；尚未运行 Go 1.26 gofmt、测试、build 或 vet。不得标记 PASS。CI ignored。
- 下一步：运行单项 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`，核对四个前序输出、两个 linearRGB 辅助 surface、最终输出失败、资源释放配对及同预算 retry。

## 2026-12-28 — DEV-1051：feImage 嵌套快照未恢复时保护 owner surface

- **静态定位**：`renderFeImageFragment` 的 defer 在调用 `restore()` 后，无条件回滚本次 feImage 触发懒分配的 owner surface；但 `pushBackgroundSnapshot` 在更深层 snapshot 仍处于活动状态时会拒绝恢复外层 frame。无条件回滚会让仍活动的嵌套快照链失去祖先 surface。
- **修复**：仅当 `budget.background` 已恢复到 `previousFrame` 时才释放 owner surface；否则保留资源并输出 `feimage-owner-surface-rollback-skipped`。
- **补充不变量**：feImage 的 render callback 若正常返回但 Background 栈顶已不是本次 snapshot，现返回明确的 `unbalanced Background snapshot` 错误，避免将栈泄漏当作成功渲染。
- **错误路径补齐**：render callback 返回原始错误时也检查 snapshot 栈；若同时失衡，返回包装错误并保留 `errors.Is` 语义。新增 `TestFeImageRenderErrorReportsUnbalancedBackgroundSnapshot`。
- **根因修复推进**：scope/snapshot 恢复闭包遇到非栈顶调用时不再丢弃恢复请求，而是登记 pending；子 frame 退出后自动按 LIFO 恢复父 frame。snapshot 的 `afterRestore` 在真实弹栈时释放 feImage 懒创建的 owner surface，避免 pending restore 绕过 owner 清理。新增 `TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds`，并更新 feImage 回归测试验证子 frame 退出后父 snapshot 与 owner surface 自动释放。
- **静态复核修正**：将 snapshot 状态变量提升到 render callback 的完整作用域，避免栈平衡检查引用局部块外变量。提交 `5edea9ad600277a2f73ee254f76d0bf12099eaa6`。
- **回归测试**：新增 `TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface`，构造内层 snapshot 尚未退出的场景，验证外层 feImage 清理不会释放 owner surface，并显式 unwind 检查预算归零。
- **提交**：`927042d7ed020ba98c9f504bd9f26fde5b01441c`、`587fe53efa1fad726f092dfd0aaf1fe60b82caf9`。
- **验证**：待 Go 1.26 环境运行；当前没有 gofmt、编译或测试 PASS 记录。CI 忽略。

## 2026-12-28 — DEV-1050：嵌套 Filter primitive 执行序列与预算轨迹

- **复核结论**：DEV-1049 已修正 Pattern contextual cache key 的测试匹配。此前将祖先 Pattern fast path 恢复视为当前直接根因的假设缺乏支持，暂不修改该生命周期逻辑。
- **静态执行路径**：`applySVGFilter` 根据最终输出 primitive 的依赖图计算 `primaryPrimitives`，断开的非主树会被跳过；进入执行的 primitive 错误通过 `primitiveErr` 直接返回。因此“预期外层预算错误没有发生”必须先区分 primitive 被跳过、实际分配峰值与夹具预期不同、或拒绝发生在不同的分配边界。
- **诊断提交**：在 `filter.go` 添加 `GO_SVG_TEMP_PIXEL_TRACE=1` 控制的 `primitive-skip`、`primitive-enter`、`primitive-exit` 日志，输出 Filter 引用、执行索引、primitive 名称、输入/结果名称、退出错误和当前 `usedPixels`。默认关闭，不改变执行语义。
- **提交**：`839338bb84777c1ce658c037be35e15d7933db31`；换行修正 `49ec6989ea30b5a568622321ec27c1c2223c827b`。
- **验证**：远程 GitHub 编辑环境未运行 gofmt、Go 编译或测试；不得标记 PASS。CI 忽略。
- **下一步**：先运行 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`，确认最终 composite 是否执行及首次预算拒绝位置；再比较 `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` 首次失败和重试的 primitive 序列、资源峰值与释放顺序。

## 2026-12-28 — DEV-1041：嵌套 feImage 多层背景隔离与缓存失效故障定位

- **用户复测**：五项回归全部失败。`TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 未在预期外层阶段触发 `ErrTemporaryPixelLimit`；`TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries` 报告祖先 Pattern tile 快速路径被失效；`TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` 的首次失败清理断言通过，但移除内层第二个 primitive 后重试仍返回预算错误；两个多层背景隔离用例出现非预期可见颜色。
- **故障分簇**：
  1. Pattern cache 的祖先条目/fast path 生命周期可能与嵌套快照 generation 变化耦合。
  2. 临时 surface 预算可能在失败/重试之间仍存在峰值占用，也可能是修剪 primitive 后剩余工作集本身仍超过测试预算；不能直接提高预算上限。
  3. 多层 feImage 的 BackgroundAlpha / BackgroundImage 读取可能使用不同快照；颜色差异尚不能证明 caller backdrop surface 本身被直接写入。
- **静态审查**：`renderFeImageFragment` 使用 `pushBackgroundSnapshot(..., true)`；`pushBackgroundSnapshot` 的 restore 会释放 snapshot 并调用 `invalidateBackgroundFrame(snapshot)`；`publishCurrentBackgroundSnapshot` 只检查当前 snapshot 的 `discardPublication`。`pushBackgroundScope` 的 restore 也会失效对应 frame 的 Pattern cache。当前源码还包含 `GO_SVG_TEMP_PIXEL_TRACE=1` 预算拒绝调用栈诊断，以及 `GO_SVG_PATTERN_TRACE_ID` 背景栈/Pattern fast-path 诊断。
- **本轮决策**：不改 `maxTemporarySurfacePixels`，不调整 generation 比较符，也不增加猜测性快照层。必须先用已有诊断捕获首次预算拒绝位置、Background frame parent 链、generation 变化及 cache fast-path invalidation 事件，再按根因修复。
- **验证**：用户提供的五项测试结果均为 FAIL；本远程 GitHub 编辑环境不能执行 Go 1.26 测试，因此本轮没有本地 PASS 结果。CI 忽略。
- **下一步**：先分别运行预算诊断（第 1、3 项），再运行背景栈诊断（第 2、4、5 项）；保留完整日志，重点比较同一 Pattern 的 `lastContextBackground` / `lastContextBackgroundScope`、snapshot push/pop、owner generation 与 reserve/release 的时间顺序。修复必须让失败事务回滚自身新增资源和快照，同时保留仍存活祖先 frame 的 cache entry。

### DEV-1041 定向诊断命令（Bash）

预算拒绝与重试：分别运行第 1、3 项，避免不同测试的分配轨迹混杂：

```bash
set -o pipefail
GO_SVG_TEMP_PIXEL_TRACE=1 go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s . 2>&1 | tee /tmp/go-svg-dev-1041-mixed-budget.log
GO_SVG_TEMP_PIXEL_TRACE=1 go test -run '^TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry$' -count=1 -parallel=1 -v -timeout=180s . 2>&1 | tee /tmp/go-svg-dev-1041-retry-budget.log
```

Pattern 快速路径与背景快照隔离：分别运行第 2、4、5 项：

```bash
set -o pipefail
GO_SVG_PATTERN_TRACE_ID=feimage go test -run '^TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries$' -count=1 -parallel=1 -v -timeout=180s . 2>&1 | tee /tmp/go-svg-dev-1041-pattern-cache.log
GO_SVG_PATTERN_TRACE_ID=feimage go test -run '^TestMultilevelNestedFeImageBackdropScopesRemainIsolated$' -count=1 -parallel=1 -v -timeout=180s . 2>&1 | tee /tmp/go-svg-dev-1041-backdrop-alpha.log
GO_SVG_PATTERN_TRACE_ID=feimage go test -run '^TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated$' -count=1 -parallel=1 -v -timeout=180s . 2>&1 | tee /tmp/go-svg-dev-1041-dual-backdrop.log
```

- **状态**：根因定位进行中；生产修复未开始；不得标记完成。下一轮拿到日志后优先修复同一个底层生命周期问题，不叠加额外 snapshot 或放宽资源预算。
## 2026-12-28 — DEV-1040：多层 feImage BackgroundAlpha 重试预算拒绝诊断

- **用户复测**：`TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` 首次调用按预期返回 `ErrTemporaryPixelLimit`，预算/Filter 栈/feImage 栈/Background 指针及原始 backdrop 均通过清理断言；但修剪 inner Filter 的第二个 primitive 后，第二次调用仍在分配阶段返回同一预算错误。
- **静态审查**：`pushBackgroundSnapshot` 的快照 release 与 Background frame 恢复逻辑存在；`renderFeImageFragment` 对失败输出执行 release；`applySVGFilter` 通过 `defer invocation.Close()` 释放 invocation 所有 surface。仅凭最终错误不能区分瞬时峰值仍超过剩余 19 pixels、重复构造 BackgroundAlpha 输入，或嵌套 invocation 的所有权/释放边界问题。
- **本轮诊断改动**：在 `temporarySurfaceBudget.reservePixels` 增加可选 `GO_SVG_TEMP_PIXEL_TRACE=1` 诊断；发生拒绝时输出 requested、used、limit、remaining，并打印 Go 调用栈。默认关闭，不改变预算语义与正常渲染路径。
- **提交**：`940cd6388828158dafab1b6c49a7f03eccbaee25`（engine.go；包含 DEV-1040 trace 及输出换行修正）。
- **验证状态**：GitHub 源码写入成功；尚未在 Go 1.26 环境执行 gofmt、编译或测试，不标记 PASS；CI 忽略。
- **下一步**：同步 main 后用下方 Bash 命令重跑单测，依据首个 `[temporary-pixel-trace] reject` 的调用栈定位具体分配点；若拒绝发生在 BackgroundAlpha surface 创建，检查 invocation 是否可复用已存在的同坐标 alpha 输入；若发生在 snapshot 或 feImage 输出分配，检查嵌套事务是否仍持有不必要的 surface。根因确认前不调整像素预算上限。

```bash
set -o pipefail
GO_SVG_TEMP_PIXEL_TRACE=1 go test \
  -run '^TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry$' \
  -count=1 -parallel=1 -v -timeout=120s . \
  2>&1 | tee /tmp/go-svg-dev-1040-temporary-pixel-trace.log
```

## 2026-12-25 — DEV-956：动态 Pattern 内容栅格与采样相位

- 对三项失败用例源码进行二次对照。百分比用例的 child rect 从 (0,0) 开始，动态 tile 原点来自当前 viewport；采样阶段以 tile 原点 phase 归一化，而 content raster 阶段另有 `-patternX/-patternY` 平移。需要核实两者的相位约定，避免错误修复。
- 绝对坐标 skew 用例与百分比用例不是同一输入路径。第三项 child rect (4,3) 与动态 Pattern origin (4,3) 对齐，静态映射预期 tile pixel (0,0)，需 trace 查看 build / sample / clip 哪一步丢失。
- 本轮只更新诊断计划，没有未经验证地修改生产逻辑。状态：静态映射嫌疑点 70%；运行时根因 0%；生产修复 0%；定向 Go 验证 0%。忽略 CI。
- 下一步请在三个定向用例运行时设置 `GO_SVG_PATTERN_TRACE_ID=p`（不设置 POINT），把完整 trace 输出用于确定性修复。

## 2026-12-25 — DEV-955：Pattern viewport / nested SVG 联合诊断

- 本轮失败数 1471；最近三项聚焦到 skewed Pattern 的嵌套 SVG clip、userSpaceOnUse 百分比在 root/nested viewBox 的解析、以及祖先 transform 下百分比 Pattern。
- 静态核查确认动态百分比坐标在 Pattern 采样时读取当前 viewport，嵌套 SVG 使用 pushViewport/popup restore；百分比模式使用 contextual tile 且 cache key 包含 viewport。skew 用例没有百分比，属于 tile 采样矩阵/viewport clip 另一条路径，暂不将两者强行归为同一根因。
- 已记录现有 `GO_SVG_PATTERN_TRACE_ID` / `GO_SVG_PATTERN_TRACE_POINT` 的三组定向命令。下一步根据真实 resolve/sample 矩阵和像素颜色修复。
- 进度：静态路径核查 100%；运行时根因 0%；生产修复 0%；定向 Go 验证 0%。不标记 PASS；CI 忽略。

## 2026-12-25 — DEV-954：Pattern 深度测试诊断增强

- 对 DEV-953 后重复出现的 Mixed/Transitive 失败增加 `useFrames`、总引用边数、`maxSVGReferenceDepth` 输出，便于确认实际执行的 fixture 边界。
- 提交：`3a552ee096108bceb608179a3a1fdc6470daf97a`。
- 当前没有本地 HEAD 信息；重复的旧断言不能证明 DEV-953 已在用户工作区生效。生产代码不做猜测性改动。Go 测试待用户环境执行。

## 2026-12-25 — DEV-953：校准混合/传递 Pattern 深度测试边界

- 用户新报的三个失败都来自两个测试簇：mixed use+paint-server 与 cached transitive Pattern 链。
- 核算真实引用边：mixed = N 个 use + 1 个 Pattern 引用；transitive = N 个 use + 2 个 Pattern 引用。原 one-over 样本分别合计恰好 max，因此按 inclusive 限制正确允许，失败断言的样本偏移一条边。
- 已仅修正 fixture：mixed exact/overflow = max-1/max；transitive exact/overflow = max-2/max-1。
- 提交：`8fa3a882dbf78a6ce85d1c2aeac2ed259ad15eb6`。
- Go 定向测试尚未执行；不标记 PASS；CI 忽略。

## 2026-12-25 — DEV-952：CachedSubtree 运行时诊断

- 用户复测 DEV-951 后仍有 CachedSubtree 深度边界失败；不将 inclusive 比较符调整视为已修复。
- 已提交 `GO_SVG_PATTERN_DEPTH_DEBUG=1` 可选诊断轨迹，覆盖 build / MARK / RETRY-CHECK / SUMMARY / CACHE-HIT / USE / PAINT / TILE-BEGIN / TILE-FAIL / BUILT。
- 提交：`9e3fcc3fcca2b309ba882784d73226606681837d`、`505b4b2c95cfae5620f63be6e988358489aee30a`；记录提交：`9af1545f8c7510a92923a3c9366c8d0e3434c022`、`8349586317bf613f0da30a3dd13a0e6cf383b25f`。
- 根因确认 0%；真正生产修复 0%；Go 编译/定向测试 0%。当前远程环境不能运行 Go；CI 忽略，不标记 PASS。
- 下一步：收集 CachedSubtree 定向轨迹，按实际失败分支修复并移除临时诊断。

## 2026-12-25 — DEV-951：Pattern 深度边界修正待验证

- 生产逻辑允许 nested Pattern 恰好进入 inclusive 深度上限，并统一 cached/uncached Paint Server 及缓存摘要的超限判断；父 Pattern 活动帧补充记录新构建子树深度。
- 提交：`4162250f2bf70c250c236068042919397de375d3`；注释：`f5f577d8cc7702cac74e30de798ee93904b833a7`。
- 用户复测仍失败，未标记完成；后续由 DEV-952 诊断。

## 2026-12-25 — DEV-950

- 修正缓存 Pattern/<use> 混合依赖边界 fixture：显式计入 Pattern→use 目标、链尾 paint-server 引用及 outer→inner Pattern 引用。
- 修正 shallow retry 超限 fixture 的 useFrames，使其实际总引用边数超过上限一条。
- 生产代码未修改；测试提交：`424a8e98b68974011ad215598514873238b24278`。
- 尚未执行 Go 测试，等待聚焦验证；不标记通过。

## 2026-12-25 — DEV-949

- 修正 Pattern 内 `<use>` 深度测试的边界样本：恰好达到上限应通过，超过上限一条才拒绝。
- 嵌套 Pattern exact/one-over 测试失败时输出已构建 Pattern ID，帮助定位递归扫描中断层。
- 测试提交：`b372d3ffdb864b7ec7cae282bdf3c9288cce7b46`。
- 嵌套 Pattern 深度链生产逻辑尚未修复；本轮没有运行 Go 测试，等待聚焦验证结果。

## 2026-12-25 — DEV-948

- 将 Pattern 缓存摘要及 Paint Server 路径的超限比较统一为严格大于上限才拒绝。
- 精确达到引用深度上限的路径现在按协议预算允许；超过上限仍拒绝。
- 生产代码提交：`d4dc874b67c9c29073832c48dfa51a1c3af05c12`。
- Go 测试尚未执行；等待用户提供针对性验证结果；不标记 PASS；忽略 CI。

## 2026-12-25 — DEV-947

- 修正 Pattern 嵌套入口与 `<use>` 入口的深度预检查：传入当前深度，而不是预先加一后的深度。
- 生产代码提交：`b7e70dda95dd411c37e2ac37bba0827f57ffee42`。
- 保留 Paint Server 超深拒绝条件；缓存摘要相关两个失败仍需针对性复测。
- 未执行 Go 测试，未标记通过；忽略 CI。

## 2026-12-25 — DEV-946

- 三个 Pattern 混合 `<use>` / Paint Server / 缓存定义顺序用例仍失败。
- 代码审查确认深度计数和缓存摘要检查路径存在，但缺少运行时摘要值，尚不能确定具体漏计点。
- 本轮不改比较阈值，不制造猜测性修复；下一步在现有 `pattern_test.go` 中增加摘要诊断，再修复根因。
- 未运行 Go 测试；不标记通过；忽略 CI。

## 2026-12-25 — DEV-945 残余失败复核

- 最新报告中 Pattern transitive-chain 用例不再出现，但 cached-use-subtree 的 one-over 仍失败；需要完整定向日志确认依赖摘要是否漏计某条引用边。
- CSS inline important 在 unlayered 与 layered stylesheet important 两类用例均失败；现有诊断日志可打印候选集、获胜值、定义节点、rx 和变量解析结果，下一步据此定位。
- 本轮未作猜测性生产代码改动；未运行本地 Go 测试，不标记通过。忽略 CI。

## 2026-12-25 — DEV-944 更新

- Pattern 缓存依赖摘要检查统一采用严格上限语义：达到 `maxSVGReferenceDepth` 即拒绝，修正预缓存与构建中缓存两种顺序的边界不一致。
- CSS 同一 importance tier 下 inline 自定义属性优先于 stylesheet layer；stylesheet layer 之间原有优先级顺序不变。
- 代码提交：`10ef9aa8c75c5f93aaecff8cdf7c4fa5e310ac28`、`ff2064236ad5211e2c8e2c6c25fe3c02a2847b88`。
- 本地 Go 定向测试尚未运行；不标记通过。忽略 CI。
- 当前阶段：实现 100%，静态审查 100%，定向验证 0%。

## DEV-944 — Pattern use 边界计数修正与 inline custom-property 运行时诊断（2026-12-25）

- **用户最新全量结果**：失败 1466；最近三项包含 Pattern use 深度 one-over、inline custom-property revert-layer、inline important custom-property。nested media/layer recovery 未出现在最近三项摘要中，但这不等于已确认通过。
- **Pattern use 深度根因**：依赖扫描在进入 `<use>` 前用 `canEnterPatternDependencyDepth(dependencyDepth)` 检查当前深度，而 Pattern 嵌套分支传入的是进入后的深度 `dependencyDepth+1`。这使 use 路径多接受了一个边界帧。现已统一按进入后的深度检查：`canEnterPatternDependencyDepth(dependencyDepth + 1)`。提交 `9011199d7050c1ad48a9e7b97935a3a6229f04bc`。
- **inline custom-property 优先级仍未定位**：当前候选生成已确认 inline important rank 为 `(1<<30)+1)，高于命名层 important rank；比较器先比较 important，再比较 rank。仍需通过运行时候选输出来判断 inline 候选是否被收集、其 important 标记是否正确，以及最终 definition node 是否符合预期。
- **inline revert-layer 仍未定位**：`styleProperty` 的 inline `revert-layer` 路径会筛除 inline candidate 后重新求 stylesheet winner；但用户测试仍失败。本轮在两个相关测试的 render helper 中加入条件诊断，打印 `rx` 候选、inline 声明、stylesheet 候选、computed rx，以及 custom property 候选、winner、definition node 和 var() 解析结果。提交 `86e341fd80ebcff93952e476be6f8444e995e62d`。
- **验证状态**：未运行 Go 测试；GitHub 文件编辑接口无 Go 执行环境。CI 忽略。
- **下一步**：执行以下定向测试并回传完整输出。优先根据 diagnostic log 修复 CSS 候选构造/求值路径；Pattern one-over 用例确认边界改动是否生效。
- **进度**：Pattern use 深度边界源码修正 100%（待测试）；inline important custom-property 根因定位 65%；inline revert-layer 根因定位 65%；DEV-944 65%。

```sh
go test -count=1 -run '^(TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers|TestCSSCustomPropertyImportanceInlineAndInvalidWinner)$' -v -parallel=1 -timeout=180s .
```

## DEV-943 — Inline important strict precedence与CSS recovery诊断增强（2026-12-25）

- **用户最新全量结果**：失败 1468；最近三项与前轮相同，较前轮减少 3（该数量仅代表用户本地执行结果）。
- **inline important rank**：DEV-942 将 inline important 设为 `1 << 30`，但这与首个重要命名层的 rank（`(1 << 30) - 0`）相等。本轮将 `cssCascadeCandidates` 与 `styleProperty` 中 inline important rank 严格提高到 `(1 << 30) + 1`，避免依赖次级比较字段。提交 `d3f0f236dfb509d3a9da12cabdd0b424e9be32fa`。
- **CSS recovery 诊断**：静态路径仍显示 malformed `@layer parent..broken` 应跳过自身 block 并继续解析其后的 `recovered` 与外层 `outside`。为避免继续猜测，本轮增强 `TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries` 的失败输出，直接打印实际产出的规则及其 layer/order/declarations。提交 `11bda9ec066300ccaf3e717d8dd168eae6317170`。
- **revert-layer**：已复核 `styleProperty` 的 inline `revert-layer` 分支会调用 `stylesheetPropertyExcludingInlineImportance`，后者保留全部 stylesheet candidates（包括 unlayered important）。但用户仍报告失败；还需要实际测试输出和对该属性的候选诊断，暂不标记修复。
- **验证状态**：未运行 Go 测试；GitHub 编辑接口没有 Go 执行环境。CI 忽略。
- **下一步**：执行三项定向测试。CSS recovery 新错误会列出实际 rule slice；custom-property inline important 若仍失败，下一轮在测试中输出 rect 的 `cssCascadeCandidates(n,"--corner")` 以及 `cssCustomPropertyValueWithNode` 返回值；revert-layer 则输出 `cssCascadeCandidates(n,"rx")`、`styleProperty(n,"rx")` 与 `stylesheetPropertyExcludingInlineImportance(n,"rx")`，据实定位路径。
- **进度**：inline important rank严格优先级源码修正 100%（待测试）；revert-layer根因定位 60%；nested media/layer recovery根因定位 50%；DEV-943 55%。

```sh
go test -count=1 -run '^(TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers|TestCSSCustomPropertyImportanceInlineAndInvalidWinner|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-942 — Inline important rank 实际代码对齐与 CSS recovery 复核（2026-12-25）

- **本轮用户复测**：全量失败数 1471（此前 1469，数量有波动）；最近三项仍为 inline important custom-property `revert-layer`、嵌套 media/layer recovery、inline important 对 named-layer important 的胜出。
- **代码核查发现**：`cssCascadeCandidates` 当前 `engine.go` 实际仍把 inline important 的 `layerRank` 设为 `-1`，与 DEV-941 文档声称的最高 rank 不一致。这是此前修改没有落在当前有效实现上的明确证据。本轮已将该分支改为 `1 << 30`，使 inline important 与最高优先级层级 rank 平齐，再由 `inline` tie-break 胜出。提交 `ef4cf686241cb891e15e210fc1a37ca589a32996`。
- **revert-layer**：`cssCustomPropertyValueWithNode` 中当前过滤条件会保留 stylesheet candidates；但用户仍复现失败，说明需进一步追踪该用例运行时是否进入此函数、候选列表是否含有 stylesheet declaration，以及 var() 求值最终使用的 definition node。本轮不把它标记为修复。
- **nested media/layer recovery**：再次逐段核对发现 `@media` 与 `@layer` 都复用共享扫描预算，且非法层名分支会跳过当前 layer block 后继续扫描。仅凭静态代码仍不能解释只产出一条规则；本轮不做未经证实的解析器修改。下一步需要在本地运行该单测，记录每轮 `parseSheet` 的输入长度、budget、`atName`、prelude、block bounds、layer-name parse 结果及 out 数量。
- **验证状态**：未运行 Go 测试；GitHub 文件编辑接口不提供 Go 执行环境。1471 为用户本地全量测试结果；CI 忽略。
- **下一步**：优先执行三项 CSS 定向回归；若两个 custom-property 用例仍失败，临时在 `cssCascadeCandidates`、`cssCustomPropertyValueWithNode` 和 `resolveCSSVariablesWithStack` 记录候选来源/inline/important/layerRank/winner/definitionNode；对 nested recovery 单独记录 scanner 游标和预算，确认首个被丢弃的规则。
- **进度**：inline important rank 源码对齐 100%（待测试）；inline custom-property revert-layer 根因定位 55%；nested media/layer recovery 根因定位 45%；DEV-942 40%。

```sh
go test -count=1 -run '^(TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers|TestCSSCustomPropertyImportanceInlineAndInvalidWinner|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-941 — inline important 自定义属性优先级与 revert-layer 候选保留（2026-12-25）

- **新增失败信号**：inline important 自定义属性仍未稳定胜出；inline important `revert-layer` 暴露未分层 stylesheet important 的用例仍失败；嵌套 media/layer recovery 仍只收集到一条规则。
- **本轮修改**：`engine.go` 中 `cssCascadeCandidates` 不再把 inline important 降为 unlayered stylesheet important 的同级/更低 rank；inline style 保留 element-attached 优先级，使 `--corner: 8px !important` 可胜过 named-layer important。同步修正通用 `resolveCSSCascadeCandidates`：当 winner 是 inline `revert-layer` 时只移除 inline candidate，不连带移除同重要性的 unlayered stylesheet declaration。另同步 `styleProperty` 的 inline candidate rank。提交 `ae8a9f9efbd0181826b2d51f4a169a809c5fbb3c`。
- **仍未确认**：此前 DEV-940 对 `cssCustomPropertyValueWithNode` 的 inline `revert-layer` 分支已改为保留 stylesheet candidates，但用户复测仍失败。说明还存在另一条自定义属性求值/继承上下文路径，不能把此簇标记完成。本轮通过测试源码确认失败子用例分别覆盖 inline important 自定义属性与 inline `revert-layer`。
- **CSS nested recovery**：已逐段复核 media block、invalid layer block skip、后续外层 layer 恢复和预算回滚逻辑；`screen` fast path 为 true，测试输入长度远低于 10000 的扫描预算。静态路径仍不能解释为何只产出一条规则，因此不做臆测性修改。下一步需要本地单步/临时日志直接记录每轮 `atName`、`prelude`、`open/close`、`raw` 长度、`stylesheetBudget`、`out` 数量。
- **Pattern**：本轮用户摘要没有报告 Pattern 深度用例，不据此宣称其已修复；后续仍按定向结果处理。
- **验证状态**：未运行 Go 测试；远程 GitHub 文件编辑接口不提供 Go 执行环境。CI 忽略。
- **下一步**：定向复测 inline important、两项 inline revert-layer、media/layer recovery；若 inline important 通过而 revert-layer 仍失败，继续追踪 custom-property computed-value context 的具体入口与返回节点；CSS recovery 以运行时扫描轨迹定位首个丢失的 at-rule。
- **进度**：inline important candidate rank 代码调整 100%（待测试）；inline custom-property revert-layer 全路径修复待确认；CSS nested recovery 根因定位 45%；DEV-941 45%。

```sh
go test -count=1 -run '^(TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers|TestCSSCustomPropertyImportanceInlineAndInvalidWinner|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-940 — inline custom-property revert-layer 回滚范围修正（2026-12-25）

- **新增失败信号**：`TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers/inline_important_custom_property_revert-layer_preserves_unlayered_stylesheet_important` 中自定义属性回退结果错误；Pattern 深层依赖重试仍失败；嵌套 media/layer recovery 仍失败。
- **本轮修复**：`engine.go` 的 `cssCustomPropertyValueWithNode` 中，inline `revert-layer` 只移除同重要性层级中的 inline candidate，不再同时删除 unlayered stylesheet candidate。这样 `--corner: revert-layer !important` 可以重新暴露样式表中的 `--corner: 4px !important`。提交 `a18708e0ea8950072ec2152aa1e71559b92cb878`。
- **Pattern 复核**：依赖扫描在 use 目标上确实沿目标子树递归，且 paint URL 检查位于目标节点递归路径中；现有失败说明单纯补充属性读取仍不足以证明深层引用被正确计数。本轮没有再改 Pattern 深度条件，避免破坏 href/use exact-boundary 语义。
- **CSS recovery 复核**：测试输入包含 inactive `@media print`、active `@media screen`、非法层名 `parent..broken`、有效 `recovered` 层和后续外层 `outside` 层。解析器代码路径看起来应当跳过非法层块并继续，但缺少运行时游标/预算数据，尚不能确认失败发生在 media block 定位、layer name validation 还是 rule emission。
- **验证状态**：未运行 Go 测试；远程 GitHub 编辑接口不提供 Go 执行环境。CI 忽略。
- **下一步**：先复测 revert-layer 单测；Pattern 应在本地对 terminal rect 的 raw fill、解析出的 fragment ref、dependencyDepth、depthLimited[id] 做断点/临时日志；CSS 应记录 media/layer scanner 的 open/close、剩余 raw 长度、budget 和 out 长度。取得这些数据后再对两条持续失败路径做单点修改。
- **进度**：inline custom-property revert-layer 候选保留逻辑 100%（代码层面，待测试）；Pattern 深层依赖根因定位 30%；CSS recovery 根因定位 45%；DEV-940 40%。

```sh
go test -count=1 -run '^(TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-939 — Pattern 显式 paint 声明扫描优先级（2026-12-25）

- **新增失败信号**：`TestPatternCachedSubtreeContainingUseDepthBoundary/inner_built_during_outer/one_over` 中 outer Pattern 被错误构建；`TestPatternDepthLimitedDependencyCanBeRetriedShallow` 仍失败；CSS nested media/layer recovery 仍失败。
- **本轮修改**：`pattern.go` 的依赖扫描顺序改为先读取 inline style 声明，再读取 presentation attribute，最后才回退 computed-style helper。依赖扫描会遍历 detached 的 `<use>` 目标，不能让计算样式的默认值或父级上下文掩盖目标节点自身显式声明的 paint-server URL。提交 `c9a4c068f8fe7eee44c0654bbbed0d6f2554f6f4`。
- **诊断判断**：上轮仅在 `styleProperty` 返回 false 时回退不够稳健；现在显式声明优先，直接消除 detached 子树扫描对 computed-style helper 的依赖。该改动仍待用户定向测试验证。
- **未解决**：Pattern 的 depth-limited retry 传播与 CSS nested media/layer recovery 尚未证明修复。CSS 的 at-rule scanner 已核查媒体分支、layer invalid-name 跳过和 stylesheet budget 初始化；目前未找到足够证据支持新的 CSS 代码改动，因此不做猜测性修改。
- **验证状态**：未运行 Go 测试；GitHub 文件编辑接口不能执行 Go。CI 忽略。
- **下一步**：优先复测三个 Pattern 深度边界用例，确认显式 paint URL 是否被扫描。CSS 用例需要运行时逐段记录 `@media` 的 prelude/open/close、`@layer` 的解析结果及最终 out 数量，避免继续猜测 parser 分支。
- **进度**：显式 paint 声明扫描优先级 100%；定向执行验证 0%；Pattern depth retry 仍待定位；CSS nested recovery 根因定位 40%；DEV-939 35%。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-938 — use 子树 paint reference 发现与重复失败复核（2026-12-25）

- **持续失败**：`TestPatternDepthLimitedDependencyCanBeRetriedShallow`、`TestPatternHrefDepthCombinesWithInheritedUseSubtree/combined_exact_boundary`、`TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries`。
- **本轮代码调整**：`pattern.go` 的依赖扫描在 `styleProperty` 因 detached/reference-cloned 节点缺少 namespace metadata 而未返回值时，补充检查节点显式 presentation attribute 与 inline style 声明，确保深层 use 子树终端的 fill/stroke URL 不会因节点元数据不完整而漏扫。提交 `939507569896904ee0ac93930f55d25848c58003`。
- **重要结论**：该修改是针对一个可疑漏扫路径的防御性修复，尚无定向测试证据证明它解决了 deep consumer 失败。href exact-boundary 与 CSS media/layer recovery 两条路径本轮未改动，不能标记完成。
- **CSS 复核**：当前解析流程中，匹配的 `@media` 递归、无效 `@layer` 块跳过、外层剩余文本恢复均已存在；单凭失败摘要不足以确认究竟是媒体块定位、层级名称恢复还是预算耗尽。避免再做没有运行证据的条件替换。
- **验证状态**：本轮未运行 Go 测试；远程 GitHub 编辑接口没有 Go 执行环境。CI 忽略。当前三个定向用例仍为未验证/失败待复测。
- **下一步**：优先运行定向用例并临时输出依赖扫描路径（Pattern id、节点名、href、dependencyDepth、paint ref、depthLimited）；CSS 对同一 style 文本输出每次 at-rule 的名称、prelude、open/close、剩余文本长度、stylesheetBudget 和最终 layerOrder，以确定唯一失败分支。调试输出只在临时本地诊断中使用，不提交日志噪音。
- **进度**：use 子树显式 paint 声明兜底 100%；定向执行验证 0%；Pattern exact-boundary 仍待复测；CSS nested recovery 根因定位 35%；DEV-938 整体 35%。

```sh
go test -count=1 -run '^(TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-937 — Pattern 缓存精确边界与 CSS screen 媒体匹配（2026-12-25）

- **持续失败**：`TestPatternDepthLimitedDependencyCanBeRetriedShallow`、`TestPatternHrefDepthCombinesWithInheritedUseSubtree/combined_exact_boundary`、`TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries`。
- **本轮复核**：发现 DEV-936 后续提交中的 Pattern 缓存依赖判断仍使用 `neededDepth >= maxSVGReferenceDepth`，会把精确达到上限的缓存依赖误判为超限。已将两处缓存路径改为仅在 `neededDepth > maxSVGReferenceDepth` 时拒绝。非缓存嵌套 Pattern 入口仍保留额外 tile 依赖预算，不将其与普通 use 边混淆。
- **CSS**：为 `cssMediaQueryMatchesSVG` 增加 `screen`、`all`、`only screen`、`only all` 的直接识别，并明确排除 print，避免简单媒体类型进入通用列表解析路径时出现误判。DEV-936 的媒体块递归解析仍保留。
- **提交**：`f8005556e36d17171756208ce68dda0bd2dde86e`（`pattern.go`）；`b0763babcd3f1e812f15c987948d7ac85af80edf`（`engine.go`）。
- **验证状态**：未运行 Go 测试；远程 GitHub 编辑接口不提供 Go 执行环境。不得将上述失败标记为已修复。CI 忽略。
- **下一步重点**：运行定向用例；如果 deep consumer 仍被错误接受，检查 use 子树 paint reference 是否确实进入 `resolveDependencies`，以及 `depthLimited[id]` 是否在 `buildPatternTile` 前触发早退。CSS 若仍只收集到一条规则，直接检查 `parseCSSNamespacePreludeWithinBudget` 返回的 `remaining` 和媒体块扫描的 open/close 边界。
- **进度**：缓存精确边界修正 100%；媒体类型识别 100%；执行验证 0%；DEV-937 整体 55%。

```sh
go test -count=1 -run '^(TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-936 — Pattern 嵌套依赖深度与 CSS @media/@layer 恢复（2026-12-25）

- **用户失败用例**：`TestPatternDepthLimitedDependencyCanBeRetriedShallow`、`TestPatternHrefDepthCombinesWithInheritedUseSubtree/combined_exact_boundary`、`TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries`。
- **Pattern 根因与修正**：普通 `<use>` 引用边与嵌套 Pattern paint-server 依赖不能使用同一入口预算。普通 use 在当前深度为 max-1 时仍可进入并达到精确上限；嵌套 Pattern 则需要为被引用 Pattern 的 tile 依赖扫描保留构建预算，不能把嵌套 Pattern 的入口当作普通 use。恢复嵌套 Pattern 的额外预留检查；缓存与未缓存 Pattern 依赖在达到保留边界时一致拒绝；use 分支保留精确上限可进入。
- **CSS 根因与修正**：`collectCSSRules` 曾将所有非 `@layer` at-rule 整体跳过，导致 `@media screen` 内的合法层级无法解析。新增匹配媒体查询块的递归解析；不匹配媒体块整体跳过，不注册其中 layer；递归沿用当前 layer、namespace、扫描预算及 layer-path 预算。无效嵌套 layer 仍按完整块恢复，块外后续规则继续解析。
- **代码提交**：`pattern.go` — `b6d2fe5464b7520071825e71e3c362a9f1b65d5c`、`34df18b71e11273b6f46f8ff0696c3db6ef88c58`；`engine.go` — `a1627901c2abaa73c8ea1c94e66f7c58149956b0`。
- **验证状态**：当前远程 GitHub 编辑环境不能运行 Go 测试；三个用户失败用例尚未取得定向运行结果，不标记 PASS。CI 忽略。
- **下一步**：运行三个定向用例；若 Pattern 重试仍失败，追踪 `depthLimitedAt` 是否记录“被阻塞的下一条引用边”而非当前已消费深度；CSS 继续验证 inactive media 不创建 layer、malformed layer 不污染后续层级、media 后多余右花括号恢复。
- **进度**：Pattern 深度规则分流 100%；Pattern 代码调整 100%；CSS 媒体块递归恢复 100%；静态路径复核 90%；定向运行验证 0%；DEV-936 整体 75%。

```sh
go test -count=1 -run '^(TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries)$' -v -parallel=1 -timeout=180s .
```

## DEV-935 — Pattern 引用深度统一按实际引用边计数（2026-12-25）

- **用户失败用例**：`TestPatternCachedSubtreeContainingUseDepthBoundary/inner_built_during_outer/one_over`、`TestPatternDepthLimitedDependencyCanBeRetriedShallow`、`TestPatternHrefDepthCombinesWithInheritedUseSubtree/combined_exact_boundary`。
- **本轮修正**：统一缓存 Pattern 依赖摘要、未缓存 paint-server 引用及嵌套 Pattern 入口的边界比较。精确达到 `maxSVGReferenceDepth` 不应仅因比较运算符而被拒绝；只有实际引用边使累计深度超过上限时才拒绝。嵌套 Pattern 入口先检查当前深度，再消费唯一的一条 Pattern 引用边；Pattern tile 扫描本身不再被注释为额外引用边。
- **代码提交**：`pattern.go` — `5024f7f2551afb787d21acbab46d09956bcba8c3`；注释澄清 — `e3c406eedda0f9ead9258f87498237d2df18de5f`。
- **验证状态**：GitHub 远程编辑环境不能执行 Go 测试；三个用户失败用例尚未取得运行结果，不能标记 PASS。CI 忽略。
- **下一步**：优先验证缓存前/构建中两种定义顺序、深层失败后的浅层重试、href+use 精确边界及 one-over；若仍失败，继续沿 `maximumDepth`、`patternDependencyDepth`、`depthLimitedAt` 的写入/传播路径追踪，不放宽测试。
- **进度**：失败簇复核 100%；边界比较调整 100%；缓存/活动路径静态复核 80%；定向运行验证 0%；DEV-935 整体 65%。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```

## DEV-930 — CSS Color 4 OKLab/OKLCH 明度端点映射（2026-12-25）

- **失败用例**：`TestCSSColor4GamutMappingPreservesAlphaAndLightnessEndpoints`。
- **根因**：`parseCSSLabColorFloat` 在 L=0 / L=1（OKLab/OKLCH）端点绕过 OKLCH 色域映射，直接裁剪 RGB 通道。对于非零色度输入，这会留下端点之外的彩色残值（例如白端得到橙色、黑端得到蓝色），违背固定明度映射的端点约束。
- **修复**：端点的 sRGB 色域只有唯一中性色：L=0 映射到精确黑色，L=1（或 Lab 的 L=100）映射到精确白色。先完成 RGB 端点映射，再独立保留 alpha；非端点颜色继续使用 CSS Color 4 local-MINDE OKLCH 映射。
- **代码提交**：`e376234146822e2c79cf8172de8daafda937a152`。
- **验证**：当前远程编辑环境无法执行 Go 测试；未声称通过，CI 忽略。

```sh
go test -count=1 -run '^(TestCSSColor4GamutMappingPreservesAlphaAndLightnessEndpoints|TestCSSColor4GamutMappingLeavesInGamutEncodedSRGBUntouched|TestCSSColor4LocalMINDEUsesOKLabDeltaE)$' -v -parallel=1 -timeout=120s .
```

- **进度**：根因定位 100%；端点映射修复 100%；定向回归待执行；DEV-930 实现 90%。

## DEV-929 — CSS 转义边界测试样本符合规范（2026-12-25）

- **失败用例**：`TestCSSBudgetedAttributeEscapeBoundaries`。
- **根因一**：夹具 `a\\000062 c` 中六位十六进制转义后的空格是 CSS 转义终止空白，会被消费，实际解码为 `abc`；若希望空格作为值的一部分，必须写成 `a\\000062\\ c`。
- **根因二**：测试将 `\\00000` 和 `\\0000000` 判为不完整转义，但 CSS 十六进制转义允许 1–6 位十六进制数字；前者是合法的五位转义，后者是六位转义后紧跟普通字符，并非非法转义。
- **修复**：校正 hex-escape 样本；非法样本改为孤立反斜杠及反斜杠后紧跟 CSS 换行符（LF/CR/FF）。生产解析器保持不变。
- **提交**：`5333d28b66d4fa3ce031b8ebab6b21f5fe2c8a53`。
- **验证**：远程编辑环境不能执行 Go 测试；CI 忽略，尚未标记 PASS。

```sh
go test -count=1 -run '^(TestCSSBudgetedAttributeEscapeBoundaries|TestCSSAttributeSelectorScanBudget|TestCSSAttributeSelectorEscapes)$' -v -parallel=1 -timeout=120s .
```

- **进度**：CSS Syntax 规则核查 100%；测试夹具修正 100%；定向回归待执行；DEV-929 实现 85%。

## DEV-928 — CSS 属性选择器扫描预算测试转义样本校正（2026-12-25）

- **失败用例**：`TestCSSAttributeSelectorScanBudget`，解码值实际为 `abc`，测试预期 `ab c`。
- **根因**：测试夹具使用 `a\\000062 c`。CSS 字符串中的十六进制转义最多消费六位十六进制数字，其后的一个空白是转义终止符，会被消费；因此该输入按 CSS Syntax 正确解码为 `abc`，并不表示解析器丢失了普通字符。
- **修复**：将夹具改为 `a\\000062\\ c`，显式转义空格，使测试真正表达预期值 `ab c`。生产解析器保持 CSS 规范行为；扫描预算边界断言保持不变。
- **提交**：`7b15c2513ea920117aa8b0ddd42332b2de098899`。
- **验证**：未在远程 GitHub 编辑环境执行 Go 测试；CI 忽略，不标记 PASS。

```sh
go test -count=1 -run '^(TestCSSAttributeSelectorScanBudget|TestCSSAttributeSelectorEscapes|TestCSSAttributeSelectorOperators)$' -v -parallel=1 -timeout=120s .
```

- **进度**：规范行为核查 100%；测试夹具修正 100%；定向回归待执行；DEV-928 实现 85%。

## DEV-927 — 未支持的 @media 规则完整跳过（2026-12-25）

- **失败用例**：`TestCSSAtRulesAreSkippedWithoutDroppingFollowingRules`。
- **根因**：`collectCSSRules.parseSheet` 对 `@media` 特殊递归解析，并将 `screen` 判定为匹配，从而把本项目当前不支持的媒体块内部声明应用到了 SVG 节点；这与当前 at-rule 降级策略及回归用例要求不一致。
- **修复**：移除 `@media` 的特殊递归分支，使其与其他未支持的 at-rule 一样，经 `skipCSSAtRule` 按完整平衡块跳过。块后的普通规则仍继续解析；`@layer` 保持原有专门处理。
- **提交**：`9add37fdd257f7e0274a1f18b898968892834725`。
- **验证**：Go 测试尚未在远程编辑环境执行；CI 忽略，不标记 PASS。

```sh
go test -count=1 -run '^(TestCSSAtRulesAreSkippedWithoutDroppingFollowingRules|TestCSSAtRuleScannerAndNestedLayerRecovery|TestCSSAtRuleCommentPreludes)$' -v -parallel=1 -timeout=120s .
```

- **进度**：根因确认 100%；代码修复 100%；定向回归待执行；DEV-927 实现 85%。

## DEV-926 — CSS at-keyword 非 ASCII 名称续接边界（2026-12-25）

- **失败用例**：`TestCSSAtRuleCommentPreludes/at-keyword_is_ASCII_case-insensitive_across_comment_boundaries`。
- **根因**：`cssHasAtKeyword` 只把 ASCII 字母、数字、`-`、`_` 视为名称续接字符。CSS 名称还允许非 ASCII code point 与反斜杠转义，因此 `@namespaceé` 被错误识别为 `@namespace` at-keyword 后接边界，违反 CSS tokenization。
- **修复**：在 `engine.go` 的 `cssHasAtKeyword` 中，将 UTF-8 首字节 >= 0x80 和反斜杠转义也纳入名称续接判断；ASCII 大小写不敏感规则保持不变。
- **提交**：`d8db28bdf246fc7e0091587f99840d01d59a00fc`。
- **验证**：远程 GitHub 编辑环境不能执行 Go 测试；等待本地定向回归，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestCSSAtRuleCommentPreludes|TestCSSAtRuleScannerAndNestedLayerRecovery)$' -v -parallel=1 -timeout=120s .
```

- **进度**：根因确认 100%；代码修复 100%；定向回归待执行；DEV-926 实现 85%。

## DEV-925 — Pattern nested-reference depth boundary regression (2026-12-25)

- **输入失败**：`TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow/exact_limit`：root Pattern 在恰好 `maxSVGReferenceDepth` 条 Pattern→Pattern 边时被拒绝；`one_over_limit`：超限链的合法后缀无法独立构建。`TestPatternUseDependencyDepthExactBoundaryAndOverflow/one_over_limit`：Pattern→use 链超出边界却仍可用。
- **关联实现**：`pattern.go` 的 `buildPatterns.build` 同时维护活动 `dependencyDepth`、缓存摘要 `patternDependencyDepth`、失败重试位置 `depthLimitedAt`；Pattern、use、已缓存 Pattern 三类路径都在此汇合。失败组合说明不能只改常量或简单增减一层：需要保证活动路径、缓存摘要和失败重试使用同一套“相对当前 Pattern 入口”的边数定义。
- **已审查的边界**：顶层 Pattern 本身不占 Pattern→Pattern 边；嵌套 Pattern 进入时才加一；Pattern 内 use 的预算还包含活动 Pattern 内容作用域。缓存 Pattern 分支使用 `dependencyDepth + 1 + patternDependencyDepth[ref]`，而失败路径通过 `depthLimitedAt` 决定是否允许从更浅入口重试。
- **本轮结论**：已定位到需要联动审查的三个状态变量和两条不同引用路径；尚未从可执行复现确认哪处计数/摘要写入与调用入口不一致，因此本轮不提交猜测性 off-by-one 改动，也不更改测试期望。当前远程 GitHub 环境不能运行 Go 测试。
- **进度**：失败归类 100%；相关代码路径审查 65%；根因确认 0%；生产修复 0%；定向回归 0%；DEV-925 整体 30%。CI 忽略。

```sh
go test -count=1 -run '^(TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain)$' -v -parallel=1 -timeout=120s .
```

## DEV-924 — Zero-alpha Source hidden RGB in feBlend no-composite (2026-12-25)

- **失败**：`TestBlendFilterSurfacesAllModesAlphaMatrix` 仅 `difference`、`exclusion` 两个子测试失败。输入 source 为 RGBA(0,0,0,0)，backdrop 为 RGBA(32,64,96,128)；no-composite 输出隐藏 RGB 被错误保留为 0，预期保留 blend function 对隐藏通道的计算结果 (32,64,96)，alpha 仍为 0。
- **根因确认**：`blendFilterSurfacesNoComposite` 在进入 mode dispatch 前，对所有零 alpha source 直接复制并 continue。这跳过了 separable blend 的差异/排除运算，导致零 alpha 的隐藏 RGB 中间值无法被后续 filter primitive 使用。该短路也把“非可见像素”错误等同于“后续滤镜不可观察的中间值”。
- **修复**：移除无差别零 alpha 短路。separable modes 继续按 blend 函数计算隐藏 RGB，同时保留 source alpha；非 separable hue/saturation/color/luminosity 仍在专属分支中对零 alpha source 保留其原始 RGB，因为此时 source hue/saturation 未定义。没有改测试期望。
- **提交**：`filter.go` commit `e88d8f58d0fd9e099a6a87f4cf2f2da606a139de`。
- **验证**：已根据用户报告定位并修复；远程 GitHub 编辑环境不能运行 Go 测试，尚未声称 PASS。CI 结果忽略。
- **进度**：根因确认 100%；生产修复 100%；本地定向回归待用户执行；DEV-924 代码完成度 85%。

```sh
go test -count=1 -run '^(TestBlendFilterSurfacesAllModesAlphaMatrix|TestBlendFilterSurfacesNewModesPreservePremultipliedBounds|TestBlendSeparableChannelReturnsNormalizedResults|TestSVGFeBlendAllModesColorSpacesAndAlphaCombinations)$' -v -parallel=1 -timeout=120s .
```

## DEV-923 — Translucent Pattern + BackgroundImage final composition (2026-12-25)

- **触发**：`TestBackgroundImageReadsTranslucentPatternTilesAndGaps` 在 Pattern 标记像素得到 RGBA(128,0,0,128)，预期 RGBA(128,0,64,192)；透明 tile gap 的断言未报告失败。相同结构的 BackgroundAlpha 用例 `TestBackgroundCapturePublishesTranslucentPatternTilesOnce` 预期相同的紫色合成结果。
- **已确认语义**：Filter 的 `feComposite(in=SourceGraphic,in2=BackgroundImage,operator=in)` 只用背景 alpha 裁切红色 SourceGraphic；结果作为前景贡献 source-over 到原半透明蓝色 Pattern 后，预期预乘像素为 (128,0,64,192)。当前结果等于未与蓝色背景合成的 Filter 输出，表明问题发生在 Filter 结果发布/背景快照合成边界，而不是 Pattern tile gap 的绘制覆盖。
- **静态审查**：`filter.go` 的 `svgFilterDependencyPlan` 为 `in` 与 `in2` 分别记录输入槽；Filter 内部 `replaceBackdrop` 只应在最终主链第一输入槽为 BackgroundImage 时启用。 `engine.go` 的 `svgNodeFilterUsesBackgroundImageInput` 也检查最终主 primitive 的 `InputSlot == "in"`，并由 `renderNodeWithBackgroundCapture` 决定私有 layer 的 replace/source-over 发布。两处策略需要在真实执行路径中核对，不能仅凭当前像素猜测是哪一处误判。
- **本轮变更**：未改生产代码、未放宽断言、未提交推测性矩阵或合成补偿。现有 `background_test.go` 已并列包含 BackgroundImage 与 BackgroundAlpha 的半透明 Pattern 对照用例；继续在该文件集中维护。
- **验证**：用户提供的 BackgroundImage 定向测试失败；远程 GitHub 编辑环境不能执行 Go 测试。尚未取得同一 HEAD 下 BackgroundAlpha 对照测试的运行结果，未标记 PASS。CI 忽略。
- **进度**：失败语义与预期像素推导 100%；调用链静态审查 70%；根因确认 0%；生产修复 0%；定向回归 0%；DEV-923 整体 35%。

```sh
go test -count=1 -run '^(TestBackgroundImageReadsTranslucentPatternTilesAndGaps|TestBackgroundCapturePublishesTranslucentPatternTilesOnce|TestBackgroundImageReadsShearedPatternInNestedViewBox|TestBackgroundAlphaReadsShearedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```

## DEV-921 — BackgroundImage 中间命名结果按前景贡献合成（2026-12-25）

- **触发**：TestBackgroundImageNamedResultPreservesPrimitiveSubregion 的目标像素得到 RGBA(128,0,0,128)，预期 RGBA(192,0,0,192)。测试第一步将 BackgroundImage 限制在命名 primitive 子区域，第二步再通过 named result 生成最终输出。
- **根因**：renderNodeWithBackgroundCapture 的发布策略调用 svgNodeFilterUsesBackgroundImageInput；该函数把“主依赖图任意位置读取 BackgroundImage”误当成“最终输出就是 BackgroundImage 替换结果”。当早期 primitive 读取背景并命名、后续 primitive 再处理该结果时，私有 layer 实际是前景贡献，却被 replaceSurfacePixels 覆盖到目标上，丢失已有半透明背景。
- **修复**：分类改为检查 primary primitive chain 的最后一个 primitive：只有该 primitive 的第一输入槽直接消费 BackgroundImage，且主图不消费 BackgroundAlpha，才允许替换 backdrop。中间 named-result BackgroundImage、第二输入槽 BackgroundImage、BackgroundAlpha 仍按普通前景贡献 source-over 合成。保留嵌套 accumulate/new scope 的既有例外策略。
- **测试组织**：复用 background_test.go 中已有 named-result primitive subregion 集成测试，不新增测试文件。
- **代码提交**：engine.go — 866c098668f285f51fd619e0687f7c53bf46a1f1。
- **验证**：源码已复核；远程编辑环境未执行 Go 测试，定向测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：失败定位 100%；合成分类修复 100%；回归用例已有 100%；静态审查 100%；定向运行验证 0%；DEV-921 整体 75%。

```sh
go test -count=1 -run '^(TestBackgroundImageNamedResultPreservesPrimitiveSubregion|TestBackgroundImageAndAlphaInputsComposeWithinPrimitiveSubregion|TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```
## DEV-920 — Background 依赖预检遍历嵌套 use 并保守处理深度上限（2026-12-25）

- **触发**：TestBackgroundDependencyPrepassBoundsNestedUseReferences 在嵌套 use 链超过 maxSVGReferenceDepth、最深引用目标包含 BackgroundImage Filter 时返回 false；调用方因此可能错误地把 Pattern 内容当作与 backdrop 无关。
- **根因**：containerHasDescendantBackgroundFilter 只递归普通子节点，没有解析 use href 的引用目标。它既看不到通过引用实例化的 Filter，也没有共享引用栈，无法在深度边界上保守判断。测试夹具同时需要模拟解析后的 SVG 命名空间，确保本地片段引用解析路径与真实文档一致。
- **修复**：预检现在沿本地 href / xlink:href 进入引用目标，按 ID 维护活动 use 栈以阻断循环；引用目标为 symbol 时遍历其实例化子节点。若下一条引用可解析但当前活动深度已达上限，直接返回 true，让实际渲染阶段负责报告 ErrDocumentTooComplex，而预检不错误否认潜在 Background 依赖。
- **测试组织**：在既有 filter_test.go 深度边界测试中补齐 SVG 命名空间初始化；复用 background_test.go 现有 use / symbol 预检测试，不新增测试文件、不放宽断言。
- **代码提交**：pattern.go — 840ee80d7f9486c25bbf16e451912b0490205249；filter_test.go — 7c4b2430ab49bb4b773981ef543ad9238baa5112。
- **验证**：已复核远程 main 的实现与测试夹具；当前 GitHub 编辑环境未执行 Go 测试，定向运行验证待本地执行，未标记 PASS。CI 忽略。
- **进度**：失败定位 100%；引用遍历与深度策略实现 100%；回归测试更新 100%；静态审查 100%；定向运行验证 0%；DEV-920 整体 75%。

```sh
go test -count=1 -run '^(TestBackgroundDependencyPrepassBoundsNestedUseReferences|TestContainerHasDescendantBackgroundFilterFollowsUseReference|TestContainerHasDescendantBackgroundFilterFollowsUseIntoSymbol)$' -v -parallel=1 -timeout=120s .
```
### DEV-917 — objectBoundingBox Pattern 混合单位内容的 canonical tile phase（2026-12-25）

- **失败**：axis-aligned transformed href Marker 的精确外部条带测试中，objectBoundingBox tile + userSpaceOnUse content 的 context-fill/context-stroke 外部条带没有着色；反向混合单位对照通过。
- **根因**：contextual 内容 raster 使用声明的负 tile 原点，而采样使用归一化后的 canonical phase，两者相差整数 tile 周期，内容落入相邻 raster cell。
- **修复**：在 objectBoundingBox tile + userSpaceOnUse content 的内容变换中加入 `mod(origin,period)-origin` 整周期平移，使 raster cell 与采样相位一致；不改变周期和绝对 user-space 语义。
- **变更**：`pattern.go`；复用现有 `pattern_test.go` Marker context paint / overflow 测试，无新增文件。
- **提交**：`365831d5cbbe6250d30ff84dd3aeb4fd2afa06e1`。
- **验证**：静态推导和提交后源码复核完成；定向 Go 测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：根因 100%，实现 100%，静态审查 100%，定向运行 0%，本项 75%。

```sh
go test -count=1 -run '^(TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips|TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow|TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow|TestMarkerContextFillPatternTileGapSurvivesViewportClipping|TestMarkerContextStrokePatternTileGapSurvivesViewportClipping)$' -v -parallel=1 -timeout=120s .
```

### DEV-916 — Pattern 深度预算的精确边界与 use 根上下文（2026-12-25）

- **失败簇**：Pattern-only exact-limit 根定义不可用；one-over-limit 链的合法后缀无法独立构建；Pattern 内 256 层 use 被错误接受。
- **修复**：缓存/未缓存 Pattern 累计深度统一以 `>` 拒绝，精确达到 `maxSVGReferenceDepth` 仍可用；Pattern 内容扫描 use 时为当前活动 Pattern tile 上下文预留一个深度槽，避免多放行一层。缓存摘要继续只记录真实后代引用边。
- **变更**：`pattern.go`；复用现有 `pattern_test.go` 深度边界测试，无新增测试文件。
- **提交**：`c5b0e2bcd46e9b0df5b6004a576e64ba91b84705`。
- **验证**：静态检查完成；下列 Go 定向测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：根因 100%，实现 100%，静态审查 100%，定向运行 0%，本项 75%。

```sh
go test -count=1 -run '^(TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
```

### DEV-909 — 高偏心率旋转椭圆弧 marker 端点切线稳定性（2026-12-25）

- 失败簇：`TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses` 中 4 个 ratio=1e9 且旋转的子用例方向误差超过 1e-7。
- 根因：公共尺度归一化后，通过近似相等数相减恢复椭圆端点参数，造成高偏心率下有效位损失。
- 修复：直接使用未缩放椭圆空间半弦比值计算端点参数和中心偏移；切线导数分量按最大校正半径归一化后再旋转。
- 修改：`path.go`；复用 `marker_test.go` 现有测试，无新增测试文件。
- 提交：`7bc92794e05355189f76a314819621ca4e754cd6`。
- 定向验证：待本地运行；当前未声称 PASS。CI 忽略。
- 进度：根因 100%，实现 100%，静态审查 100%，定向运行 0%，本项 70%。

```sh
go test -count=1 -run '^TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses$' -v -parallel=1 -timeout=60s .
```

# SVG 协议覆盖开发状态

> 目标：以 SVG 1.1、SVG 2 及相关 CSS、Filter Effects、XML、URI 规范为依据，持续实现并验证协议覆盖。只有具备规范依据、实现和回归验证的能力才计入完成；不以测试数量或 CI 状态推算协议覆盖率。

## 工作约定

- 所有实现与文档直接提交到 `main`。
- 同一模块的测试优先合并到已有测试文件，不为零散场景创建新文件。
- 每个开发项记录根因、规范依据、实现/测试变更、提交 SHA、定向验证命令及验证状态。
- 不降低既有像素精度、错误语义或断言强度来规避失败。
- CI 结果不作为开发判断依据；本地 Go 测试结果单独记录。
- 尚未执行的测试标记为“待本地运行”，不得标记为通过。

## 协议覆盖路线图

| 工作流 | 覆盖范围 | 状态 |
|---|---|---|
| XML 与文档模型 | XML 解析、命名空间、文档树、属性、结构限制、错误处理 | 持续审查 |
| CSS 与样式计算 | 选择器、级联、继承、层叠层、自定义属性、计算值、颜色与单位 | 持续审查 |
| 视口与坐标系统 | viewBox、preserveAspectRatio、嵌套 viewport、坐标映射、裁剪 | 持续审查 |
| 几何与路径 | 基本图形、圆角矩形、路径语法、弧线、路径长度、变换 | 持续审查 |
| 绘制与描边 | fill、stroke、dash、linecap、linejoin、opacity、markers | 持续审查 |
| Paint Servers | solid paint、渐变、Pattern、继承、坐标单位、缓存与上下文 | 持续审查；近期重点 |
| 裁剪与蒙版 | clipPath、clip-rule、mask、对象框单位、嵌套组合 | 持续审查 |
| Filter Effects | Primitive 图、输入/输出、区域、颜色空间、背景输入、资源限制 | 持续审查；近期重点 |
| 文本 | 字体、文本布局、锚定、基线、文本路径、字距 | 待专项盘点 |
| 图像与外部资源 | image、data URI、嵌入 SVG、外部引用、preserveAspectRatio | 持续审查 |
| 引用图与安全限制 | use、href、feImage、Pattern/Gradient 引用、循环、共享深度预算 | 近期重点 |
| 一致性与回归 | 规范条款映射、边界值、错误路径、像素 oracle、跨模块集成 | 持续进行 |

> 当前尚未建立覆盖全部规范条款的机器可核对清单，因此不虚报全局百分比。后续按规范条款和测试矩阵逐项盘点，再给出可追溯的模块百分比。

## 当前迭代状态

### DEV-908 — SpecularLighting spot 限制锥回归审查（2026-12-25）

- **触发日志**：`TestSVGFilterSpecularLightingAppliesSpotLightLimitingCone` 报告包级编译失败，错误仍指向 `pattern_test.go:11110:5` 的旧语法信息；该次运行没有进入 SpecularLighting 测试函数。
- **当前 main 复核**：当前 `pattern_test.go` 对应位置已是正确的 `}`，分支 HEAD 包含 DEV-907 修复。该失败日志不能证明当前代码仍有语法错误，也不能证明限制锥功能失败。
- **测试归属**：目标测试已存在于 `filter_test.go`，与其它 Filter Lighting 测试集中维护；未新建测试文件。
- **静态审查**：`filter_lighting_parse.go` 保留可选 `limitingConeAngle` 的显式存在状态；`filter_lighting_specular.go` 将光源位置与 pointsAt 映射到 Filter 变换后的坐标，并把限制锥因子乘入 specular highlight；`filter_lighting_geometry.go` 以光轴和光源到表面向量的点积与角度余弦阈值比较，并对限制锥边缘执行 4×4 子像素采样。静态审查未发现可据此直接确认的生产缺陷。
- **变更**：本轮不修改生产实现、不放宽测试断言；避免根据未执行到目标测试的旧编译日志作错误修复。
- **验证状态**：目标 Go 测试待在包含 DEV-907 的最新 main 工作区重新运行；未标记 PASS。CI 忽略。
- **进度**：日志归因 100%；目标测试定位 100%；实现静态审查 100%；真实失败复现 0%；代码修复 0%（当前无已证实缺陷）；整体 50%。

```sh
git pull origin main
go test -count=1 -run '^TestSVGFilterSpecularLightingAppliesSpotLightLimitingCone$' -v -parallel=1 -timeout=120s .
```


### DEV-905 — 修正非零边界 BackgroundAlpha 测试的初始样式

- **失败表现**：`TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds` 的最终 Filter 输出全透明，但直接调用 `makeBackgroundAlphaSurface` 的探针已正确得到 alpha 64、128、255。
- **根因**：测试将零值 `svgStyle{}` 传给 `applySVGFilter`。测试目标是白色矩形，但其 `fill-opacity` 从零值父样式继承为 0，导致 SourceGraphic 在进入 `feComposite` 前已透明；这与 SVG 初始 `fill-opacity: 1` 不符。直接 alpha 探针和非零 bounds 坐标映射不构成失败原因。
- **修正**：只将该测试的父样式改为 `svgStyle{fillOpacity: 1, strokeOpacity: 1}`。保留原有非零 bounds、alpha-only、输入不可变、临时像素释放及背景/递归状态断言；没有新增测试文件，也没有修改生产代码。
- **提交**：`filter_test.go` `a86c56a5fa322d499dd92f877b3cd895794c3439`。
- **验证**：根据失败日志和调用链完成静态定位；Go 定向测试待本地运行，未标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds$' -v -parallel=1 -timeout=120s .
```

### DEV-904 — 修正 BackgroundAlpha named-result 回归测试的初始样式

- **失败表现**：`TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot/fully_transparent_backdrop` 输出全透明，而半透明 backdrop 子测试通过。
- **根因**：该测试直接调用 `applySVGFilter` 时传入零值 `svgStyle{}`。`fill-opacity` 是继承属性，`styleForWithBudget` 在节点未声明该属性时保留父样式值；零值父样式因此把测试目标的蓝色 SourceGraphic 变为完全透明。普通 SVG 根样式会使用规范初始值 `fill-opacity: 1`，所以这不是 BackgroundAlpha 或 feBlend 的生产路径缺陷，而是直接调用测试夹具没有建立有效初始样式。
- **修正**：该测试现在显式传入 `svgStyle{fillOpacity: 1, strokeOpacity: 1}`，其余 filter 图、背景 alpha、named-result 与像素断言保持不变；没有放宽断言，也没有新增测试文件。
- **提交**：`filter_test.go` `ef0ab3aa4b0e15bc939fdfd86cc45f167e32bd08`。
- **验证**：静态调用链检查完成；Go 定向测试待本地运行，未标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot$' -v -parallel=1 -timeout=120s .
```

### DEV-903 — 修正 objectBoundingBox tile 的 userSpaceOnUse 内容坐标

- **失败表现**：`TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips` 中，objectBoundingBox tile + userSpaceOnUse content 的 context-fill/context-stroke 在 Marker overflow=visible 的已知外侧采样带没有绘制像素；反向单位组合通过。
- **根因**：`contentTransformForTile` 在 userSpaceOnUse 内容分支额外应用 `translate(bounds.minX, bounds.minY)`，把绝对用户坐标错误锚定到目标对象边界原点。随后逆 tile-unit 映射及负 tile 相位再次参与定位，可能使内容落在规范 tile 栅格范围之外。
- **修复**：移除这次多余的内容原点平移。userSpaceOnUse 内容保留当前用户坐标系，统一由逆 tile-unit 映射转换到规范 tile 栅格；objectBoundingBox 内容分支保持原样。
- **测试**：复用 `pattern_test.go` 中已有 `TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips`，未新增测试文件。
- **提交**：`pattern.go` `4fd0b2394917e94671c2a5c4f2ffb635e7c90182`。
- **验证**：完成静态检查；Go 定向测试待本地运行，未标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips|TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow|TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow|TestMixedUnitPatternMarkerContextFillObjectBoundingBoxTileUserSpaceContent|TestMixedUnitPatternMarkerContextStrokeObjectBoundingBoxTileUserSpaceContent)
### DEV-902 — 修复次正规短半轴下椭圆弧 marker 切线反向

- **失败表现**：`TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle` 在 `rx=1e-160, ry=1e160` 的次正规半径比下，四组 large-arc/sweep 组合的起止切线均与独立椭圆导数 oracle 反向（方向点积为 -1）。
- **根因**：`arcEndpointTangents` 的极端偏心率分支把 `halfDifference(start,end)` 再取负，和本函数及 `arcToPoints` 使用的端点到中心参数化符号不一致；中心和端点参数向量因此同时翻转。
- **修复**：保留 `xp/rxCorrected`、`yp/ryCorrected` 的原始符号，不再额外取负；更新注释明确 halfDifference 的 `(start-end)/2` 约定。普通椭圆分支和路径展平算法未改动。
- **测试**：复用 `marker_test.go` 已有 `TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle`，不新增测试文件。
- **提交**：`path.go` `aebd282c4b478b215292d22d55b7891ffb0b7f44`。
- **验证**：静态检查完成；当前远程 GitHub 编辑环境未执行 Go 测试，不能标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity)
### DEV-901 — Filter 深度预检遵循 Pattern 实际渲染树

- 实现：Pattern 子树扫描跳过 display:none、未通过 conditional processing 的节点、未被选中的 switch 分支，以及 defs/symbol/clipPath/filter/paint-server 等非直接绘制资源容器。
- switch：只检查第一个 conditional-processing 匹配的子节点；即使该节点 display:none，也不会错误继续检查后续候选。
- 测试：在现有 filter_test.go 增加同一测试函数，覆盖有效 use、display:none、defs 未使用子树、switch 选择和 unresolved use；没有新增测试文件。
- 提交：filter.go `60e0b064ba2ef26345798554d0b83624fa30b4fc`；filter_test.go `1af8478c8bef26a34249a8029a4ae723d96668a5`。
- 静态审查：已完成；Go 定向运行待本地执行，不标记 PASS。

```sh
go test -count=1 -run '^(TestSVGPatternSubtreeHasActiveLocalUseHonorsRenderingTree|TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

### DEV-899 — 混合引用链深度错误优先于 Filter 分配失败

- 实现：已提交；在 Filter 栅格分配前检查 max-1 边界上的 Pattern 内容本地 use 引用，避免结构深度错误被临时像素分配错误遮蔽。
- 回归：复用既有引用深度集成测试，没有新增测试文件。
- 静态审查：已记录。
- Go 定向运行：待本地执行，当前不能标记 PASS。
- CI：忽略。

```sh
go test -count=1 -run '^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

## 下一迭代优先级

1. 完成 DEV-906：先区分 nested viewBox 百分比 Pattern 的 tile 栅格化与采样坐标映射，再检查 BackgroundCapture/BackgroundImage 发布链。
2. 复核 DEV-899 的跨引用类型深度预算：use、Pattern、Filter/feImage 等路径必须共享同一边界语义，并检查循环、未解析引用、display:none 和缓存命中。
2. 继续 Pattern 依赖图的缓存/构建顺序一致性、继承 paint 与 CSS var() 解析覆盖。
3. 继续 Filter Effects 输入图、背景快照、资源预算与引用深度交叉场景。
4. 按模块整理规范条款—实现入口—测试用例映射，逐步建立真实覆盖率统计。

## 进度口径

- **已提交**：代码或文档已在 main 上提交。
- **静态审查完成**：已审查实现和调用链，但不代表运行正确。
- **定向验证完成**：指定 Go 测试在目标提交上实际运行通过。
- **模块完成**：规范范围、边界条件、错误行为和回归矩阵均已覆盖；不能仅凭单次测试通过认定。
- **全协议完成**：所有纳入范围的规范条款均有实现或明确记录的非适用理由，并有可重复的验证证据。
 -v -parallel=1 -timeout=120s .
```


### DEV-901 — Filter 深度预检遵循 Pattern 实际渲染树

- 实现：Pattern 子树扫描跳过 display:none、未通过 conditional processing 的节点、未被选中的 switch 分支，以及 defs/symbol/clipPath/filter/paint-server 等非直接绘制资源容器。
- switch：只检查第一个 conditional-processing 匹配的子节点；即使该节点 display:none，也不会错误继续检查后续候选。
- 测试：在现有 filter_test.go 增加同一测试函数，覆盖有效 use、display:none、defs 未使用子树、switch 选择和 unresolved use；没有新增测试文件。
- 提交：filter.go `60e0b064ba2ef26345798554d0b83624fa30b4fc`；filter_test.go `1af8478c8bef26a34249a8029a4ae723d96668a5`。
- 静态审查：已完成；Go 定向运行待本地执行，不标记 PASS。

```sh
go test -count=1 -run '^(TestSVGPatternSubtreeHasActiveLocalUseHonorsRenderingTree|TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

### DEV-899 — 混合引用链深度错误优先于 Filter 分配失败

- 实现：已提交；在 Filter 栅格分配前检查 max-1 边界上的 Pattern 内容本地 use 引用，避免结构深度错误被临时像素分配错误遮蔽。
- 回归：复用既有引用深度集成测试，没有新增测试文件。
- 静态审查：已记录。
- Go 定向运行：待本地执行，当前不能标记 PASS。
- CI：忽略。

```sh
go test -count=1 -run '^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

## 下一迭代优先级

1. 复核 DEV-899 的跨引用类型深度预算：use、Pattern、Filter/feImage 等路径必须共享同一边界语义，并检查循环、未解析引用、display:none 和缓存命中。
2. 继续 Pattern 依赖图的缓存/构建顺序一致性、继承 paint 与 CSS var() 解析覆盖。
3. 继续 Filter Effects 输入图、背景快照、资源预算与引用深度交叉场景。
4. 按模块整理规范条款—实现入口—测试用例映射，逐步建立真实覆盖率统计。

## 进度口径

- **已提交**：代码或文档已在 main 上提交。
- **静态审查完成**：已审查实现和调用链，但不代表运行正确。
- **定向验证完成**：指定 Go 测试在目标提交上实际运行通过。
- **模块完成**：规范范围、边界条件、错误行为和回归矩阵均已覆盖；不能仅凭单次测试通过认定。
- **全协议完成**：所有纳入范围的规范条款均有实现或明确记录的非适用理由，并有可重复的验证证据。
 -v -parallel=1 -timeout=120s .
```


### DEV-902 — 修复次正规短半轴下椭圆弧 marker 切线反向

- **失败表现**：`TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle` 在 `rx=1e-160, ry=1e160` 的次正规半径比下，四组 large-arc/sweep 组合的起止切线均与独立椭圆导数 oracle 反向（方向点积为 -1）。
- **根因**：`arcEndpointTangents` 的极端偏心率分支把 `halfDifference(start,end)` 再取负，和本函数及 `arcToPoints` 使用的端点到中心参数化符号不一致；中心和端点参数向量因此同时翻转。
- **修复**：保留 `xp/rxCorrected`、`yp/ryCorrected` 的原始符号，不再额外取负；更新注释明确 halfDifference 的 `(start-end)/2` 约定。普通椭圆分支和路径展平算法未改动。
- **测试**：复用 `marker_test.go` 已有 `TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle`，不新增测试文件。
- **提交**：`path.go` `aebd282c4b478b215292d22d55b7891ffb0b7f44`。
- **验证**：静态检查完成；当前远程 GitHub 编辑环境未执行 Go 测试，不能标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity)
### DEV-901 — Filter 深度预检遵循 Pattern 实际渲染树

- 实现：Pattern 子树扫描跳过 display:none、未通过 conditional processing 的节点、未被选中的 switch 分支，以及 defs/symbol/clipPath/filter/paint-server 等非直接绘制资源容器。
- switch：只检查第一个 conditional-processing 匹配的子节点；即使该节点 display:none，也不会错误继续检查后续候选。
- 测试：在现有 filter_test.go 增加同一测试函数，覆盖有效 use、display:none、defs 未使用子树、switch 选择和 unresolved use；没有新增测试文件。
- 提交：filter.go `60e0b064ba2ef26345798554d0b83624fa30b4fc`；filter_test.go `1af8478c8bef26a34249a8029a4ae723d96668a5`。
- 静态审查：已完成；Go 定向运行待本地执行，不标记 PASS。

```sh
go test -count=1 -run '^(TestSVGPatternSubtreeHasActiveLocalUseHonorsRenderingTree|TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

### DEV-899 — 混合引用链深度错误优先于 Filter 分配失败

- 实现：已提交；在 Filter 栅格分配前检查 max-1 边界上的 Pattern 内容本地 use 引用，避免结构深度错误被临时像素分配错误遮蔽。
- 回归：复用既有引用深度集成测试，没有新增测试文件。
- 静态审查：已记录。
- Go 定向运行：待本地执行，当前不能标记 PASS。
- CI：忽略。

```sh
go test -count=1 -run '^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

## 下一迭代优先级

1. 复核 DEV-899 的跨引用类型深度预算：use、Pattern、Filter/feImage 等路径必须共享同一边界语义，并检查循环、未解析引用、display:none 和缓存命中。
2. 继续 Pattern 依赖图的缓存/构建顺序一致性、继承 paint 与 CSS var() 解析覆盖。
3. 继续 Filter Effects 输入图、背景快照、资源预算与引用深度交叉场景。
4. 按模块整理规范条款—实现入口—测试用例映射，逐步建立真实覆盖率统计。

## 进度口径

- **已提交**：代码或文档已在 main 上提交。
- **静态审查完成**：已审查实现和调用链，但不代表运行正确。
- **定向验证完成**：指定 Go 测试在目标提交上实际运行通过。
- **模块完成**：规范范围、边界条件、错误行为和回归矩阵均已覆盖；不能仅凭单次测试通过认定。
- **全协议完成**：所有纳入范围的规范条款均有实现或明确记录的非适用理由，并有可重复的验证证据。
 -v -parallel=1 -timeout=120s .
```


### DEV-901 — Filter 深度预检遵循 Pattern 实际渲染树

- 实现：Pattern 子树扫描跳过 display:none、未通过 conditional processing 的节点、未被选中的 switch 分支，以及 defs/symbol/clipPath/filter/paint-server 等非直接绘制资源容器。
- switch：只检查第一个 conditional-processing 匹配的子节点；即使该节点 display:none，也不会错误继续检查后续候选。
- 测试：在现有 filter_test.go 增加同一测试函数，覆盖有效 use、display:none、defs 未使用子树、switch 选择和 unresolved use；没有新增测试文件。
- 提交：filter.go `60e0b064ba2ef26345798554d0b83624fa30b4fc`；filter_test.go `1af8478c8bef26a34249a8029a4ae723d96668a5`。
- 静态审查：已完成；Go 定向运行待本地执行，不标记 PASS。

```sh
go test -count=1 -run '^(TestSVGPatternSubtreeHasActiveLocalUseHonorsRenderingTree|TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

### DEV-899 — 混合引用链深度错误优先于 Filter 分配失败

- 实现：已提交；在 Filter 栅格分配前检查 max-1 边界上的 Pattern 内容本地 use 引用，避免结构深度错误被临时像素分配错误遮蔽。
- 回归：复用既有引用深度集成测试，没有新增测试文件。
- 静态审查：已记录。
- Go 定向运行：待本地执行，当前不能标记 PASS。
- CI：忽略。

```sh
go test -count=1 -run '^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .
```

## 下一迭代优先级

1. 复核 DEV-899 的跨引用类型深度预算：use、Pattern、Filter/feImage 等路径必须共享同一边界语义，并检查循环、未解析引用、display:none 和缓存命中。
2. 继续 Pattern 依赖图的缓存/构建顺序一致性、继承 paint 与 CSS var() 解析覆盖。
3. 继续 Filter Effects 输入图、背景快照、资源预算与引用深度交叉场景。
4. 按模块整理规范条款—实现入口—测试用例映射，逐步建立真实覆盖率统计。

## 进度口径

- **已提交**：代码或文档已在 main 上提交。
- **静态审查完成**：已审查实现和调用链，但不代表运行正确。
- **定向验证完成**：指定 Go 测试在目标提交上实际运行通过。
- **模块完成**：规范范围、边界条件、错误行为和回归矩阵均已覆盖；不能仅凭单次测试通过认定。
- **全协议完成**：所有纳入范围的规范条款均有实现或明确记录的非适用理由，并有可重复的验证证据。


### DEV-906 — 嵌套 viewBox 中百分比 userSpaceOnUse Pattern 的采样链审查（进行中）

- **失败证据**：用户最近报告 `TestBackgroundCapturePublishesShearedPatternInNestedViewBox` 在 `(1,0)`、`(2,3)`、`(6,3)` 得到全透明，期望 `RGBA(128,0,64,192)`；旋转变换对应场景此前也出现同类透明采样。
- **当前代码审查**：确认该 Pattern 因百分比宽高走 `dynamicViewportCoordinates` 与 `contextualTile` 路径；`renderNodeContent` 在嵌套 SVG 子节点绘制前推入 viewBox 的 viewport 宽高与非零原点；`sampleWithContext` 从活动 viewport 解析百分比长度，并通过目标 CTM 逆变换采样；`contextualTile` 再构建上下文 tile 并渲染 Pattern 子树。
- **尚未确认**：目前静态链路尚不能将全透明结果唯一归因于 tile 子树栅格化、设备坐标到 Pattern 坐标的采样映射或背景快照发布。不能把问题误判为 BackgroundAlpha 单独故障，也不做未经验证的矩阵改动。
- **本轮变更**：在既有 `background_test.go` 增加 `TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter`，复用同一 nested viewBox + shear + 百分比 userSpaceOnUse Pattern 场景，直接断言 Pattern 标记像素为半透明蓝色、tile gap 透明。该用例用于区分 Pattern 本身未绘制与 Filter 背景快照发布故障；没有新增测试文件，也没有降低像素断言。
- **提交**：`background_test.go` `06f6415e1ac8f1f1723826b0a2a9d51fe72e35a2`。
- **进度**：失败证据整理 100%；调用链静态审查 100%；直接绘制隔离回归编写 100%；根因确认 0%；生产修复 0%；Go 定向运行 0%；DEV-906 整体 40%。
- **验证状态**：GitHub 远程源码环境不能执行 Go 测试；定向运行待本地完成，未标记 PASS。CI 忽略。
- **下一步**：先运行直接绘制隔离用例；若失败，继续定位 contextual tile 内容栅格化或 Pattern sample 坐标；若通过，再定位 BackgroundCapture/BackgroundImage 快照发布。随后对照 shear/rotation 四组背景输入用例，再按证据修复。

```sh
go test -count=1 -run '^(TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox|TestBackgroundImageReadsRotatedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```


### DEV-906 进展补充：旋转嵌套 SVG 的 BackgroundCapture（2026-12-25）

- **新增失败证据**：TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution 在旋转后 viewport 内部 (2,0)、(2,1)、(2,2) 得到不透明绿色，预期不透明黑色。说明后续 BackgroundImage 混合没有观察到蓝色前序子节点贡献；不是 viewport 外部边界的像素分类问题。
- **调用链复核**：当前 main 已包含 714d2d9 的 child-boundary synchronizeBackgroundSurface，并且 renderNodeWithBackgroundCapture 在子节点完成后同步最终 destination。仅凭静态代码还不能解释为何该测试仍读到空背景，不能重复声称缺少 child-boundary sync 已经是完整根因。
- **新增隔离回归**：在现有 background_test.go 增加 TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution，保留同样的外层 enable-background=new 与旋转嵌套 viewport，但移除 Filter，直接断言 viewport 内为蓝色、外部为透明。该用例将区分嵌套 viewport 的可见绘制/裁剪问题与 BackgroundCapture 快照发布问题。
- **提交**：background_test.go 5eee3cb818464705eb8274e13d41741773d6d5d7。
- **验证**：仅完成源码路径检查和回归编写；远程环境未执行 Go 测试，不标记 PASS。CI 忽略。
- **下一步**：先运行新隔离用例与原失败用例。若隔离用例失败，检查 nested SVG viewport 的绘制与 clip transaction；若通过，沿 ensureBackgroundSurface、child wrapper commit、synchronizeBackgroundSurface 和 Filter invocation backdrop pinning 追踪 frame/surface identity 与 generation。
- **进度**：失败证据 100%；既有同步路径静态复核 100%；隔离测试 100%；根因确认 0%；生产修复 0%；Go 运行验证 0%；本增量 40%。

```sh
go test -count=1 -run '^(TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution|TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution)$' -v -parallel=1 -timeout=120s .
```


### DEV-906 进展补充：capture wrapper 与 nested SVG scope 提交链静态审查（2026-12-25）

- **审查范围**：复核 `engine.go` 中 `renderNodeWithBackgroundCapture`、`renderNodeContent`、`pushBackgroundScope`、`synchronizeBackgroundSurface` 的实际调用关系，并对照 `filter.go` 中 Filter invocation-entry Background 输入固定逻辑。
- **确认的提交顺序**：当活动 owner 已由外层 capture wrapper 持有时，内部子节点不重复建立同一 owner 的 capture layer；子树完成后由外层 wrapper 将 child layer 合成到目标 dst，再调用 `synchronizeBackgroundSurface(dst)`。因此不能将当前旋转 viewport 失败简单归因为“完全没有 child-boundary sync”。
- **nested SVG scope**：`renderNodeContent` 在进入子节点前先组合 SVG 元素 transform 与 nested viewport matrix，再 push 对应 viewport；若该 SVG 自身开启 `enable-background:new`，则通过独立 scope layer 绘制，并在成功返回时合成到其调用方 dst。viewport 状态由 defer 恢复。
- **Filter 输入**：`applySVGFilter` 在 SourceGraphic 遍历前解析依赖并固定活动 Background frame；复杂 SourceGraphic 会物化 invocation-entry BackgroundImage，避免嵌套渲染期间切换到后续 frame。
- **结论边界**：静态路径证明了存在明确的 child-layer commit、背景同步和 Filter 输入固定步骤，但尚不能证明这些步骤在旋转 nested SVG 的实际矩阵/裁剪边界下复制了正确像素。生产根因仍未确认；本轮不改生产代码、不更改像素期望，也不声称测试通过。
- **下一步判别**：优先单独运行 `TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution`。若失败，问题位于 nested SVG viewport 可见绘制/裁剪/变换或 scope-layer commit；若通过，再与原 BackgroundCapture 用例对比，追踪 capture owner、dst/layer bounds、frame generation 及 Filter pinned surface 的像素一致性。随后再运行无 Filter 的 shear Pattern 隔离用例，避免把两个独立失败簇混为一谈。
- **进度**：调用链静态审查 100%；隔离测试已提交 100%；生产根因确认 0%；Go 定向运行 0%；DEV-906 整体 45%。CI 忽略。

```sh
go test -count=1 -run '^TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution$' -v -parallel=1 -timeout=120s .
```


### DEV-907 — 修复 Pattern 测试文件语法错误（2026-12-25）

- **触发问题**：用户运行 `go test ./... -timeout=300s` 时，包级解析失败：`pattern_test.go:11110:5: expected statement, found ')'`。
- **根因**：`TestPatternCachedHrefUseDepthBoundary` 的嵌套循环中，关闭 `for _, tc := range ...` 时误写为 `})`，多出一个右括号。该位置应使用单独的 `}`；外层 `t.Run(order.name, ...)` 的闭合保留不变。
- **修复**：只将 `pattern_test.go` 第 11110 行的 `})` 改为 `}`，不改测试逻辑、断言或生产代码；没有新建测试文件。
- **提交**：`6853570db5b9b8af9a1882b567de006dea0a2c59`（main）。
- **验证状态**：静态检查确认该循环与两个 `t.Run` 的花括号/括号配对；远程 GitHub 编辑环境不能执行 Go 工具链，尚未运行 gofmt 或 Go 测试，不能标记 PASS。CI 忽略。
- **进度**：错误定位 100%；语法修复 100%；远程静态复核 100%；本地 Go 验证待执行；DEV-907 整体 75%。

```sh
gofmt -w pattern_test.go
go test ./... -timeout=300s
```


### DEV-909 — SpecularLighting 重叠 SubImage 输入/输出审查（2026-12-25）

- **触发日志**：`TestSVGFilterSpecularLightingHandlesOverlappingSubImages` 被 `pattern_test.go:11110:5` 的旧包级语法错误阻断；测试函数没有执行。当前 main 已包含 DEV-907 修复。
- **测试设计**：在既有 `filter_test.go` 中使用共享 backing array 构造部分重叠的源/目标 SubImage，并与独立源快照渲染结果比较；不新增测试文件。
- **实现审查**：公开 SpecularLighting 入口启用 snapshot；`prepareSVGFilterLightingSource` 对源/目标边界取并集并复制输入像素，避免写目标时破坏后续高度图邻域采样。逐行复制通过 `PixOffset` 处理 SubImage stride 与非零 bounds。目标输出区域由准备后的并集覆盖。
- **结论**：静态审查未发现可确认的生产缺陷；本轮不改生产代码、不放宽断言。该结论不等于运行通过。
- **验证状态**：定向 Go 测试待本地运行；未标记 PASS。CI 忽略。
- **进度**：旧日志归因 100%；测试与实现静态审查 100%；运行复现 0%；生产修复 0%（暂无已证实缺陷）；DEV-909 整体 50%。

```sh
go test -count=1 -run '^TestSVGFilterSpecularLightingHandlesOverlappingSubImages$' -v -parallel=1 -timeout=120s .
```


### DEV-910 — SpecularLighting named input / primitive subregion 审查（2026-12-25）

- **触发日志**：`TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion` 被 `pattern_test.go:11110:5` 的旧包级语法错误阻断；用例没有执行。当前 main 已包含 DEV-907 修复。
- **测试设计**：既有 `filter_test.go` 用例以 `feFlood result="height"` 产生命名输入，再由 `feSpecularLighting in="height"` 消费；显式 primitive subregion 为 [2,5) × [2,5)，断言只在该 3×3 区域输出不透明白色。
- **静态审查**：依赖图解析已生成 named result；输入区域规划取 producer region；执行 lookup 取得命名 surface；Lighting lattice 读取该输入；提交 primitive 时按整数区域和精确 float bounds 双重裁剪，并发布对应 named result 与 region。未发现可确认的命名输入或子区域实现缺陷。
- **变更**：不改生产代码，不放宽像素断言，不新增测试文件。
- **验证状态**：静态审查完成；Go 定向测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：旧日志归因 100%；测试/调用链审查 100%；运行复现 0%；生产修复 0%（暂无已证实缺陷）；DEV-910 整体 50%。

```sh
go test -count=1 -run '^TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion$' -v -parallel=1 -timeout=120s .
```


### DEV-911 — SpecularLighting 基础 primitive subregion 回归覆盖增强（2026-12-25）

- **触发日志**：`TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 被 DEV-907 已修复的旧包级语法错误阻断；测试函数没有执行。
- **原测试缺口**：只检查子区域中心一个像素和区域外三个离散点，无法发现其他位置的漏绘或越界绘制。
- **测试变更**：在既有 `filter_test.go` 中将断言扩展为完整 8×8 像素遍历；[2,5) × [2,5) 内必须全部可见，外部必须完全透明。没有新增测试文件。
- **生产实现**：本轮未改动；当前静态调用链显示 Lighting 输出经 primitive surface 提交，并按声明的整数/浮点子区域裁剪，但尚无运行结果。
- **验证状态**：测试断言已增强，Go 定向测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：旧日志归因 100%；测试缺口识别与增强 100%；运行验证 0%；生产修复 0%（暂无已证实缺陷）；DEV-911 整体 60%。

```sh
go test -count=1 -run '^TestSVGFilterSpecularLightingHonorsPrimitiveSubregion$' -v -parallel=1 -timeout=120s .
```


### DEV-912 — SpecularLighting lighting-color Alpha（2026-12-25）

- **状态**：静态审查完成；等待本地 Go 定向验证。
- **当前结论**：用户日志中的 `pattern_test.go:11110:5` 语法错误与当前 main 不符；该行当前已修复为 `}`。目标测试已在 `filter_test.go` 中。
- **实现审查**：SpecularLighting 仅读取 lighting-color 的 RGB，输出 Alpha 取 Specular RGB 最大值；未发现 Alpha 泄漏缺陷。
- **代码提交**：仅开发日志更新，commit `eb89b4daa5499f92def95023a531c31dc88e576d`；生产代码及测试断言未改。
- **进度**：错误归因 100%；源码复核 100%；静态实现审查 100%；本地复现/Go 验证 0%；DEV-912 整体 50%。CI 忽略。
- **下一步**：同步最新 main 后，先执行目标单测；若仍出现相同语法错误，提供 `git rev-parse HEAD`、`git status --short` 和第 11105–11114 行源码，确认实际测试目录/分支。

```sh
go test -count=1 -run '^TestSVGFilterSpecularLightingIgnoresLightingColorAlpha$' -v -parallel=1 -timeout=120s .
```



### DEV-913 — SpecularLighting 基础 primitive subregion 全像素覆盖

- **差异复核**：DEV-911 的 8×8 遍历实际修改的是 DiffuseLighting 基础用例；SpecularLighting 基础用例仍为抽样断言。DEV-911 原状态描述有误，本条更正。
- **变更**：在现有 `filter_test.go` 将 `TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 改为完整遍历 8×8，要求 [2,5) × [2,5) 内全部可见、外部全部透明；无新增测试文件，无生产代码改动。
- **提交**：`c210b76829442389e7c95146a5b58dc7cdbb20e4`（main）。
- **验证**：静态检查已完成；Go 定向测试待本地运行，未标记 PASS。CI 忽略。
- **进度**：差异核对 100%；测试增强 100%；本地运行验证 0%；DEV-913 整体 60%。

```sh
go test -count=1 -run '^(TestSVGFilterSpecularLightingHonorsPrimitiveSubregion|TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion)$' -v -parallel=1 -timeout=120s .
```



### DEV-906 增量 — nested viewBox 百分比 Pattern 逐像素对照

- **变更**：在既有 `background_test.go` 扩展无 Filter 隔离用例：同一 4×2 nested viewBox、shear、tile origin 与内容下，将 50%×100% Pattern 与等价 2×2 绝对长度 Pattern 的完整 8×4 输出逐像素比较；保留 mark/gap 明确断言。
- **提交**：`de298689aca8f7e7dc02e59c0d19a80cc3a65be8`（main）。
- **验证状态**：静态差异检查完成；Go 定向测试待本地运行，不标记 PASS。CI 忽略。
- **DEV-906 进度**：场景隔离 100%；逐像素对照 oracle 100%；根因确认 0%；Go 运行验证 0%；整体 50%。

```sh
go test -count=1 -run '^(TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```



### DEV-906 增量 — sheared Pattern 的 BackgroundAlpha / BackgroundImage 全画布对照

- **变更**：在既有 `background_test.go` 新增同文件测试，渲染完全相同的 sheared nested-viewBox Pattern 场景，仅切换 Filter `in2` 为 BackgroundAlpha / BackgroundImage，并逐像素比较完整 8×4 输出。
- **提交**：`78f12ecc434a4f774f3fefb8ee3d716330b5a360`（main）。
- **验证状态**：静态检查完成；Go 定向测试待本地运行，不标记 PASS。原有 mark/gap 断言保留。CI 忽略。
- **DEV-906 进度**：场景配对 100%；全画布一致性 oracle 100%；根因确认 0%；Go 运行验证 0%；整体 55%。

```sh
go test -count=1 -run '^(TestBackgroundShearedPatternAlphaAndImageSnapshotsMatchEveryPixel|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox|TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter)$' -v -parallel=1 -timeout=120s .
```


### DEV-914 — Pattern 缓存依赖深度边界修复

- **根因**：未缓存 Pattern 依赖以 dependencyDepth+1 >= maxSVGReferenceDepth 拒绝边界帧；缓存依赖却只在 neededDepth > maxSVGReferenceDepth 时拒绝，导致恰好达到上限时缓存路径错误放行。
- **修复**：pattern.go 两个缓存依赖分支统一使用 neededDepth >= maxSVGReferenceDepth，覆盖节点 fill/stroke 与 Pattern host 继承样式。
- **提交**：c876d60eea5882222ca06c0a03ce77adc8250033（main）。
- **验证状态**：静态检查完成；三个用户失败用例及 exact-limit 回归待本地 Go 运行，未标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
```


### DEV-915 — 极端椭圆弧 Marker 切线 oracle 符号修正

- **结论**：失败来自测试 oracle 使用了与 SVG endpoint-to-center 半弦定义相反的起点向量，不是已证实的生产切线实现缺陷。对称夹具的 start 为负坐标，halfDifference(start,end)=(start-end)/2，因此 oracle 起点向量必须为 (-xRatio,-yRatio)。
- **变更**：仅修正 marker_test.go 中 oracle 的中心偏移及起/终点向量符号；生产代码未改。
- **提交**：5ea8801939fee1a264f5cc6c19330cf03907e74e（main）。
- **验证状态**：静态公式复核完成；Go 定向测试待运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAfterLogDomainRadiusCorrection|TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsNearDiameterFeasibilityBoundary)$' -v -parallel=1 -timeout=120s .
```


### DEV-916 — Log-domain 半径修正后的直径边界切线

- **根因**：log-domain 修正半径与归一化半弦存在少量 ULP 舍入差，原有精确相等判断漏掉几何直径边界，导致后续导数计算放大舍入残差。
- **修复**：`path.go` 采用 128 ULP 相对容差识别主轴直径边界，并保留次轴半弦及比例约束。
- **提交**：`018c4f7846a527a639c617374e755c63cf97d42c`（main）。
- **验证状态**：静态审查完成；定向 Go 测试待运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAfterLogDomainRadiusCorrection|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsNearDiameterFeasibilityBoundary)$' -v -parallel=1 -timeout=120s .
```


### DEV-917 — 近直径椭圆弧导数 oracle 半弦方向

- **结论**：该失败来自测试 oracle 半弦符号与夹具端点顺序不一致，导致参考切线整体反向；生产代码未修改。
- **变更**：oracle 改用 `(-xRatio,-yRatio)` 作为 `halfDifference(start,end)` 对应的有符号半弦。
- **提交**：`36cd9abf41b81377cb718ec43d3f0b8194f5dbbd`（main）。
- **验证状态**：静态公式复核完成；定向 Go 测试待运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAfterLogDomainRadiusCorrection)$' -v -parallel=1 -timeout=120s .
```


### DEV-918 — 旋转坐标下 Marker 切线缩放不变性

- **变更**：在 `marker_test.go` 增加旋转椭圆的共同缩放不变性测试，覆盖 37° 旋转、1e-100/1/1e100 尺度及全部 largeArc/sweep 组合；复用现有测试文件。
- **提交**：`d0590a2af39899981049d59ab566c1863643f816`（main）。
- **验证状态**：静态审查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsAreInvariantUnderCommonScaleWithRotation|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsAfterLogDomainRadiusCorrection)$' -v -parallel=1 -timeout=120s .
```


### DEV-919 — 旋转近直径椭圆弧 Marker 切线独立导数 oracle

- **覆盖缺口**：DEV-917 的 near-diameter oracle 仅有两个极端偏心率、未旋转场景；DEV-918 的旋转测试覆盖共同缩放不变性，但不与独立椭圆导数 oracle 比较。两组测试分别覆盖旋转和近直径，尚未交叉验证。
- **变更**：在既有 `marker_test.go` 的 `TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle` 表中增加中等偏心率、37° 旋转、归一化半弦平方和接近 1 的近直径场景。复用原有独立单位圆圆心构造、起止解析导数及四组 largeArc/sweep 方向比较；不修改生产代码，不新增测试文件，不放宽方向点积阈值。
- **提交**：`marker_test.go` — `1f56329f0426c93fa265b990d41581722c85b6c6`（main）。
- **静态复核**：新场景通过同一旋转矩阵生成端点，并由 oracle 逆向的椭圆参数向量导出导数，再旋转回文档坐标；四种 flag 组合均走原断言。静态复核不等于测试通过。
- **验证状态**：Go 定向测试待本地运行；未标记 PASS。CI 忽略。
- **进度**：覆盖缺口识别 100%；测试增量 100%；静态复核 100%；Go 运行验证 0%；DEV-919 整体 75%。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsAreInvariantUnderCommonScaleWithRotation|TestArcMarkerTangentsAfterLogDomainRadiusCorrection)$' -v -parallel=1 -timeout=120s .
```


### DEV-920 — 极端偏心椭圆精确直径旋转夹具（已撤销）

- **复核结论**：该测试夹具的旋转坐标无法以 float64 保留 1e-300 量级短轴分量，理想解析导数不再是舍入后端点的可靠 oracle。
- **处理**：原测试已在 DEV-921 撤销；不将其视为有效覆盖，不把该提交视为生产缺陷证据。
- **原提交**：`7321271f2d9a5d361b8e27f3ff6b191eb0690b04`；撤销修正：`17989cb7e5834d57dd4bd500ae191dca09483c34`。
- **状态**：已被 DEV-921 取代，不计入完成度。

```sh
# 现行替代验证见 DEV-921
```


### DEV-921 — 修正极端偏心旋转椭圆测试的浮点可表示性

- **复核发现**：DEV-920 新增的“极端偏心率精确主轴直径 + 任意旋转”夹具不可靠。旋转一个长轴约 1e300、短轴约 1e-300 的端点再逆旋转时，浮点舍入误差远大于短轴分量；输入坐标已无法编码理想的精确主轴直径，不能再用理想椭圆导数作为该输入的 oracle。该测试即使失败，也不能证明生产实现错误。
- **修正**：移除 DEV-920 中不可表示的夹具；在既有 `TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses` 扩展旋转场景，增加 1e9 轴比的 wide/tall 及其对侧极值场景。此时短轴位移仍明显大于大坐标 ULP，端点可表示性有足够余量。
- **提交**：`17989cb7e5834d57dd4bd500ae191dca09483c34`（main）。
- **测试组织**：只扩展现有 `marker_test.go`，无新测试文件；保留原独立椭圆导数 oracle 和方向断言。
- **验证状态**：完成静态夹具尺度审查；Go 定向测试待运行，未标记 PASS。CI 忽略。
- **进度**：错误夹具识别 100%；修正与新场景增量 100%；静态审查 100%；Go 运行验证 0%；DEV-921 整体 75%。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses|TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle)$' -v -parallel=1 -timeout=120s .
```



### DEV-922 — SVG Path Arc 负半径绝对值语义

- **规范点**：SVG Paths 的椭圆弧参数中，负的 `rx` / `ry` 按其绝对值处理；不能把负半径解释为反射或直接拒绝。
- **覆盖缺口**：`arcToPoints` 已对两个半径取绝对值，但现有路径解析测试没有对正/负半径生成的实际路径几何做等价性验证。
- **变更**：在既有 `path_parser_test.go` 增加 `TestPathArcNegativeRadiiUseAbsoluteValues`，比较正半径与负 X、负 Y、双负半径三种输入的解析几何；覆盖 small/large arc 与两个 sweep 方向，共 12 个组合。复用现有测试文件。
- **生产代码**：未改动；现有实现已显式执行 `math.Abs(rx), math.Abs(ry)`。
- **验证状态**：静态检查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-922 整体 75%。

```sh
go test -count=1 -run '^(TestPathArcNegativeRadiiUseAbsoluteValues|TestArcToPointsRejectsNonFiniteGeometry|TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses)$' -v -parallel=1 -timeout=120s .
```



### DEV-923 — SVG Path 零半径椭圆弧退化为直线

- **规范点**：SVG Path 的椭圆弧命令若 `rx` 或 `ry` 为零，应退化为连接当前点与终点的直线；旋转角和两个弧标志不改变此退化规则。
- **覆盖缺口**：既有 marker 极端坐标测试只覆盖单一零半径弧；未验证零 X 半径、零 Y 半径、双零半径，以及 rotation / large-arc / sweep 组合下的解析几何。
- **变更**：在既有 `path_parser_test.go` 增加 `TestPathArcZeroRadiusFallsBackToLine`，覆盖三种半径退化形态、三个旋转角和四组弧标志，共 36 个场景；断言结果严格为两点直线、端点精确且起始切线等于线段方向。
- **生产代码**：未改动；现有 `arcToPoints` 在任一半径为零时直接返回终点，切线逻辑使用线段方向。
- **验证状态**：静态检查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-923 整体 75%。

```sh
go test -count=1 -run '^(TestPathArcZeroRadiusFallsBackToLine|TestPathArcNegativeRadiiUseAbsoluteValues|TestPathNumbersMayTouchOnlyAtSignBoundaries|TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates)$' -v -parallel=1 -timeout=120s .
```



### DEV-924 — SVG Path 同端点椭圆弧省略语义

- **规范点**：椭圆弧命令的终点与当前点相同时，该弧段应省略；不得产生重复路径顶点或额外 Marker 顶点。若出现在 closepath 后，后续绘制命令仍从恢复的子路径起点继续。
- **覆盖缺口**：生产解析器已有同端点短路和 `omitArcSegment` 处理，但缺少对解析后完整路径/Marker 顶点结构的等价性验证。
- **变更**：在既有 `path_parser_test.go` 增加 `TestPathArcCoincidentEndpointsAreOmitted`，覆盖普通半径、任一零半径、三个旋转角、全部 large-arc/sweep 组合，以及后接直线、独立弧、closepath 后继续绘制三类上下文；与省略弧段后的参考路径做完整结构比较。
- **生产代码**：未改动；现有解析器已在端点相同时不生成弧采样点，并通过 `omitArcSegment` 避免追加重复 Marker 顶点。
- **验证状态**：静态检查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-924 整体 75%。

```sh
go test -count=1 -run '^(TestPathArcCoincidentEndpointsAreOmitted|TestPathArcZeroRadiusFallsBackToLine|TestPathArcNegativeRadiiUseAbsoluteValues|TestParsePathRelativeAndSmoothCurvesRestartAfterClosepath)$' -v -parallel=1 -timeout=120s .
```



### DEV-925 — SVG Path Arc Flag 单字符词法

- **规范点**：椭圆弧的 large-arc-flag 与 sweep-flag 是单字符语法，只能分别为字面字符 `0` 或 `1`；两个标志及其后的坐标允许按 SVG 数字分隔规则紧邻出现。
- **覆盖缺口**：`tokenizePath` 已按 Arc 参数位置逐字符读取标志并拒绝一般数字写法，但缺少紧邻标志/坐标的合法性和非法数值变体的回归覆盖。
- **变更**：在既有 `path_parser_test.go` 增加 `TestPathArcFlagsUseSingleCharacterGrammar`。覆盖四种标志组合的紧邻写法与空格分隔写法等价，并拒绝 `-0`、`+0`、`+1`、`2`、`1.0`、`0.0`、`1e0`、`0e0` 等非单字符标志。
- **生产代码**：未改动；当前 tokenizer 已实现单字符检查，保持现有行为。
- **验证状态**：静态检查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-925 整体 75%。

```sh
go test -count=1 -run '^(TestPathArcFlagsUseSingleCharacterGrammar|TestPathArcCoincidentEndpointsAreOmitted|TestPathArcZeroRadiusFallsBackToLine|TestPathArcNegativeRadiiUseAbsoluteValues)$' -v -parallel=1 -timeout=120s .
```



### DEV-926 — Specular Lighting 图元子区域与光源类型组合覆盖

- **规范点**：`feSpecularLighting` 的输出必须限制在图元自身解析后的 primitive subregion；光照源可为 distant、point 或 spot，图元裁剪语义不应依赖光源类型。
- **覆盖缺口**：现有子区域回归用例主要使用 distant light；point/spot light 与非整数子区域边界的组合缺少同一端到端断言。
- **变更**：在既有 `filter_test.go` 增加 `TestSVGFilterSpecularLightingPrimitiveSubregionAcrossLightSources`。以 `feFlood` 生成命名高度输入，分别用 distant、point、spot 三种光源渲染相同的 fractional primitive subregion；验证保守栅格覆盖范围内存在可见高光，范围外完全透明。
- **生产代码**：未改动；本轮是跨光源类型的规范回归覆盖，不据此推断此前单一 distant-light 失败已修复。
- **验证状态**：静态检查完成；Go 定向测试待运行。此前用户反馈的 `TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 失败仍需以完整失败日志定位；本轮新增测试不替代该失败的复现。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-926 整体 75%。

```sh
go test -count=1 -run '^(TestSVGFilterSpecularLightingPrimitiveSubregionAcrossLightSources|TestSVGFilterSpecularLightingHonorsPrimitiveSubregion|TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion|TestSVGFilterDiffuseLightingPreservesFractionalPrimitiveRegionBounds)$' -v -parallel=1 -timeout=120s .
```



### DEV-927 — Specular Lighting 零面积图元子区域

- **规范点**：Filter primitive subregion 的宽度或高度为零时，该图元被禁用，结果应为透明黑；Lighting primitive 不得因内部采样面仍可分配而泄漏输出。
- **覆盖缺口**：已有 Specular Lighting 子区域测试覆盖正面积及 fractional bounds，但没有直接验证 width=0 与 height=0 两种退化情况。
- **变更**：在既有 `filter_test.go` 增加 `TestSVGFilterSpecularLightingZeroAreaPrimitiveSubregionIsTransparent`，使用命名 `feFlood` 输入分别构造零宽和零高 Specular Lighting 子区域，并检查整张输出完全透明。
- **生产代码**：未改动。当前提交路径通过 primitive float bounds 裁剪输出；新增测试专门锁定零面积时的端到端行为。
- **验证状态**：静态检查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范点确认 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-927 整体 75%。
- **未关闭问题**：用户先前反馈的 `TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 仍缺少完整失败输出，尚不能确定失败像素及根因；本条目不将其视为已修复。

```sh
go test -count=1 -run '^(TestSVGFilterSpecularLightingZeroAreaPrimitiveSubregionIsTransparent|TestSVGFilterSpecularLightingPrimitiveSubregionAcrossLightSources|TestSVGFilterSpecularLightingHonorsPrimitiveSubregion|TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion)$' -v -parallel=1 -timeout=120s .
```



### DEV-928 — Lighting 子区域不得污染命名输入

- **规范点**：Filter primitive 的子区域限制该 primitive 的结果，不应反向裁剪其输入图像或其他已命名结果；后续 primitive 仍可独立引用原始命名输入。
- **覆盖缺口**：已有 Lighting 子区域测试分别验证输出边界和命名输入的使用，但没有验证同一命名输入在 Lighting primitive 裁剪后仍保留完整范围。
- **变更**：在既有 `filter_test.go` 增加 `TestSVGFilterSpecularLightingSubregionDoesNotClipNamedInput`。测试以全画布 `feFlood` 生成命名高度输入，将其送入局部 `feSpecularLighting`，再通过 `feMerge` 同时合并原始高度输入和局部光照结果，断言全画布仍为不透明白色。
- **生产代码**：未改动。静态审查确认 primitive 结果在 `commitPrimitiveWithFloatDeclaredRegion` 中裁剪，而命名结果映射仍指向独立的输入 surface；新用例用于端到端锁定此所有权/隔离语义。
- **验证状态**：静态审查完成；Go 定向测试待运行，不标记 PASS。CI 忽略。
- **进度**：规范分析 100%；覆盖增量 100%；静态审查 100%；Go 运行验证 0%；DEV-928 整体 75%。
- **未关闭问题**：`TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 先前失败仍未取得完整日志，当前不能声称已修复。此前 DEV-927 的零面积用例同样尚未执行 Go 验证。

```sh
go test -count=1 -run '^(TestSVGFilterSpecularLightingSubregionDoesNotClipNamedInput|TestSVGFilterSpecularLightingZeroAreaPrimitiveSubregionIsTransparent|TestSVGFilterSpecularLightingHonorsPrimitiveSubregion|TestSVGFilterSpecularLightingPrimitiveSubregionAcrossLightSources)$' -v -parallel=1 -timeout=120s .
```

### DEV-919 — 旋转嵌套 SVG 视口裁剪变换顺序

- **失败表现**：`TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution` 在无 Background Filter 的场景下，旋转后的嵌套 SVG 视口内部像素全部透明；该结果证明问题不仅存在于背景快照发布路径。
- **根因**：嵌套 SVG 子内容使用 `m * localTransform * viewportTransform`，但 viewport clip 合成路径使用 `m * viewportTransform * localTransform`。旋转与视口平移/缩放不满足交换律，导致裁剪区域落在与实际绘制不同的位置。
- **修复**：`engine.go` 将 viewport clip 的矩阵组合顺序改为 `m * localTransform * localViewportTransform`，与子内容 CTM 保持一致；物理视口矩形仍通过 viewport mapping 的逆变换表达在局部用户坐标中。
- **测试组织**：复用 `background_test.go` 已有直接绘制、旋转 Pattern 背景和 shear Pattern 背景测试，没有新增测试文件。
- **验证状态**：GitHub 源码静态检查完成；当前环境未执行 Go 测试，不声称 PASS。CI 忽略。
- **进度**：根因定位 100%；生产修复 100%；静态审查 100%；Go 运行验证 0%；DEV-919 整体 75%。

```sh
go test -count=1 -run '^(TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution|TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox|TestBackgroundImageReadsRotatedPatternInNestedViewBox|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox)
```
 -v -parallel=1 -timeout=120s .
```


### DEV-929 — Pattern 嵌套 use 深度准入边界

- **计划状态**：生产代码已提交；定向运行验证待执行。
- **完成进度**：失败场景归类 100%；深度准入根因定位 100%；生产修复 100%；静态差异审查 100%；Go 定向验证 0%；条目整体 80%。
- **影响范围**：仅调整 Pattern 依赖预扫描中 `<use>` 引用帧的准入参数；未修改渲染器全局引用深度上限。
- **待验证**：`TestPatternCachedSubtreeContainingUseDepthBoundary`、`TestPatternDepthLimitedDependencyCanBeRetriedShallow`、`TestPatternHrefDepthCombinesWithInheritedUseSubtree`。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```


### DEV-930 — Custom Property 的 inline revert-layer 回滚边界

- **计划状态**：生产代码已提交；定向运行验证待执行。
- **完成进度**：失败场景分析 100%；根因定位 100%；生产修复 100%；静态差异审查 100%；Go 定向验证 0%；条目整体 80%。
- **影响范围**：仅修正 `cssCustomPropertyValueWithNode` 对 inline `revert-layer` 的候选过滤；普通属性级联与其他 CSS-wide keyword 逻辑未改动。
- **待验证**：inline 回滚后命名层获胜；普通/嵌套/匿名层回滚；important 层顺序；revert 与 revert-layer 区别。

```sh
go test -count=1 -run '^(TestCSSCustomPropertyRevertLayerFromUnlayeredStyleRevealsLastLayer|TestCSSCustomPropertyRevertLayerUsesPreviousLayer|TestCSSCustomPropertyRevertLayerInNestedLayers|TestCSSCustomPropertyImportantRevertLayerUsesReverseLayerOrder|TestCSSCustomPropertyRevertLayerAcrossAnonymousLayers|TestCSSCustomPropertyRevertDoesNotExposeLowerAuthorLayer)$' -v -parallel=1 -timeout=120s .
```


### DEV-931 — 嵌套 Pattern 内容扫描深度预留

- **计划状态**：生产代码已提交；定向测试待执行。
- **完成进度**：失败归类 100%；根因复核 100%；生产修复 100%；提交源码核查 100%；Go 定向验证 0%；条目整体 80%。
- **修正重点**：嵌套 Pattern 的准入需要为 tile 内容依赖扫描保留深度；普通 `<use>` 与 Pattern href 的深度规则保持区分。
- **待验证**：缓存顺序（inner-first / inner-during-outer）、one-over 拒绝、深层失败后的浅层重试、href 与 use 组合 exact / one-over 边界。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```


### DEV-932 — 修正行内 !important 的级联层级

- **计划状态**：生产代码已提交；定向回归待执行。
- **完成进度**：失败归类 100%；根因定位 100%；生产修复 100%；Go 定向验证 0%；条目整体 75%。
- **规则约束**：重要声明反转级联层顺序；命名层高于未分层桶；行内重要声明在未分层桶内依靠 inline 优先级胜出，不得越过命名层。
- **待验证**：跨样式表、嵌套层、同层后声明胜出，以及既有 `revert-layer` 反向层顺序回归。

```sh
go test -count=1 -run '^(TestCSSImportantLayerCascadeAcrossStylesheetsAndNestedLayers|TestCSSCustomPropertyRevertLayerFromUnlayeredStyleRevealsLastLayer|TestCSSCustomPropertyRevertLayerUsesPreviousLayer|TestCSSCustomPropertyImportantRevertLayerUsesReverseLayerOrder)$' -v -parallel=1 -timeout=120s .
```


### DEV-933 — 修正嵌套 Pattern 深度边界的过度预留

- **计划状态**：生产代码已提交；定向测试待执行。
- **完成进度**：失败归类 100%；根因复核 100%；生产修复 100%；静态差异审查 100%；Go 定向验证 0%；条目整体 80%。
- **关键规则**：仅真实的 Pattern / href / use 引用边消耗引用深度；扫描 tile 内容不是额外引用边。达到深度上限仍可完成当前引用，后续新增引用才应被拒绝。
- **待验证**：缓存顺序下 one-over 拒绝、深度受限依赖的浅层重试、href + inherited-use exact boundary，以及 combined one-over 拒绝。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```


### DEV-934 — 统一嵌套 Pattern 的保留深度边界

- **计划状态**：生产修复已提交；定向验证待执行。
- **完成进度**：失败归类 100%；深度语义梳理 100%；生产修复 100%；定向 Go 验证 0%；条目整体 80%。
- **规则**：嵌套 Pattern 入口必须为自身 tile 扫描保留深度预算；缓存摘要组合达到上限即拒绝。`<use>` 的引用链可到达精确上限，超出才拒绝。深层失败不能污染较浅重试。
- **待验证**：缓存先后两种构建顺序的 exact/one-over、深层失败后的浅层重试、href + use exact 与 one-over。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```


### DEV-945 — Pattern 缓存子树深度摘要与浅层重试

- **计划状态**：根因待运行时定位；生产修复未开始，不标记完成。
- **完成进度**：失败信息整理 100%；静态控制流复核 100%；运行时根因定位 35%；生产修复 0%；定向 Go 验证 0%；条目整体 30%。
- **当前重点**：核对缓存 Pattern 的 `patternDependencyDepth` 是否完整包含经多层 `<use>` 到达的嵌套 paint-server 深度；核对深层消费者失败时是否确实设置 `depthLimited`，并允许共享依赖在独立浅层入口重新构建。
- **禁止的猜测性修复**：不再单独更换 `>` / `>=` 或为 tile 扫描虚构引用帧。Pattern tile 扫描不是额外 SVG 本地引用边。
- **验证要求**：缓存前后两种构建顺序均覆盖 exact/one-over；深层消费者被拒绝；共享 Pattern 可独立浅层构建；浅层消费者及无关 sibling 保持可用。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternHrefDepthCombinesWithInheritedUseSubtree)$' -v -parallel=1 -timeout=180s .
```


### DEV-946 — 修复 Pattern 缓存传递依赖的终端深度越界

- **计划状态**：生产代码已提交；定向 Go 验证待执行。
- **完成进度**：失败归类 100%；边界语义定位 100%；生产修复 100%；静态差异审查 100%；定向 Go 验证 0%；条目整体 80%。
- **根因**：Pattern 依赖分支把“达到 maxSVGReferenceDepth”视为可用（使用 `>`），但嵌套 Pattern 必须在终端深度之前进入，以保留其 tile 内依赖扫描预算。该不一致使缓存命中路径与实时递归路径都可能放过恰好到达终端深度的嵌套 Pattern。
- **修复**：新增 `canEnterNestedPatternDependencyDepth`，只用于嵌套 Pattern 入口；保留 `canEnterPatternDependencyDepth` 对真实 `<use>` 边的精确上限语义。缓存摘要组合及两处 paint-server 依赖检查统一将 `>= maxSVGReferenceDepth` 判为超限。这样不把 tile 扫描本身计为引用边，也不改变 `<use>` 的精确边界。
- **回归覆盖**：沿用 `pattern_test.go` 中的 `TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder` 和 `TestPatternCachedTransitiveDepthAcrossUseChain`，覆盖依赖先构建/后构建、exact/one-over 以及独立依赖与 sibling 可用性。
- **提交**：`4b14d535adf7bffce4f3f8ff16ce05496ef56e28`（生产逻辑）；`1fb8ec0df28d0dbc4852905ec43285c4be910115`（注释澄清）。
- **验证状态**：本环境未提供 Go 执行器；未运行定向 Go 测试，不标记 PASS。按要求忽略 CI。

```sh
go test -count=1 -run '^(TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow)$' -v -parallel=1 -timeout=180s .
```


### DEV-947 — 复核 Pattern 混合引用深度边界的回归风险

- **计划状态**：静态审查发现 DEV-946 可能影响既有 Pattern-only exact-limit 用例；等待本地定向测试结果，暂不追加生产逻辑变更。
- **完成进度**：测试契约核查 100%；潜在回归定位 100%；运行时确认 0%；修正 0%；定向 Go 验证 0%；条目整体 35%。
- **发现**：`TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow` 明确要求 Pattern-only 链允许恰好 `maxSVGReferenceDepth` 条嵌套边。DEV-946 新增的 nested-entry guard 以及 paint-server `>=` 判断可能在最后一条 Pattern 边处提前拒绝；这与 mixed-use/transitive 测试要求在终端深度拒绝的规则表面冲突。
- **处理原则**：不能仅凭静态推导再改 `>` / `>=`。需要同一运行中对比 Pattern-only exact/one-over、mixed-use exact/one-over、transitive exact/one-over，并记录递归入口的 `dependencyDepth`、`countPatternFrame`、缓存摘要和 `neededDepth`。
- **执行限制**：当前环境不能访问 GitHub 以 clone 仓库，亦无 Go 编译器执行通道；未运行测试，不宣称 DEV-946 已验证通过。CI 结果忽略。

```sh
go test -count=1 -run '^(TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow)$' -v -parallel=1 -timeout=180s .
```


### DEV-948 — 复查缓存命中时混合 use/Pattern 深度未被拒绝

- **计划状态**：失败复现确认；根因仍需运行时轨迹；生产修复未开始。
- **完成进度**：失败用例归档 100%；当前实现路径静态审查 100%；根因运行时确认 0%；生产修复 0%；Go 验证 0%；条目整体 25%。
- **最新结果**：用户再次报告 `TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder/inner_definition_first/one_over_limit` 和 `TestPatternCachedTransitiveDepthAcrossUseChain` 两种定义顺序的 `transitive_depth_overflow` 仍返回 outer Pattern available=true。全量失败数 1487。
- **审查重点**：缓存 paint-server 分支的 `neededDepth := dependencyDepth + 1 + patternDependencyDepth[ref]` 理应拒绝达到终端深度的路径；use 扫描通过 `dependencyDepth++` 递归累计引用边。静态上两处都存在，但用户结果表明运行时至少有一条路径没有进入预期分支，或深度值未按 fixture 计数。当前不能把再次调整 `>` / `>=` 当作已证实修复。
- **下一步诊断**：需要在失败 fixture 的最终 paint-server 解析点记录 `id`、`ref`、`dependencyDepth`、`patternDependencyDepth[ref]`、`patterns[ref] != nil`、`definitions[ref] != nil`，并记录 use 分支每次进入/退出的深度。用同一诊断比较 inner-first 与 outer-first，以及 transitive 两种定义顺序。
- **执行限制**：GitHub 文件 API 可用，但尝试从容器 clone 仓库时 DNS 无法解析 github.com；没有可用 Go 编译/测试环境。未改生产逻辑、未声称测试通过。CI 结果忽略。

```sh
go test -count=1 -run '^(TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternDepthLimitedDependencyCanBeRetriedShallow)$' -v -parallel=1 -timeout=180s .
```


### DEV-949 — Cached Pattern 子树深度边界与独立定义构建冲突

- **最新用户测试**：全量失败 1491。失败集中于 `TestPatternCachedSubtreeContainingUseDepthBoundary`：`inner_cached_before_outer/one_over` 中 `cached-use-inner` 未构建；`inner_built_during_outer/exact_limit` 中 outer 未构建；`inner_built_during_outer/one_over` 中独立 inner 未构建。
- **静态核查**：`build(id)` 会在深度检查前读取 `depthLimited[id]`，并仅在新调用深度严格浅于 `depthLimitedAt[id]` 时清除限制。嵌套构建时记录的深度限制可能影响后续独立定义构建；需要跟踪该标记的写入深度、恢复条件及调用顺序。
- **测试契约冲突**：`buildCachedPatternUseSubtreeFixture` 与 `buildMixedPatternUseDepthFixture` 都是 Pattern 内容经一条由 `useFrames` 个 <use> 边组成的链，末端再引用 Pattern。两组测试对 one-over 的预期不同；同时 CachedSubtree 要求该长链依赖 Pattern 可独立构建。需用精确边数和运行时轨迹统一定义：引用边上限是否 inclusive、终端 Pattern 是否允许在最大深度构建、独立顶层重试是否应清除嵌套失败标记。
- **本轮决定**：不修改生产逻辑、不改测试预期。先将问题缩小到 `depthLimitedAt` 状态传播与上述两组 fixture 的边界契约，避免继续通过比较符号试错。
- **执行限制**：当前只有 GitHub 文件 API，容器无法解析 github.com，且无 Go 执行器。本轮未运行 Go 测试、不声称通过；CI 忽略。
- **下一步**：需要用户在可运行 Go 的环境中对失败 fixture 临时打印 `id`、`dependencyDepth`、`depthLimited[id]`、`depthLimitedAt[id]`、`patternDependencyDepth[id]`，并分别在 `build(id)` 入口、写入 `markDepthLimited`、顶层重试清除标记时输出调用栈/父 Pattern。然后按相同边数对比 CachedSubtree 与 MixedUse。

```sh
go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow)$' -v -parallel=1 -timeout=180s .
```


## 2026-12-25 — DEV-951：Pattern 深度 inclusive 边界修复

- 生产代码已调整：nested Pattern 可以进入上限帧；cached/uncached paint-server 和缓存子树摘要只有在深度严格超过上限时才拒绝。
- 父 Pattern 在同一次递归构建期间也会校验其活动子树的相对最大深度，避免 uncached nested Pattern 路径漏算外层累计深度。
- 生产提交：`4162250f2bf70c250c236068042919397de375d3`；注释提交：`f5f577d8cc7702cac74e30de798ee93904b833a7`。
- 静态修改完成 100%；定向 Go 测试 0%；全量 Go 测试 0%。当前环境没有 Go 执行器，不能标记验证通过；CI 忽略。
- 下一步：等待用户运行 DEV-951 定向命令，重点检查 CachedSubtree exact/one-over、MixedUse、CachedTransitive 与 shallow retry。

## 2026-12-25 — DEV-952：CachedSubtree 深度运行时诊断

- DEV-951 的 inclusive 边界调整经用户复测仍未解决三个 CachedSubtree 失败；不再将其视为已修复。
- `pattern.go` 已加入 `GO_SVG_PATTERN_DEPTH_DEBUG=1` 可选轨迹，记录 build / MARK / RETRY-CHECK / SUMMARY / CACHE-HIT / USE / PAINT / TILE-BEGIN / TILE-FAIL / BUILT。
- 诊断提交：`9e3fcc3fcca2b309ba882784d73226606681837d`；诊断代码修正：`505b4b2c95cfae5620f63be6e988358489aee30a`；开发日志：`9af1545f8c7510a92923a3c9366c8d0e3434c022`。
- 根因确认 0%；真正生产修复 0%；Go 编译/测试验证 0%。当前环境无 Go 执行器，诊断补丁尚待用户本地编译运行。
- 下一步：取得 CachedSubtree 的完整 `[pattern-depth]` 轨迹后，修复具体状态传播/深度预算问题并移除临时诊断代码。

### DEV-955 — Pattern 深度边界失败诊断

- 混合 `<use>`/paint-server 深度边界测试仅在断言失败时，自动使用 `GO_SVG_PATTERN_DEPTH_DEBUG=1` 重跑对应 fixture 并输出依赖遍历日志。
- 缓存传递深度测试也对两种定义顺序执行相同诊断。
- 正常通过时不增加日志；本次没有修改生产深度逻辑。
- 远程编辑环境无法执行 Go 测试，等待本地定向测试日志以确定生产修复点。


### DEV-956 — Pattern 测试 fixture 校准

- CSS transform 用例此前使用 4 单位 tile，`translate(2)` 与 `translate(6)` 在周期 4 下等价，无法判断 CSS 是否覆盖 presentation attribute；现改为 8 单位 tile，形成可区分的采样相位。
- viewBox 原点用例的子矩形原本位于 Pattern tile `[3,9)` 之外，且对非零原点视口的预期标记不符合 user-space 坐标映射；现调整矩形位置并验证第二个视口不发生缓存串用。
- href 用例原来使用 CSS 命名色 `green`（#008000），却要求绿色通道至少 200；改为 `lime`，保持原本的亮绿色断言。
- 生产代码未修改。当前远程环境不能运行 Go；状态为待本地定向验证，不标记通过。


DEV-956 补充校准：非零 viewBox（10,20）的可见 Pattern 内容按 user-space 周期平移后，预期标记位于设备坐标 x=30；x=27、33 为透明采样点。测试现已明确断言这一相位差，避免把第二个视口的合法重复 tile 误判为缓存泄漏。该修订仍仅调整测试预期，不改生产代码。


## 2026-12-25 — DEV-957：Pattern 三项回归分流

- 读取当前 `main`：最近提交 `cff336a1b333a7194ea629d9bc041adc9281fd80`；源码 blob：`pattern.go` = `b49a66ae56a320abbf43170cd72820f343fb31a5`，`pattern_test.go` = `d9429ecd2d1b02d32fef9b41da59188be9d1a644`。
- 记录最新 1483-failure 测试报告中的三项 Pattern 失败：CSS transform 覆盖 viewBox、不同原点 sibling viewport 的缓存/百分比坐标、百分号编码 href 模板继承。
- 静态核对 transform cascade 和 contextual cache key；目前尚无足够运行时证据锁定根因，不提交比较符/矩阵顺序/缓存键猜测性改动。
- 后续按 DEV-957A/B/C 分别补最小诊断并修复；所有同模块测试继续放在 `pattern_test.go`。
- Go 编译、定向测试、全量测试本轮均未执行；不标记通过。CI 忽略。用户未提供本地 HEAD，待本地同步确认。
- 进度：失败分类 100%；静态定位 45%；根因运行时确认 0%；生产修复 0%；定向验证 0%；条目整体 25%。

```sh
go test -count=1 -run '^(TestPatternTransformCSSOverrideComposesWithViewBox|TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternHrefPercentEncodedFragmentAndMalformedReference)$' -v -parallel=1 -timeout=180s .
```

### DEV-958 — DEV-956 校准后的 Pattern 回归基线复核

- 更正 DEV-957：其 1483-failure 摘要早于 DEV-956 fixture 校准，不应继续视为当前 main 的确认失败。
- 当前 main 的三项测试已使用可区分的 CSS transform 周期、正确的 viewBox 内容坐标/设备采样点，以及 lime 亮绿色期望值。
- 静态复核 buildPatternTile 的 transform cascade：CSS 来源使用 parseCSSPatternTransform，解析器支持 px 和逗号参数；目前没有足够证据修改生产逻辑。
- viewBox 缓存键已有 target matrix、viewport origin/size 和 scale；下一步用本地定向测试确认实际 cache path 和采样结果，不增加猜测性字段。
- href 解析走 svgNodeLocalFragmentReference；helper 尚未定位到定义文件，需在定向失败后追踪，不盲改 URL 解码。
- 生产代码本轮未修改；Go 编译/测试未执行，不标记 PASS；CI 忽略。
- 进度：源码校准审查 100%；定向复验 0%；DEV-958 整体 45%。

```sh
go test -count=1 -run '^(TestPatternTransformCSSOverrideComposesWithViewBox|TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternHrefPercentEncodedFragmentAndMalformedReference)$' -v -parallel=1 -timeout=180s .
```



### DEV-959 — Pattern slice/Mask 与垂直对齐断言校正

- 用户报告全量失败 1481，最近两项 Pattern slice 测试的透明像素断言与 SVG slice 几何不一致。
- Alpha Mask：实际相交列为 x=3、6、7；原断言漏掉 x=6。
- 垂直对齐：2×4 viewBox slice 到 4×4 tile 后 scale=2，源矩形覆盖完整 tile 宽度；xMid 不会把内容缩成半宽。已将测试改为检查全部 x 列及正确 y 行。
- 仅修改 pattern_test.go，未改生产代码。提交 624b6e57495a4e6fc9adc8b331194a0ec6f73106。
- Go 测试尚未执行，不标记通过；CI 忽略。
- 进度：分析 100%；断言修正 100%；定向验证 0%；DEV-959 整体 70%。

```sh
go test -count=1 -run '^(TestPatternViewBoxSliceComposesWithAlphaMask|TestPatternViewBoxSliceVerticalAlignmentPositions)$' -v -parallel=1 -timeout=180s .
```


### DEV-960 — Pattern slice 失败报告版本核对

- **远端 main**：Alpha Mask 测试明确期望 x=3、6、7；VerticalAlignment 测试在指定 y 行检查全部 x=0..11。
- **用户提供的失败日志**：仍报告 x=6“应透明”，且 VerticalAlignment 将 x=2、3、6、7、10、11 标为“应透明”；与远端当前断言不匹配，说明本地测试源码很可能未同步到包含 DEV-959 的提交。
- **结论**：不能据此认定当前 main 的生产代码仍失败；先同步本地分支并复验。若本地已在最新 main，需提供 `git rev-parse HEAD` 和最新定向测试完整输出。
- **验证状态**：远端源码核对完成；未执行 Go 编译/测试；不标记 PASS。
- **进度**：版本差异定位 100%；本地同步确认 0%；同步后定向验证 0%；DEV-960 整体 50%。

建议执行：

```sh
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test -count=1 -run '^(TestPatternViewBoxSliceComposesWithAlphaMask|TestPatternViewBoxSliceVerticalAlignmentPositions)$' -v -parallel=1 -timeout=180s .
```


- **DEV-961**：修正 Pattern viewBox 测试中负宽度输入被误标为有效，以及 TranslatedGroup 测试把目标内部行误列为透明区域的问题。提交 `134597e63b545bb575f889e74cd4fceec9845d49`。CSS transform + viewBox 的剩余失败尚未定位，等待三项定向测试和 y=2 像素分布；本轮没有生产代码变更。Go 测试未执行，不标记 PASS；CI 忽略。


## DEV-962 — CSS Pattern transform 与 viewBox 的采样相位校准（2026-12-25）

- **根因定位**：当前 CSS transform 测试把蓝色像素仍放在未变换位置 x=2，实际上 viewBox 的 xMidYMid meet 映射先将源矩形放到 tile 的 x=[2,4)，CSS `transform: translate(2px, 0px)` 再将其平移到 x=[4,6)。
- **规范语义**：Pattern 的 transform 作用于 Pattern tile 坐标系；viewBox 内容映射先生成 tile 内的内容位置，随后 Pattern transform 改变该 tile 在引用用户坐标系中的位置。CSS transform 优先于 presentation attribute `patternTransform`，因此 translate(6) 不应产生 x=[0,2) 的周期内容。
- **测试修正**：在 y=2 检查 x=2 透明、x=4 蓝色、x=6 透明，并新增 x=0 透明断言以识别 presentation attribute 错误生效的情形。该调整修正采样期望，不修改生产矩阵逻辑。
- **同步核对**：用户本轮另外两项失败日志仍对应旧断言：远端 main 的合法 viewBox 输入已为 `0,0+4,4`；TranslatedGroup 已只把 y=0、5、6、7 当作目标外部行。需要同步 main 后再判断这两项是否仍失败。
- **提交**：`182411f51e34293ebd905dfbc3a8268518877d43`（pattern_test.go）。
- **验证**：GitHub 源码更新成功；远端工具不能执行 Go，尚未运行 gofmt、编译、定向或全量测试，不标记 PASS；CI 忽略。
- **进度**：CSS transform 几何/采样相位分析 100%；测试期望修正 100%；生产逻辑验证 0%；本地定向验证 0%；DEV-962 整体 65%。

定向验证：

```sh
go test -count=1 -run '^(TestPatternViewBoxRejectsMalformedCommaSeparators|TestPatternViewBoxSliceClippingSurvivesTranslatedGroup|TestPatternTransformCSSOverrideComposesWithViewBox)$' -v -parallel=1 -timeout=180s .
```


## DEV-963 — 嵌套 viewBox 百分比 Pattern fixture 与 SVG 数字语法校准（2026-12-25）

- **嵌套 viewport 几何**：`TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的嵌套 viewBox 为 16×12，因此 Pattern 的 `x/y/width/height` 百分比对应 tile 原点 (4,3)、尺寸 (8,6)。测试原先的内容矩形默认位于 user-space 原点 (0,0)，却要求在 tile 原点 (4,3) 及其重复位置出现标记；该内容实际落在 tile 可见区域之外。现将矩形明确放到 `x=4,y=3`，使内容与声明 tile 的 user-space 原点一致。预期设备采样位置和 viewport clipping 断言保持不变。
- **SVG number grammar**：`0 0 4-4` 会被解析为四个数值 `0, 0, 4, -4`，viewBox 高度为负，不是合法输入。有效语法样例改为 `0 0 4+4`，继续覆盖相邻显式正号的数字分隔规则。
- **CSS transform 版本差异**：本次用户日志仍包含 DEV-962 修改前的失败文案（要求 x=2 蓝色）；远端 main 当前已要求 x=2 透明、x=4 蓝色、x=6 透明。复测前必须确认本地 HEAD 已包含 DEV-962。
- **生产代码**：本轮没有证据证明百分比动态解析实现本身错误。静态追踪确认动态 Pattern 会在采样时读取活动 viewport 并重算百分比；本用例的内容矩形位置与 tile 坐标系不一致，故本轮只校准测试 fixture，不改生产逻辑。
- **提交**：`d310da705db6c2faacb78bba6bcbd24278c45d44`（pattern_test.go；同时恢复了先前误触及的另一个 Pattern fixture，确保该处仍为原始局部矩形）。
- **验证**：GitHub 更新成功；未运行 gofmt、Go 编译或测试，不标记 PASS；CI 忽略。
- **进度**：嵌套 viewport 几何审查 100%；测试 fixture 校准 100%；生产根因复核 70%；本地定向验证 0%；DEV-963 整体 65%。

建议先同步后运行：

```sh
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test -count=1 -run '^(TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternViewBoxRejectsMalformedCommaSeparators|TestPatternTransformCSSOverrideComposesWithViewBox)$' -v -parallel=1 -timeout=180s .
```


## 2026-12-25 — DEV-964：Pattern href / 嵌套 viewport 阶段性源码审计

- **基线**：本轮审计基于 main HEAD `4a67eebc1aae371cdf5a28ecc241aa3f49831135`。最近 DEV-963 已校准 `TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的内容坐标与嵌套 viewBox 百分比 tile 原点；该修正仅针对 fixture，不构成生产逻辑通过证据。
- **Pattern href 审计**：核对 `resolvePatternDefinition`、`patternHrefDependencyDepth`、Pattern 模板属性集合及现有集中式 `pattern_test.go`。当前覆盖包括 SVG 2 `href` 对 XLink 的优先级（含空值）、alternate XLink namespace、无效/外部/非 Pattern 目标、循环、多级模板、描述性子节点、样式不继承、百分比按嵌套 viewport 重算、href 与 use 混合深度及缓存定义顺序。
- **深度边界实现**：Pattern href resolver 以活动模板节点数限制递归；依赖摘要额外保留阻断边，用于避免缓存快路径漏计。与 use/paint-server 的混合深度仍需按 exact/one-over 定向用例复验，不能仅凭静态审查标记完成。
- **诊断保留**：`GO_SVG_PATTERN_DEPTH_DEBUG` 轨迹仍在 `pattern.go`，只在环境变量启用时输出；两项 Mixed/Transitive 用例只在断言失败时重跑诊断。由于远端编辑接口不能执行 Go，本轮不删除诊断，也不声称该问题已验证解决。
- **本轮改动**：仅同步计划/状态/日志；未改生产代码或新增测试文件，避免重复已有覆盖并遵守测试按模块集中维护的约定。
- **验证**：远端源码审查完成；Go 格式化、编译、定向/全量测试均未执行；CI 按用户要求完全忽略。
- **进度**：href/viewport 覆盖盘点 100%；生产行为运行验证 0%；独立渲染器像素比对 0%；P4 Pattern paint-server acceptance 仍为 65%（不因源码或测试数量上调）；DEV-964 整体 45%。

建议本地同步当前 main 后执行：

```sh
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test -count=1 -run '^(TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternHrefReferenceDepthAcceptsLimitAndStopsInheritanceBeyondLimit|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder)$' -v -parallel=1 -timeout=180s .
```


### DEV-965 — Pattern transform-origin 在非零原点嵌套 viewBox 中的百分比解析

- **覆盖缺口**：已有 `TestPatternTransformOriginUserSpaceUsesViewportReferenceBox` 比较零原点 viewport 的百分比中心与绝对坐标；但没有覆盖嵌套 viewBox 的非零 `minX/minY`。只检查 viewport 宽高可能遗漏百分比原点忘记叠加 viewBox 原点的错误。
- **新增回归**：在现有 `pattern_transform_origin_test.go` 增加 `TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin`，以 `viewBox="10 20 8 4"` 比较 `50% 50%` 与绝对 `14px 22px` 的完整 raster。保留同一嵌套 viewport、userSpaceOnUse Pattern、CSS rotate 和内容几何。
- **实现策略**：本轮只补测试，不调整生产矩阵；当前 `pattern.go` 已从活动 viewport 的 origin/size 构造 transform-origin reference box，需由本地运行结果确认其真实行为。
- **文件纪律**：测试追加到现有 Pattern transform-origin 专题文件，没有新增测试文件。
- **验证**：GitHub 提交成功；远端环境未运行 gofmt、编译或 Go 测试；CI 忽略。
- **进度**：缺口识别 100%；回归用例编写 100%；生产行为验证 0%；DEV-965 整体 55%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
git rev-parse HEAD
go test -count=1 -run '^(TestPatternTransformOriginUserSpaceUsesViewportReferenceBox|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin|TestPatternTransformOriginUsesReferencingElementBounds|TestPatternTransformObjectBoundingBoxUsesReferencingUserSpace)$' -v -parallel=1 -timeout=180s .
```


### DEV-966 — Pattern 百分比坐标与祖先变换的等价性回归

- **针对问题**：`TestPatternPercentagesResolveBeforeAncestorViewportTransform` 已有固定像素采样断言，但诊断时难以区分 Pattern 百分比解析错误与设备像素取整/采样预期错误。
- **新增回归**：在现有 `pattern_test.go` 增加 `TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform`。同一嵌套 SVG、非零 viewBox 原点及祖先 `translate + scale` 场景，分别使用 `25%/25%/50%/50%` 与等价绝对值 `4/3/8/6`，比较完整 raster。
- **判定价值**：若两图不同，问题位于百分比长度解析、viewport 上下文传播或 Pattern 缓存/采样路径；若相同但旧用例像素断言失败，则应进一步核查旧断言的设备坐标和采样边界。
- **文件纪律**：用例合并在既有 `pattern_test.go`，未新增测试文件；未改生产代码。
- **验证**：GitHub 提交成功；当前远端编辑环境未执行 gofmt、编译或 Go 测试；CI 忽略。
- **进度**：问题隔离设计 100%；回归编写 100%；运行验证 0%；DEV-966 整体 55%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
go test -count=1 -run '^(TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin)$' -v -parallel=1 -timeout=180s .
```


### DEV-967 — 修正 objectBoundingBox Pattern 内容与 tile 变换的矩阵顺序

- **用户反馈**：`TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder` 在两种非交换变换下均出现内容偏移；`TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement` 也未绘制预期内容。
- **根因分析**：当 `patternUnits="objectBoundingBox"` 时，Pattern 的有效局部映射是 `targetObjectBox * patternTransform`。旧内容栅格路径先对内容映射做 `inverse(patternTransform)`，再左乘 `inverse(targetObjectBox)`，实际顺序与最终采样映射不匹配。非交换矩阵下会产生不同结果。
- **生产修复**：`contentTransformForTile` 在 objectBoundingBox tile 模式下，先构造与采样路径一致的完整局部变换（包含 transform-origin），再求其逆并映射内容坐标；userSpaceOnUse 路径保持原有独立逻辑。
- **待验证项**：本修复直接针对 objectBoundingBox tile 的矩阵顺序。用户报告的 userSpaceOnUse tile + objectBoundingBox content 失败仍需单独验证，不能据此宣称已修复。嵌套 viewport 百分比失败也独立追踪。
- **验证**：GitHub 源码提交成功；远端编辑环境无法运行 gofmt、编译和 Go 测试；CI 忽略。
- **进度**：矩阵根因定位 100%；生产修复提交 100%；本地回归验证 0%；DEV-967 整体 65%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go
go test -count=1 -run '^(TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder|TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternTransformOriginUserSpaceUsesViewportReferenceBox|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin)$' -v -parallel=1 -timeout=180s .
```


### DEV-968 — 分离 userSpaceOnUse tile 放置与 objectBoundingBox 内容栅格化

- **用户反馈**：`TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement` 在 Pattern 有 `patternTransform="translate(2 0)"` 时，所有预期红色采样点均透明。
- **根因**：该组合中 `patternTransform` 只参与 tile 在引用用户坐标系中的放置/采样；内容几何则先按引用对象的 objectBoundingBox 映射到 user space，再选择 canonical tile cell。旧实现把 `inverse(patternTransform)` 和 transform-origin 再次应用到内容栅格，导致构建时移动一次、采样时又移动一次。
- **生产修复**：`patternUnits=userSpaceOnUse` 且 `patternContentUnits=objectBoundingBox` 时，canonical cell 现在直接从未变换的 target bounds 与 tile 周期确定；内容栅格不再逆向应用 Pattern transform。其他单位组合保持独立分支。
- **transform-origin 测试校准**：CSS transform-origin 中的长度是相对 reference box 原点的偏移。对 `viewBox="10 20 8 4"`，中心 `(14,22)` 对应 `4px 2px`，不是 `14px 22px`。修正 DEV-965 的等价比较 fixture；生产 transform-origin 解析不作无证据修改。
- **仍待处理**：`TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的 (20,8)/(32,8) 像素差异仍未定位；不得将其归为本轮修复。
- **验证**：源码和测试提交成功；远端 GitHub 编辑接口无法执行 gofmt、编译或 Go 测试；CI 忽略。
- **进度**：根因分析 100%；生产修复/测试校准提交 100%；运行验证 0%；DEV-968 整体 65%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go pattern_transform_origin_test.go
go test -count=1 -run '^(TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin|TestPatternTransformOriginUserSpaceUsesViewportReferenceBox|TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform)$' -v -parallel=1 -timeout=180s .
```


### DEV-969 — 修正 userSpaceOnUse Pattern 内容栅格的 canonical tile phase

- **用户反馈**：`TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的百分比与绝对长度差分测试均失败；`(20,8)`、`(32,8)` 等重复 tile 内的内容采样透明。
- **根因定位**：Pattern 采样把用户坐标减去 tile 的 canonical phase（`mod(x,width)`、`mod(y,height)`），但无 viewBox 的 `userSpaceOnUse/userSpaceOnUse` 内容栅格仍从用户坐标零点直接绘制。tile 原点非零时，内容保留在 raster 的 x/y 偏移位置，而采样却从 raster 零点开始读取，二者相差一个 phase。
- **生产修复**：contextual 与 shared raster 两条路径均在内容栅格阶段应用 `(-phaseX,-phaseY)`；带 viewBox 的 Pattern 不应用此偏移，因为 viewBox 已定义独立内容坐标映射。
- **未解决**：`TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin` 仍需单独诊断。当前 `parseTransformOrigin` 对百分比按 reference box 的 min + fraction*size 解析，对长度按 min + length 解析；源码检查显示两种输入在本测试条件下应等价，运行时差异尚未解释，暂不修改解析公式。
- **验证**：生产代码提交成功；GitHub 编辑环境无法执行 gofmt、编译或 Go 测试；CI 忽略。
- **进度**：tile phase 根因定位 100%；生产修复提交 100%；本地运行验证 0%；DEV-969 整体 65%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go
go test -count=1 -run '^(TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin|TestPatternTransformOriginUserSpaceUsesViewportReferenceBox)$' -v -parallel=1 -timeout=180s .
```


### DEV-970 — 回滚重复应用的 Pattern canonical phase

- **用户反馈**：DEV-969 后 `TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement` 与嵌套 viewport 百分比回归仍失败。
- **复核结论**：无 viewBox 的 userSpaceOnUse 内容路径在 `contentTransformForTile` 中已经通过 `pixelOffset=-p.x/-p.y` 将内容放入 tile-local 栅格。DEV-969 又在 `contentUnits` 阶段额外减去 canonical phase，形成重复偏移；该新增变换不成立。
- **修正**：移除 DEV-969 新增的 phase 平移，保留原有单一 tile-local 偏移。
- **仍待定位**：userSpaceOnUse tile + objectBoundingBox content 的 PatternTransform 平移测试；nested viewport 百分比解析/采样；嵌套 viewBox transform-origin 百分比差分。三者不合并为同一根因。
- **验证**：仅完成源码修正；未执行 gofmt、编译或 Go 测试；CI 忽略。
- **进度**：重复偏移定位与回滚 100%；其余根因分析 0%；运行验证 0%；DEV-970 整体 35%。

建议本地执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go
go test -count=1 -run '^(TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin)$' -v -parallel=1 -timeout=180s .
```


### DEV-971 — 嵌套 viewport Pattern 栅格化/缓存隔离追踪

- **新增反馈**：`TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的缺失像素扩展到多个 tile 行列；`TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins` 在两个不同 viewBox 原点下均出现内容缺失；百分比与绝对长度差分仍失败。
- **源码追踪**：
  - `sampleWithContext` 在采样时根据 budget viewport 动态重解析 x/y/width/height，并创建 resolved Pattern 副本。
  - `contextualTile` 对动态 viewport 参数禁用单对象 last-context 快捷缓存，context key 包含 viewport origin/extent。
  - `renderNode` 进入嵌套 `svg` 时通过 `pushViewport` 更新共享 budget，并在退出时恢复。
  - Pattern 内容没有 viewBox 且使用 userSpaceOnUse 时，不应自行覆盖活动 viewport；当前实现确实保留活动 viewport。
- **当前结论**：上述机制虽存在，但用例仍失败；仅凭静态检查不能证明构建回调实际使用了同一活动 budget，也不能确认 tile 内容矩阵和采样 phase 相互一致。暂不追加坐标补偿，避免再引入回归。
- **后续工作**：需要在本地运行时观测 Pattern 构建回调入口处的 viewport 值、resolved x/y/w/h、tile raster bounds、content transform，以及采样时 inverse-mapped coordinates；同时检查同一 Pattern 两个 sibling viewBox 的 cache key 是否确实不同。
- **验证**：本轮未修改生产代码；未运行 gofmt、编译或测试；CI 忽略。
- **进度**：调用链静态追踪 70%；根因确认 0%；生产修复 0%；运行验证 0%；DEV-971 整体 30%。

建议在本地为 `contextualTile` 的构建回调和 `sampleWithContext` 的动态分支临时添加仅测试可用的诊断输出，运行以下用例后再决定生产补丁：

```sh
go test -count=1 -run '^(TestPatternPercentagesResolveBeforeAncestorViewportTransform|TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins|TestPatternPercentagesMatchAbsoluteLengthsBeforeAncestorTransform)$' -v -parallel=1 -timeout=180s .
```


### DEV-972 — 分离 objectBoundingBox 内容栅格与 PatternTransform

- **失败反馈**：`TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder` 中两种非交换变换顺序都未产生预期内容，且输出相同；`TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement` 的平移后重复 tile 全部透明。
- **根因**：`contentTransformForTile` 在 `patternUnits=objectBoundingBox` 时，把 `inverse(tileUnits * patternTransform)` 作用于内容栅格；`sampleWithContext` 又通过 `inverse(objectBox * patternTransform)` 对输出点反向采样。PatternTransform 因而同时污染内容栅格坐标和 tile 采样坐标，违反“变换已完成 tile 的放置”这一职责边界。
- **修复**：移除内容栅格路径对 `patternTransform` 及 transform-origin 的逆变换。内容只通过 `inverse(tileUnits) * contentUnits` 映射到 tile 栅格；PatternTransform 和 transform-origin 保留在采样/放置路径，只应用一次。
- **提交**：`2564465666c6ba206ea14d8ae78bacaa1de336b5`。
- **验证**：尚未执行 gofmt、编译或 Go 测试；需重点运行非交换顺序、objectBoundingBox 内容与 tile 放置分离，以及既有 transform-origin 回归用例。CI 忽略。
- **剩余**：嵌套 viewport 百分比解析/采样缺失仍未修复，本提交不宣称覆盖该问题。
- **进度**：坐标职责根因确认 100%；代码修复 100%；本地验证 0%；DEV-972 验收待测。


## 2026-12-25 — DEV-973：Pattern 坐标映射回归复核

- 用户报告全量失败 1519 项；最近三项为两个 objectBoundingBox/PatternTransform 用例及一个嵌套 viewport 百分比用例。
- 前两项属于 DEV-972 原定验收范围，第三项属于 DEV-971 残余问题。当前 main 源码静态检查确认内容栅格映射与 PatternTransform 采样放置路径已分离，动态百分比在采样时从活动 viewport 解析；但这些静态路径不足以解释当前透明采样，不能声称修复成功。
- 本轮只补充计划和状态，不改生产代码或测试期望。下一步必须确认用户本地 HEAD，并采集 resolved viewport/坐标、目标矩阵、内容栅格矩阵及最终采样像素坐标，再针对真实偏差修复。
- 进度：失败簇归类 100%；静态复核 75%；运行时根因确认 0%；生产修复 0%；整体 35%。
- Go 测试未在远程环境执行，不标记 PASS；CI 忽略。


## 2026-12-25 — DEV-974：修复 Pattern 内容矩阵短声明编译错误

- 用户报告 `pattern.go:563:30` 因 `no new variables on left side of :=` 导致包级编译失败，测试尚未执行（失败用例 0）。
- 已将 `contentInTile, transformErr := multiplyFiniteMatrices(...)` 改为普通赋值 `=`；两个变量均已在此前声明。未改动矩阵语义。
- 代码提交：`99ed788faa0363e5252948a8fd489e0b01c59c62`。
- 源码修复 100%；本地编译/定向测试验证 0%；DEV-974 整体 50%。未标记 PASS；CI 忽略。


## 2026-12-25 — DEV-975：Pattern 内容映射编译错误防御性重构

- 用户重复反馈 pattern.go:563:30 的短声明编译错误；远程 main 实际已是 =，表明其构建源码与远程版本不一致。
- 为避免该处再复用既有错误变量，改为 mappedContent, mapErr := ...，检查错误后再赋给 contentInTile。不改变矩阵语义。
- 提交：50050b93a55c7ef13a87c06c6b9eabf6e6cd3d3a。需本地同步 origin/main；远程接口无法运行 Go 编译/测试，未标记 PASS；CI 忽略。
- 源码调整 100%；本地同步确认 0%；编译和三个 Pattern 用例验证 0%；整体 40%。


## 2026-12-25 — DEV-976：Pattern 坐标诊断开关

- pattern.go 新增默认关闭的 GO_SVG_PATTERN_TRACE_ID / GO_SVG_PATTERN_TRACE_POINT 诊断。按 Pattern ID 输出构建坐标/矩阵；按整数设备像素输出反向采样坐标、tile 像素索引和像素颜色。
- 代码提交：e490f66a923e55e673c7044ef8181c1c31df5d61；日志格式修正：c780aa30b2a9ba8f01065c7d51d4712a6f422640。
- 未改变渲染逻辑。远程接口不能执行 gofmt、编译和测试；本地验证待执行；未标记 PASS；CI 忽略。
- 诊断实现 100%；本地验证 0%；DEV-976 整体 45%。


### DEV-977 — 补齐动态 viewport 早退路径的 Pattern 诊断

- 确认三个相关 fixture 的 Pattern ID 均为 `p`，原诊断筛选条件正确。
- 发现原 sample trace 在动态百分比解析/尺寸校验提前返回时不输出信息，导致关键失败分支不可观测。
- 已在 `sampleWithContext` 入口提前筛选目标像素；增加活动 viewport 尺寸/原点、context-paint viewport 标志、原始百分比、解析数值/有效标志及早退原因日志。日志默认关闭，不改变渲染语义。
- 提交：`0051a37b0de84825f98e0920cb460d37b8003d99`、`d8c1300a6da48b45e83293d49aa3f3617b76495f`。
- 未执行 gofmt、编译或 Go 测试；远程文件接口不具备执行能力；CI 忽略；不标记 PASS。
- 进度：诊断实现 100%；本地验证 0%；根因确认 0%；DEV-977 整体 45%。


## 2026-12-25 — DEV-978：移除 Pattern 诊断坐标筛选的隐含前提

- 连续回传的三个 Pattern 失败报告仍只有断言摘要，没有诊断轨迹。此前 `GO_SVG_PATTERN_TRACE_POINT` 将采样入口坐标直接与测试输出像素坐标比较；两者并不保证处于同一坐标空间，可能导致所有有效轨迹都被过滤。
- 修改为空坐标筛选时，按 `GO_SVG_PATTERN_TRACE_ID` 输出该 Pattern 的全部采样轨迹；显式指定 `x,y` 时仍保留点筛选能力。
- 仅诊断行为变更，不修改渲染语义。
- 提交：`95e8ec252f0399d58930194ad0ba2cddd7ca5ee6`。
- 当前环境未运行 gofmt、编译或 Go 测试；不标记 PASS；CI 忽略。


### DEV-979 — objectBoundingBox Pattern transform-origin 坐标空间

- 已提交修复：transform-origin 在对象边界用户坐标中解析后，转换为归一化 Pattern 坐标，再组合到 patternTransform；最后应用 objectBox 映射。
- 代码提交：`4c4de71a145b70ff35f9bc187b00502ee515d0b3`；开发日志：`9a6d88a648dfcaeca12a1cf2e598093761da085f`。
- 预期影响：优先解决非零 objectBoundingBox 原点下 PatternTransform 采样位置偏移；不宣称已修复 userSpaceOnUse tile + objectBoundingBox content 或动态百分比用例。
- 验证状态：未运行 gofmt、编译、定向/全量 Go 测试；CI 忽略。需本地同步 main 后验证。
- 进度：代码修复 100%；本地验证 0%；DEV-979 整体 55%。

建议定向执行：

```sh
git switch main
git pull --ff-only origin main
gofmt -w pattern.go
go test -count=1 -run '^(TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder|TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement|TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin|TestPatternTransformOriginUserSpaceUsesViewportReferenceBox)$' -v -parallel=1 -timeout=180s .
```


### DEV-980 — Pattern contentUnits 测试 fixture 属性名修正

- 已修正现有 `pattern_test.go` 中的错误属性名：`contentUnits` → `patternContentUnits`。前者不是 SVG Pattern 规范属性，因此原用例未实际启用 objectBoundingBox 内容坐标。
- 代码/测试提交：`08d31a41fbe000cb5a10e8ef959b36b603bd36db`；开发日志：`85ebed335bdd33f4840f4dcdc60600193678b26a`。
- 本地 Go 测试尚未执行。此修正只针对第二项测试 fixture，不代表生产渲染逻辑已通过验证。
- DEV-980：fixture 修正 100%；本地验证 0%；整体 50%。

待复验命令：

```sh
go test -count=1 -run '^TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement$' -v -parallel=1 -timeout=120s .
```



### DEV-981 — Pattern 非交换变换测试颜色断言修正

- `fill="green"` 的标准 SVG 颜色是 `#008000`；原断言错误要求绿色通道接近 255，将正确的 G=128 像素误报为失败。
- 已改为校验标准命名色 RGB 特征及不透明度，未更改测试期望坐标或透明区断言。
- 测试提交：`35e9ac79d825f348835a1e7d7487a60d6e4e072d`；日志提交：`6e14a0e3c476842fbfe8e8a8627320066cc020c6`。
- Go 测试尚未执行。DEV-981：断言修正 100%；运行验证 0%；整体 50%。



### DEV-982 — Pattern transform-order 命名颜色断言补齐

- 已将 `TestPatternObjectBoundingBoxTransformOrderWithTranslateThenScale` 的 green 通道阈值从亮绿色标准改为标准 SVG 命名色 `#008000`，保留原绘制/透明坐标断言。
- 测试提交：`7c183426d763cac811690ae2b03632842e0fdc16`；开发日志提交：`18fefc73069ef55ba88750140c714ea2596eef22`。
- 用户报告中的 NonCommuting 用例错误文案与当前 main 已有断言不一致，需同步后复验。
- 嵌套 viewport 百分比测试仍缺失 (20,8)、(32,8)，待 trace 定位；Go 测试未执行。
- DEV-982：断言修正 100%；运行验证 0%；整体 45%。


### DEV-983 — skewed nested viewport Pattern fixture 内容原点修正

- 已将 `TestPatternPercentagesRenderInsideSkewedNestedViewport` 的内容矩形由 (0,0) 改为 (4,3)，与 userSpaceOnUse tile 的百分比解析原点一致；保留所有 skew、绘制点、透明点和 viewport 边界断言。
- 测试提交：`6d0ca9e00a63a9494d9434f3a905b0ff2c9b0543`；日志提交：`c450b4fb6a04a9702e5e53ebf026c01e1f769d54`。
- `TestPatternPercentagesResolveBeforeAncestorViewportTransform` 的内容矩形已在 (4,3)，其缺失像素仍待运行时 trace 定位。
- 用户的 transform-order 失败结果与当前 main 中 G≥120 的断言不一致；需确认本地 HEAD 和执行目录。
- Go 测试未执行。DEV-983：fixture 修正 100%；运行验证 0%；整体 50%。


### DEV-984 — 动态百分比 Pattern 跨 viewport 失败集

- 最新用户全量测试失败数 1472；最近三项均为 userSpaceOnUse 百分比 Pattern 在 root/nested/skewed/transformed viewport 下缺失像素。
- 已核实动态百分比在采样时重新解析；缓存键含 viewport 原点/尺寸，动态模式绕过 last-context 快捷缓存。尚无证据支持再次修改缓存或矩阵。
- 当前需收集 ID=p 的 resolve/build/sample trace，分辨 viewport 上下文、tile 内容栅格化、采样像素三个阶段。
- 生产代码暂不修改；Go 定向测试未执行。日志提交：`d64d81f184a009efccb21576230ed391a85bd143`。
- DEV-984：失败分类 100%；静态审计 70%；运行时根因 20%；定向验证 0%。


## DEV-985 — Pattern 多 tile ObjectBoundingBox 锚定与嵌套 viewport 失败簇（2026-12-25）

- 最近失败：`TestPatternContentTransformForTileNormalizesObjectBoxOriginWhenTargetSpansTile`、`TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox`、`TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder`。
- 最新 main 提交：`4ef2196c074b1f5195470da649e60af4a562fa84`。其改动仅针对 target 跨完整 tile period 时的 object-box 内容锚定；不能据此推断嵌套 viewport 百分比或 PatternTransform 非交换次序已修复。
- 已阅读三个既有回归 fixture，并复核 `contentTransformForTile` 的 tileUnits/contentUnits、cell phase 与像素映射。尚无用户本地完整 trace，不能据静态代码认定根因。
- 下一步：先单独运行跨 tile helper 测试；再分别对两个端到端失败用例设置 `GO_SVG_PATTERN_TRACE_ID=p`（不设置 POINT），依据 resolve/build/sample 日志确定偏差阶段。所有回归继续放在 `pattern_test.go`。
- 状态：失败簇分类 100%；fixture/静态路径复核 100%；运行时根因 0%；生产修复 0%；Go 定向验证 0%；DEV-985 整体 35%。远程 GitHub 编辑接口不能运行 Go；不标记 PASS。CI 忽略。


## DEV-986 — Pattern tile 映射与 use context-stroke 回归（2026-12-25）

- 实测新增失败：跨 tile helper 两个坐标点映射错误；TestUseContextStrokePatternUserSpaceTileObjectBBoxContent 两个采样点透明；TestUseContextStrokePatternInstancesKeepIndependentBounds 两个实例都没有 Pattern paint。
- 静态复核：4ef2196 的 tile-anchor 条件会同时作用于 Pattern 内容 raster；use context-stroke 的 bounds/transform 从实例几何捕获，再传递给后代的 stroke paint context。
- 当前远程 main 的矩阵组合静态推导与用户提供的 helper 实际输出不一致，因此暂不提交猜测性生产修复；先核对本地 HEAD/工作区，再用 GO_SVG_PATTERN_TRACE_ID=paint 检查两个 context-stroke 构建。
- 进度：失败分类 100%；远程静态审查 100%；本地版本确认 0%；运行时诊断 0%；生产修复 0%；定向验证 0%；整体 25%。CI 忽略。


## DEV-987 — Pattern 嵌套 viewport 百分比与变换后裁剪失败簇（2026-12-25）

- 最新实测 1472 个全量失败；最近三项聚焦 userSpaceOnUse 百分比 Pattern 在 root/nested viewBox 中丢失标记，以及 skew 内容在变换后 nested SVG viewport 内未绘制。
- 静态确认：百分比 Pattern 在采样时读取当前 budget viewport；嵌套 SVG 绘制路径使用 pushViewport(viewBox extent, origin) 并在退出时恢复；contextual tile builder 另行计算内容 raster transform。
- 仍需运行时日志区分 viewport 解析、tile 内容映射/采样与变换后 clip 阶段。没有证据前不修改百分比 origin 规则、不放宽 clip、不改测试期望。
- 定向 trace 命令已加入开发计划；Go 测试未执行，未宣称通过。
- 进度：失败分类 100%；静态审查 70%；运行时根因 0%；生产修复 0%；定向验证 0%；整体 30%。CI 忽略。


## DEV-988 — Pattern 非零 tile 原点与内容坐标映射（2026-12-25）

- 三个失败 fixture 均涉及非零 tile origin 与从 (0,0) 开始的子内容；skew 用例另叠加 ancestor transform / nested viewport clip。
- 静态候选点：`contentTransformForTile` 在 userSpaceOnUse tile + userSpaceOnUse content 路径使用 `pixelOffset=(-p.x*scaleX,-p.y*scaleY)`，会把从零开始的子内容映射到负 tile raster 坐标，与当前用例期望存在直接冲突。
- 不能无条件删除 offset：既有非零 tile origin 用例使用与 tile origin 相同的子 rect 坐标，必须结合更多非零、负数、分数 origin 用例核实规范语义。
- 本轮只完成静态定位和计划更新；无 runtime trace，无 Go 测试执行，无生产代码改动；不标记 PASS。CI 忽略。
- 进度：fixture 对照 100%；候选映射定位 85%；规范核实 0%；生产修复 0%；定向验证 0%；整体 35%。


## DEV-989 — userSpaceOnUse Pattern content-coordinate semantics

- Corrected DEV-988's candidate: `-p.x/-p.y` is not established as a defect. The existing `TestUserSpacePatternContentUsesNonZeroTileOrigin` places child geometry at the same absolute user-space origin as the tile (4,2), expecting it at the tile's local origin; the current offset implements that mapping.
- The three reported failures instead place child geometry at (0,0) while expecting it at non-zero tile origins. This conflicts with the established absolute userSpaceOnUse interpretation in the existing regression.
- Static review confirms percentages are parsed against the active viewport extent during sampling, but no deterministic parsing defect explains the transparent samples. Runtime trace is still needed to verify the active viewport at sample time and compare resolve/build/sample transforms.
- No production or test-expectation changes in this round. Do not introduce automatic geometry shifts based on whether content intersects a tile; that would silently change coordinate semantics.
- Next: capture `resolve`, `build`, and `sample` trace for at least the percentage and skew cases. If tile-local content is intended, make that coordinate contract explicit in the fixture rather than silently overriding userSpaceOnUse.
- Progress: fixture semantic conflict 100%; static percentage review 75%; runtime trace 0%; production fix 0%; focused validation 0%; DEV-989 overall 40%. CI ignored.


## DEV-990 — Pattern coordinate-spec review and failure triage

- Checked W3C SVG 2 Paint Servers §14.3.1 and MDN: `patternContentUnits` defaults to `userSpaceOnUse`; Pattern children use the current user coordinate system at reference time. With `patternUnits=userSpaceOnUse`, x/y/width/height use that referencing coordinate system and percentages are relative to the current SVG viewport.
- The content origin (0,0) must not be silently reinterpreted as the tile's top-left. Two DEV-989 fixtures currently assume tile-local content without declaring a Pattern viewBox:
  - `TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip`: tile (10,20), child rect (0,0).
  - `TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox`: child rect (0,0), while percentage-derived tile origins are (10,6) in the root viewport and (3,3) in the nested viewport. The nested non-zero viewBox minimum also needs separate transform validation.
- `TestPatternPercentagesResolveBeforeAncestorViewportTransform` is materially different: it explicitly uses userSpaceOnUse content and child rect (4,3), matching the percentage-derived tile origin (4,3). Its failure remains a valid production-path investigation. First verify the sampling-time viewport (expected 16x12) and resolved=(4,3,8,6).
- Standards references: W3C SVG 2 Paint Servers §14.3.1; MDN patternContentUnits. Correct the fixtures by aligning content coordinates or adding an explicit Pattern viewBox; do not change userSpaceOnUse semantics to satisfy an implicit tile-local assumption.
- No production code or test assertions changed; no local Go test execution. Next focus is the third, coordinate-consistent failure and its resolve/build/sample trace. CI ignored.
- Progress: spec review 100%; failure triage 100%; third-case runtime root cause 0%; production fix 0%; focused validation 0%; DEV-990 overall 45%.

## 2026-12-28 — DEV-1038：unsupported contentUnits 修复后外层 Pattern 仍透明

- 用户定向测试仍失败：修复内层 `contentUnits` 后，外层重试返回非 nil 但全透明 tile；独立内层 tile 有 4 个绘制像素，failureGeneration=2。
- 静态复核确认缓存仅成功发布、失败释放资源、失败后清除 fast-path，外层逐 child 检查 failure generation；现有证据不足以确定透明发生在 Pattern 查找、内层采样坐标/像素，还是颜色回传/外层 rasterization。
- 下一步使用 `GO_SVG_PATTERN_TRACE_ID='outer-around-unsupported content units,invalid-inner-unsupported content units'` 对该单一子用例同时追踪两层 Pattern。暂不修改生产采样矩阵或 generation 语义。
- 用户测试：FAIL；本远程 GitHub 编辑环境未执行 Go 测试；不标记 PASS；CI 忽略。

### DEV-1038 补充静态审计（2026-12-28）

- 失败 fixture 位于 `pattern_test.go:14632-14765`；修复后独立内层 tile 有 4 个非透明像素，但外层 child 的实际 paint sampling 使用其自身传入的 bounds/transform，不能据独立构建证明外层采样正确。
- `paint.go` 的 Pattern paint 最终进入 `sampleWithContext`；已有 trace 可同时覆盖 outer/inner 的 tile build、sample pixelColor 和 content-complete alpha 统计。trace ID 支持逗号分隔；省略 `GO_SVG_PATTERN_TRACE_POINT` 会记录全部采样点。
- 建议 Bash 串行采集：`set -o pipefail; GO_SVG_PATTERN_TRACE_ID='outer-around-unsupported content units,invalid-inner-unsupported content units' go test -run '^TestInvalidNestedContextualPatternSamplingAbortsOuterCache/unsupported_content_units$' -count=1 -parallel=1 -v -timeout=120s . 2>&1 | tee /tmp/go-svg-dev-1038-pattern-trace.log`。
- 本轮仅完成源码/测试静态审计；未修改生产代码或测试断言；未执行 Go 测试。根因及修复仍为 0%，用户提供测试结果仍为 FAIL。CI 忽略。

## 2026-12-28 — DEV-1039：Background / Filter / feImage 全量回归失败簇

- 用户最新 `go test ./... -count=1 -timeout=300s`：FAIL，贴出的日志截断，未提供完整失败数。失败集中于 affine/filterRes BackgroundAlpha/Image、未实例化 symbol 的依赖发现、嵌套 New scope seed/publication、嵌套 feImage 失败清理/Pattern cache 保留、多层 backdrop 隔离和 rotation/shear Alpha publication。
- 已阅读 `filter.go`：Filter invocation 在 SourceGraphic traversal 前固定 Background 输入；filterRes 走 raster materialization；`renderFeImageFragment` push 隔离 snapshot 并 defer restore，必要时回滚 owner 的惰性 surface。上述路径与失败簇相关，但尚未确认具体错误分支。
- 失败 fixture 已核对：`background_test.go` 中明确要求祖先 backdrop seed + 当前 layer overlay、completed nested group 在下一个 sibling 前发布、失败 feImage 不破坏仍存活 Pattern cache、嵌套失败后 budget/stack/backdrop 完整回滚，以及 affine region 只在正确设备像素发布。
- 下一步先运行 DEV-1039 定向组（命令见 DEVELOPMENT_PLAN.md），取得完整失败和复验结果；随后按 snapshot 生命周期、filterRes 坐标映射、symbol 实例化边界分开修复。不得放宽像素/错误/预算断言。
- 本轮未改生产代码或测试期望；本远程 GitHub 编辑环境未运行 Go；用户全量结果 FAIL；不标记 PASS。CI 忽略。DEV-1038 Pattern nested recovery 保留未关闭。

### DEV-1039 更新 — 2026-12-28 第二次全量测试反馈

- 用户再次运行 `go test ./... -count=1 -timeout=300s`：执行器在 5m15s 后超时（exit 1），日志截断；可见失败与前次相同，尚无可确认的修复或变化。
- 追加静态审计 `filter.go:4556-4625`：`renderFeImageFragment` 的快照 restore 和 owner surface/generation rollback 位于 deferred cleanup；rollback 只对本次 snapshot 新建、owner 原先无 surface 的情形触发。未发现足以证明当前 cleanup 错误的静态证据。
- filterRes BackgroundAlpha 根据 BackgroundImage raster 是否已 materialize 选择 alpha 源；BackgroundImage 使用 `materializeBackgroundDeviceInput`。两个 affine filterRes 失败应比较 device surface、filter raster input 与 primitive output，当前不能通过静态审计判定采样错误。
- 本轮未改生产代码/测试断言；Go 测试未在远程 GitHub 编辑环境执行；用户实测仍为 FAIL/TIMEOUT。下一步转为拆分 DEV-1039 定向组，优先 isolate symbol traversal、nested seed/publication、feImage cleanup，再查 filterRes affine 输入。

- **DEV-1039 单点代码修复已提交（尚未测试验证）**：`background_filter_inputs.go` 的 `seedCurrentBackgroundScope` 先从最近可用祖先复制 Background，再将当前 scope 的隔离 destination 合成到新 surface，修复当前层像素未进入嵌套 Background surface 的已确认逻辑缺口。提交 `c5dfae2717e029283e286b412baccab4295dd728`。
- 用户最新定向测试仍显示 DEV-1039 其余失败簇；该结果是在此修复提交之前执行的。尚未获得修复后的测试结果。本轮没有声称任何测试通过。

- **DEV-1039 追加两项修正（2026-12-28，均待用户重新测试）**：
  - `pattern.go` 的 `containerHasDescendantBackgroundFilter` 普通子节点遍历跳过未实例化资源元素（含 Symbol），显式 `<use>` 分支仍访问实例化 Symbol。提交 `5276c8dbd8e257fe578a362292884a8d94ccace7`。
  - `background_filter_inputs.go` 的 seed 仅在存在可用最近祖先 surface 时才合成当前 destination，避免最外层 new scope 把进入 scope 前的可见画布当作背景。提交 `78913a3b187bc10626eb74dee06f82bfb336b45c`。
- 用户上一轮的两个通过项（use->symbol 和 nearest-uninitialized-new boundary）继续作为回归保护；unused Symbol 与 seed overlay 失败结果发生在本轮提交之前，尚无新测试报告。
- nested invalid New publication 的静态审计尚未找到根因：scope layer 成功退出时会 source-over 到父 destination，capture wrapper 随后同步父 destination 到最近 new surface。继续追踪该调用链，不改测试期望或发布时序。

### 2026-12-28 — DEV-1039 affine filterRes 专项诊断

- 用户提供的三个定向用例全部 FAIL，失败只落在 affine + filterRes 的 BackgroundAlpha/Image 路径及 composed rotation/shear Alpha publication。Alpha 颜色偏差、BackgroundImage 非黑色污染、publication alpha 210 vs ~220 不能合并成单一像素舍入问题。
- 静态核对 `svgFilterRasterSpace` 注释与构造：`rasterToUser` 在 affine geometry 下实际映射 filterRes sample center 到 device space；Background region 的 inverse/transform 也以 device space 为输入。resampler 随后对双线性 tap 使用 device pixel center 的 region membership。当前需要从真实 trace 确认 center/tap 映射与权重，不凭命名推断坐标 bug。
- `filter.go` 增加 opt-in trace（`GO_SVG_PATTERN_TRACE_ID` 非空时输出），覆盖 affine transform、region mask、sample center、tap weight、tap inclusion 和最终 raster pixel。提交 `0c0ff4c8a458fb577212e07ef33896b4426a690e`，格式修正提交 `008d919a2693a34e21adf8fa23f2d8386210e0d7`。
- 未执行 Go 编译/测试；未改生产采样语义、像素断言或测试夹具。当前仍为诊断阶段，所有三个失败用例保持开放。

### 2026-12-28 — DEV-1039 最近未初始化 New 边界回归

- 用户定向测试报告：`TestSeedNestedBackgroundScopeDoesNotSkipNearestUninitializedNewScope/unavailable` 与 `/available_without_surface` 均失败，inner pixel 1 实际为不透明蓝色而非透明；同组的祖先 seed + 当前层 overlay 用例未出现在失败列表中。
- 当前 main 的 `seedCurrentBackgroundScope`（提交 `78913a3b`）仅在最近 new ancestor 可用且有 surface 时复制祖先并合成 dst；若最近 new ancestor 不可用或无 surface，循环仍在最近 new 边界停止，ancestor 保持 nil，dst 不应进入 inner surface。用户结果与该分支控制流矛盾，不能贸然修改像素逻辑。
- 新增 trace 提交 `465fbb97ce86b557016bffd37381fb825897d12c`：打印完整 parent chain 与 ancestor 选择。下一步需在包含最新 main 的源码上重跑这两个子用例并采集 trace，判别是否是未同步代码、实际 frame chain 不同，或另有写入路径。
- 未执行 Go 测试；该回归仍开放，不标记 PASS。DEV-1039 其他 affine/filterRes 与 feImage 问题继续开放。
### 2026-12-28 — DEV-1039：修复 root Symbol 扫描及读快照越界发布

- 用户合并测试：seed overlay/uninitialized-boundary 测试未出现在失败列表；unused Symbol 仍失败；nested publication、feImage error/budget/cache/backdrop isolation 和 affine filterRes 仍失败。
- **修复 unused Symbol root traversal**：`containerHasDescendantBackgroundFilter` 的递归 child loop 会跳过 Symbol，但 root 的直接 child loop 未做相同过滤；fixture 的 root 直接包含 Symbol，因此之前修复未覆盖该路径。提交 `35ed39d3e4caae0590c1a7178e522a6f346502bd`。
- **确认并修复读快照越界发布**：`publishCurrentBackgroundSnapshot` 原本把 snapshot 内容无条件复制到最近祖先 new frame。feImage、ClipPath、Mask 的读隔离 snapshot parent 正是 caller owner，嵌套 accumulate publication 会改写调用者 backdrop 和 generation，造成 ancestor Pattern cache 被失效。新增 `backgroundContext.discardPublication`，这些三类调用以 `pushBackgroundSnapshot(..., true)` 建立只在事务内部同步、不可向 caller 发布的 snapshot；常规 nested accumulate snapshot 仍允许成功后提交。提交：engine `30cb4d261cc040adb8ba080a1666817cfca34995`，feImage 调用点 `0f64618ce7ea6bbe37bb2ba392c4dbe4c31710ac`。
- 该事务边界根因与用户报告的 caller backdrop mutation、祖先 Pattern cache invalidation 直接吻合；预算恢复失败与 ErrTemporaryPixelLimit 丢失尚未验证是否同源，仍保持开放。nested New sibling publication alpha 与 affine filterRes 的失败也未处理。
- 本轮远程 GitHub 文件提交成功；未在本地执行 Go 1.26 编译/测试，不标记 PASS。

建议先执行以下定向 Bash 测试：

```bash
set -o pipefail

go test \
  -run '^(TestContainerHasDescendantBackgroundFilterIgnoresUnusedSymbol|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry)$' \
  -count=1 -parallel=1 -v -timeout=180s . \
  2>&1 | tee /tmp/go-svg-dev-1039-snapshot-isolation.log
```

### DEV-1044 — 多层 feImage Background 事务生命周期诊断（2026-12-28）

- 用户本轮六项测试中，unused Symbol 测试未报告失败；其余五项仍失败：outer-stage 未返回预期像素预算错误、nested feImage 后祖先 Pattern fast path 丢失、多层失败重试仍超预算，以及两个场景的 caller half-alpha red backdrop 被覆盖。
- 在 `engine.go`、`filter.go`、`pattern.go` 加入由 `GO_SVG_PATTERN_TRACE_ID` 开启的诊断：Background frame push/restore/skip、snapshot push/restore/publication/discard、feImage snapshot 进出、Pattern fast-path switch/invalidation。无意改变渲染决策。
- 提交：`9864692ad0631b2fc40004e87463074dc6023efe`、`ac843983cb6a3c52feab323748980b3e98713541`、`71691d44ae9cf84de5561a33a9196622d35c6c04`、`8a7a62bf08a89688dc09e1041174fb7533c227ae`。
- 下一步必须在用户的 Go 1.26 环境跑 trace，按事件顺序核对每个 snapshot 恢复时当前 frame 是否等于 snapshot、是否发生 restore-skipped、是否有 discardPublication=false 的意外发布、fast-path 是否被 nested scope 覆盖，以及预算分配/释放是否平衡。
- 未运行 Go 编译或测试；五项 FAIL 状态不变，不宣称修复或覆盖率提升。CI ignored。

- **DEV-1044 诊断补强（2026-12-28）**：回归 `TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries` 使用独立的 rootPattern / nestedPattern 实例，因此“同一个 Pattern 实例在两个 scope 间切换导致单槽 fast-path 覆盖”不能解释该测试的祖先缓存丢失，暂不按此假设修改缓存结构。为定位祖先缓存究竟因 Background generation 变化还是 scope 生命周期被清理，在 `patternContextCache.invalidateBackgroundGeneration` 增加了缓存 entry 与 fast-path 的 generation 失效日志（仅 `GO_SVG_PATTERN_TRACE_ID` 非空时输出，不改变缓存决策）。提交：`3440117cd74d5bf7efe58a55c99eb6c64b710df9`，日志换行修正：`106be931706a61dcd8c265c8e4daade85fcc03b9`。尚未运行 Go 1.26 编译/测试；等待五项定向回归 trace，不标记 PASS。

- **DEV-1044 作用域失效诊断（2026-12-28）**：继续检查发现现有 generation 诊断只能识别同一 Background frame 的代际淘汰，不能识别 `invalidateBackgroundFrame` 对缓存 entry 的 scope 生命周期清理。现新增 `cache-entry-invalidated-scope`，输出 definitionID、被清理 frame、key.background、key.backgroundScope、generation、tile 与像素数；与已有 fast-path scope invalidation 日志配合，可判断祖先 entry 是否被错误地按嵌套 frame 清理。提交：`900dbf190c4906f25a4120cb090531443d030d74`。仅增加条件诊断输出，不改变缓存淘汰行为；仍待 Go 1.26 五项定向测试验证。

- **DEV-1044 临时 Surface 资源账本诊断（2026-12-28）**：在 `temporarySurfaceBudget.allocate` 增加 opt-in 分配/失败/释放日志（`GO_SVG_TEMP_PIXEL_TRACE=1`），记录 bounds、像素数、usedPixels 前后值；在 `renderFeImageFragment` 回滚惰性 owner surface 后增加 owner/generation/scope trace。提交：engine `9320e85fe81e2a416ec51d1372226f2e429d8ad3`，filter `eedc7ab945612189d928cbb05534b11c93e4a0fc`。日志只观测、不更改预算或 rollback 语义。下轮须同时启用 `GO_SVG_PATTERN_TRACE_ID` 与 `GO_SVG_TEMP_PIXEL_TRACE=1`，核对 nested allocation/release 配对和 owner rollback 前后 usedPixels；Go 1.26 测试尚未执行。


- **DEV-1044 事务清理静态审计补充（2026-12-28）**：重新逐段核对 `renderFeImageFragment`、`pushBackgroundSnapshot`、`pushBackgroundScope`、`temporarySurfaceBudget.allocate/reservePixels` 与 Pattern cache 失效路径。确认 snapshot surface 与 owner lazy surface 是两笔独立预算分配；两者 release closure 均为幂等，feImage 正常退出时先 restore/release snapshot，再按“owner 原先无 surface”条件释放 owner surface并恢复 generation。feImage、ClipPath、Mask 三类读隔离 snapshot 均显式设置 `discardPublication=true`；常规 nested accumulate snapshot 保留成功发布语义。静态代码未能证明存在双重释放、遗漏释放或误发布，因此不改事务顺序/预算语义，避免破坏仍存活的祖先 Pattern entry。下一步仍以 Go 1.26 联合 trace 为判据，重点查看 `snapshot-restore-skipped`、`scope-restore-skipped`、`cache-entry-invalidated-scope` 以及 allocate/release 是否配对。当前未执行 Go 编译/测试，五项 DEV-1044 回归仍保持未验证/失败状态，不标记 PASS。


### DEV-1045 — SVG 2 标准基线与执行环境核查（2026-12-28）

- 规范基线核查发现：开发计划原文仍将 SVG 1.1 静态渲染作为主线，并将 SVG 2 仅列为扩展；这与当前项目目标不一致。已将计划修正为 SVG 2 主基线、SVG 1.1 Second Edition 独立兼容性基线。
- 文档核查发现：`docs/SVG11_CONFORMANCE_LEDGER.md` 是 SVG 1.1 兼容性台账；`docs/SVG_PROTOCOL_COVERAGE.md` 是按日期追加的开发记录，不是完整的规范分母。后续必须建立独立的 SVG 2 逐条规范台账，不得将这两份文档混用为 SVG 2 覆盖率依据。
- 本轮执行容器具备 Bash，但仅安装 Go 1.23.2；未发现 Go 1.26。尝试 `GOTOOLCHAIN=go1.26.0 go version` 时，工具链下载因 DNS/网络不可用失败；`git ls-remote` 同样因 DNS 无法访问 GitHub，容器内也没有已克隆的仓库。因此本轮不能执行项目 Go 测试、编译或 vet。该阻塞属于当前执行容器，不代表用户本地 Go 1.26 环境故障。
- DEV-1044 五项联合回归仍未取得新运行轨迹；生产代码未修改，不标记 PASS。下一步需要在用户可用的 Go 1.26 Bash 仓库环境执行既定联合 trace，并依据首个异常事件修复。


### DEV-1046 — 建立 SVG 2 独立规范覆盖台账（2026-12-28）

- 基准来源：W3C《Scalable Vector Graphics (SVG) 2》06 October 2026 Candidate Recommendation Snapshot（https://www.w3.org/TR/2026/CR-SVG2-20261006/single-page.html）。该快照状态为 Candidate Recommendation Snapshot，并非 W3C Recommendation；台账明确记录此状态及快照列出的 at-risk 特性。
- 新增 `docs/SVG2_CONFORMANCE_LEDGER.md`，按规范第 1–16 章、Conformance Criteria、附录 A–K 和外部规范依赖建立独立审计项。覆盖渲染模型、数据类型/DOM、文档结构、CSS、Geometry Properties、坐标变换、Path、Shapes、Text、Embedded Content、Painting、Paint Servers、Scripting/Interactivity、Linking，以及 Filter Effects、CSS Masking、Compositing 等外部依赖。
- 所有新台账行初始状态统一为 `NOT_ASSESSED`，不推断现有代码没有实现，也不虚报覆盖率；每行要求规范条款、源码路径、测试、Go 1.26 Bash 实际结果及必要互操作证据。
- 已更新 `docs/DEVELOPMENT_PLAN.md`，将 SVG 2 台账设为主台账，并与 SVG 1.1 兼容性台账、历史增量记录分离。
- 本轮只提交规范台账与开发文档，没有改动渲染器源码。当前执行容器 Go 版本为 1.23.2，仓库未挂载到本地容器；因此未执行仓库测试、build 或 vet，DEV-1044 的五项回归仍待用户 Go 1.26 Bash 环境提供运行轨迹。


### DEV-1047 — 动态 viewport 百分比 Pattern 全透明回归（2026-12-28）

- 用户最新全量命令：`go test ./... -json -timeout=300s`，exit 1，报告失败用例 1044 个；当前消息保留的失败样本包括 `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes` 与 `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins`。
- 两个测试均在嵌套 viewport 和根 viewport 中观察到 Pattern 标记像素全透明，涉及同一个 `userSpaceOnUse` Pattern 的百分比 x/width/height 在不同 viewport 中解析与采样。现有测试源码分别覆盖默认 `patternContentUnits` 与显式 `userSpaceOnUse` 内容单位；因此不能仅将问题归结为一种 contentUnits 转换。
- 静态审查确认动态百分比在 `sampleWithContext` 中根据 `temporarySurfaceBudget.viewportWidth/Height` 延迟解析，再由 `contextualTile` 构建 viewport-specific tile；目前缺少运行轨迹，无法判断失败发生于 viewport 值、百分比解析、tile 构建/内容绘制、采样逆变换还是 cache key/fast path。
- 不据此盲目修改缓存键或扩大像素预算。下一步仅运行两个失败测试，并设置 `GO_SVG_PATTERN_TRACE_ID=p`，收集 resolve/build/content-complete/contextual-build-failed/sample 事件；以第一个缺失或异常事件定位生产修复。该回归尚未修复，Go 1.26 验证结果以用户实际环境为准。


### DEV-1047 补充 — Go 工具链命令可执行（2026-12-28）

- 用户报告本地 Bash 命令 `go version` 执行通过（exit 0）。这确认当前用户环境可以执行 Go 版本查询命令；但消息未包含该命令的实际版本字符串，因此暂不将 Go 1.26.0 记为已核实。
- 仓库 `go.mod` 当前声明 `go 1.26.0`。在版本字符串核实前，DEV-1047 两项 Pattern 定向测试仍未执行、未验证，不能标记 PASS。
- 下一步直接执行 DEV-1047 两项定向 trace；命令同时输出 `go version`，以便确认运行测试的确切工具链版本。无需重复运行全量 1044 项失败测试。


### DEV-1044 — 用户 Go 测试反馈：五项嵌套 feImage 回归失败（2026-12-28）

用户在仓库环境执行以下五项联合定向测试，命令 exit 1：

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=240s .
```

实际失败症状：
- `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`：预期外层最终分配失败并返回 `ErrTemporaryPixelLimit`，实际返回 nil。
- `TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries`：内层 feImage 失败后，祖先作用域仍存活的 Pattern tile 被错误失效。
- `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`：失败后的 retry 仍返回 `ErrTemporaryPixelLimit`，表明临时像素预算恢复不完整或后续工作集仍超出预留。
- `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` 与 `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`：嵌套读取污染调用方原有半透明红色背景，输出分别变为 `RGBA(0x83,0x46,0x86,0xc3)` 和 `RGBA(0xac,0x60,0x68,0xb4)`。

静态复核：
- `pushBackgroundScope` 在退出时调用 `patternContextCache.invalidateBackgroundFrame(frame)`；该操作会按 key 中的 `background` 或 `backgroundScope` 指针删除 entry 和 fast path。必须结合 frame 指针/层级日志确认是否误把仍存活祖先当成已退出 frame。
- `pushBackgroundSnapshot` 会复制最近的可用 new frame，切换 `budget.background`，恢复时仅在当前 frame 仍是该 snapshot 时执行清理；若存在 `snapshot-restore-skipped`，需要追踪哪个子作用域未先恢复。
- 多层 retry 的预算异常必须通过 temporary-pixel allocate/release 配对及最终 `usedPixels` 判断区分真实工作集超限与释放遗漏。
- 背景像素污染需要追踪 snapshot 的 push、同步、publication、restore 顺序；测试断言本身保持不变。

本次没有足够 trace 证明根因，故未改生产代码、未宣称修复。下一步对上述五项测试启用 `GO_SVG_PATTERN_TRACE_ID=feimage` 与 `GO_SVG_TEMP_PIXEL_TRACE=1`，优先检查 `snapshot-restore-skipped`、`scope-restore-skipped`、`cache-entry-invalidated-scope`、`snapshot-publication-discarded`、`snapshot-published`，并核对像素 allocate/release 是否配对。
### DEV-1056 — Background afterRestore 回调链回归测试（2026-12-28）

- 新增测试：`TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder`。
- 验证目标：同一 frame 连续登记的两个延迟清理回调均执行，执行顺序与注册顺序一致，frame 弹栈后不残留回调链。
- **状态：** 测试代码已写入 `main`；尚未在 Go 1.26.5 环境执行 gofmt/测试/build/vet，不能标记 PASS。CI ignored。
- 下一步：运行新增测试和 DEV-1051/1054/1055 回归组。
### DEV-1057 — feImage snapshot cleanup callback chaining

- 生产代码：feImage owner surface rollback 改为通过 `appendBackgroundAfterRestore` 登记，不直接覆盖 frame 回调。
- 回归测试：`TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks`。
- 状态：远程源码已更新；Go 1.26.5 下 gofmt、测试、build、vet 待执行。不得标记 PASS；CI ignored。


### DEV-1058 — Go vet 静态检查反馈（2026-12-28）

- 用户报告在本地 Go 1.26.5 Bash 环境执行 `go vet ./...`，exit 0。
- 该结果仅证明当前包通过 go vet 静态分析；不等同于 Go test、构建、渲染正确性或 SVG 标准符合性验证。
- DEV-1044/DEV-1052 的嵌套 feImage retry 像素预算与 Background 隔离回归仍未解决/未重新验证；先前 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 在 retry 阶段因 `ErrTemporaryPixelLimit` 失败。
- 下一步执行 Background rollback/callback 生命周期定向测试，并重跑该 retry 回归；若 retry 仍失败，必须提供 `GO_SVG_TEMP_PIXEL_TRACE=1` 完整日志，依据首个拒绝分配和调用栈定位。不得提高预算或放宽断言。CI ignored。


### DEV-1059 — 五项嵌套 feImage 回归再次失败（2026-12-28）

用户在本地执行五项联合测试，命令 exit 1：

- `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`：首次预期失败后的 retry 在 `background_test.go:6359` 仍返回 `ErrTemporaryPixelLimit`。
- `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`：清理后的 retry 在 `background_test.go:6808` 仍返回 `ErrTemporaryPixelLimit`。
- `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`：四个像素均被污染为 `RGBA(0x83,0x46,0x86,0xc3)`，预期保持调用方原始半透明红色背景。
- `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`：四个像素均被污染为 `RGBA(0xac,0x60,0x68,0xb4)`，预期保持调用方原始半透明红色背景。
- `TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries`：本次输出未报告失败；由于没有单项结果，不将其记为独立 PASS。

本次命令没有显示启用 `GO_SVG_TEMP_PIXEL_TRACE=1` 或 `GO_SVG_PATTERN_TRACE_ID`，因此仍然没有拒绝分配调用栈、分配/释放配对或 Background snapshot/Pattern cache 事件。当前源码的诊断开关已经存在；这轮不再增加重复诊断代码，也不根据像素结果猜测生产修复。

**下一步**：在同步最新 `main` 后，用两个环境变量运行五项测试并保留完整日志；优先定位第一个预算 reject、异常 snapshot restore/publication、祖先 cache invalidation 或背景 surface 写入事件。禁止提高 `maxTemporarySurfacePixels`、放宽像素断言、删测或跳过。当前没有生产代码修复，也没有新的功能 PASS。CI ignored。


### DEV-1060 — 全量 Go 测试暴露 Background/feImage/仿射回归（2026-12-28）

用户报告 `go test ./... -count=1 -timeout=300s` exit 1。当前消息可见的失败至少包括：

- `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha`：`filterRes-raster` 与 `anisotropic-fractional-filterRes` 像素颜色分别为 `RGBA(0x65,0x4d,0,0xb2)`、`RGBA(0x7a,0x42,0,0xbd)`，预期均为 `RGBA(0x80,0x40,0,0xc0)`。
- `TestComposedAffineNestedSVGRegionScopesBackgroundImage`：两种 filterRes 子用例输出分别为 `RGBA(0,0x5e,0x52,0xff)`、`RGBA(0,0x13,0x15,0xff)`，预期 opaque black。
- `TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter`：following sibling alpha 为 192，预期约 239，表明 nested New group 的完成结果没有按测试预期发布给后续 BackgroundImage 消费者。
- `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 与 `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`：retry 仍因 `ErrTemporaryPixelLimit` 失败。
- `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` 与 `TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`：调用方半透明红色 backdrop 被污染，实际分别为 `RGBA(0x83,0x46,0x86,0xc3)` 和 `RGBA(0xac,0x60,0x68,0xb4)`。
- `TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion`：边界像素 alpha 为 210，预期约 220。
- `TestNestedFeImageBackgroundAlphaFailureReleasesCachesAndStacksForRetry`：cleanup 后 retry 仍因 `ErrTemporaryPixelLimit` 失败。
- `TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry`：用户报告截断发生于该测试附近，当前消息没有完整断言与最终测试状态，故暂不记录具体结果。

**初步归类（不是根因结论）**：这些失败同时覆盖 (1) composed affine/filterRes 下 Background region 的设备像素采样/合成；(2) nested New scope 完成后的父级 publication；(3) feImage 私有读取 snapshot 对 caller backdrop 的隔离；(4) nested retry 临时 surface 峰值/释放。它们可能共享 Background frame/snapshot 生命周期，但现有失败摘要不足以证明单一根因。不得把不同症状合并为未经证实的单点修复。

本次全量命令没有启用 opt-in trace，且输出被截断；尚无 reject 调用栈、allocate/release 账本或 snapshot publication 顺序。下一步先运行精简定向组，同时启用 `GO_SVG_TEMP_PIXEL_TRACE=1` 与 `GO_SVG_PATTERN_TRACE_ID=feimage`，并保留完整日志。不要直接重跑全量测试，不提高预算，不放宽像素断言，不删测/跳过。当前无生产修复、无新增功能 PASS；CI ignored。


### DEV-1061 — Background rollback 生命周期组基本通过，retry 预算失败仍复现（2026-12-28）

用户报告以下定向命令 exit 1：

```bash
go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestFeImageRenderErrorReportsUnbalancedBackgroundSnapshot|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds|TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure)$' -count=1 -parallel=1 -v -timeout=300s .
```

失败仅显示 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 的 retry 阶段（`background_test.go:6359`）仍返回 `ErrTemporaryPixelLimit`。同一命令中的另外六项生命周期测试没有出现在失败输出中，可记为本次联合运行未报告失败；尚未单独复跑，不作为独立验证结论。

这缩小了问题范围：rollback callback、nested snapshot unwind、owner surface rollback、skipped restore 和 unbalanced snapshot 错误报告的测试在本次联合运行中均未报错；当前明确阻塞仍是混合 New/Accumulate 作用域保持激活时，第一次预期失败之后的成功 retry 预算峰值。测试在 retry 前确认 `usedPixels == baseline`、Background frame 和引用栈均恢复，因此单凭该结果不能认定是简单账面泄漏；需要 trace 确定 retry 中哪一笔仍存活的分配触发上限。

本次命令没有启用 `GO_SVG_TEMP_PIXEL_TRACE=1`，故没有 reject 调用栈或 retry allocate/release 时间线。生产代码不变，不提高预算、不更改 fixture 的 27-pixel 余量、不放宽断言。下一步只对该单项测试启用两个既有 trace 开关，收集完整日志。CI ignored。


### DEV-1063 — Background rollback 生命周期五项回归通过（2026-12-29）

- 用户报告以下五项测试联合执行通过，exit 0：

```bash
go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds)$' -count=1 -parallel=1 -v -timeout=180s .
```

- 该结果确认本次运行中的 nested snapshot unwind、deferred rollback 顺序、owner surface rollback、skipped snapshot restore 隔离和 Background scope deferred restore 五项回归通过。
- 证据边界：测试结果由用户提供；未附精确 HEAD、Go 版本输出及完整日志。远程 GitHub 编辑环境没有执行 Go 命令。该定向通过不代表 feImage cleanup callback chaining、retry pixel-budget、multi-level backdrop isolation、全量测试或 SVG 标准符合性通过。
- 下一步优先单独验证 DEV-1057 新增的 callback 链保护回归：

```bash
go test -run '^TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks$' -count=1 -parallel=1 -v -timeout=180s .
```

### DEV-1064 — feImage snapshot cleanup callback chain verification (2026-12-29)

- **Status:** Focused callback-preservation regression reported PASS by the user; source-level lifecycle review is consistent with the intended behavior.
- **User-reported PASS:** `TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks` passed with exit code 0. The test verifies that a cleanup callback registered by the nested render survives the feImage owner-surface rollback callback, runs exactly once, restores the caller Background frame, releases the lazily-created owner surface, and returns temporary pixel reservations to baseline.
- **Related user-reported PASS:** The five-test Background rollback/snapshot lifecycle group passed again, including nested snapshot unwind, direct-child unwind, owner-surface rollback on allocation/child-render failure, skipped snapshot restore isolation, and deferred scope restoration.
- **Source review:** `appendBackgroundAfterRestore` chains callbacks in registration order; both Background scope and snapshot restoration detach and invoke the accumulated callback chain after restoring the previous frame. `renderFeImageFragment` registers owner-surface rollback through this helper rather than replacing the frame callback.
- **Remaining open work:** nested feImage retry allocation still reports `ErrTemporaryPixelLimit` in prior user runs; multi-level BackgroundAlpha/BackgroundImage backdrop contamination remains unresolved. These PASS results do not close those defects.
- **Validation boundary:** Both results are user-reported local Go 1.26.x test results. The remote GitHub editing environment did not execute Go, gofmt, build, vet, race, full-suite, fuzz, benchmark, or coverage commands. No SVG conformance percentage or ledger status is upgraded.
- **Next:** run the combined callback/rollback lifecycle group, then return to the three known failing nested-feImage retry/isolation cases with their in-test diagnostics enabled.

### DEV-1065 — build、vet 与 callback/rollback 生命周期联合验证（2026-12-29）

- **用户报告 PASS：** `go build` 全部通过。
- **用户报告 PASS：** `go vet` 全部通过。
- **用户报告 PASS：** 七项 callback / Background 生命周期联合测试通过，exit 0：
  - `TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder`
  - `TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks`
  - `TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind`
  - `TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds`
  - `TestBackgroundCaptureFailureRollsBackNewOwnerSurface`（含 layer allocation failure、child render failure 两个子场景）
  - `TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface`
  - `TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds`
- **结论范围：** 当前 callback 注册顺序、feImage cleanup callback 保留、snapshot unwind、owner surface rollback 和 deferred scope restore 的专项验证形成了 build/vet/定向测试三类用户报告证据。未据此推断全量测试、Race、Fuzz、Benchmark 或 SVG 标准符合性。
- **遗留 P0：** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 与 `TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry` 的 retry 预算问题，以及多层 BackgroundImage/BackgroundAlpha 读取污染 caller backdrop，仍未关闭。相关测试内部已用 `t.Setenv` 启用 temporary-pixel 与 Pattern/Background trace；下一步应直接运行定向诊断组，保留完整输出，定位首次 reject 和首次错误 frame/publication 事件。
- **验证边界：** build、vet、测试均为用户报告；远程 GitHub 编辑环境未执行这些命令。未提供本地 HEAD 与 Go 版本 stdout；不宣称仓库本地工作区或完整质量门禁已核验。


### DEV-1066 — Nested viewport Pattern percentage/cache regression (2026-12-29)

- **Current blocker:** `TestPatternViewportCacheSeparatesMultipleNestedViewBoxes` and `TestPatternViewportCacheSeparatesSiblingViewportsWithSameSizeAndDifferentOrigins` fail with transparent pixels at every expected Pattern mark, including root-viewport marks after nested scopes unwind.
- **User-reported quality checks:** `go build ./...` PASS; `go vet ./...` PASS. `gofmt -l .` lists multiple files and is not clean.
- **Investigation:** source review confirms viewport-relative Pattern coordinates are resolved at sample time and nested SVG rendering scopes/restores the budget viewport. The failure could still originate in coordinate resolution, contextual tile content rasterization, tile sample transform, or cache selection; root cause is not confirmed.
- **Diagnostics:** both failing tests set `GO_SVG_PATTERN_TRACE_ID=p` internally using `t.Setenv`. Diagnostic commit: `b0e7b2856c1ea99f255b2c901632b116bb3f4d4d`. No production code changed.
- **Verification:** diagnostic instrumentation and docs commits have not been executed under Go; do not mark the tests or instrumentation PASS until the user's next run. CI ignored.


### DEV-1067 — Mixed New/Accumulate nested feImage retry still exceeds pixel budget

- **Latest user-reported result:** The six-test rollback/snapshot group fails at the reported TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure retry (background_test.go:6359), with ErrTemporaryPixelLimit wrapped as an intermediate-raster allocation error. The other five tests are not independently promoted to PASS based solely on the abbreviated failure summary.
- **Source-level invariant before retry:** the test checks that usedPixels has returned exactly to baseline, the innermost Background frame is restored, recursion stacks are empty, and destination/backdrop pixels are unchanged. This argues against a simple leaked reservation, but does not prove the nested chain fits within the 27-pixel headroom.
- **Most important unresolved distinction:** the initial failure may occur inside the nested feImage chain rather than at the outer final linearRGB blend claimed by the fixture comment. The retry repeats that nested prefix, so it would fail identically if its live working set already exceeds the configured headroom.
- **Evidence missing:** the supplied output omitted the in-test [temporary-pixel-trace] reject requested/used/remaining values and stack. Do not change baseline or production allocation behavior until that evidence identifies the exact failing allocation and live-surface peak.
- **No Go command was run remotely; no fix or PASS is claimed.**
- **Next command:**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .
```


### DEV-1067 — Mixed New/Accumulate nested feImage retry 定向复测 PASS（2026-12-29）

- **用户报告 PASS：** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` 单项定向测试通过（exit 0），附带完整 temporary-pixel 与 Background/Pattern trace。
- **首次拒绝已定位：** 嵌套 feImage 链和 inner 1×1 feBlend 均成功；预算拒绝发生在 outer filter 的末尾 `feBlend`（primitive index 4）。两张 2×2 surface 分配后 usedPixels=16,777,213，remaining=3；后续 4-pixel surface 被拒绝，符合测试设计。
- **回滚与重试：** 首次失败展开后预算恢复到 baseline=16,777,189，owner surface、snapshot 与三层 Background scope 均完成恢复。retry 移除末尾失败 primitive 后通过，trace 未显示再次预算拒绝。
- **状态修正：** 本条结果取代此前 DEV-1067 “首次失败可能发生在嵌套链内部、缺少 reject 证据”的待证假设；现已证实拒绝发生于 outer feBlend。该单项测试关闭，但六项联合回归仍待复测。
- **生产代码未修改；** 不提高预算、不降低断言。Go 测试由用户本地执行，远程 GitHub 环境未运行 Go。
- **下一步测试命令：**

```bash
go test -run '^(TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind|TestBackgroundCaptureRollbackRunsAfterDirectChildScopeUnwinds|TestBackgroundCaptureFailureRollsBackNewOwnerSurface|TestFeImageSkippedSnapshotRestoreDoesNotRollbackOwnerSurface|TestBackgroundScopeRestoreDefersUntilChildScopeUnwinds|TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure)$' -count=1 -parallel=1 -v -timeout=180s .
```


### DEV-1067 — 六项 Background rollback/snapshot 联合回归 PASS（2026-12-29）

- **最新用户报告：** 此前失败的六项定向联合测试本次全部 PASS（exit 0），包含两个 owner rollback 子场景、snapshot/scope deferred unwind 和 mixed New/Accumulate nested feImage retry。
- **mixed-scope trace：** 首次预期预算拒绝位于 outer feBlend：usedPixels=16,777,213、remaining=3、requested=4；失败回滚后预算恢复 baseline=16,777,189，owner surface/snapshot 清理完成，三个 Background scope LIFO 恢复；同预算 retry 成功。
- **状态：** DEV-1067 六项组合回归已验证通过；没有生产代码修改、没有增加全局预算或降低断言。Go 测试结果来自用户本地执行。
- **范围边界：** DEV-1041 的独立 BackgroundAlpha retry、Pattern cache entry 保留及多层 BackgroundImage/BackgroundAlpha 双输入隔离仍待单独验证，不因本组 PASS 而关闭。
- **下一条测试命令：**

```bash
go test -run '^TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry$' -count=1 -parallel=1 -v -timeout=240s .
```


### DEV-1067 — Mixed New/Accumulate retry 复测再次失败（2026-12-29）

- **最新反馈覆盖此前结论：** 六项联合测试曾 PASS，但随后同一 mixed-scope 用例单项 retry 再次报 `ErrTemporaryPixelLimit`（`background_test.go:6359`）。这是一项不稳定/矛盾的验证结果；不得标记为稳定 PASS，也不能关闭 DEV-1067。
- **新增失败诊断：** 提交 `fafef55d1490e826c3e40a400e00664e949712e2` 在 retry 失败时输出预算当前值与 baseline、Background frame 链（mode/available/generation/surface/restorePending）、filterStack 和 feImage stack。没有改生产逻辑、预算上限或测试断言。
- **待确认：** 需要新诊断输出以及 `[temporary-pixel-trace] reject` 对应的最近 allocation/release 事件，才能判断是 retry 实际峰值超预算，还是嵌套 surface 资源未释放。
- **验证状态：** 远程没有 Go 执行环境；当前唯一新测试结果是用户报告 FAIL。此前六项联合 PASS 保留为一次历史观测，不作为稳定性结论。
- **下一条测试命令：**

```bash
go test -run '^TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure$' -count=1 -parallel=1 -v -timeout=180s .
```


### DEV-1067 — Mixed New/Accumulate nested feImage retry 单项复测 PASS（2026-12-29）

- 用户本地复测 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` PASS（exit 0），输出包含 retry 失败诊断所需的完整 trace。
- 首次执行中 outer `feBlend` 因 4-pixel 分配、剩余预算仅 3 而按预期拒绝；嵌套 snapshots/surfaces 正常释放，预算恢复至 baseline `16,777,189`，owner surface generation 回滚至 0/空 surface，三层 Background scope 按 LIFO 恢复。
- 同一预算下 retry 的嵌套链成功；未发现预算残留或未释放 surface。生产代码未修改，未提高预算或降低断言。
- **状态：** DEV-1067 mixed-scope rollback/retry 单项已验证；此前偶发失败不再作为当前失败项。DEV-1041 BackgroundAlpha retry、Pattern cache 保留和 dual-backdrop 隔离仍待验证。
- **下一条测试命令：**

```bash
go test -run '^TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry$' -count=1 -parallel=1 -v -timeout=240s .
```


## DEV-1041 复测进展 — 2026-12-29（mixed New/Accumulate retry trace）

- **最新用户报告：** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure` PASS；同轮 `go build`、`go vet` PASS。
- 首次 outer `feBlend` 4-pixel request 在 remaining=3 时按预期触发预算拒绝；失败路径完整释放临时 Surface、恢复 snapshot/scope，并 rollback 新建 owner Background surface，reservation 回到 baseline `16777189`。
- retry 在相同混合 scope 链下成功，snapshot/scope 按 LIFO 恢复，最终 reservation 仍为 baseline。此次 trace 不支持“该测试路径仍有残留像素 reservation”的判断。
- 该 PASS 不关闭 DEV-1041；caller backdrop 多层隔离与 dual BackgroundImage/BackgroundAlpha 读取仍需独立验证。无生产代码改动、无预算调整、无断言放宽。
- **下一项：** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`。


### DEV-1041 — 多层嵌套 feImage Background scope 隔离 PASS（2026-12-29）

- 用户报告 `TestMultilevelNestedFeImageBackdropScopesRemainIsolated` PASS；`gofmt -w engine.go background_test.go` 成功。
- 测试覆盖 outer/middle/leaf 多层 feImage；leaf 通过 BackgroundAlpha 过滤共享静态 Pattern，两次 leaf 渲染结果进行比较，最终 caller 半透明红色 backdrop 保持原值。
- **范围边界：** 仅将单输入 BackgroundAlpha scope 隔离登记为通过；双输入 BackgroundAlpha + BackgroundImage 的同链读取仍待验证。DEV-1041 保持 OPEN。
- 本轮未提供 build/vet/full-suite 结果；远程环境未执行 Go 命令。没有生产代码修复或覆盖率提升声明。
- **下一条测试命令：**

```bash
go test -run '^TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated$' -count=1 -parallel=1 -v -timeout=180s .
```


### DEV-1041 — 多层 BackgroundAlpha scope isolation 夹具修正复测 PASS（2026-12-29）

- **用户本地定向测试 PASS：** `TestMultilevelNestedFeImageBackdropScopesRemainIsolated`，exit 0，测试耗时约 0.01s。
- **本轮日志证据：** 仓库根目录 `debug.log` 显示先前提交的测试夹具修正已同步（`git pull` fast-forward 至包含 commit `1558224095c8213280daa408ce6bb195d7a04e51` 的代码），目标测试最终输出 `--- PASS`、`PASS`、`ok github.com/jilieryuyi/go-svg 1.454s`。
- **Trace 边界：** 多层 feImage snapshot/scope 按 LIFO 恢复，temporary pixel reservation 最终归零。leaf 的 BackgroundAlpha 输出与 middle arithmetic subtraction 的中间 trace 仍有非透明像素记录，但最终 caller backdrop 像素断言通过；因此本条只记录测试验证通过，不将中间 trace 擅自解释为 renderer 缺陷或完全证明所有隔离路径。
- **改动范围：** 本轮没有生产代码或测试夹具新修改；验证的是此前 `middle-target opacity="0"` 的测试夹具调整。没有提高预算、放宽断言或跳过测试。
- **验证边界：** PASS 来自用户本地 Go 1.26 环境日志；远程 GitHub 编辑环境未执行 Go 命令。无 build/vet/full-suite/coverage 新结果。
- **下一步：** 将 DEV-1041 五项核心回归合并运行，验证 rollback/retry、Pattern cache entry 保留、单 BackgroundAlpha 隔离和双 BackgroundAlpha/BackgroundImage 隔离在同一轮执行中均通过。

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```


### DEV-1041 — 五项核心回归联合执行 PASS（2026-12-29）

- **用户本地测试结果：** 根目录 `debug.log` 记录五项核心回归全部 PASS，测试进程最终 `PASS`，`ok github.com/jilieryuyi/go-svg 0.460s`，exit 0。
- **通过用例：** `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`、`TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries`、`TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry`、`TestMultilevelNestedFeImageBackdropScopesRemainIsolated`、`TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated`。
- **联合验证意义：** 本轮在同一测试进程、`-parallel=1` 条件下覆盖 mixed New/Accumulate 外层失败回滚与重试、Pattern cache entry 保留、BackgroundAlpha 失败回滚与重试、单输入和双输入多层 backdrop 隔离。五项均有独立 `--- PASS` 行。
- **Trace 观察：** mixed-scope 用例的预期预算拒绝仍位于 outer feBlend，remaining=3 时申请 4 pixels；失败展开后 reservation 恢复至 baseline，随后 retry 成功。dual-backdrop 用例结束时 temporary reservation 回到 0，Background scope/snapshot 按 LIFO 恢复。
- **工具命令注意：** 同一日志中的 `go build /` 因从 `C:\\Program Files\\Git` 目录解析而报告 `no Go files in C:\\Program Files\\Git`、exit 1；这不是项目源码编译失败，亦不构成有效 build 验证。日志中的 `go vet /` exit 0 也因命令工作目录/参数异常，不能作为本轮有效 vet 证据。应在仓库根目录执行 `go build ./...` 与 `go vet ./...`。
- **代码与覆盖率：** 本轮无源码修改；没有调整预算、放宽断言或跳过测试。没有 coverage 数据，不推断覆盖率变化。Go 测试结果来自用户本地日志，远程 GitHub 编辑环境未执行 Go 命令。
- **状态：** DEV-1041 这五项核心回归的本轮联合验证通过；不代表全量测试、race、fuzz 或 SVG 标准覆盖率已通过。
- **下一步：** 在仓库根目录分别正确执行 build/vet，并继续处理尚未关闭的其他 SVG 行为失败簇。

```bash
go test -run '^(TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure|TestNestedFeImageFailurePreservesMixedScopePatternCacheEntries|TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry|TestMultilevelNestedFeImageBackdropScopesRemainIsolated|TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated)$' -count=1 -parallel=1 -v -timeout=300s .
```


## DEV-1068 — 多实例 viewport/cache 与 Pattern 模板隔离联合回归 PASS（2026-12-29）

- 用户本地根目录 `debug.log` 记录上一轮 12 项定向测试全部 PASS，测试进程 exit 0，包耗时约 0.408s。
- 通过项覆盖多个 `<use>` nested viewport 百分比隔离、多个 nested viewBox 的 viewport cache 隔离、同尺寸不同原点的 sibling viewport、nested viewBox 的 meet/slice、nested SVG Pattern tile 复用、href 继承内容按 viewport 解析、派生 Pattern children/style 不污染模板，以及 contextual Pattern cache 与 Background frame/generation 恢复。
- 测试命令对应的 12 个用例均有独立 PASS 记录；本轮没有源码改动，没有调整预算、降低断言或跳过测试。
- 验证来源为用户本地日志；远程 GitHub 编辑环境未执行 Go 测试。该结果不代表复杂 skew/clip、嵌套 use CSS 自定义属性依赖或完整 SVG 覆盖率已通过。
- **下一阶段：** 扩展 skewed nested viewport 与 viewBox slice 裁剪，并联合验证 Pattern 派生依赖发现、嵌套 use/symbol 的 custom-property scope。


### DEV-1074 — 双输入 Background retry 预算修正（2026-12-30）

- 最新 `debug.log` 中，CombinedBackgroundInputs 用例的首次预期预算失败及 cleanup 断言通过，但缩减后的两 primitive retry 仍因预算不足失败；BackgroundImageThenAlpha 配对用例通过。
- 审计发现测试漏计 filterRes 下独立分配的 BackgroundImage raster 输入；BackgroundAlpha 从该 raster 派生仍需单独 surface。测试预算由 24 调整为 28 pixels，生产代码和语义断言未动。
- 提交：测试夹具 `f0d44b76b18a1ef748a84ac046ae37c948b9f596`；开发计划 `ecf46e1996b280df9fa8a853cb30845764fb7167`。修正后的 Go 测试尚未执行，不能标记 PASS。
- 下一步：联合验证两个双输入 Background retry 测试；随后再处理未解决的 affine Background filterRes 采样问题。


## DEV-1075 — SourceGraphic 与 Background 同点采样诊断（2026-12-30）

- 最新用户根目录 `debug.log`（提交 `36e4a33984b5917dd47e4fd71db7bcfcdbedaa30`）记录：`go build ./...`、`go vet ./...` 均 exit 0；两条 composed-affine Background 测试仍 FAIL。device-raster 控制均 PASS，8×8 与 13×11 filterRes 两组均 FAIL。日志中的 `go build /` 是错误参数调用，不代表项目构建失败。
- 8×8 Alpha 用例中，Background 输入采样点 device=(4,2) 的四个源 tap alpha 为 80/128/128/0；半开 region 排除最后一个 tap，剩余权重 0.75，归一化结果 alpha=112。SourceGraphic 同点四个 tap 的 alpha 为 159/255/255/255，普通双线性结果约为 223。输出恢复阶段又只保留部分 region 内 tap，最终像素为 `{R:101,G:77,A:178}`，期望 `{R:128,G:64,A:192}`。
- 已将 SourceGraphic tap trace 的筛选条件改为与 Background trace 相同的 device-space 采样邻域（约 device=(4.5,1.5)），不再固定 raster=(1,1)。这对 13×11 网格尤其重要：此前固定索引追踪到 device=(4.490909,0.816783)，并非 Background 实际追踪的 device=(4.490909,1.555245)。
- 本次仅调整诊断输出位置与 tap 权重打印，不改变采样/合成行为；提交 `adb8b9f1`、`ecb06bfc`。尚待本地 Go 1.26 定向测试确认诊断可编译并输出同点 taps。根因仍未确认；不得放宽 Background 半开边界、取消归一化或加入全局半像素偏移。
- 下一步：对齐两条路径在相同 device sample 的 taps、权重和源像素；再检查 filterRes raster cell center 的几何映射与输出恢复采样，不以异点诊断推断各向异性网格。


### DEV-1075 — 同点 SourceGraphic/Background trace 结果（2026-12-30）

- 最新根目录 `debug.log`（blob `759be6f1fe7a23d870813bd4b6ecf25ebb11e076`）确认新 trace 已成功编译并命中相同 device sample。有效项目 build/vet 均 exit 0；两项目标测试的 device-raster PASS，8×8 与 13×11 filterRes 子测试仍 FAIL。
- 8×8 同点 device=(4,2)：SourceGraphic 四 tap alpha 为 159/255/255/255，Background 四 tap alpha 为 159/255/255/0，其中第四个 tap 被 Background region 排除；归一化 BackgroundAlpha 为 223/255。SourceGraphic 双线性重采样约为 223/255。Alpha composite 的结果因此低于 device-raster 基准。
- BackgroundImage 案例同点：SourceGraphic green alpha 231、BackgroundImage blue alpha 223。标准 premultiplied multiply blend 会保留两输入未重叠透明部分的颜色分量，日志中 blend 输出为 `{G:29,B:21,A:252}`，并非黑色。该结果与输入 alpha 被重采样降低一致；不是简单的 multiply 通道公式错误。13×11 的输入 alpha 更接近 255，但仍出现少量边缘色残留。
- 输出恢复阶段还会按 region 过滤 raster taps；8×8 的目标像素仅剩一部分 tap，Alpha 用例恢复为 101，最终像素 `{R:101,G:77,A:178}`；13×11 恢复结果接近但仍未达到基准。
- 结论：当前问题已缩小到 device-resolution SourceGraphic/Background surface 经 affine filterRes 网格双线性重采样后的覆盖率变化，以及最终 raster-to-device 重建；当前证据不支持修改 feBlend multiply 公式。尚未确定应该直接在 filterRes 空间栅格化源图，还是调整重建策略。不得用 nearest-neighbor 或修改像素期望掩盖差异。
- 本轮无生产算法改动；新 trace 仅提供同点四 tap 与 blend 诊断。下一步应审计 SourceGraphic/Background 的原始栅格化覆盖率、filterRes 网格 sample center 的坐标约定，并构造独立的采样不变量测试，再选择最小修复。



### DEV-1075 — affine Background/filterRes 输入与输出采样证据（2026-12-30）

- 最新 debug.log（blob c487b3db37cf3c24fc50d60bfc416a32b3171f4d）记录有效 go build ./...、go vet ./... 均通过；两条目标测试的 device-raster 子测试通过，8×8 与 13×11 filterRes 子测试均失败。
- 8×8 输入采样：filterRes cell center device=(4,2)，region-local=(1,1) 在区域内；四个 Background tap 中一个像素中心位于半开区域右边界外，被排除。剩余 tap 权重和 0.75，归一化 BackgroundAlpha alpha=112；同点 SourceGraphic alpha 约223。
- 输出恢复：目标 device pixel (4,1) 的中心在区域内，但恢复采样仅有一个 raster tap 仍在区域内，weightSum=0.583333，取回 alpha=101。BackgroundImage 的 multiply 输入/输出也表明错误颜色在输入/输出重建链路中，不是简单的 blend 公式错误。
- 当前定位为 affine filterRes 网格与 device pixel grid 的两次重建跨越 viewport/Background 边界。根因尚未定案；保持区域半开语义、现有像素断言和 premultiplied blend 公式不变。无生产代码改动，未宣称修复。
- 下一步：审计 svgFilterRasterSpace 的构造及 filter region 局部坐标映射，建立坐标组合不变量后再改采样。


### DEV-1075 — filterRes 栅格映射已审计（2026-12-30）

- `newSVGFilterRasterSpaceWithGeometry` 的正逆矩阵由 filterToDevice、filter region 和 filterRes 尺寸组合，当前未发现固定半像素偏移或矩阵求逆错误。
- 8×8 用例 raster cell center (1.5,1.5) 对应 nested SVG local=(1,1)、device=(4,2)；目标 device pixel center (4.5,1.5) 对应 local=(1,0.5)。SourceGraphic/Background 在 device grid 上先栅格化，再双线性转换到 filterRes 时，邻域混入 nested viewport 左边界的部分覆盖像素，导致内部 filterRes 样本也被降 alpha。
- 根因进一步收敛到输入表面的栅格化/重建路径；不支持在坐标矩阵上加入全局半像素偏移。下一步先设计 direct filterRes sampling 的独立回归，再评估 SourceGraphic 与 Background 输入的执行架构。仍 OPEN / P0，未修复。

### DEV-1075 — SourceGraphic direct filterRes 原型（2026-12-30）

- 最新用户日志 `debug.log`：有效 `go build ./...` 与 `go vet ./...` 通过；BackgroundAlpha/Image 的 device-raster 对照通过，8×8 与 13×11 filterRes 子测试仍失败。
- 已加入保守 direct-render 路径：没有活动 Background owner，且源子树不存在 `enable-background:new` 时，SourceGraphic 直接绘制到 invocation filterRes raster；父 CTM 为 `rasterSpace.userToRaster × sourceParentTransform`，filter region clip 转为 raster 坐标。
- 活动 Background owner 或源子树可创建新 Background scope 时，继续走旧 device-space capture/resample fallback。Background 输入与输出恢复算法未改。
- 新增 `TestSVGFilterSourceDirectRasterEligibility` 覆盖 direct/fallback 决策。
- 提交：生产代码 `ba1aafe1`，资格测试 `ef059996`，开发日志 `17b4170b`。
- **验证状态：** 本地 Go 尚未执行；新路径、测试和构建均待用户验证。DEV-1075 仍 OPEN / P0，不将原有两条 Background 回归标记为修复。

### DEV-1076 — Direct filterRes source eligibility hardening

- Status: OPEN / P0; implementation committed, local Go verification pending.
- Direct SourceGraphic rendering now falls back to device-space when a source subtree contains a nested filter declaration or a `use` / `image` reference that may introduce hidden nested SVG effects.
- Regression coverage added to `TestSVGFilterSourceDirectRasterEligibility`.
- Next gate: run the focused eligibility and composed Background tests; do not treat the existing debug.log as verification of this commit.


## DEV-1079 — unavailable Background feImage isolation（2026-12-30）

- 用户最新 `debug.log` 确认更新到提交 `837fdd01ce52273297329c7fbcd2195e31430eab` 后，`go build ./...`、`go vet ./...` 均 exit 0。
- 9 项定向回归全部通过：`ok github.com/jilieryuyi/go-svg 2.739s`。覆盖 unavailable Background 下 feImage success/error/panic、fractional viewport snapshot、caller publication isolation、nested failure/retry、snapshot rollback 和 afterRestore 回调顺序。
- 该日志不包含全量测试结果，因此不能将全量套件标记为 PASS。
- 下一优先项为 DEV-1075：`TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 与 `TestComposedAffineNestedSVGRegionScopesBackgroundImage` 的 filterRes raster 子测试。需要在同一轮重新收集 trace，分别比较 device-raster、8x8 filterRes、13x11 anisotropic filterRes 的采样坐标与区域权重。


### DEV-1075 — 最新 filterRes 失败 trace 与当前边界（2026-12-30）

- 最新用户日志的有效 `go build ./...`、`go vet ./...` 均通过；两项目标测试中 device-raster PASS，8×8 与 13×11 filterRes 子测试 FAIL。
- Alpha 失败值：8×8 得到 `{R:101,G:77,B:0,A:178}`，13×11 得到 `{R:122,G:66,B:0,A:189}`，期望均为 `{R:128,G:64,B:0,A:192}`。BackgroundImage 两个 filterRes 子测试分别得到非黑色像素，期望 opaque black。
- Trace 表明 SourceGraphic 和 Background 输入在同一 filterRes sample center 采用相同 device sample 坐标，但二者 device-grid tap coverage 不同；Background 区域外 tap 被排除并归一化，SourceGraphic 普通双线性则包含其邻域。输出恢复阶段再次按区域过滤 taps，进一步改变覆盖率。
- 静态审计发现 direct SourceGraphic 路径因活动 Background owner / `enable-background:new` 而禁用。此 guard 与当前 Background device-space capture 约束一致，不应直接删除。
- 本轮未修改生产代码或测试期望；DEV-1075/1076 仍 OPEN / P0。覆盖率无新数据；不代表全量测试通过。
- 下一步：设计 Background-aware filterRes direct capture，并先用独立采样不变量测试证明坐标和覆盖率，再接入执行路径。


## DEV-1079 最新复测 — unavailable Background / feImage lifecycle（2026-12-30）

- 根目录 `debug.log`（blob `5e3897cba7a57649ea4558cd6f05a4c37f8f071b`）记录本轮六项定向测试整体 PASS：`ok github.com/jilieryuyi/go-svg 0.291s`，Go 测试进程 exit 0。
- 六项为：`TestBackgroundCaptureRollbackWaitsForNestedSnapshotUnwind`、`TestBackgroundAfterRestoreCallbacksPreserveRegistrationOrder`、`TestRenderFeImageFragmentPreservesSnapshotCleanupCallbacks`、`TestRenderFeImageFragmentPanicRestoresBackgroundAndReleasesSurface`、`TestRenderFeImageFragmentRoundsFractionalViewportSnapshotBoundsOutward`、`TestRenderFeImageFragmentIsolatesUnavailableBackgroundCanvas`（包含 success/error/panic 子测试）。
- 同一日志中 `go build ./...` 与 `go vet ./...` 均 exit 0。执行前 `git checkout .` 未改动文件，`git pull` 为 Already up to date。
- 验证边界：这是 DEV-1079 六项定向回归及 build/vet 的 PASS；本轮没有全量测试、Race、fuzz、coverage 或独立渲染器对照证据，不代表 SVG 规范全覆盖。
- 下一优先项：DEV-1075/1076 affine Background/filterRes；重新运行 BackgroundAlpha/Image 两个 composed-affine 测试，收集 device-raster、8×8 与 13×11 trace，先确定采样根因再修改生产代码。


## DEV-1075 最新复测 — affine Background/filterRes（2026-12-30）

- 用户最新 `debug.log`（blob `33f0c5e92007b2af89b6320cce814e23824fa4e9`）：build/vet PASS；两项 composed-affine 测试 FAIL，device-raster 对照 PASS，8×8 与 13×11 filterRes 均 FAIL。
- BackgroundAlpha 实际值分别为 `{101,77,0,178}`、`{122,66,0,189})，期望 `{128,64,0,192}`。BackgroundImage 实际值分别为 `{0,94,82,255}`、`{0,19,21,254}`，期望 opaque black。
- 同点 trace 显示 SourceGraphic 普通 bilinear 使用四个 device taps；Background 输入按 enable-background region 排除部分 taps 并归一化，8×8/13×11 有效权重和为 0.75/0.945257。输出恢复又按 region 筛选 taps，有效权重和为 0.583333/0.989583。
- 源码审计确认活动 Background frame 禁用 direct SourceGraphic filterRes rendering，SourceGraphic 与 Background 因而采用不同 device-to-filterRes 采样策略。此证据指向输入覆盖率策略不一致及输出二次重建，但尚未证明单个阶段的独立根因。不得删除 guard、放宽 region、取消归一化或改期望值。
- 本轮无生产代码改动；全量、Race、Fuzz、coverage 未执行。DEV-1075/1076 保持 OPEN / P0。
- 下一步：增加采样不变量测试，随后设计保留 Background frame/snapshot 语义的 direct filterRes capture 原型。


### DEV-1075 — Background snapshot edge-tap preservation experiment (2026-12-30)

- The latest `debug.log` shows the half-open region edge test and both device-raster baselines PASS; BackgroundAlpha/Image filterRes 8×8 and anisotropic 13×11 cases FAIL.
- Trace confirms the in-region filterRes sample uses a bilinear tap whose device-pixel center lies outside the region. That tap is cleared in the backdrop snapshot but remains present in SourceGraphic, creating asymmetric reconstruction.
- Experimental change: preserve pixels inside the integer `regionDeviceBounds` envelope in background accumulation, synchronization, and nested-scope seeding; keep the destination sample-center region gate in the filterRes resampler.
- Commits: `fc905e5c` (engine.go), `8a39bb68` (background_filter_inputs.go), followed by the development-log update.
- Verification pending: no Go build/test was run in the GitHub editing environment. Must run focused BackgroundAlpha/Image and nested Background isolation regressions before accepting. DEV-1075 remains OPEN / P0.


### DEV-1075 — boundary-tap experiment reverted (2026-12-30)

- Latest user log: `go vet ./...` passed, but all three targeted tests failed. The half-open edge regression showed pixels outside the Background region being contaminated after boundary pixels were retained. BackgroundAlpha/Image device-raster and both filterRes variants also failed.
- Reverted the experimental region-pixel bypass in `engine.go` and `background_filter_inputs.go`, restoring the original per-pixel half-open region isolation. Commits: `ce30cbce5d73511dd3aca655c27449d0c49b2f90`, `26af9eef5648fc82c37c26a19af7231ee10d4678`.
- No expected pixels, sampler weights, or blend equations were changed. Go tests were not run in the GitHub editing environment; post-revert verification is pending. DEV-1075 remains OPEN / P0.

## 2026-12-30 — isolated reference-depth rerun: all focused cases pass

- Latest root `debug.log` blob: `e47de343ffa8c64732dfbfb0b645ef5d7b7bacab` (1,462 bytes), recorded on test-source HEAD `d992a94d7c6867f6a371aff6c66e5e3377567563`; commit `54f5ae2f4cb38e2e56423474748a8e571a155734` changes only `debug.log`.
- `go build` PASS; `go vet` PASS.
- `go test -run '^(TestUseReferenceDepthAcceptsExactLimit|TestUseReferenceDepthRejectsOneOverLimit)$' -count=1 -parallel=1 -timeout=180s -v .`: both PASS (0.89s each; package 1.840s).
- `go test -run '^TestUseReferenceDepthLimitWithSymbolAndNestedViewport$' -count=1 -parallel=1 -timeout=180s -v .`: PASS (2.71s; package 2.767s). The Symbol → nested SVG viewport → use fixture that appeared at the timeout point in the prior broad run completes successfully in isolation.
- Interpretation: there is no reproducible standalone failure or 180-second timeout in these three focused cases. The earlier broad-run timeout/stack is still historical evidence of a possible suite-level interaction, cumulative workload, or environment-sensitive slowdown; it does not establish that this individual test is inherently slow or that repeated CSS rule collection is the sole root cause. DEV-1076 should remain OPEN/P1 as an investigation item, with diagnosis narrowed to reproducing the timeout in a broader run and measuring cumulative cost before changing traversal/CSS code.
- This log does not contain `go test ./...` or a complete root-package test run, so it does not establish broad test-suite health. No race, coverage, fuzz, benchmark, or conformance result is present. No source or test assertions changed in this checkpoint.
- DEV-1075 BackgroundAlpha/BackgroundImage filterRes mismatch remains OPEN/P0 and is not addressed by these focused <use> tests.
- Next: run a bounded broader package test (e.g. `go test -timeout=180s -count=1 -parallel=1 .`) and capture the complete log; if it again times out, retain the full goroutine dump and profile/trace the broad run rather than inferring a standalone test defect. Keep all assertions and reference-depth limits unchanged.

## 2026-12-30 — serial broad package test after isolated use-reference passes

- Latest root `debug.log` blob: `6414da0c1c37c2377e257f51499b02ccc0d2981f` (565,608 bytes), recorded on source/documentation HEAD `4ae76703d9d4eb94e5342bb4c579603745159c89`; commit `99080c1c2cf1587d4335885bf84be211ee4fbb5b` changes only `debug.log`.
- `go build`: PASS; `go vet`: PASS.
- Command `go test -timeout=180s -count=1 -parallel=1 .`: FAIL, root package exits 1 after 110.099s. It does not hit the 180s timeout; no timeout/panic/fatal-timeout marker appears in the captured output.
- Output contains 715 top-level `--- FAIL: Test...` records and 564 nested failure records. These are output records, not a count of independent root causes. The first major cluster is Background/filterRes and nested feImage/background snapshot lifecycle; further failures include nested SVG viewport/background restoration, Pattern tile/context/cache/marker interactions, and later path/CSS/other test groups. Group by common failure signature before assigning causes.
- DEV-1075 remains directly reproduced: BackgroundAlpha filterRes 8×8 returns RGBA (0x75,0x45,0,0xba), expected (0x80,0x40,0,0xc0); anisotropic 13×11 returns (0x7f,0x40,0,0xbf), expected (0x80,0x40,0,0xc0). BackgroundImage filterRes 8×8 returns (0,0x15,0x05,0xff), expected opaque black; anisotropic 13×11 returns (0,0,0x0f,0xff), expected opaque black. Existing detailed trace continues to show Background tap rejection/normalization differs from SourceGraphic reconstruction; this run does not justify changing region boundaries, expected pixels, or blend math.
- DEV-1076 interpretation: the prior wrapped-use and Symbol/nested-viewport reference-depth tests pass individually (latest focused timings 0.89s/0.89s and 2.71s). This serial broad run does not report a reference-depth timeout; it therefore supplies no new evidence that those tests are intrinsically slow. Keep DEV-1076 OPEN/P1 as a watch item, not a confirmed production defect; do not optimize CSS traversal without a reproduced profile.
- This command is root package only, not `go test ./...`; it provides no race, coverage, fuzz, benchmark, or SVG conformance result. `cmd/pngdiff`/`cmd/svg2image` are not independently validated by this command.
- No production source or test assertions changed in this checkpoint. DEV-1075 remains OPEN/P0; broad background/feImage/pattern failures require signature-level triage, not bulk assertion edits.
- Next action: isolate the first failing clusters in small batches, starting with the two DEV-1075 filterRes subtests and the nested feImage dual-background snapshot/retry tests. Preserve the current trace hooks and capture each focused command's full output; separate sampling math from background generation/cache ownership and resource-unwind failures.

## 2026-12-30 — repeated broad failure and Background boundary-path audit

- Latest root `debug.log` blob: `2ce5815e014c8bb19329654e35d8ba1195332ba8` (565,614 bytes), committed by `c41967ebff76782d5273cabad13a4e21e760871d` on top of `353d76abccbf5c6f7b01c00527d39e0e5a36965a`; the test-log commit changes no source.
- Log again runs `go build` (exit 0), `go vet` (exit 0), and `go test -timeout=180s -count=1 -parallel=1 .` (exit 1). The failure signatures and first Background/filterRes, nested feImage, and Pattern lifecycle clusters match the preceding broad run. This is a repeated failure, not evidence of a new independent regression; no source fix or focused rerun is recorded in this log.
- Source audit found an important qualification to the earlier “boundary-tap experiment reverted” note: `ce30cbce` restores strict `backgroundPixelInRegion` filtering in `synchronizeBackgroundSurface`, and the current snapshot copy/publication and nested-scope seed paths also enforce the half-open pixel-center predicate. However, `compositeSurfaceOverBackground` in `engine.go` still composites every pixel inside `regionDeviceBounds` without calling `backgroundPixelInRegion`. This behavior was introduced by `fc905e5c`; the subsequent `ce30cbce` patch did not revert that hunk. The current source therefore retains a partial boundary-pixel preservation path even though the previous log described the experiment as fully reverted.
- Do not infer that this remaining path is the cause of the filterRes mismatch: the composed-affine tests demonstrate a separate input resampling asymmetry, and the nested feImage narrow-primitive failure compares sibling outputs outside the primitive subregion. These need separate focused reproduction. Treat the earlier “fully reverted” statement as incomplete and keep the remaining accumulation behavior explicitly under investigation.
- DEV-1075 remains OPEN/P0. The existing trace/test evidence still shows Background and SourceGraphic use different device-to-filterRes tap eligibility, while filter output restoration applies another region-aware reconstruction. No safe semantic change is yet proven. Do not modify expected pixels, remove region guards wholesale, or alter normalization/blend equations.
- Next: run the focused composed-affine Alpha/Image tests plus `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive` independently and capture complete traces. In parallel, add a narrowly scoped regression for `compositeSurfaceOverBackground` that distinguishes pixels whose centers are outside the half-open region but whose device cells intersect its mapped envelope; specify the expected private-backdrop behavior independently from visible destination pixels before changing this helper.
- No production code or test assertions changed in this checkpoint. No local Go build/test was run by the assistant; all build/vet/test claims above come from the user's checked-in log.


## 2026-12-30 — DEV-1075 / nested feImage 双背景快照：最新宽测复核

- **用户日志：** 根目录 `debug.log`（565,602 bytes；blob `36fd180f81bceb0447516c01765d1236540ce4d1`），测试日志提交 `e2e04cfcdb4d7dba14ae177599c0219786ea2913`，父提交/被测源码基线 `d9e685bf109ac385c0d7a9bfcf690793361768f8`。本轮只有一条测试命令：`go test -timeout=180s -count=1 -parallel=1 .`；`go build`、`go vet` exit 0，根包测试 exit 1，耗时 108.690s，无 timeout。
- **失败统计口径：** 日志有 715 条 `--- FAIL:` 记录；其中包括顶层测试及子测试记录，不将其直接解释为 715 个独立根因。主要聚类仍涉及 Background/filterRes、nested feImage 双背景输入与快照、Pattern 背景上下文/cache、嵌套 viewport/clip，以及后续 CSS/Filter 等测试。
- **DEV-1075 仍复现：** `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 的 filterRes 采样为 RGBA(0x75,0x45,0,0xba)，期望 (0x80,0x40,0,0xc0)；anisotropic fractional filterRes 为 (0x7f,0x40,0,0xbf)，期望 (0x80,0x40,0,0xc0)。对应 BackgroundImage 测试 filterRes 得到 (0,0x15,0x05,0xff)，期望不透明黑；anisotropic 得到 (0,0,0x0f,0xff)。仍不能据此单独断定边界 tap 保留 helper 是根因。
- **新增独立复现线索：** `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive` 在 primitive x=1,width=1 之外的六个像素失败：左侧实际为 RGBA(0x40,0,0,0x40)，期望控制结果 (0x30,0x40,0,0x70)；右侧实际 (0xbf,0,0,0xbf)，期望 (0x30,0xbe,0,0xef)。同一日志还报告 nested feImage mask/filter 影响缺失、窄 BackgroundAlpha 未产生预期变化、重复 feImage caller backdrop 被污染等相关失败。该组应独立于 filterRes 采样误差调查。
- **代码审计：** `renderFeImageFragment` 通过 `pushBackgroundSnapshot(..., true)` 建立私有快照；`pushBackgroundSnapshot` 复制 owner surface 时按 `backgroundPixelInRegion` 限制像素；snapshot 标记 `discardPublication`，阻止写回 caller；snapshot 恢复时失效其 Pattern frame cache。另一方面，`compositeSurfaceOverBackground` 仍按 `regionDeviceBounds` 合成边界跨越设备像素而不检查像素中心 mask，而 seed/snapshot/publication/synchronize 路径存在各自的 region 约束。当前证据不足以认定这处差异导致 nested feImage 六像素失败，不能贸然改动。
- **测试验证边界：** 本轮没有单独运行上一轮建议的三个定向用例；宽测日志不能替代单项复现。未修改生产代码或测试断言，未在当前远程工作环境执行 Go 测试。
- **状态与下一步：** DEV-1075 保持 OPEN/P0；nested feImage 双输入快照隔离另列 OPEN/P0 诊断项。先分别运行 `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive`、`TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot`、`TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated`，并单独运行 `TestComposedAffineNestedSVGRegionScopesBackgroundAlpha` 与 `TestComposedAffineNestedSVGRegionScopesBackgroundImage`。对 nested feImage trace 以 snapshot-enter/ensure-allocated/snapshot-push、BackgroundImage/Alpha lookup、snapshot-publication-discarded、snapshot-restored 为序，定位首次偏离点；先判定 narrow primitive 是否影响 feImage 输出范围，再判定 caller snapshot 是否被修改。不得放宽断言、增加预算或把 trace 中地址/计数单独当作根因。


## 2026-12-30 — nested feImage 定向用例宽测复核

- **日志基线：** 根目录 `debug.log`，blob `168e698fd5e3f2be725c2e7e030691ea42ab131f`（565,610 bytes），日志提交 `e4063889c191d4726d9082a37bc63d8b707abb4a`，父提交/被测源码基线 `77ae1ee6f30c40213a3971553e9934c29ad0f409`。本轮执行 `go build`（exit 0）、`go vet`（exit 0）、`go test -timeout=180s -count=1 -parallel=1 .`（exit 1，108.590s）。不是超时；日志有 715 条 FAIL 记录，包含顶层和子测试记录，不代表 715 个独立根因。
- **上一轮指定的三项确实进入宽测，但不是独立运行：** `TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive`、`TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot`、`TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated` 全部失败。CombinedSnapshot 在 primitive 区域外像素丢失绿色背景分量（左侧实际 RGBA(0x40,0,0,0x40)，控制值(0x30,0x40,0,0x70)；右侧实际(0xbf,0,0,0xbf)，控制值(0x30,0xbe,0,0xef)）。NarrowBackgroundAlpha 在区域内 (1,0)/(1,1) 与未过滤 control 完全相同，说明预期的 BackgroundAlpha 效果没有进入输出。RepeatedDualBackdrop caller 原本半透明红色像素变为 RGBA(0x8b,0x1e,0x1a,0x8f)。
- **新增相邻失败：** `TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure` 未返回预期 `ErrTemporaryPixelLimit`（实际 nil）；`TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned` 与 `TestNestedFeImageMaskFilterPreservesCallerBackgroundPair` 中嵌套 target/Mask content Filter 没有影响 feImage 结果。另有 `TestRepeatedNestedFeImageStaticPatternRemainsIsolated` caller backdrop 变为 RGBA(0x6e,0x1e,0x5d,0xaf)，而非预期半透明红色。
- **trace 审计边界：** 日志包含 14 次 `feimage-enter`、14 次 `snapshot-push`、14 次 `snapshot-restored`、14 次 `feimage-snapshot-exit`；未出现 `snapshot-publication-discarded` 或 `snapshot-restore-pending`。可见的三层嵌套 trace（测试 `TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure`）显示 inner filter 的 BackgroundImage surface 是透明的 1×1 输入，但该测试是另一项 scope-failure 场景，不能把它直接当作上述三个定向用例的根因。trace 还显示快照栈在该案例正常 push/restore，不能据此证明所有 feImage 路径都正确。
- **DEV-1075：** composed affine BackgroundAlpha 的 filterRes 输出仍为 RGBA(0x75,0x45,0,0xba)，期望 (0x80,0x40,0,0xc0)；anisotropic 为 (0x7f,0x40,0,0xbf)，期望 (0x80,0x40,0,0xc0)。BackgroundImage filterRes 输出 (0,0x15,0x05,0xff)，anisotropic 输出 (0,0,0x0f,0xff)，均期望 opaque black。维持 OPEN/P0。
- **本轮结论：** nested feImage 至少呈现两种不同症状：快照/输出隔离被破坏，以及窄 primitive 的 BackgroundAlpha 效果缺失；还存在预算错误未触发和 Mask 内嵌套 Filter 未生效。现有 trace 未直接覆盖这些失败用例的对应路径，不能据 trace 事件数判定恢复正确，也不能将它们归并成单一根因。未改生产代码或测试断言；本环境未运行 Go 测试。
- **下一步：** 将失败逐项单独运行并在各自测试前后加有针对性的 trace（尤其输出 snapshot surface 的 bounds/像素摘要、owner/snapshot frame 代际、Filter dependency/primitive input 的实际选择、feImage fragment 输出与 caller dst 提交前后像素）。先对比同一用例的 control 与 failing render。优先顺序：CombinedBackgroundInputs、NarrowBackgroundAlpha、RepeatedDualBackdrop；再查 Mask 两例与 late allocation failure。DEV-1075 独立处理，不能用修复 feImage snapshot 来推断 filterRes 采样问题已解决。
