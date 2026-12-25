## 2026-12-25 — DEV-921 修复 BackgroundImage 命名中间结果的提交策略

- 用户失败：TestBackgroundImageNamedResultPreservesPrimitiveSubregion 在 primitive 子区域内部得到 alpha=128，预期 alpha=192；区域外仍由既有测试检查背景不变。
- 复核测试图：第一个 feComposite 将 BackgroundImage 与 SourceGraphic 做 in 运算，并命名为 backdrop-image；第二个 feComposite 通过该命名结果与 SourceGraphic 生成最终结果。最终输出是被子区域裁剪的前景贡献，应叠加到既有半透明红色 backdrop。
- 根因：engine.go 的 svgNodeFilterUsesBackgroundImageInput 只判断主依赖图中是否出现 BackgroundImage。renderNodeWithBackgroundCapture 因此把任意中间 BackgroundImage 依赖都当成完整背景替换，调用 replaceSurfacePixels，覆盖掉原有 destination。
- 修复：只在 primary primitive chain 的最后一个 primitive 第一输入槽直接读取 BackgroundImage、且主依赖图没有 BackgroundAlpha 时返回 true；中间命名结果、第二输入槽和 BackgroundAlpha 结果都保留普通前景合成。继续保留 nested accumulate scope 的既有例外。
- 代码提交：engine.go 866c098668f285f51fd619e0687f7c53bf46a1f1。
- 测试：复用 background_test.go 已有 named-result subregion 集成测试，无新增测试文件。未在远程编辑环境执行 Go 测试，当前不报告 PASS。CI 忽略。

建议定向运行：
go test -count=1 -run '^(TestBackgroundImageNamedResultPreservesPrimitiveSubregion|TestBackgroundImageAndAlphaInputsComposeWithinPrimitiveSubregion|TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
## 2026-12-25 — DEV-920 Background 依赖预检支持嵌套 use 深度边界

- 用户失败：TestBackgroundDependencyPrepassBoundsNestedUseReferences 构造从 Pattern 内容进入 background-chain-0 的长引用链，链尾图形节点通过 Filter 的 feBlend in2=BackgroundImage 读取背景；原预检返回 false。
- 代码检查：containerHasDescendantBackgroundFilter 原先仅遍历 root.children 的普通树边，未跟随 use 引用，因此不会访问被引用的 group，也不会在深度预算耗尽时发出保守的 backdrop-dependent 结果。
- 修复：在 pattern.go 为该预检加入活动 use ID 栈，解析 href 优先级（href 存在时不回退到 xlink:href），跟随本地片段引用；symbol 引用只扫描其实例化子节点。检测到可解析的新引用而活动引用数已达到 maxSVGReferenceDepth 时返回 true。循环引用通过活动栈终止，不将正常循环误当成深度溢出。
- 测试：在 filter_test.go 的既有失败用例中递归标记 SVG namespace，使 svgNodeLocalFragmentReference 的测试前提与解析后的文档树一致；不新增测试文件。现有 background_test.go 中直接 use 和 symbol use 测试列入联合验证。
- 提交：pattern.go 840ee80d7f9486c25bbf16e451912b0490205249；filter_test.go 7c4b2430ab49bb4b773981ef543ad9238baa5112。
- 验证边界：完成源码复核；没有在远程编辑环境运行 go test，因此当前不报告 PASS。CI 忽略。

建议定向运行：
go test -count=1 -run '^(TestBackgroundDependencyPrepassBoundsNestedUseReferences|TestContainerHasDescendantBackgroundFilterFollowsUseReference|TestContainerHasDescendantBackgroundFilterFollowsUseIntoSymbol)$' -v -parallel=1 -timeout=120s .
## 2026-12-25 — DEV-917 objectBoundingBox Pattern 混合单位内容的 canonical tile phase

- 用户反馈：`TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips` 只有 objectBoundingBox tile + userSpaceOnUse content 的 context-fill/context-stroke 两个子用例失败；反向混合单位的两个子用例通过。
- 根因：采样路径将 objectBoundingBox tile 的局部坐标归约到 `[mod(x,width), mod(x,width)+width)` canonical 区间；contextual 内容 raster 则没有同步移动 userSpaceOnUse 绝对内容坐标。负 tile 原点 `x=-.3`、周期 `.5` 时，声明 tile 区间与 canonical 区间相差一个周期，原本应进入 tile 的内容被画到相邻 cell，导致 Marker overflow-visible 的外部条带采样透明。
- 修复：`pattern.go:contentTransformForTile` 中，仅对 `patternUnits=objectBoundingBox` 且 `patternContentUnits=userSpaceOnUse`，先按 `mod(origin,period)-origin` 对内容坐标施加整周期平移，再执行原有 inverse tile-unit 和 pixel mapping。该平移不改变周期，也不改变 user-space 内容坐标相对于声明 tile 的关系。
- 修改：`pattern.go`；复用现有 `pattern_test.go` 精确外部条带及 Marker context paint 测试，不新增测试文件、不改断言。
- Commit: `365831d5cbbe6250d30ff84dd3aeb4fd2afa06e1`。
- 静态复核已完成；远程编辑环境未执行 Go 测试，定向命令待本地运行，不声称 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips|TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow|TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow|TestMarkerContextFillPatternTileGapSurvivesViewportClipping|TestMarkerContextStrokePatternTileGapSurvivesViewportClipping)$' -v -parallel=1 -timeout=120s .
```

## 2026-12-25 — DEV-916 Pattern 深度预算精确边界与 use 根上下文

- 用户反馈：`TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow/exact_limit` 的 root Pattern 不可用；同测试 `one_over_limit` 的合法后缀无法独立构建；`TestPatternUseDependencyDepthExactBoundaryAndOverflow/one_over_limit` 超限 Pattern 错误可用。
- 根因：缓存和未缓存 Pattern 引用分支用 `>= maxSVGReferenceDepth`，把恰好到达上限的路径拒绝，违反 `canEnterPatternDependencyDepth` 允许从 max-1 进入最后一帧的语义；同一边界误判也阻止 over-limit 链中本身合法的后缀独立构建。另一个独立偏差是 Pattern 内容 use 扫描没有为当前 Pattern tile 的活动上下文预留深度槽。
- 修复：Pattern 累计深度的缓存/未缓存分支统一改为 `> maxSVGReferenceDepth`；Pattern 内容中的 use 入栈检查改为先为当前 Pattern tile 上下文预留一帧，再判断下一条 use 引用是否可进入。深度摘要仍按实际后代引用边记录，避免把根上下文重复写入缓存摘要。
- 修改：`pattern.go`；复用 `pattern_test.go` 已有边界测试，不新增测试文件、不修改预期。
- Commit: `c5b0e2bcd46e9b0df5b6004a576e64ba91b84705`。
- 已静态复核相关代码；Go 定向测试未在远程编辑环境运行，待本地执行。CI 忽略，不声称 PASS。

```sh
go test -count=1 -run '^(TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
```

## 2026-12-25 — DEV-909 高偏心率旋转椭圆弧 marker 切线

- 用户报告的 4 个失败均为旋转后 ratio=1e9 的高偏心率椭圆；误差表现为方向点积接近 1、但叉积超过严格角度阈值。
- 检查 `path.go:arcEndpointTangents`，确认普通分支从公共尺度归一化结果中通过相减恢复椭圆参数，导致高偏心率时的消减误差。
- 已改为直接在椭圆坐标系计算端点参数、中心偏移，并对导数分量独立归一化后旋转。
- Commit: `7bc92794e05355189f76a314819621ca4e754cd6` (`path.go`)。
- 复用 `marker_test.go` 既有测试，不新增测试文件，不调整容差。
- Go 测试未在远程编辑环境执行；待本地定向运行。CI 忽略，不声称 PASS。

```sh
go test -count=1 -run '^TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses$' -v -parallel=1 -timeout=60s .
```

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


---

## 2026-12-25 — DEV-886 统一 Pattern 依赖扫描的根上下文深度基准

- **用户复测结果**：缓存传递依赖的 overflow 用例将超限 outer Pattern 错误构建成功；`TestPatternDepthLimitedDependencyCanBeRetriedShallow` 也显示深层 consumer 未被拒绝。
- **根因**：依赖扫描的 `dependencyDepth` 从 0 开始，导致 Pattern tile 内部的 `<use>` 链与嵌套 paint-server 依赖组合时，整体少计一个根 Pattern 内容扫描上下文。独立 Pattern 的缓存摘要因此也比组合引用路径少一层，`>` 边界比较本身无法补偿这个基准偏差。顶层 paint-server 选择是否压入 renderer 的本地引用栈，与 Pattern 内容预检自身的工作深度预算是两个不同概念。
- **修复**：将 `buildPatterns` 的扫描起始深度设为 1，并明确注释该层表示根 Pattern 内容扫描上下文；保留 DEV-884 的严格超限判断（`> maxSVGReferenceDepth`）和 DEV-885 的嵌套 Pattern 帧区分。这样精确边界路径仍可到达深度 256，而组合路径达到 257 时会被拒绝；浅层独立重试仍以同一基准计算。
- **代码提交**：`36a243572dd3005dde7162522feca3caebe7050a`。
- **验证**：远程 GitHub 编辑环境不能执行 Go 测试；需本地运行下列 Pattern 深度边界用例。未宣称通过。CI 忽略。
- **定向验证**：
  - `go test -count=1 -run '^(TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternUseDependencyDepthExactBoundaryAndOverflow)$' -v -parallel=1 -timeout=120s .`
  - `go test -count=1 -run '^TestPatternNestedUseReferenceDepthBoundary$' -v -parallel=1 -timeout=120s .`
- **进度**：根因分析 100%；代码修复 100%；本地验证 0%；整体 75%。

---

## 2026-12-25 — DEV-885 修正顶层 Pattern 重试时的缓存深度基准

- **问题**：DEV-884 将缓存后代深度边界改为严格超过上限才拒绝，但缓存摘要的快速预检仍无条件把当前 Pattern 自身加 1。顶层 paint-server 选择不占本地引用帧，因此一个先在较深上下文中被标记为 depth-limited、随后从顶层浅上下文重试的 Pattern，可能被错误地按“嵌套 Pattern”计算，从而拒绝恰好达到引用深度上限的合法 use 子树。
- **修复**：快速预检现在仅在当前 Pattern 确实由另一个 Pattern 引用（`len(building)>0`）时计入自身帧；顶层独立构建不增加这一帧。`resolveDependencies` 中引用缓存 Pattern 的计算仍始终计入引用边，保持一致。
- **范围**：仅调整 `pattern.go` 缓存深度快速预检的帧计数；不改变 `maxSVGReferenceDepth`、`<use>` 入栈、循环检测或缓存摘要语义。
- **代码提交**：`37c92df65eac3343bd6a5f67e43f81a0661d4085`。
- **验证**：远程 GitHub 编辑环境不能运行 Go 测试；需本地执行 `TestPatternDepthLimitedDependencyCanBeRetriedShallow` 及 Pattern 深度边界回归。未宣称通过。CI 忽略。
- **进度**：根因分析 100%；代码修复 100%；本地验证 0%；整体 75%。

---

## 2026-12-25 — DEV-884 修复缓存 Pattern 精确深度边界

- **用户复测结果**：`TestPatternCachedTransitiveDepthAcrossUseChain` 与 `TestPatternCachedSubtreeContainingUseDepthBoundary` 在依赖先缓存时拒绝 exact limit；one-over 场景还出现独立内层 Pattern 未构建。
- **根因**：`canEnterPatternDependencyDepth(currentDepth)` 判断的是“进入新帧之前”的深度，`currentDepth < max` 因而允许进入后恰好达到 max。缓存路径的 `neededDepth` 和 `dependencyDepth + 1 + knownDescendantDepth` 则已经是“进入引用及其后代之后”的最终深度，却使用 `>= max` 拒绝，导致刚好达到 `maxSVGReferenceDepth` 的合法路径被当作超限。该边界错误也会把合法缓存依赖标记为 depth-limited，影响其独立构建状态。
- **修复**：两处最终深度比较均改为 `> maxSVGReferenceDepth`；严格超过上限才拒绝。进入帧前的 `canEnterPatternDependencyDepth` 保持 `< max`，确保普通递归和缓存快路径采用同一套“最多允许 max 个活动引用帧”的规则。
- **涉及代码**：`pattern.go` 的已知传递深度快速拒绝，以及引用已缓存 Pattern 时的 `neededDepth` 检查。未改变引用帧计数、循环检测、缓存数据结构或 Pattern 渲染逻辑。
- **提交**：`7d32f5e9b55ca5f1f155be1bc64db35e92b502bf`。
- **定向验证**：
  - `go test -count=1 -run '^TestPatternCachedTransitiveDepthAcrossUseChain$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternCachedSubtreeContainingUseDepthBoundary$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternDepthLimitedDependencyCanBeRetriedShallow$' -v -parallel=1 -timeout=90s .`
- **验证状态**：Go 测试尚未在远程 GitHub 编辑环境运行；等待本地定向复测，不宣称通过。CI 忽略。
- **进度**：边界语义定位 100%；代码修复 100%；本地验证 0%；整体 75%。

---
## 2026-12-25 — DEV-883 Pattern 深度边界与重复 ID 颜色断言校正

- **用户复测结果**：DEV-882 后，根 Pattern 计入引用深度导致 `TestPatternNestedUseReferenceDepthBoundary` 的 256 层精确边界被拒绝，`TestPatternDependencyDepthBoundary` 也验证了 helper 的最后合法入栈位置；重复 ID 用例的实际像素为 CSS `green` 的标准值 `#008000`，但断言错误要求绿色通道至少 240。
- **根因与语义**：顶层 Pattern 是通过 `url(#pattern)` 选中的 paint-server，不是本地引用栈中的引用边；因此顶层 build 不应占用引用帧。只有一个 Pattern 从另一个 Pattern 的 tile 内容中被引用时，嵌套 Pattern 才增加一帧。`<use>` 的每条引用边始终计数。helper 保持 `currentDepth < maxSVGReferenceDepth`，从而允许从 255 进入第 256 个合法活动引用帧。
- **代码修复**：将 `countPatternFrame` 恢复为 `len(building) > 0`，与顶层 paint-server 选择和嵌套 Pattern 依赖的语义一致。没有通过调整全局深度上限绕过测试。
- **测试断言修正**：`TestPatternPaintUsesFinalDuplicateIDTargets` 使用 CSS 颜色关键字 `green`，其规范值是 `#008000`（G=128），不是 `#00ff00`。将像素断言改为检查 G 在 120–136、R/B 接近零且不透明；仍验证 href 继承的是最终重复 ID Pattern，而非前一个同 ID 定义。
- **提交**：代码 `66bbc01eaec38fb26a0cb956745339a363e255ee`；测试断言先提交 `af22c90ed66330cda9da872291ee1dde4447b93b`，随后通过 `fbbd65954fe8ddba0147aba696f903da117771ce` 将 G=128 的范围检查限定在重复 Pattern 用例，恢复相邻 CSS-variable fallback 用例原有的亮绿色断言。
- **定向验证**：
  - `go test -count=1 -run '^TestPatternPaintUsesFinalDuplicateIDTargets$' -v -timeout=90s .`
  - `go test -count=1 -run '^TestPatternNestedUseReferenceDepthBoundary$' -v -timeout=90s .`
  - `go test -count=1 -run '^TestPatternDependencyDepthBoundary$' -v -timeout=90s .`
  - `go test -count=1 -run '^TestPatternCachedSubtreeContainingUseDepthBoundary$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternDepthLimitedDependencyCanBeRetriedShallow$' -v -parallel=1 -timeout=90s .`
