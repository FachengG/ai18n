# Technical reference

How `ai18n` is put together: data model, deterministic tag algorithm, readable
variable naming, validation engine, library API, and packaging. The design is
human-reviewable by construction: every message is traceable from its stable
tag and readable variable to translations, generated interfaces, and exact
`file:line` locations. For task walkthroughs see [`../README.md`](../README.md)
and [`TUTORIAL.md`](TUTORIAL.md); for config and CLI details see
[`configuration.md`](configuration.md) and [`cli.md`](cli.md).

## Architecture and component layout

| Component | Responsibility |
| --- | --- |
| `internal/core/catalog.go` (package `core`) | `Manager`: manifest and locale file loading/writing, seed and `TagCodec` via handyid, sequential slot allocation, locale-aware readable variable naming and manifest `locale_codes` resolution, placeholder/format-verb validation, Go `MessageKey` rendering, reference-location tracking, validation (`Check`), and Go AST scanning for `EN_<UNID>_<slug>` usages and raw `M("literal")` calls. |
| `internal/core/tools.go` (package `core`) | Strict JSON/YAML config (`ConfigFile`, `ConfigCandidates`, `FindConfig`, `LoadConfig`, `SaveConfig`, `ApplyConfig`, `Config` including `locations_db`, `ignore`, `scan_dirs`, `scan_ignore`, using `gopkg.in/yaml.v3`), CSV/TSV translation table export/import, and multi-language code generation for React, Vue, Angular, Go, Python, JavaScript/TypeScript, Rust, PHP, Java, C#, Ruby, and Kotlin. |
| `internal/core/scan.go` (package `core`) | Hardcoded-copy scanner (`Manager.Scan`, `ScanReport`, `ScanFinding`, `FormatScanFinding`): raw `i18n.M("literal")` errors and heuristic JSX/JS/Go/Python user-text warnings, ignore comments/files, skipped directories, `ignore.go` shared ignore rules, scanner-only `scan_ignore`, `scan_allowlist`, and warning-kind `scan_ignore_kinds` handling. |
| `internal/core/ignore.go` (package `core`) | Shared ignore matcher (`IgnoreFileNames` = `.ai18nignore`, `ai18nIgnore`; `ignoreMatcher`): project config `ignore` plus layered directory ignore files with gitignore-like glob compilation and matching (`*`, `**`, `?`, `[...]`, leading `/` anchoring, trailing `/`, trailing `/**`, `!` negation); used by Go source discovery, the SQLite index, `watch`, and the scanner. |
| `internal/core/locations.go`, `internal/core/locations_db.go`, `internal/core/locations_db_stub.go` (package `core`) | SQLite variable-location index (`LocationRow` with 1-based `line` and 0-based `start_byte`/`end_byte`, `LocationFilter`, `Manager.Locations`, metadata-based incremental `refreshLocationsIndex` called by `Manager.Update`) backed by pure-Go `modernc.org/sqlite`; WebAssembly builds use a stub (`locations_db_stub.go`). |
| `internal/core/watch.go` (package `core`) | Live source watcher: `DefaultWatchInterval` (`30s`), `MinWatchInterval` (`100ms`), `MaxWatchInterval` (`24h`), `ValidateWatchInterval`, `Manager.Watch(ctx, interval, onChange)`, and `sourceMetadataSignature` (path, size, nanosecond mtime) polling. |
| `internal/localeid` | Built-in language-subtag → uppercase identifier token table (88 world languages; unknown subtags uppercased, empty → `XX`). |
| `internal/cli/cli.go` + `cmd/ain/main.go` / `cmd/ai18n/main.go` | Shared CLI implementation: full subcommand dispatch (init, new-locale, add, set, search, update, check, generate, missing, scan, locations, watch, status, doctor, migrate, convert, export, import, completion, version, help), interspersed flag parsing, config auto-discovery/`--config` override, terminal prompts, `--json` reports on every subcommand except `completion`, completion scripts, and exit codes. `cmd/ain` is the primary `ain` binary; `cmd/ai18n` is a deprecated compatibility wrapper sharing the same implementation. |
| `cmd/ai18n-wasm/main.go` and `npm/` | Go-compiled WebAssembly bridge exposing sync constants/tag/variable/locale-code helpers on `globalThis.__ai18n`, and the npm package (`npm/bin/ain.cjs` CLI launcher, `npm/index.mjs` + `index.d.ts` JS/TS API, `npm/wasm/` artifacts). |
| `.ai18n.json` / `.ai18n.yaml` / `.ai18n.yml` / `ai18n.yaml` / `ai18n.yml` / `ai18n.json` | Project config (schema version 1, same snake_case fields in JSON or YAML): primary locale, file paths, `locations_db`, Go source scan directories, shared `ignore`, scanner directories/ignores, and codegen targets. Auto-discovered in priority order; `.ai18n.json` is the default `init` output. |
| `manifest.json` | Catalog metadata (`schema_version`, `seed`, `source_locale`, `tag_prefix`, `tag_length`, optional `locale_codes`) and the ordered list of messages (`tag`, `source`, `locations`). |
| `locales/<locale>.json` | One JSON object per locale mapping every manifest tag to its text. The primary locale file maps tags to canonical source strings. |
| Generated interfaces | `go_output` (`messages_gen.go`) plus every configured `generate` target, all deterministic; every generated file except the PHP output carries a `Code generated by ai18n ... DO NOT EDIT.` header comment. |
| Exported tables | `tag,variable,source` plus one column per existing locale, in sorted locale order; `variable` uses the same manifest `locale_codes` token as generated interfaces. |
| Location index | `backend/i18n/locations.sqlite` (config `locations_db`): SQLite tables `indexed_files(file, sha256, size, mtime_ns, scanned_at)`, `message_locations(tag, variable, source, file, line, start_byte, end_byte)`, and `index_meta(key, value)` (semantic-key/tag/source/extraction fingerprint). Maintained incrementally by `ain update`/`ain watch` (metadata fast path on size + nanosecond mtime when the fingerprint matches; SHA-256 fallback; missing/changed fingerprint forces full reparse). |

Repository layout:

- `ai18n.go` (package `ai18n`) — public facade re-exporting types, functions, constants, and variables from `internal/core` (including `MessageInput`, `MessageSelector`, `AddOptions`, `AddBatchReport`, and `DoctorReport`).
- `internal/core/catalog.go` — manifest/locale manager, seed and tag codec via handyid, Go
  `MessageKey` output, validation, and Go source scanning.
- `internal/core/scan.go` — hardcoded-copy scanner.
- `internal/core/ignore.go` — shared ignore matcher for config `ignore` and directory
  `.ai18nignore`/`ai18nIgnore` files (gitignore-like patterns).
- `internal/core/tools.go` — JSON/YAML config, translation table import/export, and
  multi-language and React/Vue/Angular code generation.
- `internal/core/locations.go`, `internal/core/locations_db.go`, `internal/core/locations_db_stub.go` — SQLite
  variable-location index and WebAssembly stub.
- `internal/core/watch.go` — incremental source watcher (`Manager.Watch`) with metadata
  polling (`sourceMetadataSignature`).
- `internal/localeid/localeid.go` — built-in locale identifier code table.
- `internal/cli/` — shared CLI implementation; `cmd/ain/` — primary `ain` wrapper; `cmd/ai18n/` — deprecated compatibility wrapper.
- `cmd/ai18n-wasm/` — WebAssembly bridge; `npm/` — npm CLI launcher and JS/TS API.
  staging; `.github/workflows/` — CI, release, and npm publish workflows.
- `examples/` — four committed, CI-checked examples (`vue/`: Go + Vue,
  `react/`: Python + React, `angular/`: JavaScript/Node.js + Angular,
  and `readme/`: multilingual README generator),
  with paired apps carrying `backend/i18n/` (manifest, locales,
  `locations.sqlite`, generated messages) and `frontend/`.
- `internal/tests/` — black-box library behavior suite (`internal/tests/catalog_test.go`) and
  end-to-end CLI suite against the built binary (`internal/tests/cli_test.go`).
- `examples/vue/backend/i18n/i18n_test.go` — Go runtime translation tests;
  `examples/react/backend/tests/test_runtime.py` — Python runtime tests;
  `examples/angular/backend/server/test.mjs` — Node.js runtime + HTTP tests.

## Core concepts

`ManifestMessage` optionally carries semantic metadata (`key`, `context`, `description`, `namespace`, `scope`; all omitted from JSON when empty). A non-empty `key` must be unique and drives generated variable names and key maps (`MessageKeys`/`messageKeys`/`MESSAGE_KEYS`); without a key, `(source, context)` must be unique, so identical source text can appear in multiple contexts or keys with different translations. Empty metadata preserves the original manifest and generated output byte-for-byte.

