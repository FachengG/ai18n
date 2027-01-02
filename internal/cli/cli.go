// Package cli implements the shared command-line interface used by the
// primary cmd/ain binary and the deprecated cmd/ai18n compatibility wrapper.
// The CLI self-identifies as ai18n in help, usage, version, and error output
// even though the installed command name is ain.
package cli

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/FachengG/ai18n"
)

// Version is the CLI version passed by the command wrapper (injected there
// with -ldflags "-X main.Version=$(git describe --tags --always)"). When built
// by `go install module@version` without ldflags, effectiveVersion falls back
// to the module version embedded by the Go toolchain.
var Version = "dev"

// effectiveVersion returns the injected Version, or the Go module version for
// `go install ...@version` builds, or "dev" for local source builds.
func effectiveVersion() string {
	if Version != "" && Version != "dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	if Version == "" {
		return "dev"
	}
	return Version
}

// Main runs the CLI with the given wrapper-injected version and exits.
func Main(version string) {
	if version != "" {
		Version = version
	}
	os.Exit(run(os.Args[1:], isTerminal(os.Stdin), os.Stdin, os.Stdout, os.Stderr))
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}

const globalFlagsHelp = "\nGlobal flags:\n" +
	"  --root <dir>       Project root directory (default \".\")\n" +
	"  --config <path>    Project config file (YAML or JSON; auto-detected in <root>: " +
	".ai18n.yaml, .ai18n.yml, ai18n.yaml, ai18n.yml, .ai18n.json, ai18n.json)\n" +
	"  -h, --help         Show help for this command\n"

func rootHelpText() string {
	var b strings.Builder
	b.WriteString(`ai18n manages a tagged message catalog, locale files, translation tables
and generated multi-language interfaces.

Usage:
  ai18n <command> [flags] [args]

Commands:
  init         Create .ai18n.json, manifest and primary locale file
  new-locale   Create an empty locale file scaffolded with every manifest tag
  add          Add a canonical source message and print its generated variable
  set          Set a translation for a canonical source message
  search       Search messages by tag/UNID, key, source, or translation text
  update       Refresh usage locations, locale scaffolds and generated files
  check        Validate the catalog, generated files and translations
  generate     Generate the Go MessageKey file and configured codegen targets
  missing      List untranslated messages (locale<TAB>tag<TAB>source)
  scan         Scan sources for raw i18n calls and suspected hardcoded copy
  locations    Query the SQLite variable-location index maintained by update
  watch        Watch source files and incrementally refresh locations/generated files
  status       Summarize the catalog, locales, missing translations and check result
  doctor       Diagnose catalog health, seed/tag integrity, index and generated files
  migrate      Import a legacy nested JSON key -> text catalog with semantic keys
  convert      Convert locale source format/layout and/or migrate legacy tag prefixes
  set-source-locale  Promote an existing locale to the canonical source locale
  remove       Remove a message by tag or key (compacts slots and reports tag changes)
  edit-source  Update a message's canonical source while preserving its tag and key
  merge        Merge another catalog with the same seed, preserving tags where possible
  export       Export a complete CSV/TSV translation table
  import       Import a CSV/TSV translation table
  agent-read   Print embedded offline i18n standards/reference docs for agents (alias: agent_read)
  completion   Print shell completion for bash, zsh, fish or powershell
  version      Print the version
  help         Show help (optionally for one command)
`)
	b.WriteString(globalFlagsHelp)
	b.WriteString("  --version          Print the version and exit (root flag before the command)\n")
	b.WriteString("\nThe installed command is ain; ai18n is the program name shown in help, usage, version, and error messages.\n")
	b.WriteString("\nExamples:\n")
	for _, example := range rootHelpExamples() {
		b.WriteString("  " + example + "\n")
	}
	b.WriteString("\nRun \"ain help <command>\" for command details. Use \"ain help --json\" for\nmachine-readable command metadata.\n")
	return b.String()
}

func printShortUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "usage: ai18n <command> [flags] [args]")
	_, _ = fmt.Fprintln(w, "commands: init, new-locale, add, set, search, update, check, generate, missing, scan, locations, watch, status, doctor, migrate, convert, set-source-locale, remove, edit-source, merge, export, import, agent-read, completion, version, help")
}

