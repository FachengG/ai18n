# Workflow: scanner -> AI triage -> `ain check`

1. Scan:
   ```bash
   ain scan                 # human summary, exit 0 for warnings, 1 for reported errors
   ain scan --json          # machine-readable ScanReport
   ain scan --strict        # warnings also fail (use in CI/agent gates)
   ```
   Source roots come from `scan_dirs` (default: project root); built-in
   directories (dot dirs, `node_modules`, `vendor`, `dist`, `build`, `bin`,
   `tmp`, `testdata`, `tests`, `test`, `__tests__`, `fixtures`, `coverage`,
   `i18n`, `locales`, ...) and test/generated files are skipped automatically.
   Project config `ignore` and directory `.ai18nignore`/`ai18nIgnore` files
   also prune paths during traversal (shared with Go source discovery, the
   SQLite index, and `watch`); ignore files themselves are never scanned.
2. Triage by severity:
   - **error** (`raw_i18n_literal`): replace `i18n.M("literal")` with a generated
     `i18n.EN_DrFj_repay_shareholder_loan`-style variable (`EN_<UNID>_<slug>`; run `ain add` if missing).
   - **warning** (`jsx_text`, `jsx_attribute`, `js_string_assignment`,
     `js_dialog`, `js_toast_message`, `go_error_text`, `go_http_error`,
     `go_response_message`, `python_error_text`, `python_http_error`,
     `python_response_message`):
     decide whether it is user-facing. If yes, add it to ai18n with translations.
     If no (log line, SQL, technical error, constant), suppress narrowly:
     - same/previous line `// ai18n-ignore` (or `# ai18n-ignore`)
     - file header `ai18n-ignore-file`
     - project config `ignore` patterns or a directory `.ai18nignore` /
       `ai18nIgnore` file (gitignore-like: `*`, `**`, `?`, `[...]`, leading
       `/`, trailing `/`, trailing `/**`, `!` negation; last match wins; later
       directory files override earlier ones)
     - scanner-only `scan_ignore` in `.ai18n.json` / `.ai18n.yaml` (path/glob,
       trailing `/**`), exact warning `scan_allowlist`, or warning-kind
       suppression `scan_ignore_kinds` (for example `[go_error_text,
       go_http_error]` for advisory Go backend error strings; these two options
       cannot suppress errors, while line/file markers and path rules still
       exclude lines/files)

     Limitation (same as git): `!` cannot re-include a file beneath an ignored
     parent directory because ignored directories are skipped.
3. Re-run the loop:
   ```bash
   ain update && ain check && ain scan --strict
   ```
4. The scanner is heuristic and best-effort; `ain check` remains the final
   fail-closed gate for catalog integrity, locations, generated files, format
   verbs, and `{placeholders}`. `ain update` incrementally refreshes the
   SQLite index (matching size and nanosecond mtime reuse stored rows without
   reading content; SHA-256 handles changed files; deleted files are removed,
   honoring `ignore` rules); `ain watch` polls source metadata and refreshes
   it whenever metadata changes; `ain locations` queries it for the latest
   `file:line` and 0-based `start_byte`/`end_byte` offsets of every generated
   message variable or recognized semantic-key string literal.
