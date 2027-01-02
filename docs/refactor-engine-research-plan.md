# ai18n 重构与引擎替换调研计划

> **历史状态（已被取代）：** 本文是 2027-01-01 的调研与计划存档，**不是当前实现说明**。当前行为以 [`technical.md`](technical.md) 与 [`design.md`](design.md) 为准。最终实现与文中“推荐/计划”的关键差异：
>
> - 解析器采用**官方 esbuild v0.28.2 的 vendored 快照**，位于 `internal/thirdparty/esbuild/`（MIT，`UPSTREAM.md` 记录来源，`scripts/update_esbuild_parser.sh` 更新/校验）；**没有**依赖 `github.com/ije/esbuild-internal`。
> - `internal/core` 已拆分为 `internal/{catalog,scan,codegen,config,index,doctor,naming}`（另有 `internal/localeid`、`internal/cli`）；`scan_js_lang_*.go` 已删除。
> - 扫描器为 parser-backed AST 引擎（`internal/scan/js`、`internal/scan/jsparse`、`internal/scan/text`，规则注册表在 `internal/scan/rules.go`），JS/TS/JSX/TSX/Vue 解析失败的单元产生可抑制的 `js_parse_error` 警告；Go/Python/Swift 仍为轻量启发式规则。
> - 未加入 `scan_engine` 配置字段或 `AI18N_SCAN_ENGINE` 环境变量开关，也没有公开的新旧引擎双跑开关。

日期：2027-01-01
范围：结构（包边界/测试组织）、技术栈（扫描引擎/代码生成）、工作方法论（如何停止细枝末节修补）
约束：Go 1.27、纯 Go、`CGO_ENABLED=0`、21 平台静态二进制、`GOOS=js GOARCH=wasm` 可构建、manifest/locale/tag/生成的输出保持兼容与确定性、不加入 AI 署名。

## 1. 结论先行

（以下第 1–8 节为当时的现状记录、研究与计划；最终实现见顶部说明与第 9 节。）

当时最大的时间黑洞不是功能缺口，而是 `ain scan` 的 JS/TS/Vue "语言分支文案"扫描器用自研词法 + 字符串启发式在追语法写法。真实反馈 1 天内产生了 14 轮 follow-up，几乎每一轮都要在 `scan_js_lang_*.go`（最终已删除）里补一种表达式写法；这不是继续补丁能收敛的问题，而是引擎选型错误。

当时建议同时推进四条线，但优先级明确：

1. **扫描引擎替换（最高优先级）**：JS/TS/JSX/TSX/Vue 走"完整解析器 → 轻量 IR → 规则引擎 → fixture 语料"。当时建议
   用 `github.com/ije/esbuild-internal`（固定版本、纯 Go、支持 TS/TSX/JSX）隔离在一层适配器后面，
   并删除 `scan_js_lang_*.go` 的字符串级启发式；**最终未采用该镜像依赖，改为 vendored 官方 esbuild v0.28.2
   （`internal/thirdparty/esbuild`），`scan_js_lang_*.go` 已删除。**
2. **包结构重构（与 1 交织、先做机械迁移）**：把 22.8k 行单包 `internal/core` 拆成
   `catalog / scan / codegen / index / config / cli` 等有明确接口的包；WASM 构建只链接轻量子集。
   **最终拆分为 `internal/{catalog,scan,codegen,config,index,doctor,naming}`（另有 `internal/localeid` 与 `internal/cli`），`internal/core` 已删除。**
3. **代码生成引擎化**：目标注册表 + 内嵌模板 + golden 测试，去掉巨型 `switch lang` 与手写别名分支。
4. **方法论切换**：反馈先归类为"规则缺口 / 引擎能力缺口 / 配置文档缺口"；新写法必须是规则用例或 IR 概念，
   不再允许在扫描器里加入某种写法的字符串特判；规则文档由注册表生成。

已验证的关键数据（本机实测，见第 8 节）：
- 真实项目 74 个前端解析单元（47 个 Vue script 块 + 22 JS + 5 TS）用所选解析器 **0 失败、43ms**；
  仓库内三个前端示例 14 个单元 0 失败、7.5ms。