func commandHelp(name string) (string, bool) {
	switch name {
	case "init":
		return `Usage: ai18n init --source-locale <locale> [flags]

Create .ai18n.json, the manifest file and the primary locale file.
Relative paths are stored relative to the project root.

Flags:
  --source-locale <locale>  Primary locale (required, for example en-US, zh-CN, ja-JP, fr-FR)
  --seed <seed>             Custom catalog seed as a plain string (default: built-in stable seed "ai18n"; handyid Basic mode, 4..12-char tags)
  --random-seed             Generate a random plain seed string instead of the default
  --manifest <path>         Manifest path (default backend/i18n/manifest.json)
  --locales <dir>           Locales directory (default backend/i18n/locales)
  --go-output <path>        Generated Go output (default backend/i18n/messages_gen.go; "none" or "-" disables)
  --go-output-scope <scope> Optional strict go_output filter: frontend, backend, or shared
  --go-output-namespace <l> Optional comma-separated go_output namespace filter/globs
  --locations-db <path>     SQLite variable-location index path (default locations.sqlite next to the manifest, i.e. backend/i18n/locations.sqlite)
  --watch-interval <dur>    Default watch polling interval (default 30s; allowed 100ms..24h)
  --locale-format <fmt>     Locale source format: json (legacy default) or i18n (.i18n files)
  --locale-layout <layout>  i18n layout: bundle (default all.i18n) or split (<locale>.i18n)
  --locale-order <a,b,...>  Stable output order of non-primary locales (primary is always first)
  --metadata-comments <m>   .i18n metadata comments: off, compact (default), duplicates (alias for compact), or all
  --json                    Print the init report and seed metadata as JSON

The resolved catalog seed is stored in both manifest.json and the config seed
field and controls every generated tag.
The built-in default seed "ai18n" is stable and is appropriate for most
projects. Customize it only at init when you intentionally need a separate tag
namespace (for example for multiple projects sharing catalogs or custom seed
conventions). WARNING: changing or losing the seed later resets all tags —
existing manifest entries, locale keys, generated constants and code
references stop matching. Only change it deliberately with a full migration.

Examples:
  ain init --source-locale en-US --locale-format i18n --locale-layout bundle
  ain init --source-locale en-US --json
` + globalFlagsHelp, true
	case "new-locale":
		return `Usage: ai18n new-locale <locale> [flags]

Create an empty locale file scaffolded with every manifest tag.
Any BCP-47-style locale tag is accepted (for example ja-JP, fr-FR, zh-CN).

Flags:
  --json  Print the created locale path/format as JSON

Examples:
  ain new-locale ja-JP
  ain new-locale ja-JP --json
` + globalFlagsHelp, true
	case "add":
		return `Usage: ai18n add [source] [flags]
       ai18n add --file <path> [flags]
       ai18n add --stdin [flags]
       ai18n add --interactive [flags]

Add a canonical source message and print its generated tag and variable.
Adding an existing message is idempotent and prints the existing tag.
Source text is preserved exactly, including leading/trailing whitespace.
Use --key for a stable semantic identifier and --context to disambiguate
identical source text with different translations or tone. The ai18n
conventions require every new copy key to be a hierarchical dotted path with
at least two lowercase snake_case segments (for example default_language.yes
or common.save_changes); bare keys like yes/save are forbidden. CLI adds enforce
this by default: invalid explicit --key values and tag-targeted batch renames
are rejected unless --allow-legacy-key is passed (or strict_keys: false is set
in config), while omitting --key auto-derives a conforming dotted
default.<source_slug> key and keeps the source-slug variable name. Existing
legacy keys stay readable. A source argument of "-" reads the source message
from standard input.

Flags:
  --translation <locale>=<text>  Set a translation for any locale (repeatable, for example ja-JP=...)
  --file <path>                  Read the source message from a UTF-8 file
  --stdin                        Read the source message from standard input
  --exact                        Keep trailing newline from --file/--stdin/- input
  --interactive                  Prompt for the source message
  --key <key>                    Stable hierarchical dotted key ([a-z][a-z0-9_]* segments, >=2 segments, no glued word+digits final segment; unique; invalid values rejected unless --allow-legacy-key)
  --allow-legacy-key             Bypass strict key validation for migration/legacy adds (existing legacy keys stay readable)
  --strings-key <key>            Explicit Apple .strings key override (for example CFBundleDisplayName)
  --usage <usage>                Usage metadata: resource (kept without static references; excluded from unused/prune; doctor warns if included by runtime codegen targets)
  --context <text>               Disambiguate identical source text
  --description <text>           Reviewer/translator note stored in the manifest
  --namespace <name>             Group messages (for example for lazy frontend chunks)
  --scope <scope>                Message scope: frontend, backend, or shared
  --batch-file <path|json|->     Add many messages from a JSON array/object/NDJSON file, inline JSON argument, or "-" stdin; existing paths win over inline [/{ detection (select existing messages by tag/unid, or key with matching source/context)
  --dry-run                      Preview additions/reuse without writing files
  --no-generate                  Skip refreshing configured codegen targets after updating manifest, locales and Go output
  --no-prompt                    Never prompt for missing translations after adding
  --json                         Print the result (or batch report) as JSON

Examples:
  ain add "Save changes" --key common.save_changes --namespace common --json
  printf 'Save changes\n' | ain add - --key common.save_changes --no-prompt --json
  ain add --batch-file '[{"tag":"DrFj","key":"common.hello"}]' --no-generate --json
  ain add "Legacy string" --key legacy_string --allow-legacy-key --dry-run --json
` + globalFlagsHelp, true
	case "set":
		return `Usage: ai18n set <locale> --source <text> --text <text> [flags]
       ai18n set <locale> --key <key> --text <text> [flags]
       ai18n set <locale> --tag <UNID> --text <text> [flags]

Set the translation for a catalog message in one locale.
Select by exact canonical source text (optionally narrowed with --context),
by semantic key, or by stable tag/UNID (for example 3ehj or 3ehj).
The locale file must exist; create it with "ain new-locale <locale>".

Flags:
  --key <key>          Select by semantic message key
  --tag <UNID>         Select by stable tag/UNID (3ehj or 3ehj)
  --source <text>      Canonical source message (exact match)
  --context <text>     Narrow --source to a specific context
  --text <text>        Translated text
  --json               Print the set result as JSON

Examples:
  ain set ja-JP --source "Save changes" --text "変更を保存"
  ain set ja-JP --key common.save_changes --text "変更を保存" --json
` + globalFlagsHelp, true
	case "search":
		return `Usage: ai18n search <query> [flags]

Search catalog messages by tag/UNID, generated variable, semantic key, source
text, or translations (case-insensitive). Use --locale to restrict translation
text matching to one locale. Results include tag/UNID/variable so a selective
"ain set <locale> --tag <UNID> --text ..." or batch update can target it.

Flags:
  --locale <locale>  Match translation text only in this locale
  --limit <n>        Maximum number of matches to return (0 = unlimited)
  --json             Print results as a JSON array

Examples:
  ain search "save" --json
` + globalFlagsHelp, true
	case "update":
		return `Usage: ai18n update [flags]

Refresh manifest usage locations, scaffold missing locale tags and
regenerate the Go output and all configured codegen targets.

Flags:
  --json   Print the update report and generated paths as JSON
  --quiet  Print only the update summary line (suppress per-target generated lines);
           with --json emit the compact structured report without generated paths

Examples:
  ain update --json
  ain update --quiet
  ain update --quiet --json
` + globalFlagsHelp, true
	case "check":
		return `Usage: ai18n check [flags]

Validate the catalog, locale files, usage locations, translations and
generated files. Exits 1 when any violation is found. A configured codegen
target or go_output filter selecting zero messages (in a non-empty catalog) is
a violation with a migration hint (update the target filter or set
allow_empty: true).

Flags:
  --json            Print the CheckReport as JSON
  --max-unused <n>  Fail when unused message count exceeds n (0 fails on any unused)
  --verbose         Show per-entry stale location details in human output

Examples:
  ain check --json
  ain check --verbose
` + globalFlagsHelp, true
	case "generate":
		return `Usage: ai18n generate [flags]
       ai18n generate --language <lang> --out <path> [flags]

Without --language, regenerate the Go MessageKey file and all targets
configured in the project config. With --language, generate one interface.

Flags:
  --language <lang>   Target language: ` + ai18n.SupportedCodegenLanguages() + `
                      Aliases: ` + ai18n.SupportedCodegenLanguageAliases() + `
  --out <path>        Output path relative to root (required with --language)
  --output <path>     Alias for --out
  --package <name>    Package name for go/java/kotlin
  --namespace <name>  Namespace for php/csharp
  --class <name>      Class name for php/java/csharp/kotlin/swift; strings table name for apple_strings (default Localizable; use InfoPlist for InfoPlist.strings)
  --locale <locale>   Target locale for locale_json / locale_json_keyed / markdown / apple_strings targets (default primary locale; apple_strings default: all locales)
  --template <path>   Template path for markdown/template targets ({{key}} or {{UNID}} placeholders)
  --runtime-import <specifier>  Vue target: re-export shared runtime module instead of inlining it
  --message-namespace <list>  Filter generated messages by manifest namespace (comma-separated names/globs; * = all)
  --message-scope <scope>     Filter generated messages by scope: frontend/backend also include shared; shared alone keeps only shared; unset excluded
  --message-keys <list>       Filter generated messages by semantic key or tag (comma-separated names/globs; * = all)
  --message-keys-file <path>  Read message_keys patterns from a file relative to project root (one per line or comma-separated; # comments and blank lines ignored)
  --exclude-shared            Exclude shared-scoped messages in addition to scope/namespace/key filters (strict frontend/backend targets)
  --allow-empty               Allow a filtered target that selects zero messages (default: fail generation/check)
  --json                      Print generated paths (and target language) as JSON

Examples:
  ain generate --json
  ain generate --language typescript --out frontend/src/i18n/messages.ts --json
` + globalFlagsHelp, true
	case "missing":
		return `Usage: ai18n missing [flags]

List untranslated messages as locale<TAB>tag<TAB>source.

Flags:
  --json  Print the missing translations as a JSON array

Examples:
  ain missing --json
` + globalFlagsHelp, true
	case "doctor":
		return `Usage: ai18n doctor [flags]

Run read-only catalog diagnostics: manifest seed/tag/order integrity,
duplicate sources/keys, locale completeness, placeholders, generated-file
freshness, SQLite location-index status, and non-fatal warnings (codegen
target output directories outside scan_dirs/frontend_source_dirs/
go_source_dirs, configured frontend_skip_dirs hiding frontend sources, unused
messages with pruning guidance, usage=resource messages included by runtime
codegen targets (including go_output), removed_slots tombstones with a pinned generated_version
older than 1.2.0, and identifier_slug/schema 3 with a pinned generated_version at or before 1.2.0
(compatibility warnings require a fully valid manifest header and conservatively treat 1.2.0 dev pins as <=1.2.0);
apple_strings resource outputs are excluded from coverage
warnings), plus actionable workflow hints.
Exits 0 when healthy and 1 when issues are found (2 for usage errors).

Flags:
  --json  Print the DoctorReport as JSON

Examples:
  ain doctor --json
` + globalFlagsHelp, true
	case "migrate":
		return `Usage: ai18n migrate <legacy.json> [flags]

Import a legacy nested JSON catalog of key -> text entries into the catalog.
Nested objects become dotted semantic keys (for example ui.login.submit),
and leaf objects may be {"source": "...", "translations": {...},
"key": "...", "strings_key": "...", "usage": "...", "context": "...", "description": "...",
"namespace": "...", "scope": "..."}.
Existing messages with the same key and source are reused. The import is
atomic: any invalid entry leaves all files unchanged.

Flags:
  --dry-run                  Preview key -> tag/variable mapping without writing files
  --no-generate              Skip refreshing configured codegen targets
  --namespace <n>            Default namespace for imported messages
  --namespace-from <map.json> Map semantic keys/globs to namespaces (JSON object key -> namespace)
  --scope <scope>            Default scope for imported messages: frontend, backend, or shared
  --mapping-out <path>       Write machine-readable key -> tag/variable mapping JSON
  --json                     Print the migration report as JSON (includes collisions/conflicts and mappings)

Examples:
  ain migrate legacy.json --dry-run --json
` + globalFlagsHelp, true
	case "convert":
		return `Usage: ai18n convert --to <i18n|json> [flags]

Convert locale sources between legacy JSON and .i18n (lossless values), and
normalize legacy tag prefixes such as "m_" to bare UNIDs. Existing .i18n
projects can also be converted between bundle and split layouts.

Flags:
  --to <format>                 Target locale format: i18n or json (required)
  --layout <layout>             .i18n layout: bundle (default all.i18n) or split
  --replace                     Remove the old locale source files after writing
  --strip-tag-prefix <prefix>   Legacy tag prefix to strip (default: manifest tag_prefix if non-empty)
  --seed <seed>                 Adopt a missing legacy manifest seed before converting
  --scope <scope>               Assign a default scope (frontend/backend/shared) to messages with unset scope
  --rename-map <path>           Write old_tag -> new_tag/new_variable mapping JSON (relative to root)
  --promote-locale <locale>     Promote an existing locale to the canonical source locale (alias for set-source-locale; cannot be combined with --to or other conversion flags)
  --dry-run                     Show what would change without writing files
  --json                        Print the conversion report as JSON

Examples:
  ain convert --to i18n --layout split --dry-run --json
` + globalFlagsHelp, true
	case "set-source-locale":
		return `Usage: ai18n set-source-locale <locale> [flags]

Promote an existing locale to the canonical source locale. The promoted
locale's existing translations become the new source messages, the old source
locale's canonical text is demoted to its translation for that locale, and
every tag, slot, semantic key, context, description, namespace and scope is
preserved. Missing/blank translations, CJK sources for en* locales, and
placeholder/format-verb incompatibilities are rejected up front with the
offending tag/key and message before any file is written.

Flags:
  --dry-run               Preview validation and report without writing files
  --mapping-out <path>    Write old_variable -> new_variable mapping JSON (relative to root)
  --json                  Print the promotion report as JSON

Generated variable prefixes encode the primary locale code (for example EN_
becomes CN_), so promoting a locale renames generated variables. Update
source references using --mapping-out, then run ain update.

Examples:
  ain set-source-locale en-US --dry-run --json
  ain set-source-locale en-US
` + globalFlagsHelp, true
	case "remove":
		return `Usage: ai18n remove <tag|key> [flags]
       ai18n remove --prune-unused [--compact] [flags]

Remove one message selected by exact tag/UNID (for example DrFj) or semantic
key from the manifest and every locale file. By default sequential slots are
compacted, so messages after the removed slot receive new tags and generated
variables; the report returns the complete old_tag -> new_tag mapping (use
--json for the machine-readable list) so code references can be updated.
Use --keep-slots to tombstone the removed slot in manifest removed_slots so
no remaining message is retagged. --prune-unused removes every message that
check currently reports as unused in one pass (requires a clean check other
than unused_threshold; messages with usage=resource and messages selected by
configured apple_strings targets count as used and are protected; stable
slots/tombstones by default; pass --compact to retag remaining messages
instead).

Flags:
  --dry-run       Preview the removal and tag changes without writing files
  --keep-slots    Tombstone removed slots; keep all remaining tags/variables stable
  --prune-unused  Remove all currently unused messages (no selector argument)
  --compact       With --prune-unused, compact remaining messages into sequential slots
  --json          Print the removal report as JSON

Examples:
  ain remove DrFj --keep-slots --dry-run --json
  ain remove --prune-unused --dry-run --json
  ain remove sync.readiness.title --json
` + globalFlagsHelp, true
	case "edit-source":
		return `Usage: ai18n edit-source (--tag <tag> | --key <key>) [--source <text>] [--strings-key <key>] [--usage <usage>] [flags]

Update one message's canonical source text, Apple .strings key override and/or
usage metadata while preserving its stable tag, slot, semantic key, metadata
and translations. At least one of --source, --strings-key or --usage is
required. The new source is validated (CJK rules for en* source locales) and
checked against every existing non-empty translation for placeholder/format-verb
compatibility before any file is written. The semantic key is preserved, so
generated identifiers normally stay stable; manifests without a key (or whose
source-derived key no longer matches the new source) can change the variable
name. strings_key must be unique across the manifest; usage accepts resource
or an empty value to clear. The report includes old/new source, old/new
strings_key, old/new usage, old/new variable, strings_key_changed,
usage_changed and variable_changed.

Flags:
  --tag <tag>              Select by stable tag/UNID (for example DrFj)
  --key <key>              Select by semantic key
  --source <text>          New canonical source message (preserved exactly)
  --strings-key <key>      New Apple .strings key override (for example CFBundleDisplayName)
  --usage <usage>          Usage metadata: resource or empty to clear
  --dry-run                Preview validation and report without writing files
  --json                   Print the edit report as JSON

Examples:
  ain edit-source --key sync.readiness.title --source "Sync status" --dry-run --json
  ain edit-source --key app.display_name --strings-key CFBundleDisplayName --json
` + globalFlagsHelp, true
	case "merge":
		return `Usage: ai18n merge <manifest.json|dir> [flags]

Merge another catalog with the same seed and source locale into this project.
Messages already present are reused by semantic key, tag, or source+context;
new messages are appended in sequential slot order, preserving their tag only
when the source tag is the next free slot. The report includes tag_map and
per-message actions (reused/added/remapped) so callers can update references.
Translations are copied from the source catalog's sibling locales directory
for target locales (and fill empty target translations).

Flags:
  --dry-run      Preview the merge and tag mapping without writing files
  --no-generate  Skip refreshing configured codegen targets
  --json         Print the merge report as JSON

Examples:
  ain merge ../wrapper/i18n/manifest.json --dry-run --json
` + globalFlagsHelp, true
	case "export":
		return `Usage: ai18n export [path] [flags]

Export a complete translation table (default path translations.csv, or the
configured "table_output" value when no path argument is given).
Paths ending in .tsv are written tab-separated; all others as CSV.

Flags:
  --json  Print the export report as JSON

Examples:
  ain export translations.csv --json
` + globalFlagsHelp, true
	case "import":
		return `Usage: ai18n import <path> [flags]

Import a CSV or TSV translation table produced by "ain export".
Files ending in .tsv are read as tab-separated; all others as CSV.

Flags:
  --json  Print the import report as JSON

Examples:
  ain import translations.csv --json
` + globalFlagsHelp, true
	case "scan":
		return `Usage: ai18n scan [flags]

Scan source files for definite raw i18n.M("literal") calls (errors) and
suspected hardcoded user-facing text such as JSX text/attributes, JS
dialog/toast/string assignments, hardcoded branches in JS/TS/Vue
language-condition ternaries (js_language_ternary), hardcoded JS/TS/Vue
language-branch and locale-keyed object maps (js_language_map), language-
conditioned switch/if returns and logical &&/|| fallbacks (js_language_branch), Go
errors/http/gin messages and raw HTML/template strings (go_html_template), Python
error/response strings, and Swift UI/label/helper/LocalizedError/NSError copy
(warnings).
Lines containing "ai18n-ignore" (or immediately after such a line) and files
containing "ai18n-ignore-file" are skipped. Configure scan_dirs, scan_ignore,
scan_allowlist (exact warning texts), scan_ignore_kinds (warning kinds such
as go_error_text/go_http_error; raw_i18n_literal errors cannot be suppressed
by scan_allowlist or scan_ignore_kinds), and scan_swift_multiline (opt-in
scanning of Swift multiline/raw strings) in the project config.
ScanReport reports ignored as the total plus split counters ignored_paths,
ignored_allowlist, ignored_kinds and ignored_lines.

Flags:
  --json    Print the ScanReport as JSON
  --strict  Exit 1 when warnings are present (reported errors exit 1)

Examples:
  ain scan --strict --json
` + globalFlagsHelp, true
	case "locations":
		return `Usage: ai18n locations [flags]

Query the SQLite variable-location index (default locations.sqlite next to
the manifest, i.e. backend/i18n/locations.sqlite) refreshed by "ain update".
Each row maps a
message tag/variable/source to a file, 1-based line number, and exact 0-based
[start_byte, end_byte) byte offsets of the i18n.VarName selector or semantic
key string literal for direct edits.

Flags:
  --tag <tag>          Filter by exact tag (for example DrFj)
  --variable <name>    Filter by exact generated variable name or key:<semantic-key>
  --source <text>      Filter by substring of the source text
  --file <path>        Filter by substring of the file path
  --json               Print rows as a JSON array

Examples:
  ain update && ain locations --tag DrFj --json
` + globalFlagsHelp, true
	case "watch":
		return `Usage: ai18n watch [--interval <duration>] [--once] [flags]

Watch Go source files and run update incrementally when file metadata changes
(path/size/nanosecond mtime; content is read and hashed only for changed files).
Ignore rules from config "ignore" and .ai18nignore / ai18nIgnore files apply.
The polling interval defaults to watch_interval from the project config or
30s; allowed values are 100ms..24h.

Flags:
  --interval <duration>  Polling interval override (for example 2s, 500ms)
  --once                 Run one update and exit
  --json                 Emit update reports as JSON objects (one per line while watching)

Examples:
  ain watch --once --json
` + globalFlagsHelp, true
	case "status":
		return `Usage: ai18n status [flags]

Summarize the catalog: paths, seed, primary locale, available locales,
message count, missing-translation counts per locale and the check result.
This command is informational and exits 0 even when check violations exist;
run "ain check" for a failing CI gate.

Flags:
  --json  Print the status as JSON

Examples:
  ain status --json
` + globalFlagsHelp, true
	case "agent-read", "agent_read":
		return `Usage: ai18n agent-read [--list] [--json] [topic]
       ai18n agent_read [--list] [--json] [topic]

Print embedded, offline i18n standards and reference docs for coding agents.
No project config or network access is required. With no topic, prints the
topic index and quick CLI workflow; with a topic, prints Markdown to stdout.
Topics are case-insensitive; '_' matches '-', relative paths clean leading
'./', interior './'/'..' segments, trailing '/' or '.md', and a leading 'docs/',
with embedded doc paths such as docs/agents/README.md,
docs/agents/templates/AGENTS.md, and docs/agents/workflows/add-message.md mapped
to their topics (including underscore variants such as
docs/agents/workflows/scan_hardcoded.md).

Topics:
  standards: python-standard, js-standard, go-standard, react-standard,
    vue-standard, angular-standard, swift-standard, rust-standard,
    php-standard, java-standard, csharp-standard, ruby-standard,
    kotlin-standard, resource-standard (aliases: python, js, ts, vue,
    react, go, swift, flask, fastapi, django, express, fastify, nestjs,
    nextjs, nuxt, apple-strings, ...)
  overview/guides: quickstart, coding-i18n, conventions, frameworks,
    integration, agents, agent-template
  reference: config, configuration, codegen, cli, technical, faq,
    translation-tables
  workflows: add-message, batch-translate, scan-hardcoded

Flags:
  --list  List available topics and exit
  --json  Print {topic,title,kind,source,content,...} or the topic catalog

Examples:
  ain agent-read python-standard
  ain agent-read ./docs/coding-i18n.md
  ain agent-read js-standard --json
  ain agent-read quickstart
  ain agent-read config
  ain agent-read --list --json
  ain agent-read index                 # no topic or pseudo topics index/list/help/agent-docs print the index
` + globalFlagsHelp, true
	case "completion":
		return `Usage: ai18n completion <bash|zsh|fish|powershell> [flags]

Print a shell completion script for ain to stdout. Example:
  source <(ain completion bash)
  ain completion zsh > "${fpath[1]}/_ain"
  ain completion fish | source
  ain completion powershell | Out-String | Invoke-Expression
` + globalFlagsHelp, true
	case "version":
		return `Usage: ai18n version [flags]

Print the version. Use --json for name, version, OS and architecture metadata.

Flags:
  --json  Print version metadata as JSON

Examples:
  ain version --json
` + globalFlagsHelp, true
	case "help":
		return `Usage: ai18n help [command] [flags]

Show general help or help for one command.

Flags:
  --json  Print root command metadata or the selected command help as JSON

Examples:
  ain help --json
  ain help scan --json
` + globalFlagsHelp, true
	}
	return "", false
}

