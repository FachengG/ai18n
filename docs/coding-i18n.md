# i18n coding guide (practical quick reference)

From the CLI, `ain agent-read coding-i18n` prints this guide offline; per-stack
standards are available as `ain agent-read python-standard`, `js-standard`,
`go-standard`, `vue-standard`, `react-standard`, etc. (`--list --json` for the
catalog).

This is the day-to-day coding companion to the normative
[`conventions.md`](conventions.md). Use it in code review, onboarding, and AI
agent prompts: write new UI text through the catalog from the start instead of
patching hardcoded strings later.

## 1. The three non-negotiables

1. **One catalog owns copy.** Add user-visible text with `ain add "..."
   --key <domain>.<purpose>` (plus `--scope`, `--description`, translations as
   available; every key must be a dotted hierarchical path, never bare `yes`),
   regenerate with `ain update`, and commit generated outputs according to
   project policy.
2. **Code references keys/constants at render time.** Call `t(...)` /
   `i18n.t(...)` / `I18n.t(...)` / `translate(...)` in the live locale where the
   text is rendered; never capture translated strings at module scope.
3. **No parallel i18n source.** Do not keep a second gettext/vue-i18n/i18next/
   `.strings`/`.resx` translation table, and do not choose between hardcoded
   language branches/maps (`lang === 'zh' ? '中文' : 'English'`).

## 2. Naming and message writing

### Semantic keys (mandatory hierarchical dotted paths)

Every catalog key MUST be a dotted hierarchical path with at least two
non-empty segments: `<domain>.<purpose>` (prefer
`<domain>.<feature>.<purpose>[.variant]`). Lowercase ASCII snake_case segments
(`[a-z][a-z0-9_]*`) are required for new keys. A bare/single-segment key is
never allowed—not even for one-word labels. Longer keys are fine; messy flat
keys are not.

```text
Good:  default_language.yes      nav.home
       common.cancel             inventory.status.out_of_stock
       dialog.confirm.delete     errors.network.timeout
Avoid: yes                        ok
       save                      title
       en_text_1                 label3
       components.dateInput.month  (legacy mixed-case segment)
```

- Prefer an explicit dotted `--key` for `ain add` (legacy nested JSON catalogs
  use `ain migrate`, which derives dotted keys from their JSON paths). Omitting `--key`
  remains convenient: the CLI auto-derives a conforming
  `default.<source_slug>` key (for example `default.no_key`) while preserving
  the source-slug variable name; the `default.` namespace is reserved for
  auto-derived keys and explicit `default.*` keys are rejected in strict mode.
  Explicit invalid keys and tag-targeted renames are
  rejected by default with an actionable error in the CLI; use
  `--allow-legacy-key` only for migration/compatibility (or `strict_keys: false`
  in config). Go embedders using `ai18n.New` default to legacy-compatible
  `StrictKeys=false`; set `m.StrictKeys=true` or config `strict_keys: true`, and
  use `AddOptions.AllowLegacyKey` for per-call migration.
- One-word UI labels still belong to a domain: `yes` -> `default_language.yes`
  or `common.yes`; `save` -> `common.save` or `dialog.confirm.save`;
  `title` -> `page.title` or `dialog.title`.
- Existing legacy keys remain readable (validation never fails a catalog just
  because of legacy key style); `ain check --json`/`ain doctor --json` always
  report `nonconforming_key_count`/`nonconforming_keys` (0/`[]` when clean;
  read-only diagnostics validate grammar only and do not reclassify existing
  grammar-valid `default.*` keys after `edit-source`/`key_max_length`, so
  explicit legacy `default.*` keys allowed with `--allow-legacy-key` should be
  migrated manually), and `ain doctor` warns with examples. Keep keys stable when source copy is edited (`ain edit-source`),
  not renamed; never change tags. Migrate legacy bare/mixed/glued-trailing-numeric
  keys (including explicit legacy `default.*` keys allowed with
  `--allow-legacy-key`, whose variable names omit the `default.` prefix; these
  are not auto-flagged by read-only diagnostics) when you touch them with a tag-targeted batch metadata update that
  preserves tag, slot, translations, and source:
  `ain add --batch-file moves.json --no-generate` (inline JSON arguments and
  stdin `-` are also accepted) where the item is
  `{"tag":"DrFj","key":"common.hello"}`, then update generated references from
  the `--json` report's new variable names.
