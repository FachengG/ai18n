<p align="center">
  <a href="README.md"><img alt="English" src="https://img.shields.io/badge/English-1f6feb?style=for-the-badge"></a>
  <a href="README.zh-CN.md"><img alt="简体中文" src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-d73a4a?style=for-the-badge"></a>
  <a href="README.ja.md"><img alt="日本語" src="https://img.shields.io/badge/%E6%97%A5%E6%9C%AC%E8%AA%9E-bc4c00?style=for-the-badge"></a>
  <a href="README.ko.md"><img alt="한국어" src="https://img.shields.io/badge/%ED%95%9C%EA%B5%AD%EC%96%B4-0e8a16?style=for-the-badge"></a>
  <a href="README.es.md"><img alt="Español" src="https://img.shields.io/badge/Espa%C3%B1ol-6f42c1?style=for-the-badge"></a>
</p>

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 时代的 i18n — 集中管理 · 可追踪 · 可验证（Centralized · Traceable · Verifiable）</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **为人工审查而设计（Human-reviewable by design）。**
> AI agent 可以快速生成和更新消息，但最终交付的内容仍然需要人来理解、审查和批准。`ai18n`
> 把标准原文、译文、稳定标识符、代码引用和生成接口通过同一份可审计的 manifest
> 串联起来。审查者不必在散落的文件里翻找，就能跨 locale、跨代码追踪一条消息。
> 变更始终可识别，引用始终稳定，自动化校验会在不一致之处进入生产环境之前将其拦下。
>
> **AI 负责生成。人类负责审查。ai18n 让一切保持连接。**

`ai18n` 是一个独立的 Go CLI 和库，把每条面向用户的消息收进同一份可审计的目录（catalog），并与译文、代码和校验保持关联——专为「AI 编程 agent 写代码，而人仍然要阅读、审查和翻译最终上线的文案」的项目打造。它语言中立：用 `ai18n init --source-locale <locale>` 选择一个**主 locale**（任何 BCP-47 风格标签都可以：`en-US`、`zh-CN`、`ja-JP`、`fr-FR`、`ko-KR`、`ar` 等），其余每种语言都以同样方式对待。

```text
config -> manifest.json -> locales/<locale>.json -> generated Go/React/Vue/... + CSV/TSV tables -> ai18n check
                              |
                              +-> SQLite variable-location index (ai18n locations)
```

## 痛点

AI 编程 agent 写代码很快，但硬编码的界面文案和错误字符串会散落在整个代码库中：

- **散落各处的文案无从审计。** 字符串分布在 Go handler、React 组件、Vue 管理后台和脚本里。硬编码字面量看起来就像普通代码，很容易从审查中溜过去。
- **这里修了，那里忘了。** 更新一处却漏掉另一个文件、另一个前端或另一种 locale 中的重复文案，产品里就会出现同一句话的两个版本。
- **各 locale 逐渐漂移。** 每个前端和后端各自维护自己的措辞；译文落后于主语言原文，直到用户看到破损或过时的句子。
- **生成文件和译文悄无声息地过期。** 一边加了占位符、某个 locale 缺了 tag，或者生成的接口与目录不再一致——如果没有失败即拦截的校验，缺陷就会直接发布。
- **不透明的 key 和裸字面量让 AI 的修改无法审查。** `error.msg.42` 对审查者毫无意义，而直接修改原始字符串既容易漏看，又难以跨语言核对。
- **硬编码字符串完全绕过 i18n。** 没有扫描器，AI agent 依然可以直接在代码里写 `<button>Submit</button>` 或 `errors.New("Payment failed")`。
- **AI 只改部分语言会带来合规问题和真实损失。** AI agent 可能只更新英文文案，其他 locale 仍保留旧措辞；客户看到不一致、令人困惑甚至错误的指令——这是合规问题和真实损失，责任落在程序员身上，而不是 AI。

## 需求

