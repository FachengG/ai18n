**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# ai18n 设计文档

`ai18n` 是面向 AI 时代的文案目录工具。AI 编程 agent 会快速编写和修改代码，其中包含面向用户的文案和错误消息；而人仍然需要审查、翻译并批准最终上线的内容。本文档解释 `ai18n` 背后的设计决策。准确的 API 签名、文件格式和 CLI 输出见 [`technical.md`](technical.md)、[`configuration.md`](configuration.md) 和 [`cli.md`](cli.md)。

## 目标与非目标

**目标**

- **集中管理：** 每条面向用户的消息和错误字符串都存放在同一份 manifest 中，包含标准主语言原文和各 locale 的 JSON 文件。
- **可追踪：** 每条消息都有稳定 tag、可读的生成变量名、面向前后端技术栈的生成接口，以及精确的源码引用（`file:line` 与字节偏移）。
- **可验证：** `ain check` 采用失败即拦截策略，拦截缺失译文、过期生成文件、占位符/格式动词不匹配、seed/tag 漂移和原始 `i18n.M("literal")` 调用。`ain scan` 发现绕过目录的硬编码文案。
- **面向人工审查：** 审查者打开一个仓库就能同时看到标准原文、译文、生成接口和所有使用行。"AI 负责生成。人类负责审查。ai18n 让一切保持连接。"

**非目标：** `ai18n` 不是运行时翻译服务、复数/日期格式化引擎或密钥存储。tag 与 seed 是确定性标识符，不是认证 token。运行时 i18n 行为（语言切换、复数规则、日期/数字格式、SSR/hydration、回退）见 [`faq.md`](faq.md)。

## 为什么需要这样的设计

- **散落各处的文案无从审计。** 硬编码在 Go handler、React/Vue/Angular 组件和脚本中的字符串看起来像普通代码，很容易逃过审查。
- **这里修了，那里忘了。** 只更新英文原文而不更新对应译文，会让各 locale 静默漂移。
- **AI 的部分修改会带来合规与真实风险。** agent 可能只更新英文，客户却看到其他语言里过时或矛盾的说明，损失会落在程序员头上，而不是 AI 身上。集中管理与失败即拦截的校验能在发布前暴露这些缺口。
- **不透明的 key 无法审查。** `error.msg.42` 对审查者毫无意义；`EN_DrFj_hello_world` 在代码和 diff 中都能自解释。

