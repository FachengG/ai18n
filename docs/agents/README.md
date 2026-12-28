# Using ai18n with AI coding agents

`ai18n` is built for the AI era: agents can add and update copy fast, while
humans still review, trace, and approve what ships. This folder contains drop-in
rules and workflows for **Claude Code**, **Cursor**, and **Codex** (or any agent
that reads a Markdown rule file), plus the scanner/translation loops that keep
agents inside the catalog instead of scattering hardcoded strings.

## The core loop

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
agent edits code
  ├─ needs new copy  -> ain add "Source" --translation xx-YY="..."
  ├─ changes copy    -> ain set <locale> --source "Source" --text "..."
  ├─ finds hardcoded -> ain scan          (errors + warnings, triage with ai18n-ignore)
  └─ finishes        -> ain update && ain check && ain scan --strict
```

`ain check` is the final gate for catalog integrity, locales, generated files,
references, format verbs and `{placeholders}`. `ain scan` is the best-effort
detector for strings that never entered the catalog; `ain update` (or
`ain watch` while editing) incrementally refreshes the SQLite index
(`backend/i18n/locations.sqlite`, reusing rows when size and nanosecond mtime
are unchanged and falling back to SHA-256), and `ain locations` returns the
exact 1-based `file:line` plus 0-based `start_byte`/`end_byte` offsets of each
`i18n.VarName` selector or semantic-key string literal for direct edits. `ain watch` polls scanned Go source
metadata (path, size, nanosecond mtime) and runs the same incremental update
whenever it changes. Project `ignore` patterns and directory `.ai18nignore` /
`ai18nIgnore` files exclude paths from Go source discovery, the SQLite index,
`watch`, and `scan`; scanner-only `scan_ignore` adds more for `scan`.

For automation, every subcommand except `completion` supports `--json` (JSON on
stdout, diagnostics on stderr, `--json` never prompts), `ain help --json`
returns the machine-readable command catalog, `ain version --json` reports the
version/OS/architecture, and exit codes are `0` success, `1`
operation/validation failure, `2` usage error. See
[`../cli.md`](../cli.md#machine-readable-output---json) for report shapes and
examples.

## Templates (copy into your project)

| File | Use it as |
| --- | --- |
| [`templates/AGENTS.md`](templates/AGENTS.md) | `AGENTS.md` (Codex and generic agents) |
| [`templates/AGENTS.md`](templates/AGENTS.md) | `CLAUDE.md` or `.claude/CLAUDE.md` (Claude Code) |
| [`templates/cursor-ai18n.mdc`](templates/cursor-ai18n.mdc) | `.cursor/rules/ai18n.mdc` (Cursor rules, always applied) |

Keep the rule file committed with your project (do not confuse it with this
repository's own gitignored local `CLAUDE.md`/`AGENTS.md`).

## Claude Code guide

1. Copy the rules into your project root. There is no template in the npm
   package; use a repository checkout (or download the file from GitHub):

   ```bash
   # From an ai18n repository checkout (substitute its path):
   cp /path/to/ai18n/docs/agents/templates/AGENTS.md CLAUDE.md

   # Or symlink it from a vendored checkout:
   ln -s /path/to/ai18n/docs/agents/templates/AGENTS.md CLAUDE.md
   ```

   Claude Code loads `CLAUDE.md` automatically for every task; `.claude/CLAUDE.md`
   also works if you keep it under `.claude/`. Keep the copied rule file
   committed with your project (do not confuse it with this repository's own
   gitignored local `CLAUDE.md`/`AGENTS.md`).
2. Optional project slash commands can wrap the same CLI calls, for example
   `.claude/commands/i18n-add.md`:

   ```markdown
   Add a message to the ai18n catalog and regenerate everything.
   Arguments: $ARGUMENTS (source text and optionally `--translation locale=text`).
   Run: `ain add $ARGUMENTS`, then `ain update && ain check`.
   Use the generated variable name in the calling code.
   ```
3. Ask Claude Code to run `ain scan` before finishing UI work, and
   `ain scan --strict` in CI-sensitive tasks. Use `ain locations --source
   "<text>"` to jump to file:line and byte-offset references (after `ain
   update` or `ain watch` has refreshed the SQLite index), and `ain status`
   for a quick catalog summary. While editing Go files, `ain watch` polls
   source metadata and keeps manifest locations, the SQLite index, and
   generated files refreshed incrementally (default `watch_interval`/`30s`,
   allowed `100ms..24h`).
4. Keep the rule "no AI attribution" in the template: commit messages, PRs,
   tags, and docs must not add Claude/Anthropic co-author or generated-by lines.

## Cursor guide

1. Copy [`templates/cursor-ai18n.mdc`](templates/cursor-ai18n.mdc) to
   `.cursor/rules/ai18n.mdc` in your project (Project Rules, `alwaysApply: true`).
   Older Cursor setups can paste the same content into `.cursorrules`.
2. In Cursor Agent mode, prompt for behavior changes explicitly:
   "Add all new user-facing copy through `ain add` with translations for every
   configured locale; do not hardcode strings; run `ain update`, `ain check`,
   and `ain scan --strict` before finishing."
3. Cursor's Agent can read the scan output and `ain locations` rows (with
   byte offsets) directly to fix hardcoded strings and update references, and
   can run `ain watch` to refresh the index incrementally while editing.

## Codex guide

1. Copy [`templates/AGENTS.md`](templates/AGENTS.md) to `AGENTS.md` at your
   repository root. Codex reads `AGENTS.md` automatically for instructions.
2. Give Codex concrete tasks:
   - "Run `ain scan --json`, add each real user-facing warning with
     `ain add` and translations, then `ain update && ain check`."
   - "Translate all missing entries: `ain missing`, `ain export translations.csv`,
     fill the locale columns preserving tags/source/placeholders, then
     `ain import translations.csv && ain check`."
3. Because Codex often works in generated-code loops, remind it that
   `messages_gen.go`, generated React/Vue modules, `manifest.json`, and locale
   JSON are produced by ai18n — never hand-edit them; use the CLI.

## Workflows

- [`workflows/add-message.md`](workflows/add-message.md) — agent adds a message
  and wires it into code correctly.
- [`workflows/scan-hardcoded.md`](workflows/scan-hardcoded.md) — scanner tiers
  (`error` / `warning` / `ignore`), triage rules, and the closed loop.
- [`workflows/batch-translate.md`](workflows/batch-translate.md) — AI translation
  and missing-translation repair through CSV/TSV tables.

## Scanner rules (error / warning / ignore)

`ain scan` classifies findings:

- **error** — definite raw `i18n.M("literal")` calls; reported errors exit `1`
  (`scan_ignore_kinds`/`scan_allowlist` cannot suppress them; ignore markers/path rules still exclude lines/files). Replace
  with a generated `i18n.EN_...` variable.
- **warning** — suspected hardcoded user-facing text: JSX text, user-facing
  attributes (`title`, `placeholder`, `alt`, `aria-label`, ...), `alert`/`confirm`,
  toast/notification messages, Go `errors.New`/`fmt.Errorf`/`http.Error`/gin
  message fields, and Python `raise ...(...)`/`flash`/`jsonify`/`abort`.
  Warnings exit `0` unless `--strict` is passed. Narrow suppression:
  `scan_allowlist` exact warning texts or `scan_ignore_kinds` warning kinds
  (for example `[go_error_text, go_http_error]` on a Go backend); neither
  suppresses `raw_i18n_literal` errors.
- **ignore** — lines containing `ai18n-ignore` (the next line is also ignored),
  files containing `ai18n-ignore-file`, paths matching project config
  `ignore`, layered directory `.ai18nignore`/`ai18nIgnore` files
  (gitignore-like: `*`, `**`, `?`, `[...]`, trailing `/`, trailing `/**`,
  leading `/`, `!` negation; last match wins), and scanner-only `scan_ignore`
  in `.ai18n.json`/`.ai18n.yaml` (directory prefixes, globs, trailing `/**`).
  Ignore files themselves are never scanned; as with git, `!` cannot re-include
  a file beneath an ignored parent directory. Built-in skips: dot dirs,
  `node_modules`, `vendor`, `dist`, `build`, `bin`, `tmp`, `testdata`, `tests`,
  `test`, `__tests__`, `fixtures`, `coverage`, `i18n`, `locales`, `__pycache__`;
  test/generated files are skipped.

Not every string is user-facing (`logger.Info("payment completed")`,
`db.Where("user_id = ?", id)`, `http.MethodPost`); the scanner only matches
known UI/error/message patterns so warnings stay reviewable. When in doubt,
let the AI agent triage the warning and add `ai18n-ignore` with a reason rather
than weakening the rule globally.

## Suggested agent prompt

```text
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
You are working in an ai18n project.
- Never hardcode user-facing text. Find it with `ain scan`.
- Add new copy with `ain add "<primary text>" --translation <locale>="<text>" ...`.
- Keep all locales complete; edit translations with `ain set` or
  `ain export`/`ain import` tables. Never hand-edit manifest.json, locale
  JSON, messages_gen.go, or generated interfaces.
- Preserve format verbs (%s, %d, ...) and {placeholders} exactly.
- Run `ain update && ain check && ain scan --strict` before finishing.
  Use `ain watch` for incremental metadata-driven refresh while editing, and
  `ain locations --json` (byte offsets) to patch references precisely.
- Respect `ignore` in project config and `.ai18nignore`/`ai18nIgnore` files;
  do not weaken them to hide real user-facing copy.
- Do not add AI attribution lines to commits, PRs, tags, or docs.
```