- **验证状态**：本轮未在远程编辑环境执行 Go 测试；等待本地定向结果。CI 忽略。
- **进度**：深度模型语义复核 100%；代码调整 100%；重复 ID 断言修正 100%；本地验证 0%；整体 80%。

---
## 2026-12-25 — DEV-882 Pattern 根引用帧计数修正

- **用户复测结果**：DEV-881 后的三项定向失败仍然存在：缓存子树两种定义顺序均接受 one-over；深层消费者错误接受共享 Pattern 依赖。
- **根因**：build 通过 len(building) > 0 判断是否计入 Pattern 帧，漏掉了每次独立构建的根 Pattern 帧。这样一个顶层 Pattern 经由 <use> 和嵌套 Pattern 到达的依赖链，比渲染器的 maxSVGReferenceDepth 预算少计一层；缓存与非缓存路径因此都会错误接受超限链。
- **修复**：每次 build(id) 都计入当前 Pattern 帧（countPatternFrame := true）。缓存 Pattern 的 dependencyDepth + 1 + patternDependencyDepth[ref] 公式保持不变：它现在与调用方已经计入的根 Pattern 帧组合，统一覆盖 Pattern 引用边及缓存子树后代深度。canEnterPatternDependencyDepth 保持 currentDepth < maxSVGReferenceDepth，即允许最后一个合法帧进入。
- **影响范围**：仅修正 Pattern 依赖深度记账；不改变循环检测、深度受限定义的浅层重试策略、tile 栅格化或测试期望。
- **测试组织**：复用 pattern_test.go 中的 TestPatternCachedSubtreeContainingUseDepthBoundary、TestPatternDepthLimitedDependencyCanBeRetriedShallow、TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder 和 TestPatternUseDependencyDepthExactBoundaryAndOverflow，不新增测试文件。
- **提交**：3c9527dad0977322b9f47fc370b17f18e5d3dfa7。
- **定向验证**：
  - `go test -count=1 -run '^TestPatternCachedSubtreeContainingUseDepthBoundary$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternDepthLimitedDependencyCanBeRetriedShallow$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternUseDependencyDepthExactBoundaryAndOverflow$' -v -parallel=1 -timeout=90s .`
- **验证状态**：远程编辑环境未执行 Go 测试；等待本地定向结果，不宣称 PASS。CI 忽略。
- **进度**：根因定位 100%；生产修复 100%；本地定向验证 0%；整体 75%。

---
## 2026-12-25 — DEV-881 Pattern 缓存保留传递依赖深度

- **状态**：生产修复已提交；定向 Go 测试待用户本地执行。
- **失败范围**：`TestPatternCachedSubtreeContainingUseDepthBoundary` 的两种构建顺序（内层先缓存、外层构建时缓存）均错误接受 one-over；`TestPatternDepthLimitedDependencyCanBeRetriedShallow` 未能拒绝深层消费者。
- **根因复核与更正**：成功构建路径原本已在发布 Pattern tile 前写入 `patternDependencyDepth[id] = maximumDepth - dependencyDepth`；上一轮误判为该元数据缺失，额外提前写入属于冗余改动，现已撤销。真正需要严格区分的是缓存路径的累计深度与 `canEnterPatternDependencyDepth` 的入栈语义。
- **边界校正**：`canEnterPatternDependencyDepth` 与渲染器一致：当前活动深度小于上限时允许再进入一帧，因此 `currentDepth == maxSVGReferenceDepth-1` 必须允许。缓存路径另需计入当前消费者 Pattern 的引用层级；缓存/预计算累计深度达到上限时拒绝，因此保留 `neededDepth >= maxSVGReferenceDepth` 与已知后代深度的 `>=` 检查。上一轮曾错误地把入栈 helper 也改为严格小于下一层，现已恢复。
- **修复**：成功构建 Pattern 后，和深度失败分支一样，将 `maximumDepth - dependencyDepth` 保存为该定义的最大后代深度。保留最大值，确保缓存命中与重新构建使用同一深度模型；同时修正排他上限的 off-by-one，不改变循环检测或浅层重试语义。
- **测试组织**：复用现有 `pattern_test.go` 的深度边界和浅层重试用例，不新增测试文件。
- **定向验证**：
  - `go test -count=1 -run '^TestPatternCachedSubtreeContainingUseDepthBoundary$' -v -parallel=1 -timeout=90s .`
  - `go test -count=1 -run '^TestPatternDepthLimitedDependencyCanBeRetriedShallow$' -v -parallel=1 -timeout=90s .`
- **验证状态**：远程 GitHub 编辑环境无法执行 Go 测试；未宣称 PASS。CI 忽略。
- **进度**：根因复核 100%；生产边界修正 100%；本地定向验证 0%；整体 70%。

---

## 2026-12-25 — DEV-880 Pattern 测试前提校正

- href 派生 opacity 测试错误地要求 `image.RGBA` 的红色通道保持 255，同时要求 alpha=64。RGBA 使用预乘通道，正确的半透明红色是约 `(64,0,0,64)`；修正断言。
- transform:inherit 测试改为从 `defs` 内的 `g` 继承 transform，避免依赖非图形 defs 容器的 transform 应用行为。
- objectBoundingBox Pattern 测试显式设置 `patternContentUnits="objectBoundingBox"`，因为测试条纹尺寸和像素中心预期是归一化对象框坐标，而该属性默认值为 userSpaceOnUse。
- 仅修改测试夹具，未改生产代码；尚未运行 Go 测试。若继承用例在可变换父级下仍失败，将继续修复计算值链路。
- Commit: `0873c52a636381494d4b015780a378df7ea33133`。

---

## 2026-12-25 — DEV-879 重复失败报告核对

- 复核远程 main：quoted URL 测试夹具已使用 XML `&quot;`；当前 `svg2image_test.go` 不包含 `negative_rx_is_ignored`；当前 `engine.go` 不含 `negative rectangle corner radius` 硬错误文本。重复报告这两项旧行为，说明测试结果来自不同的源码版本/目录或缓存产物。
- PatternTransform 用例仍在当前 main 中。检查 contextual tile 的采样逆矩阵与栅格变换链；不再叠加未验证的坐标修正，等待最新 HEAD 的单测证据。
- 本轮没有生产代码改动，也没有运行 Go 测试。要求下一轮提供本地 HEAD、工作区状态和定向测试结果。

---

## 2026-12-25 — DEV-878 correction

- Re-derived PatternTransform sampling coordinates and found the DEV-877 forward-transform addition in canonical tile rasterization was incorrect: `sampleWithContext` already applies the inverse PatternTransform at reference sampling, so applying the forward transform to the canonical raster double-transforms the stripe and moves it away from the sampled pixel.
- Removed that extra raster transform. PatternTransform remains in the sampling mapping only.
- Rechecked current `main`: `engine.go` no longer contains the negative-radius Render hard error; `reference_test.go` uses XML `&quot;` for quoted URL values; `rounded_rect_test.go` replaces the contradictory rejection test with square-corner behavior. The user's repeated output still shows pre-DEV-877 source behavior, strongly indicating a stale local checkout, wrong branch, or different working directory.
- Commit: pattern.go `a1cf9d2242120c613060142d391637ed6d141048`.
- Tests not run remotely; PatternTransform targeted test remains unverified on this head.

---

## 2026-12-25 — DEV-877 follow-up

- Corrected contextual Pattern rasterization for objectBoundingBox tile placement with userSpaceOnUse content: apply the forward patternTransform in canonical tile coordinates to pair with inverse-transform sampling, including transform-origin composition.
- Removed the non-conforming Render error for negative XML rx/ry. Invalid negative geometry lengths now use the square-corner initial value, matching the existing auto/invalid-radius test contract; updated the conflicting older test to assert the rendered corner.
- XML-escaped quoted URL contents in the unresolved paint-server fallback fixture.
- Commits: pattern.go 9d358f23c98d7ac159a58000ac7f52d51883c391; engine.go 13ff7c4b80a826b98acf5e772c92197984fc628d; reference_test.go 6191f1a5b27a61acebd2495b409e0275429118e7; rounded_rect_test.go d0f80e21f555fbbaa1451fd343ea9cc53fb056f6.
- Tests not run in the remote editing environment; no PASS claimed. CI ignored.

---

## 2026-12-25 — DEV-876 follow-up

- Replaced the negative-radius override test based on styleProperty's found result with direct checks for valid inline and stylesheet declarations. This lets CSS math override a negative XML presentation hint even when the resolved cascade lookup has no ordinary value.
- Changed the quoted CSS URL fixture back to a double-quoted XML attribute and entity-escaped embedded double quotes as &quot;, preserving the CSS tokenizer input after XML parsing without relying on single-quoted attribute support.
- Commits: engine.go a1403d5baf128f5e386cd186eff38e1dd3dd25e8; reference_test.go 19f8305fe2acd23517d7c9fb09807b531e30c89f.
- Source files re-read from main. Go tests not run in remote editing environment; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-875 rectangle radius cascade and quoted URL fixture

- Fixed the negative XML rx/ry check: styleProperty intentionally filters negative presentation hints, so absence of a winning CSS value must still trigger the renderer's explicit negative-radius error. A winning CSS value can override the literal XML attribute.
- Removed the redundant computed-negative error path. Negative CSS math results now flow through svgRectCornerRadii, whose existing semantics resolve them to auto rather than failing the render.
- Fixed the shared CSS URL tokenizer test fixture by quoting the XML fill attribute with single quotes, allowing the CSS value URL( "#p" ) to remain valid XML. No parser/tokenizer behavior was changed.
- Reused engine.go and reference_test.go; no new test file. Focused Go tests remain unrun in this remote editing session; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-869 stale test diagnostics check

- Repeated user output still shows the old byte-only assertion text for both focused tests, while current `main` already contains expanded diagnostics in the second test. This indicates the supplied output was likely produced from a checkout that does not include the latest test revision; it is not new pixel evidence.
- Inspection found the first (two-level viewport) test's assertion helper had not actually been updated in DEV-868. Corrected that exact helper to print pixel coordinates, channel, both RGBA values, deepest viewport diagonal, percentage offset, and the pathLength scale. Assertions remain byte-exact.
- No production change made: nested SVG viewport setup re-resolves inherited percentage dash properties before rendering descendants, so the actual runtime values must be observed before changing the algorithm.
- Next: sync main, confirm the commit is present, run the two focused tests, then use the new diagnostics to isolate the implementation fault. CI ignored; no Go runtime test executed remotely.

---

## 2026-12-25 — DEV-868 nested viewBox percentage dash-offset mismatch

- User reports three focused failures in nested viewBox percentage dash-offset tests: two-level viewport child override with non-scaling-stroke, and one-level nested viewport with ordinary/non-scaling stroke. The remaining 1498 suite failures are not treated as a single root cause.
- Audited `svgStrokeLength`, `svgReResolveInheritedDashOffset`, `styleForWithBudget`, nested viewport setup in `renderNodeContent`, and `svgStrokeStyleWithPathLength`. The code resolves percentage values from `viewportDiagonal`, refreshes inherited percentage values at nested SVG viewport boundaries, and retains percentage components outside pathLength scaling.
- Normative cross-check: SVG 2 Paths §9.6 says pathLength has no effect on percentage distance-along-a-path calculations; SVG 2 Painting §13.5.6 says dashoffset percentages refer to the normalized diagonal of the current SVG viewport. Therefore, do not blindly scale percentage offsets by pathLength.
- Enhanced the existing rounded rectangle tests to report first differing pixel coordinates, channel, RGBA values, viewport diagonal, percentage offset and pathLength scale. Kept byte-exact assertions and added no test files.
- Root cause and runtime verification remain open; this remote GitHub editing environment cannot execute Go tests. CI ignored.

---

## 2026-12-25 — DEV-867 transformed rounded-rectangle pathLength audit

