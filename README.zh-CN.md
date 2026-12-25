# go-svg

> **实验性项目——仍在积极开发和测试中**
>
> 本项目目前尚不稳定。SVG 功能覆盖范围、渲染结果、API 和行为都可能随版本变化，部分功能可能尚未实现完整或尚未经过充分测试。请勿将当前版本视为完整、稳定或已达到生产就绪状态的 SVG 实现。在重要应用中使用前，请自行验证渲染结果并评估风险。

[English](README.md) | **简体中文**

一个自包含的、纯 Go 实现的 SVG 光栅化转换器。渲染器直接在本仓库中实现，仅使用 Go 标准库；不调用浏览器、Node.js、ImageMagick、Inkscape、CGO 或第三方 SVG 引擎。

## 功能概览

- **输入：** SVG 文档。
- **输出：** PNG、JPEG、GIF、BMP。
- **渲染结果：** 标准库 `*image.RGBA`。
- **运行依赖：** Go 标准库，不需要 CGO 或外部渲染程序。
- **Go 版本：** Go 1.23.0 及以上。

CSS 颜色解析支持短格式和长格式十六进制颜色、CSS 命名颜色（包括 `rebeccapurple`）、`rgb()`/`rgba()` 数值及百分比通道，以及使用角度、弧度和圈数单位的 `hsl()`/`hsla()`，包括斜杠形式的 alpha 语法。

## 当前 SVG 支持范围

当前实现是逐步完善中的原生渲染器，并非完整的 SVG 1.1 / SVG 2.0 实现。

已支持的主要内容包括：

- 基础图形元素：`svg`、`g`、`rect`、`circle`、`ellipse`、`line`、`polygon`、`polyline` 和 `path`。
- 路径命令：`M/L/H/V/C/S/Q/T/A/Z)。
- 填充与描边：继承样式、纯色、线帽、线连接、虚线数组、圆角矩形，以及非零和 evenodd 路径填充规则。
- 渐变：线性渐变和径向渐变，可用于填充与描边；支持渐变停止点、坐标模式、变换、引用继承，以及 pad/repeat/reflect 扩展方式。
- 变换与视口：嵌套仿射变换、`viewBox`、`preserveAspectRatio` 和椭圆变换几何。
- 透明度与可见性：透明度合成、`display`、继承的 `visibility` 和 `currentColor`，以及 CSS paint 的 `initial`/`inherit`/`unset` 处理。
- 局部引用：受支持图形和组的本地 `<use href="#id">` 实例化。
- 裁剪与蒙版：基础 `clipPath` 几何裁剪，以及本地 alpha / luminance SVG mask。
- 标记：路径几何的 `marker-start`、`marker-mid` 和 `marker-end)，包括自动方向、视口和 paint 继承等能力。
- 滤镜：支持多种有界滤镜原语及有序滤镜链，具体支持项和限制见下文链接的技术文档。
- Pattern：支持多种 `patternUnits` / `patternContentUnits` 坐标组合、变换、局部引用继承、嵌套 paint 和资源预算。
- 内嵌位图：`<image>` 和 `feImage` 支持受限的 Base64 data URI，格式为 PNG、JPEG 或 GIF。

### 尚未完整支持的内容

- SVG 文本仍在规划中；字体抽象和文本布局是后续主要工作方向。
- 外部图片 URL 和非 Base64 data URI 不会被加载；相关场景会明确报错。
- 不支持的元素或功能不会被静默忽略，而是返回明确错误。
- SVG 动态内容、SMIL、按时间采样的渲染以及 SVG 转 GIF 属于独立规划中的工作流，并非当前功能。
- 部分较复杂滤镜路径仍待本地测试和独立渲染器对照验收；已有实现不代表已通过完整一致性验证。
- XHTML / `foreignObject` 的完整布局与光栅化尚未支持。

滤镜原语、属性、边界条件及已知限制持续变化。请以代码、测试和开发文档为准，不要仅凭功能名称推断完整规范兼容性。

## 安装

```sh
go get github.com/jilieryuyi/go-svg
```

## 快速开始

```go
package main

import (
    "os"

    svg2image "github.com/jilieryuyi/go-svg"
)

func main() {
    source, err := os.ReadFile("input.svg")
    if err != nil {
        panic(err)
    }

    opts := svg2image.DefaultOptions()
    opts.Width, opts.Height = 512, 512

    pngData, err := svg2image.Convert(source, "png", opts)
    if err != nil {
        panic(err)
    }

    if err := os.WriteFile("output.png", pngData, 0644); err != nil {
        panic(err)
    }
}
```

