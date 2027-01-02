[英语](../../README.md) | [中文](README.zh-CN.md) | [日语](README.ja.md) | [韩语](README.ko.md) | [西班牙语](README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 时代的 i18n — 集中管理 · 可追踪 · 可验证</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="../../LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **为人工审查而设计。** AI 负责生成。人类负责审查。ai18n 让一切保持连接。

`ai18n` 把每条面向用户的消息和错误字符串集中到一份可审计的目录，并与译文、代码和校验关联。它语言中立：初始化时选择任意主 locale，所有其他 locale 平等对待。

## 为什么选择 ai18n？

- **散落各处的文案无从审计。** 硬编码在 Go 请求处理器、React/Vue/Angular 组件和脚本里的字符串看起来像普通代码，轻松逃过审查。
- **这里修了，那里忘了。** 改了一处，漏了重复文案或另一种语言，用户看到过期甚至互相矛盾的说明。
- **AI 局部修改会带来合规问题和真实损失。** 智能体 只更新英文，其他语言还保留旧文案甚至错误指令——损失落在程序员头上，而不是 AI。
- **不透明的 key 没法审。** error.msg.42 对审查者毫无意义。
- **没有门禁，漂移就会上线。** 缺 tag、占位符对不上、生成文件过期，直到生产环境才被发现。

## 核心特性

- **集中管理** — 一份 manifest + 各语言 JSON；前后端都不保留私有副本。
- **可追踪** — 稳定确定性 tag（DrFj）、可读变量（EN_DrFj_hello_world），以及精确的 file:line 与字节偏移位置。
- **可验证** — ain check 失败即拦截；ain scan 找出剩余硬编码文案。
- **面向人工审查** — 原文、译文、生成接口与调用行在同一处可见。
- **语言平等** — 支持任意 BCP-47 locale，无默认目标语言；可读的 Unicode/拼音标识符，可用 locale_codes 覆盖。
- **14 个语言目标 + 9 个运行时/资源目标** — Go、Python、JavaScript、TypeScript、React、Vue、Angular、Rust、PHP、Java、C#、Ruby、Kotlin、Swift——另有 `apple_strings`、`go_runtime`、`vue_runtime`、`namespace_manifest`、`key_map`、`locale_json`/`locale_json_keyed`、`markdown`/`template` 输出，以及 CSV/TSV 表格和智能体模板。
- **适配真实工作流** — YAML/JSON 配置、增量 SQLite 位置索引、可移植元数据轮询 watch、类 gitignore 忽略规则、单体静态 CLI。

设计与技术细节见 [`docs/design.md`](../design.md) ([English](../design.md) · [简体中文](../design.zh-CN.md) · [日本語](../design.ja.md) · [한국어](../design.ko.md) · [Español](../design.es.md)) · [`docs/technical.md`](../technical.md)。

## 安装

每个渠道在 [`docs/install/`](../install/README.md) 下都有完整页面，并在对应位置提供渠道 README：

- **GitHub Releases（macOS 与 Linux 推荐）** — [指南](../install/github-releases.md): 预编译静态二进制与归档包；macOS 可直接用 curl 下载 ain-darwin-arm64（Apple Silicon）或 ain-darwin-amd64（Intel）。
- **go install** — [指南](../install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **npm（JavaScript/TypeScript 包）** — [指南](../install/npm.md) · [`npm/README.md`](../../npm/README.md): `npm install -g @good4everyone/ai18n@latest` （Node.js CLI 启动器 + WebAssembly API；安装后的命令是 ain——仅因比 ai18n 更短、输入更方便（无需输入数字），无其他语义变化）。
- **源码构建** — [指南](../install/source.md): Go 1.27+, `make build`.

Linux 和 macOS 已验证；Windows 二进制会发布，但 Windows 运行时行为（包括 watch）尚未测试。

## 快速开始

```bash
# ain 是 ai18n 的缩写，方便快速输入。
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # 刷新引用位置、SQLite 索引、生成文件
ain locations   # 精确 file:line 与字节偏移
ain generate    # 重新生成已配置接口
ain scan        # 可选：找出待迁移的硬编码文案
ain export translations.csv   # 可选：表格往返
```

参见以下文档： [`docs/TUTORIAL.md`](../TUTORIAL.md) · [`docs/cli.md`](../cli.md) · [`docs/configuration.md`](../configuration.md) · [`docs/codegen.md`](../codegen.md)

- **适配大规模与遗留迁移** — 层级点分语义 key（`ain add` 对新的显式 key 和 tag 定向重命名严格校验；`--allow-legacy-key`/`strict_keys: false` 仅用于遗留迁移；省略 `--key` 自动派生 `default.<source_slug>`；既有旧 key 保持可读，并由 `ain doctor`/`check --json` 报告 `nonconforming_key_count`/`nonconforming_keys`），以及可选 context/namespace/scope 元数据、原子批量添加（文件、内联 JSON 或 `-` 标准输入）、遗留 JSON migrate、doctor 诊断和精确保留空白的原文。

- **可上生产的生成运行时** — 带嵌入目录与按 scope 过滤视图的 go_runtime、面向 macOS/AppKit 应用的自包含 Swift 运行时（覆盖 Swift 代码字面量与内置 `apple_strings` 目标生成的 `Localizable.strings`/`InfoPlist.strings`）、响应式 Vue 运行时 + I18nT、namespace_manifest、前端使用扫描、可配置占位符顺序，以及生成物来源头。

## 支持的架构与实际项目验证

只有实际运行并记录结果的架构才会标为“实际项目验证”。临时副本验证不会修改原项目；下表中的采用项目表示已在该项目真实目录与生成产物上运行 ai18n。

| 架构 / 技术栈 | 支持的代码生成 | 示例 / CI | 实际项目验证 |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](../../examples/vue/README.md) (CI) | **已被两个 Vue 3 + Go 项目实际投产使用**：高效完成完整目录迁移，并在真实目录上运行 Vue + Go 运行时/代码生成以及 `ain check`/`scan`/`update` 门禁。 |
| **React + Python** (Flask / FastAPI / Django 适配) | `react`, `python` | [`examples/react/`](../../examples/react/README.md) (CI) | 尚未在外部项目上验证。 |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](../../examples/angular/README.md) (CI) | 尚未在外部项目上验证。 |
| **其他支持组合** (Go 后端 + React/Vue/Angular；Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin/Swift 代码生成 + 任意支持的前端) | 全部 23 个目标 | 单元测试 / 代码生成测试 | 尚未在真实项目上验证，仅有针对真实项目中 Swift 6 macOS/AppKit 应用的临时副本验证：生成的 `I18n.swift` 编译通过，语言切换、插值、`ain scan` 与 `frontend_source_dirs` 均正常工作；欢迎提交报告。 |

