# Install from npm (JavaScript/TypeScript channel)

The npm channel is the **JavaScript/TypeScript distribution** of `ai18n`. It is
different from GitHub Releases and `go install`:

- **What npm installs:** a Node.js package (`@good4everyone/ai18n`, Node.js 18+
  ESM). The package contains a small CLI launcher (`bin/ai18n.cjs`), a
  JavaScript/TypeScript API over a Go-compiled WebAssembly module, and the WASM
  artifacts. It is not the Go module or a native Node bindings package.
- **How the CLI works:** on first run, the launcher maps `process.platform` /
  `process.arch` to the matching precompiled `ai18n` release binary, downloads
  it and `checksums.txt` from GitHub Releases, verifies SHA-256, caches the
  binary, and executes it. You get the same `ai18n` CLI with all subcommands;
  the installed executable name is `ai18n`.
- **Package scope:** the package is published as
  [`@good4everyone/ai18n`](https://www.npmjs.com/package/@good4everyone/ai18n)
  because npm rejects the unscoped name `ai18n` as too similar to the existing
  `a-i18n` package.

The channel README bundled in the npm tarball is
[`npm/README.md`](../../npm/README.md).

## Requirements

- Node.js 18 or newer (npm/npx).
- For the CLI launcher: a supported platform/CPU (Linux x64/arm64/armv7/ia32,
  macOS x64/arm64, Windows x64/arm64, FreeBSD x64). On an unsupported platform,
  install a Go 1.27+ binary elsewhere and point `AI18N_BINARY=/path/to/ai18n`
  at it, or use the [source build guide](source.md).
- The WebAssembly API runs in Node.js 18+ and modern browsers.

## Install

```bash
# Global CLI install (provides the `ai18n` command)
npm install -g @good4everyone/ai18n

# Verify
ai18n version
# ai18n v1.0.1

# One-off without installing
npx @good4everyone/ai18n@latest --help
```

Pin the version in CI with
`npm install -g @good4everyone/ai18n@1.0.1`.

## What gets installed

| Part | Path in package | Purpose |
| --- | --- | --- |
| CLI launcher | `bin/ai18n.cjs` | Maps platform/arch, downloads and SHA-256-verifies the release binary, caches it, forwards args/stdio/exit code |
| JS/TS API | `index.mjs` + `index.d.ts` | `loadAi18n()` over the Go-compiled WASM core: stable tags, variable names, tag/slot conversion, locale codes, random seeds |
| WASM core | `wasm/ai18n.wasm`, `wasm/wasm_exec.js` | Go WebAssembly module used by the JS/TS API |

Launcher cache and overrides:

- Cache directory: `~/.cache/ai18n` (`$XDG_CACHE_HOME/ai18n` when set;
  `%LOCALAPPDATA%\ai18n` on Windows).
- `AI18N_CACHE_DIR` overrides the cache directory.
- `AI18N_BINARY=/path/to/ai18n` skips downloading and executes that binary
  directly (useful for offline builds or unsupported platforms).

Windows binaries are published but Windows runtime behavior (including
`watch`) is **not yet tested**; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

## CLI quick start

```bash
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" \
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する"
ai18n check
ai18n update
ai18n locations
```

The launcher forwards arguments, stdio, and exit codes for every subcommand
(`init`, `new-locale`, `add`, `set`, `update`, `check`, `generate`, `missing`,
`scan`, `locations`, `watch`, `status`, `export`, `import`, `completion`,
`version`, `help`). See [`../cli.md`](../cli.md) for the full CLI reference.

## JavaScript/TypeScript API

```js
import { loadAi18n } from "@good4everyone/ai18n";

const ai18n = await loadAi18n();
ai18n.constants; // { version: "v1.0.1", defaultSeed: "ai18n", ... }
ai18n.tagForSlot("ai18n", 1);                 // "m_DrFj"
ai18n.slotForTag("ai18n", "m_DrFj");          // 1n
ai18n.messageVarName("en-US", "A good day", "m_eH3P"); // "M_EN_a_good_day__eH3P"
ai18n.localeCode("zh-CN");                    // "CN"
ai18n.randomSeed();                            // "ai18n-<16 hex chars>"
```

Browsers can import the package through a bundler and pass explicit asset
URLs: `loadAi18n({ wasmURL: "/wasm/ai18n.wasm", wasmExecURL: "/wasm/wasm_exec.js" })`.
The full API, type declarations, and error codes (`Ai18nError`) are documented
in [`npm/README.md`](../../npm/README.md) and in the bundle's `index.d.ts`.

## Upgrade and uninstall

```bash
npm install -g @good4everyone/ai18n@latest   # upgrade
npm uninstall -g @good4everyone/ai18n        # uninstall
rm -rf ~/.cache/ai18n                        # optional: remove cached binaries
```

## Other channels

- [GitHub Releases](github-releases.md) — raw static binaries and archives
- [go install](go-install.md) — Go module proxy
- [Homebrew](homebrew.md) — tap formula built from tagged source
- [Source build](source.md) — custom builds

[Back to installation channels](README.md) · [Main README](../../README.md)