type globals struct {
	root           string
	config         string
	configExplicit bool
}

// splitFlagToken splits a flag token such as -h, --root dir, --root=dir or
// -translation=ja-JP=text into its name and optional inline value.
func splitFlagToken(a string) (name, value string, hasValue bool) {
	s := a
	if strings.HasPrefix(s, "--") {
		s = s[2:]
	} else if strings.HasPrefix(s, "-") {
		s = s[1:]
	}
	if name, value, ok := strings.Cut(s, "="); ok {
		return name, value, true
	}
	return s, "", false
}

// parseLeading consumes global flags that appear before the subcommand so both
// "ain --root dir check" and "ain check --root dir" work.
func parseLeading(args []string) (globals, bool, bool, []string, error) {
	g := globals{root: "."}
	help, version := false, false
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		if len(a) <= 1 || a[0] != '-' {
			break
		}
		name, val, hasVal := splitFlagToken(a)
		switch name {
		case "h", "help":
			help = true
			i++
		case "version":
			version = true
			i++
		case "root":
			if !hasVal {
				if i+1 >= len(args) {
					return g, false, false, nil, fmt.Errorf("flag needs an argument: --root")
				}
				val = args[i+1]
				i++
			}
			g.root = val
			i++
		case "config":
			if !hasVal {
				if i+1 >= len(args) {
					return g, false, false, nil, fmt.Errorf("flag needs an argument: --config")
				}
				val = args[i+1]
				i++
			}
			g.config = val
			g.configExplicit = true
			i++
		default:
			return g, false, false, nil, fmt.Errorf("flag provided but not defined: -%s", name)
		}
	}
	if strings.TrimSpace(g.root) == "" {
		g.root = "."
	}
	return g, help, version, args[i:], nil
}