- 解析器依赖闭包：14 个纯 Go 包、约 52.9k 行非测试源码，MIT；独立 stripped `linux/amd64` 二进制 3.7MB，
  stripped `js/wasm` 6.46MB —— 因此必须把扫描模块用构建标签/独立包排除在 WASM 桥之外。
- 当时 `scan_js_lang_*.go`（最终已删除）共 8,136 行 / 9 个文件；2026-12-31 一天内 13 次提交、33 个文件条目、+16,405 / -8,269 行。
- 当时扫描相关代码合计 11,472 行（`scan*.go` + `frontend.go`），占当时 `internal/core`（22,790 行，已拆分删除）的一半。

## 2. 现状诊断

### 2.1 做得好的、必须保住的

- 目录数据模型：manifest 是唯一事实源，slot/tag/变量名/多语言文件/确定性排序/稳定删除 tombstone 都清晰。
- `ain check` fail-closed 的语义与 report JSON 结构；`ain update` 的 SQLite 位置索引与元数据快路径。
- 单二进制、纯 Go、无 CGO；WASM npm 通道；示例矩阵与发布矩阵脚本。
- `ai18n.go` 门面（223 行）对公共库 API 的集中再导出。

### 2.2 痛点与根因

| 痛点 | 证据 | 根因 |
| --- | --- | --- |
| 扫描器每轮反馈只在补一种写法 | 14 轮 follow-up；`scan_js_lang_*.go`（当时，最终已删除）8.1k 行；每轮新增 `*_followupN_test.go`（`js_language_*` 测试 1,483 行） | 没有 AST/作用域/符号解析，只能对表达式做字符串形状匹配；`Object.keys(labels)`、`arr.find(...)`、`const lower = lang.toLowerCase()` 这类同构写法各需一套代码 |
| 误报/漏报边界难以预测 | `technical.md` 对 JS 扫描器行为的描述膨胀成单个超长表格单元 | 规则散落在词法层（掩码、括号扫描、`jsLooksInJSXTag`）与规则层，没有统一 IR |
| 通用文案扫描混杂 | `scan.go` 顶部是 30+ 条正则，Python 扫描 35 行、Swift 扫描 1,318 行靠正则 + 掩码 | 无语言适配层抽象，语言与规则耦合 |
| 单包巨石 | 当时 `internal/core` 22,790 行 / 40 文件（最终已拆分删除），同一 `package core` 共享全部非导出符号 | 之前只做了"按声明切文件"的机械拆分，没有真正的模块边界；无法单独测试/替换扫描或代码生成 |
| 测试按反馈轮次堆积 | `internal/tests` 20,354 行；`js_language_followup8..14`、`swift_scan_feedback` 等 | 缺少按规则组织的 fixture 语料和 golden 快照，回归靠手写断言复制 |
| 代码生成扩展成本高 | `tools_render.go` 巨型 `switch lang`、`swift.go` 405 行、`tools_go_runtime.go` 634 行、字符串内嵌 Vue runtime | 每个目标 = 改 switch + 改别名 + 改校验表 + 改文档 + 改示例 |
| 产品面过宽 | 23 个 target，只有 Vue+Go 有真实项目验证 | 长尾目标靠手写渲染器维护，超出维护带宽 |

### 2.3 可以立刻止血的

- 在引擎落地前冻结 `scan_js_lang_*.go`（已删除）的新写法特判；同类真实项目用 `scan_allowlist` / `scan_ignore_kinds` 过渡。
- 把"每种写法的独立 follow-up 测试文件"改为一张 fixture 表，后续可原样迁移到新引擎语料。

## 3. 方向调研：扫描引擎

### 3.1 候选对比（2027-01-01 在本机 Go 代理与原型实测）

以下 3.1–3.3 为当时的候选评估与设计草案；最终实现见第 9 节与顶部说明。

