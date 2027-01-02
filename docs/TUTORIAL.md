# ai18n tutorial

This tutorial walks through a complete standalone setup: configure once, choose
your primary language and seed, add messages, translate through a table
(including with an AI agent), generate interfaces for common frameworks, scan
for hardcoded copy, and validate the result in CI.

`ai18n` is human-reviewable by design: AI agents can add or repair copy
quickly, while humans review one catalog that keeps source text, translations,
stable tags, readable variables, generated interfaces, and `file:line`
references linked together.

`ai18n` is language-neutral. No language is hardcoded in the tool. You choose
the **primary language (primary locale)** at `ain init` time; every other
locale is an **additional language** and is treated equally. The examples below
use `en-US` as the primary locale and add Chinese, Japanese, French, Italian,
and Korean translations to show the workflow.

All commands assume the `ain` binary is on `PATH` (`ain` is simply shorter and
easier to type than `ai18n`, with no other naming changes). Release builds are
precompiled static binaries (`CGO_ENABLED=0`) — download, make executable, and
run. Pick the asset for your platform:

| Platform | Asset |
| --- | --- |
| Linux x86-64 | `ain-linux-amd64` |
| Linux ARM64 | `ain-linux-arm64` |
| Linux ARMv7 | `ain-linux-armv7` |
| Linux x86 (32-bit) | `ain-linux-386` |
| Linux LoongArch64 | `ain-linux-loong64` |
| Linux ppc64le | `ain-linux-ppc64le` |
| Linux RISC-V 64 | `ain-linux-riscv64` |
| Linux s390x | `ain-linux-s390x` |
| macOS Intel | `ain-darwin-amd64` |
| macOS Apple Silicon | `ain-darwin-arm64` |
| Windows x86-64 | `ain-windows-amd64.exe` |
| Windows ARM64 | `ain-windows-arm64.exe` |
| Windows x86 (32-bit) | `ain-windows-386.exe` |
| FreeBSD x86-64 | `ain-freebsd-amd64` |
| FreeBSD x86 (32-bit) | `ain-freebsd-386` |
| FreeBSD ARM64 | `ain-freebsd-arm64` |
| FreeBSD ARMv7 | `ain-freebsd-arm` |
| illumos x86-64 | `ain-illumos-amd64` |
| NetBSD x86-64 | `ain-netbsd-amd64` |
| OpenBSD x86-64 | `ain-openbsd-amd64` |
| OpenBSD ARM64 | `ain-openbsd-arm64` |

These are the 21 targets built with `CGO_ENABLED=0`. Asset naming is
`ain-<goos>-<goarch>` (raw Windows binaries add `.exe`), except `linux/arm`,
which keeps the historical `ain-linux-armv7` name; `freebsd/arm` is
`ain-freebsd-arm`. Both ARMv7 targets are built with `GOARM=7`. Each
platform/CPU also has an archive containing `ain`/`ain.exe`, `LICENSE`, and
`README.md`: for non-Windows targets it is the raw asset name plus `.tar.gz`
(for example `ain-linux-armv7.tar.gz`), and for Windows the raw asset's `.exe`
suffix is replaced by `.zip` (for example `ain-windows-amd64.exe` →
`ain-windows-amd64.zip`). Raw binaries remain available for one-line `curl`,
and `checksums.txt` covers every raw binary and archive.

```bash
# Linux x86-64
curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-linux-amd64
chmod +x ain
sudo mv ain /usr/local/bin/
ain version
```

For other platforms, replace the asset name in the URL and filename using the
table above. On Windows, save the downloaded `.exe` as `ain.exe` (for example
from `ain-windows-amd64.exe`, `ain-windows-arm64.exe`, or
`ain-windows-386.exe`). Other installation options:

```bash
# Go module proxy (Go 1.27+)
go install github.com/FachengG/ai18n/cmd/ain@latest

# npm CLI launcher (downloads and checksum-verifies the release binary)
npm install -g @good4everyone/ai18n@latest

# Build from source for any Go-supported CPU/OS
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
```

The CLI depends on `github.com/FachengG/handyid v1.0.9`,
`github.com/mozillazg/go-unidecode v0.2.0`, `golang.org/x/sys v0.51.0`
(required only by the vendored esbuild parser files), `gopkg.in/yaml.v3 v3.0.1`,
and `modernc.org/sqlite v1.64.0` (pure-Go SQLite for the location index), and
installs as a single static binary. The official esbuild v0.28.2 parser (MIT)
is vendored under `internal/thirdparty/esbuild` (not a `go.mod` dependency).
The same npm package also exposes a
JavaScript/TypeScript API over a Go-compiled WebAssembly core; see
[`npm/README.md`](../npm/README.md).

## Part 1 — Configure the project first

Create an empty project directory:

```bash
mkdir catalog-demo
cd catalog-demo
```

Initialize with `en-US` as the primary language and the default layout (files
under `backend/i18n`). `--source-locale` is required; there is no built-in
default primary language.

```bash
ain init --source-locale en-US
```

This writes:

```text
.ai18n.json
backend/i18n/manifest.json
backend/i18n/messages_gen.go
backend/i18n/locales/en-US.json
```

The configured Go `MessageKey` file (`backend/i18n/messages_gen.go` by
default) is scaffolded immediately by `ain init` and refreshed by `ain add`,
`ain update`, or `ain generate`.

`backend/i18n/manifest.json` starts with the catalog metadata and the seed:

```json
{
  "schema_version": 1,
  "seed": "ai18n",
  "source_locale": "en-US",
  "tag_prefix": "",
  "tag_length": 4,
  "messages": []
}
```

The seed shown (`ai18n`) is the built-in stable default. It is stored in the
manifest so persisted tags can always be verified against the seed that
produced them; the same default seed produces the same tags in every project.
The rest of this tutorial uses the default seed `ai18n`.

To initialize a non-Go project with custom paths instead, start in an empty
directory and disable the Go `MessageKey` file:

```bash
ain init --source-locale en-US \
  --manifest i18n/manifest.json \
  --locales i18n/locales \
  --go-output none
```

`ain init` stores those values in `.ai18n.json` (or in the `--config` path
you pass, for example `ai18n.yaml`). Every later command auto-discovers the
first existing config file in the project root in this order:
`.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`,
`ai18n.json`. `--config <path>` overrides discovery; you do not repeat the
init flags.

`--source-locale` accepts any BCP-47 style tag. There is no special primary
language; pick whichever language your source messages are written in.

### Choosing a seed (read this before adding messages)

The built-in default seed is the stable constant `ai18n` (`ai18n.DefaultSeed`).
It is stored in `manifest.json` as `"seed"`, and every tag is a deterministic
function of `(seed, slot)`. The same seed always yields the same tags on every
machine.

Custom seeds are for projects that intentionally want a separate tag namespace
(for example multiple projects sharing catalogs, merging projects, or a custom
seed convention). They are chosen only at init:

```bash
# Optional: a deliberate plain seed string (for example when sharing catalogs)
ain init --source-locale en-US --seed custom-seed

# Random plain seed string (32 lowercase hex chars, stored in config + manifest)
ain init --source-locale en-US --random-seed
```

All catalog seeds use handyid Basic mode (4–12-character tags, no checksum,
readability filtering, cryptographic mode, or signatures). `--seed` accepts any
plain seed string containing non-whitespace and no control characters;
handyid structured seed values (serialized `...HIDSEED1...` form) are rejected. `--random-seed` generates a random plain seed
string (32 lowercase hex characters) and writes it to both the config `seed`
field and `manifest.json`. `--seed` and `--random-seed` are mutually exclusive.
Catalog seeds are identifiers, not secrets; a familiar memorable plain seed is
fine. On any custom seed human-mode `ain init` prints:

```text
warning: custom seed controls every generated tag; it is stored in the project config seed field and manifest.json; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)
```

With `--json` the warning is omitted from stderr; the JSON report includes
`custom_seed: true` and the full seed/seed diagnostics instead.

> **Warning — changing or losing the seed resets every tag.**
>
> With the built-in default seed `ai18n`, slots 1, 2, 3, 4 map to `DrFj`,
> `JF34`, `JehP`, `eH3P`. A custom seed (explicit `--seed` or
> `--random-seed`) maps the same slots to different tags; those tags are not
> fixed by this documentation. If you change or
> lose `"seed"` in `manifest.json` after messages exist, every tag changes:
> manifest entries, locale JSON keys, generated Go/React/Vue constants, code
> references, and exported tables all stop matching, and `ain check` fails.
> A random seed cannot be reconstructed from the default, so keep the manifest
> safe.
>
> The built-in `ai18n` seed is stable and appropriate for most projects.
> Customize the seed only at `ain init --seed` or `--random-seed` **before
> adding messages**. Never hand-edit `"seed"` or message tags in
> `manifest.json`. If a seed must change later, treat it as a full migration:
> regenerate the manifest, re-key every locale file, regenerate all
> interfaces, update every code reference, export a fresh table, and validate
> everything together.

### Add additional locales

Add the additional languages you plan to support. Doing this before adding
many messages scaffolds every new message everywhere automatically:

```bash
ain new-locale zh-CN
ain new-locale ja-JP
ain new-locale fr-FR
```

Any other tag works the same way: `ko-KR`, `it-IT`, `de-DE`, `es-ES`, `pt-BR`,
`ar`, `he`, `zh-TW`, and so on. You can also skip `new-locale` and let
`ain add --translation <locale>=<text>` create the locale file automatically.

Before adding messages, edit the config file (default `.ai18n.json`, or an
auto-discovered YAML file) to add the generated interfaces you want under
`generate`. If you use a generic `go` target, set `go_output` to `"none"` so
the default `MessageKey` generator and the generic Go target do not write the
same file. For example, using the default layout:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "go", "package": "i18n", "output": "backend/i18n/messages_gen.go" },
    { "language": "python", "output": "app/i18n/messages.py" },
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "console/src/i18n/messages.ts" }
  ]
}
```

The same schema can be written as YAML with identical snake_case field names:

```yaml
schema_version: 1
source_locale: en-US
manifest: backend/i18n/manifest.json
locales: backend/i18n/locales
go_output: backend/i18n/messages_gen.go
go_source_dirs:
  - backend
  - cmd
  - pkg
generate:
  - language: react
    output: frontend/src/i18n/messages.ts
  - language: vue
    output: console/src/i18n/messages.ts