- **一个集中管理的目录**，覆盖 Go 后端、React/Vue（以及 JS/TS）前端和其他常见技术栈中的每条消息与错误字符串。
- **可读的标识符**，例如 `M_EN_repay_shareholder_loan__DrFj`，而不是不透明的数字 key。
- **每种语言一律平等。** 主语言在 init 时选定；附加语言与之对称。没有任何硬编码，也不存在默认目标语言。
- **可由机器校验的一致性。** 缺失的翻译、未知 tag、过期文件、格式动词与 `{placeholder}` 漂移，以及原始字面量调用一律让校验失败，而不是仅发出警告。
- **可追踪的审查。** 每条消息都映射到它的变量、原文、各语言译文以及精确的 `file:line` 引用，人和 agent 都可以在代码与文案之间跳转。
- **可导出的翻译表**，人类或其他 AI agent 都能编辑并重新导入，回程时还会经过原子校验。
- **单个可分发的二进制**，可通过 GitHub Releases、`go install`、npm（CLI + JS/TS/WASM API）和 Homebrew 获取，采用配置优先的工作流，无需任何运行时服务。

## 为什么选择 ai18n

### 集中管理 · 可追踪 · 可验证 — Centralized · Traceable · Verifiable

- **集中管理 — Centralized。** manifest 是唯一事实来源。每条消息只记录一次，带有稳定 tag、标准的主语言原文和引用位置；locale 文件、生成接口和校验全部由它派生，前端和后端都不保留私有副本。
- **可追踪 — Traceable。** 稳定 tag 把代码和文本解耦，可读变量让调用点自解释（`i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)`），SQLite 位置索引（`ai18n locations`）加上 manifest 引用，把每条消息指向它的 locale 文件和精确代码行。人工审查者可以沿一条字符串从 Go 后端错误追到 React/Vue 界面再追回来，不必在散落的文件中 grep。
- **可验证 — Verifiable。** `ai18n check` 失败即拦截：缺失或未知 tag、空译文、`%` 动词与 `{name}` 占位符的数量或顺序不匹配、过期的生成文件、seed 漂移、无法解析的引用，以及原始 `i18n.M("literal")` 调用都会让构建失败。`ai18n scan` 则额外提供尽力而为的检测，在硬编码的前端或后端文案绕过目录之前将其发现。

### 其他设计取舍

- **面向人工审查的审查面。** 前端文案和后端错误位于同一目录、同一 locale 文件夹中，由 tag 和生成引用相互关联；审查者打开一个 pull request 即可同时看到原文、译文、生成接口和所有使用行。`README.md`、`docs/` 和 agent 模板把工作流写得清清楚楚。
- **确定性的 seeded tag 无需数据库。** tag 短小、便于手写、构造上无碰撞，并可逆推回其槽位，没有运行时随机数或重试循环。seed 存储在 manifest 中；修改或丢失它会让所有 tag 重置，因此只在 init 时选择一次。
- **生成源码 + 表格贴合人类与 AI agent 的工作流。** `generate` 输出原生源码；`export` 输出 CSV/TSV 表格；`import` 原子地应用修改；`check` 校验全部内容。agent 负责编辑它擅长的内容，工具负责生成和校验。
- **配置优先且为单个二进制。** 一次 `ai18n init` 以 JSON 或 YAML 记录路径和源 locale（保留已有目标）；后续命令自动发现它。CLI 是静态二进制，在任何仓库或 CI 流水线中落地都无需运行时。

技术亮点：通过 `github.com/FachengG/handyid v1.0.3` 实现确定性 tag（打乱顺序的 20 字符字母表、四轮 Feistel 置换、宽度 4–12、4,311,578,947,360,000 个槽位）、保留 Unicode 的标识符并自动以 Unidecode 音译作为回退、严格的 YAML/JSON 配置解析、SQLite 位置索引，以及 Go AST 扫描。详情见 [`docs/technical.md`](docs/technical.md) · [运行时 FAQ](docs/faq.md)。

## 特性