| 方案 | TS/TSX/JSX/Vue script | 纯 Go/无 CGO | WASM | 体积/复杂度 | 维护/许可 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| `github.com/ije/esbuild-internal` v0.28.2 | 完整支持（实测 TS/TSX/JSX 解析通过，保留 EIf/ECall/EObject/JSX AST 与字节偏移） | 是 | 可编译（6.46MB stripped 独立程序） | 14 包、52.9k 非测试行，7.1MB 模块；独立二进制 +3.7MB（linux/amd64） | 导出 esbuild 内部包，源码与 esbuild 相同（仅新增一个 source-map 文件读取补丁），MIT；GitHub 2026-12-29 仍有提交，62 个 tag 跟随 esbuild 版本（当前 v0.28.2），单人维护、stars 较少；官方 `evanw/esbuild` 的 `internal/` 不可外部 import | **当时推荐（最终未采用）**：只在 `internal/scan/jsparse` 一处依赖，固定版本并封装；最终改为 vendored 官方 esbuild v0.28.2（同样仅限于 `internal/scan/jsparse` 导入） |
| `github.com/tdewolff/parse/v2` v2.25.0 | 实测：ES2024 通过；`type`/TSX/JSX/`@decorator` 全部解析失败 | 是 | 可 | 很小 | 活跃、MIT | 仅可作纯 JS 备选；无法覆盖真实项目的 Vue+TS |
| `github.com/microsoft/typescript-go` | 官方 Go 版 TS，能力最全 | 是 | 可 | 模块 335MB，无 semver tag（伪版本 2026-08），解析器仍在 `internal/` 不可 import | Apache-2.0，官方 | 当前不可行；若未来提供公开 parser API 可重评 |
| tree-sitter（`go-tree-sitter` / `go-sitter-forest`） | 语法包全 | **否**：grammar 与 runtime 走 CGO（`import "C"`） | 否 | — | — | 直接破坏 `CGO_ENABLED=0` 静态发布和 WASM，**排除** |
| `goja/parser`、`otto/parser` | 仅 ES5/ES5.1，无 TS/JSX | 是 | 可 | 小 | 一般 | 排除 |
| 自研"容错 TS/JS 表达式解析器" | 需要自己覆盖 TS 类型语法、JSX、模板、装饰器 | 是 | 可 | 约 3–5k 行且长期维护 | 自担 | 不划算；作为 fallback 思路保留 |
| 外部 Node/tsc/ESLint 插件 | 由生态编译器提供 | 否（需 Node 工具链） | — | — | — | 破坏"单二进制离线"卖点；最多作为可选集成，不做默认 |

当时选 esbuild-internal 的额外理由（最终改用同为官方 esbuild 源码的 vendored v0.28.2 快照，这些理由仍适用）：解析阶段已经完成**标识符符号解析**（`EIdentifier.Ref` + `Symbols`），
作用域遮蔽、别名变量（`const lower = lang.toLowerCase()`）天然可解；AST 节点带 `logger.Loc` 字节偏移，
`EString` 值为 UTF-16（`helpers.UTF16ToString`），`ETemplate`/`ERegExp`/`EJSXElement`/`EIf`/`SSwitch` 等结构完整。
已知限制：节点普遍没有 end offset（字符串字面量结束位置可用 30 行源码扫描器从 `Loc` 推出）；
解析器会擦除 TS 类型并做少量规范化，需用语料做等价性验证；镜像仓库不是官方 API，必须固定版本 + 适配层隔离（最终未使用镜像仓库，而是 vendored 官方 esbuild v0.28.2，仍保留 `jsparse` 适配层隔离）。

### 3.2 新扫描引擎设计