| Concept | Meaning |
| --- | --- |
| **Primary language / primary locale** | The canonical source language chosen for this project with `ain init --source-locale <locale>`. Every other locale is an additional language. |
| **Additional language / locale** | Any other BCP-47 locale tag you translate into (`zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `it-IT`, `ar`, ...). Locale files are created with `ain new-locale` or automatically by `ain add --translation`. |
| **Message** | One human-readable text in the primary language with a canonical source string, for example `"Repay Shareholder Loan"` or `"Welcome, {name}"`. |
| **Seed** | The string stored as `manifest.json` `"seed"` that drives tag generation. Built-in stable default: `"ai18n"`. Every tag depends on the seed and slot. |
| **Slot** | The 1-based sequential catalog index. Slots fill 4-character tags first, then 5 through 12 characters as each width segment fills. The first message added is slot 1, the second slot 2, and so on. |
| **Tag** | A short stable ID of the form `<UNID>` (4–12 characters for Basic/default seeds; opt-in Enhanced-profile seeds are 4–16 characters with checksum + readability), for example `DrFj`. Assigned once from the next sequential slot and never recomputed from the text. |
| **Variable** | A readable, locale-aware generated identifier of the form `<M\|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`: `EN_DrFj_repay_shareholder_loan` (Go), `EN_DrFj_repay_shareholder_loan` (React/Vue/Angular/Python/JS/TS), or `EN_DrFj_repay_shareholder_loan` (uppercase-constant targets). Used in code instead of raw strings. |
| **Manifest** | `manifest.json`: the catalog metadata (`schema_version`, `seed`, `source_locale`, `tag_prefix`, `tag_length`, optional `locale_codes`) and messages with tag, canonical source, and reference locations. |
| **Locale file** | `locales/<locale>.json`: a JSON object mapping every tag to its text in that locale. The primary locale file maps tags to the canonical source strings. |
| **Locale identifier code** | The uppercase token used as `<PRIMARY>` in variable names. Derived from the language subtag via `manifest.json` `locale_codes` or the built-in table in `internal/localeid` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`, ...; unknown subtags uppercased; empty → `XX`). |
| **Generated interface** | A language-native module emitted from the manifest: Go `MessageKey` variables (or generic constants), React/Vue/Angular constants and runtimes, and Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin constants. |
| **Location** | A Go source file that references a generated variable or contains an exact known semantic-key literal in an i18n-importing file; kept current in the manifest and in the SQLite index by `ain update`/`ain watch` and used to detect unused messages. |
| **Location index** | `backend/i18n/locations.sqlite` (config `locations_db`): per-usage `tag`, `variable` (generated variable or `key:<semantic-key>`), `source`, `file`, 1-based `line`, and 0-based `start_byte`/`end_byte` offsets of the `i18n.VarName` selector or key string literal queried by `ain locations`. Maintained via metadata (size + nanosecond mtime) reuse and SHA-256 content checks, invalidated by `index_meta.semantic_keys` (semantic keys + tag/source + extraction version) when absent or changed. |
| **Ignore rules** | Project config `ignore` plus directory `.ai18nignore`/`ai18nIgnore` files excluded from Go source discovery, the SQLite index, `watch`, and `scan` (scanner-only `scan_ignore` adds more). |
| **Scanner** | `ain scan`: best-effort detector for raw `i18n.M("literal")` errors and suspected hardcoded frontend/backend copy warnings. |

Placeholders come in two styles and `ain check` validates both in every
locale against the canonical source:

- **Go-style format verbs** (`%s`, `%d`, `%0.2f`, `%v`, ...):
  `%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]` tokens must keep the same count and order.
  The scanner recognizes literal `%%` and ordinary prose percentages such as
  `100% complete` / `100% organic` (digits followed by `%` + space + letter)
  rather than misreading them as `% c` verbs; real format verbs are still
  validated.
- **Brace placeholders** (`{name}`, `{count}`, `{user_name}`, ...):
  `\{[A-Za-z0-9_]+\}` tokens must keep the same count and order by default;
  mismatches fail with `placeholder count mismatch` or `placeholder order
  mismatch (set placeholder_order: any to allow reordering)`. Setting
  `placeholder_order: any` in config accepts the same placeholder multiset
  (names and counts) in any language-specific order.

The React/Vue/Angular `t(tag, params)` helpers interpolate `{name}` from
`params`; Go
code can use `fmt.Sprintf` with format verbs or replace braces explicitly;
Python can use `str.format(...)` after translation.

### Manifest and locale files

Manifest message entry:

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
      "source": "Repay Shareholder Loan",
      "locations": ["backend/handlers/loans.go"]
    }
  ]
}
```

A locale file maps the same tags to text:

```json
{
  "DrFj": "Rembourser le prêt de l'actionnaire"
}
```

An optional `locale_codes` object may override identifier tokens per language
subtag or full locale (keys must be valid locale tags; values must be 1–16
ASCII letters/digits starting with a letter):

```json
{
  "locale_codes": { "en": "ENG", "tlh": "KLI" }
}
```

`Manifest.LocaleIdentifierCode(locale)` checks the custom map first (exact
normalized locale, then language subtag), then falls back to
`internal/localeid`. `ain check` validates every key and value.

Generated Go `MessageKey` variables:

```go
// Code generated by ai18n. DO NOT EDIT.

package i18n

