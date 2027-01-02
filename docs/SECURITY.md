# Security policy

## Reporting a vulnerability

Please report security issues privately through GitHub's private vulnerability
reporting:

<https://github.com/FachengG/ai18n/security/advisories/new>

Do **not** open a public issue, pull request, or discussion for a suspected
vulnerability. Include:

- the affected version or commit and, when relevant, the catalog `seed` and
  generated-file format;
- the affected component (Go library, `ain` CLI, `watch`, config loader,
  translation table import/export, hardcoded-copy scanner, SQLite location
  index, code generators, npm launcher/WebAssembly API, release packaging);
- steps to reproduce or a proof of concept;
- the impact you expect and any suggested mitigation.

You will receive an acknowledgement as soon as the report is reviewed. Valid
reports are triaged, fixed, and coordinated for disclosure; credit is given
when appropriate and requested.

For non-sensitive questions, use GitHub issues or contact the maintainer,
Facheng Guo (contact link in the README).

## Supported versions

<table align="center">
  <thead>
    <tr>
      <th align="center">Version</th>
      <th align="center">Supported</th>
      <th align="center">Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>1.1.x</code></td>
      <td align="center">Yes</td>
      <td align="center">Current release line: plain-string Basic-mode seeds and `ai18n` CLI self-identification; the seeded tag format and default seed behavior are frozen.</td>
    </tr>
    <tr>
      <td align="center"><code>1.0.x</code></td>
      <td align="center">No</td>
      <td align="center">Superseded by the 1.1.x line; upgrade for the current behavior and fixes.</td>
    </tr>
    <tr>
      <td align="center"><code>&lt; 1.0.0</code></td>
      <td align="center">No</td>
      <td align="center">Not applicable: the project's first public release is 1.0.0.</td>
    </tr>
  </tbody>
</table>

Tag generation uses `github.com/FachengG/handyid` format v1 (frozen alphabet,
shuffle, and Feistel construction). Security fixes in `ai18n` that would change
generated tag codes or the persisted manifest/locale format cannot be applied in
place; such a change requires a new format version and a migration path.
Security fixes in CLI parsing, config loading, table import/export, scanning,
the SQLite location index, code generation, and packaging can be fixed within
1.1.x.

## Security model

`ai18n` is a catalog, code-generation, and validation tool, **not** a security
or secret-management primitive. Its security properties are intentionally
limited and documented.

### Tags, seeds, and generated identifiers are not secrets

- Tags (bare UNID, e.g. `DrFj`) and variable names are deterministic functions of the
  manifest seed and the 1-based catalog slot. Anyone who knows the manifest seed
  can enumerate tags and decode codes, and anyone who can read locale JSON files
  can read every translation. Possession of a tag or generated variable must not
  be treated as authorization, authentication, or a capability.
- Do not use `ai18n` tags, seed values, or identifiers as authentication
  tokens, password-reset tokens, API keys, session identifiers, encryption
  keys, or any secret expected to resist an active attacker.
- Seeds are plain strings used with handyid Basic mode (4–12-character tags, no
  checksum, readability, cryptographic mode, or signatures). Generated
  `--random-seed` values are random 32-character lowercase hex strings; explicit
  `--seed` accepts any user-provided plain string, while handyid structured
  seed values (serialized `...HIDSEED1...` form) are rejected. Seeds are stored in the config `seed`
  field and `manifest.json` and are namespace/permutation parameters, not
  secrets; there is nothing in a catalog seed that needs confidentiality.
- The seed is a namespace/permutation parameter, not a secret key. Catalog
  tags only need to be short deterministic identifiers that are hard to
  mistype; there is no confidentiality, unpredictability, checksum, or
  signature requirement. ai18n uses handyid in its most basic mode only
  (plain string seed, 4–12-character format-v1 tags): structured seed values,
  Enhanced/checksum profiles, cryptographic mode, and signatures are not
  supported or needed. Changing or losing the seed resets every tag mapping
  (and `ain check` fails closed when persisted tags no longer match the seed),
  but this is integrity against accidental drift, not tamper-proofing.

### Catalog files and generated code are trusted repository inputs