type boolFlag interface {
	IsBoolFlag() bool
}

func isBoolFlag(f *flag.Flag) bool {
	bf, ok := f.Value.(boolFlag)
	return ok && bf.IsBoolFlag()
}

// parseCommandArgs parses flags interspersed with positional arguments.
// Go's flag package stops at the first positional argument; this pre-pass
// moves flags before positionals while honoring boolean flags so they never
// consume the following argument.
func parseCommandArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var flagArgs, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(a) > 1 && a[0] == '-' {
			flagArgs = append(flagArgs, a)
			name, _, hasValue := splitFlagToken(a)
			if !hasValue {
				if f := fs.Lookup(name); f != nil && !isBoolFlag(f) && i+1 < len(args) {
					flagArgs = append(flagArgs, args[i+1])
					i++
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	if err := fs.Parse(flagArgs); err != nil {
		return nil, err
	}
	return pos, nil
}

type command struct {
	name           string
	fs             *flag.FlagSet
	root           *string
	config         *string
	help           *bool
	configExplicit bool
}

func newCommand(name string, g globals, define func(fs *flag.FlagSet)) *command {
	fs := flag.NewFlagSet("ai18n "+name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	c := &command{name: name, fs: fs, configExplicit: g.configExplicit}
	c.root = fs.String("root", g.root, "project root directory")
	c.config = fs.String("config", g.config, "project config file")
	c.help = fs.Bool("help", false, "show help")
	fs.BoolVar(c.help, "h", false, "show help")
	if define != nil {
		define(fs)
	}
	return c
}

// parse parses command arguments. When done is true the caller should return
// code immediately (help was printed or a usage error was reported).
func (c *command) parse(args []string, stdout, stderr io.Writer) (pos []string, code int, done bool) {
	pos, err := parseCommandArgs(c.fs, args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ai18n: %v\n", err)
		_, _ = fmt.Fprint(stderr, helpOrRoot(c.name))
		return nil, 2, true
	}
	c.fs.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			c.configExplicit = true
		}
	})
	if *c.help {
		_, _ = fmt.Fprint(stdout, helpOrRoot(c.name))
		return nil, 0, true
	}
	return pos, 0, false
}

