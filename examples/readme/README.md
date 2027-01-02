# README i18n example — hands-on tutorial

This example dogfoods ai18n on the repository's own README files. It is a
complete real case: the generated outputs are the actual `README.md` and
`docs/readme/README.*.md` files shipped with the project.

## What is in this folder

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
examples/readme/
  ai18n.yaml                 # 5 locales; template targets write real READMEs
  template.md                # full Markdown/HTML template for ../../README.md
  template.localized.md      # full Markdown/HTML template for docs/readme/*.md
  i18n/
    manifest.json            # 18 glossary terms + 96 README text strings
    locales/all.i18n         # human-editable bundle source (5 languages)
  README.md                  # this tutorial
```

The generated targets are outside the example root on purpose:

| Locale | Template | Output |
| --- | --- | --- |
| `en-US` | `template.md` | `../../README.md` |
| `zh-CN` | `template.localized.md` | `../../docs/readme/README.zh-CN.md` |
| `ja-JP` | `template.localized.md` | `../../docs/readme/README.ja.md` |
| `ko-KR` | `template.localized.md` | `../../docs/readme/README.ko.md` |
| `es-ES` | `template.localized.md` | `../../docs/readme/README.es.md` |

Two templates are used only because relative Markdown links differ between the
repository root (`README.md`) and `docs/readme/`: the root template uses links
such as `docs/design.md` and `examples/vue/README.md`, while the localized
template uses `../design.md` and `../../examples/vue/README.md`. Both templates
contain the complete Markdown/HTML layout: headings, lists, badges, tables,
links, code fences, and inline code.

## Step 1 — Markdown structure lives in the template

`template.md` and `template.localized.md` are real Markdown documents. Code
blocks, command lines, HTML badges, list markers, bold labels, table structure,
and links are written once in the template; only translatable text is replaced:

````markdown
<!-- ain is the abbreviated CLI name for ai18n, for convenient and fast input. -->
## {{term.quick_start}}

```bash
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # {{readme.cmd_update}}
ain locations   # {{readme.cmd_locations}}
```

{{readme.see_guides}} [`docs/TUTORIAL.md`](docs/TUTORIAL.md) · [`docs/cli.md`](docs/cli.md)
````

The bash commands and `#` comment markers live in the template; the comment
text comes from `readme.cmd_*` messages. The same applies to the HTML badge
block, the comparison table, the install links, and the contact links.

## Step 2 — catalog messages are plain text

Translations contain prose only: no Markdown headings, bullets, tables,
code fences, links, or inline backticks. The catalog has two namespaces:

- `namespace: readme` — 96 text strings including the language-switcher labels: headings, paragraphs, list-item
  titles/bodies, table cells, link labels, code-comment text, and similar
  phrases (for example `readme.tagline`, `readme.why_scattered_title`,
  `readme.install_releases_body`, `readme.cmd_update`).
- `namespace: glossary` — 18 reusable terminology entries, e.g.:

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
"term.catalog":
  en-US:
    "catalog"
  zh-CN:
    "目录"
  ja-JP:
    "カタログ"
  ko-KR:
    "카탈로그"
  es-ES:
    "catálogo"
```

A plain-text message can reference glossary terms with `{{term.<name>}}`; the
renderer expands placeholders recursively (`template → message → term`):

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
"readme.feature_traceable_body":
  en-US:
    "stable {{term.deterministic}} tags (DrFj), readable variables ..."
  zh-CN:
    "稳定{{term.deterministic}} tag（DrFj）、可读变量 ..."
```

Change `term.deterministic` once in `all.i18n` and every rendered README phrase
that references `{{term.deterministic}}` updates consistently. Unknown,
incomplete, or cyclic placeholders fail `check`.

## Step 3 — edit and regenerate the real READMEs

Edit `i18n/locales/all.i18n` (human-editable `.i18n` bundle: quoted bare UNID
keys, explicit `  en-US:` markers, indented quoted values, `#` comments) — or
use the CLI:

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
# from repository root
go run ./cmd/ain --root examples/readme set zh-CN --key term.catalog --text "目录"
go run ./cmd/ain --root examples/readme generate
go run ./cmd/ain --root examples/readme check
```

`generate` renders all five outputs through `language: markdown` template
targets (`template` + `locale`). `check` fails closed if any README is stale, a
placeholder is unknown or cyclic, or a locale is incomplete.

## How each layer maps to the tool

1. **Source catalog** — `examples/readme/i18n/locales/all.i18n`; bundle layout,
   locale order `en-US → zh-CN → ja-JP → ko-KR → es-ES`.
2. **Templates** — `template.md` (root English README) and
   `template.localized.md` (all localized copies under `docs/readme/`).
3. **Template targets** — `ai18n.yaml` uses `language: markdown` with
   `template: <file>`, `locale: <locale>`, `output: <actual README path>`.
4. **Generated product** — the repository READMEs themselves (tracked, unlike
   other examples' ignored build/generated artifacts).
5. **CI / local gate** — `make example-check` generates and checks this example
   together with the Vue, React, and Angular full-stack examples; the example
   matrix also runs full README relative-link validation.

The English source strings contain no CJK characters (the validator's
English-source rule); the quick-start sample uses `zh-CN` in a command inside
the template.
