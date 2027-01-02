# @good4everyone/ai18n — npm (JavaScript/TypeScript channel)

**ai18n — i18n for the AI era.** This is the **npm (JavaScript/TypeScript)
channel** of ai18n. It is different from the Go/GitHub Releases channels: npm installs
a Node.js package, not the Go module itself.

This README.md ships inside the published npm tarball and documents npm
installation, the Node.js CLI launcher, and the JavaScript/TypeScript
WebAssembly API; the other installation channels are only linked at the bottom.

- **CLI launcher** (`bin/ain.cjs`): `npm install -g @good4everyone/ai18n@latest`
  installs the `ain` command. On first run the launcher resolves the
  precompiled `ain` binary for your platform/CPU from GitHub Releases,
  downloads it with `checksums.txt`, verifies SHA-256, caches it, and executes
  it. Every CLI subcommand then works normally.
- **JavaScript/TypeScript API**: `import { loadAi18n } from
  "@good4everyone/ai18n"` loads a Go-compiled WebAssembly module exposing
  deterministic stable tags, readable variable names, tag/slot conversion,
  locale identifier codes, and random seeds in Node.js or the browser.
- **Package name**: the package is scoped as `@good4everyone/ai18n` because npm
  rejects the unscoped name `ai18n` as too similar to the existing `a-i18n`
  package. The installed command is `ain` (shorter/easier to type than
  `ai18n`, with no other project changes; a legacy `ai18n` bin alias is also
  provided for scripts during the rename transition, invoking the same CLI
  and printing `ai18n`-branded help/version/errors).

