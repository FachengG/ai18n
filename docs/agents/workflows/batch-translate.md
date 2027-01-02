# Workflow: AI batch translation and missing-translation repair

Follow [the i18n conventions](../../conventions.md) (one catalog, full-sentence
messages, placeholders/plurals, no parallel native catalogs).

1. See what is missing:
   ```bash
   ain missing
   ain missing --json
   ```
2. Export a complete table:
   ```bash
   ain export translations.csv    # or translations.tsv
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
   ain import translations.csv
   ain check
   ```
5. Commit the config, `manifest.json`, all locale files, and generated
   interfaces. The SQLite location index is regenerable local cache data; do
   not commit it (run `ain update` to rebuild it). Never hand-edit manifest
   tags or generated files, and never weaken
   `ignore`/`.ai18nignore`/`ai18nIgnore` rules (or scanner-only `scan_ignore`)
   to hide missing copy.
