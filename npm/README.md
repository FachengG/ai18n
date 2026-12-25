# @good4everyone/ai18n (npm — JavaScript/TypeScript channel)

**ai18n — i18n for the AI era.** This is the **npm (JavaScript/TypeScript)
channel** of ai18n. It is different from the Go/Homebrew channels: npm installs
a Node.js package, not the Go module itself.

- **CLI launcher** (`bin/ai18n.cjs`): `npm install -g @good4everyone/ai18n`
  installs the `ai18n` command. On first run the launcher resolves the
  precompiled `ai18n` binary for your platform/CPU from GitHub Releases,
  downloads it with `checksums.txt`, verifies SHA-256, caches it, and executes
  it. Every CLI subcommand then works normally.
- **JavaScript/TypeScript API**: `import { loadAi18n } from
  "@good4everyone/ai18n"` loads a Go-compiled WebAssembly module exposing
  deterministic stable tags, readable variable names, tag/slot conversion,
  locale identifier codes, and random seeds in Node.js or the browser.
- **Package name**: the package is scoped as `@good4everyone/ai18n` because npm
  rejects the unscoped name `ai18n` as too similar to the existing `a-i18n`
  package. The installed command is still `ai18n`.

**Full installation guide:**
[`docs/install/npm.md`](https://github.com/FachengG/ai18n/blob/main/docs/install/npm.md).
Other channels: [GitHub Releases](https://github.com/FachengG/ai18n/blob/main/docs/install/github-releases.md) ·
[go install](https://github.com/FachengG/ai18n/blob/main/docs/install/go-install.md) ·
[Homebrew](https://github.com/FachengG/ai18n/blob/main/docs/install/homebrew.md) ·
[source build](https://github.com/FachengG/ai18n/blob/main/docs/install/source.md).

## Installation

### Requirements

- Node.js 18+ (npm/npx) for the CLI launcher and WebAssembly API.
- A supported platform/CPU for the CLI launcher (Linux x64/arm64/armv7/ia32,
  macOS x64/arm64, Windows x64/arm64, FreeBSD x64). On unsupported platforms,
  set `AI18N_BINARY=/path/to/ai18n` or build from source with Go 1.27+.

### Install

```bash
npm install -g @good4everyone/ai18n
ai18n version
# ai18n v1.0.1
```

Without installing:

```bash
npx @good4everyone/ai18n@latest --help
```

Pin a version in CI with `npm install -g @good4everyone/ai18n@1.0.1` (the
published package version is `1.0.1`).

### How the CLI launcher works

On first run the launcher resolves the release binary for
`process.platform`/`process.arch`:

| Platform | Binary asset |
| --- | --- |
| Linux x64 / arm64 / armv7 / ia32 | `ai18n-linux-amd64`, `ai18n-linux-arm64`, `ai18n-linux-armv7`, `ai18n-linux-386` |
| macOS x64 / arm64 | `ai18n-darwin-amd64`, `ai18n-darwin-arm64` |
| Windows x64 / arm64 | `ai18n-windows-amd64.exe`, `ai18n-windows-arm64.exe` |
| FreeBSD x64 | `ai18n-freebsd-amd64` |

It downloads `checksums.txt` and the binary from the matching GitHub release
(`v<package version>`), verifies SHA-256, caches the binary under
`<cache>/v<version>/<asset>/` where `<cache>` is `~/.cache/ai18n`
(`$XDG_CACHE_HOME/ai18n` when set; `%LOCALAPPDATA%\ai18n` on Windows; override
the directory with `AI18N_CACHE_DIR`), and executes it. Set
`AI18N_BINARY=/path/to/ai18n` to bypass downloading (for example a binary built
with `go build ./cmd/ai18n` or `make build`). The launcher uses only Node.js 18+
built-ins.

Windows binaries are built and published, but Windows runtime behavior
(including `watch`) is **not yet tested**; see
[`docs/configuration.md`](https://github.com/FachengG/ai18n/blob/main/docs/configuration.md#watch-platform-behavior).

## CLI quick start

```bash
ai18n --help
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" \
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する" \
  --translation fr-FR="Rembourser le prêt de l'actionnaire"
ai18n check
```

The launcher forwards arguments, stdio, and the CLI exit code, so every
command works normally (`init`, `new-locale`, `add`, `set`, `update`, `check`,
`generate`, `missing`, `scan`, `locations`, `watch`, `status`, `export`,
`import`, `completion`, `version`, `help`). Continuing the example above:

```bash
ai18n update
ai18n check
ai18n scan
ai18n locations --source "Repay Shareholder Loan"
ai18n status
```

`ai18n locations` prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source`
rows from the SQLite index maintained incrementally by `ai18n update`
(unchanged size and nanosecond mtime reuse stored rows without reading
content, with a SHA-256 fallback; `start-end` are 0-based byte offsets of the
`i18n.VarName` selector for direct edits). `ai18n watch` polls Go source
metadata (path, size, nanosecond mtime) and refreshes the index, manifest
locations, and generated files incrementally when it changes (default interval
`watch_interval`/`30s`, allowed `100ms..24h`, `--once` for one update). Files
matched by `ignore` in the config or directory `.ai18nignore` / `ai18nIgnore`
files are excluded from source discovery, the index, `watch`, and `scan`
(scanner-only `scan_ignore` adds more for `scan`).

If your CPU/OS is not covered, build from source with Go 1.27+:

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# or: go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

## JavaScript / TypeScript + WebAssembly API

Node.js 18+ (ESM) is supported; browsers can serve the bundled
`wasm/ai18n.wasm` and `wasm/wasm_exec.js` and pass `wasmURL` / `wasmExecURL`.

```js
import { loadAi18n, Ai18nError } from "@good4everyone/ai18n";

const ai18n = await loadAi18n();

ai18n.constants;
// {
//   version: "v1.0.1",
//   defaultSeed: "ai18n",
//   tagPrefix: "m_",
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   alphabet: "3457DFHJPRTaefhjnrty"
// }

ai18n.tagForSlot("ai18n", 1);            // "m_DrFj"
ai18n.slotForTag("ai18n", "m_DrFj");     // 1n
ai18n.tagForSlot("ai18n", 160001n);      // "m_DrjFj" (5 chars after 160,000 4-char slots)

ai18n.messageVarName("en-US", "A good day", "m_eH3P");
// "M_EN_a_good_day__eH3P"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P");
// "M_CN_美好的一天__eH3P"
ai18n.localeCode("zh-CN");               // "CN"
ai18n.localeCode("is-IS");               // "IS" (unknown subtags uppercase as-is)

ai18n.randomSeed();                      // "ai18n-<16 hex chars>"
```

### API

| Function | Description |
| --- | --- |
| `loadAi18n(options?)` | Load and initialize the bundled WASM module; returns a cached API object. `options.wasmURL` / `options.wasmExecURL` override bundled paths (string or `URL`). |
| `constants` | `version`, `defaultSeed`, `tagPrefix`, `minLength`, `maxLength`, `totalSlots` (`bigint`), `alphabet`. |
| `tagForSlot(seed, slot)` | Stable `m_<code>` tag for a 1-based slot. `slot` accepts `bigint`, a safe integer `number`, or a decimal string; unsafe numbers throw `RangeError`. |
| `slotForTag(seed, tag)` | Reverses `tagForSlot` and returns a `bigint` slot; malformed tags throw `Ai18nError` with code `invalid_tag`. |
| `messageVarName(locale, source, tag)` | Readable generated variable name (`M_EN_repay_shareholder_loan__DrFj` / `m_...`), preserving original Unicode words; tag must start with `m_`. |
| `localeCode(locale)` | Built-in identifier language token (`en-US` → `EN`, `zh-CN` → `CN`, `ja-JP` → `JP`; common world-language subtags are mapped, unknown subtags uppercase as-is, empty → `XX`). Manifest `locale_codes` overrides apply to the project's CLI/codegen output, not to this standalone WASM helper. |
| `randomSeed()` | Cryptographically random custom seed `ai18n-<16 hex chars>`. |

Errors throw `Ai18nError` (`error.code`): `invalid_seed`, `invalid_slot`,
`exhausted`, `invalid_tag`, `invalid_argument`, `runtime_error`, `internal`.
JavaScript type errors (e.g. passing a non-string seed) throw `TypeError`.

The default seed `ai18n` produces deterministic fixtures: slots 1–4 →
`m_DrFj`, `m_JF34`, `m_JehP`, `m_eH3P`; 160,000 → `m_Pnry`; 160,001 →
`m_DrjFj`; the last slot (`4311578947360000n`) → `m_eDHPPn335jry`. Tags are
4–12 characters and grow automatically as each width fills.

### Browser note

Bundlers can import `@good4everyone/ai18n`; pass explicit URLs for the WASM artifacts served
by your app, for example `loadAi18n({ wasmURL: "/wasm/ai18n.wasm", wasmExecURL:
"/wasm/wasm_exec.js" })`. In Node.js the defaults inside the package are used
automatically.

### Development

```bash
# from the repository root
make wasm       # build npm/wasm/ai18n.wasm + copy wasm_exec.js
make npm-test   # build wasm and run node --test npm/test/*.test.mjs
make npm-pack   # stage dist/npm/package and pack dist/npm/<name>-<version>.tgz
```

Tests cover constants, slot fixtures/boundaries, custom and random seeds,
Unicode/romanization-aware variable names, locale codes, error codes,
precision handling, and the Node CLI launcher.

## Other installation channels

- [GitHub Releases](https://github.com/FachengG/ai18n/blob/main/docs/install/github-releases.md) — precompiled static binaries and archives
- [go install](https://github.com/FachengG/ai18n/blob/main/docs/install/go-install.md) — Go module proxy (`go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1`)
- [Homebrew](https://github.com/FachengG/ai18n/blob/main/docs/install/homebrew.md) — tap formula built from tagged source (channel README: [`Formula/README.md`](https://github.com/FachengG/ai18n/blob/main/Formula/README.md))
- [Source build](https://github.com/FachengG/ai18n/blob/main/docs/install/source.md) — any Go-supported CPU/OS

For CPU/OS targets not covered by prebuilt binaries, build from source with Go
1.27+:

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
```

## License

MIT © Facheng Guo.