- Add `--context`/`--description` when context distinguishes messages;
  namespace by feature/area and reuse `common.*` only for truly universal labels
  (`common.cancel`, `common.retry`, `common.yes`).

### Source copy

- Write complete user-facing sentences with natural punctuation and sentence
  case; do not store sentence fragments that code glues together.
- Use named placeholders `{name}`, `{count}`, `{date}` with matching names in
  every locale; keep formatting/units outside strings via Intl/CLDR or platform
  formatters.
- Plural/select/gender variants are separate catalog messages selected by CLDR
  rules (`Intl.PluralRules`, etc.); never concatenate translated fragments or
  inject language grammar into code.
- Errors should say what happened and ideally what the user can do next. Keep
  internal error codes/diagnostics out of catalog copy unless they are shown to
  users.
- Do not put raw HTML, CSS classes, URLs, or file paths into catalog messages
  unless the target explicitly renders markup; keep technical labels/brand
  names in `scan_allowlist` only as documented exceptions.

## 3. Canonical call sites by stack

| Stack | Preferred call/render | Placement |
| --- | --- | --- |
| Go | Default `go_output` (`MessageKey` constants + runtime glue): `i18n.Translate(locale, i18n.M(i18n.EN_…))`; generic `go` target with `go_output: none` (plain string constants): `i18n.Translate(locale, i18n.EN_…)`; render at the response boundary | Catalog + generated Go files under `backend/i18n/`; handlers under `backend/...` |
| JavaScript/TypeScript | `translate(locale, EN_…, params)` / `translateKey(locale, "semantic.key", params)` | Generated message constants in `src/i18n/` (runtime/loader is an app-provided shared module, not generated); keys reused at response boundary |
| React / Next.js / Remix | `const { t } = useI18n()`; `{t(EN_…)}` / `title={t(EN_…, { name })}` | Generated messages under `frontend/src/i18n/`; call inside render/`computed`/handler |
| Vue 3 / Nuxt / Vite | `{{ t(EN_…) }}`, `:title="t(EN_…)"`, or generated `I18nT` with `keypath="…"` | Generated messages/runtime under `frontend/src/i18n/`; call inside template/render |
| Angular | `i18n.t(Tag)` in template/service with injected `I18nService` | Generated constants/service under `frontend/src/i18n/` |
| Python | `translate(locale, messages.EN_…)`; `flash(...)`/`jsonify(...)` at response boundary | Generated module + shared loader under backend package |
| Swift / macOS | `Text(I18n.t(Messages.EN_…))`, `I18n.t(..., ["name": name])`; `LocalizedError` returns `I18n.t(...)` | Generated `I18n.swift`; keep AppKit/SwiftUI updates on locale change |

**Do not:**

```ts
// Bad: captured once at module load (never updates on locale switch)
const label = t(EN_JehP_save);

// Bad: language branch in code / template
lang === 'zh' ? '保存' : 'Save';
const labels = { zh: '保存', en: 'Save' }[lang];

// Bad: translated fragments concatenated into a sentence
t('common.transfer') + ' ' + t('common.success');
```

**Do instead:**

```ts
// Render-time call
const label = () => t(EN_JehP_save);
// Full sentence in catalog with placeholder
t(EN_JehP_transfer_success, { item: itemName });
```

## 4. Dynamic keys: stay bounded

Prefer generated constants or exact semantic-key literals. When a key must be
built at runtime, use only the bounded shapes documented in
`conventions.md`:

```ts
t(`inventory.status.${status}`)              // template literal prefix
t("sync.lifecycle." + state)                 // simple + concatenation
t(("views." + section) + ".title")           // parenthesized bounded groups
```