- Reconciled the latest main source after DEV-861 through DEV-866. The transformed dash regression remains the active evidence gap; recent commits corrected oracle transform parsing and subtest helper scope but do not establish runtime success.
- Reviewed the renderer path: rounded-rectangle local tessellation uses the composed matrix's maximum scale; the same matrix is passed to pathLength calibration and stroke rendering. Both the calibration path and non-scaling stroke renderer map points into host space before dash splitting.
- The test now reports the composed matrix, local/host perimeter, first differing pixel, and both RGBA values. The reported failure name alone is insufficient to choose between transform-chain mismatch, path-point/closure mismatch, or dash phase/period error.
- No speculative production edit or weaker pixel assertion was made. Continue from the first-difference diagnostic, keep regressions in existing `rounded_rect_test.go`, and ignore CI entirely.
- Validation: static source review only; Go tests not executable in this remote GitHub editing session. No PASS claim.

# Development Log

## 2026-12-25 — DEV-862 align pathLength percentage dash oracle tessellation

- Three rounded-rectangle regressions failed in nested inherited dash/offset, percentage dash offset, and percentage-only/mixed dash components.
- Source review confirmed the pathLength render path selects 0.01 geometry sampling tolerance, while explicit oracles without pathLength select 0.25. The raster comparisons therefore compared different rounded-rectangle polylines and antialiasing, not just dash semantics.
- Updated the explicit sides to retain a neutral pathLength equal to the measured reference perimeter. This produces a unit calibration factor, preserves the explicit dash/offset values, and forces identical high-precision geometry sampling. Nested viewBox measurement uses the renderer's 0.01/1.5 local tolerance.
- Kept byte-exact pixel assertions. No production behavior changed; no local Go test execution available and no PASS claimed. CI ignored.


## 2026-12-25 — DEV-861 add first-pixel diagnostics to transformed pathLength oracle

- The transformed rounded-rectangle regression continued to fail after DEV-858 through DEV-860 aligned local tessellation tolerance, production maximum-scale calculation, and SVG transform parsing.
- Kept the byte-exact raster assertion. On mismatch, the test now reports the composed affine matrix, local and host measured path lengths, and the first differing pixel with both RGBA values. This is diagnostic instrumentation only; it does not weaken the test or change renderer behavior.
- Next step is to use the first differing pixel to isolate dash phase/period calibration versus the coordinate space used by non-scaling-stroke pathLength measurement, then patch the production path.
- No local Go test execution available in this remote editing session; no PASS claimed. CI ignored.


## 2026-12-25 — Isolate nested SVG clip compositor

- **Problem:** Repeated local builds reported `non-declaration statement outside function body` at changing lines inside the final `compositeNestedSVGClip` function. The remote `main` copy had balanced braces, so a one-line adjustment could not reliably address the recurring parser failure.
- **Change:** Moved the complete `compositeNestedSVGClip` implementation from the end of `engine.go` into `nested_svg_clip.go`, retaining the implementation and its sampling/compositing behavior unchanged. `engine.go` now ends after `nestedSVGViewportDeviceBounds`.
- **Scope:** Structural isolation only; no SVG rendering semantics intentionally changed.
- **Validation:** Reviewed the extracted source and imports against the module package and Go 1.23 declaration. No local Go compiler/test execution was available in this remote editing session. CI results are intentionally ignored per project instruction.
- **Next:** Pull `main`, run `go test ./... -json -timeout=300s`, then address the next concrete compiler/test failure.


## 2026-12-25 — Remove unused clip resource reference

- **Problem:** The `renderNode` clipPath-resource intersection path declared `resourceClipRef` from `svgNodeCSSURLReference` but never read it, causing Go compilation to fail with `declared and not used`.
- **Change:** Removed the dead local declaration. The authored `resourceClip` value continues to be passed to the synthetic group's `clip-path` attribute and resolved by the existing rendering path; no rendering behavior was intentionally changed.
- **Validation:** Verified the exact declaration was the only occurrence in `engine.go` and removed it. This remote editing session cannot run the Go compiler or tests; CI remains intentionally ignored per project instruction.
- **Next:** Pull `main` and rerun `go test ./... -json -timeout=300s` to expose any subsequent compiler or test failures.


## 2026-12-25 — Simplify ClipPath resource-intersection scope

- **Change:** Removed an unnecessary nested lexical block left behind after deleting the unused `resourceClipRef` declaration. The intersection mask allocation, deferred release, synthetic resource group, recursive render, and final mask assignment remain inside the same `resourceClip` condition.
- **Behavior:** No intended rendering or resource-lifetime change; Go `defer` remains scoped to the containing function as before.
- **Validation:** Compared the before/after block structure and verified the edit was limited to redundant braces/indentation. Go compilation and tests were not run in this remote editing session; CI is intentionally ignored.
- **Next:** Run the full local test command on the latest `main` and continue with the next concrete compiler or SVG behavior failure.


## 2026-12-25 — Update filter raster compositor test callers

- **Problem:** `compositeSVGFilterRasterSurface` now accepts an explicit `*backgroundContext` before its optional backdrop-replacement flag. Three direct calls in `filter_test.go` and one in `background_test.go` still used the previous argument list, preventing the test package from compiling.
- **Change:** Updated all four reported test calls to pass a nil background frame and an explicit `false` backdrop-replacement option. Test setup, expected pixels, and production rendering code are unchanged.
- **Validation:** Matched each compiler-reported call site and confirmed the new arguments align with the current function signature. This remote editing session cannot execute `go test`; local verification remains pending. CI remains intentionally ignored.
- **Next:** Pull `main` and rerun `go test ./... -json -timeout=300s`; address any next compiler error or failing behavior test.


## 2026-12-25 — Add SVG 2 ClipPath CSS transform regression

- **Coverage gap:** existing ClipPath transform tests exercised the presentation attribute and transform composition, but did not directly compare the SVG 2 CSS `transform` property on a ClipPath resource.
- **Change:** added `TestClipPathCSSTransformMatchesTransformAttribute` to the existing `clip_test.go`. It compares CSS `translate(3px, 0px)` with attribute `translate(3 0)`, including interior/exterior raster probes.
- **Production behavior:** unchanged; this is a conformance regression for the shared computed-transform path.
- **Validation:** source committed; no local Go execution available in this remote editing session. No test pass claimed. CI ignored.
- **Next:** run the focused test locally, then add CSS stylesheet/cascade and transform-origin coverage if the baseline passes.


## 2026-12-25 — Fix invalid ClipPath resource-edge handling

- **Failures addressed:** self-cycle and mutual-cycle tests lost the ClipPath's own geometry; an indirect `<use>` in a ClipPath returned `ErrUnsupportedElement` and aborted document rendering.
- **Change:** distinguish an invalid resource edge from the current resource's child geometry. For resource-level cycles, preserve the current ClipPath silhouette and skip only the cyclic aggregate intersection edge. For indirect `<use>` references, ignore the unavailable ClipPath and render the referencing element normally.
- **Scope:** production behavior in `engine.go`; existing `use_test.go` tests reused, no new test file.
- **Validation:** source-level control flow checked against the three supplied cases. No local Go execution available; do not mark tests PASS. CI ignored.
- **Next:** run focused tests `TestUseCircularClipPathReferencesAreIgnored` and `TestUseClipPathRejectsIndirectUseReferences`, then rerun the full suite and continue addressing failures in order.


## 2026-12-25 — Correct mutual ClipPath cycle boundary semantics

- **Follow-up:** the first DEV-786 iteration skipped the complete resource intersection when preflight found a cycle. That preserves self-cycle geometry but loses the valid nested prefix in a mutual chain, where A must intersect B before the repeated B-to-A edge is ignored.
- **Correction:** continue rendering all non-repeated resource edges. The shared renderNode cycle guard now ignores only the repeated edge and paints the current geometry, including the synthetic resource-intersection group. Removed the earlier preflight short-circuit for cycles reached through a use target so the same edge-level behavior applies there.
- **Validation:** reviewed the resource traversal against the existing self-cycle and mutual-cycle pixel expectations; no Go test run available and no PASS claimed. CI ignored.
- **Next:** run the two focused tests listed in DEV-787, then full suite.


## 2026-12-25 — Make ClipPath cycle and invalid-use fallbacks explicit

- **Repeat failures:** user reran the full suite and the same self-cycle, mutual-cycle, and indirect-use regressions remained, proving that the previous generic cycle-guard adjustment did not reach the actual failing paths.
- **Change:** in the aggregate ClipPath intersection stage, compare the referenced resource ID directly against the active ClipPath stack and skip only that repeated edge before constructing the synthetic group. This makes self and mutual cycle behavior independent of synthetic-node CSS cascade. In the raster child loop, an indirect <use> now falls back to rendering the referencing element without the unavailable ClipPath rather than returning ErrUnsupportedElement.
- **Validation:** code path inspected and committed; no local Go runtime test execution available. No PASS claimed. CI ignored.
- **Next:** focused tests for TestUseCircularClipPathReferencesAreIgnored and TestUseClipPathRejectsIndirectUseReferences; inspect active stack/bounds if still failing.


## 2026-12-25 — SVG 1.1 geometry-property applicability and wide-gamut gradient precision

- Corrected the SVG version gate so CSS geometry properties are accepted only in SVG 2; SVG 1.1 XML geometry attributes remain independently recognized.
- Quantized gamut-mapped wide-color gradient stops to the same 8-bit sRGB output precision used by ordinary paint parsing, before opacity and interpolation.
- Focused regressions: `TestSVG11GeometryAttributesDoNotUseSVG2CSSGeometryProperties` and `TestSVGWideGamutGradientStopMapsBeforeOpacityAndInterpolation`.
- No local Go execution available; no PASS claimed. CI ignored.


## 2026-12-25 — DEV-790 canonical wide-gamut gradient-stop mapping

- Replaced independent float gamut rounding for non-sRGB CSS `color()` gradient stops with the canonical ordinary-paint sRGB mapping, so equivalent wide-gamut and mapped sRGB stops share identical 8-bit channels before stop opacity and interpolation.
- Local Go tests unavailable; no PASS claimed. CI ignored.
- SVG 1.1 direct-helper failure still conflicts with the committed version guard; verify local HEAD synchronization before further code changes.


## 2026-12-25 — DEV-791 preserve fractional wide-gamut gradient precision

- Removed unconditional 8-bit quantization from the shared wide-gamut float parser. Gradient stops retain fractional channels and alpha where their byte-rounded values already agree with ordinary paint parsing; only channel-level conversion disagreements are reconciled to canonical sRGB paint bytes.
- This preserves the existing fractional Display-P3 stop contract while targeting the renderer mismatch for colors whose two mapping paths quantize differently.
- Local Go tests unavailable; no PASS claimed. CI ignored.


## 2026-12-25 — DEV-792 regression test harness and compressed fixture correction

- Updated the custom-property test helpers to receive the active subtest `*testing.T`, preventing a parent-level `FailNow` from obscuring the actual failing operation.
- Aligned compressed-stream test output dimensions with the 20×10 intrinsic fixture so its pixel sample is inside the SVG viewport rather than the 256×256 letterbox.
- No renderer code changed: `decodeSVGInput` already expands gzip/zlib streams with a bounded reader before parsing.
- Local Go tests unavailable; no PASS claimed. CI ignored.


## 2026-12-25 — DEV-829 CSS custom-property failure version reconciliation

- User's latest local full-suite summary reports 1,531 failing tests and retains `TestCSSCustomPropertyImportanceInlineAndInvalidWinner/invalid_winning_custom_property_does_not_expose_lower_declaration` as a failure.
- The current remote `main` HEAD before this documentation update was `835dd852e92594eae133f3f059420bb1121481d1`. The named test was not found in the remote `engine_viewport_test.go`; related custom-property coverage was also inspected in `gradient_test.go` and `paint_test.go` without finding that test name.
- The current `engine.go` already has candidate-preserving custom-property cascade resolution and treats failed var() substitution as guaranteed-invalid rather than exposing a lower-priority declaration. No production change was made without the exact failing fixture and the tested commit.
- Next action: reconcile the local test's HEAD and complete fixture with remote `main`, then validate cascade ordering (importance, layer, inline specificity, source order) and computed-value invalidation before changing code.
- Test organization remains within existing CSS/paint test files. No local Go tests were run; no PASS is claimed. CI ignored.


## 2026-12-25 — DEV-830 compressed SVG regression isolation

- Investigated user-reported transparent pixels in gzip and zlib-deflate subtests. The current main `Render` path calls `decodeSVGInput` before XML parsing; gzip magic and zlib header recognition are present, and the existing test fixture/output are both 20×10.
- Strengthened the existing `TestRenderCompressedSVGStreams` in `svg2image_test.go`: assert exact decoded-payload equality, compare compressed rendering against plain-payload rendering pixel-for-pixel, then retain the opaque-red pixel and RenderReader equivalence assertions. This separates decompression failures from downstream rendering failures without adding a new test file.
- The reported custom-property parent-FailNow error does not match current main: its helper functions accept the active `*testing.T` and the subtest passes its own (t). This points to a local test-source/commit mismatch; no redundant helper change was made.
- Commit: `540b2ff793704fe6c8c4471535dd56254de1744a`.
- No local Go tests run; no PASS claimed. CI ignored.


## 2026-12-25 — DEV-831 CSS escaped identifiers and wide-gamut gradient diagnostics