```
源文件
  └─ 语言适配器 (adapter)
       ├─ JS/TS/JSX/TSX: esbuild（最终实现为 vendored 官方 v0.28.2）→ 原始 AST
       ├─ Vue SFC: SFC 切分 <script>/<script setup>（按 lang 选 TS/JSX 选项）+ <template> HTML tokenizer
       │            （golang.org/x/net/html 或等价纯 Go tokenizer）；{{expr}} / 绑定属性表达式包裹为
       │            `const __x = (expr)` 复用同一 JS 解析器
       ├─ Swift: 现有掩码升级为 token 流 + 轻量语句结构（无成熟纯 Go parser）
       ├─ Python/Go: Go 继续用 go/ast；Python 保留正则但接入同一规则接口
       └─ 输出统一的 SourceUnit：Path/Lang/Raw/作用域绑定表/表达式与语句 IR + 原始字节区间
  └─ 事实层（每文件一次，与规则无关）
       ├─ 绑定/符号表：声明、赋值、初始化表达式、遮蔽（由解析器符号 ref 保证）
       ├─ LocaleSubject 判定：navigator.language / localStorage.getItem('language') /
       │   Intl...locale / getLanguage() / x.toLowerCase() / 参数名 lang|locale|... 的不动点传播
       └─ LocaleContainer 判定：数组/对象/Map/Set 且键或值 ≥2 个 locale code 字面量；
           非 locale 键对象/Map/Set 保持静默（沿用现有负例语义）
  └─ 规则层（声明式，注册表驱动）
       ├─ js_language_ternary：EIf 节点，Test 命中 locale 条件，分支含用户文案字面量
       ├─ js_language_branch：SIf / SSwitch / && / || 分支与赋值/return
       ├─ js_language_map：EObject / Object.fromEntries / new Map 的 locale 键对象值
       ├─ 容器存在性：lang in obj、Object.hasOwn、hasOwnProperty、Object.keys(o).includes/
       │   some/...、arr.includes/indexOf/some/find/findIndex/every、Map/Set.has、labels[lang]
       │   —— 全部是 Call/Binary/Index/Dot 节点的同构判断，一份代码覆盖所有方法名
       ├─ 通用文案：JSX 文本/属性、alert/confirm/prompt、toast、模板插值占位符生成
       └─ 每条规则：ID、Severity、适用语言、IR 匹配函数、suggestion 生成
  └─ 统一后处理：ai18n-ignore 行/文件、scan_allowlist、scan_ignore_kinds、报告计数
       （现在这些过滤散落在各扫描函数参数里，统一到引擎出口）
```

为什么这能收敛：
- 现有反馈里的写法差异（`in` / `hasOwn` / `Object.keys(...).includes` / `arr.find` / `Map.has` / `labels[lang]`）
  在 IR 上只是"调用哪个方法、哪个容器被判为 locale 容器"的**数据**，不是解析器分支。
- 别名/派生变量、参数推断是符号绑定表的自然查询，不需要每轮加字符串规则。
- 精度由 fixture 语料锁定；新增写法 = 新增 fixture + 规则表条目，可评审、可回归。
- 旧的 `scan_js_lang_*.go`（8,136 行，最终已删除）和 `scan.go` 中的 JS 正则（JSX、属性、alert/toast 等）预计由
  约 3–4k 行（适配器 + IR + 规则 + Vue 切分）替代；Swift/Python 保留各自适配器但接入同一规则接口。

### 3.3 错误处理与兼容

- 解析失败：不静默丢弃 —— 降级到旧 tokenizer 或输出独立诊断（当时建议新增 `scan_parse_error` 诊断类别，
  不计入错误数、默认不触发 `--strict` 失败，但出现在 `--json` 的 `diagnostics` 中），保证扫描结果对用户可解释。
  **最终实现：** 解析失败的单元产生可抑制的 `js_parse_error` 警告（`scan_ignore_kinds`）；同一 Vue 文件中其他有效单元仍可产出 findings。
- 输出字段 `kind`/`severity`/`start_byte`/`end_byte`/`suggestion` 保持稳定；字节区间语义不变。
- WASM：当时 `ai18n.go` 门面会把整个 `core` 链入 WASM。两步解决（均已实现）：
  1) 用构建标签让 `internal/scan` 的解析器实现只在非 wasm 构建启用（wasm 版返回空扫描/错误）；
  2) 包拆分后让 WASM 桥只 import 轻量的 tag/variable/locale 包，不引用扫描/代码生成。最终 WASM 桥仅依赖 `internal/naming` 与 `internal/localeid`，`internal/catalog/scan_engine_ast.go`/`scan_engine_stub.go` 及 `internal/index/query.go`/`query_stub.go` 通过构建标签隔离。

