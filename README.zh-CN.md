[English](README.md) | **简体中文** | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 时代的 i18n — 集中管理 · 可追踪 · 可验证（Centralized · Traceable · Verifiable）</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **为人工审查而设计（Human-reviewable by design）。** AI 负责生成。人类负责审查。ai18n 让一切保持连接。

`ai18n` 把每条面向用户的消息和错误字符串集中到一份可审计的目录，并与译文、代码和校验关联。它语言中立：初始化时选择任意主 locale，所有其他 locale 平等对待。

## 痛点

- **散落各处的文案无从审计。** 硬编码在 Go handler、React/Vue/Angular 组件和脚本里的字符串看起来像普通代码，轻松逃过审查。
- **这里修了，那里忘了。** 改了一处，漏了重复文案或另一种语言，用户看到过期甚至互相矛盾的说明。
- **AI 局部修改会带来合规问题和真实损失。** agent 只更新英文，其他语言还保留旧文案甚至错误指令——损失落在程序员头上，而不是 AI。
- **不透明的 key 没法审。** `error.msg.42` 对审查者毫无意义。
- **没有门禁，漂移就会上线。** 缺 tag、占位符对不上、生成文件过期，直到生产环境才被发现。

## 核心特性

- **集中管理** — 一份 manifest + 各语言 JSON；前后端都不保留私有副本。
- **可追踪** — 稳定确定性 tag（`m_DrFj`）、可读变量（`M_EN_repay_shareholder_loan__DrFj`），以及精确的 `file:line` 与字节偏移位置。
- **可验证** — `ai18n check` 失败即拦截；`ai18n scan` 找出剩余硬编码文案。
- **面向人工审查** — 原文、译文、生成接口与调用行在同一处可见。
- **语言平等** — 支持任意 BCP-47 locale，无默认目标语言；可读的 Unicode/拼音标识符，可用 `locale_codes` 覆盖。
- **13 个代码生成目标** — Go、Python、JS/TS、React、Vue、Angular、Rust、PHP、Java、C#、Ruby、Kotlin；另有 CSV/TSV 表格和 agent 模板。
- **适配真实工作流** — YAML/JSON 配置、增量 SQLite 位置索引、可移植元数据轮询 `watch`、类 gitignore 忽略规则、单体静态 CLI。

设计与技术细节见 [`docs/design.zh-CN.md`](docs/design.zh-CN.md)（[English](docs/design.md) · [日本語](docs/design.ja.md) · [한국어](docs/design.ko.md) · [Español](docs/design.es.md)）以及 [`docs/technical.md`](docs/technical.md)。

## 安装

每个渠道在 [`docs/install/`](docs/install/README.md) 下都有完整页面，并在对应位置提供渠道 README：

- **GitHub Releases** — [指南](docs/install/github-releases.md)：预编译静态二进制与归档包。
- **go install** — [指南](docs/install/go-install.md)：`go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1`（Go 1.27+）。
- **npm（JavaScript/TypeScript 包）** — [指南](docs/install/npm.md) · [`npm/README.md`](npm/README.md)：`npm install -g @good4everyone/ai18n`（Node.js CLI 启动器 + WebAssembly API；安装后的命令是 `ai18n`）。
- **Homebrew** — [指南](docs/install/homebrew.md) · [`Formula/README.md`](Formula/README.md)：`brew tap FachengG/ai18n https://github.com/FachengG/ai18n`、`brew trust --tap FachengG/ai18n`（Homebrew 7+）、`brew install ai18n`。
- **源码构建** — [指南](docs/install/source.md)：Go 1.27+，`make build`。

Linux 和 macOS 已验证；Windows 二进制会发布，但 Windows 运行时行为（包括 `watch`）尚未测试。

## 快速开始

```bash
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" --translation zh-CN="偿还股东借款"
ai18n check
ai18n update      # 刷新引用位置、SQLite 索引、生成文件
ai18n locations   # 精确 file:line 与字节偏移
ai18n generate    # 重新生成已配置接口
ai18n scan        # 可选：找出待迁移的硬编码文案
ai18n export translations.csv   # 可选：表格往返
```

参见 [`TUTORIAL.md`](TUTORIAL.md)、[`docs/cli.md`](docs/cli.md)、[`docs/configuration.md`](docs/configuration.md) 和 [`docs/codegen.md`](docs/codegen.md)。

## 前后端与示例

代码生成覆盖 `react`/`vue`/`angular` 以及纯 `javascript`/`typescript` 前端，和 `go`/`python`/`javascript`/`typescript`/`rust`/`php`/`java`/`csharp`/`ruby`/`kotlin` 后端。成对示例：[Vue + Go](examples/vue/README.md) · [React + Python](examples/react/README.md) · [Angular + JavaScript/Node.js](examples/angular/README.md)。框架接入见 [`docs/frameworks.md`](docs/frameworks.md)。

## 文档

从 [`docs/README.md`](docs/README.md) 开始。详细文档（除设计文档外为英文）：

- **分渠道安装** — [`docs/install/README.md`](docs/install/README.md)：[GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [Homebrew](docs/install/homebrew.md) · [源码](docs/install/source.md)
- **设计与技术** — [`docs/design.zh-CN.md`](docs/design.zh-CN.md)（多语言） · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **集成** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`TUTORIAL.md`](TUTORIAL.md)
- **工作流** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`agents/README.md`](agents/README.md) · [`examples/README.md`](examples/README.md)
- **渠道 README** — [`npm/README.md`](npm/README.md) · [`Formula/README.md`](Formula/README.md)
- **项目** — [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md) · [`CHANGELOG.md`](CHANGELOG.md)

## 开发

```bash
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # 校验示例并运行 Go/Python/Node 测试
make npm-test         # 构建 WASM 并测试 npm 包（Node 18+）
```

## 联系

由 **Facheng Guo** 创建并维护。

- 问题与功能请求：[GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 其他联系方式见英文 [README.md](README.md) 的 Contact 部分。