## API

- `Render([]byte, Options) (*image.RGBA, error)`
- `RenderReader(io.Reader, Options) (*image.RGBA, error)`
- `Convert([]byte, format, Options) ([]byte, error)`
- `ConvertReader(io.Reader, format, Options) ([]byte, error)`
- `ToPNG([]byte, width, height) ([]byte, error)`

`Options.SVGVersion` 用于选择部分与 SVG 版本相关的静态渲染行为：

- 零值 `SVGVersion2` 保留现有 SVG 2 能力。
- `SVGVersion11` 使用 SVG 1.1 的径向渐变焦点位置调整规则，并忽略 SVG 2 专有的 `fr` 属性。

目前该选项只覆盖上述径向渐变版本差异，不代表渲染器已完整符合 SVG 1.1 或 SVG 2 的全部规范。

将宽度或高度中的一个设为 0，可根据 SVG 视口宽高比推导该尺寸。将 `Background` 设为 nil 可保留透明背景。

## 安全与资源限制

默认限制：

- 输入大小：16 MiB。
- 输出像素数：64 megapixels。
- XML 嵌套深度：256 层。
- 文档元素数：100,000。
- 单个元素属性数：256。
- 本地 `<use>`、渐变继承和嵌套 `clipPath` 引用链：各 256 层。
- 路径 token 数：4,000,000。
- 展平后的路径几何点数：1,000,000。
- 描边虚线数组：4,096 个值。

结构预算超限时会返回 `ErrDocumentTooComplex`。滤镜中间表面、Pattern tile 等也有独立或共享的像素预算。处理不可信 SVG 时，建议保留默认限制，并结合业务场景设置更严格的输入和输出上限。

## 开发文档与进度

项目的详细开发计划、功能状态和验收标准维护在以下文档中：

- [开发路线图（ROADMAP）](docs/ROADMAP.md)：分阶段实施计划、当前阶段和验收标准。
- [开发计划补充说明](docs/DEVELOPMENT_PLAN_ADDENDUM.md)：近期计划与状态补充。
- [增量开发进度](docs/INCREMENTAL_PROGRESS.md)：各增量任务和验证状态。
- [SVG 1.1 静态条款实现清单](docs/SVG11_STATIC_CLAUSE_LEDGER.md)：按规范条款追踪的实现状态。
- [协议覆盖情况](docs/SVG_PROTOCOL_COVERAGE.md)：当前协议和功能覆盖记录。
- [SVG 1.1 / SVG 2 一致性计划](docs/SVG_CONFORMANCE_PLAN.md)：条款级覆盖盘点和分阶段一致性工作流。
- [Pattern 验收标准](docs/PATTERN_ACCEPTANCE.md) 与 [Pattern 裁剪测试记录](docs/PATTERN_SLICE_CLIPPING.md)：Pattern 实现及验收情况。
- [文本布局计划](docs/TEXT_LAYOUT_PLAN.md)：后续文本布局和字体抽象工作。
- [动画计划](docs/SVG_ANIMATION_PLAN.md)：动态 SVG 和动画输出的规划。
- [enable-background 验收计划](docs/ENABLE_BACKGROUND_ACCEPTANCE.md)：SVG 1.1 `enable-background` / `BackgroundImage` 兼容性工作及限制。

这些文档会随实现推进而更新。某项功能已有代码或测试，不一定意味着它已经通过完整测试或独立渲染器一致性验收；请留意文档中标注的 pending、planned 和 acceptance 状态。

## 本地验证

运行测试和静态检查：

```sh
go test ./...
go vet ./...
```

运行 fuzz 测试示例（每项 30 秒）：

```sh
go test -run=^$ -fuzz=FuzzParseGradientReference -fuzztime=30s
go test -run=^$ -fuzz=FuzzRenderSmallSVG -fuzztime=30s
```

运行渐变描边基准测试：

```sh
go test -run=^$ -bench=BenchmarkRenderGradientStroke -benchmem
```

Fuzz 测试用于检查错误 paint 引用和小型 SVG 文档的健壮性；基准测试用于建立后续光栅化优化的性能基线，不构成性能承诺。

## 许可证

MIT，详见 [LICENSE](LICENSE)。