- `manifest.json`, locale JSON files, `.ai18n.yaml`/`.ai18n.json` config files,
  translation tables, and generated interfaces are plain files under normal
  version control. `ain check` verifies consistency (stale files, missing or
  unknown tags, format verbs, CJK rules, literal-call rules), but it does not
  authenticate who wrote them.
- Config files choose output paths (`go_output`, `generate[].output`,
  `table_output`, `locations_db`) and scanned source directories
  (`go_source_dirs`, `scan_dirs`), plus `ignore` and `scan_ignore` patterns.
  Directory-level `.ai18nignore` and `ai18nIgnore` files are also repository
  configuration that can exclude paths from scanning, the SQLite index,
  `watch`, and `locations`; a reviewed-looking tree can still contain ignore
  files that hide source files from those tools. Treat `.ai18n.*`/`ai18n.*`
  and `.ai18nignore`/`ai18nIgnore` files as code-reviewed project
  configuration: a malicious or unreviewed config can overwrite intended
  output paths, read unexpected source files during scanning, hide files from
  scan/index coverage, or point the location index at unexpected paths. Do not
  run `ain` with untrusted configuration on sensitive checkouts or CI
  credentials without review.
- Generated code is derived from trusted catalog source text and must be
  reviewed like any other code change. Keep source-message and translation
  edits behind normal review; `ai18n` does not sandbox or validate generated
  code as a security boundary.
- Unicode identifier preservation and Unidecode romanization/transliteration
  produce identifiers, not sanitized security boundaries; treat source text and
  locale values as untrusted content in applications just as with any other
  user-facing string.

### Local tool, network, and derived-data behavior

- The Go CLI binary performs local file operations only: it reads/writes the
  configured manifest, locale files, generated outputs, translation tables,
  and the SQLite location index; it does not make network requests or execute
  generated code/templates during `check`, `generate`, `scan`, `watch`, or
  `locations`.
- The **npm CLI launcher** (`npm/bin/ain.cjs`) is the one component that
  downloads files: on first run it fetches `checksums.txt` and the matching
  raw binary for `process.platform`/`process.arch` over HTTPS from the GitHub
  Release tagged with the package version, verifies the binary's SHA-256
  against `checksums.txt`, caches it under `~/.cache/ai18n` (or
  `AI18N_CACHE_DIR`; `$XDG_CACHE_HOME/ai18n` when set;
  `%LOCALAPPDATA%\ai18n` on Windows), and executes it. Set
  `AI18N_BINARY=/path/to/ain` to skip downloads and use a locally trusted
  binary. It uses only Node.js built-ins (Node 18+).
- The **JavaScript/TypeScript WebAssembly API** (`npm/index.mjs`) loads the
  bundled `npm/wasm/ai18n.wasm` and `wasm_exec.js` (or explicit URLs passed to
  `loadAi18n`), instantiates the compiled Go module locally, and performs
  deterministic in-memory computations; it does not fetch release binaries.
- Translation table import (`ain import`) parses CSV/TSV (including UTF-8 BOM
  handling), validates the entire file before writing, and skips blank cells;
  malformed or invalid tables fail without modifying locale files. It does not
  evaluate cell contents as code.
- Config loading is strict: YAML and JSON reject unknown fields and trailing
  data; invalid schema values fail closed.
- Go source scanning parses `.go` files with `go/parser` and does not execute
  them. It skips test files, common build/vendor directories, configured
  `go_skip_dirs`, and paths matched by `ignore` or directory
  `.ai18nignore`/`ai18nIgnore` files.
- The hardcoded-copy scanner (`ain scan`) reads files under `scan_dirs`
  (respecting built-in skips, `ignore`, directory `.ai18nignore`/`ai18nIgnore`
  files, and scanner-only `scan_ignore`). JS/TS/JSX/TSX/Vue files are parsed
  with the vendored official esbuild v0.28.2 parser (`internal/thirdparty/esbuild`)
  and evaluated as parser-backed AST rules; Go, Python, and Swift use
  lightweight regex/lexer heuristics. It is best-effort (false positives and
  false negatives are expected) and is not a security boundary; `ain check`
  remains the fail-closed catalog gate.
