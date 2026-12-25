# Workflow: AI batch translation and missing-translation repair

1. See what is missing:
   ```bash
   ai18n missing
   ai18n missing --json
   ```
2. Export a complete table:
   ```bash
   ai18n export translations.csv    # or translations.tsv
   ```
3. Give the table to the AI agent with these rules:
   - Keep `tag`, `variable`, and `source` columns unchanged.
   - Translate only the requested locale columns.
   - Preserve `{name}` placeholders and `%s`/`%d`/`%v` format verbs: same count,
     order, and spelling.
   - Do not translate product names, codes, or quoted identifiers.
   - Leave uncertain cells blank (blank cells are skipped on import).
   - Return a complete UTF-8 CSV/TSV with the same header and row count.
4. Import atomically and validate:
   ```bash
   ai18n import translations.csv
   ai18n check
   ```
5. Commit the config, `manifest.json`, all locale files, generated interfaces,
   and the SQLite location index as appropriate. Never hand-edit manifest tags
   or generated files, and never weaken `ignore`/`.ai18nignore`/`ai18nIgnore`
   rules (or scanner-only `scan_ignore`) to hide missing copy.
