# Workflow: agent adds and wires a message

1. **Check if it exists**
   ```bash
   ai18n scan                      # see if a hardcoded string is reported
   ai18n locations --source "Invoice overdue"   # file:line + byte offsets after update
   ```
2. **Add canonical text + translations** (repeat `--translation` for every
   locale you can fill; unknown ones stay scaffolded until `check` fails):
   ```bash
   ai18n add "Invoice overdue" \
     --translation zh-CN="发票已逾期" \
     --translation ja-JP="請求書の期限が切れています" \
     --translation fr-FR="Facture en retard"
   ```
   The output prints the tag and variable, e.g. for the third message under the
   default seed `ai18n`:
   `ai18n: added message m_JehP "Invoice overdue" variable=M_EN_invoice_overdue__JehP`.
3. **Use the generated variable** instead of a literal:
   - Go: `i18n.M(i18n.M_EN_invoice_overdue__JehP)` (then translate at the response
     boundary with the shared locale catalog).
   - React/Vue: import `m_EN_invoice_overdue__JehP` from the generated module and
     pass the tag to `t(tag)`.
4. **Refresh and verify**
   ```bash
   ai18n update      # locations + incremental SQLite index + generated files + scaffolds
   ai18n check       # fail-closed validation
   ai18n scan --strict
   ```
   `ai18n watch --once` runs the same update once; `ai18n watch` polls source
   metadata (path, size, nanosecond mtime) and keeps refreshing incrementally
   while you edit Go references. `ai18n locations --json` returns
   `start_byte`/`end_byte` for direct edits. If a new Go file is not picked up
   by `update`/`locations`, check `ignore` in config and `.ai18nignore`/
   `ai18nIgnore` files in its directory tree.
5. If missing translations remain, follow `batch-translate.md` before finishing.
6. Report the tag, variable name, and files changed. Do not add AI attribution.