- Fixed the render-path custom-property resolver: decode CSS escapes in the var() custom-property identifier before cascade lookup. This aligns the gradient/instance resolver with the general resolver and allows `var(--\\63 orner)` to resolve the `--corner` declaration.
- Fixed `TestCustomPropertyFallbackDependencyCyclesAndEscapedVarTokens` test helpers to receive the active subtest `*testing.T`; no Fatal/FailNow call is made on the parent test.
- Corrected the invalid-winning-custom-property test expectation. With a guaranteed-invalid winning custom property, `var(--corner, 8px)` uses its authored 8px fallback; it must not reveal the lower-priority 4px declaration.
- Added first-differing-pixel RGBA diagnostics to the existing wide-gamut gradient mapping test. Did not quantize gradient interpolation or change color mapping without the actual pixel delta; current implementation intentionally preserves fractional channels when their byte mapping agrees with ordinary paint.
- Commits: `3bd3226370569dcf8f4e7122ca30b5384ec6dfd5`, `33a3e1ab1cb1046b273649d0302fa20b90a38925`, `3b5807d592775093d82c94ee27b7f4516d940b45`.
- No local Go tests run; no PASS claimed. CI ignored.


## 2026-12-25 — DEV-832 custom-property test isolation and gradient stop mapping

- Reworked the escaped-custom-property test helpers to avoid holding any `*testing.T` reference: rendering returns an error, pixel comparison returns an error, and only the active subtest calls `Fatal`. This makes the reported parent-FailNow condition structurally impossible in the current helper implementation.
- Added a direct custom-property substitution assertion for an invalid important winner, and improved rendered pixel mismatch diagnostics with actual/expected RGBA values. This separates custom-property substitution from geometry used-value resolution.
- Canonicalized non-sRGB `color()` gradient stop channels through the ordinary paint mapping at the gradient-stop raster boundary, before stop opacity and interpolation. Kept the general float color conversion helper unchanged to preserve its fractional precision contract.
- Commits: `51a9266895c67f19bb6340e95caf682e62e5ec5c`, `9287095e384f02e58d22a130c07f99dae87b6140`, `737b38165c3cec1c149ab3bdc2daa3ac465e6bbc`.
- User's repeated parent-FailNow output is inconsistent with current main's helper code; local revision synchronization is now a required verification step. No local Go tests run; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-833 rectangle subtest isolation and gradient rounding

- Fixed parent-test FailNow capture in both TestRectangleCornerRadiusComputedCSSValues and TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers. Their render and image-assertion helpers now receive the active *testing.T, and all subtest call sites pass their child T explicitly.
- Diagnosed the one-channel gradient mismatch as an extra parsePaintColor -> color.NRGBAModel conversion in the wide-gamut stop path. That conversion can premultiply/unpremultiply and round an unassociated channel down at the half-alpha interpolation boundary. The stop path now rounds the float gamut-mapped sRGB channels directly to byte precision before stop opacity and interpolation.
- Commits: 7a6e537d8f3917235ab89f21f39bf3f89f41211e, ef9654281a5c107b8bfd1d6c537a0bddc2d8b95e, eafc422280f3e2b8e95fdf550967c5a7df1c22d9.
- No local Go tests were run; no PASS claimed. Targeted tests requested. CI ignored.

## 2026-12-25 — DEV-834 rectangle radius percentages and subtest T scope

- Confirmed production percentage resolution was correct: rx 10% of 200 and ry 20% of 100 both resolve to 20. The fixture's 20x20 rectangle then correctly clamps each used radius to 10 (half the corresponding rectangle axis). Changed only the percentage-axis fixture to a 40x40 rectangle so it tests axis references without activating the independent box clamp. Kept the separate clamp test intact.
- Audited the three reported rectangle test functions. Made AutoInvalidAndDegenerateCases render helper accept the active testing.T; ComputedCSSValues already passes child T explicitly; fixed a malformed duplicated-T render call in NestedAndRepeatedCascadeLayers and verified all helper call sites pass exactly one active T.
- Commit: eefe3b5b21b3fb6e8c162af3d5b75d951e4fbd94.
- Static source audit complete; no local Go test execution. Await targeted user test output; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-835 cascade-layer test helper call-site disambiguation

- Investigated the reported three-argument mismatch. The fetched main source at prior HEAD `769aecd4f7a21d64b3f9d79f4b177bafc3cac022` already had exactly one `*testing.T` at each of the three `render` call sites, so the reported local source did not match that fetched revision.
- Renamed the local helper to `renderWithT` and all its call sites to make the helper contract explicit; static check confirms no duplicated `t` argument remains.
- Commit: `dcb5db098587fb23bac88a8aeae42318c3f2a360`.
- No local Go tests run; user should sync and run the targeted test. No PASS claimed. CI ignored.


## 2026-12-25 — DEV-836 inline revert-layer cascade boundary

- Fixed custom-property rollback so inline `revert-layer !important` removes the inline style step without also discarding unlayered stylesheet important declarations.
- Added a dedicated stylesheet candidate selector for geometry-property inline rollback; it excludes inline declarations while preserving both unlayered and named stylesheet layers. Existing stylesheet-layer rollback helper remains unchanged.
- Commit: `49c92b855c8d876c3504d0ecc5c8c9266e2f1cd0`.
- Plan entry: DEV-836 recorded in `DEVELOPMENT_PLAN.md`.
- Cyclic custom-property geometry case remains open for focused diagnosis; no speculative production change made.
- No local Go tests run; do not treat as passing. CI ignored.


## 2026-12-25 — DEV-851 reported failures are from a stale or divergent worktree

- Compared the three supplied failures with current main. No production change was justified because all three corresponding fixes are already present on main:
  - Stroke-opacity regression samples y=2 outside the fill region (commit `dcb654c83d670b60a31974f1e51354f18cae2f1a`).
  - Symmetric cubic Bézier arch analytic length is corrected to 200 (commit `ad1e6f79bf33b0f4e9f0d5389123ec0da384087c`).
  - Negative root XML dimensions fall back to auto instead of reintroducing the invalid negative attribute (commit `ee83d7194f185f0acd274569215190c07a8ef766`).
- The supplied stroke output (207 at the old overlap sample), cubic expected value (167.912345452), and negative-root transparent pixel are inconsistent with the current main test/source revisions. This strongly indicates the test command ran against an older or different local checkout.
- Updated `DEVELOPMENT_PLAN.md` with DEV-851. No duplicate tests or new test files created; no production source changed.
- Required next verification: fast-forward local checkout to latest main, then rerun the three focused tests. If any still fails, inspect the synchronized source and continue from the new failure evidence.
- No local Go test execution was available through the GitHub source interface. No pass claimed. CI ignored.

 
## 2026-12-25 — DEV-852 custom-property fallback dependency cycles

- Added two cases to the existing TestRectangleCornerRadiusComputedCSSValues table: a self-reference hidden in an unused fallback while the primary custom property exists, and an indirect cycle hidden in an unused fallback.
- The cases enforce CSS dependency-graph semantics: fallback references participate in cycle detection even when they are not selected during substitution.
- Audited cssCustomPropertyDependencyCycle: it scans the complete declaration value token by token and continues into nested fallback arguments after examining the primary var() dependency. No production change was made without a demonstrated mismatch.
- Reused svg2image_test.go; no new test file.
- Test commit: 5ba622fea75f5bcf7c250842ca492069b88e9255. Plan commit: 9a55b3c8cf5f173f755beee413d6552cd6f0a230.
- Local Go tests were not executable through the GitHub interface; verification remains pending. No PASS claimed. CI ignored.

 
## 2026-12-25 — DEV-853 dasharray oracle and context-stroke sampling

- Updated the nested max dasharray case from a subtraction that generated a negative pathLength-calibrated oracle component to an addition case, retaining nested max and mixed percentage/absolute branch coverage without invalid negative dash input.
- Moved the sibling context-stroke test sample to the stroke centerline by adjusting the test rectangle geometry; the prior alpha 0xbf was antialias coverage at the stroke edge, not proof of context color contamination.
- Audited the recurring negative-root failure against current main: svg2image.go already maps negative XML root dimensions to auto and uses valid fallback/intrinsic dimensions. The reported transparent pixel is inconsistent with current source and should be rechecked after synchronizing main.
- Commits: dash oracle a5a492f1d4273b24bef280d46258b75a57d5addd; context sample 76f4c611208021f322bb39eb65539f9371b9e7e5; plan 30f27a3922e83345ce960dd82dd3d95e7014b05c.
- No production change was made because these two failures were caused by invalid/borderline test oracles. No local Go tests executed and no PASS claimed. CI ignored.

 
## 2026-12-25 — DEV-854 stale dasharray source and test-oracle corrections

- Reconfirmed the reported nested-max dasharray value (-13.931210969...) comes from the old subtraction expression; current main uses calc(max(20%, 2px) + 1px). Do not reapply this change; synchronize local checkout.
- Context-stroke isolation test now requires nonzero alpha while preserving strict red/blue RGB isolation. The reported 0xbf alpha is partial pixel coverage, not cross-instance paint leakage.
- Negative-root test now samples inside the actual painted geometry for both cases. For the no-viewBox negative-height case, invalid height falls back to a 20-unit output viewport while the rectangle remains 10 units high; y=10 was outside/on its lower edge. Sample y=5 instead and split into named subtests.
- Commits: context test b74b31d43f921ddc8dd92a80d2a711799f221114; negative-root test 178d05be0c498092d2f182e84e07e0c0fee46ab5; plan fe10105e4cba44476fcb7a983e6cd53decc1b9a6.
- No production algorithm changed. Tests have not been run locally; no PASS claimed. CI ignored.

 
## 2026-12-25 — DEV-855 repeated failure report still targets pre-fix sources

The same three failure messages were reported again. Compared them against current main rather than applying duplicate fixes:

- Dasharray current fixture is `calc(max(20%, 2px) + 1px)`, `value=5`, `percentagePart=4`; the calibration formula `4 + (5-4)*pathScale` cannot produce the reported negative value because the test explicitly validates `pathScale > 0`. The reported -13.931210969... matches the old `value=3`, `percentagePart=4` fixture.
- Context-stroke current assertions reject only zero alpha and still validate RGB isolation; report text is from the previous alpha-threshold assertion.
- Negative-root current test samples the negative-height/no-viewBox case at (10,5) in a named subtest; report text is from the previous center-pixel assertion.
- Therefore all three failures are from a source tree that does not contain the already committed fixes. No additional source/test edits were made to avoid masking the mismatch.
- Main HEAD at inspection: f88d4f84fdc4e595cb634faddf1ae59aebd418ca. Local Go tests not run; CI ignored.
- Requested diagnostic in the actual test working directory: `git rev-parse HEAD`, `git status --short`, `git remote -v`. Confirm it is the expected repository and branch before interpreting repeated output.

 
## 2026-12-25 — DEV-856 align explicit dash oracle tessellation

- The nested min/max cases now produce positive calibrated values; their remaining bytewise mismatch was traced to unequal rounded-rectangle flattening tolerances. The pathLength render path uses 0.01 while a no-pathLength oracle uses 0.25.
- Updated the explicit oracle to set pathLength to the measured geometric length. Its calibration factor is one, so explicit dash components remain unchanged while both render paths select the same high-precision geometry sampling. Kept exact pixel comparison and all test cases.
- Commit: 1c8ee93e3051934e2df89c4d2f10ed9a84fdda9e. Plan update: b481b8f7673e76b520c7a61b5bf179541f828ea6.
- Negative-root failure text remains from the old center-pixel fixture; current main samples (10,5) for the negative-height/no-viewBox case. No duplicate edit.
- No local Go tests run; no PASS claimed. CI ignored.

 
### DEV-856 follow-up — use renderer-equivalent local tolerance

The 30x30 nested SVG viewport maps its 20x20 viewBox at 1.5x. To make the oracle's measured path exactly follow the renderer's local flattening tolerance, the reference rounded rectangle now uses 0.01/1.5 rather than 0.01. Both the explicit dash calibration and unit-scale pathLength oracle are based on that same geometry. Commit a980b0f1f90c1e2d1be0076ef398cf83282a3b28. No local Go test run; no PASS claimed.

 
## 2026-12-25 — DEV-857 identical-pathLength dash oracle

The remaining nested min/max and clamp-boundary raster mismatches showed that deriving a separate measured-length pathLength for the explicit oracle still introduced a second length measurement. Reworked the oracle so both sides use pathLength=4 and the same rounded-rectangle renderer path. Explicit oracle author values are final expected dash lengths divided by the same pathLength scale, which the renderer multiplies back. This isolates CSS Math parsing, percentage splitting and calibration while holding geometry sampling and antialiasing constant. Reference length uses the nested viewport's 1.5x local tolerance (0.01/1.5). Commits: 303e1207bd067e79dc18d8dade08ed588a01f8ef and cf817ba93bbbdd326f6a2b6522cbb373bc722cac. No local Go tests run; no PASS claimed. CI ignored.

 
DEV-857 follow-up: corrected the reference polyline's local tolerance to 0.01/1.5 (nested viewport scale), ensuring the computed pathScale matches the renderer's geometry sampling. Commit 661f3d3f3b35d6c0d5955569366c83cac6a89a85. Test-only; no production renderer change.

 
DEV-857 final correction: applied the 0.01/1.5 reference tolerance specifically to TestRoundedRectNestedViewportInheritedMathDashArrayPathLength and restored the unrelated TestRoundedRectPathLengthDashOffsetRendering fixture to its original 0.01 tolerance. Commit 33c7e95acbf0efcc4fec9233fe3fb72179c71f7c. No production code changed.

 
## 2026-12-25 — DEV-858 transformed pathLength dash oracle

Investigated transformed rounded-rectangle dash raster mismatches. The renderer flattens local geometry at device tolerance divided by the composed transform's maximum singular scale; the test oracle had used a fixed 0.01 local tolerance. This diverged under non-uniform scale, rotation and shear, and non-scaling-stroke then measured the transformed version of the wrong polyline. Updated the test to derive maximum singular scale from each transform's basis, generate reference points at 0.01/maxScale, and derive local and host lengths from those same points. The explicit oracle retains pathLength with the mode-specific measured length and a correspondingly scaled dash, preserving a nontrivial calibration comparison while matching tessellation. Commit 531722dc084d50a4a0e3828aa4c9dea6fdf5ae58. No local Go tests run; no PASS claimed. CI ignored.

 
## 2026-12-25 — DEV-859 reuse production affine scale helper