func helpOrRoot(name string) string {
	if h, ok := commandHelp(name); ok {
		return h
	}
	return rootHelpText()
}

func usageError(name, message string, stderr io.Writer) int {
	if message != "" {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s\n", message)
	}
	_, _ = fmt.Fprint(stderr, helpOrRoot(name))
	return 2
}

// resolveConfigPath returns the config path to use and whether it exists.
// Explicit --config paths resolve relative to root; otherwise the first
// auto-discovered YAML/JSON config file in root wins, falling back to the
// conventional .ai18n.json name when none exists.
func resolveConfigPath(root, config string, configExplicit bool) (path string, exists bool) {
	if configExplicit {
		path = config
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
		return path, false
	}
	if found, ok := ai18n.FindConfig(root); ok {
		return found, true
	}
	return filepath.Join(root, ai18n.ConfigFile), false
}

// loadManager resolves the config path and builds a Manager with project
// configuration applied. It prints errors to stderr and reports ok=false on
// failure. allowMissing permits an explicit --config path that does not exist
// yet (used by init, which creates the config file).
func loadManager(root, config string, configExplicit, allowMissing bool, stderr io.Writer) (m *ai18n.Manager, configPath string, ok bool) {
	configPath, exists := resolveConfigPath(root, config, configExplicit)
	m = ai18n.New(root)
	// CLI runs default to strict semantic-key enforcement; an explicit
	// config strict_keys: false overrides this in ApplyConfig.
	m.StrictKeys = true
	m.GeneratorVersion = effectiveVersion()
	m.CLIVersion = effectiveVersion()
	if exists {
		cfg, err := ai18n.LoadConfig(configPath)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return nil, configPath, false
		}
		if err := m.ApplyConfig(cfg); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return nil, configPath, false
		}
	} else {
		if info, err := os.Stat(configPath); err == nil && info.IsDir() {
			_, _ = fmt.Fprintf(stderr, "ai18n: config path is a directory: %s\n", configPath)
			return nil, configPath, false
		} else if err != nil && !os.IsNotExist(err) {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return nil, configPath, false
		}
		if configExplicit && !allowMissing {
			_, _ = fmt.Fprintf(stderr, "ai18n: config file not found: %s\n", configPath)
			return nil, configPath, false
		}
	}
	return m, configPath, true
}