## 4. 方向调研：代码生成引擎

现状：`tools_render.go` 的 `switch lang` + 各目标手写 `fmt.Fprintf`，运行时（Vue preamble、Go runtime、Swift
runtime、React/Angular 模板）以 Go 字符串常量内嵌；target 别名/语言校验/文档/示例分别维护。

建议：
- **目标注册表**（单一事实源）：每个 target 一条声明：
  `Name / Aliases / OutputPattern / CommentStyle / Options / Render`；别名归一化、`generate` 校验、
  CLI 帮助、`docs/codegen.md` 目标列表都从注册表派生，消灭手动同步。
- **模板抽离**：体积大的运行时与文件骨架移到 `internal/codegen/templates/*.tmpl`，`go:embed` 嵌入；
  渲染仍只用 `text/template` 或最小占位替换，保证生成结果字节级不变。
- **缓存不变的确定性**：现有 SHA-256 排序、注释 translations、provenance header 保持原样；
  每个 target 增加 golden 文件测试（输入固定 catalog → 期望输出文件），23 个目标一次覆盖。
- **长尾治理**：保留 23 个 target 不删（兼容承诺），但分层为 "validated / shipped / experimental"；
  后续新增目标优先走 `template` 自定义能力，不再接受"为一个语言写一整套新渲染器"的默认做法。

## 5. 方向调研：包结构与测试组织

### 5.1 目标包结构（保持 `ai18n.go` 门面不变）

```
internal/catalog       manifest/locale 读写、tag/变量命名、add/set/validate/backfill、表格导入导出
internal/config        ConfigFile/Config 加载校验
internal/localeid      语言子标签表
internal/scan          引擎、Rule 接口、Report、ignore、allowlist
  internal/scan/js       esbuild 适配层 + IR + Vue SFC + JS 规则
  internal/scan/go       go/ast 规则
  internal/scan/swift    token 流 + 规则
  internal/scan/python   regex 规则
internal/codegen       Target 注册表、渲染器、templates（embed）、Apple strings
internal/index         locations.sqlite + watch
internal/doctor        只读诊断
internal/cli           命令表驱动（name/flags/run/json），保留现有 JSON 字段
```

最终实现未创建 `internal/scan/{go,swift,python}` 子包：Go/Python/Swift 规则留在 `internal/catalog/scan_{go,python,swift}.go`；`internal/scan/text` 提供共享文本/占位符分类器；`internal/localeid` 与 `internal/naming` 承担 locale 表与命名辅助；schema/query 与 doctor 辅助拆到 `internal/index` 与 `internal/doctor`，配置拆到 `internal/config`。

迁移方式：**先原样搬运再改内部**。因为当时同包内互相引用极深，建议顺序：
`scan`（边界最清晰：输入文件内容/选项，输出 Findings）→ `codegen`（输入 doc/options，输出字符串）→
`index`、`doctor` → `catalog`/`config` → `cli`。每一步用薄适配器让 `core`（迁移期间的临时薄壳，最终已删除）暂时 re-export 旧符号，测试保持绿。
跨包依赖用少量接口/中立数据类型（不要把 `Manager` 传进去）。

### 5.2 测试方法论

- **规则语料**：`internal/scan/testdata/<lang>/<rule>/{input.*,expect.json}` 或单文件多片段标记；
  一个 runner 对比 findings。真实项目 14 轮反馈里的所有 fixture 直接转为语料，作为"旧行为等价性"基线。
- **Golden 生成测试**：`internal/codegen/testdata/<target>/` 固定 manifest/locales → golden 输出。
- **CLI e2e 保留但瘦身**：`internal/tests/cli_test.go` 只留命令契约与 JSON 字段；行为断言下沉到领域包测试。
- **性能预算**：benchmark 目标（固定语料，如 80 文件/2,200 消息）：扫描 < 200ms、`check` 不回归；
  parse 一次/文件；在 CI 跑基准并用阈值断言（宽松）防 O(n²) 回退。
