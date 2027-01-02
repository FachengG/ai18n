# i18n conventions and placement rules

`ai18n` is a two-way contract: the catalog is the single source of truth for
user-facing copy, and application code reaches that copy through generated
interfaces or the documented runtime helpers. The scanner is a migration aid
and safety net for canonical patterns—not a promise to recognize every clever
or dynamic way of producing text. Write copy the standard way, and keep
exceptions technical and explicit.

These rules are normative for every supported language and framework; see the
practical [`coding-i18n.md`](coding-i18n.md) quick guide for day-to-day code
examples and review checklists. Coding agents can fetch these rules offline
with `ain agent-read conventions` or focused stack documents such as
`ain agent-read python-standard` / `js-standard` (`--list --json` for all topics). The
mechanical wiring examples live in [frameworks.md](frameworks.md),
[integration.md](integration.md), [codegen.md](codegen.md), and
[TUTORIAL.md](TUTORIAL.md); the scanner reference is
[technical.md](technical.md#hardcoded-copy-scanner).

## Non-negotiable rules (all stacks)

1. **Copy lives in the catalog, not in source code.** Add new strings with
   `ain add --key <semantic.key>` so the manifest, source locale, translations,
   tags, and locations stay linked; update translations through `ain set` or
   `ain import` (and edit `.i18n` review comments through the CLI/workflow, not
   by hand-editing `manifest.json`, locale JSON, or generated outputs).
2. **Call sites reference generated constants or stable semantic keys.** Use
   `EN_DrFj_hello_world`-style generated identifiers or a documented semantic
   key through `t(...)` / `Translate(...)`. Do not put raw user-facing literals
   in templates, components, handlers, error constructors, flash/alert/toast
   messages, or resource strings. Raw `i18n.M("literal")` calls are errors.
3. **No locale branching in application code.** Never choose copy with
   `lang === 'zh' ? … : …`, `{ zh: …, en: … }[lang]`,
   `if (locale === 'zh') return "…"`, or `switch (lang)` in UI/backend code.
   Locale selection belongs to the runtime/provider/request boundary; it
   selects a catalog entry, not a code path.
4. **Use catalog placeholders, never string concatenation.** Write
   `Welcome, {name}` in the catalog and pass `{ name }`/`name` to the runtime
   helper. Do not build sentences with `t(key) + " " + value` or translate
   fragments independently; word order differs across languages. Keep the full
   sentence and all placeholders in one message (with plural/select variants as
   separate catalog messages selected by the runtime/formatting layer).
5. **Keys are hierarchical semantic paths; bare keys are forbidden.**
   Every catalog key MUST be a dotted path with at least two non-empty
   segments (`<domain>.<purpose>`, and preferably
   `<domain>.<feature>.<purpose>` with optional `.variant`). This applies to
   every message, including one-word labels: `yes` is invalid; write
   `default_language.yes`, `common.yes`, or the owning feature namespace;
   `save` becomes `common.save` or `dialog.confirm.save`. Use lowercase ASCII
   snake_case segments (`[a-z][a-z0-9_]*`) separated by dots; do not use
   bare/single-segment keys (`yes`, `ok`, `title`, `save`), camelCase/mixed
   punctuation, source-text slugs, or digits glued onto a word-only final
   segment (`label1`, `views.trailing1`; underscore-separated numbers such as
   `step_2`/`error_404` are fine). The `default.` namespace is reserved for
   auto-derived keys and is rejected for explicit new keys in strict mode.
   Pass an explicit dotted `--key` for new copy. The CLI enforces this by
   default: invalid explicit keys and tag-targeted batch renames are rejected
   with an actionable error unless `--allow-legacy-key` is passed (or
   `strict_keys: false` in config). Omitting `--key` still works and
   auto-derives a conforming `default.<source_slug>` key (for example
   `default.no_key`) while preserving the source-slug generated variable name
   (reserved `default.*` messages persist an optional `identifier_slug`
   manifest field capturing the generated identifier slug—including original
   Unicode source slugs such as `保存更改` and collision/sanitized forms—so
   `ain edit-source`, `key_max_length` changes, and collision transitions keep
   the same generated variable name; `ain edit-source`/`set-source-locale`
   capture it before source changes and key renames clear/recompute it. Legacy
   manifests without `identifier_slug` fall back to structural remainder
   stripping: mixed digit/letter collision suffixes are stripped (8-hex at any
   limit; 6-hex only at configured limit 8, 7-hex only at 9) and a leading
   `item_` sanitization prefix is stripped (including truncated glued-numeric
   keys such as `item_dat` at limit 8 → `dat`), while non-sanitized
   source-matching truncated keys stay intact within current limit rules;
   prefer explicit semantic keys and migrate explicit legacy `default.*` keys);
   legacy nested JSON paths are migrated with `ain migrate` (not `ain add
   --batch-file`). Existing
   legacy keys (single-segment, camelCase/mixed segments, glued word+digits
   segments such as `label1`, or old bare source slugs) remain readable and accepted by validation.
   `ain check --json`/`ain doctor --json` always expose
   `nonconforming_key_count`/`nonconforming_keys` (0/`[]` when clean) and
   `ain doctor` adds a non-fatal warning with examples when non-zero. The
   reserved `default.` namespace is enforced at write time for new/renamed
   explicit keys; read-only diagnostics validate grammar only and do not
   reclassify existing `default.*` keys (auto-derived keys stay stable across
   `edit-source`/`key_max_length`; explicit legacy `default.*` keys allowed via
   `--allow-legacy-key` remain readable and should be migrated manually). The CLI
   defaults strict; the Go library `ai18n.New` keeps legacy-compatible
   `StrictKeys=false` for backward compatibility—set `StrictKeys=true` or config
   `strict_keys: true` in embedders, and use `AddOptions.AllowLegacyKey` for
   migration.
   Migrate legacy keys when touched with a tag-targeted batch item (for
   example inline JSON `ain add --batch-file
   '[{"tag":"DrFj","key":"common.hello"}]' --no-generate`, or a batch file /
   stdin `-`) to rename the key while preserving tag, slot, translations, and
   source; then update references for the new variable name reported by `ain
   add --batch-file ... --json` (`items`/`mappings`; for example `hello` ->
   `common.hello` changes `EN_DrFj_hello` to `EN_DrFj_common_hello`). This
   renames metadata only; never rename an existing tag—tag changes reset
   references and translations. Use `--key` or `--context` to distinguish
   duplicate source text; use `--namespace`/`--scope` to classify messages for
   target filters. Never derive a key from a translation.
6. **One source of truth per surface, one runtime boundary per stack.** Keep
   catalogs under the configured manifest/locales paths, generated interfaces
   under the configured `generate[].output` paths (and `go_output`), and one
   runtime/provider helper per stack. Do not copy locale JSON or `.strings`
   output into multiple hand-maintained files, and do not run a parallel native
   translation catalog (gettext/`.po`, Flask-Babel, `.resx`,
   `NSLocalizedString`/`.xcstrings`, `strings.xml`, `react-i18next`, `vue-i18n`,
   `ngx-translate`, `next-intl`, etc.) alongside ai18n unless it is only an
   adapter/consumer generated from ai18n output.
7. **Locale resolution is not copy selection.** Resolve the active locale from
   the request header/route/session/user preference and let the runtime
   normalize/fallback it. Persist the selected locale (cookie/UserDefaults/
   settings), not translated strings. For locale-dependent formatting (dates,
   numbers, currency, plurals, RTL), use locale-aware formatting APIs
   (`Intl.*`, platform formatters, CLDR plural rules) instead of hardcoded
   language branches; store only the sentence template in the catalog.
8. **Fail closed in review.** `ain check` validates catalog completeness,
   placeholders, duplicate keys, and generated freshness. `ain scan` is
   best-effort for the canonical patterns documented in
   [technical.md](technical.md#hardcoded-copy-scanner). A clean scan is not
   proof that code follows these rules: review hardcoded copy even when the
   scanner misses it, and fix copy to a canonical call shape instead of
   teaching the scanner an exotic pattern.
9. **Exemptions are narrow and documented.** `ai18n-ignore` markers,
   `scan_allowlist` (exact warning texts), `scan_ignore_kinds` (warning kinds),
   and `scan_ignore` paths/globs are for technical/non-user content or files,
   never for genuine UI copy. `scan_ignore_kinds` is temporary migration
   triage, not a permanent policy to silence a rule for production copy.
   Recommended narrow allowlist examples for plot/formula/version notation:
   `scan_allowlist: ["X[i] / Y[i]", "X[i] / bins", "v1"]` (prefer a catalog
   message with a `{version}` placeholder when the version label itself is
   localized). `usage: resource` is manifest metadata for resource-only catalog entries
   (manifests/strings/templates) that have no code call sites; it is not a
   scan-suppression mechanism.
10. **Generated output follows the configured paths and ownership.** Commit
    generated interfaces/resources when the project convention commits them
    (the examples do), keep local indexes like `locations.sqlite` ignored, and
    keep generated freshness verified by `ain check`. Never edit a generated
    file by hand; fix the catalog/template/config and regenerate.

## Placement map

| Artifact | Standard location | Notes |
| --- | --- | --- |
| Project config | `.ai18n.json` / `ai18n.yaml` (auto-discovered; `--config` overrides) | Source locale, manifest/locales paths, scan dirs, generated targets. |
| Catalog metadata | `backend/i18n/manifest.json` (configurable) | Source of truth for tags, semantic keys, placeholders, scopes, resource metadata; managed by `ain`. |
| Locale sources | `backend/i18n/locales/` (`<locale>.json` or `.i18n` bundle/split; configurable) | Source copy + translations; never duplicate into ad-hoc app maps. |
| Go output | `backend/i18n/messages_gen.go`, optional `runtime_gen.go` | `go_output` (MessageKey variables) and/or `go_runtime` target; pair with Go runtime glue in `backend/i18n/i18n.go` or generated runtime. |
| Python output | `backend/app/i18n/messages.py` + a hand-written/shared `runtime.py` loader | Generated constants; `runtime.py` is an app-provided loader (not generated). |
| JS/TS backend output | `src/i18n/messages.ts` / `.mjs` + a hand-written/shared `runtime.ts` loader | Generated constants; `runtime.ts`/`.mjs` is an app-provided loader (not generated), e.g. `backend/server/messages.mjs` for Express. |
| React frontend | `frontend/src/i18n/messages.ts` + `frontend/src/locales/` or configured `locale_json` output | Provider/catalog objects; components call `t(...)`. |
| Vue frontend | `frontend/src/i18n/messages.ts`; optional separate `vue_runtime` output (for example `frontend/src/i18n/runtime.ts`) | `vue` includes its runtime helper by default; `vue_runtime` emits runtime helpers only (no constants/messageKeys), used with `runtime_import` on Vue targets or a legacy semantic-key `key_map`/`locale_json_keyed` setup. |
| Angular frontend | `frontend/src/i18n/messages.ts` (or `src/app/i18n/messages.ts`) | `I18nService` configured at app startup/locale change. |
| Swift native | `macapp/Sources/<Target>/I18n.swift` | Single self-contained constants + runtime file; filter with `message_namespace`/`message_scope`. |
| Apple resources | `macapp/Resources/<locale-dir>.lproj/Localizable.strings` / `InfoPlist.strings` | Generated by `apple_strings` using Apple-standard directory aliases (for example `en-US` → `en.lproj`, `zh-CN` → `zh-Hans.lproj`; `{locale}` is the raw tag and `{locale_dir}` the mapped alias). Set `strings_key` for `Info.plist` keys; declare app localizations/locale directories. |
| Other backend targets | Configured `generate[].output` (for example `src/i18n/messages.rs`, `app/I18n/Messages.php`, `src/main/java/example/Messages.java`, `src/I18n/Messages.cs`, `lib/i18n/messages.rb`, `src/main/kotlin/example/Messages.kt`) | Constants contain stable tags; resolve tags against locale JSON with a single runtime helper beside the generated file. Only `Messages` is the default class/object name; `namespace`/`package` and `output` are configured explicitly. |
| Resource/data outputs | Configured `generate[].output`: `locale_json`/`locale_json_keyed` locale JSON, `key_map` key/tag map, `namespace_manifest` manifest metadata, `markdown`/`template` rendered docs | Generated artifacts; do not hand-edit translated content; regenerate with `ain update`/`generate`. |

## Canonical call-site shapes (preferred)

- **Go:** with `go_output` `MessageKey` variables and `go_runtime`/runtime glue,
  `i18n.Translate(locale, i18n.M(i18n.EN_…))`; with the generic `go` target
  (plain string `const`s), pass the constant directly:
  `i18n.Translate(locale, i18n.EN_…)`. Raw `i18n.M("literal")` is rejected by
  `ain check`.
- **Other backends:** Python `translate(locale, messages.EN_…)`; JS/TS
  `translate(locale, EN_…, params)` or semantic-key
  `translateKey(locale, "key", params)`; PHP/Java/C#/Kotlin
  `Messages.EN_…` tag + active locale lookup; Rust/Ruby top-level `EN_…`
  constant + active locale lookup. Constants carry stable tags, never translated
  text; resolve them at the response/rendering boundary.
- **Frontend render:** call `t(...)`/`i18n.t(...)` at render time with a
  generated constant or semantic key: `{t(EN_…)}`, `{{ t(EN_…) }}`,
  `{{ i18n.t(Tag) }}`; for attributes use the expression form, never literal
  text: `title={t(EN_…)}`, `:title="t(EN_…)"`, `[title]="i18n.t(Tag)"`.
- **Placeholders:** catalog `Welcome, {name}`; call
  `t(EN_JF34_welcome_name, { name })` /
  `I18n.t(Messages.EN_JF34_welcome_name, ["name": name])` /
  `text.format(name=name)` after lookup. Keep the same placeholder spelling in
  every locale; `ain check` validates count/order (and supports
  `placeholder_order: any` for legitimate reordering).
- **Errors:** catalog the user-facing message and map an internal error
  code/type at the boundary; do not embed parent-language literals in
  `errors.New`, `raise`, `panic`, `HttpException`, `Flash`, `abort`, etc.
- **Dynamic content:** choose between *business states* (empty/loading/error)
  and resolve keys; do not choose between hardcoded languages dynamically. If a
  helper computes a label, have it return a message key/constant, not a
  translated string captured at module load.
- **Plurals/select/gender:** `ai18n` does not embed an ICU plural engine; keep
  each variant as its own catalog message (for example `items.one` and
  `items.other`, or `count === 1` message vs `{count} items` message) and let
  the runtime select the variant with `Intl.PluralRules`/CLDR plural rules or a
  format helper. Every variant is still translated, placeholder-validated, and
  checked by `ain check`; never concatenate translated fragments.
- **Bounded dynamic keys:** generated constants and explicit semantic-key
  literals are preferred. When keys must be assembled, use one of these
  supported canonical shapes:
  - template literal with static key segments:
    `` t(`sync.lifecycle.${state}`) ``, `` t(`views.${section}.title`) ``, or a
    helper returning such a template literal (non-interpolated static
    template operands such as `` `views.` + period `` are supported);
  - simple `+` concatenation with static key segments:
    `t("views.report." + period)`. Parenthesized static operands/groups and
    parenthesized dynamic operands join the same chain:
    `t(("views.report.") + period)`, `t(("views." + "grouped.") + period)`,
    `t("views.report." + (period))`. Single-character static segments are valid
    bounded prefixes (`` t(`x.${v}`) `` protects `x.*`); leading wildcards
    (`` `${v}.title` ``) remain rejected.

  The same template/concatenation shapes are recognized in Vue bound-attribute
  and `{{ ... }}` expressions (`` :title="t(`views.kind.${kind}`)" ``,
  `:title="t('views.kind.' + kind)"`). Template prose, HTML comments, static
  text/attributes inside `<pre>`/`<code>` samples, and `v-pre` subtrees are not
  executable key usage; executable `{{ ... }}` interpolations and bound
  expressions inside `<pre>`/`<code>` still count as usage (their copy
  findings remain suppressed as code samples), and only template expressions
  and script contents supply static calls and dynamic key patterns.
  Template-local bindings (`v-for` aliases, slot props, arrow/function params
  or local declarations inside a template expression) shadow `<script setup>`
  declarations only within their proper scope: annotated/literal
  template-expression locals narrow locally, `v-for`/slot names conservatively
  fall back to the wildcard inside their element subtree (not sibling nodes
  after the element), destructuring defaults are evaluated in the outer scope
  and do not shadow sibling setup variables. Static template attributes
  contribute only exact known semantic-key literals as metadata usage (for
  example generated `I18nT keypath="views.foo"`/`i18nKey="..."` or
  `data-key="views.foo"`); they do not supply call patterns or dynamic
  prefixes.
  Inline literal-union parameter/variable annotations, unannotated `const`
  literal or literal-only ternary initializers (`const period = "week"`,
  `const period = flag ? "week" : "month"`, including multiple declarators
  such as `const a = 1, period = "week"`, static no-substitution template
  literals, escaped string literals, parentheses, and `as`/`satisfies`
  suffixes), and literal-only ternaries narrow the match
  (`period: "week" | "month" | "year"` marks only those keys; shadowing
  declarations—including destructured/decorated/no-paren arrow/catch/`using`/
  loop/function/class bindings—block outer narrowing, Vue normal `<script>`
  top-level bindings do not narrow template uses, generic type-parameter
  defaults are type-only, and `undefined`/`null` union members are ignored);
  Comments/trivia between concatenation operands/operators (including line
  comments before grouped operands), non-interpolated static backtick
  operands, escaped static literals (including JS `\xHH`/`\uHHHH`/`\u{...}`
  escapes and line continuations in interpolated template static segments),
  chained `as`/`satisfies` assertions (parenthesized or directly on a static
  operand) and validated conditional types, and plain parentheses around
  operands are transparent. `let`/`var` initializers (including nested
  `var` function-scope shadowing), non-literal annotations
  (`const period: string = "week"`), type aliases, cross-file types,
  `defineProps<...>()`/`ref<...>()` generic calls, optional/complex or
  destructured annotations (`period?: ...`), ambiguous arrow/type positions,
  and mixed ternaries (`flag ? "week" : other`) fall back to the full
  static-segment wildcard (`prefix.*`, `prefix.*.suffix`); ternary and
  comma-expression initializers must be inline on the const initializer
  statement (multiline/ambiguous initializers fall back to the wildcard). That wildcard marks
  every matching catalog key used and protects it from `ain remove
  --prune-unused` — including dead keys under that prefix — so review
  `--prune-unused --dry-run` and use inline literal unions or literal-only
  ternaries where broad prefixes would retain dead keys.
  Opaque dynamic keys (`t(variable)`, keys computed/decoded across functions
  without a visible template or concatenation shape) are not inferred: use
  generated constants, exact key metadata literals, or an explicit target
  `message_keys`/`message_keys_file`; they remain the caller's responsibility to
  verify before pruning. In particular runtime-prefix helpers such as
  `` function knownKey(prefix, value) { return `${prefix}.${value}` } `` are not
  inferred even when call sites pass a literal prefix; refactor each prefix to
  an inline bounded template (`` t(`inventory.kind.${kind}`) ``) or an explicit
  key map. Frontend `*.test.*`/`*.spec.*` files are skipped by usage scanning,
  so keys referenced only from tests are reported unused unless they also have
  a production call site or are selected by a target `message_keys`/
  `message_keys_file` list.

## Rejected patterns (refactor instead of relying on the scanner)

These are intentionally not part of the supported call contract; even when a
heuristic happens to recognize one today, code review should require the
canonical shape:

- Locale switches/maps in code: `lang === 'zh' ? '中文' : 'English'`,
  `{ zh: '…', en: '…' }[lang]`, `if (locale.startsWith('zh')) return '…'`,
  `switch (lang) { case 'zh': return '…' }`.
- Capturing copy in module-scope constants or class fields
  (`const labels = { home: t('nav.home') }`), then serving a frozen language
  after locale switches.
- Copy produced via string concatenation, template interpolation of sentence
  parts, `sprintf`/`format` with language-specific templates, or generated
  code that renders literals outside the catalog.
- Copy hidden in helper returns, dynamic getters, callback tables, computed
  keys, `eval`/dynamic import strings, regex construction, or arbitrary
  aliases that are not simple documented bindings.
- Locale-derived regex/list/Map/Set checks used to pick hardcoded copy, or
  locale maps inside objects returned to UI; use `t(...)` with the active
  locale instead.
- Bare/single-segment or flat semantic keys (`yes`, `save`, `title`,
  `en_text_1`, `label2`); use hierarchical dotted paths such as
  `default_language.yes` / `common.save` / `dialog.confirm.delete`.
- Hardcoded copy in resource strings, templates, or generated files; only
  catalog-backed generated output is authoritative.
- Parallel native translation catalogs (gettext/`.po`, Flask-Babel, `.resx`,
  Android `strings.xml`, `NSLocalizedString`/`.xcstrings`,
  `react-i18next`/`vue-i18n`/`ngx-translate`/`next-intl` or similar), whether or
  not a library UI adapter wraps ai18n; platform locale detection/formatting is
  allowed, a second copy of translations is not.
- Treating `ai18n-ignore`/`scan_allowlist`/`scan_ignore_kinds`/`scan_ignore`
  as a way to keep localized code paths; migrate the code to the catalog.

## Borrowed i18n practices and project control

ai18n deliberately borrows proven practices from established i18n ecosystems
while keeping one catalog and one pipeline:

| Established practice | How it applies in ai18n |
| --- | --- |
| BCP 47 locale tags and fallback chains | Locale tags are BCP 47 (`en-US`, `zh-Hans`, …); runtime normalizes and falls back to the primary locale; identifier-code mappings live in `manifest.locale_codes` only for generated names. |
| gettext `msgid`/`msgctxt`/translator comments | Source text is the readable `msgid`, `--key`/`--context` distinguish duplicates, and `description`/scope/namespace metadata travels into `.i18n` comments and generated hover comments so translators see context. |
| ICU MessageFormat/CLDR plural categories | Keep full sentences with named `{placeholders}`; express plural/select/gender as separate catalog messages selected by CLDR rules (`Intl.PluralRules` etc.); `ain check` validates placeholder count/order across every locale. |
| CLDR/Intl number, date, currency, relative-time, list, RTL formatting | Format values with platform/Intl/CLDR APIs and inject them into catalog templates; never store preformatted values or language-specific format branches in code/catalog. |
| Translation pipeline/CAT tools (CSV/TSV, PO/XLIFF ecosystems) | `ain export`/`ain import` provide a complete CSV/TSV table with tags/variables/source; organizations using PO/XLIFF/CAT tools convert to/from CSV/TSV outside ai18n and keep ai18n manifest/locales as the only committed catalog. |
| Frontend i18n libraries (formatjs/react-intl, i18next/react-i18next, vue-i18n, ngx-translate, next-intl) | Use their UI integration only as a thin adapter over ai18n-generated catalogs when needed; do not maintain a second translation source, locale switcher, or message map in those libraries. |
| Framework/native catalogs (Django gettext, Flask-Babel, .NET .resx, iOS `.strings`/`.xcstrings`, Android `strings.xml`) | Use the framework for locale detection/formatting only. Translations live in ai18n; native resources such as Apple `.strings` are generated from the catalog (`apple_strings`), not hand-maintained in parallel. |
| Key/glossary/terminology management | Semantic keys name meaning, not text; shared terminology belongs in catalog entries/namespaces and placeholders, with one canonical translation per locale reviewed by humans. |

**Project control model**

- **Ownership:** product/engineering owners approve source copy, semantic keys,
  and catalog metadata; translators/locale reviewers approve translations;
  code owners enforce these conventions in review. AI may draft copy or
  translations, but humans review and approve.
- **One pipeline:** add source via `ain add`; update source text/metadata via
  `ain edit-source` (promote an existing locale with `ain set-source-locale`);
  update translations via `ain set` or `ain export`/`ain import`; inspect via
  `ain search`/`ain missing`; refresh via `ain update`/`ain generate`; and gate
  with `ain check`, `ain scan --strict`, and `ain doctor`.
- **CI gates:** fail on `ain check` violations, generated output staleness,
  unresolved warnings for real copy, duplicate/inconsistent placeholders, and
  scanner errors; run `ain generate`/`update` and commit the refreshed generated
  outputs according to project policy. Use `check --json`/`missing` to report
  coverage and unused entries.
- **Usage protection:** `usage: resource`, messages selected by configured
  `apple_strings` targets, and messages explicitly selected by a target's
  `message_keys` or `message_keys_file` list count as used and are protected
  from `ain remove --prune-unused`; scope/namespace-only target filters do not
  mark every included message used. Template-literal/concat dynamic prefixes
  also protect matching catalog keys (narrow literal unions where possible).
- **Change control:** keys/tags are stable; duplicate sources need
  `--key`/`--context`; source changes use `ain edit-source` (not hand edits);
  namespace/scope migrations follow the documented two-step batch flow;
  deprecations use `ain remove <tag|key> --keep-slots` so slots are tombstoned
  (plain `ain remove` compacts and retags later messages by default; review
  mappings when compaction is intentional; `ain remove --prune-unused` uses
  stable tombstones unless `--compact` is passed), and `check` catches stale
  generated output before release.
- **Locale rollout checklist:** add locale with `ain new-locale`; complete all
  catalog entries or explicitly track missing ones; verify placeholders/format
  verbs, plural variants, locale formatting and RTL/length in context; review
  with native/fluent reviewer; only then ship the locale.
- **Exception register:** allowlist/ignore markers/`usage: resource` entries are
  narrow, documented with a reason/owner, and periodically reviewed. A new
  exotic code shape is not a reason to add a scanner special case: either
  refactor the code to a canonical catalog call or update these conventions
  and tests together before adding support. Project-specific **vocabulary**
  additions (unit tokens, copy-like attribute names, custom static key-call
  callees) belong in config extensions (`scan_mixed_units_add/remove`,
  `scan_copy_attributes_add/remove`, `frontend_key_callers_add`); extensions
  never relax the bounded dynamic-key or no-parallel-catalog rules.
- **Release/version hygiene:** bump/align `generated_version` and manifest
  schema as documented; keep the optional SQLite location index out of git;
  `ain doctor` reports version/tombstone/resource drift before release.

## Scanner boundaries (what `ain scan` is and is not)

`ain scan` uses parser-backed AST rules for JS/TS/JSX/TSX/Vue and lightweight
heuristics for Go/Python/Swift. It reliably reports the documented canonical
shapes (direct language-conditioned ternaries/branches, locale maps, canonical
mixed JSX/Vue text, copy passed to common UI/error helpers, and literal Go
`i18n.M("…")` calls—regex in `scan`; import-aware rejection is enforced by
`ain check`) and emits `js_parse_error` for unparseable JS/TS/JSX/TSX/Vue
units. It is intentionally **not** exhaustive:

- It does not execute code or resolve arbitrary dynamic data flow, computed
  message keys, runtime-generated markup, imported/helper-returned copy, or
  locale-aware formatting functions.
- Single-letter identifier names using only lowercase ASCII `a`–`z` are treated
  as language-subject names by compatibility heuristics; unusual short variable
  names can under- or over-match. Do not rely on that heuristic in new code—name variables
  explicitly and use semantic keys.
- Only `||` and `??` operands count as locale subjects; `&&` is handled as a
  logical condition only when one side is itself a locale condition. The
  single-letter heuristic applies only to direct identifiers, not member chains
  such as `p.keyPrefix`/`p.localeKey`, except explicit language-named members
  (`p.locale`/`e.lang`) including indexed/accessor forms
  (`p.languages[0]`, `p.languages.at(0)`, `q.lang[0]`, `q.locale.code`); regex
  character classes (`[\da-f]`) and
  escaped regex tokens are not locale literals; branch fallback collection does
  not harvest operands of comparison conditions; function/arrow/slot/v-for
  pattern defaults are scanned; `v-pre` template subtrees are compile-skipped
  (including `v-pre` on HTML void elements such as `<img v-pre>`, which skips
  only that tag) and not parsed as expressions/copy; function bodies
  conservatively see same-file assignments declared later (hoisted functions).
- The scanner will not grow special cases for idiosyncratic ways of writing
  copy. If review finds hardcoded/user-facing copy that follows an
  unsupported shape, refactor it to the canonical catalog call; do not
  contort the scanner or add allowlist entries.
- `ain check` is the fail-closed catalog/interface gate; `ain scan` is
  best-effort migration feedback. Passing `scan --strict` complements, but
  does not replace, `check` and code review.
- Mixed JSX/Vue text adjacent to `{...}`/`{{ ... }}` is reported per static
  run (`Hello`, `and welcome`, …), not as one combined sentence suggestion;
  technical fragments (separators, single-letter/unit fragments such as
  `bp/`, `bp ·`, `B · v`, `· v`, `(v`, `px`, `mm）`, `· UV`, health/fitness
  units `min`/`hr`/`bpm`/`kcal`/`mi`/`ft`/`ml`/`spm`/`mg`/`yd`/`lb`/`oz`/
  `mmHg`/`rpm`/`spO2`/`mmol`/`reps`/`sets` plus existing `km`/`kg`/`ms`/...,
  unambiguous mixed-case spellings starting lowercase such as `mL`/`dL`/
  `mmHg`, and compound ratio units such as `min/km`/`mL/kg/min`/`mmol/L`
  where every component is a known unit; ambiguous uppercase/title-case short
  variants such as `HR`/`Mi`/`ML` are preserved as copy; project tokens can
  be added/removed via `scan_mixed_units_add`/`scan_mixed_units_remove`),
  unit/single-letter token pairs like `bp · v`/`ms · v`/`100px/s`, masked
  identifiers like `ldr_••••`) are filtered, while concatenated lowercase
  identifier fragments starting/ending with `-`/`_` (`row-`, `item-`,
  `-suffix`) are technical and single-character CJK copy
  (`元`, `共`/`个`, which keeps the run as copy), multi-letter words, and
  copy-like short-word pairs (`OK/No`, `Hi/By`) are kept (HTML entities such as `&nbsp;` are ignored
  for classification). Render-copy scanning also descends literal-only
  template interpolation wrappers such as `` `${cond ? 'Yes' : 'No'}` `` so
  their nested ternary branches are reported, and concatenated lowercase
  identifier fragments are filtered only when concatenated with a dynamic
  value. When
  migrating, compose the full catalog message with placeholders
  yourself (for example `local {local} · remote {remote}`). `v-pre` is for
  literal compile-skipped samples, never a way to hide real UI copy.
- Parse-error message columns count Unicode code points (runes) on the 1-based
  file line; `start_byte`/`end_byte` remain UTF-8 byte offsets.

## Per-language and framework rules

### Go (`go`, `go_runtime`) — Gin, net/http, Echo, Fiber, Chi, html/template

- **Where:** catalog in `backend/i18n/`; generated `messages_gen.go` (with
  `go_output`) and/or `runtime_gen.go` (`go_runtime`) beside the shared runtime
  glue in `backend/i18n/i18n.go`; handlers stay in `backend/...`; templates
  receive already-translated strings.
- **How:** with `go_output` `MessageKey` variables (`go_output` is the default
  `backend/i18n/messages_gen.go`) translate at the response boundary with
  `i18n.Translate(locale, i18n.M(i18n.EN_…))`; with the generic `go` target
  constants are plain strings (`const EN_… = "JehP"`), so pass them directly:
  `i18n.Translate(locale, i18n.EN_…)` (set `go_output: none` when using generic
  `go` to avoid duplicate files). All Go routers—Gin, net/http, Echo, Fiber,
  Chi—use the same translated-at-boundary shape (`c.JSON`/`json.Encode`/
  `echo`/`fiber` response maps carrying translated strings). Use
  `html/template` with translated values passed from handlers rather than
  embedding visible copy in template source; format `{name}` placeholders after
  translation. `ain check` rejects raw `i18n.M("literal")` calls.
- **Forbidden:** `errors.New("…")`/`fmt.Errorf("…")` user copy, `gin.H{"message":
  "…"}`, `http.Error(w, "…", …)`, raw HTML/template copy, locale conditionals
  in handlers, hand-built `fmt.Sprintf` sentences.

### Python (`python`) — Flask, FastAPI, Django

- **Where:** generated `backend/app/i18n/messages.py`; hand-written/shared
  loader `backend/app/i18n/runtime.py`; request handlers under `backend/app`.
- **How:** normalize the request/route locale (`Accept-Language`,
  `request.accept_languages`, `request.LANGUAGE_CODE`, FastAPI header
  dependency), then `translate(locale, messages.EN_JehP_thank_you)`. Format
  `{name}` placeholders after translation with `text.format(name=...)`. Flask,
  FastAPI, and Django all use the same generated module + loader; Django's
  `gettext`/`LocaleMiddleware` may resolve the request locale but its message
  catalog must not become a second copy of UI/error strings (likewise
  Flask-Babel `gettext`).
- **Forbidden:** `raise ValueError("Input …")`, `flash("Saved")`,
  `jsonify(message="…")`, `abort(400, description="…")` with hardcoded copy;
  `if locale == "zh": return "…"`; storing translated strings in module-level
  caches/business objects; concatenating translated fragments; hand-maintained
  gettext `.po` translations for copy already in ai18n.

### JavaScript / TypeScript backends (`javascript`, `typescript`) — Express, Fastify, NestJS

- **Where:** generated `src/i18n/messages.ts`/`.mjs` and a hand-written/shared
  `src/i18n/runtime.ts` loader; server handlers under `src/`.
- **How:** resolve locale from `Accept-Language`/route; call
  `translate(locale, EN_JehP_thank_you, params)` (third argument for
  placeholders) or, for semantic-key catalogs, `translateKey(locale, "key",
  params)`. The loader is app-provided (the example runtime exports
  `translate`/`translateKey`); Express, Fastify, and NestJS use the same
  boundary translation shape.
- **Forbidden:** response/error literals (`res.json({ message: "…" })`),
  `throw new Error("…")` user copy, locale ternaries/maps, module-scope
  cached translated strings, dynamic template strings that bake language
  decisions into code, or a parallel i18next/next-intl catalog. Technical logs
  may be literal, but user-visible errors must come from the catalog.

### React (`react`) — including Next.js and Remix

- **Where:** generated `frontend/src/i18n/messages.ts`; catalogs from
  `locale_json` outputs imported into `I18nProvider`; components under
  `frontend/src`.
- **How:** wrap the app in `I18nProvider locale={…} catalogs={…}
  fallbackLocale=…`; use `const { t } = useI18n()` and
  `<p>{t(EN_JehP_thank_you)}</p>`, `<button title={t(EN_…, { name })}>`.
  Compute derived labels with `useMemo`/render-time calls, never at module
  scope. Next.js/Remix/SSR: resolve locale server-side from route
  params/cookies and pass the same locale and catalogs through hydration.
- **Forbidden:** literal JSX text/attributes, locale ternaries/maps, arrays of
  copy, `t(...)` captured once outside render, `Intl` replaced by
  language-specific format strings, manually splicing locale JSON instead of
  generated catalogs, or keeping react-i18next/next-intl/react-intl message
  files as a parallel catalog rather than a thin generated-data adapter.

### Vue (`vue`, `vue_runtime`) — Vue 3, Nuxt/Vite SSR

- **Where:** generated `frontend/src/i18n/messages.ts`; catalogs from
  configured `locale_json`/`locale_json_keyed`; optional separate
  `vue_runtime` target emits runtime helpers only (no constants or
  `messageKeys`) for code-split/shared runtimes, paired with Vue targets via
  `runtime_import` or with `key_map`/`locale_json_keyed` in legacy
  semantic-key/keyed apps. Do not duplicate the runtime map when using
  `vue_runtime` + `key_map`.
- **How:** `provideI18n(createI18n(locale, catalogs, fallback))` consumed with
  `const { t } = useI18n()`; `provideReactiveI18n(createReactiveI18n(...))`
  consumed with `useReactiveI18n()` (or reactive `I18nT`/plugin). Use
  `{{ t(EN_JehP_thank_you) }}`, `:title="t(EN_…)"`, or `I18nT` in templates
  (`I18nT keypath="…"`/`i18nKey="…"` static or bound key attributes count as
  key usage).
  Use `computed()`/getters or inline template calls for reactive language
  switching; keep `<pre>`/`<code>` technical; use catalog `{name}` with
  `t(key, { name })`; do not rely on `v-html` literal markup for localized
  copy.
  Render-copy scanning also descends a template literal that is only
  interpolation wrappers (for example ``{{ `${cond ? 'Yes' : 'No'}` }}``) so
  its literal-only ternary branches are reported; template-literal static
  prefixes/suffixes keep their existing interpolation findings.
- **Forbidden:** raw template text/attributes (including literal-only results
  in copy-like bound attributes such as `:text`, `:title`, `:aria-label`, and
  mustache ternaries—`ain scan` reports these as `jsx_attribute`/`jsx_text`),
  language-conditioned ternary or map expressions in template/script,
  module-scope frozen `t()` results, manually maintained locale objects,
  `lang`-driven `v-if` choosing hardcoded copy, or vue-i18n message files as a
  second catalog (a compat facade over ai18n is fine only when driven by
  ai18n data). Technical bound attributes (`:id`, `:class`, `:key`, ...) and
  `t(...)`/generated-constant expressions are not copy findings.

### Angular (`angular`) — including Angular Universal

- **Where:** generated `frontend/src/i18n/messages.ts`; catalogs from
  `locale_json`; configure `I18nService` at startup/locale change.
- **How:** `inject(I18nService)` or constructor injection;
  `i18n.configure(locale, catalogs, fallback)`; in templates
  `{{ i18n.t(Tag) }}`, `[title]="i18n.t(Tag)"`; keep the generated tag
  constant in a component field. Use `TransferState`/server-provided locale
  for Angular Universal SSR so server and client render the same language.
- **Forbidden:** literal template text/attributes, locale conditions in
  templates/components, string concatenation around `t()`, storing localized
  labels in singleton services at module load, bypassing `I18nService` with
  ad-hoc maps, or ngx-translate/Perspective catalogs as a parallel source.

### Swift (`swift`) and Apple resources (`apple_strings`) — SwiftUI, AppKit, macOS

- **Where:** generated `macapp/Sources/<Target>/I18n.swift` (constants enum
  `Messages` + embedded `I18n` runtime), filtered to native copy with
  `message_namespace`/`message_scope`; resource-only `Localizable.strings`/
  `InfoPlist.strings` via `apple_strings` into `<locale-dir>.lproj/`
  (`en.lproj`, `zh-Hans.lproj`, …); matching `Info.plist` keys/declared
  localizations. Keep resource-only entries in a dedicated namespace filtered
  out of the Swift runtime target. Constant prefixes derive from the catalog
  source locale (`EN_…` for `en-US`, `CN_…` for `zh-CN`, overridable via
  `manifest.locale_codes`).
- **How (SwiftUI):** render-time `Text(I18n.t(Messages.EN_JehP_thank_you))`,
  `I18n.t(Messages.EN_…, ["name": name])`; store the preference with
  `@AppStorage`/`UserDefaults` and drive views from `I18n.setLocale(...)` and
  `I18n.didChangeNotification`. **How (AppKit):** call `I18n.setLocale(...)`
  before building windows/menus and re-apply every `title`/`stringValue`/
  menu/alert/control copy on `I18n.didChangeNotification` (AppKit controls do
  not auto-refresh). `LocalizedError.errorDescription` returns `I18n.t(...)`;
  convert interpolated Swift strings into catalog `{name}` entries and pass
  `["name": expr]` rather than `"\(expr)"` in user copy. Use `strings_key` for
  Info.plist keys (`strings_key` → semantic key → tag) and `usage: resource` for
  resource-only entries.
- **Forbidden:** `Text("Save")`, `title = "Settings"`, `NSLocalizedDescriptionKey:
  "…"`, `I18n.t("literal copy")` where a generated constant/key exists,
  hand-maintained `.lproj` strings, `NSLocalizedString`/`.xcstrings` as a
  second catalog for ai18n copy, locale conditionals selecting UI copy, or
  multiline/raw strings hiding visible copy.

### Rust (`rust`)

- **Where:** configured generated file (for example `src/i18n/messages.rs`);
  one runtime loader beside it resolves locale JSON tags.
- **How:** generated module-level constants (no `Messages` wrapper) such as
  `pub const EN_JehP_thank_you: &str = "JehP";` are stable tags; load locale
  JSON into a map and resolve at the boundary, falling back to the primary
  locale; keep `{name}` placeholders in catalog values and substitute after
  lookup. `ain check`/config validation cover catalog usage.
- **Forbidden:** hardcoded `String`/`&str` user copy in handlers/errors/macros,
  locale branches, manual per-language maps in Rust source, or embedded
  translations instead of locale JSON.

### PHP (`php`)

- **Where:** generated class at the configured `output` path; class name
  defaults to `Messages`; configure `namespace` (for example `App\I18n`) and
  output (for example `app/I18n/Messages.php`); one runtime helper loads locale
  JSON.
- **How:** `Messages::EN_JehP_thank_you` yields the tag; resolve with the
  active locale map (`json_decode`) and format placeholders after lookup.
  Keep generated class in its configured namespace path; do not hand-edit.
- **Forbidden:** literal strings in `throw`/JSON responses/translated
  templates, locale `if`/`switch`/array maps producing copy, or
  `["zh" => "…", "en" => "…"]` app-side translations.

### Java (`java`)

- **Where:** generated final class at the configured `output` path; class name
  defaults to `Messages`; configure `package` (for example
  `com.example.i18n`) and output (for example
  `src/main/java/com/example/i18n/Messages.java`); one runtime helper loads
  locale JSON.
- **How:** use `Messages.EN_JehP_thank_you` as tag with the active locale
  catalog; return translated strings from a service/boundary rather than
  inside low-level exceptions; format `{name}` after lookup.
- **Forbidden:** hardcoded messages in `Exception` constructors/API DTOs,
  locale conditionals/maps in `switch`/`if`, property bundles duplicated
  outside the generated catalog, or concatenated translations.

### C# (`csharp`, aliases `cs`, `c#`)

- **Where:** generated class at the configured `output` path (for example
  `src/I18n/Messages.cs`); class name defaults to `Messages`; configure
  `namespace` (for example `App.I18n`) and output; single runtime loader for
  locale JSON.
- **How:** `Messages.EN_JehP_thank_you`, active locale map lookup, format
  placeholders after lookup; use DI/request culture provider for locale only,
  not for copy selection.
- **Forbidden:** hardcoded UI/error strings in controllers/services, locale
  conditionals (`CultureInfo` branches selecting text), `.resx`/JSON copies
  maintained outside the catalog, or string concatenation of sentence parts.

### Ruby (`ruby`, alias `rb`)

- **Where:** generated `lib/i18n/messages.rb` (or configured output); runtime
  loader reads locale JSON (`JSON.parse(File.read(...))`).
- **How:** top-level constants (no `Messages` wrapper) `EN_JehP_thank_you` hold
  tags; resolve in active locale hash, fallback primary; format `{name}` after
  lookup.
- **Forbidden:** literals in views/controllers/flash/raise, locale ternaries
  or hashes in app code, hand-maintained locale YAML/JSON outside the
  catalog, or translating fragments separately.

### Kotlin (`kotlin`, alias `kt`)

- **Where:** generated object at the configured `output` path (for example
  `src/main/kotlin/com/example/i18n/Messages.kt`); object name defaults to
  `Messages`; configure `package` (for example `com.example.i18n`) and output;
  runtime loader for locale JSON.
- **How:** `Messages.EN_JehP_thank_you` tag resolved against active locale
  map; pass `{name}` params; keep locale resolution at boundary.
- **Forbidden:** literal UI/error strings, locale `when`/`if` selecting copy,
  hardcoded maps outside generated catalog, or string templates mixing
  translated fragments.

### Resource / data targets

- **`locale_json`:** per-locale tag-keyed JSON (`{ "<tag>": "text" }`) for
  runtimes; place at configured outputs (for example
  `backend/i18n/generated/locales/en-US.json`); generated only, never edited by
  hand.
- **`locale_json_keyed`:** per-locale semantic-key-keyed JSON (with tag
  fallback) for `t("key")` runtimes; same generated-only placement rules.
- **`key_map`:** TS `messageKeys`/`resolveMessageKey` helper mapping semantic
  keys to stable tags for semantic-key frontends (pair with `vue_runtime` for
  the legacy keyed Vue path).
- **`namespace_manifest`:** namespace metadata with per-namespace locale maps
  and `locale_hashes` (`ai18n-cjson-v1`) for server-side authorization/caching/
  integrity checks; generated output only.
- **`apple_strings`:** per-locale `<locale-dir>.lproj/Localizable.strings` or
  `InfoPlist.strings`; keys use `strings_key` → semantic key → tag; resource
  messages automatically count as used and are excluded from unused/prune;
  declare matching `Info.plist` keys/localizations; never hand-edit generated
  `.strings`.
- **`markdown`:** per-locale rendered Markdown output from the configured
  template using `{{key}}`/`{{UNID}}` placeholders; source template and catalog
  copy are the truth, rendered files are generated; mark entries used only by
  this output with `usage: resource` when they have no code references.
- **`template`:** per-locale rendered text output from the configured template
  using `{{key}}`/`{{UNID}}` placeholders; generated output only; mark
  template-only entries with `usage: resource` when they have no code
  references.

## Code-review checklist

- [ ] Every new visible string is in the catalog with a semantic dotted key
      (or generated constant) and source-locale text; every key has at least
      two hierarchical segments (`namespace.item`, even short labels such as
      `default_language.yes`), with no bare keys like `yes`/`save`; no raw
      literals in code, templates, errors, or resources; generated output is
      fresh.
- [ ] Call sites use generated constants/semantic keys through the stack's
      runtime helper (`t`, `Translate`, `translate`/`translateKey`, `I18n.t`,
      `I18nService.t`), with placeholders passed as params and no concatenated
      fragments; plural/select variants are separate validated messages.
- [ ] No locale-conditioned branching/maps/aliases in application code; locale
      choice only enters through the runtime/request/preference boundary;
      formatting uses Intl/platform formatters.
- [ ] Copy is evaluated at render/response time (no module-scope frozen
      translations), and SSR/hydration/AppKit refresh uses one shared
      locale/catalog.
- [ ] No parallel native/library translation catalog (gettext/Flask-Babel,
      `.resx`, `.xcstrings`/`NSLocalizedString`, `strings.xml`, i18next,
      vue-i18n, ngx-translate, next-intl, etc.) duplicates ai18n copy; adapters
      consume ai18n output.
- [ ] `ain scan --strict` is clean for user copy; any `ai18n-ignore`/
      `scan_allowlist`/`scan_ignore_kinds`/`scan_ignore` exception is
      intentional, documented, reviewed, and not hiding UI copy. Resource-only
      catalog entries are marked `usage: resource` or selected by a resource
      target, not used as a scan suppression.
- [ ] Dynamic keys use only the bounded template/concat shapes above (or
      explicit metadata/key lists); before `--prune-unused`, verify opaque
      dynamic keys and review `--dry-run` removals.
- [ ] Framework-specific placement rules above are respected; unsupported
      exotic shapes have been refactored to canonical patterns instead of
      adding scanner exceptions; adding a new pattern updates these
      conventions, tests, and docs together.
- [ ] `ain update`/`ain check`/`ain doctor` pass according to project policy;
      locale additions pass the rollout checklist and human review.

## Supported target coverage

Every registered codegen target has a placement/usage rule in this document:
`go`, `go_runtime`, `namespace_manifest`, `python`, `javascript`,
`typescript`, `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`,
`ruby`, `kotlin`, `swift`, `apple_strings`, `key_map`, `locale_json`,
`locale_json_keyed`, `markdown`, `template`, `vue_runtime`.
