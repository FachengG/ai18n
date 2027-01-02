# JS/TS/Vue language-scanner corpus

This directory is a hand-written, synthetic test corpus for the JavaScript /
TypeScript / Vue language-switching scanner rules:

- `js_language_ternary` — hardcoded copy in either branch of a
  language-conditioned ternary.
- `js_language_map` — hardcoded copy in locale-keyed maps/objects or in object
  literals inside a language-conditioned branch.
- `js_language_branch` — hardcoded copy in language-conditioned `if`/`switch`
  branches and logical `&&`/`||` fallbacks.

It is intended as an equivalence baseline for the scanner engine: each fixture
is scanned as ordinary JS/TS/Vue source, and the findings on every line are
compared to the inline expectations described below.

## Marker format

Expected findings are declared inline on the same source line as the finding:

- In `.js` / `.ts` files and in Vue `<script>` blocks, use a trailing JS
  comment:
  `// want: js_language_ternary`
- In `.vue` `<template>` / HTML lines, use a trailing HTML comment:
  `<!-- want: js_language_ternary -->`
- Multiple findings of the same kind on one line repeat the kind
  comma-separated, in any order:
  `// want: js_language_ternary, js_language_ternary`
  `// want: js_language_branch, js_language_branch, js_language_branch`

Rules for runners and authors:

- A finding's marker must be on the same line as the finding.
- Keep each tested expression on a single line; do not put markers inside a
  multi-line expression.
- Lines with no marker must produce **zero** findings.
- Exact finding text, messages, and suggestions are not encoded here; the
  corpus asserts the per-line multiset of finding kinds.
- Markers are comments only. They do not count as findings or change the
  expected source behavior.

## Layout

One topic per file, small and self-contained. Fixtures are plain snippets with
no imports or project scaffolding; undefined helpers such as `t(...)`,
`foo(...)`, `getField()`, and `isReady` are intentional placeholder stubs.

| Area | Files |
| --- | --- |
| Ternary conditions | `ternary-equality.js`, `ternary-methods.js`, `ternary-subjects.js`, `ternary-derived-vars.js`, `ternary-regex.js`, `ternary-negatives.js` |
| Locale containers | `ternary-array-index.js`, `ternary-array-callbacks.js`, `ternary-array-typed.ts`, `ternary-array-vars.js`, `ternary-object-existence.js`, `ternary-map-set-has.js` |
| Locale maps | `map-object-literal.js`, `map-from-entries.js`, `map-new-map.js`, `map-computed.js`, `map-typed.ts`, `map-technical.js`, `map-negatives.js`, `map-branch.js` |
| Imperative branches | `branch-if-else.js`, `branch-assignment.js`, `branch-switch.js`, `branch-logical.js`, `branch-negatives.js` |
| Templates | `templates.js` |
| Vue SFC | `vue-ternary.vue`, `vue-branch.vue` |
| Follow-up #15 | `followup15-map-assign.js`, `followup15-nested-ternary.js`, `followup15-or-subject.js`, `followup15-escapes.js`, `followup15-selfclose.vue`, `followup15-styleself.vue` |

Positive cases carry markers; negative cases are marker-free lines in the same
files or in the dedicated `*-negatives.js` files.

## Provenance

All fixtures are synthetic snippets written for this corpus. Several patterns
are adapted from real-world project v1.2 follow-up feedback notes
(`followup8` through `followup14`) and the scanner rules reference in
`docs/technical.md`. They are not copied from any real application and contain
no project-specific data.

## Scope

These fixtures cover only the JS/TS/Vue language-scanner family
(`js_language_ternary`, `js_language_map`, `js_language_branch`). Other
scanner rules (JSX text/attribute, alerts/toasts, Go, Swift, Python, etc.) are
not exercised here. Behavior notes:

- Derived/aliased language variables, parameter-based language detection,
  normalized/optional method chains, regex tests, variable-held locale arrays
  and maps, `Object.fromEntries`, `new Map(...)`, computed keys, template
  interpolation guidance, and Vue template/bound-attribute expressions are
  included.
- Technical-only maps/values (HTTP methods, locale codes, timezones, currency
  codes, direction tokens, CSS classes, code-like strings) and non-locale
  containers are negative cases.
- Uppercase UI copy (`OK`, `CANCEL`) and slash copy (`Yes/No`, `N/A`) remain
  positive map values.