- **真实项目只读冒烟**：`make example-matrix` 之外增加可选脚本对本地真实项目跑 `scan --json` /
  `doctor` / `check` 对比基线，不写回项目。

## 6. 分阶段实施路线

| 阶段 | 内容 | 交付/验收 | 预估 |
| --- | --- | --- | --- |
| P0 止血与基线 | 冻结 scanner 新写法特判；建立 fixture 语料（迁移现有 `js_language_*` 测试）；记录真实项目/examples 基线 JSON 与耗时；把扫描代码机械搬入 `internal/scan`（package rename + 适配器） | 全部测试绿、输出 JSON 字节不变；基线记录在案 | 1–2 天 |
| P1 解析器适配 + IR | （当时计划）引入 `ije/esbuild-internal@v0.28.2` 封装 `internal/scan/js/parse`；**最终改为 vendored 官方 esbuild v0.28.2 于 `internal/thirdparty/esbuild`，适配层为 `internal/scan/jsparse`（未创建 `internal/scan/js/parse`）。** 实现绑定表、LocaleSubject、LocaleContainer、字面量 end 偏移；Vue SFC 切分（script + template HTML）；构建标签隔离 wasm | 适配器单测：真实项目 74 单元 + examples + 现有语料全部解析成功；输出 IR dump 快照 | 3–5 天 |
| P2 规则移植与双跑 | 新引擎实现 ternary/branch/map/容器/通用 JSX/alert/toast 规则；（当时计划）配置开关 `scan_engine: ast|legacy` + 内部环境变量双跑对比；差异逐条收敛；默认切到 ast。**最终未加入 `scan_engine` 配置或 `AI18N_SCAN_ENGINE` 环境变量，也不提供公开的新旧引擎切换。** | 语料全绿；真实项目/examples 新旧结果逐条一致（或有记录的改进）；CI 启用 ast | 4–6 天 |
| P3 删除旧 JS 扫描 | 删除 `scan_js_lang_*.go`（-8.1k 行；已完成）与 `scan.go` 中 JS 正则路径；更新扫描规则文档（最终以 `internal/scan/rules.go` 注册表为准） | 代码净减 ~5k 行；无行为回退 | 1–2 天 |
| P4 代码生成引擎化 | Target 注册表 + templates 抽离 + golden 测试；23 个目标输出逐字节一致 | golden 全绿；`make example-check`/`example-matrix` 通过 | 4–6 天 |
| P5 包结构收尾与 WASM | 完成 `catalog/config/index/doctor/cli` 拆分；WASM 桥只链轻量子集；重测发布平台矩阵 `make dist` 与 npm/wasm | 包边界无循环；WASM 体积回落；发布矩阵脚本通过 | 3–5 天 |
| P6 Swift/Python 适配 | Swift 掩码升级为 token 流规则（沿用同一 Rule 接口）；Python 规则归位；补文档边界说明 | 现有 Swift 语料全绿 | 2–4 天 |

说明：以上人日为主观估算，用于排序而非承诺；P1–P2 是核心风险段，若 P1 适配层遇到 esbuild 语义问题，
先保留 legacy 引擎作为默认 + 双跑收集差异，不阻塞其他线。

### 6.1 里程碑决策点

- M1（P1 结束）：确认新引擎对现有语料与真实项目的解析/偏移/规则可行性后，再投入 P2 规则全面移植。
- M2（P2 结束）：确认双跑无回退后，删除旧扫描器；在此之前旧代码只修严重误报，不加新写法。
- M3（P4 结束）：确认 golden 快照覆盖所有 target 后，才接受新的 target 扩展需求。

## 7. 风险与约束