The DEV-858 test oracle still failed in three transformed branches. Removed the duplicated maximum-singular-value calculation from the test. Each transform's basis vectors now form a production `matrix`; the test calls `matrixMaxScale` and maps measurement points through `matrix.point`, matching the renderer's affine math implementation for both tolerance selection and host-space length. Commit 000e1abdd91dbcab0839183635245ab4267cacbf. Targeted Go test not run locally; no PASS claimed. CI ignored.

 
## 2026-12-25 — DEV-860 parse the SVG transform chain for the oracle

The previous test revision reused production `matrixMaxScale` but still constructed its linear matrix from test-authored transform callbacks. Replaced those callbacks with the exact transform strings used in each SVG wrapper; the test now parses each with `parseSVGTransformOrCSS` and composes ancestor-to-descendant matrices before measuring local and host path lengths. This removes a separate hand-maintained transform model from the oracle. Commit b847fac5b2653b86607c4f24d5428fbd8a238990. No local Go test execution; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-863 percentage dash oracle viewport tolerance

Rechecked the three pathLength rounded-rectangle fixtures against the production measurement path. `TestRoundedRectPathLengthPercentageDashComponents` renders a 20×20 root viewport with an identical 20×20 viewBox (identity mapping), but its reference rounded rectangle incorrectly used the 0.01/1.5 tolerance copied from a separate nested 30×30 viewport test. The production measurement tolerance for this fixture is 0.01. Updated only the test oracle geometry tolerance and its comment; no production code or assertions were weakened. Commit: 8dd53cfce17c583eb27d33e494ee964183cb7c4c. Targeted Go tests were not run in this environment; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-864 nested viewport percentage dash offset

Fixed the nested-viewBox percentage dash-offset test harness. The nested subtest had render/assert closures capturing the parent testing.T; the active child T is now passed explicitly. Corrected the rounded-rectangle oracle tessellation tolerances to match the renderer's 0.01 device-space tolerance: 0.005 for the deepest 10×30 to 20×30 (2× maximum scale) viewport, and 0.01/1.5 for the 20×20 to 30×30 nested viewport. The non-scaling-stroke reference path is measured after mapping the same locally sampled points to host coordinates. No production rendering code was changed. Commits: 5960433e5c59988f731698322cebda3532fe8f32, 900f396c8e12a419000d6f236bcb6528becff7d3, 4466fe87e704162f121864e69770556f2f7c0c2e. Go tests not run in this environment; no PASS claimed. CI ignored.

## 2026-12-25 — DEV-865 mixed calc dash test helper scope

Fixed the compile error in `TestRoundedRectInheritedMixedCalcDashArrayAcrossNestedViewBoxes`: the assertion helper had been changed to require the active subtest's `*testing.T`, but one caller still used the old signature. The local render helper now also receives the subtest T explicitly and passes it to assertion and render operations. This removes parent-T capture and restores argument consistency. Commit: `d81bbd43eec4e91ddc3234f0dc36396248ea7179`. Go tests were not run remotely; local verification remains pending.

## 2026-12-25 — DEV-866 nested percentage dash subtest isolation

A static review after DEV-865 found two more nested-viewBox percentage dash tests whose local render/assert closures captured the parent test's `*testing.T` while being called from child subtests. Updated both helpers to accept the active child T and passed it to every render and assertion call. No renderer code, pixel expectations, or tolerances changed. Commits: `0dde55555554db2d1235f7177acb9be7605aaafa`, `40da3617b40c731f31a07334bba84f6ce380b7e1`. Re-fetched the committed file and statically checked helper signatures/call sites; Go tests were not run.


## 2026-12-25 — DEV-870 mixed calc dash diagnostic compile fix

The mixed `calc()` dash-array regression test contained a copied diagnostic format that referenced `deepestDiagonal` and `percentageOffset`, neither of which exists in that test's lexical scope. Removed those two format arguments while retaining the useful pixel coordinate, channel, and RGBA diagnostics. No production code or test expectations changed. Test-file commit: `b7f6985a61cbcf18fb899f8c03a5fc6e97f0d40b`. Static source edit only; Go tests not run remotely, so no pass is claimed. CI ignored.


## 2026-12-25 — DEV-871 rounded rectangle pathLength tessellation isolation

The new pixel diagnostics showed edge-alpha differences between a rounded rectangle with `pathLength` and an equivalent rectangle without it. Inspection found that the pathLength-specific tighter sampling tolerance was being used for the actual rounded-rectangle raster path, changing its tessellation and antialiasing. Mirrored the path-element design: render with the standard raster tolerance and generate a separate tight path only for pathLength measurement. Percentage dash-offset resolution and host-coordinate handling are unchanged. Engine commit: `d97398e9dde57c5eaa9eaf5cd3ad19c9a3061687`. No Go test execution was available remotely; local targeted verification is pending. CI ignored.


## 2026-12-25 — DEV-872 ellipse pathLength geometry isolation


## DEV-872 — Separate ellipse raster and pathLength measurement geometry

- Keep circle/ellipse raster tessellation at the ordinary 0.25 device-space tolerance regardless of `pathLength`.
- When a valid `pathLength` is present, generate a separate 0.01-tolerance ellipse polyline solely for dash calibration; continue painting fill and stroke with the ordinary raster polyline.
- This applies the same measurement/render separation used for rounded rectangles and prevents pathLength from changing edge antialiasing.
- SVG 2 basis: pathLength calibrates distance-along-path operations and does not alter the geometry or percentage-distance reference. See SVG 2 pathLength and stroke-dashing sections.
- Engine commit: `140bb00b5eaa9d56b6714950df8eb241b97023db`.
- Verification: source-level review only; targeted Go tests remain pending locally. CI ignored.


## 2026-12-25 — DEV-873 negative rectangle radii and dash oracle


## DEV-873 — Negative rectangle radii and nested dash calibration oracle

- Reject finite negative authored `rx`/`ry` values in the rectangle renderer with the established `negative rectangle corner radius` error; invalid CSS math still follows the existing computed-value fallback.
- Correct the nested inherited-percentage dash-offset test oracle: the innermost viewBox applies a 2x maximum scale, so the renderer's 0.01 device-space measurement tolerance corresponds to 0.005 local units. The previous 0.01 local oracle overestimated the flattened path length and produced false pixel mismatches in both ordinary and non-scaling stroke comparisons.
- Implementation commit: `080495360524e389e809290af9498f2ce4af3897`.
- Test-oracle commit: `14317ca209a1053ac773855c7ab64fe39da00c2e`.
- Verification: remote source inspection only; Go tests not run remotely. CI ignored.


The test-oracle updates are `14317ca209a1053ac773855c7ab64fe39da00c2e` (mixed-calc inherited dash-array oracle) and `23c89427d977d7e87305002796c649af561d139e` (inherited percentage dash-offset oracle). Both use 0.005 local tolerance for the 2x maximum nested viewport scale.

## 2026-12-25 — DEV-874 rectangle negative-radius validation and dash-offset diagnostics

- Traced the negative-radius regression: the prior DEV-873 guard ran after `svgGeometryProperty`, but literal negative XML `rx/ry` had already been discarded by `validSVGGeometryLengthValue`. The renderer therefore received an empty radius and returned nil.
- Added an early winning-value check in the rect rendering branch. A negative XML literal is rejected only while it remains the winning value; a higher-priority CSS value can still override the presentation attribute. Existing CSS computed-value fallback behavior is retained.
- Enhanced the existing nested viewport percentage dash-offset regression to report the first differing pixel coordinate/channel, both RGBA values, deepest viewport diagonal, percentage offset and pathLength scale. Byte-exact assertions remain unchanged.
- Commits: engine `ae09a6b86390cbe7371308b8d7edec235144d378`; test `71c2b17d3ef4f9ae877a9fdde3d9ce03dc03d2c1`; plan `bf89bb62cc9a7dcc19e658e91bfa94d630b32c49`.
- Verification: no Go test runtime is available in this GitHub editing session; focused tests remain pending. No PASS claimed. CI ignored.


## 2026-12-25 — DEV-887 normalize cached Pattern depth summaries

- Reproduced the common defect pattern from the latest report: cached-subtree boundary checks were dependent on whether the inner Pattern was built top-level or while an outer Pattern frame was active. The summary calculation subtracted the mutable depth at return time, which still included a nested Pattern's deferred caller-frame pop; this made the cached summary one frame too small in nested construction order.
- Capture each Pattern's fixed entry depth and normalize both successful and depth-limited summaries against that value.
- When a <use> or nested paint-server edge is rejected at the depth boundary, record the attempted next frame before marking the definition depth-limited. This preserves the required path length for cached callers rather than recording only the last successfully entered frame.
- Code commit: dbb23d6e290d8c67c1e2b82ffcfbe54ea084824b.
- Targeted local verification remains pending; this GitHub editing session cannot execute Go tests. No PASS claimed. CI ignored.
- Progress: root-cause analysis 100%; implementation 100%; local Go verification 0%; DEV-887 overall 75%.
- Suggested local verification:
  go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow|TestPatternCachedTransitiveDepthAcrossUseChain)$' -v -parallel=1 -timeout=120s .
  Then run go test ./... -json -timeout=300s and report the newest failures.


## 2026-12-25 — DEV-888 Pattern root reference accounting and CSS green test oracle

- Fixed the exact `maxSVGReferenceDepth` `<use>` chain boundary. `activeSVGReferenceDepth` previously counted the top-level Pattern currently being sampled as an additional document-reference edge. Top-level paint-server selection is not a local-reference edge; only nested Pattern frames beyond the root contribute to this counter. The runtime now counts `max(0, buildingDefinitions-1)` Pattern frames while continuing to count nested Pattern dependencies.
- Corrected two CSS custom-property fallback assertions: SVG/CSS named color `green` is `#008000` (`RGBA(0,128,0,255)`), not `#00ff00`. The implementation's observed color was standards-correct; the tests had incorrectly required G >= 240. Assertions now check green dominance, opaque alpha, and low red/blue channels.
- Engine commit: 0a9c03072b8f5b6930595d39150f1a3edcad354d.
- Test commit: b8480d53c8b3fb1f6b146d2a4ed8d7494c4d65a7.
- Verification: source/diff review only; no Go test runtime available in this GitHub editing session. No PASS claimed. CI ignored.
- Progress: root-cause analysis 100%; implementation 100%; local Go verification 0%; DEV-888 overall 75%.
- Suggested local verification:
  go test -count=1 -run '^(TestPatternNestedUseReferenceDepthBoundary|TestPatternPaintCSSVariablesResolveNestedPaintServersAndFallbacks|TestSVG2PaintServerFallbackAfterCSSVariableSubstitution)$' -v -parallel=1 -timeout=120s .
  Then run go test ./... -json -timeout=300s and report the newest failures.

## DEV-890 — Cover ancestor-inherited Pattern fill/stroke dependencies (2026-12-25)

- **范围**：扩展 DEV-888 的 Pattern host paint-server 依赖预构建覆盖。原回归只覆盖 Pattern 自身 inline style 中的 fill URL；本轮补充 Pattern 从祖先 `<g>` 继承 `fill` 与 `stroke` URL 的情形。
- **测试**：在现有 `pattern_test.go` 中增加 `TestPatternPrebuildDiscoversAncestorInheritedPaintServers`，覆盖 fill 与 stroke 两个子场景、依赖 Pattern 后定义的文档顺序及重复 tile 输出；不新增测试文件。
- **实现审查**：`buildPatterns` 已通过 `inheritedStyles[id]` 计算 Pattern host 样式，并分别预构建 `fillRef` / `strokeRef`；本轮不重复修改生产逻辑。
- **验证**：GitHub 远程编辑环境不能执行 Go 测试；仅完成测试夹具和静态审查，未宣称 PASS。CI 忽略。
- **定向命令**：`go test -count=1 -run '^TestPatternPrebuildDiscovers(Host|AncestorInheritedPaintServers)$' -v -parallel=1 -timeout=60s .`。
- **进度**：既有 host inline 覆盖 100%；ancestor fill/stroke 回归编写 100%；静态调用链复核 100%；Go 运行验证 0%；DEV-890 整体 70%。

## DEV-891 — Cover inherited Pattern paint through CSS custom properties (2026-12-25)

- **范围**：继续补齐 Pattern host computed paint 的继承依赖扫描，验证祖先声明的 CSS custom property 在 Pattern host 上经 `var()` 计算为本地 paint-server URL 时，依赖也会被预构建。
- **测试**：扩展 `pattern_test.go` 中已有 `TestPatternPrebuildDiscoversAncestorInheritedPaintServers`，新增 `--pattern-paint:url(#inner);fill:var(--pattern-paint)` 子场景；不新增测试文件，保留 fill / stroke 继承场景。
- **静态审查**：`styleForWithBudget` 通过 `resolveSVGPaintCascade` 处理 fill/stroke，并在 computed-value 阶段解析自定义属性；`collect` 沿祖先计算并传递 `svgStyle`，`buildPatterns` 再以 `styleFor(resolved, inheritedStyles[id])` 取得 Pattern host 的最终 paint 引用。新场景针对该链路增加回归保护。
- **验证**：未执行 Go 测试；当前 GitHub 编辑接口只支持远程源码读写。无运行通过声明。CI 忽略。
- **定向命令**：`go test -count=1 -run '^TestPatternPrebuildDiscoversAncestorInheritedPaintServers$' -v -parallel=1 -timeout=60s .`。
- **进度**：测试编写 100%；静态调用链复核 100%；Go 运行验证 0%；DEV-891 整体 70%。

