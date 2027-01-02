# Install from npm (JavaScript/TypeScript channel)

The npm channel is the **JavaScript/TypeScript distribution** of `ai18n`. It is
different from GitHub Releases and `go install`:

- **What npm installs:** a Node.js package (`@good4everyone/ai18n`, Node.js 18+
  ESM). The package contains a small CLI launcher (`bin/ain.cjs`), a
  JavaScript/TypeScript API over a Go-compiled WebAssembly module, and the WASM
  artifacts. It is not the Go module or a native Node bindings package.
- **How the CLI works:** on first run, the launcher maps `process.platform` /
  `process.arch` to the matching precompiled `ain` release binary, downloads
  it and `checksums.txt` from GitHub Releases, verifies SHA-256, caches the
  binary, and executes it. You get the same `ain` CLI with all subcommands
  (`ain` is simply shorter/easier to type than `ai18n`; no other semantic
  changes);
  the installed executable name is `ain` (the package also keeps a legacy
  `ai18n` bin alias for scripts during the rename transition; it invokes the
  same CLI and emits `ai18n`-branded help/version/errors).
- **Package scope:** the package is published as
  [`@good4everyone/ai18n`](https://www.npmjs.com/package/@good4everyone/ai18n)
  because npm rejects the unscoped name `ai18n` as too similar to the existing
  `a-i18n` package.

The channel README bundled in the npm tarball is
[`npm/README.md`](../../npm/README.md).

## Requirements

- Node.js 18 or newer (npm/npx).
- For the CLI launcher: a supported platform/CPU (21 targets, matching the
  release binaries):
  - Linux (`linux`): `x64`, `arm64`, `arm` (ARMv7), `ia32`, `loong64`,
    `ppc64`/`ppc64le`, `riscv64`, `s390x`
  - macOS (`darwin`): `x64`, `arm64`
  - Windows (`win32`): `x64`, `arm64`, `ia32`
  - FreeBSD (`freebsd`): `x64`, `arm64`, `arm` (ARMv7), `ia32`
  - illumos (Node reports `sunos`): `x64`
  - NetBSD (`netbsd`): `x64`
  - OpenBSD (`openbsd`): `x64`, `arm64`

  On an unsupported platform, install a Go 1.27+ binary elsewhere and point
  `AI18N_BINARY=/path/to/ain` at it, or use the
  [source build guide](source.md).
- The WebAssembly API runs in Node.js 18+ and modern browsers.

## Install

```bash
# Global CLI install (provides the `ain` command)
npm install -g @good4everyone/ai18n@latest

# Verify
ain version
# ai18n v<version>

# One-off without installing
npx @good4everyone/ai18n@latest --help
```

Use `@latest` in CI (`npm install -g @good4everyone/ai18n@latest`) so no
specific version is pinned in instructions.

## What gets installed

| Part | Path in package | Purpose |
| --- | --- | --- |
| CLI launcher | `bin/ain.cjs` | Maps platform/arch, downloads and SHA-256-verifies the release binary, caches it, forwards args/stdio/exit code |
| JS/TS API | `index.mjs` + `index.d.ts` | `loadAi18n()` over the Go-compiled WASM core: stable tags, variable names, tag/slot conversion, locale codes, random seeds |
| WASM core | `wasm/ai18n.wasm`, `wasm/wasm_exec.js` | Go WebAssembly module used by the JS/TS API |
| Legal | `LICENSE`, `THIRD_PARTY_NOTICES.md` | MIT project license and third-party component notices (Go runtime, handyid, go-unidecode, and other bundled dependencies) |

Launcher cache and overrides:

- Cache directory: `~/.cache/ai18n` (`$XDG_CACHE_HOME/ai18n` when set;
  `%LOCALAPPDATA%\ai18n` on Windows).
- `AI18N_CACHE_DIR` overrides the cache directory.
- `AI18N_BINARY=/path/to/ain` skips downloading and executes that binary
  directly (useful for offline builds or unsupported platforms).

Windows binaries are published but Windows runtime behavior (including
`watch`) is **not yet tested**; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

## CLI quick start

```bash
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world \
  --translation zh-CN="你好世界" \
  --translation ja-JP="こんにちは世界"
ain check
ain update
ain locations
```

The launcher forwards arguments, stdio, and exit codes for every subcommand
(`init`, `new-locale`, `add`, `set`, `search`, `update`, `check`, `generate`,
`missing`, `doctor`, `migrate`, `convert`, `set-source-locale`, `remove`,
`edit-source`, `merge`, `scan`, `locations`, `watch`, `status`, `export`,
`import`, `agent-read`, `completion`, `version`, `help`). See
[`../cli.md`](../cli.md) for the full CLI reference.

## JavaScript/TypeScript API

```js
import { loadAi18n } from "@good4everyone/ai18n";

const ai18n = await loadAi18n();
ai18n.constants; // { version: "v<version>", defaultSeed: "ai18n", ... }
ai18n.tagForSlot("ai18n", 1);                 // "DrFj"
ai18n.slotForTag("ai18n", "DrFj");          // 1n
ai18n.messageVarName("en-US", "A good day", "eH3P"); // "EN_eH3P_a_good_day"
ai18n.localeCode("zh-CN");                    // "CN"
ai18n.randomSeed();                            // 32 lowercase hex chars (random plain Basic-mode seed)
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

Cached binaries are stored per released version under `<cache>/v<version>/`.
After upgrading, run `ain update` in each project to refresh generated outputs
and the location index.

## Other channels

- [GitHub Releases](github-releases.md) — raw static binaries and archives
- [go install](go-install.md) — Go module proxy
- [Source build](source.md) — custom builds

[Back to installation channels](README.md) · [Main README](../../README.md)