| 风险 | 影响 | 缓解 |
| --- | --- | --- |
| `esbuild-internal` 是非官方内部包镜像，版本跟随 esbuild（最终未采用，改为 vendored 官方 esbuild v0.28.2） | API 变化/停更 | 只在一层适配器 import；关键行为有语料；最终直接把固定版本官方源码复制进 `internal/thirdparty/esbuild`（MIT，保留 LICENSE 与来源说明），并由 `scripts/update_esbuild_parser.sh` 更新/校验 |
| 依赖闭包 52.9k 行进入主二进制 | 二进制 +约 3.7MB（stripped） | 可接受（当前 11.3MB）；必须排除出 WASM（构建标签/包拆分） |
| 解析器做 TS 擦除与少量规范化 | 极少数源码经解析后形态变化，可能影响启发式文案判断 | P2 双跑对比真实语料；字面量/偏移从原始源码回填 |
| 解析失败（新语法/装饰器配置） | 扫描盲区 | 解析选项按文件类型设全开；最终对失败单元输出可抑制的 `js_parse_error` 警告（Vue 其余有效单元仍产出 findings） |
| Vue template 不是 JS | 需额外 HTML/指令处理 | SFC 专用适配器：tokenizer 取文本与绑定表达式，表达式包裹后复用 JS 解析器；Vue 指令白名单表驱动 |
| 包拆分破坏内部耦合 | 编译失败/行为漂移 | 机械搬运 + 薄适配 + 每阶段全量 `go test -race ./...`、examples、dist |
| 规则语义回退（误报/漏报） | 用户信任下降 | 语料 + 基线 JSON 对比；禁止无 fixture 的规则变更 |
| 文档/一致性约束 | CI 失败 | `technical.md` 扫描器段改为从规则注册表生成/精简；同步多语言 design 文档仅在高层发生变化时更新 |
| 范围膨胀（23 target、多语言） | 再次失焦 | 长尾目标分层；新增能力优先模板，不再手写新渲染器 |

仓库硬规则继续生效：默认种子 `ai18n` 与 Basic handyid 模式不改；manifest/tag/生成输出兼容；不引入 CGO；
不引入 AI/工具署名；发布准备与开发同步按既有流程处理（本计划为本地开发文档）。

## 8. 本次调研验证记录

在本机进行的只读探查（临时目录 `/tmp/parser-eval`，未修改任何仓库）：

1. `github.com/tdewolff/parse/v2@v2.25.0`：
   - `const x = a?.b ?? c; lang === 'zh' ? '中文' : 'English'` → 解析成功（AST 非空）；
   - `type P = ...; const f = (p: P) => <div/>`、`const x: string = foo<string>(1)`、JSX、`@dec class` → 解析失败。
2. `github.com/ije/esbuild-internal@v0.28.2`（当时评估的候选；最终未采用，改为 vendored 官方 esbuild v0.28.2）：
   - `ts`/`tsx`/`js` 样例（含 `as unknown`、泛型调用、可选链、TSX `<div title="Hi">Hello {p.a}</div>`、三元、数组、对象、if）解析成功；
   - `js_parser.Parse` 产物为 `js_ast.AST`，`Parts[].Stmts` 保留 `SLocal`/`SExpr`/`SIf`，表达式保留 `EIf`/`ECall`/`EString`/`EObject`/`EArray`，`Loc` 为字节偏移；
   - 依赖闭包 `go list -deps` = 14 个 esbuild-internal 包，无 CGO（当时评估；最终 vendored 包列表见 `internal/thirdparty/esbuild/UPSTREAM.md`）；
   - 独立程序构建：`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w"` → 3.7MB；
     `CGO_ENABLED=0 GOOS=js GOARCH=wasm` → 6.46MB；
   - 现有 `ain` 对比：linux/amd64 stripped 11.3MB，js/wasm stripped 6.9MB；
   - 真实语料解析冒烟：本地真实项目的 74 个前端解析单元（47 Vue script + 22 JS + 5 TS）0 失败、43ms；
     `examples/{vue,react,angular}/frontend` 14 个单元 0 失败、7.5ms。
3. `github.com/microsoft/typescript-go@latest`：可解析到伪版本 `v0.0.0-20260820064610-89d5d5b2849a`，模块解压后 335MB，
   `parser`/`ast` 位于 `internal/`，无 semver tag。