// Generated message keys (source text + stable variable-length tag suffix).
var (
	// EN_DrFj_repay_shareholder_loan is "Repay Shareholder Loan" (DrFj).
	EN_DrFj_repay_shareholder_loan = MessageKey{source: "Repay Shareholder Loan", tag: "DrFj"}

	// EN_JF34_welcome_name is "Welcome, {name}" (JF34).
	EN_JF34_welcome_name = MessageKey{source: "Welcome, {name}", tag: "JF34"}
)
```

## Seed and tag algorithm

Tags are computed by `github.com/FachengG/handyid v1.0.8` (frozen format v1)
from the seed and a 1-based slot. The built-in default is the stable constant
`ai18n.DefaultSeed = "ai18n"`, which `ain init` and `Manager.Init` store in
`manifest.json`. The seed can be customized only at init:

- `ain init --source-locale en-US --seed <seed>` stores an explicit custom
  seed. Any seed containing non-whitespace is accepted, except handyid
  Structured Seeds with the v1.0.8 producer-signature feature enabled (catalog
  tags are unsigned; those are rejected with an `unsupported catalog seed`
  error; surrounding whitespace is trimmed and the stored seed is used verbatim
  as bytes).
- `ain init --source-locale en-US --random-seed` generates a
  cryptographically random **Structured Seed** using handyid Basic encoding
  options plus readability (`max_consecutive_same=1`, no adjacent identical
  characters; no checksum; 4–12-char tags): a 128-bit CSPRNG Master Seed,
  HKDF-SHA-256-derived encoding seed, canonical config, and SHA-256 integrity
  digest (`<master_hex32>.HIDSEED1.<config_b64url>.<sha256_hex>`).
  `--seed-profile enhanced` opts into handyid Enhanced (checksum + readability
  with checksum-boundary check, 4–16 chars) instead; `basic`/`custom` selects
  the default. `RandomSeedWithProfile("basic"|"custom"|"enhanced")` exposes the
  same choice to Go callers. The generated seed is stored in both the config
  `seed` field and `manifest.json`, so it is preserved in version control. It
  exists for projects that intentionally want a separate tag namespace.
- `--seed <value>` accepts legacy seeds or unsigned handyid Structured Seed
  strings. Structured Seeds are parsed and integrity-checked, and
  `NewTagCodec` uses the generator configuration embedded in the seed (by
  default ai18n generates Basic encoding + no-adjacent-identical readability,
  4–12 chars, no checksum; `--seed-profile enhanced` generates Enhanced
  profile, 4–16 chars with checksum). Handyid v1.0.8's optional short producer
  signature requires an external signing key and is not modeled by catalog
  config, so signature-enabled Structured Seeds are rejected with a clear
  `unsupported catalog seed` error instead of producing empty tags.
  `TagCodec.MinLength`/`MaxLength` report the configured bounds;
  `TotalSlotsBig` exposes exact capacity. Note: handyid v1.0.8 applies all
  readability rules to the complete final ID, including any checksum
  character, and enforces boundary checks whenever checksum is enabled. Tags
  for ai18n's default, Basic, Enhanced, and Cryptographic seeds are unchanged,
  but an externally generated v1.0.7 Structured Seed that relied on
  `check_checksum_boundary: false` or other partial-ID readability semantics
  can map slots differently after the upgrade; verify tags before adopting
  such an external seed. Default generated random seeds
  decode to handyid config profile `"custom"` (Basic encoding + readability
  enabled, no checksum), not the named `basic` profile; opt-in Enhanced
  random seeds decode to `"enhanced"`. `--seed` and `--random-seed` are
  mutually exclusive, and `--seed-profile` requires `--random-seed`.
- The resolved seed (default, explicit, or generated) is written to the config
  `seed` field; `Check` fails if config `seed` and `manifest.seed` disagree.

On custom seeds the CLI prints: `warning: custom seed controls every generated
tag; it is stored in the project config seed field and manifest.json; changing
or losing it later resets all tags (manifest entries, locale keys, generated
constants and code references)`. With `--json` the warning is omitted from
stderr and the `init` report instead includes `custom_seed: true` plus the
full seed and decoded seed diagnostics.
Human `init`/`doctor`/`status` output shortens seeds longer than 40 Unicode
code points (not grapheme clusters) to the first 12 code points plus `...`
(with an init hint pointing at config/manifest). Slicing is rune-safe so
multi-byte UTF-8 seeds are never split, though combining marks/emoji ZWJ
sequences may split between code points while remaining valid UTF-8.
`doctor --json`/`status --json` always include both full `seed` and
`seed_display` keys (even for short seeds, where both equal the seed value
such as `"ai18n"`; both are empty strings when no manifest seed is
available). They also always include decoded diagnostics from
`InspectSeed(seed)`: `seed_kind` (`structured`/`legacy`/`invalid`, empty for
no seed), `seed_profile` (structured config profile such as `custom` or
`enhanced`; `basic` for legacy format-v1 seeds; `invalid` for invalid
non-empty seeds), `seed_min_length`,
`seed_max_length`, `seed_checksum`, `seed_readability`, and
`seed_cryptographic`. Human `init`/`doctor`/`status` lines include
`profile=<profile>` (or `profile=unknown` when unavailable). The built-in
`ai18n` seed is stable and appropriate for most projects.

### Steps

1. **Shuffled alphabet.** Start from the 20-character alphabet
   `3457DFHJPRTaefhjnrty` (case-sensitive; look-alike glyphs such as
   `0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`,
   `V/v`, and the `K/k` pair are excluded). handyid performs a deterministic
   Fisher-Yates shuffle: for `i` from 19 down to 1, compute
   `SHA-256(seed + ":shuffle:" + decimal(counter))`, take the first eight
   bytes as a big-endian `uint64`, derive `j = next mod (i+1)`, and swap
   positions `i` and `j`; `counter` increments on each iteration. For the
   default seed `ai18n` this yields `5DP7fe4JRTFyn3trHajh`.
2. **Round coefficients.** For rounds `0..3`, handyid derives constants from
   `SHA-256(seed + ":" + decimal(round))`: `k2`, `k1`, and `salt` in
   `[1, 1000003]`, and `k0` in `[0, 1000002]`.
3. **Fixed-width segments.** For the Basic/default profile, slots fill
   4-character codes first, then 5, 6, and so on up to 12. Each width `w`
   owns `20^w` slots. The total across widths 4–12 is
   `sum(20^4..20^12) = 4,311,578,947,360,000`. The opt-in Enhanced profile
   (checksum + readability with checksum-boundary check) embeds feature
   configuration and supports total lengths 4–16; its constrained capacity is
   exposed exactly by `TagCodec.TotalSlotsBig()` (it exceeds int64 for common
   Enhanced configurations).
4. **Four-round Feistel PRP.** For a zero-based index inside a width segment,
   split it into base-20 halves with moduli `20^floor(w/2)` and
   `20^ceil(w/2)` and apply four Feistel rounds
   `(a, b) -> (b, a + f(b) mod aMod)`, where `f(x)` is a deterministic
   quadratic polynomial using the round coefficients; the two moduli swap
   each round. A Feistel network is invertible for any `f`, so the mapping is
   a permutation of the entire segment: gapless, collision-free, and exactly
   reversible.
5. **Encode/decode.** Encoding permutes the segment index, renders it as
   most-significant-first base-20 digits, and maps digits through the seeded
   shuffled alphabet; decoding reverses the steps to recover the slot. There
   is no runtime randomness, clock, map-order dependence, collision retry,
   salt, or database lookup.
6. **Stability and consequences.** Tags are persisted in `manifest.json`;
   decoding and validation use the stored seed. The format (v1), alphabet,
   shuffle, and Feistel construction are frozen with persisted tags. Changing
   or losing the seed after messages exist changes every slot-to-tag mapping,
   so all persisted tags, locale keys, generated constants, and code
   references become invalid and `ain check` fails. Only set a custom seed
   at `ain init --seed` or `--random-seed` before adding messages (and
   store the manifest seed safely, since a random seed cannot be reconstructed
   from the default), or plan a full migration.

### Width segments and boundary values

Each width segment fills completely before allocation moves to the next:

| Width | Capacity (`20^w`) | Slot range | Boundary note |
| --- | --- | --- | --- |
| 4 | 160,000 | 1 – 160,000 | Slot 1 is the first 4-char tag; slot 160,000 is the last 4-char tag. |
| 5 | 3,200,000 | 160,001 – 3,360,000 | Slot 160,001 is the first 5-char tag; slot 3,360,000 is the last. |
| 6 | 64,000,000 | 3,360,001 – 67,360,000 | Slot 3,360,001 is the first 6-char tag. |
| 7 | 1,280,000,000 | 67,360,001 – 1,347,360,000 | Cumulative capacity after width 7: 1,347,360,000. |
| 8 | 25,600,000,000 | 1,347,360,001 – 26,947,360,000 | |
| 9 | 512,000,000,000 | 26,947,360,001 – 538,947,360,000 | |
| 10 | 10,240,000,000,000 | 538,947,360,001 – 10,778,947,360,000 | |
| 11 | 204,800,000,000,000 | 10,778,947,360,001 – 215,578,947,360,000 | Slot 215,578,947,360,001 is the first 12-char tag. |
| 12 | 4,096,000,000,000,000 | 215,578,947,360,001 – 4,311,578,947,360,000 | Slot 4,311,578,947,360,000 is the final Basic/default slot. |

For the Basic/default profile, slots outside `1..4,311,578,947,360,000` are
rejected (`tag space exhausted` when allocating, or an invalid tag when
decoding). All tags use no prefix; the manifest header pins the frozen
`tag_prefix = ""` and minimum width `tag_length = 4`: codes are 4–12
characters for Basic/default seeds. Enhanced-profile Structured Seeds instead
use checksum + readability-constrained bare UNID codes of 4–16 characters;
their exact capacity is `TotalSlotsBig()`.

Example mappings:

| Seed | Shuffled alphabet | Slot 1 | Slot 2 | Slot 3 | Slot 4 |
| --- | --- | --- | --- | --- | --- |
| `ai18n` (built-in default) | `5DP7fe4JRTFyn3trHajh` | `DrFj` | `JF34` | `JehP` | `eH3P` |
| `<structured-seed>` (example `--random-seed` value) | derived by handyid from the 128-bit Master Seed / stored Structured Seed config | not pinned (each structured seed maps slots differently) | | | |

`TotalSlots` is `4,311,578,947,360,000` for Basic/default seeds (the table
and slot-limit sentence above); handyid's tests pin that sum as
`sum(20^4..20^12)`. `TotalSlotsBig` reports the exact capacity for every seed
(including Enhanced profiles whose capacity can exceed int64). The format,
alphabet, shuffle, and Feistel construction are frozen with persisted tags
and must not change.

## Variable name derivation

Generated identifiers follow the locale-aware pattern:

```text
<PRIMARY>_<UNID>_<slug>
```

- **Prefix and case:** every target uses `<PRIMARY>_<UNID>_<slug>` with the
  UNID immediately after the locale token. Go `MessageKey` variables and
  lowercase-target modules (`python`, `javascript`, `typescript`, `react`,
  `vue`, `angular`) use lowercase slug words (`EN_DrFj_repay_shareholder_loan`);
  uppercase-constant targets (`rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`)
  use `<PRIMARY>_<UNID>_<SLUG>` (`EN_DrFj_REPAY_SHAREHOLDER_LOAN`). The UNID
  keeps names unique even when two messages share the same readable slug.
- **Meaningful words:** up to 8 words from the source text, extracted as
  Unicode letters/digits runs and joined by `_`, lowercased, at most 64 runes
  (otherwise the slug is `message`). For example `"Repay Shareholder Loan"`
  becomes `repay_shareholder_loan`; `"Welcome, {name}"` becomes
  `welcome_name` (braces and punctuation split words).
- **Primary locale code:** the uppercase token is resolved by
  `Manifest.LocaleIdentifierCode(locale)`: first a matching entry in the
  manifest's optional `locale_codes` map (exact normalized locale key, then
  language subtag), then the built-in common-language table in
  `internal/localeid/localeid.go` (88 world-language subtags: `en`→`EN`,
  `zh`→`CN`, `ja`→`JP`, `ko`→`KR`, `fr`→`FR`, `it`→`IT`, `de`→`DE`,
  `es`→`ES`, `pt`→`PT`, `ru`→`RU`, `ar`→`AR`, `hi`→`HI`, `bn`→`BD`,
  `sw`→`KE`, `ta`→`IN`, `te`→`TE`, `vi`→`VI`, `yue`→`HK`, etc.). Unknown
  language subtags are uppercased as-is; an empty subtag becomes `XX`.
  Note that the built-in token is based only on the language subtag, so
  variants sharing a language share a code (`zh-CN`/`zh-TW` → `CN`,
  `pt-BR`/`pt-PT` → `PT`, `en-US`/`en-GB` → `EN`), unless a custom
  `locale_codes` entry overrides an exact locale or subtag. Custom values must
  be 1–16 ASCII letters/digits starting with a letter and are stored/used
  uppercase. See the P.S. reference section in
  [`design.md`](design.md#ps-common-locale-identifier-codes-reference)
  (and its localized counterparts `design.zh-CN.md`, `design.ja.md`,
  `design.ko.md`, `design.es.md`) for the built-in reference list.
- **Original Unicode vs romanization fallback:** all currently supported
  targets accept Unicode letters directly in identifiers, so the original
  source words are kept (for example `CN_eH3P_美好的一天`). The naming code
  also has a fallback that romanizes/pinyinizes words with
  `github.com/mozillazg/go-unidecode v0.2.0` into lowercase ASCII identifier
  words (for identifier policies that cannot accept Unicode). The suffix is
  the bare UNID (`DrFj`), so the variable remains
  unique and stable.

`MessageVarName(sourceLocale, source, tag)` returns the exported Go variable
name using the built-in `localeid` table; `ai18n.LocaleIdentifierCode(locale)`
exposes the same built-in lookup. Codegen, manifest location mapping, and the
export table `variable` column use `Manifest.LocaleIdentifierCode`, so a
custom `locale_codes` token applies everywhere consistently (with uppercase
slugs for constant-style targets).

## Validation engine

`ain check` runs a fixed validation pipeline, collects every violation
instead of stopping at the first, and exits `1` when any violation exists (the
terminal summary shows up to 80 violations; `--json` includes the full list):

- **Manifest header:** `schema_version == 1`, frozen `tag_prefix` (`""`) and
  `tag_length` (4), non-empty valid `source_locale`, non-empty valid seed.
  Optional `locale_codes` entries must have valid locale-tag keys and values of
  1–16 ASCII letters/digits starting with a letter (failures report
  `invalid locale_codes key ...` / `invalid locale_codes value ...`).
- **Message entries:** non-empty tag/source, unique tags and sources, tag
  decodes under the manifest seed, and the decoded slots cover exactly 1..N
  without duplicates or gaps (a violation catches a changed seed or
  hand-edited tags). Tags are assigned in sequential slot order.
- **Locale files:** the primary locale file exists; every locale contains
  every manifest tag with a non-empty value; no unknown tags; the primary
  locale value equals the canonical source.
- **Generic language rules keyed only by declared locale codes:** `en*`
  locales reject CJK characters (Han, CJK punctuation, full-width forms); an
  `en*` primary locale also rejects CJK in sources. No language is hardcoded.
  Every other locale is accepted as written, including RTL locales such as
  `ar`, `he`, `fa`, and `ur`.
- **Format verbs:** tokens matching
  `%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]` (excluding literal `%%` and prose
  percent phrases such as `100% complete`) must have the same count and order
  in every translation as in the canonical source (`fmt verb count mismatch` /
  `fmt verb order mismatch`).
- **Brace placeholders:** tokens matching `\{[A-Za-z0-9_]+\}` (`{name}`,
  `{count}`, ...) must have the same count and order in every translation as
  in the canonical source by default (`placeholder count mismatch` /
  `placeholder order mismatch`); `placeholder_order: any` requires the same
  multiset of placeholder names instead of the same order.
- **Reference locations:** manifest `locations` equal the files that actually
  reference each generated variable or contain an exact known semantic-key
  literal in an i18n-importing Go file (`ain update` refreshes them,
  honoring project `ignore` and directory ignore files).
- **Generated freshness:** the `go_output` file (unless `none`) and every
  configured `generate` target must byte-match regeneration from the current
  manifest.
- **Go AST scan:** non-test Go files under `go_source_dirs` that import a
  package whose import path is `i18n` or ends in `/i18n` are parsed (respecting
  `ignore` and directory ignore files); calls of the form `i18n.M("literal")`
  (using the import's local name) fail with `file:line`. Built-in skip
  directories are dot-prefixed names plus `rpc`, `db`, `i18n`, `testdata`,
  `node_modules`, `vendor`, `dist`, `build`, and `tmp`; `go_skip_dirs` adds
  more base names. Unknown `i18n.EN_*` generated variable references (a
  variable not in the manifest) are also violations. Exact known manifest
  semantic-key string literals in these i18n-importing Go files count as
  usages and feed manifest locations, while ignoring blank-import-only files,
  import paths and struct tags. Distinctive keys containing a delimiter
  (`.`, `_`, `-`, `/`, or `:`) match anywhere in such files; ambiguous
  simple-word keys (for example `ok` or `error`) require an i18n lookup call
  (`TranslateKey`/`Translate`/`T` arguments), a `key`-named composite field,
  or a `key`-named variable/assignment target (`TranslateForScope` uses key arg index 2) so ordinary map values/status
  strings do not become false usages. Context-free literal matching only
  applies to keys present in the manifest; a literal in the explicit key
  argument of a direct `TranslateKey(...)` call is instead reported as an
  `unknown message key` violation when no manifest message has that key
  (while unknown ordinary string literals remain ignored).
- **Unused messages** are counted and reported as `unused_entries` in the
  human summary (JSON field `unused`) but do not fail. `--json` emits the
  structured `CheckReport`.

Additional validation applies whenever a translation is written by `add
--translation`, `set`, `import`, or validation: translations must be non-empty
(except scaffolds in non-primary locales, which `check` reports as missing),
the primary locale value must equal the canonical source, an `en*` locale
must not contain CJK, and format verbs and brace placeholders must match the
source in count and order. The SQLite location index is derived by `update`
and is not itself validated by `check`; `check` always parses Go sources
directly.

### `CheckReport` JSON shape

```json
{
  "locales": ["en-US", "zh-CN"],
  "messages": 2,
  "vars": 2,
  "usages": 0,
  "used": 0,
  "frontend_usages": 0,
  "frontend_dynamic_usages": 0,
  "frontend_used": 0,
  "unused": 2,
  "violations": []
}
```

`used` counts messages referenced by Go locations or frontend scanning;
`frontend_usages` counts static frontend identifier/key-call matches;
`frontend_dynamic_usages` counts exact known semantic-key string literal
occurrences outside static calls (metadata resolved through `t(variable)`);
`frontend_used` counts distinct frontend-referenced messages. `unused` counts
messages with neither Go locations nor frontend references. Missing
`frontend_source_dirs` directories, unknown frontend identifiers/keys, and
`unused_threshold` overruns (or `--max-unused`) are violations.

## SQLite location index and incremental scanning

`ain update` (and every update triggered by `ain watch`) incrementally
refreshes the variable-location index at `locations_db` (default
`backend/i18n/locations.sqlite`, relative to the project root) after
refreshing manifest locations and generated files. `ain add` refreshes
generated files but does not sync the index; run `ain update` before
querying it. `ain check` remains a full independent Go AST scan and never
reads the index.

- **Engine:** pure-Go `modernc.org/sqlite` (no CGO), so release binaries stay
  static and cross-compile. WebAssembly builds compile `internal/core/locations_db_stub.go`
  instead: `refreshLocationsIndex` returns an error and `Locations` reports
  that the index is unavailable.
- **Schema:** `indexed_files(file TEXT PRIMARY KEY, sha256 TEXT NOT NULL,
  size INTEGER NOT NULL, mtime_ns INTEGER NOT NULL, scanned_at TEXT NOT NULL)`
  and `message_locations(tag, variable, source, file, line, start_byte,
  end_byte)` with primary key `(tag, file, start_byte)` and indexes
  `idx_message_locations_file(file, line, start_byte)` and
  `idx_message_locations_variable(variable)`, plus
  `index_meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)`. `index_meta`
  stores a `semantic_keys` fingerprint over the sorted manifest semantic keys
  with their tag/source mapping and extraction version; when it is missing (for
  example upgrading an older database) or changes (keys added/removed/renamed,
  or a key's tag/source changed), `refreshLocationsIndex` forces one full
  reparse so cached semantic-key rows are refreshed instead of repeated
  forever by the metadata/SHA fast paths.
- **Incremental scan:** each update walks the configured Go source
  directories through `sourceFiles` (built-in Go skips plus project `ignore`
  and directory `.ai18nignore`/`ai18nIgnore` files). For each file it first
  compares the on-disk `size` and nanosecond `mtime_ns` with `indexed_files`:
  when both match, the stored `message_locations` rows are reused **without
  reading the file content at all**. Otherwise it reads the file and computes
  SHA-256: if the hash matches the stored hash, it is a metadata-only change
  (for example `git touch`), so the rows are kept and only `size`, `mtime_ns`,
  and `scanned_at` are updated; a different hash (or a new file) is parsed
  with `go/parser` and replaces that file's rows; rows and `indexed_files`
  entries for deleted files are removed, and `index_meta.semantic_keys` is
  updated in the same transaction. All work commits in one transaction, and
  unknown variable names/semantic keys are validated before the database
  commit so a failure never leaves a partial index. Semantic-key literal
  usages are stored with `variable = "key:<key>"` and the literal's byte
  range; generated-variable rows keep the variable name and selector range.
- **Metadata caveat:** an edit that preserves both file size and nanosecond
  mtime matches the fast path and is not re-read until the metadata changes;
  `ain check` remains a full independent AST scan and does not consult the
  index.
- **Byte offsets:** `line` is 1-based (human-friendly) and `start_byte` /
  `end_byte` are 0-based byte offsets in the UTF-8 file covering the full
  `i18n.VarName` selector expression (for example the bytes of
  `i18n.EN_DrFj_repay_shareholder_loan`) or the full quoted semantic-key
  string literal, so agents can edit the exact reference without searching.
  Invalid ranges cannot be produced by the AST positions.
- **Rows:** one row per generated variable usage (`variable` is the generated
  variable name using the manifest `locale_codes` token) and per exact known
  semantic-key string literal in scanned Go sources (respecting `ignore` and
  directory ignore files; `variable` is `key:<key>` and byte offsets cover the
  string literal). Returned usages (including reused rows) also drive the
  manifest `locations` refresh in the same `Update` call.
- **Query API:** `Manager.Locations(LocationFilter)` (and `ain locations`)
  returns `[]LocationRow` ordered by `file`, `line`, `start_byte`, `tag`. `Tag`
  and `Variable` match exactly; `Source` and `File` match substrings. A missing
  database returns
  `locations database not found: <path> (run "ain update" first)`; with
  `locations_db: none` it returns `locations index is disabled (locations_db: none)`.

## Incremental watch

`ain watch [--interval <duration>] [--once]` (`Manager.Watch`) runs an
initial `Update` immediately, then polls a metadata signature
(`sourceMetadataSignature`) of the scanned Go files at the interval. The
signature hashes only each file's relative path, `size`, and nanosecond
`mtime_ns` — it reads no file content — and respects project `ignore` and
directory ignore files. When the signature changes, `Update` runs again
(incrementally refreshing the SQLite index for changed files via the metadata
fast path and SHA-256 check, manifest locations, and generated files) and
reports the `UpdateReport`; it stops cleanly when the context is canceled
(SIGINT/SIGTERM in the CLI). `--once` runs one update and exits. Bounds:
`DefaultWatchInterval` = `30s`, `MinWatchInterval` = `100ms`,
`MaxWatchInterval` = `24h`, `ValidateWatchInterval(duration)` rejects
out-of-range values; the interval comes from `--interval`, then config
`watch_interval` / `Manager.WatchInterval`, then the default. `Manager.Watch`
also checks its final interval with `ValidateWatchInterval`. Because detection
compares only metadata, an edit preserving both size and nanosecond mtime is
not observed until the metadata changes; `ain check` remains a full
independent AST scan.

**Cross-platform design (air-style polling).** `watch` intentionally has no
fsnotify/inotify event backend: like [air](https://github.com/air-verse/air)'s `poll = true` / `poll_interval`
fallback, it relies on deterministic metadata polling because native events
(notably `ReadDirectoryChangesW`/inotify propagation across Docker Desktop,
WSL2, and `/mnt/c` 9P mounts) can be silently lost. The trade-off is periodic
metadata stat cost instead of near-zero event cost; the interval is
configurable from `100ms` to `24h` (air defaults to 500ms when polling). The
polling path was verified on macOS locally and Linux in the container test
run; **Windows is not yet tested** even though Windows binaries are built and
published. The unverified Windows solution is the same metadata-polling code
path plus `--interval 500ms`/`watch_interval: 500ms` (or the default `30s`),
preferably with sources on native WSL2 ext4 (`~/project`) rather than
`/mnt/c`.

## Ignore rules

`internal/core/ignore.go` implements one ignore matcher shared by Go source discovery
(`Manager.sourceFiles`, driving manifest locations and the SQLite index), the
hardcoded-copy scanner (`Manager.Scan`), and `watch`
(`sourceMetadataSignature`).

- **Sources, in evaluation order:** project config `ignore` patterns
  (relative to the project root), then directory-level `.ai18nignore` and
  `ai18nIgnore` files from the project root down to the file's directory
  (patterns relative to each containing directory). Within one directory
  `.ai18nignore` lines precede `ai18nIgnore` lines. Later matching rules
  override earlier ones (`!pattern` sets the result back to not ignored).
- **File syntax:** one pattern per line; lines are trimmed; blank lines and
  lines starting with `#` are ignored. `IgnoreFileNames` is
  `[".ai18nignore", "ai18nIgnore"]`.
