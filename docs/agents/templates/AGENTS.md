# ai18n agent rules (copy to AGENTS.md or CLAUDE.md)

This project uses [ai18n](https://github.com/FachengG/ai18n) to centralize all
user-facing messages and errors across the Go backend and React/Vue frontends.
AI may draft messages and translations, but humans review and approve what
ships; keep every change traceable through the catalog, generated variables,
and exact locations.

## Non-negotiable rules

- **No hardcoded user-facing text.** Buttons, labels, headings, placeholders,
  tooltips, validation messages, API error messages, and notices must come from
  the ai18n catalog. Run `ain scan` to find suspects.
- **Never hand-edit generated or catalog source-of-truth files:**
  `manifest.json`, `locales/*.json`, `messages_gen.go`, generated React/Vue/
  Python/Go/etc. interfaces, or the SQLite location database. Always use the
  `ain` CLI (`add`, `set`, `update`, `generate`, `export`/`import`).
- **Never change the catalog seed, tag prefix, or `locale_codes` casually.**
  Tags are stable identifiers; changing the seed resets every tag and breaks
  references. Keep `manifest.json` `locale_codes` values valid (1–16 ASCII
  letters/digits starting with a letter) so `ain check` stays green.
- **Add messages with translations where possible:**
  `ain add "<primary text>" --translation <locale>="<text>" ...`
  Adding an existing source is idempotent and returns its existing variable.
- **Modify translations** with `ain set <locale> --source "<primary text>" --text "<translation>"`
  or batch edit via `ain export` → edit table → `ain import`.
- **Preserve placeholders and format verbs exactly**: `{name}`, `{count}` and
  `%s`, `%d`, `%v` must keep the same count, order, and spelling in every locale.
- **Use the generated variable** printed by `ain add` (for example
  `i18n.M(i18n.EN_DrFj_repay_shareholder_loan)` in Go, or
  `EN_DrFj_repay_shareholder_loan` in React/Vue). Never call `i18n.M("literal")`.
- **Respect ignore rules:** `ignore` in the project config and directory
  `.ai18nignore`/`ai18nIgnore` files exclude paths from Go source discovery,
  the SQLite index, `ain watch`, and `ain scan` (`scan_ignore` is
  scanner-only). Do not weaken them to hide real user-facing copy.
- **Do not add AI attribution:** no `Co-Authored-By: Claude`, `Generated with
  Claude Code`, or tool/model attribution lines in commits, tags, PRs, release
  notes, code comments, or documentation.
- **Do not add personal contact details** beyond the project's existing
  maintainer contact; never add personal email addresses.

## Required workflow

1. Search/find copy: `ain scan` (triage warnings; `ain scan --strict` treats
   warnings as failures).
2. Add or update messages through the CLI; provide translations for every
   configured locale or fill them next.
3. Wire the generated variable into code.
4. Refresh the catalog and indexes, then validate (use `ain watch` for
   incremental metadata-driven refresh while editing Go files):

   ```bash
   ain update
   ain check
   ain scan --strict
   ```

   `ain update` reuses SQLite location rows when file size and nanosecond
   mtime are unchanged and falls back to SHA-256 for changed files; `ain
   watch` polls those metadata values and triggers the same incremental
   update when they change. `ain locations` returns 1-based `file:line` plus
   0-based `start_byte`/`end_byte` offsets of each `i18n.VarName` selector or
   semantic-key string literal (`variable` is the generated name or
   `key:<semantic-key>`; use `--json` for structured rows) so references can
   be edited in place.

5. If translating in bulk: `ain missing`, `ain export translations.csv`
   (or `.tsv`), edit only locale columns while preserving `tag`/`source`, then
   `ain import translations.csv && ain check`.
6. Report what changed (tags/variables/locales) and any ignored scan warnings
   with reasons (`ai18n-ignore` comments).

For scripts and automation, every subcommand except `completion` accepts
`--json` (JSON on stdout, diagnostics on stderr, never prompts); use
`ain help --json` to discover commands and `ain version --json` for runtime
metadata. Exit codes: `0` success, `1` operation/validation failure, `2` usage
error. `ain check --json` still prints its report on stdout when it exits `1`.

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
- exact warning texts `scan_allowlist`, or warning kinds `scan_ignore_kinds`
  (for example `[go_error_text, go_http_error]` for advisory Go backend errors);
  neither suppresses `raw_i18n_literal` errors

Limitation (same as git): `!` cannot re-include a file beneath an ignored
parent directory because ignored directories are skipped. Never suppress a
genuine user-facing string; add it to the catalog instead.
