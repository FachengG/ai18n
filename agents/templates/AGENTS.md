# ai18n agent rules (copy to AGENTS.md or CLAUDE.md)

This project uses [ai18n](https://github.com/FachengG/ai18n) to centralize all
user-facing messages and errors across the Go backend and React/Vue frontends.
AI may draft messages and translations, but humans review and approve what
ships; keep every change traceable through the catalog, generated variables,
and exact locations.

## Non-negotiable rules

- **No hardcoded user-facing text.** Buttons, labels, headings, placeholders,
  tooltips, validation messages, API error messages, and notices must come from
  the ai18n catalog. Run `ai18n scan` to find suspects.
- **Never hand-edit generated or catalog source-of-truth files:**
  `manifest.json`, `locales/*.json`, `messages_gen.go`, generated React/Vue/
  Python/Go/etc. interfaces, or the SQLite location database. Always use the
  `ai18n` CLI (`add`, `set`, `update`, `generate`, `export`/`import`).
- **Never change the catalog seed, tag prefix, or `locale_codes` casually.**
  Tags are stable identifiers; changing the seed resets every tag and breaks
  references. Keep `manifest.json` `locale_codes` values valid (1–16 ASCII
  letters/digits starting with a letter) so `ai18n check` stays green.
- **Add messages with translations where possible:**
  `ai18n add "<primary text>" --translation <locale>="<text>" ...`
  Adding an existing source is idempotent and returns its existing variable.
- **Modify translations** with `ai18n set <locale> --source "<primary text>" --text "<translation>"`
  or batch edit via `ai18n export` → edit table → `ai18n import`.
- **Preserve placeholders and format verbs exactly**: `{name}`, `{count}` and
  `%s`, `%d`, `%v` must keep the same count, order, and spelling in every locale.
- **Use the generated variable** printed by `ai18n add` (for example
  `i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)` in Go, or
  `m_EN_repay_shareholder_loan__DrFj` in React/Vue). Never call `i18n.M("literal")`.
- **Respect ignore rules:** `ignore` in the project config and directory
  `.ai18nignore`/`ai18nIgnore` files exclude paths from Go source discovery,
  the SQLite index, `ai18n watch`, and `ai18n scan` (`scan_ignore` is
  scanner-only). Do not weaken them to hide real user-facing copy.
- **Do not add AI attribution:** no `Co-Authored-By: Claude`, `Generated with
  Claude Code`, or tool/model attribution lines in commits, tags, PRs, release
  notes, code comments, or documentation.
- **Do not add personal contact details** beyond the project's existing
  maintainer contact; never add personal email addresses.

## Required workflow

1. Search/find copy: `ai18n scan` (triage warnings; `ai18n scan --strict` treats
   warnings as failures).
2. Add or update messages through the CLI; provide translations for every
   configured locale or fill them next.
3. Wire the generated variable into code.
4. Refresh the catalog and indexes, then validate (use `ai18n watch` for
   incremental metadata-driven refresh while editing Go files):

   ```bash
   ai18n update
   ai18n check
   ai18n scan --strict
   ```

   `ai18n update` reuses SQLite location rows when file size and nanosecond
   mtime are unchanged and falls back to SHA-256 for changed files; `ai18n
   watch` polls those metadata values and triggers the same incremental
   update when they change. `ai18n locations` returns 1-based `file:line` plus
   0-based `start_byte`/`end_byte` offsets of each `i18n.VarName` selector
   (use `--json` for structured rows) so references can be edited in place.

5. If translating in bulk: `ai18n missing`, `ai18n export translations.csv`
   (or `.tsv`), edit only locale columns while preserving `tag`/`source`, then
   `ai18n import translations.csv && ai18n check`.
6. Report what changed (tags/variables/locales) and any ignored scan warnings
   with reasons (`ai18n-ignore` comments).

## Ignoring false positives and unrelated paths

Only suppress real non-UI strings (logs, SQL, constants, technical IDs) with:

- same-line or preceding-line comment: `// ai18n-ignore` (or `# ai18n-ignore`)
- file-level: `ai18n-ignore-file` in the first 2 KB
- project config `ignore` patterns (gitignore-like; shared by Go source
  discovery, the SQLite index, `watch`, and `scan`)
- directory `.ai18nignore` or `ai18nIgnore` files: one pattern per line,
  relative to the containing directory; blank lines and `#` comments ignored;
  nested files layer root → deeper and later matches win; `*`, `**`, `?`,
  `[...]`, leading `/`, trailing `/`, trailing `/**`, and `!` negation are
  supported; ignore files themselves are never scanned
- scanner-only `scan_ignore` patterns in `.ai18n.json`/`.ai18n.yaml` for
  additional directories/globs

Limitation (same as git): `!` cannot re-include a file beneath an ignored
parent directory because ignored directories are skipped. Never suppress a
genuine user-facing string; add it to the catalog instead.