- **Pattern syntax** (`compileIgnorePattern` / `globToRegexp`): `*` matches
  any run of non-`/` characters within a segment; `**` matches anything
  including `/`; `**/` compiles to optional directory prefix `(?:.*/)?`; `?`
  matches one non-`/` character; `[...]` is a character class (`[!...]`
  negates); a leading `/` anchors to the config/ignore-file root; a trailing
  `/` sets `dirOnly` and regex suffix `(?:/.*)?$` so the directory and
  everything beneath it match; a trailing `/**` matches the subtree contents;
  a pattern with no `/` and no leading anchor sets `anyDir` and matches any
  path segment/basename at any depth. A malformed regexp pattern is skipped.
- **Matching and traversal:** ignored directories return
  `filepath.SkipDir` during `filepath.WalkDir`; ignored files are skipped.
  Ignore files themselves (`.ai18nignore`, `ai18nIgnore`) are always ignored.
  Ignore files are read lazily and cached per directory in `ignoreMatcher`.
- **Limitation (same as git):** because ignored directories are pruned during
  traversal, `!` cannot re-include a file beneath an ignored parent directory;
  negation only applies to paths traversal still reaches.
- **Scanner-specific `scan_ignore`:** `Manager.Scan` applies `scan_ignore`
  after the shared matcher. It supports exact relative paths, directory
  prefixes, `path.Match` globs against the root-relative path and base name,
  and trailing `/**` trees; matching files increment `ScanReport.Ignored`
  (unlike paths pruned by shared ignore rules or built-in skips).