## 架构

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/ (JSON 或 .i18n 源文件)
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ain check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin/Swift)
```

- **`internal/catalog/catalog.go`**：manifest/locale 管理、确定性 tag codec、变量命名、校验、Go AST 使用扫描。
- **`internal/catalog/tools.go`**：CSV/TSV 表格往返，以及 23 个代码生成目标（14 个语言目标 + Apple strings 与运行时/模板目标）。
- **`internal/catalog/scan.go`**：硬编码文案扫描器编排（错误与警告分级）。
- **`internal/scan/`**：基于解析器的 JS/TS/JSX/TSX/Vue 引擎（随仓库内置的 esbuild 解析器，位于 `internal/thirdparty/esbuild/`，经 `jsparse` 适配；Vue SFC 切分、规则注册表 `rules.go`、测试语料与确定性规则元数据）。
- **`internal/codegen/`**：代码生成目标注册表与内嵌运行时模板（`templates/*.tmpl`）；目标元数据与模板位于此处，渲染仍在 `internal/catalog`。
- **`internal/naming/`**：轻量 tag codec、locale 标识与生成变量命名（WASM 桥共用）。
- **`internal/config/`**：严格项目配置模型、校验与 JSON/YAML 读写。
- **`internal/index/`**：位置索引类型、SQLite 查询辅助与 watch 间隔校验。
- **`internal/doctor/`**：doctor 报告类型与只读 seed/版本/目标诊断辅助。
- **`internal/catalog/frontend.go`**：`frontend_source_dirs` 前端使用/未知引用扫描器。
- **`internal/catalog/backfill.go`**：确定性自动语义 key 回填。
- **`internal/catalog/comments.go`**：全语言 `Translations:` 生成注释格式化。
- **`internal/catalog/order.go`**：确定性 SHA-256 乱序输出。
- **`internal/catalog/retag_hint.go`**：失效生成变量重定向候选提示。
- **`internal/catalog/doctor.go`**：只读 `ain doctor` 诊断。
- **`internal/catalog/ignore.go`**：共享的类 gitignore 忽略匹配器。
- **`internal/catalog/locations.go` / `internal/catalog/locations_db.go`**：增量 SQLite 位置索引。
- **`internal/catalog/watch.go`**：元数据轮询 watcher。
- **`cmd/ain`**：CLI；**`cmd/ai18n-wasm/` + `npm/`**：WebAssembly 桥与 npm 渠道.
- **`internal/localeid`**：内置语言子标签 → 标识符代码表。

## 目录与标识符

- **配置优先：** `ain init --source-locale <locale>` 生成配置、`manifest.json` 和主 locale 文件。配置为严格 JSON/YAML（拒绝未知字段）。任何 BCP-47 风格 locale 都可用，没有默认目标语言。默认布局为 `backend/i18n/`，`go_source_dirs` 默认为 `backend` 和 `cmd`，全部可配置。
- **稳定 tag：** 4–12 个字符（handyid Basic 模式；无前缀），来自 `github.com/FachengG/handyid v1.0.9` 生成的 20 字符易手写字母表（打乱字母表 + 四轮 Feistel 置换，约 4.3×10¹⁵ 个槽位）。seed 保存在 `manifest.json`。内置默认 seed 为 `ai18n`；自定义纯字符串 seed（`--seed` 或随机纯字符串 `--random-seed`）只在 init 时选择，并为全部 tag 划定命名空间。不使用 handyid 结构化 seed 值、Enhanced/校验和 profile、密码学模式或签名。修改或丢失 seed 会重置所有 tag；CLI 会警告，`check` 会在漂移时失败即拦截。
- **可读变量名：** `<PRIMARY>_<UNID>_<slug>`（例如 `EN_DrFj_hello_world`、`JP_5yjP_こんにちは`、`CN_eH3P_美好的一天`）。目标编译器接受时保留原始 Unicode，否则退化为 Unidecode 罗马化/拼音。内置 `localeid` 表覆盖 88 个常见语言子标签（见下文 P.S. 参考表）；未知子标签按原样大写，manifest 的 `locale_codes` 可覆盖/扩展 token。
- **校验：** `ain check` 校验 manifest/seed/tag 完整性、locale 完整性、英文 locale 的 CJK 规则、Go `%` 格式动词、`{name}` 占位符数量/顺序、引用位置、生成文件新鲜度，以及 Go `i18n.EN_*` 使用（原始 `i18n.M("literal")` 直接失败）。

## 增量位置索引与 watch

- **SQLite 索引：** 默认位于 manifest 同目录的 `locations.sqlite`（例如 `backend/i18n/locations.sqlite`）保存 `indexed_files(file, sha256, size, mtime_ns, scanned_at)` 和 `message_locations(tag, variable, source, file, line, start_byte, end_byte)`。`line` 为 1 起始方便人阅读；`start_byte..end_byte` 为 0 起始，精确覆盖 `i18n.VarName` 选择器或语义 key 字符串字面量，方便 AI/编辑器直接修改。
- **增量更新：** `ain update` 先比较 `size` 与 `mtime_ns`（未变则无需读取内容直接复用行）；元数据变化时用 SHA-256 区分仅元数据变化（保留行）与内容变化/新文件（重新解析），并删除已删除文件的行。`ain check` 始终是完整独立扫描。仅索引 Go 源码引用；前端使用情况直接扫描源文件。
- **忽略规则：** 配置 `ignore` 加目录级 `.ai18nignore` / `ai18nIgnore` 文件支持类 gitignore 模式（`*`、`**`、`?`、`[...]`、前导 `/`、结尾 `/`、结尾 `/**`、`!` 反向包含），作用于 Go 扫描、位置索引、`watch` 和 `scan`。`scan_ignore` 仅作用于扫描器。
- **Watch（air 风格轮询）：** `ain watch` 始终使用可移植的元数据轮询（路径、大小、纳秒 mtime），不使用 fsnotify/inotify 事件——与 air 的 `poll = true` / `poll_interval` 妥协相同。原生事件在 Docker Desktop、WSL2 和 `/mnt/c`（9P）边界上不可靠。间隔默认 30s，可在 100ms–24h 配置（`watch_interval`、`--interval`）。代价：若编辑后大小和纳秒 mtime 都不变，则直到元数据变化才会被发现。macOS 与 Linux 已验证；Windows 二进制会构建，但 Windows 上的 watch **尚未测试**（见 [`configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)）。

## 扫描器与代码生成

- **扫描器：** `ain scan` 将原始 `i18n.M("literal")` 报为错误，将基于规则检测到的硬编码 UI/错误文案报为警告（JS/TS/JSX/TSX/Vue 使用基于解析器的 AST 规则；Go/Python/Swift 使用启发式正则/词法规则）；支持 `ai18n-ignore` / `ai18n-ignore-file`、共享忽略规则和 `--strict`。会遮蔽 HTML/JSX `<code>`/`<pre>` 内部文本；跳过 `package` 子句前带标准 `// Code generated ... DO NOT EDIT.` 头的 Go 文件；JSX/Vue 文本或字符串属性中的日期时间占位符 token 不会报告。
- **代码生成：** 14 个语言目标（`go`、`python`、`javascript`/`js`、`typescript`/`ts`、`react`、`vue`、`angular`、`rust`、`php`、`java`、`csharp`、`ruby`、`kotlin`、`swift`）以及运行时/资源目标（`apple_strings`、`go_runtime`、`namespace_manifest`、`key_map`、`locale_json`、`locale_json_keyed`、`vue_runtime`、`markdown`/`template`）生成原生常量与运行时辅助（Go 的 `MessageKey`、React 的 `I18nProvider`/`useI18n`、Vue 的 `createI18n`/`provideI18n`/`useI18n`/`createReactiveI18n`、Angular 的 `@Injectable` `I18nService` 等）。支持 `message_namespace`/`message_scope`/`message_keys`/`message_keys_file` 过滤；配置的目标会在 `add`/`set`/`update`/`generate` 时刷新，并在 check 中检查是否过期。生成消息注释包含全语言 `Translations:` 列表；`.i18n` 元数据注释默认 `compact`（每个带元数据条目一行；`duplicates` 是 `compact` 的兼容别名）；目录派生输出使用跨语言/目标一致的确定性 SHA-256 乱序顺序。
- **翻译表格：** `export`/`import` CSV/TSV，原子校验，适配电子表格或 AI agent 工作流，保留 tag 与占位符。

## 语义元数据、批量迁移与诊断

- **可选元数据：** 消息可带 `key`（唯一语义标识）、`context`（区分相同原文）、`description`、`namespace`、`scope`（`frontend`/`backend`/`shared`）。写入路径会为无 key 消息自动回填确定性语义 key（保留已有 key），因此 key 映射和元数据注释始终可用；没有其他元数据时其余内容保持不变。借鉴 gettext `msgctxt` 与 Fluent ID：相同英文可以按语境拥有不同译文，无需改写原文。
- **标识符与 key 映射：** 带 key 的消息用 key 派生变量名（`sync.readiness.title` → `EN_DrFj_sync_readiness_title`）。带 key 目录会输出语义 key 映射（Go `MessageKeys`、JS/TS/React/Vue/Angular `messageKeys`、Python `MESSAGE_KEYS`）；生成的前端运行时 `t()` 同时接受 tag 或语义 key。
- **精确保留空白：** `Add` / `AddMessage` / `SetTranslation` 保留原文和译文空白；文件/stdin CLI 仅去掉一个末尾换行，除非传入 `--exact`。
- **批量与迁移：** `ain add --batch-file`（JSON 数组或 NDJSON）和 `ain migrate`（嵌套遗留 JSON）原子校验所有条目，只写一次 manifest/locale/生成文件（线性复杂度），支持 `--dry-run`、`--no-generate`、`--json`。相同 key+source 会被复用，重复执行幂等。
- **诊断：** `ain doctor [--json]` 做只读健康检查并给出可操作提示；`locations_db: none` 可关闭可选 SQLite 索引，同时 Go 源码扫描仍刷新 manifest 位置。失效的 `EN_<old-tag>_<slug>` 引用在存在同 locale-code 前缀和 slug 的 manifest 消息时，会附加排序后的 `(did you mean EN_...? ...)` 候选提示。
- **调研来源：** 参考 gettext（`msgctxt`/`msgmerge`）、Fluent（ID 与值分离）、vue-i18n/i18next（key、命名空间、运行时）、Lingui（显式 ID 与目录）、goi18n（合并流程）以及前端抽取器。早期计划项（生成 Go runtime、响应式 Vue runtime、namespace 懒加载分块、前端使用扫描、生成器版本头、占位符顺序处理）均已实现，见下文运行时与工作流增强。

- **运行时与工作流增强：** 生成的 `go_runtime` 嵌入 manifest/locales 并提供按 scope 过滤的目录视图与翻译辅助；`namespace_manifest` 输出服务器可读的 namespace/key/tag/scope 元数据；Vue 运行时增加响应式 locale、Intl 格式化、`te` 与 `I18nT` 插槽插值；`frontend_source_dirs` 增加前端使用与未知引用检查；`placeholder_order: any` 支持命名占位符自然语序重排且仍严格校验数量；生成文件头携带 schema/seed/version 来源信息；`go_output` 自包含（按需生成最小 `MessageKey` 类型），`go_runtime` 导出 `Source`/`Text`；Vue 运行时增加全局回退与 `createI18nPlugin`。

## 分发设计

每个渠道在 [`install/`](install/README.md) 下都有独立页面，并在仓库内对应位置有渠道 README：

- **GitHub Releases**（[指南](install/github-releases.md)）：21 个平台（纯 Go SQLite 支持的全部 `GOOS`/`GOARCH` 目标）的静态 `CGO_ENABLED=0` 二进制，附 `.tar.gz`/`.zip` 归档和 `checksums.txt`；Windows 资产会发布但未做运行时测试。
- **go install**（[指南](install/go-install.md)）：通过 Go module proxy，需 Go 1.27+；未设置 ldflags 时版本从 Go build info 读取。
- **npm**（[指南](install/npm.md)、[`npm/README.md`](../npm/README.md)）：JavaScript/TypeScript 包，包名为 `@good4everyone/ai18n`（npm 认为裸名 `ai18n` 与现有 `a-i18n` 过于相似而拒绝；安装后的命令为 `ain`）。Node.js CLI 启动器会下载并 SHA-256 校验匹配的发布二进制；同一包还提供 WebAssembly JS/TS API。
- **源码构建**（[指南](install/source.md)）：`make build`、交叉编译参数，以及本地 `make dist`/`make wasm`/`make npm-pack`。

## 可审查性与不变量

- manifest 是唯一事实来源；locale 文件、生成代码和索引行都由它派生。
- 1.1.x 系列冻结 tag 与 manifest/locale 格式；不经过格式迁移不得改变 tag/槽位语义。
- 主语言与附加语言对称；不得在代码或 fixture 中硬编码默认目标语言。
- 除非项目在 init 时明确选择自定义 seed，否则保持默认 seed `ai18n`；修改 seed 会重置全部 tag。
- 仓库中不得添加 AI 作者身份；提交与发布只署名人类维护者。

### 正式 locale 示例

常见的正式 BCP-47 风格标签（语言 + 地区）参考：

| 正式 locale 示例 | 子标签 | 代码 | 正式 locale 示例 | 子标签 | 代码 |
| --- | --- | --- | --- | --- | --- |
| `ar-SA` | `ar` | `AR` | `bg-BG` | `bg` | `BG` |
| `bn-BD` | `bn` | `BD` | `cs-CZ` | `cs` | `CZ` |
| `da-DK` | `da` | `DK` | `de-DE` | `de` | `DE` |
| `el-GR` | `el` | `GR` | `en-US` | `en` | `EN` |
| `es-ES` | `es` | `ES` | `et-EE` | `et` | `EE` |
| `fa-IR` | `fa` | `IR` | `fi-FI` | `fi` | `FI` |
| `fr-FR` | `fr` | `FR` | `he-IL` | `he` | `HE` |
| `hi-IN` | `hi` | `HI` | `hr-HR` | `hr` | `HR` |
| `hu-HU` | `hu` | `HU` | `id-ID` | `id` | `ID` |
| `it-IT` | `it` | `IT` | `ja-JP` | `ja` | `JP` |
| `ko-KR` | `ko` | `KR` | `lt-LT` | `lt` | `LT` |
| `lv-LV` | `lv` | `LV` | `ms-MY` | `ms` | `MY` |
| `nl-NL` | `nl` | `NL` | `no-NO` | `no` | `NO` |
| `pl-PL` | `pl` | `PL` | `pt-BR` | `pt` | `PT` |
| `ro-RO` | `ro` | `RO` | `ru-RU` | `ru` | `RU` |
| `sk-SK` | `sk` | `SK` | `sl-SI` | `sl` | `SI` |
| `sr-RS` | `sr` | `RS` | `sv-SE` | `sv` | `SV` |
| `sw-KE` | `sw` | `KE` | `ta-IN` | `ta` | `IN` |
| `th-TH` | `th` | `TH` | `tl-PH` | `tl` | `PH` |
| `tr-TR` | `tr` | `TR` | `uk-UA` | `uk` | `UA` |
| `ur-PK` | `ur` | `PK` | `vi-VN` | `vi` | `VI` |
| `zh-CN` | `zh` | `CN` |  |  |  |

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

`ain check` 会校验这些条目，变量名和代码生成也会一致地使用自定义 token。

## 已测试示例技术栈（最新稳定版，已实际验证）

三个应用示例验证 4 种语言（`en-US`、`zh-CN`、`es-ES`、`ja-JP`），README 示例验证 5 种（`en-US`、`zh-CN`、`ja-JP`、`ko-KR`、`es-ES`）。依赖只在测试期间隔离安装，测试完成后清理；仓库保留源码，锁文件/生成物忽略，但 `examples/readme` 生成的 README 是受跟踪产物。

| Example | Runtime / libraries actually tested | Language / version tested |
| --- | --- | --- |
| Vue 3 + Go | Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3, vue-tsc 3.4.5; Go 1.27.5, Gin 1.13.0; Node.js 26.15.1 / npm 11.21.3 | Go, Python-independent JS/TS toolchain; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Go tests/API tests |
| React + Python | React 19.3.1, React DOM 19.3.1, Vite 8.4.6, @vitejs/plugin-react 6.4.0, TypeScript 7.1.2; Python 3.14.3, Flask 3.1.3 (Werkzeug 3.1.9, Jinja2 3.1.6) | Python 3.14, JS/TS; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Flask HTTP tests |
| Angular + Node.js | Angular 22.3.4 (core/common/compiler/platform-browser/forms), @angular/build 22.3.2, @angular/cli 22.3.2, @angular/compiler-cli 22.3.4, TypeScript 6.0.3, RxJS 7.8.2, tslib 2.9.1, Express 5.3.0 | TypeScript/JavaScript, Node.js 26.15.1 / npm 11.21.3; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `ng build` + Express HTTP tests |