- **配置优先，支持 YAML 或 JSON** — `ai18n init --source-locale <locale>` 默认写入 `.ai18n.json`，使用 `--config ai18n.yaml` 则写入 YAML。后续命令自动发现 `.ai18n.yaml`、`.ai18n.yml`、`ai18n.yaml`、`ai18n.yml`、`.ai18n.json` 或 `ai18n.json`（第一个匹配者生效），也可用 `--config` 指定；两种格式都会拒绝未知字段。
- **语言中立** — 任何 BCP-47 风格 locale 都可以（`zh-CN`、`ja-JP`、`ko-KR`、`fr-FR`、`it-IT`、`de-DE`、`es-ES`、`pt-BR`、`ar` 等）；没有默认目标语言。P.S. 表格列出了常见的正式 locale，`manifest.json` 中的 `locale_codes` 允许你添加或覆盖自己的标识符 token。
- **稳定的变长 tag** — `m_` + 按槽位分配的 4–12 字符编码。内置默认 seed 为 `"ai18n"`；自定义 seed 只能在 init 时等同于 init 时通过 `--seed <seed>` 或 `--random-seed`（`ai18n-<16 hex>`，即 `ai18n-` 加 16 位十六进制，例如 `ai18n-3f9a1c2b7d4e5f60`）指定，用于有意划分独立命名空间；修改或丢失 seed 会重置全部 tag。一个 4 字符段可容纳 160,000 个 tag，之后编码增长为 5 到 12 个字符。
- **可读、感知 locale 的变量名** — `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`（即 `M`/`m` 前缀 + 主语言代码 + 有意义的单词 + `__` + tag 后缀），例如 `M_EN_repay_shareholder_loan__DrFj`（Go）、`m_EN_repay_shareholder_loan__DrFj`（React/Vue/Python/JS/TS），对全大写常量目标写作 `M_EN_REPAY_SHAREHOLDER_LOAN__DrFj`，中文源则写作 `M_CN_美好的一天__eH3P`。如果目标编译器无法接受原字符，标识符会自动降级为 Unidecode 拼音/罗马化 ASCII 单词。
- **多语言 JSON 文件** — 每种 locale 一个 `<locale>.json`，把 tag 映射到文本；主语言文件把 tag 映射到标准原文。
- **前端与后端** — React（`I18nProvider`/`useI18n`）、Vue（`createI18n`/`provideI18n`/`useI18n`）、Angular（`@Injectable` `I18nService`，提供 `configure`/`t`）、Go（`MessageKey` 或常量）、Python、JavaScript/TypeScript、Rust、PHP、Java、C#、Ruby 和 Kotlin。
- **可由人工审查的产物** — `generate` 输出源文件，`export` 输出 CSV/TSV 表格，`import` 原子地应用修改，`check` 校验全部内容。`docs/faq.md` 覆盖语言切换、插值、复数、日期/数字、SSR/hydration、缺失翻译以及 Go↔React 共享的后端错误。
- **硬编码文案扫描器** — `ai18n scan` 对原始 `i18n.M("literal")` 调用报告**错误**，对疑似硬编码的界面/错误文案（JSX 文本/属性、对话框、toast、Go error/http/gin 消息、Python 消息）报告**警告**，支持 `ai18n-ignore`、`ai18n-ignore-file` 和 `scan_ignore` 规则，以及供 CI 使用的 `--strict`。它为 agent 循环而设计：scan → 用 `ai18n add` 添加 → 用 `ai18n check` 校验。
- **忽略规则（gitignore 风格）** — 配置 `ignore`（项目相对路径、前缀或 glob）以及任意目录下的 `.ai18nignore` 或 `ai18nIgnore` 文件（每行一个模式，`#` 注释）可排除生成目录、vendor 等，作用于 Go 源码扫描、manifest 位置、SQLite 位置索引、`watch` 和 `scan`。模式相对于所在目录；嵌套文件按根→更深层叠加，靠后的匹配生效，`!` 可重新包含（受 gitignore 限制：无法重新包含位于被忽略父目录下的文件）。支持 `*`、`**`、`?`、`[...]`、前导 `/` 锚定、结尾 `/` 目录和结尾 `/**` 子树；不含 `/` 的模式匹配任意路径段。忽略文件本身从不被扫描。`scan_ignore` 仍仅作用于扫描器，内置跳过目录保持不变。
- **SQLite 变量位置索引 + watch** — `ai18n update` 维护 `backend/i18n/locations.sqlite`（`locations_db` 可配置），为每条消息引用保存文件、从 1 开始且便于人工阅读的 `line`，以及精确 `i18n.VarName` 选择器表达式的 0 起始 `start_byte`..`end_byte` 字节偏移，便于 AI/编辑器直接修改。更新是增量的：`indexed_files` 记录每个 Go 文件的 SHA-256、大小和 `mtime_ns`；大小与 mtime 未变时无需读取内容即可复用已有行，仅元数据变化但 SHA-256 相同时保留已有行并更新元数据，内容变化或新增文件会重新解析并替换其行，已删除的文件会被移除（`ai18n check` 仍执行完整独立扫描）。`ai18n locations [--tag|--variable|--source|--file] [--json]` 输出 `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source`（JSON 包含 `start_byte`/`end_byte`）；`ai18n watch [--interval <duration>] [--once]` 先执行一次更新，然后仅通过忽略规则轮询文件元数据（路径、大小、纳秒级 mtime）——不会在每个间隔读取所有文件内容——并在元数据变化时运行 Update（`--once` 只执行一次更新后退出）。轮询间隔来自配置 `watch_interval`（Go duration 字符串，默认 `30s`，允许范围 `100ms..24h`）；`--interval` 可覆盖，`init --watch-interval <duration>` 会保存该配置。无效或超出范围的值会被拒绝。库 API：`Manager.Watch`、`ValidateWatchInterval`、`DefaultWatchInterval`、`MinWatchInterval`、`MaxWatchInterval`。所有平台都使用元数据轮询（不依赖 fsnotify/inotify），采用类似 air `poll = true` 的权衡，同一实现预期可在 Windows、Docker Desktop 和 WSL2 上工作；macOS 与 Linux 已验证，Windows 二进制会构建并发布，但尚未在 Windows 上实测运行时行为（包括 `watch`）。
- **失败即拦截的校验** — manifest/seed/tag 完整性、locale 完整性、`en*` 的 CJK 规则、格式动词、`{placeholder}` 数量/顺序、引用位置、生成文件，以及原始 `i18n.M("...")` 调用。`--json` 输出可供 CI 和 agent 使用。
- **JS/TS + WebAssembly npm 包** — `npm install -g @good4everyone/ai18n` 提供 `ai18n` CLI 启动器；`import { loadAi18n } from "@good4everyone/ai18n"` 基于 Go 编译的 WASM 核心提供确定性的 tag/变量名/locale code 辅助函数，带 TypeScript 类型并支持 Node/浏览器。
- **极少依赖，单个静态二进制** — `github.com/FachengG/handyid v1.0.3`、`github.com/mozillazg/go-unidecode v0.2.0`、`gopkg.in/yaml.v3 v3.0.1`、`modernc.org/sqlite`（纯 Go）；CLI 以单个静态可执行文件安装。