4. `github.com/alexaandru/go-sitter-forest`：单个 grammar 包 `binding.go` 含 `import "C"`，确认 CGO 依赖。
5. 浏览器核查（Chrome headless，当时评估的镜像候选；最终未采用）：`https://github.com/ije/esbuild-internal` 为公开 MIT 仓库，
   README 说明源码与 esbuild 一致、仅附加 `source-map-files.patch`；最近提交 2026-12-29，75 次提交、62 个 tag，
   目录包含 `js_parser/js_ast/js_lexer/logger/config/...`。未在 Go 模块代理/搜索中找到其它活跃的纯 Go TS/TSX 解析库；
   `tdewolff` 与 `typescript-go` 仍是仅有的两个非镜像候选（分别受限于无 TS/JSX 与不可 import）。
6. 当时仓库度量（重构前）：
   - `internal/core`（已拆分删除）22,790 行；扫描相关 `internal/core/scan*.go` + `frontend.go` 11,472 行；
     `scan_js_lang_*.go`（已删除）8,136 行；`internal/tests` 20,354 行；`js_language_*` 测试 1,483 行；
   - 2026-12-31 起 JS 语言扫描器相关提交 13 次，`--numstat` 合计 +16,405 / -8,269 行（含拆分提交）。

## 9. 已确认的决策（2027-01-01）

1. **解析器来源：复制官方 esbuild 固定快照进仓库。**
   从官方 `github.com/evanw/esbuild` 固定 tag（v0.28.2）复制所需包到 `internal/thirdparty/esbuild/`，
   用脚本重写 import path 并记录上游版本/文件哈希；附 `LICENSE`（MIT）与来源说明；提供
   `scripts/update_esbuild_parser.sh` 供将来升级。不直接依赖 `ije/esbuild-internal` 镜像模块；不引入 CGO；
   不采用 tdewolff-only（放弃 TS/JSX，不可接受）。`go.mod` 不新增解析器依赖。
   esbuild 引用限定在 `internal/scan` 子树：解析入口、选项与偏移帮助函数集中在 `internal/scan/jsparse`，
   规则引擎 `internal/scan/js` 直接消费已解析 AST；不在 catalog/cli 等其他包泄漏（2027-01-01 审计后澄清，
   避免为抽象 AST 复制整套类型；更换解析器时改动仍集中在 `internal/scan`）。
2. **双跑：仅内部迁移工具，不做公开配置。**
   通过内部开关/测试入口实现新旧引擎对比，只服务本次迁移周期；不加入 `.ai18n.json` 公开字段、不写进
   用户文档、不承诺兼容。旧引擎与开关在 P3 同一变更中删除。等价性主要由 fixture 语料 + CI 对比保证。
3. **Swift/Python：先对齐接口，实现推迟。**
   P0–P3 只处理 JS/TS/JSX/TSX/Vue（主要反馈与代码量来源）。Swift/Python 先接入统一 `Rule` 接口、
   报告/忽略/allowlist 后处理与语料框架，保持现有掩码/正则实现；Swift token 流升级放在主引擎稳定后的
   独立迭代，不进入关键路径。
4. **冻结旧扫描器新写法特判。**
   引擎落地前 `scan_js_lang_*.go`（已删除）只接受严重误报/崩溃/安全问题的最小修复；其余写法诉求通过
   `scan_allowlist` / `scan_ignore_kinds` 配置绕过并记录进新引擎语料 backlog。冻结不是拒绝用户：
   每条反馈都要给出可执行的配置替代方案与语料记录。
5. **包拆分：直接拆，不留长期兼容层。**
   最终布局 `internal/{catalog,scan,codegen,config,index,doctor,naming}`（另有 `internal/localeid`、`internal/cli`）；`internal/core` 仅在迁移过程中作临时薄壳，迁移完成后已删除。公共兼容面只有根包 `ai18n.go`、CLI 行为与 JSON 输出、生成文件与格式。
   拆法保守：先 `scan`、`codegen`，再 `index`/`doctor`/`catalog`/`config`，最后 `cli`；每步 `go test -race ./...`
   + 示例矩阵全绿，接口定义在消费方，不允许一次性大爆炸重命名。