func relToRoot(root, path string) string {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return path
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

func printGeneratedTargets(m *ai18n.Manager, stdout io.Writer) {
	for _, target := range m.CodegenTargets {
		for _, path := range m.CodegenTargetOutputPaths(target) {
			_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n",
				strings.ToLower(target.Language), path)
		}
	}
}

func printGeneratedAll(m *ai18n.Manager, paths []string, stdout io.Writer) {
	idx := 0
	if m.Paths().GoOutput != "" {
		if idx < len(paths) {
			_, _ = fmt.Fprintf(stdout, "ai18n: generated go interface -> %s\n", paths[idx])
		}
		idx++
	}
	for _, target := range m.CodegenTargets {
		count := len(m.CodegenTargetOutputPaths(target))
		if count == 0 {
			count = 1
		}
		for n := 0; n < count && idx < len(paths); n++ {
			_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n",
				strings.ToLower(target.Language), paths[idx])
			idx++
		}
	}
}

func translationHintLocale(m *ai18n.Manager) string {
	locales, err := m.Locales()
	if err != nil {
		return "<locale>"
	}
	sourceLocale := m.ResolveSourceLocale()
	for _, locale := range locales {
		if locale != sourceLocale {
			return locale
		}
	}
	return "<locale>"
}

func promptTranslations(m *ai18n.Manager, source string, stdin io.Reader, stdout, stderr io.Writer) {
	locales, err := m.Locales()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return
	}
	sourceLocale := m.ResolveSourceLocale()
	missing, _ := m.Missing()
	missingSet := map[string]bool{}
	for _, item := range missing {
		if item.Source == source {
			missingSet[item.Locale] = true
		}
	}
	reader := bufio.NewReader(stdin)
	for _, locale := range locales {
		if locale == sourceLocale {
			continue
		}
		if !missingSet[locale] {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "Enter %s translation for %q (blank to skip): ", locale, source)
		line, err := reader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return
		}
		text := strings.TrimSpace(line)
		if text == "" {
			_, _ = fmt.Fprintf(stdout, "ai18n: skipped %s translation; run 'ain missing' to list untranslated sources\n", locale)
			continue
		}
		if err := m.SetTranslation(locale, source, text); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			continue
		}
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for %q\n", locale, source)
	}
}

