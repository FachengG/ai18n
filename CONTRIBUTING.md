# Contributing to ai18n

Thanks for your interest in `ai18n`. Contributions are welcome, especially bug
reports, additional frontend/backend codegen targets, validation and CLI
tests, configuration improvements, and documentation clarifications. Please
open an issue or pull request on GitHub and follow the guidelines below.

`ai18n` is a standalone Go CLI and library that keeps every user-facing
message/error in one auditable, human-readable catalog and links it to
translations, generated frontend/backend code, and fail-closed validation. It
is built for the AI era: AI agents and humans collaborate on copy, so strings
must be centralized, self-describing, machine-checkable, and easy to edit in
bulk without fixing one place and forgetting another. Keep that purpose in
mind when changing behavior, messages, or examples.

## Development environment

The repository is a single Go module (`github.com/FachengG/ai18n`) with a small
set of dependencies: `github.com/FachengG/handyid v1.0.3`,
`github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, and
`modernc.org/sqlite v1.64.0` (pure-Go SQLite for the variable-location index).

### Required

- **Go 1.27+** (the version pinned in `go.mod`; CI uses the latest stable Go).
- A POSIX shell (`bash`/`sh`) for the Makefile helpers.
- `python3` is used by `make dist` to create Windows `.zip` archives
  (`tar`/`gzip` are used for other platforms).

### Optional

| Tool | Needed for |
| --- | --- |
| `golangci-lint` v2.16+ | `make lint` and reproducing the CI lint job |
| `sha256sum` or `shasum` | `make dist` checksum generation |
| Go toolchain's `go install` | Installing the CLI locally (`make install`) |
| Node.js 18+ and `npm` | `make wasm`, `make npm-test`, `make npm-pack` (JS/TS + WebAssembly npm package) |

## Common commands

```bash
make test             # go test ./...
make race             # go test -race -cover ./...
make vet              # go vet ./...
make fmt              # gofmt -w .
make fmt-check        # fail if any Go file is not gofmt-formatted
make lint             # golangci-lint run ./...
make example-check    # validate all three examples + run Go/Python/Node tests
make build            # build bin/ai18n
make dist             # build raw binaries + archives + checksums for all platforms into dist/
make wasm             # build npm/wasm/ai18n.wasm + copy wasm_exec.js
make npm-test         # build wasm and run node --test npm/test/*.test.mjs
make npm-pack         # build wasm and stage/pack the npm package into dist/npm/
make clean            # remove bin/ and dist/
```

The underlying commands are:

```bash
gofmt -l .
go vet ./...
go test -race -cover ./...
golangci-lint run ./...
go run ./cmd/ai18n --root examples/vue check
go run ./cmd/ai18n --root examples/react check
go run ./cmd/ai18n --root examples/angular check
go run ./cmd/ai18n --root examples/vue scan
go run ./cmd/ai18n --root examples/vue generate
go test ./examples/vue/...
PYTHONPATH=examples/react/backend python3 -m unittest discover -s examples/react/backend/tests
node --test examples/angular/backend/server/test.mjs
node --test npm/test/*.test.mjs
```

Before opening a pull request, run at least:

```bash
gofmt -l .            # should print nothing
go vet ./...
go test -race -cover ./...
golangci-lint run ./...
```

If you changed CLI behavior, generated outputs, config parsing, validation,
scanning, the SQLite location index, the npm/WASM package, or release
packaging, also run `make example-check` and `make dist` (then clean
`bin/`/`dist/` before committing). Run `make npm-test` (and `make npm-pack`
when changing the package layout) after any change under `wasm/` or `npm/`.
Never commit build outputs: they are generated artifacts and are gitignored.

## Format, seed, and tag policy

These rules protect persisted catalogs and generated code references.

### Tag format is frozen

- Tags are `m_` plus a 4–12 character code produced by
  `github.com/FachengG/handyid` (format v1: 20-character alphabet
  `3457DFHJPRTaefhjnrty`, deterministic seed-shuffled alphabet and four-round
  Feistel PRP, exact inverse, no runtime randomness).
- Do **not** change `tagPrefix` (`m_`), `tagLength` (4), the handyid format, the
  alphabet, slot mapping, or sequential allocation in place.
- The first 160,000 slots are 4 characters; slots 160,001+ grow to 5
  characters, continuing through 12 characters as each segment fills (total
  4,311,578,947,360,000 slots). Segment-boundary tests are part of the contract.
- Any incompatible tag-format change requires a new format version, a
  migration plan, and updated tests/documentation.

### Seeds

- The built-in default seed is the stable constant `ai18n.DefaultSeed`
  (`"ai18n"`), stored in `manifest.json` as `"seed": "ai18n"`. **Do not change
  it.** Default-seed fixtures are: shuffled alphabet `5DP7fe4JRTFyn3trHajh`,
  slots 1–4 tags `m_DrFj`, `m_JF34`, `m_JehP`, `m_eH3P`.
- Users may choose a custom seed only at `ai18n init`: `--seed <seed>` or
  `--random-seed` (`RandomSeed()` → `ai18n-<16 hex>`). Document and preserve
  the consequence: changing or losing the seed resets every tag (manifest
  entries, locale keys, generated constants, code references) and `check`
  fails closed. Never hand-edit the seed in `manifest.json`.
- Do **not** add production, private, customer, or project-specific seeds to
  the code, docs, examples, tests, or fixtures. Use the default seed `ai18n`
  for documentation/reference examples, and show custom seeds only in neutral
  random form (for example `ai18n-3f9a1c2b7d4e5f60`) without pinning custom
  tag fixtures. Tests may use clearly synthetic seeds such as `"ai18n"` or
  `"my-custom-seed"`.
- Never include old seed fixtures or stale tag/example values in docs or
  tests.
- Primary locale identifier codes come from the built-in table in
  `internal/localeid/localeid.go` and may be overridden by the manifest's
  optional `locale_codes` map (keys are valid locale tags; values are 1–16
  ASCII letters/digits starting with a letter, stored uppercase).
  `Manifest.LocaleIdentifierCode` resolves custom entries first (exact
  normalized locale, then language subtag) and falls back to the built-in
  table; codegen, manifest location mapping, and the export `variable` column
  use it. Keep the built-in table and the design doc P.S. locale reference
  tables (all five languages) in sync.

### Variable naming

- Generated identifiers follow
  `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>` (double underscore before
  the tag suffix): Go exported variables and uppercase-constant targets use
  `M_`; JS/TS/React/Vue/Python use `m_`.
- Primary locale codes come from the built-in table in
  `internal/localeid/localeid.go` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`, ...);
  unknown language subtags are uppercased, empty subtags become `XX`.
  A manifest `locale_codes` entry can override a full locale or language
  subtag; keep both resolution paths deterministic and validated by `check`.
- Original Unicode source words are kept for targets whose compilers accept
  Unicode identifiers (all currently supported targets do); the Unidecode
  romanization/pinyinization fallback in `romanizeSlug` is for targets or
  environments that cannot accept them. Keep both paths deterministic and
  documented.
- Never rename a tag or variable for an existing persisted message; new
  variable names change code references. `ai18n update`/`generate` must
  regenerate every configured target deterministically, and `check` must detect
  stale files.

## Behavior and tests

- Keep tag generation, config validation, table import/export, scanning,
  ignore matching, the SQLite location index, `watch` polling, and code
  generation deterministic: no runtime randomness (except `--random-seed`
  generating a new seed at init), clock, or map-iteration dependence.
  `ai18n update` incrementally refreshes the SQLite index transactionally: a
  matching `size` and nanosecond `mtime_ns` in `indexed_files` reuses stored
  rows without reading content; otherwise SHA-256 decides between a
  metadata-only update (rows kept) and a re-parse of changed/new content
  (replacing that file's rows); deleted files are removed, and unknown
  variables are validated before commit. `ai18n add` leaves the index
  untouched; `ai18n watch` polls source metadata (path, size, nanosecond
  mtime) and triggers the same update when it changes. Keep `ignore.go` shared
  by Go source discovery, the SQLite index, `watch`, and the scanner, honoring
  config `ignore` plus layered directory `.ai18nignore`/`ai18nIgnore` files
  (gitignore-like patterns, last match wins, `!` negation limited by pruned
  ignored parent directories); ignore files themselves are never scanned.
- Configuration (YAML and JSON) must stay strict: unknown fields rejected,
  trailing data rejected, invalid schema/values rejected with clear errors.
  Config auto-discovery order is `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`,
  `ai18n.yml`, `.ai18n.json`, `ai18n.json`; `--config` overrides it. Keep
  validation for `go_source_dirs`, `scan_dirs`, `ignore`, `scan_ignore`,
  `go_skip_dirs`, `watch_interval` (Go duration within `100ms..24h`), and
  `generate` entries.
- Keep `ai18n check` fail-closed: exit `1` on any violation, report locations
  and actionable messages, and never silently serve stale/missing strings.
  Translation validation covers `en*` CJK rules, Go `%` format verbs, and
  `{name}`-style brace placeholders (same count and order as the source).
- Keep the scanner (`scan.go`) best-effort and triageable: raw `i18n.M("literal")`
  calls are errors (exit `1`), suspected hardcoded text is warnings (exit `0`
  unless `--strict`), and ignore markers/files, shared `ignore` rules,
  directory ignore files, and scanner-only `scan_ignore` work as documented.
  Keep `locations_db.go`, the WebAssembly stub (`locations_db_stub.go`), and
  the ignore semantics in parity with the docs.
- Keep CLI exit codes consistent: `0` success, `1` validation/operation
  failure, `2` usage error. Preserve global `--root`/`--config`/`-h` support,
  interspersed flags, `--json` reports (`check`, `missing`, `status`, `scan`,
  `locations`), `ai18n completion` for bash/zsh/fish/powershell (`pwsh`), and
  the command set (`init`, `new-locale`, `add`, `set`, `update`, `check`,
  `generate`, `missing`, `scan`, `locations`, `watch`, `status`, `export`,
  `import`, `completion`, `version`, `help`). `locations` rows carry a 1-based
  `line` plus 0-based `start_byte`/`end_byte` offsets covering the full
  `i18n.VarName` selector; `watch` intervals are bounded to `100ms..24h`,
  configurable through `watch_interval`/`--interval`/`init --watch-interval`,
  and poll source metadata (path, size, nanosecond mtime) instead of OS file
  events (air-style `poll = true` trade-off for Windows/Docker/WSL2
  reliability). Polling is verified on macOS and Linux; Windows binaries are
  built but Windows watch is explicitly documented as not yet tested.
- Preserve primary/additional language neutrality: any BCP-47 locale works;
  no language is a hardcoded default; `init --source-locale` is required.
- Keep docs examples and fixtures aligned with generated output. New behavior
  needs tests:
  - `tests/catalog_test.go` — black-box library behavior tests (exported API).
  - `tests/cli_test.go` — end-to-end tests against the built `ai18n` binary.
  - `examples/vue/backend/i18n/i18n_test.go` — Go runtime translation tests.
  - `examples/react/backend/tests/test_runtime.py` — Python runtime tests.
  - `examples/angular/backend/server/test.mjs` — Node.js runtime/HTTP tests.
  - `npm/test/*.test.mjs` — Node tests for the npm launcher and WebAssembly API.
  Add or extend tests for every bug fix, new config field, CLI flag/command,
  scanner rule, SQLite index behavior, codegen target, and validation rule.
  Tests must pass with `-race` and under `golangci-lint` (0 issues); run
  `make npm-test` for npm/WASM changes.
- When adding a codegen target: update `renderCodegen`, `unsupported target`
  error/list, `--language` help, `CodegenOptions` docs, tests, README target
  tables, and TUTORIAL snippets. Keep generated headers and exported symbols
  consistent.

## Documentation parity

When behavior, constants, examples, error messages, flags, config fields, or
APIs change, update all relevant documentation in the same pull request:

- `README.md` (English primary)
- `README.zh-CN.md` (complete Chinese counterpart; keep top cross-links and
  equivalent sections)
- `README.ja.md`, `README.ko.md`, `README.es.md` (Japanese, Korean, Spanish
  counterparts; keep cross-links and equivalent sections)
- `TUTORIAL.md`
- `docs/*.md` — `README.md`, `design.md` (plus localized design pages),
  `configuration.md`, `cli.md`, `technical.md`, `codegen.md`, `integration.md`,
  `translation-tables.md`, `faq.md`, `frameworks.md` (secondary docs are
  English-only except the localized design pages; keep them aligned with the
  code, README, and each other)
- `docs/install/` — per-channel installation pages (GitHub Releases,
  `go install`, npm, Homebrew, source); keep each channel page and its channel
  README in sync
- `CHANGELOG.md` (user-visible changes; first release uses only `Added`)
- `npm/README.md` (npm/JavaScript/TypeScript channel README: installation,
  CLI launcher, JS/TS WebAssembly API; align installation with
  `docs/install/npm.md`)
- `Formula/README.md` (Homebrew channel README; align with
  `docs/install/homebrew.md`)
- `agents/` (README, templates, workflows)
- `examples/README.md` and the three example READMEs (`examples/vue`, `examples/react`, `examples/angular`), plus any `examples/` docs

Rules for docs:

- The code is the source of truth. Run real commands against a temp project or
  the three `examples/` projects to verify exact outputs, flags, paths, default values,
  generated file contents, and error text before documenting them.
- Keep default-seed fixtures consistent: `m_DrFj`, `m_JF34`, `m_JehP`,
  `m_eH3P`; variables `M_EN_repay_shareholder_loan__DrFj`,
  `M_EN_welcome_name__JF34`, `M_EN_invoice_overdue__JehP`; alphabet
  `5DP7fe4JRTFyn3trHajh`. Only the random custom-seed example
  `ai18n-3f9a1c2b7d4e5f60` (illustrative) is allowed for `--seed` examples; no
  hand-written custom-seed tag fixtures.
- Document configuration fields completely (including `table_output`,
  `go_skip_dirs`, `locations_db`, `ignore`, `scan_dirs`, `scan_ignore`, and
  `watch_interval`), directory ignore files (`.ai18nignore`/`ai18nIgnore`),
  their pattern syntax/limitations (`!` cannot re-include beneath an ignored
  directory), seed consequences, path-resolution semantics, manifest
  `locale_codes`, scanner and metadata-based incremental location-index/
  byte-offset behavior, `watch` metadata polling and interval bounds,
  placeholder validation, and support for all codegen targets.
- Keep ignore semantics documented consistently across `docs/`, `TUTORIAL.md`,
  `agents/`, and the example READMEs; scanner-only `scan_ignore` must
  stay distinct from the shared `ignore`/directory ignore rules.
- Do not leave stale examples, old variable-name prefixes, old seeds, removed
  flags, or dead release links.
- Keep contact/attribution limited to **Facheng Guo** and the single contact
  link in `README.md`; do not add personal email addresses or other personal
  information, and do not repeat the LinkedIn URL in additional files.
- Mention release archives and raw binaries accurately; pinned version
  examples should stay consistent with the current release.

## Code style

- Prefer small, focused changes with tests for each behavior.
- Comments should explain intent, invariants, and user-visible consequences
  (especially seed/tag freeze rules and path semantics), not restate code.
- Keep exported identifiers documented with complete Go doc comments and add
  comments to non-obvious helpers/constants.
- Use standard-library idioms, `errors.Is`, `%w` wrapping, and check returned
  errors (the repo is `golangci-lint` clean with errcheck/errorlint/nilerr/
  staticcheck enabled). Avoid unchecked `fmt.Fprint*`/`Close` calls.
- Keep dependencies minimal and current: use the latest published versions of
  the Go toolchain and direct dependencies when updating (`go get -u ./... &&
  go mod tidy`); update `go.mod`, docs, and CI mentions together
  (`handyid v1.0.3`, `go-unidecode v0.2.0`, `yaml.v3 v3.0.1`,
  `modernc.org/sqlite v1.64.0`).
- Do not commit build outputs (`bin/`, `dist/`), temporary files, editor state,
  or local assistant instruction files (`CLAUDE.md`, `AGENTS.md`, `.claude/`
  are gitignored).
- Preserve Linux/macOS/Windows/FreeBSD build compatibility: pure-Go
  cross-compilation with `CGO_ENABLED=0`, `-trimpath`, and version injection
  via `-ldflags "-X main.Version=..."`.

## Commits and attribution

- Keep commit messages clear and focused on the change and why it matters.
- **No AI attribution:** do not add AI tool/model attribution lines
  (`Co-Authored-By: Claude...`, `Generated with Claude Code`, or similar) to
  commit messages, tag annotations, pull requests, release notes, code
  comments, or documentation. Credit human contributors only. Git history,
  commits, and tags must attribute only the human maintainer (Facheng Guo).
- Do not add generated-by banners, emoji signatures, or process notes to
  public docs.
- If your change affects users, mention it in `CHANGELOG.md` under the
  appropriate section and version.

## Reporting security issues

Do not open public issues for vulnerabilities. Use GitHub private
vulnerability reporting for this repository (`SECURITY.md`), or contact the
maintainer Facheng Guo through the contact details in `README.md`.

## License

By contributing, you agree that your contributions are licensed under the MIT
License (see [LICENSE](LICENSE)).