遗留目录（legacy catalog）迁移非常适合由 AI agent 协助完成：ai18n 的确定性目录、校验与 fail-closed 检查使 agent 驱动的迁移快速且可靠。Vue 3 + Go 已完成端到端迁移且效率良好（两个真实项目）；其他技术栈组合仍需更多真实项目数据点，才能标记为已验证。

维护者在不同架构中持续使用 ai18n，并随真实项目的验证结果扩充此表。

测试了某种技术栈？可以让你的 AI 智能体按结构整理一份集成报告（架构、规模、命令、结果、缺口、脱敏后的产物），然后提交 [集成报告](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

请勿包含专有文案、客户数据或密钥；只有在复现结果后，该架构才会被加入“实际项目验证”列。参见 [问题模板](../../.github/ISSUE_TEMPLATE/integration-report.md) 和 [`docs/frameworks.md`](../frameworks.md).

## 文档

从 [`docs/README.md`](../README.md) 开始。详细文档（除设计文档外为英文）：

- **分渠道安装** — [`docs/install/README.md`](../install/README.md): [GitHub Releases](../install/github-releases.md) · [go install](../install/go-install.md) · [npm](../install/npm.md) · [源码](../install/source.md)
- **设计与技术** — [`docs/design.md`](../design.md) (多语言) · [`docs/technical.md`](../technical.md) · [`docs/configuration.md`](../configuration.md) · [`docs/cli.md`](../cli.md) · [`docs/codegen.md`](../codegen.md)
- **集成** — [`docs/integration.md`](../integration.md) · [`docs/frameworks.md`](../frameworks.md) · [`docs/faq.md`](../faq.md) · [`docs/TUTORIAL.md`](../TUTORIAL.md)
- **工作流** — [`docs/translation-tables.md`](../translation-tables.md) · [`docs/agents/README.md`](../agents/README.md) · [`examples/README.md`](../../examples/README.md)
- **渠道 README** — [`npm/README.md`](../../npm/README.md)
- **项目** — [`docs/CONTRIBUTING.md`](../CONTRIBUTING.md) · [`docs/SECURITY.md`](../SECURITY.md) · [`docs/CHANGELOG.md`](../CHANGELOG.md)

## 开发

```bash
# ain 是 ai18n 的缩写，方便快速输入。
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # 校验示例并运行 Go/Python/Node 测试
make example-matrix   # 完整示例矩阵：严格扫描、README 链接、后端测试
make example-matrix-full  # 矩阵 + npm/pip 依赖 + 前端构建
make npm-test         # 构建 WASM 并测试 npm 包（Node 18+）
```

## 联系

由 Facheng Guo 创建并维护。

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 问题与功能请求: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 其他联系方式见英文 [README.md](../../README.md) 的 Contact 部分。

## 许可协议

基于 MIT License 发布。