```

Optional configuration fields also let you adjust more input/output settings:
`table_output` sets the default `ain export` path when no path argument is
given (default `translations.csv`), `locations_db` sets the SQLite
variable-location index path (default `locations.sqlite` next to the manifest:
`backend/i18n/locations.sqlite` for the default layout, e.g.
`i18n/locations.sqlite` when the manifest is `i18n/manifest.json`; if you do
not commit it, point it at an ignored/untracked path and the `ain doctor` hint
is informational when you use `ain locations`—`ain doctor` does not parse
`.gitignore`: `Run ain update to build the optional SQLite location index for
ain locations, or keep locations_db on an ignored/untracked path if you do not
commit it (doctor does not parse .gitignore).`),
`watch_interval` sets the default `ain watch` polling interval (`100ms..24h`,
default `30s`), `key_max_length` bounds auto-derived semantic key slugs
(`8..64`, default 64; explicit `--key` values are never truncated),
`go_skip_dirs` adds directory base names skipped while scanning
Go sources (on top of the built-in skip list), `ignore` lists project-relative
paths or gitignore-like patterns excluded from Go source scanning (manifest
`locations`, SQLite index), `ain watch`, and `ain scan` (configured generated
output paths from `go_output` and `generate[].output` are skipped automatically
and never self-scan), and
`scan_dirs`/`scan_ignore` configure what `ain scan` reads and ignores
(`scan_ignore` is scanner-only; `scan_dirs` defaults to the project root),
`scan_allowlist` suppresses exact warning
texts, `scan_ignore_kinds` suppresses warning kinds (for example
`[go_error_text, go_http_error]` for advisory Go error strings or
`[js_language_ternary]`/`[js_language_map]`/`[js_language_branch]` for
intentional language-branch literals, locale/computed-key map values, or
switch/if/logical branch copy in JS/TS/JSX/TSX/MJS/CJS/Vue files; errors
cannot be suppressed by these two options),
and `scan_swift_multiline: true` opts into scanning Swift multiline/raw strings
as `swift_multiline_string`.
`frontend_source_dirs` enables frontend identifier/key checking; its built-in
skips are only test/build/vendor/output directory names plus dot dirs (so
application folders such as `web/src/rpc` and `web/src/db` are scanned),
`frontend_skip_dirs` adds directory base names (doctor warns when one hides
frontend source files), and generated `_pb.ts`/`.js` and
`*_connect.ts`/`.js`/`.mjs`/`.cjs` files are skipped; exclude generated trees
such as `web/src/grpc/gen/**` with `ignore` (shared by frontend scanning and
`ain scan`) or `scan_ignore` (`ain scan` only), which support trailing `/**`;
`generated_file_patterns` accepts base-name/root-relative `path.Match` globs
(`*` does not cross `/`). When web targets (or `swift` targets for Swift
files) are configured, static frontend references are validated against the
union of messages included by the relevant target filters; a visible message
excluded by every relevant target fails Check, while excluded dynamic-key
string literals neither violate nor mark messages used. Per-target
`language`, `output`, `package`, `namespace`, `class`, and (for `apple_strings`)
`locale_dirs` are configured in each `generate` entry. `generated_version` pins
the provenance header version; `ain doctor` omits its bump hint when the pinned
base semver matches the CLI release line (ignoring `-`/`+` suffixes such as
pseudo-versions or `+dirty`). `ain init --watch-interval 2s` writes
`watch_interval` at init time. `ain doctor` reports non-fatal `warnings` when
non-`apple_strings` target output directories are outside
`scan_dirs`/`frontend_source_dirs`/`go_source_dirs`, when `frontend_skip_dirs`
hides frontend sources, when a runtime codegen target includes `usage: resource`
messages (`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`;
resource/data targets `apple_strings`, `markdown`, `template`, `locale_json`,
`locale_json_keyed`, `namespace_manifest`, and `key_map` do not trigger it), when
unused messages exist with pruning guidance, when the manifest has
`removed_slots` tombstones and a pinned `generated_version` is older than
`1.2.0`, or when any message carries `identifier_slug` or the manifest uses
`schema_version: 3`, and a pinned `generated_version` is at or before `1.2.0`
(the published `1.2.0` predates schema 3; compatibility warnings require a
fully valid manifest header, and 1.2.0 dev pins warn conservatively). `apple_strings` targets are excluded from
`scan_dirs`/`frontend_source_dirs` coverage warnings (generated `.strings`
outputs are resources, not scan roots; freshness is checked by `ain check`, so
`macapp/Resources` does not need to be added there), and messages with
`usage: resource` or selected by configured `apple_strings` targets are
excluded from unused warnings.

A project `ignore` list looks like this (and any directory may add its own
`.ai18nignore` or `ai18nIgnore` file with the same pattern syntax):

```yaml
ignore:
  - frontend/src/generated/**
  - "*.pb.go"
  - "!keep.pb.go"
```

Patterns support `*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/`
(directories), trailing `/**` (subtrees), and `!` negation (last match wins).
Project patterns apply first, then ignore files from the project root down to
the file's directory; ignore files themselves are never scanned. As with git,
`!` cannot re-include a file beneath an ignored parent directory because
ignored directories are skipped. Configured generated output paths (`go_output`
and every `generate[].output`) are excluded automatically before these rules,
so an `ignore` entry such as `frontend/src/i18n/**` is optional and only needed
for broader ad-hoc generated trees not listed as targets. See
[Ignore rules](configuration.md#ignore-rules).

The YAML example keeps the default `MessageKey` file (`go_output`) and adds
React/Vue targets; the JSON example disables `go_output` because it uses a
generic `go` target writing `backend/i18n/messages_gen.go`.

### YAML configuration and auto-discovery

`ain init --source-locale en-US --config ai18n.yaml` (or `--config
.ai18n.yml`, or any `*.yaml`/`*.yml` path) writes the project configuration as
YAML instead of the default `.ai18n.json`; subsequent commands auto-discover
it without `--config`. If `init` finds an existing auto-discovered config, it
updates that config file in its existing format.

- **Auto-discovery order** (first existing file wins):
  `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`,
  `ai18n.json`.
- **Override:** `--config <path>` (relative to `--root`) bypasses discovery.
- **Format:** paths ending in `.yaml` or `.yml` are strict YAML; all others are
  strict JSON. Both reject unknown fields, so typos fail loudly.
- **Precedence:** `--config` flag > auto-discovered YAML/JSON config >
  built-in defaults.

If you used the custom `i18n/...` layout above, keep those `manifest` and
`locales` values in your config instead. After adding or changing `generate`
targets in the config, run `ain generate` once to create or refresh those
generated files. See the
[configuration reference](configuration.md) for every field, default, and
failure mode.

### Add the first messages

> Tutorial shortcut: these examples omit `--key` so the walkthrough shows
> auto-derived conforming `default.<source_slug>` keys (`default.hello_world`,
> `default.welcome_name`, `default.thank_you`) and source-slug variable names.
> For new projects, pass an explicit semantic hierarchical dotted key when
> useful (for example `--key common.hello_world`, `common.welcome_name`,
> `common.thank_you`; never bare `yes`).

```bash
ain add "Hello World" \
  --translation zh-CN="你好世界" \
  --translation ja-JP="こんにちは世界" \
  --translation fr-FR="Bonjour le monde"

ain add "Welcome, {name}" \
  --translation zh-CN="欢迎，{name}" \
  --translation ja-JP="ようこそ、{name}さん"

ain add "Thank you" \
  --translation zh-CN="谢谢" \
  --translation ja-JP="ありがとう" \
  --translation fr-FR="Merci"
```

Each `ain add` automatically:

1. assigns the next stable handyid PRP tag (4–12 characters in Basic mode;
   `DrFj` for the first message, `JF34` for the second, `JehP` for the third,
   under the default seed `ai18n`);
2. writes the manifest entry and primary-locale text (when `--key` is omitted,
   a deterministic conforming `default.<source_slug>` key is derived and
   written to the manifest; unkeyed existing messages are backfilled the same
   way on `add`/`update`/`convert`, and derived keys keep source-based variable
   slugs);
3. adds empty entries for every other existing locale file;
4. applies every `--translation <locale>=<text>` value, creating missing
   locale files if needed (the order of flags does not matter);
5. regenerates `backend/i18n/messages_gen.go` (if enabled) and every
   configured `generate` target;
6. prints the generated variable name.

`ain add` also writes the manifest and locale files. Locations stay empty
until `ain update` scans Go sources; `update` fills manifest `locations`,
incrementally refreshes the SQLite variable-location index
(`locations.sqlite` next to the manifest by default, e.g.
`backend/i18n/locations.sqlite` for the default layout: files whose size and nanosecond
mtime match `indexed_files` reuse stored rows without reading content;
otherwise SHA-256 keeps rows for metadata-only changes or re-parses
changed/new files; deleted files are removed), and regenerates the Go
`MessageKey` file and configured targets. Each index row stores the 1-based
line and the 0-based `[start_byte, end_byte)` offsets of the full
`i18n.VarName` selector or semantic-key string literal so agents can edit the
reference directly. `ain add`
does not sync the SQLite index, so run `ain update` before `ain
locations`. `ain watch` polls the metadata (path, size, nanosecond mtime) of
scanned Go sources and runs the same update when it changes; an edit that
preserves both size and nanosecond mtime is not observed until metadata
changes. Project `ignore` patterns and `.ai18nignore`/`ai18nIgnore` files
exclude paths from this scanning and the index.

`--translation` is repeatable. Passing the primary locale itself is an error;
the primary locale file always maps each tag to the canonical source text.
Any additional locale passed via `--translation` is auto-created, so this
works without a prior `new-locale`:

```bash
ain add "Payment failed" \
  --translation ko-KR="결제에 실패했습니다" \
  --translation it-IT="Pagamento non riuscito" \
  --translation de-DE="Zahlung fehlgeschlagen"
```

That block is illustrative; running it would add a fourth message and create
`ko-KR`, `it-IT`, and `de-DE` before the table workflow. In this tutorial we
add `ko-KR` and `it-IT` later so the table workflow can fill them.

Inspect the catalog:

```bash
cat .ai18n.json
cat backend/i18n/manifest.json
cat backend/i18n/locales/en-US.json
cat backend/i18n/locales/zh-CN.json
cat backend/i18n/locales/ja-JP.json
cat backend/i18n/locales/fr-FR.json
```

The manifest lists the three messages after these commands (locations start
empty and are filled by `ain update`):

```json
{
  "schema_version": 1,
  "seed": "ai18n",
  "source_locale": "en-US",
  "tag_prefix": "",
  "tag_length": 4,
  "messages": [
    {
      "tag": "DrFj",
      "source": "Hello World",
      "key": "default.hello_world",
      "locations": []
    },
    {
      "tag": "JF34",
      "source": "Welcome, {name}",
      "key": "default.welcome_name",
      "locations": []
    },
    {
      "tag": "JehP",
      "source": "Thank you",
      "key": "default.thank_you",
      "locations": []
    }
  ]
}
```

Each message entry stores its stable `tag`, canonical primary-language
`source`, reference `locations`, and optional metadata (`key`, `strings_key`,
`usage`, `context`, `description`, `namespace`, `scope`). Optional metadata
`usage: "resource"` marks a resource-only message (for example a
markdown/template/manual `.strings` key) that has no static code references:
it counts as used, is excluded from `unused`/`unused_tags`/`unused_keys` and
`ain doctor` unused warnings, and is protected from `ain remove --prune-unused`.
`ain doctor` also warns when a runtime codegen target (`go`, `go_runtime`,
`python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`),
`angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`,
`kotlin`/`kt`, `swift`, and built-in `go_output`) includes `usage: resource` messages; resource/data
targets (`apple_strings`, `markdown`, `template`, `locale_json`,
`locale_json_keyed`, `namespace_manifest`, `key_map`) do not trigger it. Keep
resource-only entries in a dedicated namespace (for example
`macapp_resources`) or filter runtime targets to exclude them.
The manifest header `schema_version` is `1` normally, `2` when `removed_slots`
tombstones are present, and `3` when any message carries `identifier_slug`;
without newer fields a manifest normalizes to lower versions on write
(`--compact` clears only `removed_slots`; schema drops only when no
`identifier_slug` remains, for example after removing those `default.*`
messages).
Validation accepts `1`, `2`, and `3`, so older-schema manifests that still
contain newer fields stay readable and upgrade on the next write; older
ai18n binaries reject schema versions they do not know with `unsupported
manifest header`.

`zh-CN` and `ja-JP` already have translations for every message; `fr-FR` is
missing the second message. Check what remains:

```bash
ain missing
```

Output is one line per untranslated cell in the form
`locale<TAB>tag<TAB>source` (a one-line count hint is printed to stderr):

```text
fr-FR	JF34	Welcome, {name}
```

Set one translation directly:

```bash
ain set fr-FR --source "Welcome, {name}" --text "Bienvenue, {name}"
ain missing
```

`--source` matches the canonical source text, so you never need to touch tags
or generated code. The locale file must already exist; create it with
`ain new-locale` first.

`ain add` can also read the source text from a file or stdin (examples only;
skip them if you are following the walkthrough state):

```bash
ain add --file messages/new-copy.txt --translation es-ES="Exportación completada"
printf 'Export completed\n' | ain add - --translation it-IT="Esportazione completata"
```

In an interactive terminal, `ain add --interactive` prompts for the source
message. A normal `ain add <source>` on a terminal with no `--translation`
flags then prompts for each missing translation of existing locales; press
Enter on a blank line to skip a translation and fill it later. Blank cells are
never treated as translations. In scripts, pass `--translation` flags and/or
`--no-prompt` (or pipe input / use `--json`) so no prompt is shown.

### Add more locales after messages exist

When a new locale file is created after messages exist, `new-locale` scaffolds
every tag with an empty string so `ain missing` and exported tables include
all rows:

```bash
ain new-locale ko-KR
ain new-locale it-IT
ain missing
```

```text
it-IT	JehP	Thank you
it-IT	DrFj	Hello World
it-IT	JF34	Welcome, {name}
ko-KR	JehP	Thank you
ko-KR	DrFj	Hello World
ko-KR	JF34	Welcome, {name}
```

You can fill those six cells with `ain set`, or export a table and fill them
all at once in the next part.

### Any primary locale works

The primary language is not required to be English, and no language is
special. A Japanese-first project:

```bash
ain init --source-locale ja-JP \
  --manifest i18n/manifest.json --locales i18n/locales --go-output none
ain new-locale en-US
ain add "こんにちは世界" \
  --translation en-US="Hello world" \
  --translation fr-FR="Bonjour le monde" \
  --translation zh-CN="你好世界"
ain new-locale it-IT
ain set it-IT --source "こんにちは世界" --text "Ciao mondo"
ain check
```

A Chinese-first project uses the same commands with
`ain init --source-locale zh-CN`. An Arabic-first project uses
`--source-locale ar`; RTL text is stored as ordinary UTF-8 JSON and the
frontend decides the document direction.

Format verbs (`%s`, `%d`, ...) and brace placeholders (`{name}`, `{count}`,
...) are both validated: every translation must keep the same count and order
as the canonical source (`fmt verb count/order mismatch` or `placeholder
count/order mismatch`). The only language-aware validation rules are generic
and keyed off declared locale codes: locales whose tag starts with `en` reject
CJK characters (including full-width punctuation), and an `en*` primary locale
rejects CJK in source messages. Every other locale is accepted as written.

The `<PRIMARY>` token in generated variable names comes from the built-in
common-language table in `internal/localeid` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`,
...). You can add or override tokens with an optional `locale_codes` map in
`manifest.json` (values are 1–16 ASCII letters/digits starting with a letter);
`ain check` validates it.

## Part 2 — Translate through a table (spreadsheet or AI agent)

### Export the complete table

```bash
ain export translations.csv
```

`ain export` writes a CSV table with `tag`, `variable`, `source`, and one
column per existing locale in sorted locale order. With the six locales from
Part 1, the table looks like this; the `it-IT` and `ko-KR` columns are blank
because those locales were just created:

```csv
tag,variable,source,en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
DrFj,EN_DrFj_hello_world,Hello World,Hello World,Bonjour le monde,,こんにちは世界,,你好世界
JF34,EN_JF34_welcome_name,"Welcome, {name}","Welcome, {name}","Bienvenue, {name}",,"ようこそ、{name}さん",,"欢迎，{name}"
JehP,EN_JehP_thank_you,Thank you,Thank you,Merci,,ありがとう,,谢谢
```

- `tag` and `source` identify the message. Do not change them.
- `variable` is informational; it is ignored on import.
- Every existing locale has one column. To add a locale column, run
  `ain new-locale es-ES` first and export again. Unknown columns in an
  imported table are ignored and reported (`ignored_columns=...`).
- Unicode, commas, quotes and newlines are standard CSV fields. `.tsv` files
  are tab-separated; all other paths are CSV. UTF-8 with or without BOM is
  supported.

### Edit the table

Fill missing cells and fix existing translations in a spreadsheet, or let an
AI/agent edit the table. A reliable prompt for an agent:

```text
You are repairing translations in this CSV table.

Rules:
1. Keep the header, tag, variable and source columns unchanged, and keep every
   row in the same order.
2. Translate or correct only the locale columns requested: it-IT and ko-KR.
3. Never change the number, order or spelling of format verbs such as %s, %d,
   %0.2f, %v, or brace placeholders such as {name}.
4. Do not translate product names, codes or quoted identifiers.
5. Copy the source meaning accurately and consistently with the other rows.
6. If unsure about a cell, leave it blank; blank cells are skipped on import.
7. Return a complete UTF-8 CSV with the same header and row count, and nothing
   else.
```

The completed table should look like this:

```csv
tag,variable,source,en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
DrFj,EN_DrFj_hello_world,Hello World,Hello World,Bonjour le monde,Ciao mondo,こんにちは世界,안녕하세요 세계,你好世界
JF34,EN_JF34_welcome_name,"Welcome, {name}","Welcome, {name}","Bienvenue, {name}","Benvenuto, {name}","ようこそ、{name}さん","환영합니다, {name}님","欢迎，{name}"
JehP,EN_JehP_thank_you,Thank you,Thank you,Merci,Grazie,ありがとう,감사합니다,谢谢
```

Review the agent output, then import and validate:

```bash
ain import translations.csv
ain check
```

The import command prints a summary such as:

```text
ai18n: imported table translations.csv rows=3 changed=6 locales=en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
```

Import is atomic for validation failures: unknown tags, duplicate tags, a
changed `source` cell, invalid translations, format-verb mismatches, or
placeholder count/order mismatches fail without writing any locale file. Blank
cells are skipped and never erase existing translations. Only cells that
differ are written. A whitespace-only cell is treated as blank and skipped,
not as an error.

### TSV workflow

Save the table as `.tsv` (tab-separated) when values contain many commas, or
when the spreadsheet exports TSV:

```bash
ain export translations.tsv
ain import translations.tsv
```

Export writing `.tsv` uses tab separators; existing `.tsv` files import as
tab-separated.

### Direct translation workflow

For a single missing item, `ain set` is faster:

```bash
ain missing
ain set ko-KR --source "Welcome, {name}" --text "환영합니다, {name}님"
ain check
```

## Part 3 — Generate interfaces for common stacks

Target-level `message_namespace`, `message_scope`, `message_keys` (comma-separated string or non-empty YAML/JSON list; an explicit `[]` is rejected with `message_keys must not be an empty list`), and `message_keys_file` (one or more comma-separated patterns per line, blank/`#` lines ignored; mutually exclusive with `message_keys`) let each generated interface include only the messages it needs; one-off `ain generate` exposes the same filters as `--message-namespace`, `--message-scope`, `--message-keys`, and `--message-keys-file`. A filtered target that selects zero messages fails with `target <lang> (<output>) filter selected 0 messages` plus migration guidance (`allow_empty: true` / `--allow-empty` is only a temporary escape hatch). If a message namespace/scope/key change emptied a target, migrate in two steps: `ain add --batch-file moves.json --no-generate` (batch items select existing messages by `tag`/`unid`, or by `key` with matching `source`/`context`; `--no-generate` skips codegen targets while still updating the manifest, locales, and Go output), update the target's `message_namespace`/`message_scope`/`message_keys`, then run `ain update`. A one-step batch fails because the old target filter matches zero messages and the empty-target guard rejects it atomically. `go_output` has the same guard via `go_output_scope`/`go_output_namespace`; if `go_output` is affected, disable it with `go_output: none` before the metadata batch or update its filter first, because `--no-generate` still refreshes Go output and `go_output` has no `allow_empty` bypass. Stale frontend `EN_<old-tag>_<slug>` identifiers likewise report a sorted candidate hint `(did you mean EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use the new tag)` when a manifest message matches the locale-code prefix and slug (up to three candidates shown, then `...`; multiple use `(did you mean one of A, B, C, ...? the catalog seed changed; generated variable names use the new tag)`).

Generation rules are the same for every target: constants hold the stable tag
(for example `"DrFj"`), and runtime code resolves that tag in the active
locale JSON, falling back to the primary locale. This keeps code independent
from translated text while retaining compile-time-checked references.

Generated identifiers follow `<PRIMARY>_<UNID>_<slug>` (lowercase slug for every target). The primary locale
code comes from `Manifest.LocaleIdentifierCode`: an optional `manifest.json`
`locale_codes` override (exact locale first, then language subtag), then the
built-in table in `internal/localeid` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`,
`ko`→`KR`, `fr`→`FR`, `it`→`IT`, ...; unknown subtags uppercase as-is; empty →
`XX`). All targets, including Go `MessageKey` variables and constant-style modules
(Rust/PHP/Java/C#/Ruby/Kotlin/Swift), use lowercase slug words
(`EN_DrFj_hello_world`). Up to 8 source words (or semantic key
segments) are lowercased and joined by `_` (64 runes max, fallback `message`;
`Welcome, {name}` becomes `welcome_name`).

Original scripts are kept when the target compiler accepts Unicode identifiers.
Every currently supported target accepts Unicode identifiers, so source words
are kept as written on all of them: `CN_eH3P_美好的一天` (Go),
`JP_5yjP_こんにちは` (Python/JS/TS/React/Vue/Angular), and the same
lowercase-slug form in constant-style modules such as `RU_rjjj_привет`
(Rust/PHP/Java/C#/Ruby/Kotlin/Swift). The implementation
also has a fallback for a target that cannot accept the original characters:
words are then automatically romanized/pinyinized via Unidecode
(`github.com/mozillazg/go-unidecode`), for example `美好的一天` →
`mei_hao_de_yi_tian` (a fallback identifier would be
`CN_eH3P_mei_hao_de_yi_tian`), `こんにちは` → `konnichiha`, `Привет` →
`privet`, and `Paiement échoué` → `paiement_echoue`. No supported target
currently triggers that fallback. IDE hover and go-to-definition show the
readable source comment either way; generated comments also include a
`Translations: en-US="..."; zh-CN="...".` list with the primary source and all
locale translations (locale order: primary, `locale_order`, then sorted), so
hover over a generated variable shows every language. Generated catalog outputs
use deterministic shuffled order (SHA-256 of the stable tag) rather than
source-text or lexicographic order, identical across locales; `manifest.json`
slot order and `messages_gen.go` variable order stay manifest order.

Supported languages: `go`, `python`, `javascript` (alias `js`), `typescript`
(alias `ts`), `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp` (aliases `cs`,
`c#`), `ruby` (alias `rb`), `kotlin` (alias `kt`), and `swift`. Add entries under
`generate` in the config (`.ai18n.json` or auto-discovered YAML) and run
`ain generate` (or let `ain add`/`ain update` refresh them).

### Go + Gin / net/http: `MessageKey` mode

This project uses the default `go_output` file. In `.ai18n.json`:

```json
{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts" },
    { "language": "vue", "output": "console/src/i18n/messages.ts" }
  ]
}
```

Generated `backend/i18n/messages_gen.go`:

```go
// Code generated by ai18n. DO NOT EDIT.
// ai18n schema=1 seed=ai18n version=<version>

package i18n

// Generated message keys (source text + stable variable-length tag suffix).
var (
	// EN_DrFj_hello_world is "Hello World" (DrFj) [key=default.hello_world]. Translations: en-US="Hello World"; fr-FR="Bonjour le monde"; ja-JP="こんにちは世界"; zh-CN="你好世界".
	EN_DrFj_hello_world = MessageKey{source: "Hello World", tag: "DrFj"}

	// EN_JF34_welcome_name is "Welcome, {name}" (JF34) [key=default.welcome_name]. Translations: en-US="Welcome, {name}"; fr-FR=""; ja-JP="ようこそ、{name}さん"; zh-CN="欢迎，{name}".
	EN_JF34_welcome_name = MessageKey{source: "Welcome, {name}", tag: "JF34"}

	// EN_JehP_thank_you is "Thank you" (JehP) [key=default.thank_you]. Translations: en-US="Thank you"; fr-FR="Merci"; ja-JP="ありがとう"; zh-CN="谢谢".
	EN_JehP_thank_you = MessageKey{source: "Thank you", tag: "JehP"}
)

// Semantic message keys (key -> generated MessageKey variable).
var MessageKeys = map[string]MessageKey{
	"default.hello_world": EN_DrFj_hello_world,
	"default.welcome_name":           EN_JF34_welcome_name,
}
```

Real generated files also carry the conditional minimal `MessageKey` type when
no other file in the package declares it, and long declarations wrap across
lines; the listing above is abbreviated.

`messages_gen.go` includes a minimal
`type MessageKey struct { source string; tag string }` automatically when no
`go_runtime` target generates the same package directory/package and no other
non-test `.go` file there (a handwritten runtime or an already-generated
runtime file such as `runtime_gen.go`) already declares `MessageKey` (the
runtime below defines it, so the generated fallback type is omitted and the
package compiles without duplicates). Pairing `go_output` with a
`go_runtime` target is recommended for the helper functions. If a tag/seed
change renames generated variables, `ain check`/`ain update` still fail closed
on stale `EN_<old-tag>_...` references but append a `(did you mean
EN_<new-tag>_<slug>? the catalog seed changed; generated variable names use
the new tag)` candidate hint when a manifest message shares the same
locale-code prefix and slug (sorted candidates when several match; up to three
shown, then `...`).

Runtime glue in `backend/i18n/i18n.go` (same package; embeds the manifest and
locale JSON files next to it):

```go
package i18n

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"
)

//go:embed manifest.json locales/*.json
var catalogFS embed.FS

// MessageKey identifies a generated catalog message. Values come only from
// generated EN_<UNID>_<slug> variables, so a raw or renamed string fails to compile.
type MessageKey struct {
	source string
	tag    string
}

// M returns the stable tag for a generated key (duplicate-source safe).
func M(key MessageKey) string { return key.tag }

// Text returns the primary-language canonical source text for a generated key.
func Text(key MessageKey) string { return key.source }

// Source is an alias for Text.
func Source(key MessageKey) string { return key.source }

type manifest struct {
	SourceLocale string `json:"source_locale"`
	Messages     []struct {
		Tag    string `json:"tag"`
		Source string `json:"source"`
	} `json:"messages"`
}

var (
	catalogs     = map[string]map[string]string{}
	tagBySource  = map[string]string{}
	knownTags    = map[string]bool{}
	sourceLocale string
)

func init() {
	raw, err := catalogFS.ReadFile("manifest.json")
	if err != nil {
		panic(err)
	}
	var doc manifest
	if err := json.Unmarshal(raw, &doc); err != nil {
		panic(err)
	}
	sourceLocale = doc.SourceLocale
	for _, msg := range doc.Messages {
		tagBySource[msg.Source] = msg.Tag
		knownTags[msg.Tag] = true
	}
	entries, err := catalogFS.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		locale := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		raw, err := catalogFS.ReadFile("locales/" + entry.Name())
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			panic(err)
		}
		catalogs[locale] = messages
	}
}

// Normalize maps an Accept-Language header or locale name to a configured
// locale, falling back to the primary locale.
func Normalize(locale string) string {
	for _, part := range strings.Split(locale, ",") {
		candidate := strings.ToLower(strings.TrimSpace(strings.Split(part, ";")[0]))
		candidate = strings.ReplaceAll(candidate, "_", "-")
		for name := range catalogs {
			if strings.ToLower(name) == candidate {
				return name
			}
		}
		if len(candidate) >= 2 {
			base := candidate[:2]
			for name := range catalogs {
				if strings.HasPrefix(strings.ToLower(name), base+"-") {
					return name
				}
			}
		}
	}
	return sourceLocale
}

// Translate localizes a stable tag produced by M (or an exact source text).
func Translate(locale, value string) string {
	if value == "" {
		return value
	}
	tag := value
	if !knownTags[value] {
		var ok bool
		tag, ok = tagBySource[value]
		if !ok {
			return value // runtime-assembled string, not a catalog message
		}
	}
	if out := catalogs[Normalize(locale)][tag]; out != "" {
		return out
	}
	if out := catalogs[sourceLocale][tag]; out != "" {
		return out
	}
	return value
}

// Catalog returns the tag -> translation map for a locale. React and Vue
// consume the same maps.
func Catalog(locale string) map[string]string {
	return catalogs[Normalize(locale)]
}
```

Gin handlers, including serving locale JSON to React/Vue/Angular:

```go
package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"example.com/catalog-demo/backend/i18n"
)

func main() {
	r := gin.Default()

	// React and Vue fetch the same tag -> text maps the Go backend uses.
	r.GET("/api/i18n/:locale", func(c *gin.Context) {
		c.JSON(http.StatusOK, i18n.Catalog(c.Param("locale")))
	})

	r.GET("/hello", func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		c.JSON(http.StatusOK, gin.H{
			"message": i18n.Translate(lang, i18n.M(i18n.EN_DrFj_hello_world)),
		})
	})

	_ = r.Run()
}

func greet(lang, name string) string {
	text := i18n.Translate(lang, i18n.M(i18n.EN_JF34_welcome_name))
	return strings.ReplaceAll(text, "{name}", name)
}
```

Standard-library `net/http` server on Go 1.27+:

```go
package main

import (
	"encoding/json"
	"net/http"

	"example.com/catalog-demo/backend/i18n"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/i18n/{locale}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(i18n.Catalog(r.PathValue("locale")))
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": i18n.Translate(
				r.Header.Get("Accept-Language"),
				i18n.M(i18n.EN_DrFj_hello_world),
			),
		})
	})

	_ = http.ListenAndServe(":8080", mux)
}
```

`M(key)` returns the stable tag (used for lookup), while `Text(key)` and its
alias `Source(key)` return the canonical source text; older call sites that
expected source text from `i18n.M(...)` should switch to `Text`/`Source`, and
localized output uses `Translate`/`TranslateMessage`/`TKey`. `Translate` itself
remains exact-match only; build custom pattern/fragment label helpers over the
documented `Messages()`/`Catalog` extension hooks. With a generated
`go_runtime` target, the same `M`/`Text`/`Source` helpers are exported and
`go_output` omits its fallback `MessageKey` type when `go_runtime` (or a
handwritten runtime) defines it.

`ain check` scans `go_source_dirs` (default `backend` and `cmd`) and rejects
raw calls such as `i18n.M("Hello World")` in files that import a
package whose import path is `i18n` or ends in `/i18n`. Always reference the
generated variable. After adding Go references, run `ain update` so manifest
`locations` and the SQLite index reflect the new positions before `ain
check`; the index row carries the 1-based line and 0-based `start_byte`/
`end_byte` offsets of the `i18n.VarName` selector or semantic-key literal. During active editing, run
`ain watch` (or `ain watch --interval 2s`) to poll source metadata and
refresh incrementally when it changes, or `ain watch --once` for a single
update. Files matching `ignore` or `.ai18nignore`/`ai18nIgnore` rules are not
scanned or indexed; configured generated output paths (`go_output` and every
`generate[].output`) are excluded automatically even inside source directories
(use `ignore`, for example `frontend/src/i18n/**`, only for extra ad-hoc
generated trees).

If you prefer constants that hold the tag instead of `MessageKey` variables,
set `"go_output": "none"` and configure a generic Go target:

```json
{ "language": "go", "package": "i18n", "output": "backend/i18n/messages_gen.go" }
```

Generated `backend/i18n/messages_gen.go` then contains (messages use
deterministic shuffled tag order, not source-text order):

```go
// Code generated by ai18n for go. DO NOT EDIT.

package i18n

// EN_JehP_thank_you is "Thank you" (JehP) [key=default.thank_you]. Translations: en-US="Thank you"; fr-FR="Merci"; ja-JP="ありがとう"; zh-CN="谢谢".
const EN_JehP_thank_you = "JehP"

// EN_JF34_welcome_name is "Welcome, {name}" (JF34) [key=default.welcome_name]. Translations: en-US="Welcome, {name}"; fr-FR=""; ja-JP="ようこそ、{name}さん"; zh-CN="欢迎，{name}".
const EN_JF34_welcome_name = "JF34"

// EN_DrFj_hello_world is "Hello World" (DrFj) [key=default.hello_world]. Translations: en-US="Hello World"; fr-FR="Bonjour le monde"; ja-JP="こんにちは世界"; zh-CN="你好世界".
const EN_DrFj_hello_world = "DrFj"
```

Look up the constant value (`"DrFj"`) directly in the locale map for the
active locale, falling back to the primary locale. Both modes produce a Go
file that `ain check` verifies is fresh; choose one per project.

### React

Config target:

```json
{ "language": "react", "output": "frontend/src/i18n/messages.ts" }
```

The generated TypeScript module contains all message constants plus
`I18nProvider`, `useI18n`, and `LocaleCatalogs`. `useI18n().t(tag, params?)`
looks up the tag in the active locale, falls back to the provided fallback
locale (default: the catalog's primary locale), and interpolates `{name}`
placeholders.

```tsx
// frontend/src/App.tsx
import {
  I18nProvider,
  useI18n,
  EN_DrFj_hello_world,
  EN_JF34_welcome_name,
  EN_JehP_thank_you,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import frFR from "../../backend/i18n/locales/fr-FR.json";
import itIT from "../../backend/i18n/locales/it-IT.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = {
  "en-US": enUS,
  "fr-FR": frFR,
  "it-IT": itIT,
  "ja-JP": jaJP,
  "ko-KR": koKR,
  "zh-CN": zhCN,
};

function Summary({ name, showThanks }: { name: string; showThanks: boolean }) {
  const { t } = useI18n();
  return (
    <section>
      <h1>{t(EN_DrFj_hello_world)}</h1>
      <p>{t(EN_JF34_welcome_name, { name })}</p>
      {showThanks && <strong>{t(EN_JehP_thank_you)}</strong>}
    </section>
  );
}

export function App({ locale }: { locale: string }) {
  return (
    <I18nProvider locale={locale} catalogs={catalogs} fallbackLocale="en-US">
      <Summary name="Alice" showThanks />
    </I18nProvider>
  );
}
```

Requires `react` in the project (and TypeScript `resolveJsonModule` if
importing JSON directly, or a bundler that supports JSON imports). If the
frontend does not share a filesystem with `backend/i18n/locales`, fetch the
locale maps from the Go backend (`GET /api/i18n/{locale}`), which serves the
same JSON. For RTL locales such as `ar`, set `document.documentElement.dir`
from the active locale in your app shell.

### Vue

Config target:

```json
{ "language": "vue", "output": "frontend/src/i18n/messages.ts" }
```

The generated module contains constants plus `createI18n`, `provideI18n`,
`useI18n`, and `I18nInjectionKey`. The generated context is a plain object, so
when the locale changes reactively, recreate it by re-keying the provider
component (or wrap it in your own ref/computed layer).

```vue
<!-- frontend/src/AdminI18nProvider.vue -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import frFR from "../../backend/i18n/locales/fr-FR.json";
import itIT from "../../backend/i18n/locales/it-IT.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const props = defineProps<{ locale: string }>();
const catalogs = {
  "en-US": enUS,
  "fr-FR": frFR,
  "it-IT": itIT,
  "ja-JP": jaJP,
  "ko-KR": koKR,
  "zh-CN": zhCN,
};
provideI18n(createI18n(props.locale, catalogs, "en-US"));
</script>

<template>
  <slot />
</template>
```

```vue
<!-- frontend/src/App.vue -->
<script setup lang="ts">
import AdminI18nProvider from "./AdminI18nProvider.vue";
import Summary from "./Summary.vue";

defineProps<{ locale: string }>();
</script>

<template>
  <AdminI18nProvider :key="locale" :locale="locale">
    <Summary name="Alice" />
  </AdminI18nProvider>
</template>
```

```vue
<!-- frontend/src/Summary.vue -->
<script setup lang="ts">
import {
  useI18n,
  EN_DrFj_hello_world,
  EN_JF34_welcome_name,
  EN_JehP_thank_you,
} from "./i18n/messages";

defineProps<{ name: string }>();
const { t } = useI18n();
</script>

<template>
  <section>
    <h1>{{ t(EN_DrFj_hello_world) }}</h1>
    <p>{{ t(EN_JF34_welcome_name, { name }) }}</p>
    <strong>{{ t(EN_JehP_thank_you) }}</strong>
  </section>
</template>
```

Changing `locale` re-renders the provider with the new `:key`, which recreates
the context and re-runs `provideI18n` for all descendant components.

For reactive switching use `createReactiveI18n`/`provideReactiveI18n`/
`useReactiveI18n`. For tests or standalone mounts without a parent provider,
`setGlobalI18n(i18n)` registers a global fallback (`clearGlobalI18n()` removes
it) and `app.use(createI18nPlugin(i18n))` provides the injection key(s)
(reactive contexts provide reactive plus derived plain; plain contexts provide
plain) plus `$t`/`$i18n`; `useI18n`/`useReactiveI18n`/`I18nT` prefer injected
contexts (reactive, then plain), then the global fallback, otherwise throw
`ai18n: provideI18n() must be called in a parent component...`.
`createVueI18nCompat(i18n).global.getLocaleMessage(locale)` returns a flat
tag/key map (not vue-i18n nested objects); switch nested traversals to
`t("...")`/flat lookups. For semantic-key apps that do not import constants,
prefer `vue_runtime` + `key_map` + per-namespace `locale_json`/`locale_json_keyed`
(no `vue` constants target) to avoid duplicating `messageKeys`; use `vue`
targets when call sites use generated constants.

### Angular

Config target:

```json
{ "language": "angular", "output": "frontend/src/i18n/messages.ts" }
```

The generated TypeScript module contains all message constants plus
`LocaleCatalogs` and an `@Injectable({ providedIn: "root" })` `I18nService`
with `configure(locale, catalogs, fallbackLocale?)` and `t(key, params?)`.
Fallback and `{name}` interpolation match the React/Vue helpers; install
`@angular/core`.

```ts
// frontend/src/app.component.ts
import { Component } from "@angular/core";
import {
  I18nService,
  EN_DrFj_hello_world,
  EN_JF34_welcome_name,
  EN_JehP_thank_you,
} from "./i18n/messages";
import enUS from "../../backend/i18n/locales/en-US.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const catalogs = { "en-US": enUS, "zh-CN": zhCN };

@Component({
  selector: "app-summary",
  template: `
    <section>
      <h1>{{ hello() }}</h1>
      <p>{{ welcome() }}</p>
      <strong *ngIf="showThanks">{{ thanksText() }}</strong>
    </section>
  `,
})
export class SummaryComponent {
  showThanks = true;
  constructor(private readonly i18n: I18nService) {
    this.i18n.configure("en-US", catalogs, "en-US");
  }
  hello() { return this.i18n.t(EN_DrFj_hello_world); }
  welcome() { return this.i18n.t(EN_JF34_welcome_name, { name: "Alice" }); }
  thanksText() { return this.i18n.t(EN_JehP_thank_you); }
}
```

Call `configure` again when the active locale or catalogs change (or wire it
to your own Angular signal/state service); `I18nService` is a plain root
service whose `t` method reads the current `locale`, `catalogs`, and
`fallbackLocale`. The runnable reference is
[`examples/angular/`](../examples/angular/README.md).

### Python + Flask

Config target:

```json
{ "language": "python", "output": "app/i18n/messages.py" }
```

Generated module with `EN_DrFj_hello_world = "DrFj"`. Runtime
loader `app/i18n/runtime.py`:

```python
import json
from pathlib import Path

PRIMARY_LOCALE = "en-US"
# app/i18n/runtime.py -> project root is two levels up.
LOCALES_DIR = Path(__file__).resolve().parents[2] / "backend" / "i18n" / "locales"

_CATALOG = {
    path.stem: json.loads(path.read_text(encoding="utf-8"))
    for path in LOCALES_DIR.glob("*.json")
}


def normalize(locale: str | None) -> str:
    if locale in _CATALOG:
        return locale
    if locale:
        base = locale.replace("_", "-").split("-", 1)[0].lower()
        for name in _CATALOG:
            if name.lower().split("-", 1)[0] == base:
                return name
    return PRIMARY_LOCALE


def translate(locale: str | None, tag: str) -> str:
    return _CATALOG.get(normalize(locale), {}).get(tag) or _CATALOG[PRIMARY_LOCALE].get(tag, tag)
```

Flask route:

```python
from flask import Flask, jsonify, request

from app.i18n import messages
from app.i18n.runtime import translate

app = Flask(__name__)


@app.get("/summary")
def summary():
    locale = request.accept_languages.best_match(["en-US", "fr-FR", "it-IT", "ja-JP", "ko-KR", "zh-CN"])
    return jsonify(message=translate(locale, messages.EN_DrFj_hello_world))
```

For placeholders in Python, keep them as `{name}` and format with
`text.format(name=user_name)` only after translation; `ain check` validates
both format verbs (`%s`, `%d`, ...) and `{name}` placeholders for count and
order in every locale.

### Node.js / Express (JavaScript or TypeScript)

Config target:

```json
{ "language": "typescript", "output": "src/i18n/messages.ts" }
```

Runtime `src/i18n/runtime.ts`:

```ts
import fs from "node:fs";
import path from "node:path";

const primaryLocale = "en-US";
const localesDir = path.resolve(process.cwd(), "backend", "i18n", "locales");
const catalog: Record<string, Record<string, string>> = {};
for (const file of fs.readdirSync(localesDir)) {
  if (!file.endsWith(".json")) continue;
  catalog[file.slice(0, -5)] = JSON.parse(fs.readFileSync(path.join(localesDir, file), "utf8"));
}

export function translate(locale: string | undefined, tag: string): string {
  const value = catalog[locale || ""]?.[tag] ?? catalog[primaryLocale]?.[tag];
  return value || tag;
}
```

Express handler (`src/server.ts`):

```ts
import express from "express";
import { EN_DrFj_hello_world } from "./i18n/messages";
import { translate } from "./i18n/runtime";

const app = express();
app.get("/summary", (req, res) => {
  const locale = String(req.acceptsLanguages("en-US", "fr-FR", "it-IT", "ja-JP", "ko-KR", "zh-CN") || "en-US");
  res.json({ message: translate(locale, EN_DrFj_hello_world) });
});
```

### Rust

Config target `{ "language": "rust", "output": "src/i18n/messages.rs" }`
generates constants such as
`pub const EN_DrFj_hello_world: &str = "DrFj";`. Load the locale
JSON into `HashMap<String, HashMap<String, String>>` (for example with
`serde_json`) and look up the constant value as the tag, falling back to the
primary locale from the manifest.

### PHP

Config target:

```json
{
  "language": "php",
  "output": "app/I18n/Messages.php",
  "namespace": "App\\I18n",
  "class": "Messages"
}
```

Generated class `App\I18n\Messages` exposes
`Messages::EN_DrFj_hello_world` (`<PRIMARY>_<UNID>_<slug>`). Load the locale JSON with
`json_decode(..., true)` and use the constant value as the tag, falling back to
the primary locale.

### Java

Config target:

```json
{
  "language": "java",
  "output": "src/main/java/com/example/i18n/Messages.java",
  "package": "com.example.i18n",
  "class": "Messages"
}
```

Generated final class exposes `Messages.EN_DrFj_hello_world`.
Load locale JSON with your JSON library and resolve the constant value as the
tag, falling back to the primary locale.

### C# (`csharp`, aliases `cs`, `c#`)

Config target:

```json
{
  "language": "csharp",
  "output": "src/I18n/Messages.cs",
  "namespace": "App.I18n",
  "class": "Messages"
}
```

Generated `Messages.cs`:

```csharp
// <auto-generated>
// Code generated by ai18n for csharp. DO NOT EDIT.
// </auto-generated>

namespace App.I18n
{
    public static class Messages
    {
        // Thank you
        public const string EN_JehP_thank_you = "JehP";

        // Welcome, {name}
        public const string EN_JF34_welcome_name = "JF34";

        // Hello World
        public const string EN_DrFj_hello_world = "DrFj";

    }
}
```

`namespace` and `class` are optional (`Messages` is the default class name).
Load locale JSON with `System.Text.Json` and look up the constant value
(`"DrFj"`) in the active locale map, falling back to the primary locale.

### Ruby (`ruby`, alias `rb`)

Config target:

```json
{ "language": "ruby", "output": "lib/i18n/messages.rb" }
```

Generated `messages.rb`:

```ruby
# Code generated by ai18n for ruby. DO NOT EDIT.

# Thank you
EN_JehP_thank_you = "JehP"

# Welcome, {name}
EN_JF34_welcome_name = "JF34"

# Hello World
EN_DrFj_hello_world = "DrFj"

```

Load locale JSON with `JSON.parse(File.read(...))` and use
`EN_DrFj_hello_world` (the tag `"DrFj"`) as the key in the
active locale hash, falling back to the primary locale.

### Kotlin (`kotlin`, alias `kt`)

Config target:

```json
{
  "language": "kotlin",
  "output": "src/main/kotlin/com/example/i18n/Messages.kt",
  "package": "com.example.i18n",
  "class": "Messages"
}
```

Generated `Messages.kt`:

```kotlin
package com.example.i18n

// Code generated by ai18n for kotlin. DO NOT EDIT.

object Messages {
    // Thank you
    const val EN_JehP_thank_you = "JehP"

    // Welcome, {name}
    const val EN_JF34_welcome_name = "JF34"

    // Hello World
    const val EN_DrFj_hello_world = "DrFj"

}
```

`package` and `class` are optional (`Messages` is the default object name).
Parse locale JSON and look up `Messages.EN_DrFj_hello_world` (the
tag value) in the active locale map, falling back to the primary locale.

### Swift (`swift`)

Config target (filter to native messages so web-only copy is not embedded):

```yaml
generate:
  - language: swift
    output: macapp/Sources/PersonalGarmin/I18n.swift
    class: Messages
    message_namespace: "macapp,common"
    message_scope: shared
```

Filters combine with AND and must match the manifest: if messages are still
`frontend`-scoped or use other namespaces, select the native subset with
`message_namespace` / `message_keys` (or omit `message_scope`) or migrate those
messages to `shared` first; otherwise the Swift target emits no messages and
fails with the zero-filter migration hint. Keep resource-only InfoPlist entries
in a dedicated namespace (for example `macapp_resources`) with `usage: resource`
so the Swift runtime target's namespace filter excludes them; `ain doctor`
warns when a runtime target includes `usage=resource` messages (`generate
target <lang> (<output>) includes N usage=resource message(s) (<tags>);
resource-only messages usually belong in resource targets such as
apple_strings — use a dedicated namespace or
message_namespace/message_scope/message_keys filters to keep them out of
runtime output`), while resource/data targets (`apple_strings`, `markdown`,
`template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`,
`key_map`) do not trigger that warning. Move messages to the namespace in two
steps (`ain add --batch-file moves.json --no-generate`, update target filters,
then `ain update`); `allow_empty: true` is only a temporary escape hatch.

Generated `I18n.swift` contains a `Messages` enum of `public static let`
tag constants plus a Foundation-only `I18n` runtime with the manifest and
locale catalogs embedded as JSON. Constant names use `<PRIMARY>_<tag>_<slug>`
where the prefix derives from the catalog source locale: a `zh-CN` source
catalog yields `CN_...` (for example `Messages.CN_JehP_thank_you`), while
`en-US` yields `EN_...`; `manifest.locale_codes` can override the prefix.

```swift
import Foundation

public enum Messages {
    // 谢谢. Translations: zh-CN="谢谢"; en-US="Thank you".
    public static let CN_JehP_thank_you = "JehP"
}

public enum I18n {
    public static let sourceLocale: String = "zh-CN"
    public static let locales: [String] = ["zh-CN", "en-US"]
    public static func t(_ key: String, _ params: [String: Any] = [:]) -> String
    // ... setLocale, locale, resetLocale, translate, interpolate, catalog ...
}
```

Use it in AppKit/SwiftUI: `I18n.t(Messages.CN_JehP_thank_you)` or
`I18n.t("welcome", ["name": "小明"])`. For an app with its own saved language
setting, map the preference to full tags (`zh` → `zh-CN`, `en` → `en-US`) and
call `I18n.setLocale(...)` before building windows/menus; when the user
switches language, call `I18n.setLocale(...)` (and/or observe
`I18n.didChangeNotification`) and re-apply every AppKit title, label, menu,
alert, and running-modal string — AppKit controls do not auto-refresh.
The `class` option renames the constants enum (`Messages` default; `I18n` is
reserved for the runtime). `ain scan` flags hardcoded Swift copy, including
NSError localized keys, LocalizedError/helper error text, ternary UI property
branches, top-level String helper arguments/returns, and interpolated strings
(see `docs/integration.md#swift--macos-apps-appkit-and-swiftui`);
multiline `"""..."""` and raw `#"..."#` strings are skipped by default and
reported as `swift_multiline_string` when `scan_swift_multiline: true`. The
generated Swift runtime covers Swift code literals only; generate
`Localizable.strings`/`InfoPlist.strings` with the built-in `apple_strings`
target (see `docs/codegen.md#apple-strings-apple_strings`), and declare
matching `Info.plist` keys/localizations for `InfoPlist.strings`.
Directory output writes Apple-standard locale directories by default
(`en-US` → `en.lproj`, `zh-CN` → `zh-Hans.lproj`, `zh-TW` → `zh-Hant.lproj`,
`ja-JP` → `ja.lproj`, ...); patterns may use `{locale}` (raw tag) or
`{locale_dir}` (mapped alias), and target config `locale_dirs` overrides
aliases so colliding locales (for example `en-US`/`en-GB`) get distinct paths.
Store Info.plist keys in per-message `strings_key` metadata (`ain add
--strings-key CFBundleDisplayName`, batch JSON `strings_key`, or `ain
edit-source --strings-key ...`); `.strings` keys prefer `strings_key` → semantic
`key` → `tag`, while `message_keys` filters still match semantic keys/tags.
Messages selected by configured `apple_strings` targets automatically count
as used and are excluded from `unused`/`unused_tags`/`unused_keys`,
`ain doctor` unused warnings, and `ain remove --prune-unused`, because
generated `.strings` resources have no static code references—InfoPlist
strings do not need fake Swift references. For other resource-only entries
set `usage: resource` (`ain add --usage resource` or `ain edit-source
--usage resource`; empty clears) so they are treated as used and protected
from pruning. `ain doctor` excludes `apple_strings` targets from
`scan_dirs`/`frontend_source_dirs` coverage warnings, so `macapp/Resources`
does not need to be added there; freshness is still checked by `ain check`.
Keep resource-only entries in a dedicated namespace filtered out of runtime
targets (or filter them out of Swift/Vue/Go targets), otherwise `doctor` warns
that a runtime codegen target includes `usage=resource` messages.
See `docs/codegen.md#swift-swift` for the full API.

### One-off generation

Use `ain generate` with `--language` and `--out` to generate a single
interface without editing the config first:

```bash
ain generate --language react --out frontend/src/i18n/messages.ts
ain generate --language vue --out frontend/src/i18n/messages.ts
ain generate --language angular --out frontend/src/i18n/messages.ts
ain generate --language typescript --out src/i18n/messages.ts
ain generate --language php --out app/I18n/Messages.php \
  --namespace 'App\I18n' --class Messages
ain generate --language java --out src/main/java/com/example/i18n/Messages.java \
  --package com.example.i18n --class Messages
ain generate --language csharp --out src/I18n/Messages.cs \
  --namespace App.I18n --class Messages
ain generate --language ruby --out lib/i18n/messages.rb
ain generate --language kotlin --out src/main/kotlin/com/example/i18n/Messages.kt \
  --package com.example.i18n --class Messages
ain generate --language swift --out macapp/Sources/PersonalGarmin/I18n.swift
ain generate --language apple_strings --out macapp/Resources
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale}.lproj/Localizable.strings'
ain generate --language apple_strings \
  --out 'macapp/Resources/{locale_dir}.lproj/InfoPlist.strings' --class InfoPlist
```

Aliases work too (`--language cs`, `--language c#`, `--language rb`,
`--language kt`). Options: `--package` for Go/Java/Kotlin, `--namespace` for
PHP/C#, `--class` for PHP/Java/C#/Kotlin/Swift and the `apple_strings` table
name, `--locale` for `locale_json`/`locale_json_keyed`/`markdown` and to
restrict `apple_strings` to one locale. With no `--language`,
`ain generate` refreshes the Go `MessageKey` output (when enabled) and every
target configured under `generate`.

## Tested reference projects: `examples/`

The repository ships four committed, CI-tested examples: three full-stack
pairings (Vue/Go, React/Python, Angular/Node.js) and the multilingual README
generator (`examples/readme`). The three app examples each keep their shared
catalog in `backend/i18n/` and
UI code in `frontend/`, with four locales (`en-US`, `zh-CN`, `es-ES`, `ja-JP`)
and 87 keyed messages:

| Example | Backend | Frontend | Tests |
| --- | --- | --- | --- |
| [`examples/vue/`](../examples/vue/README.md) | Go (`backend/i18n`, `backend/server`) | Vue 3 (`createReactiveI18n`/`provideReactiveI18n`/`useReactiveI18n`, plus plain `createI18n`/`provideI18n`/`useI18n`) | `go test ./examples/vue/...` |
| [`examples/react/`](../examples/react/README.md) | Python (`backend/app`, Flask) | React (`I18nProvider`/`useI18n`) | `python3 -m unittest` in `examples/react/backend/tests` |
| [`examples/angular/`](../examples/angular/README.md) | JavaScript/Node.js (`backend/server`, Express) | Angular (`@Injectable` `I18nService`) | `node --test examples/angular/backend/server/test.mjs` |
| [`examples/readme/`](../examples/readme/README.md) | — | Generated root README + 4 localized READMEs | `ain --root examples/readme check` |

The Vue + Go layout (React and Angular mirror it with their own languages;
generated outputs and `locations.sqlite` are ignored and refreshed locally):

```text
examples/vue/
  ai18n.yaml                                  # auto-discovered YAML config (Go + Vue targets)
  backend/i18n/
    manifest.json                             # seed "ai18n", ordered tags/messages, metadata
    i18n.go, i18n_test.go                     # MessageKey, M, Normalize, Translate, tests
    locales/all.i18n                          # en-US, zh-CN, es-ES, ja-JP source bundle
    messages_gen.go                           # generated (ignored): EN_<UNID>_<slug> constants
    generated/locales/*.json                  # generated (ignored) locale slices
    locations.sqlite                          # local index refreshed by `ain update` (ignored)
  backend/server/handler.go, backend/vending/store.go
  frontend/src/i18n/messages.ts               # generated Vue module
  frontend/src/App.vue                        # provider + consumer example
```

Run everything from the repository root:

```bash
# Fast validation: generate/check all four examples + backend unit tests
make example-check
# Full combo matrix (fast + scan --strict, README links;
# example-matrix-full adds npm/pip deps, frontend builds, full HTTP suites, cleanup)
make example-matrix
make example-matrix-full

# Or check one example and run its tests individually.
ain --root examples/vue check
go test ./examples/vue/...
PYTHONPATH=examples/react/backend python3 -m unittest discover \
  -s examples/react/backend/tests -v
node --test examples/angular/backend/server/test.mjs
```

The React/Angular checks report `usages=0` because Go AST location scanning
only tracks Go source references; their Python/JS constants and runtime
behavior are covered by the unit/HTTP suites. The Vue backend uses semantic
key literals (`TranslateKey`), which count as Go usages alongside frontend
references.

After generating/updating, `ain update` creates the ignored local SQLite index
(`locations.sqlite`; set `locations_db: none` or `-` in config to disable it); inspect it with:

```bash
ain --root examples/vue update
ain --root examples/vue locations
# backend/...go:line<TAB>start-end<TAB>tag<TAB>variable-or-key:<key><TAB>source
ai18n: N location(s)
```

Mutating commands change the committed fixtures, so copy the example first:

```bash
cp -R examples/vue /tmp/ai18n-vue

# 4. Add a message with translations for every existing example locale;
# Go and Vue outputs refresh automatically.
go run ./cmd/ain --root /tmp/ai18n-vue add "Thank you" \
  --translation zh-CN="谢谢" \
  --translation es-ES="Factura vencida" \
  --translation ja-JP="ありがとう"
# -> next slot (88): tag H5JP, variable EN_H5JP_thank_you; generated Go and Vue refresh
go run ./cmd/ain --root /tmp/ai18n-vue check

# 5. Modify a translation, or batch-edit through a CSV/TSV table.
go run ./cmd/ain --root /tmp/ai18n-vue set zh-CN \
  --source "Thank you" --text "谢谢。"
go run ./cmd/ain --root /tmp/ai18n-vue export translations.csv
# edit translations.csv in the current directory, then:
go run ./cmd/ain --root /tmp/ai18n-vue import translations.csv
go run ./cmd/ain --root /tmp/ai18n-vue check

# 6. Refresh reference locations, regenerate outputs, or run one watch update.
go run ./cmd/ain --root /tmp/ai18n-vue update
go run ./cmd/ain --root /tmp/ai18n-vue generate
go run ./cmd/ain --root /tmp/ai18n-vue watch --once
```

`export` and `import` resolve their paths against the current directory (not
`--root`), so `translations.csv` is written where you run the command; delete
it after the exercise. `ain watch` polls file metadata (path, size,
nanosecond mtime) rather than OS file events — see
[`docs/configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)
for the cross-platform and WSL2 notes.

## Part 4 — Daily workflow and CI

### One-command workflow

| Goal | Command |
| --- | --- |
| Add a message + translations in any languages + regenerate every configured frontend/backend interface in one step | `ain add "Thank you" --key common.thank_you --translation zh-CN="谢谢" --translation ja-JP="ありがとう" --translation ko-KR="감사합니다"` |
| Modify one translation by source text | `ain set fr-FR --source "Thank you" --text "Merci."` |
| Modify many translations (spreadsheet or AI agent) | `ain export translations.csv` → edit → `ain import translations.csv` |
| Refresh reference locations, incrementally refresh the SQLite location index, refresh locale scaffolds, and regenerate all generated files | `ain update` |
| Watch Go sources and run the incremental refresh automatically when metadata changes | `ain watch` (`--interval <duration>`, default `watch_interval`/`30s`, allowed `100ms..24h`; `--once` for one update) |
| Exclude generated/vendor paths from Go source scanning, the SQLite index, `watch`, and `scan` | Configured `go_output`/`generate[].output` paths are excluded automatically; for additional paths use `ignore` in config or `.ai18nignore`/`ai18nIgnore` files (gitignore-like; see [Ignore rules](configuration.md#ignore-rules)) |
| Regenerate every configured interface (Go/Python/JS/TS/React/Vue/Angular/Rust/PHP/Java/C#/Ruby/Kotlin/Swift/Apple `.strings`) | `ain generate` |
| Fail-closed validation | `ain check` (`--json` for CI/agents) |
| Find hardcoded copy (reported errors exit `1`; `--strict` fails warnings too) | `ain scan` (`--json` for CI/agents) |
| Jump to file:line references for a message | `ain locations` (`--tag`, `--variable`, `--source`, `--file`, `--json`) |
| Quick catalog health summary | `ain status` (`--json` for scripts/agents) |
| Promote an existing locale to canonical source | `ain set-source-locale <locale> [--dry-run] [--mapping-out <path>]` (alias: `ain convert --promote-locale <locale>`) |
| Update one message's canonical source text | `ain edit-source --key <key> --source "<text>"` (or `--tag <tag>`; also supports `--strings-key` and `--usage resource|""`) |
| Mark or unmark a resource-only message | `ain add ... --usage resource` or `ain edit-source --key <key> --usage resource` (`--usage ""` clears); excluded from unused/prune |
| Remove a message and inspect retagged references | `ain remove <tag\|key> [--dry-run] [--json]` (default compacts slots and reports mappings; add `--keep-slots` to tombstone the slot in `removed_slots` with no retagging; tombstones set manifest `schema_version: 2` (or `3` when `identifier_slug` fields are present)) |
| Remove all unused messages safely | Review `unused_tags`/`unused_keys` from `ain check --json`, then `ain remove --prune-unused --dry-run [--json]` and rerun without `--dry-run` (stable tombstoned slots by default; `--compact` compacts remaining messages once and clears tombstones; the schema becomes `1`/`2`/`3` depending on remaining `removed_slots`/`identifier_slug` (a no-op prune with zero unused messages leaves files unchanged); `usage: resource` and `apple_strings`-selected messages are protected) |
| Merge another catalog (same seed and source locale) | `ain merge <manifest.json\|dir> [--dry-run] [--no-generate]` |
| Move messages to a new namespace/scope without tripping the empty-target guard | `ain add --batch-file moves.json --no-generate` (select existing messages by `tag`/`unid`, or by `key` with matching `source`/`context`), update the target's `message_namespace`/`message_scope`/`message_keys`, then `ain update` (`allow_empty: true` is only a temporary escape hatch) |
| Shell completion (bash/zsh/fish/powershell) | `ain completion bash` (source it; see `ain help completion`) |
| Add a new language | `ain new-locale es-ES`, then `ain set` / table import (or pass `--translation es-ES=...` to `ain add`) |

Local loop after adding code references or messages:

```bash
ain add "New message" --key feature.new_message --translation ja-JP="新しいメッセージ"   # assigns tag, scaffolds locales, refreshes generated files
# use the printed variable in source code
ain update                  # refresh manifest locations, metadata-based SQLite index, and generated files
ain watch                   # optional: poll source metadata and refresh incrementally while editing
ain check                   # fail closed on any inconsistency
ain scan                    # find remaining hardcoded copy (--strict gates warnings)
ain locations --source "New message"   # jump to file:line + byte-offset references
```

For table-driven translation with another AI agent:

```bash
ain export translations.csv      # agent fills or repairs locale columns
ain import translations.csv      # atomic; blank cells skipped
ain check
```

Commit the config file (`.ai18n.json`, or the auto-discovered YAML config),
`manifest.json` (including its `seed`), every `locales/<locale>.json` and
generated interfaces. `ain check` reads the
config and verifies the Go output and every configured `generate` target; a
stale generated file fails the build.

Frontend checks and pruning workflow:

- `frontend_source_dirs` scans TS/TSX/JS/JSX/MJS/CJS/Vue/Swift files for
  generated identifiers and semantic calls. Its built-in skips are limited to
  test/build/vendor/output directories plus dot dirs (`rpc` and `db` under
  `web/src` are scanned); `frontend_skip_dirs` adds base names, and `ain
  doctor` warns when a configured skip hides frontend sources. Generated
  `*_pb.ts`/`.js` and `*_connect.ts`/`.js`/`.mjs`/`.cjs` files are skipped;
  exclude generated trees such as `web/src/grpc/gen/**` with `ignore` (shared
  by frontend scanning and `ain scan`) or `scan_ignore` (`ain scan` only),
  which support trailing `/**`; `generated_file_patterns` accepts
  base-name/root-relative `path.Match` globs (`*` does not cross `/`).
- When web targets (or `swift` targets for Swift files) are configured, static
  references are validated against the union of messages included by relevant
  targets. Example: shared message `common.ok` is used by a Swift target
  (`message_scope: shared`) but excluded by all web targets (`message_scope:
  frontend`, `exclude_shared: true`); a web `t("common.ok")` fails Check with
  the target label/filters, while Swift usage remains valid. Excluded
  dynamic-key literals do not violate and do not mark messages used.
- After removing code references, `ain check --json` lists `unused_tags` and
  `unused_keys`. Messages with `usage: resource` and messages selected by
  configured `apple_strings` targets count as used and never appear in those
  lists or in `ain remove --prune-unused`. Try `ain remove --prune-unused
  --dry-run` first; stable tombstoned slots (`removed_slots`) are the default
  so no remaining tag or variable changes. `--compact` opts into slot
  compaction (clears tombstones; resulting schema is `1`/`2`/`3` depending on remaining `removed_slots`/`identifier_slug`; zero-unused no-op leaves files untouched); `--keep-slots`
  does the same stable tombstoning for single-message `ain remove`. Tombstones
  write `schema_version: 2` (or `3` when `identifier_slug` fields are present);
  older ai18n binaries reject unknown schema versions at the header with
  `unsupported manifest header`, so bump `generated_version` and upgrade
  before editing with older binaries/pruning.

A typical GitHub Actions step:

```yaml
- name: Validate ai18n catalog
  run: |
    curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-linux-amd64
    chmod +x ain
    ./ain check
```

Add `./ain scan --strict` to the same step when you also want to gate CI on
suspected hardcoded frontend/backend copy; `ain scan` alone fails only on
raw `i18n.M("literal")` errors. Scanner copy findings also skip Vue static
`<pre>`/`<code>` samples (executable expressions count for key usage), filter
concatenated lowercase identifier fragments (`row-`, `-suffix`), descend
interpolation-only Vue template wrappers, filter health/fitness and compound
units (preserving ambiguous `HR`/`Mi`/`ML`), and follow subtree-scoped
`v-for`/slot locals, escaped template static segments, and
multi-declarator/static-template/escaped-string `const` initializers for usage
narrowing. For JS/TS/JSX/TSX/MJS/CJS/Vue frontends, `ain scan` reports
`js_language_ternary` warnings when a language-condition ternary hardcodes copy
in either branch (for example `lang === 'en' ? 'Sports & Health Workbench' :
t('nav.workbench')`, including Vue `<script>`, template `{{ ... }}`
interpolations, and bound attributes such as `:title="lang === 'en' ? 'Copy' :
t('title')"`). Conditions cover case-insensitive locale literals (`'en'`,
`'EN'`, `'EN-US'`, `'ZH-CN'`, script tags like `'zh-Hans'`; bare 2-3 letter
codes must be common language codes), derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), normalization/method checks
(`lang?.toLowerCase() === 'en'`, `getLang() === 'en'`,
`getLang()?.toLowerCase() === 'en'`, `lang.trim().toLowerCase() === 'en'`,
other normalization chains such as `.toLocaleLowerCase()`/`.slice(...)`/
`.split(...)`/`.replace(...)`/`.padStart(...)`/`.normalize()`/`.concat(...)`,
`String(...)`/`Number(...)`/`Boolean(...)` wrappers and parenthesized fallback
subjects like `(lang || 'en').toLowerCase() === 'zh'` or
`(lang || 'en').toLocaleLowerCase() === 'zh'`, bracket indexing and
optional chaining/calls (`?.(` anywhere a method call is recognized, e.g.
`navigator.languages?.[0]?.startsWith?.('zh')`,
`Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh')`,
`lang?.toLowerCase?.() === 'zh'`), `navigator.language?.toLowerCase?.()
.startsWith('zh')`), Map/Set `.has()` locale checks (`map.has(lang)`,
`set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))` /
`new Set([...]).has(...)`, optional `map?.has(lang)` / `map.has?.(lang)`,
wrapped/normalized subjects such as `String(lang)` or
`(lang || 'en').toLowerCase()`; receiver-aware: only inline or variable-bound
Map/Set receivers whose literal entries are locale codes are recognized, such
as `new Map([['zh', 'zh'], ['en', 'en']])`, `new Set(['zh', 'en'])`,
`const map = new Map(...)` / `const set = new Set(...)`, and
parenthesized/asserted equivalents, while non-locale receivers like
`new Map([['a', 'A']])`/`new Set(['read', 'write'])` and non-language
`.has(role)` stay silent), locale-existence checks (`(lang in labels)` /
`lang in labels` with a locale-keyed object literal/binding like
`{ zh: true, en: true }`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`,
`Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)` /
`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`,
and truthy locale-map index checks like `labels[lang] ? ... : ...` (`{ zh: true, en: true }`);
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent),
regex literal checks containing a locale code token with
optional flags on language-ish subjects (`/^zh/i.test(navigator.language)`,
`navigator.language.match(/^zh/i)`,
`/^(zh|en)/i.test(String(navigator.language || ''))`,
`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)`), and array checks
(`['en', 'zh'].includes(lang)`, variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent), `.indexOf()` comparisons to integer literals
such as `['zh', 'en'].indexOf(lang) >= 0`, `!== -1`, `> -1`, `=== -1`, reversed `0 <= ['zh', 'en'].indexOf(lang)` / `-1 !== ...`, parenthesized `(['zh', 'en'].indexOf(lang)) >= 0`, string `lang.indexOf('zh') >= 0`, and callback `lang.toLowerCase().indexOf(x) >= 0`,
`['zh', 'en'].some((x) => lang.startsWith(x))`, and
`['zh', 'en'].every((x) => x !== lang)`, reversed
`['zh', 'en'].some(x => x === lang)`, `.findIndex((x) => x === lang) >= 0`/`!== -1`/`=== -1`,
multi-parameter, `function (x) { ... }`, rest/destructured, and TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types
`(['zh', 'en']).some(...)`, normalized/wrapped or extra callback arguments like
`lang.startsWith(x.toLowerCase())` or `lang.startsWith(x, 0)`,
callback/fromIndex `indexOf` variants like `(x) => lang.startsWith(x)`, `indexOf(lang, 0)`, `lastIndexOf(lang, 1)`, `includes(lang, 0)`, and
`['zh', 'en'].find(x => lang === x)`); `foo(lang) === 'en'` is not a language
condition, and interpolated locale-condition literals still do not match.
Interpolated template branches are reported with JavaScript guidance: derived
placeholders (`${count}` -> `{count}`; simple identifiers reserve names so
`${value}` stays `{value}` even when a complex expression appears earlier;
complex expressions use `value`/`value2` skipping reserved names; duplicate
expressions share one placeholder; `${...}` with `}` inside
strings/objects/nested templates is scanned; escapes are decoded in finding text and
suggestions/samples, `\${literal}` -> `${literal}`, and escaped-only `\${...}`
text is treated as literal copy), an `ain add "<source with {placeholder}
tokens>"` suggestion, and `t("<tag-or-key>", { name: expr })` (for example
`t("<tag-or-key>", { count: count, total: total })`), while interpolation-only
templates like `` `${name}` `` are skipped; `${...}` interpolations inside
templates are recursively scanned, and hyphenated class/copy tokens like
`Log-in`, `Wi-Fi`, `Pre-order`, `Co-op`, `bg-red` are not locale codes
(`Log-in`-style copy in a branch is still scanned).
CSS declarations (known or hyphenated properties) and CSS-like class tokens
(CSS utility prefixes/suffixes, digits, BEM `__`/`--`, snake_case and
mixed underscore-hyphen tokens like `btn__icon`, `btn--primary`,
`foo_bar-baz`; arbitrary custom class tokens like `page-title`, `dir-rtl`, and
`step-by-step` are reported), including interpolated class templates like
`btn-${size}`/`btn-${variant}-${size}`, are skipped as styling; intentional
custom classes and other style strings can be suppressed with
`ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds:
[js_language_ternary]`.
Locale-keyed and language-branch object maps are reported separately as
`js_language_map`: object literals with >=2 locale-code keys
(`({ zh: '中文文案', en: 'English copy' })[lang]`,
`{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` locale maps from
pair arrays or `new Map(...)` (`[['zh', '中文 fromEntries'], ['en', 'English
fromEntries']]`, `new Map([...])`; optional `Object?.fromEntries`, trailing
commas, TS `as const`, >=2 locale-code keys, optional `default`/`fallback`
keys, same technical/CSS/placeholder value filters including nested
object-literal values, template interpolation with placeholder guidance;
locale-code values and non-locale key arrays stay silent),
`new Map([['zh', '...'], ['en', '...']])` maps only with a language lookup
(chained `.get(lang)`/`.get(locale)` (including optional chaining and wrapped/normalized subjects) or a variable later accessed with
`.get(language)`; maps without a lookup and non-language `.get(role)` stay
silent), computed-key maps keyed by a bare
language subject (`const u = { [lang]: 'Computed key copy' }`,
`{ [(lang || 'en').toLowerCase()]: 'Copy' }`), and objects inside language-condition
ternary branches (`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field]
|| '') : t('k')`), including nested locale objects and interpolated template map values with JavaScript placeholder guidance.
Technical keys (HTTP/style/config keys) are skipped at field-map layers,
nested locale objects are scanned, and map values suppress only known HTTP
methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`),
locale codes, CSS/class tokens, and code-like/technical strings; plain
uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn,
and non-language-branch objects are skipped. Add the values to
the catalog and select them via `t(...)`; suppress with `ai18n-ignore`,
`scan_allowlist`, or `scan_ignore_kinds: [js_language_map]`.
Language-conditioned imperative/logical branches without a ternary are
reported as `js_language_branch`: logical fallbacks such as
`(lang === 'zh' && 'Logical and copy') || 'English fallback'` or
`lang === 'zh' && '...'`, `switch (lang) { case 'zh': return '中文 switch 文案';
case 'en': return 'English switch copy' }`, `if (lang === 'zh') { return
'中文 if 文案' } else { return 'English if copy' }`, assignment/declaration
branches inside `if`/`switch` blocks (`if (lang === 'zh') { label = '中文
assignment' } else { label = 'English assignment' }`), unbraced single-statement
assignments (`if (lang === 'zh') declared = '中文 declared assignment'; else
declared = 'English declared assignment'`), or single-line
`if (lang === 'zh') return '中文 if 单行'; return 'English fallback line'`.
Branch conditions also recognize derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), locale Map/Set `.has(lang)` checks
(`map.has(lang)`, `set.has(lang.toLowerCase())`, inline
`new Map([...]).has(String(lang))` / `new Set([...]).has(...)`, optional
`map?.has(lang)` / `map.has?.(lang)`, wrapped/normalized subjects such as
`String(lang)` or `(lang || 'en').toLowerCase()`; receiver-aware: only
inline or variable-bound Map/Set receivers with locale-code literal entries
are recognized, so non-locale `new Map([['a', 'A']])` / `new Set(['read',
'write'])` receivers and non-language `.has(role)` stay silent), and
locale-existence checks (`(lang in labels)` / `lang in labels` with a
locale-keyed object literal/binding like `{ zh: true, en: true }`,
`Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels,
lang)`, `Object.keys(labels).includes(lang)` / `Object.keys(labels).some((k) => k === lang)` and other
array methods over `Object.keys(labels)`, and truthy locale-map index checks like `labels[lang]`;
non-locale objects like `{ a: true }` and non-locale `other[lang]` stay silent).
Single-letter function parameters used as language subjects are inferred for
branch conditions and switch discriminants (`function byParam(l) { if (l ===
'zh') return '中文 param copy'; return 'English param fallback' }`);
language-named parameters (`locale`, `lang`) work as before and arbitrary
non-language parameters (`action`, `role`) stay skipped. In `.js` files plain
assignments are not misclassified as `jsx_attribute` (JSX attributes remain
reported in JSX/Vue/JSX-context `.js`).
Add values to the catalog and call `t(...)` in every branch (template
interpolation uses `t("<tag-or-key>", { name: expr })` with an `ain add`
sample); suppress with `ai18n-ignore`, `scan_allowlist`, or
`scan_ignore_kinds: [js_language_branch]`.
Put both branches in the catalog with `t(...)` instead. Run
`./ain update` before `./ain locations` when you need the SQLite `file:line`
and byte-offset index.

### Real-project integration patterns

These patterns match how production stacks (Go + Vue, Python + React, JavaScript/Node + Angular) use the catalog in
practice.

**Wrap the latest-release binary once.** Keep a repository script so every developer,
CI job, and agent invokes the latest release binary and never relies on an
ambient install:

```bash
#!/usr/bin/env bash
# scripts/ain.sh — ai18n wrapper (latest release; run from the repo root)
set -euo pipefail
BIN="${AI18N_BIN:-$PWD/.tools/ain}"
if [[ ! -x "$BIN" ]]; then
  mkdir -p "$(dirname "$BIN")"
  case "$(uname -s)-$(uname -m)" in
    Linux-x86_64)   asset="ain-linux-amd64" ;;
    Linux-aarch64)  asset="ain-linux-arm64" ;;
    Linux-armv7l|Linux-armv7) asset="ain-linux-armv7" ;;
    Linux-i386|Linux-i686) asset="ain-linux-386" ;;
    Linux-loongarch64) asset="ain-linux-loong64" ;;
    Linux-ppc64le)  asset="ain-linux-ppc64le" ;;
    Linux-riscv64)  asset="ain-linux-riscv64" ;;
    Linux-s390x)    asset="ain-linux-s390x" ;;
    Darwin-arm64)   asset="ain-darwin-arm64" ;;
    Darwin-x86_64)  asset="ain-darwin-amd64" ;;
    FreeBSD-amd64)  asset="ain-freebsd-amd64" ;;
    FreeBSD-arm64)  asset="ain-freebsd-arm64" ;;
    FreeBSD-i386)   asset="ain-freebsd-386" ;;
    FreeBSD-arm|FreeBSD-armv7) asset="ain-freebsd-arm" ;;
    SunOS-i86pc|SunOS-x86_64) asset="ain-illumos-amd64" ;;
    NetBSD-amd64)   asset="ain-netbsd-amd64" ;;
    OpenBSD-amd64)  asset="ain-openbsd-amd64" ;;
    OpenBSD-arm64)  asset="ain-openbsd-arm64" ;;
    *) echo "unsupported platform; install ain from GitHub Releases" >&2; exit 1 ;;
  esac
  curl -fsSL -o "$BIN" "https://github.com/FachengG/ai18n/releases/latest/download/${asset}"
  chmod +x "$BIN"
fi
exec "$BIN" "$@"
```

Use it everywhere: `scripts/ain.sh check`, `scripts/ain.sh add ...`,
`scripts/ain.sh export translations.csv`. Add `.tools/` to `.gitignore`.

**Gate CI and builds on `check`.** Production repos wire the check into
fail-closed scripts (`check.sh`, `test.sh`, `dev-build.sh`, `rebuild.sh`,
`e2e.sh`) and container build stages (`Containerfile`), so a stale locale,
generated file, or raw literal fails before compilation/packaging:

```bash
#!/usr/bin/env bash
# scripts/check.sh — fail-closed catalog gate
set -euo pipefail
scripts/ain.sh check
go test ./...
```

```dockerfile
# Containerfile: fail fast before building the app binary
FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN go run github.com/FachengG/ai18n/cmd/ain@latest check && go build -o /out/app ./cmd/server
```

If you ship the binary via `curl` in CI, use the `releases/latest/download/`
URLs and verify `checksums.txt` when your pipeline policy requires it.
The release workflow also publishes the npm package (`@good4everyone/ai18n`, which installs the `ain` CLI launcher plus
JS/TS WebAssembly API); see [`npm/README.md`](../npm/README.md) for its API and
`AI18N_BINARY`/`AI18N_CACHE_DIR` options.

**Translate at the backend response boundary.** Go handlers should never
localize inside business logic or embed translated strings as literals. Keep
generated `MessageKey` variables in domain/error code and translate when
rendering the response, choosing the locale from `Accept-Language` or the
account/user preference and falling back to the primary locale:

```go
func HelloNotice(locale string) string {
    return i18n.Translate(locale, i18n.M(i18n.EN_DrFj_hello_world))
}
```

`examples/vue/backend/server/handler.go` uses exactly this boundary, and
`examples/vue/backend/i18n/i18n.go` embeds `manifest.json` plus
`locales/*.json` with `//go:embed` so the binary carries the catalog. The
translator normalizes the requested locale (for example `zh-CN,zh;q=0.9`),
falls back to the primary locale, then to the source text. For placeholder
strings, localize first and substitute afterward:

```go
text := i18n.Translate(locale, i18n.M(i18n.EN_JF34_welcome_name))
return strings.ReplaceAll(text, "{name}", name)
```

**Generate frontend modules and share the same locale JSON.** Configure React
and Vue targets in the YAML/JSON config; the generated modules hold only
stable tags and rendering helpers, while the locale JSON maps tags to text.
Frontends can import the shared `locales/*.json` at build time or authenticate
and fetch the same maps from the Go backend (for example `GET /api/i18n/{locale}`).
Both sides then render the same tag with the same translation. React uses
`I18nProvider`/`useI18n`; Vue uses `createI18n`/`provideI18n`/`useI18n` and
recreates the provider (for example with `:key="locale"`) when the locale
changes.

**Daily loop.** Add or change source messages with `ain add`/`ain update`,
translate with `ain set` or `export`/edit/`import`, regenerate with
`ain add`/`ain update`/`ain generate`, and keep `ain watch` running
while editing Go code so the SQLite index and generated files refresh
incrementally when source metadata changes. Commit the catalog, locale files,
and generated interfaces together. CI verifies with `ain check`. When a
release is cut, the same catalog and generated files are part of the reviewed
change set.

**Adding a language.** Run `ain new-locale es-ES` (or let
`ain add --translation es-ES="..."` create it), fill translations with
`ain set`, `ain export`/`import`, or the interactive prompt, then run
`ain update && ain check`. The locale file is scaffolded with every
manifest tag, so completeness is enforced immediately.

**Changing or adding statements.** New canonical text goes through `ain add`
so it gets a stable tag and readable variable; translations for existing
canonical text are changed with `ain set` (single) or a table round-trip
(bulk). Changing a source text means adding the new text (which gets a new tag
and variable) rather than mutating the old entry. Treat old tags as retired
once their references are removed (their manifest `locations` become empty and
`ain check` counts them under `unused_entries`). Prune them in one batch with
`ain remove --prune-unused --dry-run --json` after reviewing `unused_tags`/
`unused_keys`; stable tombstoned slots are the default so surviving constants
stay stable. Use `--keep-slots` for one-off removal without retagging, or
`--compact` with `--prune-unused` when you intentionally want sequential slots
(tombstones clear; schema is `1`/`2`/`3` depending on remaining
`removed_slots`/`identifier_slug`). Messages with `usage: resource` and messages
selected by configured `apple_strings` targets are treated as used and are not
pruned. Tombstones write `schema_version: 2` (or `3` when `identifier_slug` fields are
present); older ai18n binaries reject unknown schema versions at the header
with `unsupported manifest header` (bump
`generated_version` and upgrade before editing with older binaries);
`ain doctor` warns when a tombstoned manifest's pinned `generated_version` is
older than `1.2.0`, or when a schema-3/`identifier_slug` manifest's pinned
`generated_version` is at or before `1.2.0` (the published `1.2.0` predates
schema 3). `ain edit-source --strings-key <key>` updates an Apple
`.strings` key override, and `ain edit-source --usage resource` (or `--usage
""` to clear) updates resource usage, without changing the message's tag or
source.

Never edit the manifest seed, tags, or generated files by hand; edit locale
files through `ain set` or `ain import`. Use `ain check --json` and
`ain missing --json` when a script or agent needs machine-readable output.

## Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `--source-locale is required for init` / `primary locale is required` | `ain init` has no default primary language. Pass `--source-locale <locale>`, for example `--source-locale en-US` or `--source-locale ja-JP`. |
| `config file not found` | An explicit `--config` path does not exist, or it is relative to the wrong `--root`. Fix the path or run `ain init --source-locale <locale>`. |
| `invalid locale_codes key ...` / `invalid locale_codes value ...` | A `manifest.json` `locale_codes` entry has an invalid locale tag key or a value that is not 1–16 ASCII letters/digits starting with a letter. Fix or remove the entry and rerun `ain check`. |
| `locations database not found: ... (run "ain update" first)` / `locations index is disabled (locations_db: none)` | `ain update` has not created `locations.sqlite` next to the manifest (default `backend/i18n/locations.sqlite`) or the configured `locations_db` path yet, or the index is disabled with `locations_db: none`/`-`. Run `ain update` before `ain locations`, configure an index path, or rely on `ain check` rather than the SQLite query. If you do not commit the index, keep `locations_db` on an ignored/untracked path; the `ain doctor` hint is informational when you use `ain locations` and does not parse `.gitignore`: `Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).` |
| `--watch-interval must be a duration` / `--interval must be a duration in 100ms..24h` / `watch_interval: watch interval ... out of range` | A watch interval is not a valid Go duration or is outside `100ms..24h` (for example `1ms` or `48h`). Use a value such as `500ms`, `2s`, or `30s`. |
| `ignore[<n>]: pattern must not be empty` / `scan_ignore[<n>]: pattern must not be empty` | A config `ignore` or `scan_ignore` entry is blank. Remove it or provide a non-empty pattern. |
| `js_language_ternary` warning on a language-check ternary | A JS/TS/JSX/TSX/MJS/CJS/Vue language branch hardcodes copy such as `lang === 'en' ? 'Copy' : t('title')` (including Vue script/interpolations/bound attributes; derived/alias language variables bound with simple `const`/`let`/`var` declarations (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) are recognized in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), case-insensitive locale literals, `.toLowerCase()`/`.toUpperCase()`/getter calls, `String(...)`/`Number(...)`/`Boolean(...)` wrappers, parenthesized fallback subjects, other normalization chains, bracket indexing and optional chaining/calls (`?.(`), `.startsWith()`/`.endsWith()`/`.includes()` language chains, receiver-aware Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))`/`new Set([...]).has(...)`, optional `map?.has(lang)`/`map.has?.(lang)`, wrapped/normalized subjects; only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])`/`new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), locale-existence checks (`(lang in labels)`/`lang in labels`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)`/`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy `labels[lang]` on locale-keyed objects like `{ zh: true, en: true }`; non-locale `{ a: true }` and non-locale `other[lang]` stay silent), and `['en', 'zh'].includes(lang)`/variable-held locale arrays such as `const arr = ['zh', 'en']` with `.includes`/`.indexOf`/`.lastIndexOf`/`.some`/`.find`/`.every`/`.findIndex` (e.g. `arr.includes(lang)`, `arr.indexOf(lang) !== -1`, `arr.find((x) => x === lang)`, `arr.findIndex((x) => x === lang) >= 0`; non-locale arrays stay silent)/`.indexOf()` integer comparisons/`.some()`/`.find()`/`.every()`/`.findIndex()` array checks (reversed/multi-parameter/`function`/rest/destructured/TypeScript typed callbacks, parenthesized arrays (including TS `as const`/`satisfies` assertions) and TypeScript typed callback parameters/return types, normalized/wrapped or extra callback arguments, callback/fromIndex `indexOf` variants such as `indexOf(lang, 0)`), `.toLocaleLowerCase()`/`.toLocaleUpperCase()` (e.g. `(lang || 'en').toLocaleLowerCase() === 'zh'`), and regex checks like `/^zh/i.test(navigator.language)`/`(navigator.language || '').match(/^zh/i)`, plus result comparisons/combinations (`!== null`, `=== true`, `&& ...`), `.exec()`, `.search(...)`, and wrapped `(/^zh/i).test(...)` are recognized). Call `t(...)` in both branches; for an interpolated template branch, use the JavaScript suggestion (`ain add` with derived `{placeholder}` tokens such as `{count}`/`{total}`; simple identifiers reserve names, complex expressions use `value`/`value2` skipping reserved names, duplicates share one placeholder, and escapes are decoded in finding text and suggestions, with escaped-only `\${...}` text treated as literal copy; then `t("<tag-or-key>", { name: expr })`). CSS declarations (known or hyphenated properties) and CSS-like class tokens (CSS utility prefixes/suffixes, digits, BEM `__`/`--`, snake_case/mixed underscore-hyphen; arbitrary custom class tokens like `page-title`, `dir-rtl`, `step-by-step` are reported), including interpolated class templates such as `btn-${size}`/`btn-${variant}-${size}`, are skipped as styling; for intentional custom classes or other non-UI/style literals use `ai18n-ignore` (same or preceding line), `scan_allowlist` exact text, or `scan_ignore_kinds: [js_language_ternary]`; neither option suppresses `raw_i18n_literal` errors. |
| `js_language_map` warning on a locale-keyed or language-branch object map | An object literal maps locale codes to hardcoded copy (`({ zh: '中文文案', en: 'English copy' })[lang]`, quoted `{ 'zh-CN': '...', 'en-US': '...' }`), `Object.fromEntries` pair-array or `new Map(...)` locale maps (nested object-literal values included; `Object?.fromEntries`, trailing commas and TS `as const` accepted), `new Map(...)` maps used with a language lookup (`.get(lang)`/`.get(locale)` or a variable later accessed with `.get(language)`; no lookup or `.get(role)` stays silent), uses a computed language key (`{ [lang]: 'Computed key copy' }`, `{ [(lang || 'en').toLowerCase()]: 'Copy' }`), or an object literal inside a language-condition ternary branch holds hardcoded user-facing values (`lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k')`). Technical keys (HTTP/style/config keys) are skipped at field-map layers, nested locale objects are scanned, and values suppress only known HTTP methods, ISO currency codes, timezone regions, direction tokens (`ltr`/`rtl`), locale codes, CSS/class tokens, and code-like/technical strings; uppercase UI copy like `OK`/`CANCEL` and slash copy `Yes/No`/`N/A` still warn, and non-language-branch objects are skipped. Add each value to the catalog and select it via `t(...)` instead of a locale-keyed/language-branch map; suppress intentional technical maps with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_map]`; neither option suppresses `raw_i18n_literal` errors. |
| `js_language_branch` warning on a language-conditioned branch | A language condition selects hardcoded copy without a ternary: logical fallback (`(lang === 'zh' && 'Logical and copy') || 'English fallback'`, `lang === 'zh' && '...'`), `switch (lang) { case 'zh': return '中文 switch 文案'; ... }`, or `if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' }` / `if (...) return '...'; return '...'`, braced or unbraced single-statement assignment/declaration branches (`if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment'`). Conditions also include derived/alias language variables through simple `const`/`let`/`var` bindings (`const lower = lang.toLowerCase()`, `const stored = localStorage.getItem('language')`) in later comparisons/method checks (`lower === 'zh'`, `lower.startsWith('zh')`, `stored === 'zh'`; non-language bindings like `other.getItem('theme')` stay silent), receiver-aware locale Map/Set `.has(lang)` checks (`map.has(lang)`, `set.has(lang.toLowerCase())`, inline `new Map([...]).has(String(lang))`/`new Set([...]).has(...)`, optional `map?.has(lang)`/`map.has?.(lang)`, wrapped/normalized subjects; only inline or variable-bound Map/Set receivers with locale-code literal entries are recognized, so non-locale `new Map([['a', 'A']])`/`new Set(['read', 'write'])` receivers and non-language `.has(role)` stay silent), and locale-existence checks (`(lang in labels)`/`lang in labels`, `Object.hasOwn(labels, lang)`, direct `labels.hasOwnProperty(lang)`, `Object.prototype.hasOwnProperty.call(labels, lang)`, `Object.keys(labels).includes(lang)`/`Object.keys(labels).some((k) => k === lang)` and other array methods over `Object.keys(labels)`, and truthy `labels[lang]` on locale-keyed objects like `{ zh: true, en: true }`; non-locale `{ a: true }` and non-locale `other[lang]` stay silent). Add each value to the catalog with `ain add` and call `t(...)` in every branch; for template interpolation use `t("<tag-or-key>", { name: expr })`. Suppress intentional branch literals with `ai18n-ignore`, `scan_allowlist`, or `scan_ignore_kinds: [js_language_branch]`; neither option suppresses `raw_i18n_literal` errors. |
| Ignored file still scanned/indexed, or an expected file missing from `locations`/manifest locations | Configured generated output paths (`go_output` + every `generate[].output`) are always excluded from source discovery, frontend scanning, `ain scan`, and the location index/watch (freshness is still checked). For other paths, check precedence: project `ignore` (root-relative) applies first, then `.ai18nignore`/`ai18nIgnore` files from the project root down to the file's directory, with later matches and `!` negation winning. A `!` rule cannot re-include a file whose parent directory is ignored. `scan_ignore` is scanner-only; built-in skips still apply. |
| `ain watch` misses an edit | Watch polls metadata (path, size, nanosecond mtime); an edit preserving both size and mtime is not observed until metadata changes. Run `ain update` or touch/edit again, and use `ain check` for full AST validation. |
| `open .../manifest.json: no such file or directory` | The project has no catalog yet. Run `ain init --source-locale <locale>` from the project root (or pass `--root`). |
| `--seed and --random-seed cannot be used together` | The two custom seed options are mutually exclusive. Pick one: `--seed <seed>` or `--random-seed`; omit both for the stable default `ai18n`. |
| `--seed must not be empty` | `--seed` was passed with a blank value. Provide a seed containing non-whitespace, use `--random-seed`, or omit both for the default `ai18n`. |
| `field ... not found in type config.Config` / `unknown field` / invalid YAML or JSON in config | Both YAML (`.yaml`/`.yml`) and JSON configs are strict; fix the misspelled field name or syntax. Discovery order is `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`; `--config` overrides it. |
| `configured source_locale ... does not match manifest` | Config and manifest disagree. Use the primary locale recorded by `ain init`, or reinitialize intentionally before first use. |
| `no primary locale configured` | The manifest has no primary locale. Run `ain init --source-locale <locale>` first. |
| `cannot add a translation for the primary locale` | You passed `--translation` for the primary locale itself. Omit that locale; the primary locale file is filled with the canonical source automatically. |
| `locale ... does not exist` | `ain set` only writes to an existing locale file. Create it with `ain new-locale <locale>` first, or let `ain add --translation <locale>=<text>` create it. |
| `manifest seed is required` / `invalid manifest seed` / `unsupported catalog seed` | The manifest's `"seed"` is missing, blank, invalid, or a handyid structured seed value (serialized `...HIDSEED1...` form). ai18n supports plain string seeds with handyid Basic mode only. Restore the original seed from version control; do not invent a new one for an existing catalog, because that resets every tag. A lost random seed cannot be reconstructed from the default `ai18n`. |
| `invalid message tag ... for seed ...` / `does not match the sequential slot for seed ...` | A tag in the manifest does not decode under the manifest seed or no longer matches its slot (edited manifest, merged catalogs, or changed seed). Restore the manifest from version control or do a full migration. |
| `locale ... missing tag ...` / `empty translation` | Run `ain missing`, then fill with `ain set`, `ain add --translation`, an interactive prompt, or export/edit/import a table. |
| `CJK in en* translation` | Locale tags starting with `en` reject CJK characters (including full-width punctuation). The error names the offending code point, category, and rune index (for example `U+FF08 '（', full-width character at rune 5`). Use the correct locale or translate accordingly. |
| `source message for ... must not contain CJK characters` | The primary locale starts with `en` and the source contains CJK. The error names the offending code point/category/rune index (for example `U+4F60 '你', CJK ideograph at rune 1`). Choose the correct primary locale or use non-CJK source text. |
| `fmt verb count mismatch` / `fmt verb order mismatch` | Keep `%s`, `%d`, `%0.2f`, `%v`, etc. in the same count and order as the canonical source. |
| `placeholder count mismatch` / `placeholder order mismatch` | Keep `{name}`, `{count}`, etc. in the same count and order as the canonical source; brace placeholders are validated alongside fmt verbs. For legitimate natural-language reordering, set `placeholder_order: any` in config (the strict error prints this hint). |
| `source column does not match canonical source` | A table editor changed `source` or a row is stale. Re-export and retry. |
| `unknown message tag` in import | The table has a tag not in the manifest. Re-export the current table before editing. A table exported before a seed change can hit this or a manifest slot error (`does not match the sequential slot for seed ...`); restore the original seed or do a full migration and re-export. |
| `ignored_columns=...` | The imported column is not an existing locale file. Create it with `ain new-locale xx-YY` first. |
| `messages_gen.go is stale or missing` | Run `ain update` (or `ain add`/`ain set`/`ain import`/`ain new-locale`) and commit the regenerated file. Generated hover comments embed every locale translation, so translation/locale changes also stale it. Set `"go_output": "none"` if you do not want it. |
| `generated ... interface is stale or missing` | Run `ain generate` (or `ain update`/`ain add`) and commit the configured target file. |
| `i18n.M must use a generated message variable, not a string literal` | Replace `i18n.M("literal")` with the generated `i18n.EN_...` variable printed by `ain add`. |
| `tag space exhausted` | All handyid tag segments are full; Basic seeds cap at 12 characters. |
| `invalid <locale> translation: ...` / batch add failure | Validation names the locale, message key/source, and reason; CJK errors include the offending code point, category, and rune index. `--batch-file` errors include the 1-based item index plus `key`/`source` context when available (e.g. `item 3: ... (key "save_changes", source "Save changes")`). |
| `cannot promote ... to source locale: N message(s) rejected: ...` | `ain set-source-locale`/`--promote-locale` found missing/blank translations, CJK for an `en*` source, or placeholder/format-verb mismatches. Fix each `tag`/`key`/`source`/`reason` (use `--json` for the full `rejected` array); nothing is written until all validate. After promotion, update variable references (`EN_` → `CN_` etc.) using `--mapping-out <path>` and run `ain update`. |
| `merge requires the same catalog seed` / `merge rejected: ...` | `ain merge` requires the same manifest seed and `source_locale`, and rejects key/source conflicts, ambiguous source+context matches, or incompatible translations. Fix the reported messages or promote the locale first, then rerun `ain merge --dry-run --json`. |
| `apple_strings: duplicate key "..."` | Two filtered messages map to the same `.strings` key (`strings_key` when set, else semantic key or fallback tag); make `strings_key` values unique or narrow the target filter. |
| `apple_strings: locales ... map to the same output path ...` / invalid `locale_dirs` | Two locales resolve to the same locale directory (for example `en-US` and `en-GB` both alias `en`). Set `locale_dirs` on the `apple_strings` target to distinct safe directory names, or use a `{locale}` pattern for raw directories. `locale_dirs` is only valid on `apple_strings` targets. |
| `duplicate manifest message strings_key "..."` / invalid `strings_key` | `strings_key` values must be 1–128 characters starting with an ASCII letter or digit followed by letters/digits/`_ . : / -`, and unique across the manifest; omitting the metadata (or leaving it empty) is valid, while explicitly passing a blank CLI `--strings-key` is rejected. Update with `ain edit-source --tag|--key ... --strings-key <key>` or omit the metadata. |
| `invalid message usage ... (expected resource or empty)` | Manifest message `usage` (or `--usage` / batch JSON `usage` / `ain edit-source --usage`) must be empty or `resource`. Omit it or pass `--usage ""` to clear; use `resource` for resource-only messages excluded from unused/prune. |
| `key_max_length must be between 8 and 64` | Set `key_max_length` to an integer in `8..64`, or `0`/omit for the default 64; explicit `--key` values are never truncated. |
| Source text lookup is ambiguous | Duplicate source texts require `--key`/`--context` (or `--tag`) to disambiguate; prefer stable semantic keys or generated constants. |
| `frontend message ... is not included in any configured web target` / `swift message ... is not included in any configured swift target` | A static reference targets a frontend-visible message excluded by every relevant target (for example a shared message excluded by all web targets with `exclude_shared: true`, or a frontend key used by Swift when the `swift` target uses `message_scope: shared`). Adjust target filters, remove the reference, or add `ai18n-ignore` when intentional. Excluded dynamic-key literals do not violate and do not mark messages used. |
| `target ... filter selected 0 messages` | A target's `message_scope`/`message_namespace`/`message_keys`/`message_keys_file`/`exclude_shared` filters selected no messages. The error appends migration guidance; if a message namespace/scope/key change emptied this target, update the target's `message_namespace`/`message_scope`/`message_keys` (`empty-target guard triggered by this batch`) in two steps: `ain add --batch-file moves.json --no-generate`, update target config, then `ain update`. Fix the filter or set `allow_empty: true` only as a temporary escape hatch for intentionally empty output. |
| `go_output filter selected 0 messages (go_output_scope=..., go_output_namespace=...)` | `go_output_scope`/`go_output_namespace` (or a message namespace/scope change) selected no messages. Update `go_output_scope`/`go_output_namespace` accordingly (`empty-target guard triggered by this batch`) or disable `go_output` with `go_output: none`; `go_output` has no `allow_empty` bypass. Migrate metadata in two steps (`ain add --batch-file moves.json --no-generate`, update config, `ain update`). |
| `frontend_source_dirs entry ... skips subdirectory ... via frontend_skip_dirs (...)` (doctor warning) | A configured `frontend_skip_dirs` base name hides a subdirectory containing frontend source files; remove it from `frontend_skip_dirs` if those references should be checked. Built-in frontend skips are only test/build/vendor/output directories plus dot dirs, so app folders like `web/src/rpc`/`web/src/db` are scanned; generated `_connect` files are skipped and other generated trees need `ignore` (shared) or `scan_ignore` (`ain scan` only), both supporting trailing `/**`, or one-level/base-name `generated_file_patterns` globs (`*` does not cross `/`). |
| `--prune-unused does not take a tag/key selector` / `--compact is only valid with --prune-unused` / `--compact and --keep-slots cannot be used together` | Fix `ain remove` flags. `--prune-unused` takes no selector, `--compact` requires `--prune-unused`, and `--compact`/`--keep-slots` are incompatible. Stable tombstones (`removed_slots`) are the default for `--prune-unused`; messages with `usage: resource` and messages selected by configured `apple_strings` targets are protected. Tombstones set manifest `schema_version: 2` (or `3` when `identifier_slug` fields are present); older ai18n binaries reject unknown schema versions at the header with `unsupported manifest header`, so bump `generated_version` and upgrade before pruning. |
| `invalid or duplicate removed slot ...` / manifest slot errors with tombstones | Restore the manifest from version control or upgrade ai18n; writes keep `removed_slots` sorted ascending, and validation requires sorted unique positive 1-based slots covering `1..messages+removed_slots` together with message slots without overlap (`manifest removed_slots must be sorted ascending` otherwise). Manifests with tombstones use `schema_version: 2` (or `3` when `identifier_slug` fields are present); older ai18n binaries reject unknown schema versions at the header with `unsupported manifest header` instead of an opaque slot error or silent field loss. |
| `unsupported manifest header: got schema_version=...` | Manifest `schema_version` must be `1`, `2` (with `removed_slots` tombstones), or `3` (with `identifier_slug` fields). Other versions fail; older ai18n binaries before `1.2.0` also reject schema 2, and binaries predating schema 3 support reject schema 3, so upgrade ai18n and bump `generated_version` before using newer manifests with older binaries. |
| `duplicate .strings key "..."` | Two messages collide as `.strings` keys (`strings_key` → semantic key → tag); use distinct keys/`strings_key` values. Catalog mutations validate this atomically before writing. |
| `refusing to prune: ain check reports ... violation(s)` | `--prune-unused` refuses when Check violations make unused detection unreliable (missing scan dirs, unknown refs, stale generated files, translation errors); `unused_threshold` alone is ignored. Fix `ain check --json` violations, then retry. |
| `locale_dirs keys "..." and "..." normalize to the same locale` | `apple_strings` `locale_dirs` keys compare case/underscore-insensitively; keep one key per locale. |
| `manifest removed_slots must be sorted ascending` | Sort the tombstoned `removed_slots` list ascending in hand-edited manifests (normal `--keep-slots`/`--prune-unused` writes are sorted). |
| `ain doctor` shows `warnings:` | Non-fatal warnings flag non-`apple_strings` target output directories outside `scan_dirs`, frontend target directories not covered by `frontend_source_dirs` (TS/TSX/JS/JSX/MJS/CJS/Vue/Swift only), Go targets not covered by `go_source_dirs` (default `backend`, `cmd`), `frontend_skip_dirs` hiding frontend source subdirectories, runtime codegen targets (`go`, `go_runtime` (alias `go-runtime`), `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `vue_runtime` (alias `vue-runtime`), `angular`, `rust`, `php`, `java`, `csharp`/`cs`/`c#`, `ruby`/`rb`, `kotlin`/`kt`, `swift`) or built-in `go_output` that include `usage=resource` messages (`generate target <lang> (<output>) includes N usage=resource message(s) (<tags>); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output`; resource/data targets `apple_strings`, `markdown`, `template`, `locale_json`, `locale_json_keyed`, `namespace_manifest`, `key_map` do not trigger this warning), unused messages with `ain remove --prune-unused --dry-run` guidance (excluding `usage: resource` and `apple_strings`-selected messages), tombstoned manifests whose pinned `generated_version` is older than `1.2.0`, and `identifier_slug`/schema-3 manifests whose pinned `generated_version` is at or before `1.2.0` (non-fatal; exact message `manifest uses identifier_slug (schema_version=...); ai18n releases up to 1.2.0 predate schema_version 3 support and cannot read schema_version 3 manifests or may silently drop identifier_slug; bump generated_version to a schema_version 3 release and upgrade ai18n before editing with older binaries`; base-semver comparison strips `-`/`+`, so pinned `1.2.0` dev builds also warn conservatively, and compatibility warnings require a fully valid manifest header). `apple_strings` targets are excluded from `scan_dirs`/`frontend_source_dirs` coverage warnings, so do not add `macapp/Resources` there for generated `.strings` outputs. Add other target directories to the relevant scan list, keep resource-only messages in a dedicated namespace or filtered out of runtime targets, or review the skip/unused list; warnings do not change `ok`/exit status. |
| `doctor` warns `manifest uses removed_slots tombstones ...` | The manifest has `removed_slots` tombstones (`schema_version` 2, or 3 with `identifier_slug`) and a pinned `generated_version` base semver older than `1.2.0`. Older ai18n binaries before `1.2.0` reject schema 2 at the header with `unsupported manifest header`; schema 3 adds a note that it also requires a binary with schema 3 support (added after ai18n 1.2.0). Bump `generated_version` to at least `1.2.0` and upgrade ai18n before editing with older binaries. Pinned `1.2.0` or later emits no such tombstone warning. |
| `doctor` warns `manifest uses identifier_slug (schema_version=...)` | The manifest uses `identifier_slug`/schema 3 and a pinned `generated_version` base semver is at or before `1.2.0` (published `1.2.0` predates schema 3). Older binaries reject schema 3 at the header or may silently drop `identifier_slug` on older-schema manifests; bump `generated_version` to a schema_version 3 release and upgrade ai18n before editing with older binaries. A pinned version above `1.2.0` or unpinned emits no such warning. |
| `doctor` still hints `bump generated_version` | The pinned `generated_version` base semver (before `-`/`+`/leading `v`) differs from the running CLI's base version; same-release pseudo-versions or `+dirty` builds no longer trigger the hint. Update genuinely different pins when upgrading releases. |

## P.S. Common locale identifier codes (reference)

The complete built-in language-subtag reference table, formal BCP-47 locale
examples, and `locale_codes` guidance live in
[`docs/design.md#ps-common-locale-identifier-codes-reference`](design.md#ps-common-locale-identifier-codes-reference)
(localized in [`docs/design.zh-CN.md`](design.zh-CN.md),
[`docs/design.ja.md`](design.ja.md), [`docs/design.ko.md`](design.ko.md),
and [`docs/design.es.md`](design.es.md)).


## Migrating an existing catalog

For legacy nested JSON `migrate` (legacy keys accepted without `--allow-legacy-key`), batch `add --batch-file` (inline/file/stdin JSON; strict key validation applies to new/renamed explicit keys), semantic `key`/`context`, `placeholder_order`, frontend usage scanning, `doctor`, and generated `go_runtime`/`namespace_manifest` targets, see [`docs/frameworks.md#migrating-an-existing-catalog`](frameworks.md#migrating-an-existing-catalog) and [`docs/codegen.md#runtime-targets-namespaces-and-provenance`](codegen.md#runtime-targets-namespaces-and-provenance). For post-migration maintenance, `ain set-source-locale <locale> [--mapping-out <path>]` promotes a locale to canonical source (alias `ain convert --promote-locale <locale>`), `ain edit-source --key <key> --source "<text>" [--strings-key <key>]` edits source text and/or Apple `.strings` keys in place, `ain remove <tag|key> [--keep-slots]` removes a message (default compaction reports retagged variables; `--keep-slots` tombstones the slot in `removed_slots`), `ain remove --prune-unused [--compact] --dry-run` prunes all unused messages in one batch, and `ain merge <manifest.json|dir>` merges catalogs with the same seed/source locale. Apple `Localizable.strings`/`InfoPlist.strings` resources use `apple_strings` with built-in `<locale-dir>.lproj` directories (for example `en.lproj`/`zh-Hans.lproj`), optional `locale_dirs`, and per-message `strings_key` metadata.
