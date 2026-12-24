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