## Hardcoded-copy scanner

`ain scan` (`Manager.Scan`) walks `scan_dirs` (default: project root),
skipping dot-directories and built-in generated/vendor/test directories
(`node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`,
`test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, `__pycache__`,
`.next`, `.nuxt`), and recognizes `.go`, `.js`, `.jsx`, `.ts`, `.tsx`, `.mjs`,
`.cjs`, `.vue`, and `.py` files. Test files (`*_test.go`, `*.test.*`,
`*.spec.*`), minified files (`*.min.js`, `*.min.css`), `*.d.ts`, and files
containing `Code generated by ai18n` are skipped. Project config `ignore`,
directory `.ai18nignore`/`ai18nIgnore` files, and scanner-only `scan_ignore`
also exclude paths (`scan_ignore` adds relative paths, directory prefixes,
`path.Match` globs against the root-relative path and base name, or trailing
`/**` tree patterns). Ignore files themselves are never scanned.

| Severity | Kind | Trigger |
| --- | --- | --- |
| error | `raw_i18n_literal` | `i18n.M("literal")` (string or backtick literal) in a scanned `.go` file. Detected by regex (no import analysis; the Go AST check in `ain check` adds import-aware validation). Reported errors exit `1`; `scan_ignore_kinds`/`scan_allowlist` cannot suppress them (ignore markers/path rules still exclude lines/files). |
| warning | `js_string_assignment` | `const`/`let`/`var` declarations of UI-like names (`message`, `title`, `label`, `description`, ...) with a string literal; only the string value is reported, not the whole statement. |
| warning | `jsx_text` | Text between JSX/template tags (`>Submit</...>`, including text before nested tags, after closing tags, adjacent compact tags, and `{...}` expressions containing `<`/`>`); the opening `>` is matched by scanning backward across quoted attribute values and balanced `{...}` expressions to a plausible JSX opening/closing tag or fragment. TypeScript generic/type-argument lists preceded by an identifier or `.` (`apiCall<T>`, `useState<...>`) are rejected. In `.vue` files `<script>`/`<style>` blocks are masked first so code is never reported as copy. |
| warning | `jsx_attribute` | User-facing JSX/HTML attributes (`title`, `placeholder`, `alt`, `aria-label`, `label`, `tooltip`, `helperText`, `description`, `message`, `errorMessage`, `heading`, `subheading`, `subtitle`) with letter-containing values. |
| warning | `js_dialog` | `alert("...")`, `confirm("...")`, `prompt("...")`. |
| warning | `js_toast_message` | `message`/`toast`/`notification`/`notify` `.show`/`.success`/`.error`/`.warning`/`.info`/`.warn`/`.open("...")`. |
| warning | `go_error_text` | `errors.New("...")` or `fmt.Errorf("...")`. |
| warning | `go_http_error` | `http.Error(w, "...", ...)`. |
| warning | `go_response_message` | `gin.H{"message"|"error"|"msg": "..."}`. |
| warning | `python_error_text` | `raise SomeError("...")` / `raise SomeException("...")`. |
| warning | `python_http_error` | `abort(400, description="...")`. |
| warning | `python_response_message` | `flash(...)` / `jsonify(...)` message literals. |

Warning matches are filtered through `looksLikeUserText` (at least two
characters and a letter, excluding URLs, MIME types, paths, etc.) and
`looksLikeCode` (code operators/placeholders) to keep warnings reviewable.
Warnings exit `0` unless `--strict` is passed. Ignore rules: a line or the
immediately preceding line containing `ai18n-ignore` (case-insensitive), a
file containing `ai18n-ignore-file` in its first 2 KB, or a path matched by
shared `ignore`/directory ignore rules or scanner-only `scan_ignore`.
`ScanReport` holds `root`, `files`, `errors`, `warnings`, and `ignored`
(count of skipped files/findings). Each finding carries `start_byte`/`end_byte`
(0-based offsets of the matched value in the file) and duplicate findings at
the same file/line/range/text are collapsed; same-line attribute and text
candidates remain separate because they can be distinct copy. `FormatScanFinding`
renders one `file:line: severity: [kind] message "text" (bytes start-end)
(suggest: ...)` line.

## Generated identifiers and locale notes

- Generated variable names use `<PRIMARY>_<UNID>_<slug>` (for example `EN_DrFj_landing_title`); the UNID is the tag suffix, followed by the readable key/source slug. The stable tag value (`DrFj`) remains unchanged in locale files and generated constants. Long declarations wrap the value to the next line; entries are separated by blank lines.
- Locale source files use `.i18n` by default: aggregate `all.i18n` (`"UNID":` then explicit `en-US:` language markers and indented quoted values) or split `<locale>.i18n`; `#` comments are preserved, primary locale is always first and `locale_order` controls remaining order. Legacy JSON/JSONC is still supported; `locale_json` emits generated JSON artifacts for runtimes.
- `ain search` matches tag/UNID, variable, key, source, and translations; `set --tag` and batch items with `tag`/`unid` update by stable UNID.

## Library API

```go
import ai18n "github.com/FachengG/ai18n"

m := ai18n.New(".")
// Init requires a non-empty primary locale and uses the built-in stable seed
// ai18n.DefaultSeed ("ai18n"). Changing or losing the seed later resets all tags.
_, err := m.Init("ja-JP")
// Or deliberately pick your own custom seed at init:
// _, err = m.InitWithSeed("ja-JP", "<custom-seed>")
// Or generate a cryptographically random high-entropy Structured Seed:
// seed, err := ai18n.RandomSeed() // Basic+readability, 4..12 chars
// enhanced, err := ai18n.RandomSeedWithProfile("enhanced") // opt-in checksum+readability, 4..16 chars
// _, err = m.InitWithSeed("ja-JP", seed)

// Init writes the manifest and primary locale file only. Write a config for
// later commands (the CLI's `ain init` does this for you), or set Manager
// fields directly.
cfg := ai18n.Config{
	SchemaVersion:  1,
	SourceLocale:   "ja-JP",
	Manifest:       "backend/i18n/manifest.json",
	Locales:        "backend/i18n/locales",
	GoOutput:       "backend/i18n/messages_gen.go",
	TableOutput:    "translations.csv",
	LocationsDB:    "backend/i18n/locations.sqlite",
	GoSourceDirs:   []string{"backend", "cmd"},
	GoSkipDirs:     []string{"generated"},
	Ignore:         []string{"backend/generated/**", "*.pb.go"},
	ScanDirs:       []string{"backend", "cmd", "frontend/src"},
	ScanIgnore:     []string{"frontend/src/vendor/**"},
	WatchInterval:  "2s",
	Generate:       []ai18n.CodegenTarget{{Language: "react", Output: "frontend/src/i18n/messages.ts"}},
}
err = ai18n.SaveConfig(".ai18n.json", cfg)
cfg, err = ai18n.LoadConfig(".ai18n.json")
err = m.ApplyConfig(cfg)
info, err := m.Add("返済が完了しました", map[string]string{
	"en-US": "Repayment completed",
	"fr-FR": "Remboursement effectué",
	"ko-KR": "상환이 완료되었습니다",
	"zh-CN": "还款已完成",
})
err = m.SetTranslation("ko-KR", "返済が完了しました", "상환이 완료되었습니다")
report, err := m.Update()        // incremental SQLite index refresh + manifest + codegen
rows, err := m.Locations(ai18n.LocationFilter{Tag: info.Tag})
// rows[i].Line is 1-based; rows[i].StartByte/EndByte are 0-based offsets of the i18n.VarName selector or key literal.
// Watch polls Go source metadata and runs Update on changes until ctx is canceled:
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
err = m.Watch(ctx, 2*time.Second, func(ai18n.UpdateReport) {})
scanReport, err := m.Scan()      // errors/warnings/ignored; see ScanReport
check, err := m.Check()        // check.Violations must be empty
missing, err := m.Missing()
table, err := m.ExportTable("translations.csv")
importReport, err := m.ImportTable("translations.csv")
paths, err := m.GenerateAll()  // go_output (when enabled) + every generate target
path, err := m.Generate(ai18n.CodegenOptions{
	Language: "react",
	Output:   "frontend/src/i18n/messages.ts",
})
```

`m.Add(source, translations)` accepts a map of any BCP-47 locale to translation
text; locales whose files do not exist are created automatically, and a key
equal to the primary locale is an error. `m.ResolveSourceLocale()` returns the
configured primary locale, or `""` when none is configured yet.

Seeds and tags:

```go
seed := ai18n.DefaultSeed                   // built-in stable "ai18n"
codec, err := ai18n.NewTagCodec(seed)       // legacy or unsigned Structured Seed
codec.Alphabet()                            // "5DP7fe4JRTFyn3trHajh" for the default
codec.TagForSlot(1)                         // "DrFj"
codec.SlotForTag("DrFj")                  // 1, true
codec.TotalSlots()                          // 4311578947360000

// Custom seeds are for deliberate separate namespaces; store the manifest safely
// because changing or losing the seed later resets all tags.
custom, err := ai18n.RandomSeed()           // Structured Seed (128-bit Master Seed)
customCodec, err := ai18n.NewTagCodec(custom) // codec.Seed() keeps the full structured string
```

Package-level helpers: `New`, `DefaultSeed`, `RandomSeed`, `RandomSeedWithProfile`, `InspectSeed`, `DisplaySeed`, `SeedInfo`, `NewTagCodec`,
`ConfigFile` (`.ai18n.json`), `ConfigCandidates`, `FindConfig(root)`,
`LoadConfig`, `SaveConfig`, `MarshalManifestJSON`, `MessageVarName`,
`LocaleIdentifierCode`, `FormatScanFinding`, and `IgnoreFileNames`
(`[".ai18nignore", "ai18nIgnore"]`).

`LoadConfig` and `SaveConfig` dispatch by extension: `.yaml`/`.yml` are parsed
and written as strict YAML (2-space indent), all other paths as strict JSON.
`FindConfig(root)` returns the first existing path among `ConfigCandidates`
(`.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`,
`ai18n.json`), or `("", false)` when none exists. `Manager.Init(sourceLocale)`
uses `DefaultSeed`; use `InitWithSeed(sourceLocale, seed)` for a custom seed.
`MessageVarName(sourceLocale, source, tag)` returns the exported Go
`MessageKey` variable name (for example
`EN_DrFj_repay_shareholder_loan`) using the built-in `internal/localeid`
table; `ai18n.LocaleIdentifierCode(locale)` exposes the same built-in lookup,
while `Manifest.LocaleIdentifierCode(locale)` first checks the manifest's
optional `locale_codes` map (exact normalized locale, then language subtag).
Codegen, manifest location mapping, and the export `variable` column use
`Manifest.LocaleIdentifierCode`.

`Config` fields: `SchemaVersion`, `SourceLocale`, `Seed`, `Manifest`,
`Locales`, `GoOutput`, `GoOutputScope`, `GoOutputNamespace`, `TableOutput`,
`LocationsDB`, `GoSourceDirs`, `FrontendSourceDirs`, `GoSkipDirs`, `ScanDirs`,
`ScanIgnore`, `ScanAllowlist`, `ScanIgnoreKinds`, `LocaleFormat`,
`LocaleLayout`, `MetadataComments`, `LocaleOrder`, `PlaceholderOrder`,
`UnusedThreshold`, `WatchInterval`, `Ignore`, and `Generate`
(`[]CodegenTarget`). `Manager.ApplyConfig` validates the config and copies
non-empty values into the manager (including `ScanAllowlist`, `ScanIgnoreKinds`,
`FrontendSourceDirs`, `WatchInterval`, and the configured `Generate` targets).
Config validation rejects unknown fields, a non-1 `schema_version`, invalid
`source_locale`, empty `go_source_dirs`/`frontend_source_dirs`/`scan_dirs`/
`ignore`/`scan_ignore`/`scan_allowlist` entries, empty or unknown
`scan_ignore_kinds` (and `raw_i18n_literal`, which is an error kind), invalid
or out-of-range `watch_interval`, empty or slash-containing `go_skip_dirs`
entries, invalid `generate[].locale` tags, missing `generate[].template`
for `markdown`/`template` targets, and `generate` entries missing `language` or
`output`.

`TagCodec` methods: `Seed`, `Alphabet`, `MinLength`, `MaxLength`, `TotalSlots`, `TotalSlotsBig`, `TagForSlot`, `SlotForTag`.

Watch constants and helper: `DefaultWatchInterval` (`30s`),
`MinWatchInterval` (`100ms`), `MaxWatchInterval` (`24h`), and
`ValidateWatchInterval(time.Duration) error` (rejects intervals outside
`100ms..24h`).

`Manager` methods: `Init`, `InitWithSeed`, `NewLocale`, `Locales`,
`ResolveSourceLocale`, `Paths`, `ApplyConfig`, `Add`, `AddMessage`,
`AddMessageWithOptions`, `AddBatch`, `SetTranslation`, `SetTranslationForKey`,
`SetTranslationFor`, `Update`, `Watch`, `Check`, `Missing`, `ExportTable`,
`ImportTable`, `Generate`, `GenerateAll`, `GenerateConfigured`, `Search`,
`Doctor`, `Convert`, `ConvertWithOptions`, `Scan`, `Locations`.

`Manager` fields: `Root`, `SourceLocale`, `ManifestFile`, `LocalesPath`,
`GoOutput`, `GoOutputScope`, `GoOutputNamespace`, `TableOutput`,
`GoSourceDirs`, `GoSkipDirs`, `FrontendSourceDirs`, `Ignore`, `ScanDirs`,
`ScanIgnore`, `ScanAllowlist`, `ScanIgnoreKinds`, `LocationsDB`,
`LocaleFormat`, `LocaleLayout`, `LocaleOrder`, `MetadataComments`,
`ConfigSeed`, `PlaceholderOrder`, `UnusedThreshold`, `GeneratorVersion`,
`WatchInterval`, and `CodegenTargets`.
`GoSourceDirs` overrides the directories scanned for Go message usages and
raw literal calls; `GoSkipDirs` adds skipped directory base names;
`Ignore` lists shared project-relative paths/patterns honored by Go source
discovery, the SQLite index, `Watch`, and `Scan` in addition to directory
ignore files; `ScanDirs`/`ScanIgnore` configure `Scan` (`ScanIgnore` is
scanner-only); `LocationsDB` overrides the SQLite index path; `WatchInterval`
is the polling interval `Watch` uses when its interval argument is zero (zero
falls back to `DefaultWatchInterval`). `m.GenerateAll()` refreshes the Go
output and every configured `generate` target in one call;
`m.GenerateConfigured()` writes only the configured targets. `m.Update()`
also incrementally refreshes the SQLite index (metadata fast path then
SHA-256 check); `m.Add()` does not. `m.Watch(ctx, interval, onChange)` runs an
initial `Update`, then polls source metadata and runs `Update` again on each
change. `m.SetTranslation*` writes the locale and refreshes configured codegen
targets so generated JSON/runtime/template outputs stay fresh.

Types:

- `MissingTranslation` (`locale`, `tag`, `source`); `UpdateReport`
  (`messages`, `usages`, `vars`, `added`); `TableReport` (`path`, `rows`,
  `locales`); `ImportTableReport` (`path`, `rows`, `changed`, `locales`,
  `ignored_columns`); `CheckReport` (`locales`, `messages`, `vars`, `usages`,
  `used`, `frontend_usages`, `frontend_dynamic_usages`, `frontend_used`,
  `unused`, `violations`, `conflict_counts`); `MessageInfo` (`tag`, `source`,
  `key`, `context`, `description`, `namespace`, `scope`, `var_name`,
  `existed`); `CodegenOptions` (`language`, `output`, `package`, `namespace`,
  `class`, `locale`, `template`, `runtime_import`, `message_namespace`,
  `message_scope`); `CodegenTarget` uses the same fields in JSON/YAML config.
  `AddBatchReport` includes `source_collisions` (duplicate-source groups with
  sorted `tags` and parallel `keys`/`contexts`/`namespaces`/`scopes` arrays
  aligned to `tags`, plus differing translation values) and `mappings` (`key`,
  `tag`, `variable`, `source`, `existed`); `ConvertReport` includes
  `rename_map` when requested; `SearchResult` includes `match_kind`
  (`manifest`/`translation`). `Config` adds `seed`, `metadata_comments`,
  `go_output_scope`, `go_output_namespace`, and target `runtime_import`.
- `ScanReport` (`root`, `files`, `errors`, `warnings`, `ignored`) and
  `ScanFinding` (`severity`, `file`, `line`, `start_byte`, `end_byte`, `kind`,
  `text`, `message`, `suggestion`); `FormatScanFinding(finding)` renders one
  finding line.
- `LocationRow` (`tag`, `variable`, `source`, `file`, `line`, `start_byte`,
  `end_byte`) and `LocationFilter` (`tag`, `variable`, `source`, `file`);
  `Locations` returns rows ordered by `file`, `line`, `start_byte`, `tag` or
  the not-found error until `Update` has run. `line` is 1-based and
  `start_byte`/`end_byte` are 0-based byte offsets covering the full
  `i18n.VarName` selector expression or semantic-key string literal. JSON
  field names match the snake_case
  output shown in [`cli.md`](cli.md#json-reports).

## Code generation architecture

`go_output` renders Go `MessageKey{source: "...", tag: "..."}` variables named
`<PRIMARY>_<UNID>_<slug>` (for example `EN_DrFj_repay_shareholder_loan`); the
project supplies `MessageKey`, `M`, and lookup glue (or uses the self-contained
`go_runtime` target) in the same package.

Generic `generate` targets render sorted constants. Messages are sorted by
source text (ties by tag) before rendering, making every output
deterministic. `language` and `output` are required; `package`, `namespace`,
and `class` are optional per-target options:

- `go`: `EN_<UNID>_<slug> = MessageKey{source: "...", tag: "<UNID>"}` in `package <package>` (default `i18n`).
  Use `go_output` for `MessageKey` mode instead of a generic `go` target.
- `python`: lowercase module-level constants.
- `javascript`/`typescript`: lowercase ES module constants.
- `react`: lowercase constants plus `LocaleCatalogs`, `I18nProvider`,
  `useI18n` (backed by `createContext`/`createElement`/`useContext`/`useMemo`).
- `vue`: lowercase constants plus `createI18n`, `provideI18n`, `useI18n`,
  `I18nInjectionKey` (backed by `provide`/`inject`).
- `angular`: lowercase constants plus `LocaleCatalogs` and an `@Injectable({
  providedIn: "root" })` `I18nService` with `configure(locale, catalogs,
  fallbackLocale?)` and `t(key, params?)` (backed by `@angular/core`'s
  `Injectable`).
- `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`: uppercase constant names;
  PHP/Java/C#/Kotlin wrap constants in a class/object (default `Messages`,
  configurable via `class`); `namespace` supports PHP/C#; `package` supports
  Java/Kotlin.

The three frontend helpers look up tag → text in the active locale, fall back
to `fallbackLocale` (defaulting to the manifest `source_locale`), and
interpolate `{name}` parameters. All generator outputs are deterministic;
generic targets sort messages by source text, and every output is regenerated
by `ain add`, `ain set`, `ain update`, and `ain generate` and
validated for freshness by `ain check`. Constant names use
`Manifest.LocaleIdentifierCode` for the `<PRIMARY>` segment, so `locale_codes`
overrides apply to every target.

All targets except PHP emit a `// Code generated by ai18n ... DO NOT EDIT.`
header (Python and Ruby use `#`); PHP starts with `<?php` and has no generated
header comment. Full generated shapes, runtime helper signatures, and
one-off generation examples are in [`codegen.md`](codegen.md). End-to-end
Go + React + Vue integration is in [`integration.md`](integration.md).

### Codegen filters and runtime targets

Every target first applies optional `message_namespace` (comma-separated
names/globs; unset = `default`) and strict `message_scope`
(`frontend`/`backend`/`shared`; unset-scope excluded when set) filters. This
allows per-namespace Vue/TS chunks, per-namespace `locale_json` /
`locale_json_keyed` slices, namespace-scoped `namespace_manifest` (which now
contains each namespace's per-locale tag->text slices and SHA-256 hashes),
`key_map` for a shared semantic-key map, `vue_runtime` plus `runtime_import`
for shared Vue runtime modules, and filtered `go_runtime` builds that embed
only matching messages/locales. The default `go_output` file supports the same
filters via `go_output_scope` / `go_output_namespace` (checked for freshness
using the filtered render). `go_runtime` also exposes
`TranslateForScope`, `CatalogKeyed`, `CatalogSHA256`,
`CatalogForScopeSHA256`, and `ServerContractVersion`/`ContractVersion`;
`CatalogForScope` is strict (unset scope excluded). See
[`codegen.md`](codegen.md#runtime-targets-namespaces-and-provenance) for the
full runtime API.

### `.i18n` metadata comments

`.i18n` writers (bundle and split, including `add`, `set`, `update`, `convert`,
and `new-locale`) emit generated `# ai18n` metadata comments according to
`metadata_comments`: `off` (none), `duplicates` (default: compact single-line comment for entries
whose source appears more than once or that have context/description, for
example `# ai18n key="a.status" context="tab badge"`), `compact` (single-line
for every entry with metadata), or `all` (multi-line
`key`/`context`/`namespace`/`scope`/`description` fields for every entry with
metadata). `.i18n` writers keep `&`/`<`/`>` literal instead of HTML-escaping
them; JSON strings still round-trip control characters and quotes. These lines are regenerated from the manifest and
filtered out when preserving user-authored `#` comments, so translator context
is visible without duplicating comments on rewrite.

### Frontend scanning and dynamic keys

`scan_allowlist` suppresses exact warning texts (for intentional brand or
technical labels) without suppressing errors. `scan_ignore_kinds` suppresses
selected warning kinds (`jsx_text`, `jsx_attribute`, `js_string_assignment`,
`js_dialog`, `js_toast_message`, `go_error_text`, `go_http_error`,
`go_response_message`, `python_error_text`, `python_http_error`,
`python_response_message`) and counts them in
`ScanReport.Ignored`; `raw_i18n_literal` errors and unknown kinds are rejected
by config validation; `scan_ignore_kinds`/`scan_allowlist` never suppress
errors (line/file `ai18n-ignore*` markers and path ignore rules can still
exclude lines/files as usual). Example: `scan_ignore_kinds: [go_error_text,
 go_http_error]` for advisory Go backend trees with `ain scan --strict`. `frontend_source_dirs` scans
TS/JS/TSX/Vue files while masking comments and ordinary string literals for
identifier matching, skipping test files, generated outputs, `_pb.ts`/`_pb.js`,
and ignored paths. Static references are generated
identifiers and `messageKeys["key"]` / `t("key")` / `te("key")` /
`i18n.t("key")` calls; unknown identifiers/keys are violations. Exact known
semantic keys appearing as ordinary string literals outside those static calls
(view/prop metadata resolved through `t(variable)`, ternary branches such as
`cond ? 'a.b' : 'c.d'`, and Vue bound-attribute expressions such as
`:title="t(cond ? 'a.b' : 'c.d')"`) count as `frontend_dynamic_usages` and mark
the tag used; object property keys such as `{ 'a.b': 'text' }` and unknown
dotted strings in plain literals are ignored. `scan` masks Vue bound attributes and
`<script>`/`<style>` blocks before reporting suspected hardcoded copy.

## Translation table round-trip

`ain export` writes CSV by default (TSV when the path ends in `.tsv`):
header `tag,variable,source` followed by locale columns in sorted order, one
row per manifest message. `ain import` parses CSV/TSV (UTF-8 with or without
BOM), validates the entire file against the manifest first, and only then
writes changed locale files, so a failure leaves every locale untouched. Blank
cells are skipped and never overwrite existing translations; unknown
non-locale columns (other than reserved `variable`/`key`) are ignored and
reported as `ignored_columns=...`; unknown/duplicate tags, a changed `source`,
a primary-locale cell that differs from the canonical source, duplicate locale
columns, and invalid translations (fmt verb or `{placeholder}` mismatches, or
`en*` CJK violations) fail the whole import. The exported `variable` column
uses `Manifest.LocaleIdentifierCode`.

The table workflow, batching guidance, and an AI-agent prompt are in
[`translation-tables.md`](translation-tables.md).

## CLI execution and packaging

`internal/cli` (wrapped by `cmd/ain`/`cmd/ai18n`) is a hand-rolled subcommand dispatcher. Flags are pre-sorted into
flag and positional lists so they work before or after positionals; global
`--root` (default `.`), `--config`, and `-h`/`--help` are accepted by every
subcommand. Without `--config`, the CLI auto-discovers the first existing
config file in the project root among `.ai18n.yaml`, `.ai18n.yml`,
`ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`, and falls back to
`<root>/.ai18n.json`; `--config` overrides discovery. Format is selected by
extension (`.yaml`/`.yml` strict YAML, others strict JSON), and `init` writes
YAML when given a YAML `--config` path. Exit codes are `0` success, `1`
validation or operation failure, and `2` usage error. Interactive prompting
for missing translations only happens when stdin is a terminal, no
`--translation` value is supplied, and the source was not entered with
`--interactive`. The dispatcher exposes 21 subcommands: `init`, `new-locale`,
`add`, `set`, `search`, `update`, `check`, `generate`, `missing`, `doctor`,
`migrate`, `convert`, `scan`, `locations`, `watch`, `status`, `export`,
`import`, `completion`, `version`, and `help`. `scan` exits `1` on reported
errors (lines or files excluded by ignore markers/path rules are not reported)
and, with `--strict`, on warnings; `locations` queries the SQLite index;
`watch` runs an initial update then refreshes incrementally when scanned Go
source metadata changes (with `--interval` and `--once`); `status` is
informational (exit `0` even with check violations); `completion` prints
scripts for bash, zsh, fish, or powershell (`pwsh`).
Machine-readable JSON (`--json`) is available for every subcommand except
`completion`: `init`, `new-locale`, `add`, `set`, `search`, `update`, `check`,
`generate`, `missing`, `scan`, `locations`, `watch`, `status`, `doctor`,
`migrate`, `convert`, `export`, `import`, `version`, and `help` (root command
catalog or selected command help). Prompts are disabled with `--json`; `help`
also includes runnable examples and `--version` is accepted before the command.

### Release and packaging architecture

Release builds are static (`CGO_ENABLED=0`) cross-compiled binaries for all 21
`GOOS`/`GOARCH` targets that `cmd/ain` compiles with pure-Go SQLite:

| Platform | Raw binary asset | Archive |
| --- | --- | --- |
| Linux x86-64 | `ain-linux-amd64` | `ain-linux-amd64.tar.gz` |
| Linux ARM64 | `ain-linux-arm64` | `ain-linux-arm64.tar.gz` |
| Linux ARMv7 | `ain-linux-armv7` | `ain-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ain-linux-386` | `ain-linux-386.tar.gz` |
| Linux LoongArch64 | `ain-linux-loong64` | `ain-linux-loong64.tar.gz` |
| Linux ppc64le | `ain-linux-ppc64le` | `ain-linux-ppc64le.tar.gz` |
| Linux RISC-V 64 | `ain-linux-riscv64` | `ain-linux-riscv64.tar.gz` |
| Linux s390x | `ain-linux-s390x` | `ain-linux-s390x.tar.gz` |
| macOS Intel | `ain-darwin-amd64` | `ain-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ain-darwin-arm64` | `ain-darwin-arm64.tar.gz` |
| Windows x86-64 | `ain-windows-amd64.exe` | `ain-windows-amd64.zip` |
| Windows ARM64 | `ain-windows-arm64.exe` | `ain-windows-arm64.zip` |
| Windows x86 (32-bit) | `ain-windows-386.exe` | `ain-windows-386.zip` |
| FreeBSD x86-64 | `ain-freebsd-amd64` | `ain-freebsd-amd64.tar.gz` |
| FreeBSD x86 (32-bit) | `ain-freebsd-386` | `ain-freebsd-386.tar.gz` |
| FreeBSD ARM64 | `ain-freebsd-arm64` | `ain-freebsd-arm64.tar.gz` |
| FreeBSD ARMv7 | `ain-freebsd-arm` | `ain-freebsd-arm.tar.gz` |
| illumos x86-64 | `ain-illumos-amd64` | `ain-illumos-amd64.tar.gz` |
| NetBSD x86-64 | `ain-netbsd-amd64` | `ain-netbsd-amd64.tar.gz` |
| OpenBSD x86-64 | `ain-openbsd-amd64` | `ain-openbsd-amd64.tar.gz` |
| OpenBSD ARM64 | `ain-openbsd-arm64` | `ain-openbsd-arm64.tar.gz` |

Assets are named `ain-<goos>-<goarch>` (raw Windows binaries add `.exe`;
archives use `.tar.gz`, or `.zip` on Windows), except `linux/arm`, which keeps
the historical `ain-linux-armv7` name; `freebsd/arm` is named
`ain-freebsd-arm`. Both ARMv7 targets are built with `GOARM=7`.

Each raw binary is directly executable on its platform. Each archive contains
`ain`/`ain.exe`, `LICENSE`, and `README.md`. `checksums.txt` covers all raw
binaries and archives. Assets are uploaded to GitHub Releases by the release
workflow on `v*` tags; version is injected with
`-ldflags "-X main.Version=<version>"`.

Go developers can `go install github.com/FachengG/ai18n/cmd/ain@latest`
with Go 1.27+.

**npm package (CLI launcher + WebAssembly API).** The
`@good4everyone/ai18n` npm package ships two things built from this
repository (the package is scoped because npm rejects the unscoped `ai18n`
as too similar to the existing `a-i18n` package; the installed command is
`ain`, with an `ai18n` bin alias retained for compatibility):

- `npm/bin/ain.cjs`: a launcher for the `ain` binary. On first run it maps
  `process.platform`/`process.arch` to the matching raw release asset for all
  21 targets (Node `sunos` maps to `illumos`, `win32` to `windows`, and
  `linux`/`freebsd` Node `arm` maps to the ARMv7 assets),
  downloads `checksums.txt` and the binary from the release tagged with the
  package version, verifies SHA-256, caches the binary under
  `~/.cache/ai18n` (`$XDG_CACHE_HOME/ai18n` when set;
  `%LOCALAPPDATA%\ai18n` on Windows; override with `AI18N_CACHE_DIR`), and
  executes it. `AI18N_BINARY=/path/to/ain` bypasses downloading.
- `npm/index.mjs` + `npm/index.d.ts`: an ESM JavaScript/TypeScript API over
  the Go-compiled WebAssembly bridge in `cmd/ai18n-wasm/main.go`. `make wasm` compiles
  `GOOS=js GOARCH=wasm ./cmd/ai18n-wasm` to `npm/wasm/ai18n.wasm` and copies Go's
  `wasm_exec.js`. `loadAi18n()` instantiates the module and exposes
  `constants`, `tagForSlot`, `slotForTag`, `messageVarName`, `localeCode`,
  and `randomSeed(profile?)` (profile `"basic"`/`"custom"` default or opt-in `"enhanced"`); errors use `Ai18nError` with stable `code` values. Node.js
  18+ and browsers are supported (browsers pass explicit `wasmURL` /
  `wasmExecURL`). `make npm-test` runs the Node test suite (`node --test
  npm/test/*.test.mjs`, including the launcher test via `AI18N_BINARY`);
  `make npm-pack` (or `npm/scripts/package-js.sh`) stages and packs the package
  into `dist/npm/`. The release workflow's `npm` job publishes the staged
  package when `NPM_TOKEN` is configured (the launcher downloads assets from
  the same tagged GitHub release).

**Source builds for uncovered platforms.** Source code is provided, so if
your CPU/OS is not covered by the prebuilt assets, compile it yourself with
Go 1.27+:

```bash
# Clone and build the host binary
git clone https://github.com/FachengG/ai18n.git
cd ai18n
make build                       # -> bin/ain (static, CGO_ENABLED=0, trimpath)

# Or install from the module proxy
go install github.com/FachengG/ai18n/cmd/ain@latest

# Cross-compile for any Go-supported OS/arch
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ain ./cmd/ain

# Build the full 21-target release matrix plus archives and checksums locally
make dist

# Build the WebAssembly core and npm package locally
make wasm
make npm-test
make npm-pack
```

`make dist` cross-builds the full release matrix (`linux/amd64`,
`linux/arm64`, `linux/arm` with `GOARM=7` → `ain-linux-armv7`, `linux/386`,
`linux/loong64`, `linux/ppc64le`, `linux/riscv64`, `linux/s390x`,
`darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`,
`windows/386`, `freebsd/amd64`, `freebsd/arm64`, `freebsd/arm` with
`GOARM=7` → `ain-freebsd-arm`, `freebsd/386`, `illumos/amd64`,
`netbsd/amd64`, `openbsd/amd64`, `openbsd/arm64`), packages `.tar.gz`
archives (`.zip` for Windows) with `LICENSE` and `README.md`, and writes
`checksums.txt` into `dist/`. The matrix is exactly the set of targets that
compile with `CGO_ENABLED=0`; `modernc.org/sqlite` (pure-Go SQLite, no CGO)
excludes platforms it rejects, including `aix`, `dragonfly`, `mips*`,
`ppc64`, `plan9`, `solaris`, `netbsd/386`, `netbsd/arm`, `netbsd/arm64`,
`openbsd/386`, `openbsd/arm`, `openbsd/ppc64`, and `openbsd/riscv64`.
CI (`.github/workflows/ci.yml`) runs gofmt, `go vet`, `go test -race -cover`,
a build, `make release-matrix-check`, `make example-check`,
`make example-matrix`, `make example-matrix-upgrade`, `make npm-test`,
`make npm-pack`, golangci-lint, and a `platforms` job that runs `make dist`
and verifies all 42 artifacts/checksum lines; the release workflow
(`.github/workflows/release.yml`) validates the version, runs
golangci-lint, `go vet`, `go test -race -cover`, a build,
`make release-matrix-check`, `make example-check`, `make example-matrix`,
`make example-matrix-upgrade`, and `make npm-test`, builds the 21-target
matrix, publishes the GitHub Release, and then publishes npm.

Dependencies are `github.com/FachengG/handyid v1.0.8`,
`github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, and
`modernc.org/sqlite v1.64.0` (pure-Go SQLite for the location index); the CLI
still installs and runs as a single static binary.

## Related documentation

- [`configuration.md`](configuration.md) — config discovery, schema, paths,
  and seed consequences.
- [`cli.md`](cli.md) — commands, flags, JSON reports, exit codes, and
  troubleshooting.
- [`codegen.md`](codegen.md) — generated interfaces for every target.
- [`integration.md`](integration.md) — Go + React + Vue end-to-end integration
  and CI patterns.
- [`translation-tables.md`](translation-tables.md) — CSV/TSV workflow and
  AI-agent editing.
- [`faq.md`](faq.md) — runtime Q&A for Go/JS/Python backends and React/Vue.
- [`../npm/README.md`](../npm/README.md) — npm launcher and JS/TS WASM API.
- [`agents/README.md`](agents/README.md) — agent templates and workflows.
- [`../README.md`](../README.md) — overview, installation, quick start.
