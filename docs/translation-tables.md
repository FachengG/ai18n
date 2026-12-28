# Translation tables (CSV / TSV)

A translation table is the easiest way to review many languages at once, fill
missing translations, or let an AI agent repair translations. `ain export`
writes every manifest message as a table; `ain import` validates the whole
table first and applies edits atomically.

See [`cli.md`](cli.md#export-and-import) for the command summary and
[`../README.md`](../README.md) for the quick start.

## Round-trip workflow

```bash
# 1. Export every message and locale
ain export translations.csv

# 2. Edit CSV/TSV in a spreadsheet or with an AI agent, preserving tag and source

# 3. Import edited translations and validate
ain import translations.csv
ain check
```

The default path is the configured `table_output` or `translations.csv`; pass
an explicit path to override. Paths ending in `.tsv` are handled as
tab-separated; all other paths use CSV. UTF-8 with or without BOM is supported.

Example export for a catalog with `en-US`, `fr-FR`, `it-IT`, `ja-JP`, `ko-KR`,
and `zh-CN` (locale columns are sorted by locale name):

```csv
tag,variable,source,en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
DrFj,EN_DrFj_repay_shareholder_loan,Repay Shareholder Loan,Repay Shareholder Loan,Rembourser le prêt de l'actionnaire,Rimborsa il prestito dell'azionista,株主ローンを返済する,주주 대출 상환,偿还股东借款
JF34,EN_JF34_welcome_name,"Welcome, {name}","Welcome, {name}","Bienvenue, {name}","Benvenuto, {name}",ようこそ、{name}さん,"환영합니다, {name}님",欢迎，{name}
JehP,EN_JehP_invoice_overdue,Invoice overdue,Invoice overdue,Facture en retard,Fattura scaduta,請求書の期限が切れています,청구서가 연체되었습니다,发票已逾期
```

## Columns and rules

| Column | Role |
| --- | --- |
| `tag` | Required header column. Identifies the manifest message. Do not change or remove it. |
| `variable` | Informational generated identifier. Ignored on import. `key` is also a reserved/ignored header name. |
| `source` | Canonical primary-language source text. Required on export. If present on import, any non-empty value must exactly match the manifest source. |
| `<locale>` columns | One column per existing locale, named after the locale tag (for example `en-US`, `zh-CN`, `ar`). Sorted alphabetically on export. |

Import rules:

- The header must contain a `tag` column and at least one column matching an
  existing locale file. Duplicate `tag`, `source`, or locale columns fail the
  import.
- Unknown columns (not `tag`, `source`, `variable`, `key`, or an existing
  locale) are ignored and reported as `ignored_columns=...`. To add a locale
  column, create the locale first with `ain new-locale <locale>` (or
  `ain add --translation <locale>=<text>`), then export again.
- `tag` and `source` identify the message; do not change them. Changing a
  message's primary text means adding a new message with `ain add` and
  retiring the old tag; it is not a table edit.
- Every row's tag must exist in the manifest; unknown tags and duplicate tags
  within the file fail the import.
- Blank cells (including whitespace-only cells) are skipped and never erase an
  existing or empty translation. Blank tag rows are skipped.
- A primary-locale cell that differs from the canonical source fails. A
  non-primary translation must pass validation: no `en*` CJK violation, and
  both format verbs (`%s`, `%d`, `%0.2f`, `%v`, ...) and brace placeholders
  (`{name}`, `{count}`, ...) must keep the same count and order as the source
  (`fmt verb count mismatch`/`fmt verb order mismatch` or `placeholder count
  mismatch`/`placeholder order mismatch`). With `placeholder_order: any`,
  brace placeholders require the same names and counts in any order.
- A subset of manifest rows is allowed. Omitted rows and omitted locale columns
  are left untouched, which supports batching.
- Unicode, commas, quotes, and newlines use standard CSV/TSV quoting (for
  example `"Welcome, {name}"`).
- **Atomicity:** the entire file is parsed and validated before any locale
  file is written. On any validation failure, no locale file changes. Only
  cells whose values differ are written.

On success the import prints a summary:

```text
ai18n: imported table translations.csv rows=3 changed=6 locales=en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
```

With ignored columns it appends ` ignored_columns=one,two`. Import failures
name the line, locale, or tag, for example:

```text
line 4: source column does not match canonical source for tag DrFj
line 4: fr-FR tag DrFj: fmt verb count mismatch
line 4: ko-KR tag JF34: placeholder order mismatch (set placeholder_order: any to allow reordering)
line 5: duplicate message tag "JF34"
line 6: unknown message tag "ZZZZ"
```

## Editing example

Starting from a table with blank `it-IT` and `ko-KR` cells, a completed table
looks like this:

```csv
tag,variable,source,en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN
DrFj,EN_DrFj_repay_shareholder_loan,Repay Shareholder Loan,Repay Shareholder Loan,Rembourser le prêt de l'actionnaire,Rimborsa il prestito dell'azionista,株主ローンを返済する,주주 대출 상환,偿还股东借款
JF34,EN_JF34_welcome_name,"Welcome, {name}","Welcome, {name}","Bienvenue, {name}","Benvenuto, {name}","ようこそ、{name}さん","환영합니다, {name}님","欢迎，{name}"
JehP,EN_JehP_invoice_overdue,Invoice overdue,Invoice overdue,Facture en retard,Fattura scaduta,請求書の期限が切れています,청구서가 연체되었습니다,发票已逾期
```

Review the edited file, then import and validate:

```bash
ain import translations.csv
ain check
```

### TSV workflow

Save the table as `.tsv` (tab-separated) when values contain many commas, or
when the spreadsheet exports TSV:

```bash
ain export translations.tsv
ain import translations.tsv
```

`ain export` writes tab separators for `.tsv` paths; `ain import` reads
`.tsv` paths as tab-separated and all others as CSV.

## Direct translation without a table

For a single missing item, `ain set` is faster:

```bash
ain missing
ain set fr-FR --source "Welcome, {name}" --text "Bienvenue, {name}"
ain check
```

`ain add --translation <locale>=<text>` sets translations for a new message,
and `ain set` modifies an existing one. Any locale written with `set` must
already exist (`new-locale` or `add --translation` creates it).

## Reliable prompt for an AI agent

Keep the table contract in the prompt: preserve row identity, touch only the
requested locale columns, and return a complete file.

```text
You are repairing translations in this CSV table.

Rules:
1. Keep the header, tag, variable and source columns unchanged, and keep every
   row in the same order.
2. Translate or correct only the locale columns requested: fr-FR, it-IT, ko-KR
   and zh-CN.
3. Never change the number, order or spelling of format verbs such as %s, %d,
   %0.2f, %v, or brace placeholders such as {name}.
4. Do not translate product names, codes or quoted identifiers.
5. Copy the source meaning accurately and consistently with the other rows.
6. If unsure about a cell, leave it blank; blank cells are skipped on import.
7. Return a complete UTF-8 CSV with the same header and row count, and nothing
   else.
```

Review the agent output before importing, especially format verbs, placeholder
braces, and quoted cells containing commas or newlines. Then:

```bash
ain import translations.csv
ain check
```

## Batching large catalogs

Import accepts any subset of manifest rows, so large catalogs can be split
without special tooling.

1. **Export once.** Run `ain export translations.csv` so every batch shares
   the same header, tags, and source text.
2. **Split by complete rows.** Keep the header on every batch and group related
   rows (for example 50–100 rows per file). Never split a row across files and
   never change `tag` or `source`. Each batch must keep at least one existing
   locale column.
3. **Pick columns per batch.** Include only the locale columns that the agent
   or translator should touch; omitted locale columns are left untouched.
   Column names must match existing locale files exactly, or they are ignored
   and reported as `ignored_columns=...`.
4. **Run the prompt per batch.** Use the same rules and requested locale list
   in each prompt, adapting the requested columns to the batch. For a single
   language, keep that locale column (and `tag`/`source`) in each batch.
5. **Review and merge.** Either concatenate the edited batches under one
   header, or import each batch as its own file. Because blank cells are
   skipped and validation is atomic per file, importing an incomplete batch
   does not erase earlier translations.
6. **Verify.** After importing all batches, run `ain check` and
   `ain missing`. `check` fails on wrong format verbs, `{placeholder}`
   count/order mismatches, `en*` CJK violations, or invalid values; `missing`
   lists any cells the batches left blank.

```bash
ain import translations-part-1.csv
ain import translations-part-2.csv
ain import translations-part-3.csv
ain check
ain missing
```

If one batch fails validation, fix and re-import that batch; earlier valid
batches remain applied. Until `ain check` passes, do not commit the locale
files.

## Related documentation

- [`cli.md`](cli.md) — `export`, `import`, `missing`, `set`, and
  troubleshooting.
- [`codegen.md`](codegen.md) — regenerating interfaces after catalog updates.
- [`integration.md`](integration.md) — daily loop and CI gates.
- [`technical.md`](technical.md#validation-engine) — validation rules.
- [`../README.md`](../README.md) — overview and quick start.