## 安装

### GitHub Releases（预编译二进制与归档包）

预编译的静态二进制（`CGO_ENABLED=0`）发布在
[GitHub Releases](https://github.com/FachengG/ai18n/releases/latest)。每个原始
资产都是对应平台的独立可执行文件——下载它、赋予可执行权限，放进 `PATH` 即可。

| 平台 | 原始二进制资产 | 归档包 |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86（32 位） | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |
| 校验和（全部资产） | `checksums.txt` | |

每个归档包包含 `ai18n`/`ai18n.exe`、`LICENSE` 和 `README.md`；
`checksums.txt` 同时覆盖原始二进制和归档包。

> **Windows 尚未测试。** Windows 二进制已构建并发布，跨平台元数据轮询 watch 路径设计为可在原生 Windows 以及 Docker Desktop/WSL2 下工作，但维护者尚未在 Windows 上实测。Linux 与 macOS 已验证；如遇 Windows 问题请反馈。在 WSL2 下建议将项目放在原生 ext4（如 `~/project`）而非 `/mnt/c`。

```bash
# Linux x86-64
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# macOS Apple Silicon
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-darwin-arm64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# Windows x86-64（保存为 ai18n.exe，并把所在目录加入 PATH）
curl.exe -fsSL -o ai18n.exe https://github.com/FachengG/ai18n/releases/latest/download/ai18n-windows-amd64.exe
.\ai18n.exe version
```

Linux ARM64/ARMv7/386、macOS Intel、Windows ARM64 或 FreeBSD 请替换为表格中的
资产名。验证下载时，把资产保存为其资产名，并使用同一版本中的 `checksums.txt`
运行 `sha256sum -c checksums.txt --ignore-missing`。

### Go install

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

需要 Go 1.27+（即 `go.mod` 中的版本）。`ai18n` 同时也是一个 Go 库：
`import ai18n "github.com/FachengG/ai18n"`。

### npm（CLI 启动器 + JavaScript/TypeScript WebAssembly API）

```bash
npm install -g @good4everyone/ai18n        # CLI 启动器
npx @good4everyone/ai18n@latest --help     # 或者不安装直接运行
```

npm 启动器会在首次运行时下载匹配的发布二进制，校验 `checksums.txt`，缓存并执行它。
同一个包还基于 Go 编译的 WebAssembly 核心提供带 TypeScript 类型的 JS/TS API：

```js
import { loadAi18n } from "@good4everyone/ai18n";
const ai18n = await loadAi18n();
ai18n.tagForSlot("ai18n", 1);                         // "m_DrFj"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"); // "M_CN_美好的一天__eH3P"
ai18n.localeCode("ja-JP");                            // "JP"
```

完整 API、浏览器注意事项以及 `AI18N_BINARY` / `AI18N_CACHE_DIR` 选项见
[`npm/README.md`](npm/README.md)。需要 Node.js 18+。

npm 包名为 `@good4everyone/ai18n`，因为 npm 认为不带 scope 的 `ai18n` 与现有 `a-i18n` 过于相似而拒绝发布；安装后的命令仍是 `ai18n`。

### Homebrew

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
```

该 tap 使用 Go 1.27+ 从带 tag 的源码构建 CLI，并以 `ai18n version` / `ai18n help` 作为测试。Homebrew 7+ 需要先信任第三方 tap（`brew trust --tap FachengG/ai18n`）。在本地检出中也可以运行
`brew install --build-from-source ./Formula/ai18n.rb`。

### 从源码构建（任意 CPU/OS）

**源代码已提供。** 如果预编译的发布资产没有覆盖你的 CPU/OS，用 Go 1.27+ 自行编译：

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# 交叉编译到任意 Go 支持的操作系统/架构：
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
# 在本地构建完整的九平台发布矩阵、归档包、WASM 和校验和：
make dist
make wasm
```

## 快速开始

在项目根目录运行这些命令。`ai18n init` 必须指定 `--source-locale`；
没有内置的默认主语言。下面的 tag 来自内置的稳定默认 seed `ai18n`，
因此所有使用默认 seed 的项目都能复现（自定义 `--seed` 或 `--random-seed` 会改变它们）。

```bash
ai18n init --source-locale en-US          # 1. 完成配置并选择主语言
ai18n new-locale zh-CN                    # 2. 可选：预先搭建 locale 文件
ai18n new-locale ja-JP
ai18n add "Repay Shareholder Loan" \      # 3. 添加标准消息及译文
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する"
ai18n add "Welcome, {name}" \
  --translation zh-CN="欢迎，{name}" \
  --translation ja-JP="ようこそ、{name}さん"
ai18n update                              # 4. 刷新位置、SQLite 索引和生成文件
ai18n check                               # 5. 失败即拦截的校验
ai18n scan                                # 6. 查找剩余的硬编码文案
ai18n locations --source "Welcome"        # 7. 跳到 file:line 引用
# ai18n watch --interval 5s               # 可选：编辑期间持续刷新索引（Ctrl-C 停止）
ai18n generate                            # 重新生成 Go 输出和已配置目标
ai18n export translations.csv             # 8. 可选：表格往返
# 编辑 CSV/TSV（保留 tag/source），然后：
ai18n import translations.csv && ai18n check
```

`ai18n add` 会打印 tag、变量名和 Go 用法：

```text
$ ai18n add "Repay Shareholder Loan" --translation ja-JP="株主ローンを返済する"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set ja-JP translation for m_DrFj
```

`ai18n init` 创建配置文件、manifest 和主 locale 文件；Go 的
`MessageKey` 文件和 SQLite 位置索引由 `update`/`add`/`generate` 写入
（用 `go_output: "none"` 禁用 Go 输出）：

```text
.ai18n.json                   # 项目配置（或通过 --config ai18n.yaml 使用 YAML）
backend/i18n/
  manifest.json               # seed、主 locale、tags/messages、可选的 locale_codes
  locales/en-US.json          # 主 locale：tag -> 标准原文
  locales/zh-CN.json          # tag -> 译文（附加 locale）
  messages_gen.go             # Go MessageKey 变量（在 add/update/generate 时生成）
  locations.sqlite            # SQLite 变量位置索引（由 ai18n update 更新）
```

传给 `--translation <locale>=<text>` 的任何 locale 都会自动创建；
只有需要预先搭建 locale 或添加表格列时才需要 `new-locale`。
`ai18n missing` 列出未翻译的条目；`ai18n set <locale> --source
"<Source>" --text "<translation>"` 可以补上一条，而不会改动 tag 或生成代码。参见 [`docs/cli.md`](docs/cli.md)、[`docs/configuration.md`](docs/configuration.md)
和 [`docs/translation-tables.md`](docs/translation-tables.md)。

## 支持的前端和后端

- **前端：** `react`（常量 + `I18nProvider`/`useI18n`）、`vue`
  （常量 + `createI18n`/`provideI18n`/`useI18n`）、`angular`（常量 +
  `@Injectable` `I18nService`，提供 `configure`/`t`）、纯 `javascript`（`js`）
  以及 `typescript`（`ts`）。
- **后端：** `go`（`MessageKey` 模式和通用常量）、`python`、
  `javascript`（`js`）、`typescript`（`ts`）、`rust`、`php`、`java`、`csharp`
  （`cs`、`c#`）、`ruby`（`rb`）以及 `kotlin`（`kt`）。

用 `ai18n generate --language <lang> --out <path>` 或配置中的
`generate` 列表选择目标。选项：`package`（Go/Java/Kotlin）、`namespace`
（PHP/C#）、`class`（PHP/Java/C#/Kotlin）。除 PHP 外，每个目标都会生成
`Code generated by ai18n ... DO NOT EDIT.` 头注释。生成形态、别名和运行时辅助函数见
[`docs/codegen.md`](docs/codegen.md)。

## 文档

从 [`docs/README.md`](docs/README.md) 开始。

> 以下详细文档当前为英文。

| 文档 | 内容 |
| --- | --- |
| [`docs/configuration.md`](docs/configuration.md) | 配置发现、`init` 参数、JSON/YAML schema、`table_output`、`locations_db`、`watch_interval`、`scan_dirs`、`scan_ignore`、`ignore`、路径规则、seed 模型 |
| [`docs/cli.md`](docs/cli.md) | 完整 CLI 参考（包括 `scan`、`locations`、`watch`、`status`、`completion`）、忽略规则行为、示例、JSON 报告、退出码、故障排查 |
| [`docs/codegen.md`](docs/codegen.md) | 全部 13 个目标、生成形态与头注释、React/Vue/Angular 辅助函数、一次性与库内生成 |
| [`docs/integration.md`](docs/integration.md) | Go + Vue、Python + React、JavaScript/Node.js + Angular 端到端、运行时粘合、Gin/`net/http`、包装脚本、CI/Containerfile 门禁 |
| [`docs/translation-tables.md`](docs/translation-tables.md) | CSV/TSV 导出与导入、AI agent 提示词、分批处理 |
| [`docs/technical.md`](docs/technical.md) | 架构、seed/tag 算法、命名、校验引擎、SQLite 索引、库 API、发布打包 |
| [`docs/faq.md`](docs/faq.md) | 运行时问答：语言切换、插值、复数、日期/数字、SSR/hydration、缺失翻译、共享的 Go↔React 错误 |
| [`docs/frameworks.md`](docs/frameworks.md) | Gin、net/http、Echo、Fiber、Chi；Flask、FastAPI、Django；Express、Fastify、NestJS；React、Vue、Angular 集成 |
| [`agents/README.md`](agents/README.md) | Claude Code / Cursor / Codex 的 agent 模板、扫描器分诊循环、自动添加与批量翻译工作流 |
| [`TUTORIAL.md`](TUTORIAL.md) | 经过测试的完整演练，包含 Python、Node.js、Rust、PHP、Java、C#、Ruby 和 Kotlin 示例 |
| [`examples/README.md`](examples/README.md) | 三个已提交且经 CI 校验的全栈示例：Vue + Go、React + Python（Flask/FastAPI/Django）、Angular + JavaScript/Node.js（`backend/` + `frontend/`，六种 locale） |
| [`npm/README.md`](npm/README.md) | npm CLI 启动器和 JS/TS WebAssembly API 文档 |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | 开发、测试、seed/格式冻结、文档同步、禁止 AI 署名策略 |
| [`SECURITY.md`](SECURITY.md) | 安全策略、私密报告、安全模型与权衡 |
| [`CHANGELOG.md`](CHANGELOG.md) | 版本历史 |
| [`README.zh-CN.md`](README.zh-CN.md) · [`README.ja.md`](README.ja.md) · [`README.ko.md`](README.ko.md) · [`README.es.md`](README.es.md) | README 翻译 |

## 贡献与安全

欢迎贡献。开发环境、seed/格式冻结规则、测试、代码风格、文档同步和署名策略（不添加 AI 署名）见
[`CONTRIBUTING.md`](CONTRIBUTING.md)。安全问题请遵循 [`SECURITY.md`](SECURITY.md)，
通过 GitHub 的私密漏洞报告私下反馈；不要开公开 issue。

## 开发

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
gofmt -l . && go vet ./... && go test ./...
make example-check      # 校验三个示例并运行 Go/Python/Node 测试
make npm-test           # 构建 wasm + 运行 JS/TS 包测试（Node 18+）
make wasm && make npm-pack
go build -o bin/ai18n ./cmd/ai18n
```

`catalog.go` 负责 manifest/locale 管理器、tag 编解码、Go `MessageKey`
输出、校验和源码扫描；`scan.go` 负责硬编码文案扫描器；`tools.go` 负责配置、表格导入/导出和代码生成；
`locations_db.go` 维护 SQLite 索引；`internal/localeid` 把语言子标签映射为标识符 token；`cmd/ai18n/main.go` 是 CLI；
`wasm/` 是 Go 编译的 WebAssembly 桥接；`npm/` 是 npm 包。发布版本使用 `make dist`
交叉构建（静态，`CGO_ENABLED=0`）。

## 联系

由 **Facheng Guo** 创建并维护。

- 问题与功能请求：[GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 其他联系方式见英文 [README.md](README.md) 的 Contact 部分。

## P.S. 常见 locale 标识符代码（参考）

`ai18n` 接受任何合法的 BCP-47 风格 locale 标签；本表是常见语言子标签及其为生成变量名
产生的标识符 `Code` 的参考。它只是便利参考，并非封闭清单。

| 语言子标签 | 代码 | 语言子标签 | 代码 |
| --- | --- | --- | --- |
| `af` | `AF` | `am` | `AM` |
| `ar` | `AR` | `az` | `AZ` |
| `bg` | `BG` | `bn` | `BD` |
| `bs` | `BA` | `ca` | `CA` |
| `cs` | `CZ` | `cy` | `CY` |
| `da` | `DK` | `de` | `DE` |
| `el` | `GR` | `en` | `EN` |
| `es` | `ES` | `et` | `EE` |
| `eu` | `EU` | `fa` | `IR` |
| `fi` | `FI` | `fr` | `FR` |
| `ga` | `GA` | `gd` | `GD` |
| `gl` | `GL` | `gu` | `GU` |
| `ha` | `HA` | `he` | `HE` |
| `hi` | `HI` | `hr` | `HR` |
| `hu` | `HU` | `hy` | `HY` |
| `id` | `ID` | `ig` | `IG` |
| `is` | `IS` | `it` | `IT` |
| `ja` | `JP` | `jv` | `JV` |
| `ka` | `GE` | `kk` | `KZ` |
| `km` | `KH` | `kn` | `KN` |
| `ko` | `KR` | `ku` | `KU` |
| `ky` | `KG` | `lo` | `LA` |
| `lt` | `LT` | `lv` | `LV` |
| `mk` | `MK` | `ml` | `ML` |
| `mn` | `MN` | `mr` | `MR` |
| `ms` | `MY` | `my` | `MM` |
| `ne` | `NP` | `nl` | `NL` |
| `no` | `NO` | `or` | `OR` |
| `pa` | `PA` | `pl` | `PL` |
| `ps` | `PS` | `pt` | `PT` |
| `ro` | `RO` | `ru` | `RU` |
| `rw` | `RW` | `si` | `LK` |
| `sk` | `SK` | `sl` | `SI` |
| `sn` | `ZW` | `so` | `SO` |
| `sq` | `AL` | `sr` | `RS` |
| `sv` | `SV` | `sw` | `KE` |
| `ta` | `IN` | `te` | `TE` |
| `tg` | `TJ` | `th` | `TH` |
| `tl` | `PH` | `tr` | `TR` |
| `uk` | `UA` | `ur` | `PK` |
| `uz` | `UZ` | `vi` | `VI` |
| `wuu` | `WU` | `xh` | `ZA` |
| `yo` | `YO` | `yue` | `HK` |
| `zh` | `CN` | `zu` | `ZA` |

常见的正式 locale 标签使用「语言 + 地区」，例如 `en-US`、`zh-CN`、
`ja-JP`、`ko-KR`、`fr-FR`、`de-DE`、`es-ES`、`pt-BR`、`hi-IN`、`ar-SA`、`bn-BD`、
`ru-RU`、`ur-PK`、`id-ID`、`sw-KE`、`ta-IN`、`te-IN`、`mr-IN`、`pa-IN`、`jv-ID`。
你可以使用官方的 `ll-CC`/`ll-Script-CC` 标签，也可以沿用自己项目的约定；
只含语言的标签如 `en`、`zh`、`ja` 同样可用。
标识符 `Code` 列只根据**语言子标签**推导，因此
共享同一语言的变体会共享同一个代码（`zh-CN`/`zh-TW` → `CN`，
`pt-BR`/`pt-PT` → `PT`，`en-US`/`en-GB` → `EN`）。上表未列出的较冷门语言
同样可用——未列出的语言子标签会按原样转为大写（例如 `is-IS` → `IS`），
空子标签则回退为 `XX`。

**需要自定义代码？** 在 `manifest.json` 中添加 `locale_codes`，即可把某个语言
子标签或完整 locale 映射到自定义标识符 token（1–16 个 ASCII 字母/数字，
以字母开头），例如：

```json
{ "locale_codes": { "tlh": "KLI", "sr": "SRB" } }
```

`ai18n check` 会校验这些条目，变量名和代码生成也会一致地使用自定义 token。