// translationList implements flag.Value for repeatable --translation
// locale=text flags.
type translationList struct {
	values map[string]string
	order  []string
}

// String renders the collected translations in insertion order for flag
// diagnostics.
func (t *translationList) String() string {
	if t == nil || len(t.values) == 0 {
		return ""
	}
	parts := make([]string, 0, len(t.order))
	for _, locale := range t.order {
		parts = append(parts, locale+"="+t.values[locale])
	}
	return strings.Join(parts, ",")
}

// Set parses one locale=text item (splitting at the first '='), requires a
// non-empty locale and text, and rejects duplicate locales.
func (t *translationList) Set(value string) error {
	locale, text, ok := strings.Cut(value, "=")
	if !ok {
		return fmt.Errorf("expected locale=text")
	}
	if strings.TrimSpace(locale) == "" {
		return fmt.Errorf("translation locale is required")
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("translation text is required")
	}
	if t.values == nil {
		t.values = map[string]string{}
	}
	if _, dup := t.values[locale]; dup {
		return fmt.Errorf("duplicate translation locale %q", locale)
	}
	t.values[locale] = text
	t.order = append(t.order, locale)
	return nil
}

func (t *translationList) sortedLocales() []string {
	if t == nil || len(t.values) == 0 {
		return nil
	}
	out := make([]string, 0, len(t.values))
	for locale := range t.values {
		out = append(out, locale)
	}
	sort.Strings(out)
	return out
}