- Narrow keys with inline literal unions or unannotated `const` literal /
  literal-only ternary initializers (`const period = "week"`, `const period =
  flag ? "week" : "month"`, multiple declarators, static template literals,
  escaped string literals), escaped static template segments (`\xHH`,
  `\uHHHH`, `\u{...}`, line continuations), and scoped `v-for`/slot locals;
  avoid dynamic keys with opaque parameters.
- Keep interpolation expressions simple (`period`, not `resolvePeriod(row)`).
  If a helper builds keys from runtime prefixes, refactor it to bounded inline
  templates or an explicit key map; ai18n treats opaque helper keys as
  unprotected.
- Prefer `const` over `let`/`var` for key segments; `let`/`var` initializers,
  non-literal annotations, generic `defineProps`/`ref` values, and mixed
  ternaries fall back to full wildcard protection (safe from prune but may keep
  dead keys).
- Vue template prose, HTML comments, static text/attributes inside
  `pre`/`code` samples, and `v-pre` are not executable key usage; put real
  calls in mustaches, bound attributes, or scripts. Executable mustache/bound
  expressions inside `pre`/`code` still count as usage (copy findings there
  are skipped as samples). `v-for`/slot locals shadow setup bindings only
  inside their element subtree, and destructuring defaults evaluate in the
  outer scope. Use `keypath="..."` (or `:keypath`) on `I18nT` for static keys.
- Verify before pruning with `ain check --json` and
  `ain remove --prune-unused --dry-run --json`.

### Technical labels and allowlist examples

Technical non-copy text (units, formula notation, version tags, provider
acronyms shown as technical labels) is not catalog copy. Prefer filtering by
the built-in technical classifier; when a project-specific label is flagged,
add a narrow, documented `scan_allowlist` entry rather than weakening the
scanner. Recommended allowlist examples for plot/formula/version notation:

```yaml
scan_allowlist:
  - "X[i] / Y[i]"   # plot-axis formula notation, not prose
  - "X[i] / bins"   # technical axis label
  - "v1"            # version token
```

For localizable version labels, keeping structured copy in the catalog (for
example `release.version_label` with a `{version}` placeholder) is preferred
over allowlisting a version string.

## 5. Components, state, and reactivity

- Pass `t`/key constants explicitly to helpers or accept a `MessageKey`/key
  string and translate at render; do not store translated strings in global
  stores, class fields, or caches keyed only by text.
- Make locale state reactive at the app boundary (`provideI18n` /
  `createReactiveI18n` / provider/context / injected service). When locale
  changes, recompute labels through `t(...)`; for AppKit explicitly refresh
  window/menu/control titles.
- SSR/SSG: resolve locale server-side from route/cookie/header and pass the
  same locale + catalogs through hydration; avoid locale-dependent rendering
  before hydration mismatch is resolved.
- Dynamic component props/attributes: use copy-like props (`label`, `title`,
  `placeholder`, `aria-label`, `text`, ...) with `t(...)`; technical attributes
  (`id`, `class`, `key`, `style`, `href`, `src`, and `data-key`/`data-id`-style
  non-copy keys) are not copy; note copy-like suffixes such as `data-title` or
  `data-label` are still scanned.
- Errors/validation: map error codes to catalog keys at the boundary; pass
  parameters through `t(..., { params })` rather than embedding values in
  source strings.

## 6. Vue / React / Angular specifics

- **Vue:** avoid `v-html` for localized copy; keep `<pre>`/`<code>` technical
  for copy (executable mustache/bound expressions inside them still count as
  key usage); interpolation-only template wrappers such as
  `` `${cond ? 'Yes' : 'No'}` `` report their nested literal-only ternary
  branches; `v-for`/slot locals shadow setup bindings only inside their element
  subtree and destructuring defaults evaluate in the outer scope;
  use `v-pre` only for literal examples, never to hide real UI copy. Prefer
  `t(...)` in templates or `computed`; do not freeze `t()` at module scope.
  Static `I18nT keypath="..."` counts as metadata usage; bound `:keypath` counts
  as an expression.
