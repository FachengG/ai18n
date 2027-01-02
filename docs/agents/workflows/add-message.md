# Workflow: agent adds and wires a message

Follow [the i18n conventions](../../conventions.md) and use canonical catalog
calls—never locale branching, string concatenation, or hardcoded copy.

1. **Check if it exists**
   ```bash
   ain scan                      # see if a hardcoded string is reported
   ain locations --source "Thank you"   # file:line + byte offsets after update
   ```
2. **Add canonical text + translations** (repeat `--translation` for every
   locale you can fill; unknown ones stay scaffolded until `check` fails):
   ```bash
   ain add "Thank you" \
     --key common.thank_you --namespace common \
     --translation zh-CN="谢谢" \
     --translation ja-JP="ありがとう" \
     --translation fr-FR="Merci"
   ```
   Always pass an explicit hierarchical dotted `--key` (at least two lowercase
   snake_case segments, e.g. `common.thank_you`; never bare `yes`/`thank_you`).
   `ain add` rejects invalid explicit keys and tag-targeted batch renames by
   default (`--allow-legacy-key` or config `strict_keys: false` is only for
   legacy migration/compatibility); omitting `--key` auto-derives a conforming
   `default.<source_slug>` key. Existing legacy keys stay readable and
   `ain check --json`/`ain doctor` report `nonconforming_key_count`/
   `nonconforming_keys`. Inline JSON batch arguments and `-` stdin work with
   `--batch-file`.
   The output prints the tag and variable, e.g. for the third message under the
   default seed `ai18n`:
   `ai18n: added message JehP "Thank you" variable=EN_JehP_common_thank_you`.
3. **Use the generated variable** instead of a literal:
   - Go: with `go_output` `MessageKey` variables,
     `i18n.Translate(locale, i18n.M(i18n.EN_JehP_thank_you))`; with the generic
     `go` target (`const` strings), pass `i18n.EN_JehP_thank_you` directly to
     `i18n.Translate(locale, …)`.
   - React/Vue: import `EN_JehP_thank_you` from the generated module and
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