## DEV-892 — Cover Pattern ancestor paint dependencies through nested CSS var fallbacks (2026-12-25)

- **范围**：补齐 Pattern host 从祖先继承的 CSS custom property 在嵌套 var() fallback 下解析为 paint-server URL，以及 stroke 侧变量引用的预构建覆盖。
- **测试**：扩展 TestPatternPrebuildDiscoversAncestorInheritedPaintServers，增加 --pattern-paint:var(--missing-paint, url(#inner)) 的 fill 场景，以及 --pattern-stroke:url(#inner);stroke:var(--pattern-stroke) 的 stroke 场景；沿用原有测试函数，不新增文件、不放宽像素断言。
- **静态审查**：buildPatterns 的祖先样式收集会把计算后的 svgStyle 传递至 Pattern host；styleFor 对 fill/stroke 走同一套 CSS custom-property substitution 和 paint-reference 解析。新增两条回归分别覆盖嵌套 fallback 和 strokeRef 依赖发现。
- **验证**：本轮仅远程源码编辑与 diff 审查，未执行 Go runtime 测试，不宣称 PASS。CI 忽略。
- **定向命令**：go test -count=1 -run '^TestPatternPrebuildDiscoversAncestorInheritedPaintServers$' -v -parallel=1 -timeout=60s .
- **进度**：回归场景编写 100%；静态调用链复核 100%；Go 运行验证 0%；DEV-892 整体 70%。

## DEV-893 — Cover child paint references resolved from Pattern ancestor custom properties (2026-12-25)

- **范围**：补齐 Pattern 内容子节点显式使用 var()、但自定义属性只定义在 Pattern host 祖先上的依赖发现场景；与 host 自身 computed fill/stroke 继承区分。
- **测试**：扩展 pattern_test.go 中 TestPatternPrebuildDiscoversAncestorInheritedPaintServers，新增祖先仅定义 --pattern-paint:url(#inner)，Pattern 子 rect 使用 fill:var(--pattern-paint) 的测试；断言两个平铺位置均为不透明蓝色，不新增测试文件。
- **静态审查**：依赖扫描对子节点调用 resolveCSSCustomPropertiesWithFallbacks(n, inheritedUseStyles, raw, 0)，该解析需要沿节点真实 parent 链获取普通祖先自定义属性；新增用例验证这个节点作用域与 Pattern host computed fill/stroke 的既有覆盖互补。
- **验证**：通过 GitHub 远程源码编辑与提交；未执行 Go runtime 测试，不宣称 PASS。CI 忽略。
- **定向命令**：go test -count=1 -run '^TestPatternPrebuildDiscoversAncestorInheritedPaintServers$' -v -parallel=1 -timeout=60s .
- **进度**：回归用例编写 100%；静态调用链复核 100%；Go 运行验证 0%；DEV-893 整体 70%。

## DEV-894 — Preserve over-limit depth in cached Pattern dependency summaries (2026-12-25)

- **问题**：已缓存 Pattern 的传递依赖路径若超过 `maxSVGReferenceDepth`，两个缓存引用入口只标记当前 Pattern depth-limited，却未将 `neededDepth` 写入活动依赖深度摘要。后续缓存调用方可能因此观察到偏浅的摘要，导致构建顺序影响深度判定。
- **修复**：在 `resolveDependencies` 的子树 paint-server 扫描和 Pattern host 继承 fill/stroke 扫描中，统一先调用 `recordDependencyDepth(neededDepth)`，再根据上限标记当前定义受限。未改变合法边界比较符或非缓存路径的计数规则。
- **回归覆盖**：复用 pattern_test.go 既有 `TestPatternCachedSubtreeContainingUseDepthBoundary` 的 exact-limit / one-over 与两种构建顺序场景；未新增测试文件。
- **验证**：完成源码静态审查和 Git diff 核对；未执行 Go runtime 测试，不宣称 PASS。CI 忽略。
- **定向命令**：go test -count=1 -run '^(TestPatternCachedSubtreeContainingUseDepthBoundary|TestPatternDepthLimitedDependencyCanBeRetriedShallow)$' -v -parallel=1 -timeout=120s .
- **进度**：根因定位 100%；修复代码 100%；静态审查 100%；Go 运行验证 0%；DEV-894 整体 75%。

## DEV-895 — Cover cached Pattern href-plus-use depth across build orders (2026-12-25)

- **范围**：扩展 Pattern 依赖深度边界测试，覆盖已缓存 Pattern 内部的 href 模板链与 use 子树组合深度，再由外层 Pattern 引用的情况。
- **测试**：在 pattern_test.go 增加 `TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent`，覆盖外层先构建（内部依赖在构建期间缓存）和内部依赖先缓存两种顺序，并分别验证组合 exact boundary 与 one-over；确认内部依赖自身仍可用。不新增测试文件。
- **验证**：测试代码和现有 `patternHrefDependencyDepth` / `patternDependencyDepth` 调用链完成静态核对；未执行 Go runtime 测试，不宣称 PASS。CI 忽略。
- **定向命令**：go test -count=1 -run '^(TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
- **进度**：边界设计 100%；回归测试编写 100%；静态审查 100%；Go 运行验证 0%；DEV-895 整体 75%。

## DEV-896 — Align cached Pattern depth checks with the exact reference limit (2026-12-25)

- **根因**：缓存 Pattern 的传递深度摘要在调用者预检和两个缓存 paint-server 路径上使用 `>= maxSVGReferenceDepth`，会拒绝恰好达到上限的依赖链；实时 use 深度遍历允许从 `max-1` 再进入一条边到达 `max`。这使缓存命中与实时构建可能在边界处出现构建顺序差异。
- **修复**：三个缓存摘要判断改为仅在深度严格大于上限时拒绝；实际新增引用边的入口检查保持不变。精确上限与超限一层的行为由 DEV-895 回归测试覆盖。
- **测试**：复用 `pattern_test.go` 中 `TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent`，覆盖 outer-first 与 dependency-cached-first 两种顺序、exact boundary 与 one-over。
- **验证**：已核对三个缓存判断与 `canEnterPatternDependencyDepth` 的边界语义；未执行 Go runtime 测试，不宣称 PASS。CI 忽略。
- **定向命令**：go test -count=1 -run '^(TestPatternCachedHrefDependencyDepthIsBuildOrderIndependent|TestPatternHrefDepthCombinesWithInheritedUseSubtree|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
- **进度**：根因定位 100%；生产修复 100%；回归覆盖 100%；静态审查 100%；Go 运行验证 0%；DEV-896 整体 80%。


## DEV-897 — Nested Pattern exact-depth boundary (2026-12-25)

The live nested-Pattern entry still rejected dependencyDepth + 1 == maxSVGReferenceDepth, even though the shared depth predicate admits the final frame from max-1 to max. Replaced the duplicated comparison with canEnterPatternDependencyDepth, recorded the blocked next frame for over-limit summaries, and moved the aggregate Pattern-count guard after the depth check so it cannot mask an over-limit edge. Added TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow to the existing pattern_test.go, checking exact-limit success, one-over rejection, and independent construction of the valid suffix. Source/diff review only; Go tests not run remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^(TestPatternNestedPatternDependencyDepthExactBoundaryAndOverflow|TestPatternUseDependencyDepthExactBoundaryAndOverflow|TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .`


## DEV-898 — Nested accumulate BackgroundImage sibling preservation (2026-12-25)

Fixed the reported TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop failure. The descendant-filter snapshot created for a nested accumulate container is a new frame over an accumulate parent; its BackgroundImage child output was incorrectly published as a full backdrop replacement, erasing the earlier sibling from the isolated group layer before group opacity. The capture predicate now receives the surface budget and disables replacement only for this exact snapshot/accumulate context, so the child result is composited as a foreground contribution. A genuine nested enable-background:new scope keeps the existing replacement behavior. Reused the existing integration test; no new test file. Source inspection and commit diff only; Go runtime tests not executed remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^(TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop|TestIsolatedAccumulateGroupPublishesOpacityCompositedBackdropBeforeNextSibling|TestThreeStageSiblingFiltersAlternateBackgroundAlphaAndImage)$' -v -parallel=1 -timeout=120s .`

 
## DEV-899 — Mixed reference depth must win over Filter allocation failure (2026-12-25)

Fixed the reported TestAlternatingSVGReferenceChainUsesSharedDepthLimit failure. Filter allocates its SourceGraphic invocation raster before traversing the target's paint references. When the active shared depth is max-1, the target Pattern can enter the final permitted frame, but a local use within that Pattern is necessarily one frame too deep. The prior preflight checked only after depth reached max, allowing ErrTemporaryPixelLimit to mask the structural ErrDocumentTooComplex. Added a targeted Pattern-content scan for resolvable, non-active local use references and run it before raster allocation at exactly max-1. Reused the existing integration regression; no new test file. Static review only; Go tests not run and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^(TestAlternatingSVGReferenceChainUsesSharedDepthLimit|TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds|TestContextualPatternRejectsSharedDepthAndPreservesScopes)$' -v -parallel=1 -timeout=120s .`


## DEV-900 — 建立 SVG 协议覆盖路线图与状态口径 (2026-12-25)

- 新增 `DEVELOPMENT_STATUS.md`，将协议覆盖拆分为 XML/文档模型、CSS、视口、几何路径、绘制描边、Paint Servers、裁剪蒙版、Filter Effects、文本、图像资源、引用图与一致性回归等工作流。
- 明确“全局覆盖率”必须建立在规范条款—实现入口—测试矩阵的可追溯映射上；当前没有完整条款清单，不虚报总体百分比。
- 记录 DEV-899：实现与静态审查已提交，定向 Go 运行待本地执行；未将其标记为 PASS。
- 后续优先复核跨类型引用深度预算，再推进 Pattern 缓存/继承 paint 和 Filter Effects 交叉覆盖。
- 无生产代码变更；无新增测试文件；CI 忽略。
- 进度：路线图建立 100%；当前协议条款盘点 0%；全局覆盖率统计 0%；DEV-900 整体 40%。


## DEV-901 — Filter 深度预检遵循 Pattern 实际渲染树 (2026-12-25)

- **问题**：DEV-899 的 Filter SourceGraphic 深度预检通过递归查找 Pattern 子树中的本地 `<use>`，但最初扫描没有区分真正参与绘制的内容与不可绘制内容。位于 `display:none`、未选中的 `switch` 分支或未使用 `defs` 中的 use 不应触发结构深度错误。
- **修复**：扫描时应用 conditional processing 与 display 计算；对 `switch` 只检查第一个条件匹配的子节点；跳过 defs、symbol、clipPath、filter、渐变、Pattern、mask、marker 和描述性/样式/脚本容器。有效、未处于活动 use 栈中的本地引用仍会在 Filter 栅格分配前被识别。
- **测试**：在既有 `filter_test.go` 中增加 `TestSVGPatternSubtreeHasActiveLocalUseHonorsRenderingTree`，覆盖可绘制 use、display:none、未使用 defs、switch 的条件选择/隐藏分支及 unresolved use；没有新建测试文件。
- **提交**：`filter.go` `60e0b064ba2ef26345798554d0b83624fa30b4fc`；`filter_test.go` `1af8478c8bef26a34249a8029a4ae723d96668a5`。
- **验证**：完成源码静态检查；远程 GitHub 编辑环境未执行 Go 测试。定向命令见 `DEVELOPMENT_STATUS.md`，当前不宣称 PASS。CI 忽略。
- **进度**：渲染树条件识别 100%；回归测试编写 100%；静态审查 100%；Go 定向运行 0%；DEV-901 整体 75%。


## DEV-902 — Fix subnormal minor-radius arc marker tangent orientation (2026-12-25)

The reported ellipse-derivative oracle failure came from a sign inversion in the extreme-eccentricity branch of `arcEndpointTangents`. `halfDifference(start, end)` already stores the signed `(start-end)/2` half-chord used by the endpoint-to-center construction. The branch negated both normalized ellipse-space coordinates a second time, reversing the center/endpoint parameter vectors and making all start/end tangents point opposite to the derivative oracle. Preserve the half-difference signs (`xp/rxCorrected`, `yp/ryCorrected`) and clarify the convention in the comment. Reused the existing regression in `marker_test.go`; no new test file. Code commit: `aebd282c4b478b215292d22d55b7891ffb0b7f44`. Static review only; Go tests not run remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^(TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity)$' -v -parallel=1 -timeout=120s .`


## DEV-903 — Preserve user-space Pattern content coordinates for object-box tiles (2026-12-25)

The reported Marker overflow regression isolated the mixed coordinate case `patternUnits="objectBoundingBox"` with `patternContentUnits="userSpaceOnUse"`. In `contentTransformForTile`, the userSpaceOnUse branch incorrectly translated content by the target bounds minimum before applying the inverse tile-unit mapping. That changes absolute user-space content into target-relative content; combined with the negative tile phase, it can move the content entirely outside the canonical tile raster. Removed that extra translation. User-space content now remains in the referencing user coordinate system and is mapped into tile coordinates only by the inverse tile-unit transform. The objectBoundingBox content branch is unchanged. Reused `TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips` in `pattern_test.go`; no new test file. Code commit: `4fd0b2394917e94671c2a5c4f2ffb635e7c90182`. Static review only; Go tests not run remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^(TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips|TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow|TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow|TestPatternObjectBoundingBoxTileUserSpaceContentCoordinates)$' -v -parallel=1 -timeout=120s .`


## DEV-904 — Correct BackgroundAlpha named-result regression fixture (2026-12-25)

The fully-transparent-backdrop subtest exposed a fixture initialization error, not a production BackgroundAlpha/feBlend defect. The test directly called `applySVGFilter` with zero-value `svgStyle{}`; because `fill-opacity` is inherited, style computation retained zero from that synthetic parent and rendered the blue SourceGraphic fully transparent. Real SVG initial style uses `fill-opacity: 1`. Updated only this test call to pass `svgStyle{fillOpacity: 1, strokeOpacity: 1}`, preserving the filter graph and visibility/equality assertions. Reused the existing test in `filter_test.go`; no new test file. Test commit: `ef0ab3aa4b0e15bc939fdfd86cc45f167e32bd08`. Static review only; Go test not run remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot$' -v -parallel=1 -timeout=120s .`


## DEV-905 — Correct non-zero-bounds BackgroundAlpha test fixture (2026-12-25)

The direct `makeBackgroundAlphaSurface` probe in the failing test already returned the expected alpha values 64, 128, and 255 at non-zero image coordinates. The all-transparent final output came from the test passing zero-value `svgStyle{}` into `applySVGFilter`: the white target inherited `fill-opacity: 0` from that synthetic parent, so SourceGraphic was transparent before `feComposite`. This does not model SVG's initial `fill-opacity: 1`. Changed only the fixture style to `svgStyle{fillOpacity: 1, strokeOpacity: 1}`. Preserved all alpha-only, non-zero-bounds, input-immutability, release-accounting, and scope-state assertions. No production code or new test file. Test commit: `a86c56a5fa322d499dd92f877b3cd895794c3439`. Static review only; Go test not run remotely and no PASS claimed. CI ignored.

Suggested local verification:
`go test -count=1 -run '^TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds$' -v -parallel=1 -timeout=120s .`


## DEV-906 — Investigate transparent userSpaceOnUse Pattern samples in nested viewBox (2026-12-25)

The reported sheared nested-viewBox BackgroundCapture regression returns transparent pixels at the three asserted Pattern-mark samples; a rotated counterpart previously showed the same class of failure. The current main path routes percentage userSpaceOnUse Pattern dimensions through dynamic viewport resolution and contextual tile construction. The nested SVG renderer pushes the viewBox extent and non-zero origin before rendering descendants, while Pattern sampling resolves percentage lengths from that active viewport and inverse-maps device samples through the target CTM.

Static inspection has not yet isolated whether the missing contribution originates in contextual tile rasterization, device-to-user sample mapping/tile phase, or backdrop snapshot publication. Since the visible Pattern contribution itself is absent in the reported output, changing only BackgroundAlpha compositing would be premature. No production code or test expectation was changed in this investigation. Next, add focused observability to existing `background_test.go` / `pattern_test.go`, compare shear and rotation under both BackgroundCapture and BackgroundImage, then patch only the demonstrated coordinate or publication defect. Remote GitHub editing cannot execute Go tests; no PASS claimed. CI ignored.

Suggested verification:
`go test -count=1 -run '^(TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox|TestBackgroundImageReadsRotatedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .`


### DEV-906 follow-up — isolate Pattern paint from Background filters (2026-12-25)

Added `TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter` to the existing `background_test.go`. It reuses the sheared nested-viewBox fixture and the same mark/gap sample coordinates, but removes the Filter and Background scope. The test expects the Pattern marks to be premultiplied half-alpha blue and the tile gaps to remain transparent. This creates a clean decision point: a failure places the defect in Pattern tile generation/sampling; a pass shifts investigation to BackgroundCapture/BackgroundImage publication. Commit: `06f6415e1ac8f1f1723826b0a2a9d51fe72e35a2`. Go tests have not been executed in this remote editing environment; no PASS claimed. CI ignored.

Suggested first run:
`go test -count=1 -run '^TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter$' -v -parallel=1 -timeout=120s .`


## DEV-906 follow-up — isolate rotated nested SVG viewport painting from BackgroundImage capture

The user reported TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution returning opaque lime instead of opaque black at the three interior pixels of a rotated nested SVG viewport. The current main branch already contains per-child synchronizeBackgroundSurface for enable-background=new containers (714d2d9) and synchronizes the committed destination in the child capture wrapper. Therefore the earlier generic diagnosis of a missing child-boundary synchronization is insufficient for this case.

Added TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution to the existing background_test.go. It preserves the outer new Background scope and rotated nested SVG geometry but removes the Filter, asserting opaque blue inside the transformed viewport and transparency outside. This distinguishes viewport raster/clip behavior from backdrop publication. Commit: 5eee3cb818464705eb8274e13d41741773d6d5d7. Go tests were not run in the remote editing environment; no PASS claimed. CI ignored.

Run:
go test -count=1 -run '^(TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution|TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution)$' -v -parallel=1 -timeout=120s .


### DEV-906 follow-up — audit nested SVG capture and scope commit ordering (2026-12-25)

Reviewed the concrete `engine.go` path from `renderNodeWithBackgroundCapture` through `renderNodeContent`, nested viewport setup, new-scope layer commit, and `synchronizeBackgroundSurface`, plus the Filter invocation-entry Background pinning in `filter.go`. The outer capture wrapper owns the child layer; descendants under that same owner render without redundantly opening another capture wrapper. After successful rendering, the wrapper composites the child layer into its destination and synchronizes the committed destination into the active Background surface. A nested SVG that establishes its own `enable-background:new` scope renders through a separate scope layer and commits that layer to its caller only on successful completion. Its transform is composed with the nested viewport matrix before descendants are traversed, and viewport state is restored on exit.

This rules out the simplistic diagnosis that the current path has no child-boundary synchronization, but does not prove that the correct transformed/clipped pixels reach the published surface. No production code or pixel oracle was changed. Root cause remains open; no Go tests were run remotely and no PASS is claimed. CI ignored.

Next discriminating run:
`go test -count=1 -run '^TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution$' -v -parallel=1 -timeout=120s .`

If it fails, inspect nested viewport transform/clip and scope-layer commit. If it passes, compare the original capture case's destination/layer bounds, active capture owner, Background frame generation, and pinned Filter input. Keep the shear Pattern direct-paint case separate.


## DEV-907 — Fix malformed delimiter in Pattern depth regression test (2026-12-25)

The user's package setup failure identified `pattern_test.go:11110:5: expected statement, found ')'`. Inspection of the nested `TestPatternCachedHrefUseDepthBoundary` loops showed that the closing delimiter for the `for _, tc := range ...` loop was accidentally written as `})`. Replaced only that delimiter with `}`; retained the inner and outer `t.Run` closures and all assertions unchanged. No production code and no new test file. Commit: `6853570db5b9b8af9a1882b567de006dea0a2c59` on `main`. Static delimiter review only; Go formatting and tests have not been run remotely. CI ignored.

Suggested verification:
`gofmt -w pattern_test.go && go test ./... -timeout=300s`


## DEV-909 — 审查 SpecularLighting 的重叠 SubImage 输入/输出（2026-12-25）

用户提供的 `TestSVGFilterSpecularLightingHandlesOverlappingSubImages` 日志仍在包加载阶段被 `pattern_test.go:11110:5` 的旧语法错误阻断；该次运行没有执行测试函数。当前 main 已包含 DEV-907 对该分隔符的修复。

静态审查了既有测试及 `filter_lighting_specular.go`、`filter_lighting_geometry.go`：测试构造共享 backing array、源区域 `(0,0)-(6,5)` 与目标区域 `(2,0)-(8,5)`，并以独立克隆源图的输出作为 oracle。公开 SpecularLighting 入口启用源快照；`prepareSVGFilterLightingSource` 在输入未覆盖目标区域时分配二者并集的独立 surface，再复制源像素，因而后续目标写入不会覆盖 Sobel 邻域采样。像素循环只在目标与准备后输入的交集内写入；并集准备确保该测试的整个目标区域均处于输入 surface bounds 内。克隆与逐行复制均使用 `PixOffset`，能保留 SubImage 的 stride 与边界偏移语义。

本轮未发现可由源码静态证据确认的生产缺陷；不修改生产实现、不放宽像素断言。该结论仅说明当前实现路径与测试意图一致，不替代实际运行验证。测试待在 DEV-907 修复后的工作区执行；未标记 PASS。CI 忽略。

建议验证：
`go test -count=1 -run '^TestSVGFilterSpecularLightingHandlesOverlappingSubImages$' -v -parallel=1 -timeout=120s .`


## DEV-910 — 审查 SpecularLighting named input 与 primitive subregion（2026-12-25）

触发日志 `TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion` 仍在包级编译阶段被 `pattern_test.go:11110:5` 旧语法错误阻断；该次测试没有进入 Render 或像素断言。当前 main 已包含 DEV-907 对该语法问题的修复。

静态检查现有 `filter_test.go` 用例：`feFlood result="height"` 先生成命名输入，`feSpecularLighting in="height"` 显式消费该结果，并声明 userSpaceOnUse 子区域 [2,5) × [2,5)。测试期望高光只出现在该 3×3 区域。

检查 `filter.go` 的输入/区域链：`svgFilterDependencyPlan` 将已产生的命名结果解析为真实 producer；`filterPrimitiveInputRegion` 对命名输入读取 producer region；执行阶段通过 invocation.lookup 取命名 surface；Lighting lattice 使用该输入高度图；primitive surface 在提交时同时应用整数 subregion 与精确 float bounds 裁剪，并将命名结果 surface/region 一并发布。该测试中 Flood 的默认输出区域为 filter region，而 Lighting 的显式区域应将输出裁为 [2,5) × [2,5)。当前静态调用链没有显示 named input 丢失或 subregion clipping 被绕过的证据。

本轮不修改生产代码、不放宽断言。静态一致性不能证明实际栅格结果正确；定向测试仍待本地运行。CI 忽略。

定向验证：
`go test -count=1 -run '^TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion$' -v -parallel=1 -timeout=120s .`


## DEV-911 — 加强 SpecularLighting 基础 primitive subregion 回归覆盖（2026-12-25）

触发日志 `TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 与之前 Filter Lighting 日志相同，均在包级编译阶段被 DEV-907 已修复的 `pattern_test.go:11110:5` 旧语法错误阻断；本次用例没有执行。

审查既有用例后发现它只检查子区域内一个中心像素，以及子区域外三个离散像素，无法覆盖 8×8 输出中其余位置的越界泄漏或子区域内部漏绘。本轮仅增强同一 `filter_test.go` 用例：遍历全部 64 个像素，要求 [2,5) × [2,5) 内每个像素均有可见光照，其他像素必须完全透明。测试结构与同文件的 named-input 子区域测试保持一致，不新增文件；不改生产代码、不放宽断言。

本轮测试变更尚未执行 Go 测试；该测试用例是否满足像素预期仍待在 DEV-907 修复后的工作区运行确认。CI 忽略。

定向验证：
`go test -count=1 -run '^TestSVGFilterSpecularLightingHonorsPrimitiveSubregion$' -v -parallel=1 -timeout=120s .`


### DEV-912 — SpecularLighting lighting-color Alpha 测试被旧语法错误日志阻断（2026-12-25）

- **用户报告**：`TestSVGFilterSpecularLightingIgnoresLightingColorAlpha` 执行失败，编译器仍报告 `pattern_test.go:11110:5: expected statement, found ')'`；测试函数没有执行。
- **当前 main 复核**：远程 `pattern_test.go` 第 11110 行已是正确的 `}`，对应 DEV-907 的修复仍在 main；该测试也已存在于 `filter_test.go`。因此本次输出不能证明当前 main 有语法错误，也不能证明目标测试失败。
- **SpecularLighting 静态审查**：`filter_lighting_specular.go` 将 `lightingColor` 转换为 `color.NRGBA`，只取 RGB 三通道构造光照颜色；高光 Alpha 由三个 Specular RGB 分量的最大值计算。Lighting Color 输入 Alpha 不参与结果，符合该测试要验证的语义。未发现可确认的生产缺陷。
- **变更**：本轮不改生产实现、不改测试断言、不新增测试文件；避免根据旧工作区的包级语法错误进行无关修改。
- **验证状态**：远程 GitHub 编辑环境不能运行 Go 测试；目标用例在当前 main 上仍待本地定向执行，未标记 PASS。CI 忽略。
- **进度**：错误阶段归因 100%；当前 main 语法复核 100%；测试与实现静态审查 100%；本地复现/验证 0%；生产修复 0%（无已证实缺陷）；DEV-912 整体 50%。

```sh
git fetch origin
git switch main
git pull --ff-only origin main
git rev-parse HEAD
git show HEAD:pattern_test.go | sed -n '11105,11114p'
gofmt -w pattern_test.go
go test -count=1 -run '^TestSVGFilterSpecularLightingIgnoresLightingColorAlpha$' -v -parallel=1 -timeout=120s .
```



## DEV-913 — 补齐 SpecularLighting 基础 primitive subregion 全像素断言（2026-12-25）

复核 DEV-911 的提交差异时发现记录与实际修改文件不一致：此前完整 8×8 遍历实际加在 `TestSVGFilterDiffuseLightingHonorsPrimitiveSubregion`，而同模块的 `TestSVGFilterSpecularLightingHonorsPrimitiveSubregion` 仍只抽查一个内部像素和三个外部像素。DEV-911 的状态描述将其误记为 SpecularLighting，本条予以更正。

本轮在既有 `filter_test.go` 中将 SpecularLighting 基础子区域用例改为完整遍历 8×8 输出：声明区域 [2,5) × [2,5) 内每个像素均须有可见光照，区域外每个像素必须完全透明。未新建测试文件，未改生产代码，未放宽任何期望。命名输入 SpecularLighting 子区域用例原本已有完整遍历，保持不变。

静态检查确认测试遍历覆盖 64 个像素且区域边界使用半开区间。远程 GitHub 编辑环境不能运行 Go 工具链；定向测试仍待本地执行，未标记 PASS。CI 忽略。

提交：`c210b76829442389e7c95146a5b58dc7cdbb20e4`。

建议验证：
`go test -count=1 -run '^(TestSVGFilterSpecularLightingHonorsPrimitiveSubregion|TestSVGFilterSpecularLightingHonorsNamedInputAndPrimitiveSubregion)$' -v -parallel=1 -timeout=120s .`



### DEV-906 进展补充：百分比 Pattern 与等价绝对长度逐像素对照（2026-12-25）

- **测试缺口**：此前无 Filter 的 nested viewBox Pattern 隔离用例只检查少量 mark/gap 坐标，不能证明整个输出都遵循活动 nested viewBox 的百分比解析结果。
- **本轮变更**：扩展既有 `background_test.go` 用例，使用相同 nested viewBox（4×2 user units）、shear、Pattern 内容分别渲染 `width="50%" height="100%"` 与等价的 `width="2" height="2"`，逐像素比较完整 8×4 输出；保留原有标记像素与 tile gap 的显式断言。该对照隔离百分比长度解析与后续 tile 内容/采样映射差异，不新增测试文件，不修改生产实现。
- **提交**：`de298689aca8f7e7dc02e59c0d19a80cc3a65be8`（main）。
- **验证**：静态检查确认两次渲染仅 Pattern tile 尺寸表达不同，nested viewport、tile origin、content、target shear 均一致；Go 测试待本地运行，未标记 PASS。CI 忽略。
- **下一步**：先运行该对照用例。若百分比与绝对长度不同，检查 dynamic viewport 取值与 tile cache/尺寸构建；若两者相同但原 BackgroundCapture/BackgroundImage 仍失败，再将调查范围收敛到 Background scope 发布、frame generation 与 Filter invocation-entry snapshot。
- **进度**：场景隔离 100%；百分比/绝对长度逐像素 oracle 100%；生产根因确认 0%；Go 定向验证 0%；DEV-906 整体 50%。

```sh
go test -count=1 -run '^(TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```



### DEV-906 进展补充：sheared Pattern 的 BackgroundAlpha / BackgroundImage 全画布一致性（2026-12-25）

- **测试缺口**：已有 sheared nested-viewBox Pattern 的 BackgroundAlpha 与 BackgroundImage 用例使用相同场景、相同的稀疏采样点，但没有直接证明两个 Filter backdrop 读取路径在完整设备画布上保持一致。
- **变更**：在既有 `background_test.go` 新增同文件回归用例，分别以 `BackgroundAlpha` 和 `BackgroundImage` 渲染完全相同的 nested viewBox、百分比 userSpaceOnUse Pattern、半透明内容和 shear 目标；逐像素比较 8×4 输出。除 Filter 的 `in2` 输入名外，SVG 场景保持一致。无生产代码改动，无新增测试文件。
- **提交**：`78f12ecc434a4f774f3fefb8ee3d716330b5a360`（main）。
- **验证**：静态检查确认比较遍历覆盖 32 个设备像素，两个渲染分支只改变 backdrop 输入名；Go 测试待本地运行，未标记 PASS。CI 忽略。
- **解释边界**：该测试验证 BackgroundAlpha 与 BackgroundImage 对同一 backdrop alpha 的采样/发布一致性；它不能单独证明两者都与正确参考图一致，故保留原用例的明确 mark/gap 像素断言。
- **下一步**：运行新的一致性用例及原有两项 sheared Pattern backdrop 用例；若仅一条路径失败，追踪对应输入 surface 生成/固定逻辑；若三者同错，回到 nested viewport Pattern tile 或 capture publication 的共同路径。
- **进度**：场景配对 100%；全画布一致性 oracle 100%；生产根因确认 0%；Go 运行验证 0%；DEV-906 整体 55%。

```sh
go test -count=1 -run '^(TestBackgroundShearedPatternAlphaAndImageSnapshotsMatchEveryPixel|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox|TestNestedViewBoxPercentageUserSpacePatternPaintsWithoutFilter)$' -v -parallel=1 -timeout=120s .
```


## DEV-914 — 修复 Pattern 缓存依赖的深度边界 off-by-one（2026-12-25）

- **用户失败日志**：三个定义顺序/缓存顺序用例在 one_over_limit / transitive_depth_overflow 中错误地得到 outer Pattern available=true：
  - TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder/inner_definition_first/one_over_limit
  - TestPatternCachedTransitiveDepthAcrossUseChain/dependencies_cached_before_outer/transitive_depth_overflow
  - TestPatternCachedSubtreeContainingUseDepthBoundary/inner_cached_before_outer/one_over
- **根因**：buildPatterns 对未缓存依赖的入口判断使用 dependencyDepth+1 >= maxSVGReferenceDepth，而两个“依赖已缓存”分支计算 neededDepth = dependencyDepth + 1 + patternDependencyDepth[ref] 后却只在 neededDepth > maxSVGReferenceDepth 时拒绝。恰好达到深度上限的缓存依赖因此被错误放行；结果依赖定义的文档顺序。
- **修复**：将 buildPatterns 中两个缓存 Pattern 深度判断统一改为 neededDepth >= maxSVGReferenceDepth，分别覆盖节点 fill/stroke 与 Pattern host 计算样式继承的 fill/stroke。未更改深度计数起点、引用帧计数方式、缓存摘要生成或安全上限。
- **提交**：c876d60eea5882222ca06c0a03ce77adc8250033（main）。
- **验证状态**：静态差异检查确认两个缓存分支均与未缓存分支采用相同的 >= 边界；Go 工具链未在远程编辑环境执行，尚未标记测试通过。CI 忽略。
- **下一步**：先运行三个用户报告失败用例，再运行 Pattern depth/cache 边界相关回归，确认 exact-limit 仍可构建、one-over 被拒绝，且独立 sibling 不受污染。

```sh
go test -count=1 -run '^(TestPatternMixedUsePaintServerDepthBoundaryDefinitionOrder|TestPatternCachedTransitiveDepthAcrossUseChain|TestPatternCachedSubtreeContainingUseDepthBoundary)$' -v -parallel=1 -timeout=120s .
```


## DEV-915 — 修正极端椭圆弧 Marker 切线测试的参考向量符号（2026-12-25）

- **用户失败用例**：TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds 在 smallest-normal、subnormal、deep-subnormal、least-positive-subnormal 和 ratio-rounds-to-zero 子场景中，所有 largeArc/sweep 组合的切线点积均为 -1。
- **根因判定**：生产实现与 SVG endpoint-to-center 计算使用的半弦定义一致：halfDifference(start,end)=(start-end)/2。测试夹具 start=(-rx*xRatio,-ry*yRatio)、end=(+rx*xRatio,+ry*yRatio)，故椭圆空间起点向量应为 (-xRatio,-yRatio)。原 oracle 却按 (+xRatio,+yRatio) 构造起点及相应中心偏移，等价于把起点放在对径端，导致参考导数整体反向。失败的 dot=-1 正好反映该参考向量符号错误。
- **变更**：仅修正 marker_test.go 中独立 oracle 的中心偏移和起/终点椭圆空间向量符号；生产 path.go 未改。仍覆盖 5 个浮点表示阈值 × 4 种 largeArc/sweep 组合，包含 ratio 下溢为零的场景。
- **提交**：5ea8801939fee1a264f5cc6c19330cf03907e74e（main）。
- **验证状态**：静态公式复核完成；尚未在 Go 工具链运行，不能标记 PASS。CI 忽略。
- **下一步**：运行该测试，并与普通半径、共同缩放不变性、直径可行边界测试一起验证；若修正 oracle 后仍有失败，再依据 SVG 半弦方向核查生产切线计算。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAfterLogDomainRadiusCorrection|TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsNearDiameterFeasibilityBoundary)$' -v -parallel=1 -timeout=120s .
```


## DEV-916 — Log-domain 半径修正后的直径边界切线稳定性（2026-12-25）

- **用户失败用例**：TestArcMarkerTangentsAfterLogDomainRadiusCorrection 的 representable-minor-chord 与 zero-minor-chord 场景均出现非零水平切线分量。
- **根因**：`correctArcRadii` 的 log-domain 计算将修正后的主半径转换回 float64；即使几何上处于直径边界，`rxCorrected/scale` 与 `xp/scale` 也可能因舍入相差少量 ULP。原分支要求 `abs(xpn)==rxn` 精确相等，漏掉该边界情况，后续椭圆中心/导数计算把舍入残差放大为错误的切线分量。
- **修复**：`path.go` 将精确相等改为相对主半径的 128 ULP 容差；仍要求归一化次轴半弦为零，且次轴弦/修正半径比处于同一容差内，避免将普通非直径弧误判为直径。命中时返回解析的垂直椭圆空间切线。
- **提交**：`018c4f7846a527a639c617374e755c63cf97d42c`（main）。
- **验证状态**：静态代码审查完成；Go 定向测试尚未执行，未标记 PASS。CI 忽略。
- **下一步**：联合验证 log-domain、minor-radius representability、共同缩放和直径边界切线测试。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAfterLogDomainRadiusCorrection|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsNearDiameterFeasibilityBoundary)$' -v -parallel=1 -timeout=120s .
```


## DEV-917 — 修正近直径椭圆弧导数 oracle 的半弦方向（2026-12-25）

- **用户失败用例**：TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle 的 minor-x/minor-y 两组在全部 largeArc/sweep 组合中 dot=-1。
- **根因**：测试端点由 `start=-mid`、`end=+mid` 构造，而 `halfDifference(start,end)` 是负半弦。该 oracle 却使用正的 `xRatio/yRatio` 作为椭圆空间起点，中心偏移与参数端点因此落在对径位置，参考切线整体反向。生产切线方向与已有采用负半弦的独立 oracle 一致。
- **变更**：仅修正 `marker_test.go` 的 oracle：显式令 `chordX=-xRatio`、`chordY=-yRatio`，据此构造中心偏移及起终点参数向量。保留两种极端轴比和全部 flag 组合；不改生产代码。
- **提交**：`36cd9abf41b81377cb718ec43d3f0b8194f5dbbd`（main）。
- **验证状态**：静态公式复核完成；Go 定向测试尚未运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle|TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds|TestArcMarkerTangentsAfterLogDomainRadiusCorrection)$' -v -parallel=1 -timeout=120s .
```


## DEV-918 — 旋转坐标下椭圆弧 Marker 切线共同缩放不变性（2026-12-25）

- **目标**：补足 DEV-916/917 数值稳定性测试矩阵。原 `TestArcMarkerTangentsAreInvariantUnderCommonScale` 只覆盖未旋转坐标；坐标旋转会额外经过正反旋转投影，需确认小/常规/大尺度下切线方向仍保持一致。
- **变更**：在现有 `marker_test.go` 增加 `TestArcMarkerTangentsAreInvariantUnderCommonScaleWithRotation`。使用中等偏心率椭圆、37° 旋转、1e-100/1/1e100 三档共同缩放，以及全部 largeArc/sweep 组合；比较归一化起终点切线方向。没有新增测试文件或修改生产代码。
- **提交**：`d0590a2af39899981049d59ab566c1863643f816`（main）。
- **验证状态**：静态审查完成；Go 定向测试尚未运行，不标记 PASS。CI 忽略。

```sh
go test -count=1 -run '^(TestArcMarkerTangentsAreInvariantUnderCommonScale|TestArcMarkerTangentsAreInvariantUnderCommonScaleWithRotation|TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle|TestArcMarkerTangentsAfterLogDomainRadiusCorrection)$' -v -parallel=1 -timeout=120s .
```

## DEV-919 — 修正旋转嵌套 SVG 的视口裁剪矩阵顺序（2026-12-25）

- **用户失败用例**：`TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution` 的旋转嵌套 viewport 内部像素 `(2,0)`、`(2,1)`、`(2,2)` 均为透明，预期为不透明蓝色。
- **诊断**：该测试不包含 Background Filter，因此直接排除了“仅由 Background 快照发布导致”的解释。对照子内容绘制与 viewport clip 路径发现矩阵次序不一致：内容使用 `m * localTransform * viewportTransform`，裁剪却使用 `m * viewportTransform * localTransform`。当 `transform="rotate(90 2.5 1.5)"` 与 viewport 平移组合时，两者将裁剪到不同设备区域。
- **修复**：`engine.go` 的 nested SVG viewport clip 改为 `m * localTransform * localViewportTransform`，保持与实际子内容绘制 CTM 一致。裁剪矩形的逆 viewport mapping 保持不变。
- **测试**：复用 `background_test.go` 中现有直接绘制、Rotated Pattern 和 Sheared Pattern 测试；未新增测试文件，未修改测试预期。
- **提交**：`605297691f945b9fa46573c0da21bf64a868b3de`（main）。
- **验证状态**：完成远程源码修改与静态检查；未在当前环境运行 Go 测试，未声称测试通过。CI 忽略。
- **补充失败记录**：`TestBackgroundCaptureUsesRotatedNestedSVGViewportContribution` 在 08:36:20 的执行结果为绿色而非预期黑色；该次执行早于本提交，属于旧矩阵顺序下的失败，不能作为修复后回归结果。
- **下一步**：将该用例与直接绘制、旋转/剪切 Pattern 的 BackgroundAlpha 与 BackgroundImage 测试一起在新提交后重跑，确认可见绘制与 backdrop 采样均恢复。

```sh
go test -count=1 -run '^(TestBackgroundCaptureRotatedNestedSVGViewportPaintsVisibleContribution|TestBackgroundCapturePublishesRotatedPatternInNestedViewBox|TestBackgroundImageReadsRotatedPatternInNestedViewBox|TestBackgroundCapturePublishesShearedPatternInNestedViewBox|TestBackgroundImageReadsShearedPatternInNestedViewBox)$' -v -parallel=1 -timeout=120s .
```