- **React:** call `t` inside render/hooks; keys for lists from stable ids, not
  translated strings. `title`/`aria-label`/`placeholder` should be `t(...)`.
  Avoid interpolation fragments inside JSX text (`{t('...')} {name}`); put the
  full pattern in the catalog.
- **Angular:** keep template text/attributes through `i18n.t(Tag)`;
  configure `I18nService` on locale change; avoid locale branches in pipes or
  components; keep generated constants in component fields only as tags (not
  translated text).
- **Strings with rich text:** use separate catalog messages with placeholders
  and render structure (elements/components) around them; do not embed HTML
  tags in copy unless the product explicitly requires raw HTML.

## 7. Tests and CI

- Test both a non-source locale and a fallback path via catalog keys; assert
  reactive updates after locale switch rather than only initial text.
- Avoid test-only catalog keys from being the sole reference; frontend
  `*.test.*`/`*.spec.*` files are skipped for usage scanning. Reference keys
  from production code or select them with target `message_keys` /
  `message_keys_file`.
- CI gates: `ain check`, `ain scan --strict` (where configured), generated
  freshness, and placeholder validation. Keep allowlists/ignore markers
  narrow, documented, and reviewed; refactor first rather than adding an
  allowlist entry.
- Before `ain remove --prune-unused`, inspect `unused_keys` and run
  `ain remove --prune-unused --dry-run --json`; preserve resource-only entries
  with `usage: resource` or an `apple_strings`/resource target.

## 8. Project vocabulary extensions (when built-ins do not fit)

Project-specific technical tokens or component prop names belong in config,
not core patches:

```json
{
  "scan_mixed_units_add": ["rep", "pace"],
  "scan_mixed_units_remove": ["min"],
  "scan_copy_attributes_add": [":value", "summary"],
  "scan_copy_attributes_remove": ["text"],
  "frontend_key_callers_add": ["translateKey", "i18n.translate"]
}
```

- `scan_mixed_units_add`/`remove`: letter tokens for mixed-text unit/technical
  fragment filtering (lowercased on use; remove wins over add).
- `scan_copy_attributes_add`/`remove`: copy-like bound/static attribute names
  for Vue/JSX copy findings; bare names (optional `:`/`v-bind:` prefix;
  `v-text`/`v-html` map to built-in name `text`; hyphenated prefixes match by
  suffix like `data-summary`). By default technical names
  (`id`, `class`, `key`, `style`, ...) are not copy-like; explicitly adding one
  opts it in, so use with care.
- `frontend_key_callers_add`: exact static key callee names/dotted paths for
  custom `t` wrappers; bare names also match dotted receivers (for example
  `translateKey` also matches `foo.translateKey`); no regexes.
- These extensions are vocabulary only. They do not permit unbounded dynamic
  key helpers, language branches, or parallel catalogs; refactor exotic shapes
  to the canonical bounded patterns in `conventions.md`.

## 9. Pull-request checklist

- [ ] Copy is in the catalog (source + translations); no raw literals in
      render/response/error paths.
- [ ] Every key is a dotted hierarchical path with at least two segments
      (for example `default_language.yes`; never bare `yes`/`save`), lowercase
      snake_case segments for new keys; keys are stable and tags unchanged;
      placeholders match every locale; plural
      variants are separate messages.
- [ ] No locale branches/maps/fragments/concatenation or module-scope frozen
      `t()` results; locale changes reactively update copy.
- [ ] Dynamic keys use bounded template/+ shapes or explicit metadata/key lists;
      `ain remove --prune-unused --dry-run` reviewed.
- [ ] Framework placement rules (above / `conventions.md`) followed; no
      parallel native i18n source; `v-pre`/`pre`/`code` not hiding copy.
- [ ] `ain update`/`ain check`/`ain scan --strict` (where used) pass; exceptions
      are documented and reviewed.