**Full installation guide:**
[`docs/install/npm.md`](https://github.com/FachengG/ai18n/blob/main/docs/install/npm.md).
Other channels: [GitHub Releases](https://github.com/FachengG/ai18n/blob/main/docs/install/github-releases.md) ·
[go install](https://github.com/FachengG/ai18n/blob/main/docs/install/go-install.md) ·
[source build](https://github.com/FachengG/ai18n/blob/main/docs/install/source.md).

## Installation

### Requirements

- Node.js 18+ (npm/npx) for the CLI launcher and WebAssembly API.
- A supported platform/CPU for the CLI launcher (21 targets, matching the
  release binaries):
  - Linux (`linux`): x64, arm64, arm (ARMv7), ia32, loong64, ppc64/ppc64le,
    riscv64, s390x
  - macOS (`darwin`): x64, arm64
  - Windows (`win32`): x64, arm64, ia32
  - FreeBSD (`freebsd`): x64, arm64, arm (ARMv7), ia32
  - illumos (Node reports `sunos`): x64
  - NetBSD (`netbsd`): x64
  - OpenBSD (`openbsd`): x64, arm64

  On unsupported platforms, set `AI18N_BINARY=/path/to/ain` to a binary built
  elsewhere, or build from source with Go 1.27+.

### Install

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
npm install -g @good4everyone/ai18n@latest
ain version
# ai18n v<version>
```

Without installing:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
npx @good4everyone/ai18n@latest --help
```

Use `@latest` in CI (`npm install -g @good4everyone/ai18n@latest`); no
specific version is pinned in these instructions.

For local/private builds that are not published to GitHub Releases, point the
launcher at the locally built binary first; it then skips all network access:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
make build   # builds bin/ain
AI18N_BINARY="$PWD/bin/ain" npm exec --package=@good4everyone/ai18n -- ain version
# or build directly with go build:
# go build -o tmp/bin/ain ./cmd/ain
# AI18N_BINARY="$PWD/tmp/bin/ain" npm exec --package=@good4everyone/ai18n -- ain version
```

### How the CLI launcher works

On first run the launcher resolves the release binary for
`process.platform`/`process.arch`:

| Node platform (`process.platform`) | Node CPU (`process.arch`) | Binary asset |
| --- | --- | --- |
| Linux (`linux`) | x64, arm64, arm, ia32, loong64, ppc64/ppc64le, riscv64, s390x | `ain-linux-amd64`, `ain-linux-arm64`, `ain-linux-armv7`, `ain-linux-386`, `ain-linux-loong64`, `ain-linux-ppc64le`, `ain-linux-riscv64`, `ain-linux-s390x` |
| macOS (`darwin`) | x64, arm64 | `ain-darwin-amd64`, `ain-darwin-arm64` |
| Windows (`win32`) | x64, arm64, ia32 | `ain-windows-amd64.exe`, `ain-windows-arm64.exe`, `ain-windows-386.exe` |
| FreeBSD (`freebsd`) | x64, arm64, arm, ia32 | `ain-freebsd-amd64`, `ain-freebsd-arm64`, `ain-freebsd-arm`, `ain-freebsd-386` |
| illumos (`sunos`) | x64 | `ain-illumos-amd64` |
| NetBSD (`netbsd`) | x64 | `ain-netbsd-amd64` |
| OpenBSD (`openbsd`) | x64, arm64 | `ain-openbsd-amd64`, `ain-openbsd-arm64` |

Node `arm` maps to the ARMv7 builds (`ain-linux-armv7`, `ain-freebsd-arm`; both
are built with `GOARM=7`), Node `ppc64`/`ppc64le` maps to `ain-linux-ppc64le`,
and Node `ia32` maps to the 32-bit (`386`) assets. Node `win32` on 32-bit ARM
(`arm`) is not supported. On illumos, Node reports `process.platform` as
`sunos` and CPU `x64`; only `illumos/amd64` is published.

It downloads `checksums.txt` and the binary from the matching GitHub release
(`v<package version>`), verifies SHA-256, caches the binary under
`<cache>/v<version>/<asset>/` where `<asset>` is the binary asset name without
`.exe` and `<cache>` is `~/.cache/ai18n`
(`$XDG_CACHE_HOME/ai18n` when set; `%LOCALAPPDATA%\ai18n` on Windows; override
the directory with `AI18N_CACHE_DIR`), and executes it. Set
`AI18N_BINARY=/path/to/ain` to bypass downloading (for example a binary built
with `go build ./cmd/ain` or `make build`). The launcher uses only Node.js 18+
built-ins.

Windows binaries are built and published, but Windows runtime behavior
(including `watch`) is **not yet tested**; see
[`docs/configuration.md`](https://github.com/FachengG/ai18n/blob/main/docs/configuration.md#watch-platform-behavior).

## CLI quick start

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
ain --help
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world \
  --translation zh-CN="你好世界" \
  --translation ja-JP="こんにちは世界" \
  --translation fr-FR="Bonjour le monde"
ain check
```

The launcher forwards arguments, stdio, and the CLI exit code, so every
command works normally (`init`, `new-locale`, `add`, `set`, `search`, `update`,
`check`, `generate`, `missing`, `doctor`, `migrate`, `convert`,
`set-source-locale`, `remove`, `edit-source`, `merge`, `scan`, `locations`,
`watch`, `status`, `export`, `import`, `agent-read`, `completion`, `version`, `help`).
Every subcommand except `completion` accepts `--json` (JSON on
stdout, diagnostics on stderr, never prompts); run `ain help --json` for
machine-readable command metadata. Continuing the example above:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
ain update
ain check
ain scan
ain locations --source "Hello World"
ain status
```

`ain locations` prints `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source`
rows from the SQLite index maintained incrementally by `ain update`
(unchanged size and nanosecond mtime reuse stored rows without reading
content when the semantic-key/tag/source fingerprint matches, with a SHA-256 fallback; `start-end` are 0-based byte offsets of the
`i18n.VarName` selector or semantic-key string literal for direct edits). `ain watch` polls Go source
metadata (path, size, nanosecond mtime) and refreshes the index, manifest
locations, and generated files incrementally when it changes (default interval
`watch_interval`/`30s`, allowed `100ms..24h`, `--once` for one update). Files
matched by `ignore` in the config or directory `.ai18nignore` / `ai18nIgnore`
files are excluded from source discovery, the index, `watch`, and `scan`
(scanner-only `scan_ignore` adds more for `scan`).

If your CPU/OS is not covered, build from source with Go 1.27+:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# or: go install github.com/FachengG/ai18n/cmd/ain@latest
```

## Upgrade

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
npm install -g @good4everyone/ai18n@latest
```

The launcher caches binaries per released version under `<cache>/v<version>/`,
so upgrading the npm package downloads the matching release binary on first
run. After upgrading, run `ain update` in each project to refresh generated
outputs and the location index.

## JavaScript / TypeScript + WebAssembly API

Node.js 18+ (ESM) is supported; browsers can serve the bundled
`wasm/ai18n.wasm` and `wasm/wasm_exec.js` and pass `wasmURL` / `wasmExecURL`.

```js
// ain is the abbreviated CLI name for ai18n, for convenient and fast input.
import { loadAi18n, Ai18nError } from "@good4everyone/ai18n";

const ai18n = await loadAi18n();

ai18n.constants;
// {
//   version: "v<version>",
//   defaultSeed: "ai18n",
//   tagPrefix: "",
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   alphabet: "3457DFHJPRTaefhjnrty"
// }

ai18n.tagForSlot("ai18n", 1);            // "DrFj"
ai18n.slotForTag("ai18n", "DrFj");     // 1n
ai18n.tagForSlot("ai18n", 160001n);      // "DrjFj" (5 chars after 160,000 4-char slots)

ai18n.messageVarName("en-US", "A good day", "eH3P");
// "EN_eH3P_a_good_day"
ai18n.messageVarName("zh-CN", "美好的一天", "eH3P");
// "CN_eH3P_美好的一天"
ai18n.localeCode("zh-CN");               // "CN"
ai18n.localeCode("is-IS");               // "IS" (unknown subtags uppercase as-is)

ai18n.randomSeed();                      // 32 lowercase hex chars (random plain Basic-mode seed)
```

### API

| Function | Description |
| --- | --- |
| `loadAi18n(options?)` | Load and initialize the bundled WASM module; returns a cached API object. `options.wasmURL` / `options.wasmExecURL` override bundled paths (string or `URL`). |
| `constants` | `version`, `defaultSeed`, `tagPrefix`, `minLength`, `maxLength`, `totalSlots` (`bigint`), `alphabet`. |
| `tagForSlot(seed, slot)` | Stable bare tag for a 1-based slot (for example `DrFj`). `slot` accepts `bigint`, a safe integer `number`, or a decimal string; unsafe numbers throw `RangeError`. |
| `slotForTag(seed, tag)` | Reverses `tagForSlot` and returns a `bigint` slot; malformed tags throw `Ai18nError` with code `invalid_tag`. |
| `messageVarName(locale, source, tag)` | Readable generated variable name (`EN_DrFj_hello_world`), preserving original Unicode words; `tag` is the bare stable tag (for example `DrFj`). |
| `localeCode(locale)` | Built-in identifier language token (`en-US` → `EN`, `zh-CN` → `CN`, `ja-JP` → `JP`; common world-language subtags are mapped, unknown subtags uppercase as-is, empty → `XX`). Manifest `locale_codes` overrides apply to the project's CLI/codegen output, not to this standalone WASM helper. |
| `randomSeed()` | Random plain seed string for handyid Basic mode (128 random bits as 32 lowercase hex characters, 4–12-char tags). Takes no arguments; pass a seed to `tagForSlot`/`slotForTag` to use your own plain seed string. handyid structured seed values (serialized `...HIDSEED1...` form) are rejected. |

Errors throw `Ai18nError` (`error.code`): `invalid_seed`, `invalid_slot`,
`exhausted`, `invalid_tag`, `invalid_argument`, `runtime_error`, `internal`.
JavaScript type errors (e.g. passing a non-string seed) throw `TypeError`.

The default seed `ai18n` produces deterministic fixtures: slots 1–4 →
`DrFj`, `JF34`, `JehP`, `eH3P`; 160,000 → `Pnry`; 160,001 →
`DrjFj`; the last Basic/default slot (`4311578947360000n`) → `eDHPPn335jry`.
Tags are 4–12 characters and grow automatically as each width fills (handyid
Basic mode only).

### Browser note

Bundlers can import `@good4everyone/ai18n`; pass explicit URLs for the WASM artifacts served
by your app, for example `loadAi18n({ wasmURL: "/wasm/ai18n.wasm", wasmExecURL:
"/wasm/wasm_exec.js" })`. In Node.js the defaults inside the package are used
automatically.

### Development

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
# from the repository root
make wasm       # build npm/wasm/ai18n.wasm + copy wasm_exec.js
make npm-test   # build wasm and run node --test npm/test/*.test.mjs
make npm-pack   # stage dist/npm/package and pack dist/npm/<name>-<version>.tgz
```

Tests cover constants, slot fixtures/boundaries, custom plain and random Basic
seeds, structured-seed rejection, Unicode/romanization-aware variable names,
locale codes, error codes, precision handling, and the Node CLI launcher.

## Other installation channels

- [GitHub Releases](https://github.com/FachengG/ai18n/blob/main/docs/install/github-releases.md) — precompiled static binaries and archives
- [go install](https://github.com/FachengG/ai18n/blob/main/docs/install/go-install.md) — Go module proxy (`go install github.com/FachengG/ai18n/cmd/ain@latest`)
- [Source build](https://github.com/FachengG/ai18n/blob/main/docs/install/source.md) — any Go-supported CPU/OS

For CPU/OS targets not covered by prebuilt binaries, build from source with Go
1.27+:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
```

## License

MIT © Facheng Guo. The published npm package includes `LICENSE` and `THIRD_PARTY_NOTICES.md` with the license texts and notices for the bundled Go, WebAssembly, and third-party components.
