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
set of dependencies: `github.com/FachengG/handyid v1.0.9`,
`github.com/mozillazg/go-unidecode v0.2.0`, `golang.org/x/sys v0.51.0`
(required only by the vendored esbuild parser files), `gopkg.in/yaml.v3 v3.0.1`,
and `modernc.org/sqlite v1.64.0` (pure-Go SQLite for the variable-location
index). The official esbuild v0.28.2 parser (MIT) is vendored under
`internal/thirdparty/esbuild` (not a `go.mod` dependency; see `UPSTREAM.md`).

### Required

- **Go 1.27+** (the version pinned in `go.mod`; CI uses the latest stable Go).
- `perl`, used by `scripts/update_esbuild_parser.sh` to regenerate or verify
  the vendored esbuild parser.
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
make lint             # golangci-lint run --config .github/golangci.yml ./...
make example-check    # validate all four examples + run Go/Python/Node tests
make example-matrix   # fast matrix: scan --strict, README links
make example-matrix-full  # matrix + npm/pip deps + frontend builds + HTTP tests
make example-matrix-upgrade  # full matrix + --upgrade Go module refresh (rollback on failure)
make build            # build bin/ain
make dist             # build raw binaries + archives + checksums for all platforms into dist/
make wasm             # build npm/wasm/ai18n.wasm + copy wasm_exec.js
make npm-test         # build wasm and run node --test npm/test/*.test.mjs
make npm-pack         # build wasm and stage/pack the npm package into dist/npm/
make clean            # remove bin/, dist/, and npm wasm/tgz outputs
```

The underlying commands are:

```bash
gofmt -l .
go vet ./...
go test -race -cover ./...
golangci-lint run --config .github/golangci.yml ./...
go run ./cmd/ain --root examples/vue check
go run ./cmd/ain --root examples/react check
go run ./cmd/ain --root examples/angular check
go run ./cmd/ain --root examples/vue scan
go run ./cmd/ain --root examples/vue generate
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
golangci-lint run --config .github/golangci.yml ./...
```

If you changed CLI behavior, generated outputs, config parsing, validation,
scanning, the SQLite location index, the npm/WASM package, or release
packaging, also run `make example-matrix` (and `make example-matrix-full` or
`make example-matrix-upgrade` for dependency-based framework builds/tests and
Go module refresh when network is available) and `make dist` (then clean `bin/`/`dist/` before committing). Run `make npm-test` (and `make npm-pack`
when changing the package layout) after any change under `cmd/ai18n-wasm/` or `npm/`.
Never commit build outputs: they are generated artifacts and are gitignored.

## Format, seed, and tag policy

These rules protect persisted catalogs and generated code references.

### Tag format is frozen

- Tags are a bare code (no prefix) produced by
  `github.com/FachengG/handyid` (format v1: 20-character alphabet
  `3457DFHJPRTaefhjnrty`, deterministic seed-shuffled alphabet and four-round
  Feistel PRP, exact inverse, no runtime randomness). All seeds use handyid
  Basic mode with 4–12-character codes.
- Do **not** change `tagPrefix` (`""`), `tagLength` (4), the handyid format, the
  alphabet, slot mapping, or sequential allocation in place.
- The first 160,000 slots are 4 characters; slots 160,001+ grow to 5
  characters, continuing through 12 characters as each segment fills (total
  4,311,578,947,360,000 slots). Segment-boundary tests are part of the
  contract.
- Any incompatible tag-format change requires a new format version, a
  migration plan, and updated tests/documentation.

### Seeds

- The built-in default seed is the stable constant `ai18n.DefaultSeed`
  (`"ai18n"`), stored in `manifest.json` as `"seed": "ai18n"`. **Do not change
  it.** Default-seed fixtures are: shuffled alphabet `5DP7fe4JRTFyn3trHajh`,
  slots 1–4 tags `DrFj`, `JF34`, `JehP`, `eH3P`.
- Catalog tags only need a low-error deterministic identifier: no secrecy,
  unpredictability, checksum, or signature features are required. Keep handyid
  in its most basic mode (plain string seeds, 4–12-character format-v1 tags);
  do not add structured-seed support, Enhanced/readability profiles,
  cryptographic modes, or signatures.
- Users may choose a custom seed only at `ain init`: `--seed <plain-string>`
  (any non-blank plain string without control characters; handyid structured seed values are rejected) or
  `--random-seed` (`RandomSeed()` → a random 32-character lowercase hex plain
  string, written to both config `seed` and `manifest.json`). All seeds use
  handyid Basic mode only (no Enhanced/Cryptographic/signature features).
  Document and preserve the consequence: changing or losing the seed resets
  every tag (manifest entries, locale keys, generated constants, code
  references) and `check` fails closed. Never hand-edit the seed in
  `manifest.json` or the config `seed` field independently.
- Do **not** add production, private, customer, or project-specific seeds to
  the code, docs, examples, tests, or fixtures. Use the default seed `ai18n`
  for documentation/reference examples, and show generated random seeds only
  as the neutral 32-character lowercase hex shape without pinning custom tag
  fixtures. Tests may use clearly synthetic plain seeds such as `"ai18n"` or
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

- Generated identifiers follow `<PRIMARY>_<UNID>_<slug>`: every target uses
  lowercase slug words (`EN_DrFj_hello_world`), including constant-style
  Rust/PHP/Java/C#/Ruby/Kotlin/Swift targets (`naming.MessageSlug` always
  lowercases the slug). There is no `M_`/`m_` prefix.
- Primary locale codes come from the built-in table in
  `internal/localeid/localeid.go` (`en`→`EN`, `zh`→`CN`, `ja`→`JP`, ...);
  unknown language subtags are uppercased, empty subtags become `XX`.
  A manifest `locale_codes` entry can override a full locale or language
  subtag; keep both resolution paths deterministic and validated by `check`.
- Original Unicode source words are kept for targets whose compilers accept
  Unicode identifiers (all currently supported targets do); the Unidecode
  romanization/pinyinization fallback in `naming.RomanizeSlug` (via
  `naming.MessageSlug`) is for targets or environments that cannot accept
  them. Keep both paths deterministic and documented.
- Never rename a tag or variable for an existing persisted message; new
  variable names change code references. `ain update`/`generate` must
  regenerate every configured target deterministically, and `check` must detect
  stale files.

## Behavior and tests

- Keep tag generation, config validation, table import/export, scanning,
  ignore matching, the SQLite location index, `watch` polling, and code
  generation deterministic: no runtime randomness (except `--random-seed`
  generating a new seed at init), clock, or map-iteration dependence.
  `ain update` incrementally refreshes the SQLite index transactionally: a
  matching `size` and nanosecond `mtime_ns` in `indexed_files` reuses stored
  rows without reading content; otherwise SHA-256 decides between a
  metadata-only update (rows kept) and a re-parse of changed/new content
  (replacing that file's rows); deleted files are removed, and unknown
  variables are validated before commit. `ain add` leaves the index
  untouched; `ain watch` polls source metadata (path, size, nanosecond
  mtime) and triggers the same update when it changes. Keep `internal/catalog/ignore.go` shared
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
- Keep `ain check` fail-closed: exit `1` on any violation, report locations
  and actionable messages, and never silently serve stale/missing strings.
  Translation validation covers `en*` CJK rules, Go `%` format verbs, and
  `{name}`-style brace placeholders (same count and order as the source).
- Keep the scanner best-effort and triageable: `internal/catalog/scan.go`
  orchestrates scanning and owns Go/Python/Swift heuristic rules
  (`scan_go.go`/`scan_python.go`/`scan_swift.go`); JS/TS/JSX/TSX/Vue rules are
  parser-backed AST analysis in `internal/scan/js`, `internal/scan/jsparse`
  (esbuild adapter and Vue SFC splitter), and `internal/scan/text`, with the
  authoritative rule registry in `internal/scan/rules.go` and fixture corpora in
  `internal/scan/testdata/`. Reported raw `i18n.M("literal")` errors exit `1`
  (they cannot be suppressed by `scan_ignore_kinds`/`scan_allowlist`, though
  ignore markers/path rules exclude lines/files), suspected hardcoded text is
  warnings (exit `0` unless `--strict`), and ignore markers/files, shared
  `ignore` rules, directory ignore files, and scanner-only `scan_ignore` work
  as documented; unparseable JS/TS/JSX/TSX/Vue units produce a suppressible
  `js_parse_error` warning, and `scan_ignore_kinds` validation and codegen
  target metadata are registry-derived (`internal/scan/rules.go`,
  `internal/codegen/registry.go`).
  Keep `internal/catalog/locations_db.go`, the WebAssembly stub (`internal/catalog/locations_db_stub.go`), and
  the ignore semantics in parity with the docs.
- Keep CLI exit codes consistent: `0` success, `1` validation/operation
  failure, `2` usage error. Preserve global `--root`/`--config`/`-h` support,
  interspersed flags, `--json` reports on every subcommand except
  `completion` (including `init`, `new-locale`, `add`, `set`, `search`,
  `update`, `check`, `generate`, `missing`, `scan`, `locations`, `watch`,
  `status`, `doctor`, `migrate`, `convert`, `set-source-locale`, `remove`,
  `edit-source`, `merge`, `export`, `import`, `agent-read`/`agent_read`, `version`, `help`),
  `--version` before the command, `ain agent-read`/`agent_read` for embedded
  offline agent standards/reference docs (no config required), `ain completion` for
  bash/zsh/fish/powershell (`pwsh`), and the
  command set (`init`, `new-locale`, `add`, `set`, `search`, `update`,
  `check`, `generate`, `missing`, `scan`, `locations`, `watch`, `status`,
  `doctor`, `migrate`, `convert`, `set-source-locale`, `remove`, `edit-source`,
  `merge`, `export`, `import`, `agent-read`/`agent_read`, `completion`, `version`, `help`). `locations` rows carry a 1-based
  `line` plus 0-based `start_byte`/`end_byte` offsets covering the full
  `i18n.VarName` selector or semantic-key string literal; `watch` intervals are bounded to `100ms..24h`,
  configurable through `watch_interval`/`--interval`/`init --watch-interval`,
  and poll source metadata (path, size, nanosecond mtime) instead of OS file
  events (air-style `poll = true` trade-off for Windows/Docker/WSL2
  reliability). Polling is verified on macOS and Linux; Windows binaries are
  built but Windows watch is explicitly documented as not yet tested.
- Preserve primary/additional language neutrality: any BCP-47 locale works;
  no language is a hardcoded default; `init --source-locale` is required.
- Keep docs examples and fixtures aligned with generated output. New behavior
  needs tests:
  - `internal/tests/catalog_test.go` — black-box library behavior tests (exported API).
  - `internal/tests/cli_test.go` — end-to-end tests against the built `ain` binary.
  - `internal/scan/corpus_test.go` — parser-backed scanner fixture corpora (`internal/scan/testdata/`).
  - `internal/scan/js/parse_fallback_test.go` — JS/Vue parse-failure fallback (`js_parse_error`).
  - `internal/scan/jsparse/*_test.go` — esbuild adapter and Vue SFC splitter tests.
  - `internal/codegen/registry_test.go` — target registry/alias coverage and `docs/codegen.md` sync.
  - `internal/config/config_test.go` — strict config loading/validation tests.
  - `internal/index/index_test.go` — SQLite location-index query/watch-interval tests.
  - `internal/catalog/apple_strings_test.go` — `apple_strings` target tests.
  - `internal/catalog/codegen_golden_test.go` — codegen golden output tests.
  - `examples/vue/backend/i18n/i18n_test.go` — Go runtime translation tests.
  - `examples/react/backend/tests/test_runtime.py` — Python runtime tests.
  - `examples/angular/backend/server/test.mjs` — Node.js runtime/HTTP tests.
  - `npm/test/*.test.mjs` — Node tests for the npm launcher and WebAssembly API.
  Add or extend tests for every bug fix, new config field, CLI flag/command,
  scanner rule, SQLite index behavior, codegen target, and validation rule.
  Tests must pass with `-race` and under `golangci-lint` (0 issues); run
  `make npm-test` for npm/WASM changes.
- When adding a codegen target: add a `TargetDef` in
  `internal/codegen/registry.go` (canonical name, aliases, category flags such
  as `Go`/`Frontend`/`FrontendCategory`/`Resource`/`AppleStrings`/`NeedsTemplate`/
  `AllowsOriginalIdentifiers`), add or adjust embedded templates under
  `internal/codegen/templates/`, update `docs/codegen.md` (test-enforced by
  `internal/codegen/registry_test.go`: every canonical target and alias must be
  documented), update README/TUTORIAL/design target lists and
  `CodegenOptions` docs, and add golden tests (see
  `internal/catalog/codegen_golden_test.go`). `SupportedLanguages`, `Aliases`,
  the `unsupported target` error, and `--language` help all derive from the
  registry. Keep generated headers and exported symbols consistent.

## Parser engine and refactor gates

- JS/TS/JSX/TSX/Vue scanning uses the vendored official esbuild v0.28.2 parser
  under `internal/thirdparty/esbuild`; `internal/scan/jsparse` is the adapter
  that imports it (including Vue SFC splitting), `internal/scan/js` evaluates
  the AST, and `internal/scan/rules.go` is the rule/kind/severity registry
  (including `js_parse_error`). `internal/scan/types.go` defines the shared
  `Finding` type and JS warning-kind constants (bridged to `catalog.ScanFinding`
  in `internal/catalog/scan_engine_ast.go`), while `internal/scan/text` holds
  shared text/placeholder classifiers. Keep parser imports confined to
  `internal/scan/`.
- `scripts/update_esbuild_parser.sh [VERSION]` regenerates the vendored parser
  from the official module (`VERSION` defaults to `v0.28.2`; prerequisites are
  Bash, Go module-proxy access, `perl`, Python 3, and diff/find; it never
  modifies `go.mod`/`go.sum`). `scripts/update_esbuild_parser.sh --verify`
  regenerates into a temporary directory and fails if the working tree differs;
  run it after touching `internal/thirdparty/esbuild` or upgrading the parser,
  and update provenance in `internal/thirdparty/esbuild/UPSTREAM.md` and
  `LICENSE.md`.
- `scripts/check_refactor_gates.sh` runs the local gate suite: gofmt, `go vet`,
  unit tests, parser `--verify`, the default-seed/attribution guard, a
  CGO-free build, and WASM dependency isolation; `--full` adds race tests and
  the example catalog checks. Run it before submitting refactor changes.
- There is no public `scan_engine` config field or `AI18N_SCAN_ENGINE`
  environment switch: the parser-backed JS/TS/Vue engine is the only engine,
  and `internal/catalog/scan_engine_ast.go`/`scan_engine_stub.go` only isolate
  the parser from WASM builds via build tags.

## Documentation parity

When behavior, constants, examples, error messages, flags, config fields, or
APIs change, update all relevant documentation in the same pull request:

- `README.md` (English primary, repository root)
- `docs/readme/README.zh-CN.md` (complete Chinese counterpart; keep top cross-links and
  equivalent sections)
- `docs/readme/README.ja.md`, `docs/readme/README.ko.md`, `docs/readme/README.es.md`
  (Japanese, Korean, Spanish counterparts; keep cross-links and equivalent sections)
- `docs/TUTORIAL.md`
- `docs/*.md` — `README.md`, `design.md` (plus localized design pages),
  `configuration.md`, `cli.md`, `technical.md`, `codegen.md`, `integration.md`,
  `translation-tables.md`, `faq.md`, `frameworks.md` (secondary docs are
  English-only except the localized design pages; keep them aligned with the
  code, README, and each other)
- `docs/install/` — per-channel installation pages (GitHub Releases,
  `go install`, npm, source); keep each channel page and its channel
  README in sync
- `docs/CHANGELOG.md` (user-visible changes; first release uses only `Added`)
- `npm/README.md` (npm/JavaScript/TypeScript channel README: installation,
  CLI launcher, JS/TS WebAssembly API; align installation with
  `docs/install/npm.md`)
- `docs/agents/` (README, templates, workflows)
- `examples/README.md` and all example READMEs (`examples/vue`, `examples/react`, `examples/angular`, `examples/readme`), plus any `examples/` docs

Rules for docs:

- The code is the source of truth. Run real commands against a temp project or
  the four `examples/` projects to verify exact outputs, flags, paths, default values,
  generated file contents, and error text before documenting them.
- Keep default-seed fixtures consistent: `DrFj`, `JF34`, `JehP`,
  `eH3P`; variables `EN_DrFj_hello_world`,
  `EN_JF34_welcome_name`, `EN_JehP_thank_you`; alphabet
  `5DP7fe4JRTFyn3trHajh`. Random examples may only use the neutral 32-character
  lowercase hex plain-seed shape; no custom-seed tag fixtures.
- Document configuration fields completely (including `table_output`,
  `go_skip_dirs`, `locations_db`, `ignore`, `scan_dirs`, `scan_ignore`, and
  `watch_interval`), directory ignore files (`.ai18nignore`/`ai18nIgnore`),
  their pattern syntax/limitations (`!` cannot re-include beneath an ignored
  directory), seed consequences, path-resolution semantics, manifest
  `locale_codes`, scanner and metadata-based incremental location-index/
  byte-offset behavior, `watch` metadata polling and interval bounds,
  placeholder validation, and support for all codegen targets.
- Keep ignore semantics documented consistently across `docs/`, `docs/TUTORIAL.md`,
  `docs/agents/`, and the example READMEs; scanner-only `scan_ignore` must
  stay distinct from the shared `ignore`/directory ignore rules, and note that
  configured generated output paths (`go_output` + every `generate[].output`)
  are excluded from scans automatically.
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
  (`handyid v1.0.9`, `go-unidecode v0.2.0`, `golang.org/x/sys v0.51.0`
  (vendored parser files only), `yaml.v3 v3.0.1`,
  `modernc.org/sqlite v1.64.0`). Parser updates use
  `scripts/update_esbuild_parser.sh` and update `UPSTREAM.md`/`LICENSE.md`
  rather than `go.mod`.
- Do not commit build outputs (`bin/`, `dist/`), temporary files, editor state,
  or local assistant instruction files (`CLAUDE.md`, `AGENTS.md`, `.claude/`
  are gitignored).
- Preserve build compatibility across all release targets (Linux, macOS,
  Windows, FreeBSD, illumos, NetBSD, OpenBSD): pure-Go cross-compilation with
  `CGO_ENABLED=0`, `-trimpath`, and version injection via
  `-ldflags "-X main.Version=..."`.

## Release and version lockstep

Keep the released code, docs, and version metadata in lockstep before tagging
or publishing:

- The `npm/package.json` version, the latest `docs/CHANGELOG.md` version
  heading (`## [X.Y.Z] - YYYY-MM-DD`), and the release tag `vX.Y.Z` must match.
  `scripts/ai/check_release_matrix.py` (run by `make release-matrix-check` and
  CI) enforces `npm/package.json` == latest CHANGELOG heading; when
  `RELEASE_VERSION` is set it also requires the release tag (with optional
  leading `v`) to match. The release workflow validates the tag against both
  before lint/tests/builds and publishing.
- Local builds report the tag/commit injected with
  `-ldflags "-X main.Version=..."` (or the module version for
  `go install ...@version`), so adopter projects should pin/install a release
  tag whose version matches the CLI features and docs they rely on; do not
  publish features under an older unchanged version string.
- Update current version references and regenerate the README example outputs
  (`ain --root examples/readme generate`), then add the matching CHANGELOG
  section before running the release matrix check.
- Keep `THIRD_PARTY_NOTICES.md` current whenever a Go dependency, vendored
  component, or bundled toolchain changes. It is shipped in every GitHub
  Release archive and the npm package (with `LICENSE`), and
  `make release-matrix-check` verifies that packaging includes it.

## Commits and attribution

- Keep commit messages clear and focused on the change and why it matters.
- **No AI attribution:** do not add AI tool/model attribution lines
  (`Co-Authored-By: Claude...`, `Generated with Claude Code`, or similar) to
  commit messages, tag annotations, pull requests, release notes, code
  comments, or documentation. Credit human contributors only. Git history,
  commits, and tags must attribute only the human maintainer (Facheng Guo).
- Do not add generated-by banners, emoji signatures, or process notes to
  public docs.
- If your change affects users, mention it in `docs/CHANGELOG.md` under the
  appropriate section and version.

## Reporting security issues

Do not open public issues for vulnerabilities. Use GitHub private
vulnerability reporting for this repository (`docs/SECURITY.md`), or contact the
maintainer Facheng Guo through the contact details in `README.md`.

## License

By contributing, you agree that your contributions are licensed under the MIT
License (see [LICENSE](../LICENSE)).