- The SQLite location index (`locations_db`; default `locations.sqlite` next
  to the manifest, e.g. `backend/i18n/locations.sqlite` or
  `i18n/locations.sqlite`) is a derived local artifact maintained
  incrementally by `ain update` and `ain watch` using pure-Go
  `modernc.org/sqlite`: unchanged size and nanosecond mtime reuse stored rows
  without reading content when the `index_meta.semantic_keys` extraction
  fingerprint matches, and SHA-256 content hashes decide whether to re-parse
  changed files. It is not an authentication store or integrity
  proof; treat it as regenerable cache data. `ain watch` only polls local
  scanned Go file metadata (path, size, nanosecond mtime) and runs the same
  local update when it changes; it makes no network requests.
- Release assets are built from repository source by GitHub Actions
  (`CGO_ENABLED=0`, static binaries, `-trimpath`) and published with
  `checksums.txt`. The npm package is published from the same tagged workflow.
  Verify checksums or build from source when you need an independently produced
  binary.

### Dependencies

- Direct Go dependencies are `github.com/FachengG/handyid v1.0.9`,
  `github.com/mozillazg/go-unidecode v0.2.0`, `golang.org/x/sys v0.51.0`
  (required only by the vendored esbuild parser files), `gopkg.in/yaml.v3
  v3.0.1`, and `modernc.org/sqlite v1.64.0` (`go 1.27+` in `go.mod`); there
  are no runtime services or plugins.
- The repository vendors a subset of the official esbuild v0.28.2 Go parser
  under `internal/thirdparty/esbuild` (MIT; see `LICENSE.md` and provenance in
  `UPSTREAM.md`); it is not a `go.mod` module dependency. It is regenerated and
  verified by `scripts/update_esbuild_parser.sh` (which uses `perl` when
  regenerating) and is excluded from the WASM build via build tags.
- License texts and notices for every third-party component compiled into the
  CLI binaries or npm package (including handyid, go-unidecode, yaml.v3,
  golang.org/x/sys, modernc.org/sqlite/libc/mathutil/memory and their
  dependencies, the vendored esbuild parser, SQLite, and the Go runtime) are
  collected in [`THIRD_PARTY_NOTICES.md`](../THIRD_PARTY_NOTICES.md) and shipped
  in GitHub Release archives and the npm package.
- `ai18n` wraps handyid's deterministic identifier format; security properties
  and tradeoffs of that format (wrong-seed/cross-seed decoding, no integrity
  checksum in format v1, etc.) are documented in the handyid project. Treat
  tags as identifiers, not credentials. ai18n uses handyid Basic mode only:
  structured seed values, checksum/Enhanced profiles, cryptographic mode, and
  producer signatures are not used from seed values.

### Human-factors and accessibility

Readable variable names (`EN_DrFj_hello_world`) and short
unambiguous tags are usability features for humans and AI agents (code review,
IDE hover/jump, manual transcription), not security controls. The default
alphabet excludes look-alike glyphs; that reduces human error, not adversarial
attacks.

### Accepted tradeoffs

- Deterministic tags and a fixed built-in default seed make tags reproducible
  and reviewable; they do not hide or protect catalog contents.
- `ai18n` is fail-closed for structural/translation consistency but is not a
  substitution for code review, signed commits, dependency scanning, or secret
  management.
- The generated files and locale JSON are plain text by design so other tools
  and AI agents can edit them; integrity and access control belong to the
  surrounding repository, CI, and deployment systems. Generated code comments
  include the primary source and every locale translation for each emitted
  message (and generated JSON/i18n files contain localized copy), so treat
  generated source files with the same confidentiality as locale files.

## Out of scope

- Misuse of tags/identifiers/seeds as secrets, authentication, authorization,
  or cryptographic keys.
- Tampering by someone who can already modify the repository, CI pipeline,
  release assets, or local filesystem/credentials.
- Vulnerabilities in third-party runtimes/toolchains (Go, Node.js, GitHub
  Actions, library dependencies) themselves; report those to their maintainers.
- Denial of service from deliberately huge translation tables, source trees, or
  locale files supplied by trusted users without resource limits.
- Scanner misses or false warnings on unusual code patterns: `ain scan` is a
  review aid, not a guaranteed detector.
- Loss of translation data or code references caused by intentionally changing
  the seed, hand-editing manifest tags, or deleting generated files — use
  version control and `ain check`.

## Disclosure

Please allow time for a fix and coordinated disclosure before publishing
details. Once a fix is available, the advisory and release notes will describe
the impact and any workarounds.
