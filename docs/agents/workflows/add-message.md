# Workflow: agent adds and wires a message

1. **Check if it exists**
   ```bash
   ain scan                      # see if a hardcoded string is reported
   ain locations --source "Invoice overdue"   # file:line + byte offsets after update
   ```
2. **Add canonical text + translations** (repeat `--translation` for every
   locale you can fill; unknown ones stay scaffolded until `check` fails):
   ```bash
   ain add "Invoice overdue" \
     --translation zh-CN="发票已逾期" \
     --translation ja-JP="請求書の期限が切れています" \
     --translation fr-FR="Facture en retard"
   ```
   The output prints the tag and variable, e.g. for the third message under the
   default seed `ai18n`:
   `ai18n: added message JehP "Invoice overdue" variable=EN_JehP_invoice_overdue`.
3. **Use the generated variable** instead of a literal:
   - Go: `i18n.M(i18n.EN_JehP_invoice_overdue)` (then translate at the response
     boundary with the shared locale catalog).
   - React/Vue: import `EN_JehP_invoice_overdue` from the generated module and
     pass the tag to `t(tag)`.
4. **Refresh and verify**
   ```bash
   ain update      # locations + incremental SQLite index + generated files + scaffolds
   ain check       # fail-closed validation
   ain scan --strict
   ```
   `ain watch --once` runs the same update once; `ain watch` polls source
   metadata (path, size, nanosecond mtime) and keeps refreshing incrementally
   while you edit Go references. `ain locations --json` returns
   `start_byte`/`end_byte` for direct edits. If a new Go file is not picked up
   by `update`/`locations`, check `ignore` in config and `.ai18nignore`/
   `ai18nIgnore` files in its directory tree.
5. If missing translations remain, follow `batch-translate.md` before finishing.
6. Report the tag, variable name, and files changed. Do not add AI attribution.
