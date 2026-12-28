// Package cli implements the shared command-line interface used by the
// primary cmd/ain binary and the deprecated cmd/ai18n compatibility wrapper.
// The CLI self-identifies as ai18n in help, usage, version, and error output
// even though the installed command name is ain.
package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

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
  export       Export a complete CSV/TSV translation table
  import       Import a CSV/TSV translation table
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
	_, _ = fmt.Fprintln(w, "commands: init, new-locale, add, set, search, update, check, generate, missing, scan, locations, watch, status, doctor, migrate, convert, export, import, completion, version, help")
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
  --locations-db <path>     SQLite variable-location index path (default backend/i18n/locations.sqlite)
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
identical source text with different translations or tone.
A source argument of "-" reads the source message from standard input.

Flags:
  --translation <locale>=<text>  Set a translation for any locale (repeatable, for example ja-JP=...)
  --file <path>                  Read the source message from a UTF-8 file
  --stdin                        Read the source message from standard input
  --exact                        Keep trailing newline from --file/--stdin/- input
  --interactive                  Prompt for the source message
  --key <key>                    Stable semantic key (letters, digits, _ . : / -; unique)
  --context <text>               Disambiguate identical source text
  --description <text>           Reviewer/translator note stored in the manifest
  --namespace <name>             Group messages (for example for lazy frontend chunks)
  --scope <scope>                Message scope: frontend, backend, or shared
  --batch-file <path>            Add many messages from a JSON array or NDJSON file
  --dry-run                      Preview additions/reuse without writing files
  --no-generate                  Skip refreshing configured codegen targets
  --no-prompt                    Never prompt for missing translations after adding
  --json                         Print the result (or batch report) as JSON

Examples:
  ain add "Save changes" --key save_changes --namespace common --json
  printf 'Save changes\n' | ain add - --no-prompt --json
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
  ain set ja-JP --key save_changes --text "変更を保存" --json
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
generated files. Exits 1 when any violation is found.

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
  --language <lang>   Target language: go, go_runtime, namespace_manifest, key_map, locale_json, locale_json_keyed, markdown, template, python, javascript, typescript, react, vue, vue_runtime, angular, rust, php, java, csharp, ruby, kotlin
                      Aliases: js, ts, cs, c#, rb, kt
  --out <path>        Output path relative to root (required with --language)
  --output <path>     Alias for --out
  --package <name>    Package name for go/java/kotlin
  --namespace <name>  Namespace for php/csharp
  --class <name>      Class name for php/java/csharp/kotlin
  --locale <locale>   Target locale for locale_json / locale_json_keyed / markdown targets (default primary locale)
  --template <path>   Template path for markdown/template targets ({{key}} or {{UNID}} placeholders)
  --runtime-import <specifier>  Vue target: re-export shared runtime module instead of inlining it
  --message-namespace <list>  Filter generated messages by manifest namespace (comma-separated names/globs; * = all)
  --message-scope <scope>     Filter generated messages by scope: frontend, backend, or shared (keeps shared; unset excluded)
  --message-keys <list>       Filter generated messages by semantic key or tag (comma-separated names/globs; * = all)
  --message-keys-file <path>  Read message_keys patterns from a file relative to project root (one per line or comma-separated; # comments and blank lines ignored)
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
freshness, SQLite location-index status, and actionable workflow hints.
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
"key": "...", "context": "...", "description": "...", "namespace": "...",
"scope": "..."}.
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
  --dry-run                     Show what would change without writing files
  --json                        Print the conversion report as JSON

Examples:
  ain convert --to i18n --layout split --dry-run --json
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
dialog/toast/string assignments, Go errors/http/gin messages, Python
error/response strings (warnings).
Lines containing "ai18n-ignore" (or immediately after such a line) and files
containing "ai18n-ignore-file" are skipped. Configure scan_dirs, scan_ignore,
scan_allowlist (exact warning texts), and scan_ignore_kinds (warning kinds
such as go_error_text/go_http_error; raw_i18n_literal errors cannot be
suppressed by scan_allowlist or scan_ignore_kinds) in the project config.

Flags:
  --json    Print the ScanReport as JSON
  --strict  Exit 1 when warnings are present (reported errors exit 1)

Examples:
  ain scan --strict --json
` + globalFlagsHelp, true
	case "locations":
		return `Usage: ai18n locations [flags]

Query the SQLite variable-location index (default
backend/i18n/locations.sqlite) refreshed by "ain update". Each row maps a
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

func resolveAgainstRoot(root, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(root, p)
}

func printGeneratedTargets(m *ai18n.Manager, stdout io.Writer) {
	for _, target := range m.CodegenTargets {
		_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n",
			strings.ToLower(target.Language), resolveAgainstRoot(m.Root, target.Output))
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
		if idx < len(paths) {
			_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n",
				strings.ToLower(target.Language), paths[idx])
		}
		idx++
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

func handleInit(g globals, args []string, stdout, stderr io.Writer) int {
	var sourceLocale, seed, manifest, locales, goOutput, goOutputScope, goOutputNamespace, locationsDB, watchInterval, localeFormat, localeLayout, localeOrder, metadataComments string
	var randomSeed, jsonOut bool
	c := newCommand("init", g, func(fs *flag.FlagSet) {
		fs.StringVar(&sourceLocale, "source-locale", "", "primary locale (required)")
		fs.StringVar(&seed, "seed", "", "custom catalog seed as a plain string (default: stable built-in seed \"ai18n\")")
		fs.BoolVar(&randomSeed, "random-seed", false, "generate a random plain seed string (handyid Basic mode)")
		fs.StringVar(&manifest, "manifest", "", "manifest path relative to root")
		fs.StringVar(&locales, "locales", "", "locales directory relative to root")
		fs.StringVar(&goOutput, "go-output", "", "generated Go output path relative to root (\"none\" or \"-\" disables)")
		fs.StringVar(&goOutputScope, "go-output-scope", "", "optional go_output strict scope filter: frontend, backend, or shared")
		fs.StringVar(&goOutputNamespace, "go-output-namespace", "", "optional go_output comma-separated namespace filter/globs")
		fs.StringVar(&metadataComments, "metadata-comments", "", ".i18n metadata comments: off, compact (default), duplicates (alias for compact), or all")
		fs.StringVar(&locationsDB, "locations-db", "", "SQLite variable-location index path relative to root")
		fs.StringVar(&watchInterval, "watch-interval", "", "default watch polling interval (for example 30s; allowed 100ms..24h)")
		fs.StringVar(&localeFormat, "locale-format", "", "locale source format: json (legacy default) or i18n")
		fs.StringVar(&localeLayout, "locale-layout", "", "i18n locale layout: bundle (default all.i18n) or split")
		fs.StringVar(&localeOrder, "locale-order", "", "comma-separated stable order of non-primary locales")
		fs.BoolVar(&jsonOut, "json", false, "print the init report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("init", "init does not take positional arguments", stderr)
	}
	if strings.TrimSpace(sourceLocale) == "" {
		return usageError("init", "--source-locale is required for init (for example en-US, zh-CN, ja-JP)", stderr)
	}
	explicit := map[string]bool{}
	c.fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	seed = strings.TrimSpace(seed)
	if explicit["seed"] && seed == "" {
		return usageError("init", "--seed must not be empty", stderr)
	}
	if explicit["seed"] && randomSeed {
		return usageError("init", "--seed and --random-seed cannot be used together", stderr)
	}
	if explicit["watch-interval"] {
		d, err := time.ParseDuration(strings.TrimSpace(watchInterval))
		if err != nil || ai18n.ValidateWatchInterval(d) != nil {
			return usageError("init", "--watch-interval must be a duration in 100ms..24h (for example 30s)", stderr)
		}
	}
	if randomSeed {
		generated, err := ai18n.RandomSeed()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		seed = generated
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, true, stderr)
	if !ok {
		return 1
	}
	preservedGeneratedVersion := ""
	if existingCfg, err := ai18n.LoadConfig(configPath); err == nil {
		preservedGeneratedVersion = existingCfg.GeneratedVersion
	}
	m.SourceLocale = sourceLocale
	if !explicit["seed"] && !randomSeed && strings.TrimSpace(seed) == "" && strings.TrimSpace(m.ConfigSeed) != "" {
		seed = m.ConfigSeed
	}
	if explicit["manifest"] && manifest != "" {
		m.ManifestFile = manifest
	}
	if explicit["locales"] && locales != "" {
		m.LocalesPath = locales
	}
	if explicit["go-output"] && goOutput != "" {
		m.GoOutput = goOutput
	}
	if explicit["locations-db"] && locationsDB != "" {
		m.LocationsDB = locationsDB
	}
	if explicit["locale-format"] {
		m.LocaleFormat = strings.ToLower(strings.TrimSpace(localeFormat))
	}
	if explicit["locale-layout"] {
		m.LocaleLayout = strings.ToLower(strings.TrimSpace(localeLayout))
	}
	if explicit["go-output-scope"] {
		m.GoOutputScope = strings.ToLower(strings.TrimSpace(goOutputScope))
	}
	if explicit["go-output-namespace"] {
		m.GoOutputNamespace = strings.TrimSpace(goOutputNamespace)
	}
	if explicit["metadata-comments"] {
		m.MetadataComments = strings.ToLower(strings.TrimSpace(metadataComments))
	}
	if explicit["locale-order"] {
		m.LocaleOrder = nil
		for _, part := range strings.Split(localeOrder, ",") {
			if loc := strings.TrimSpace(part); loc != "" {
				m.LocaleOrder = append(m.LocaleOrder, loc)
			}
		}
	}

	var path string
	var err error
	if seed != "" {
		path, err = m.InitWithSeed(sourceLocale, seed)
	} else {
		path, err = m.Init(sourceLocale)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	paths := m.Paths()
	catalogSeed := seed
	if catalogSeed == "" {
		catalogSeed = readManifestSeed(path)
	}
	if catalogSeed == "" {
		catalogSeed = ai18n.DefaultSeed
	}
	customSeed := explicit["seed"] || randomSeed || (catalogSeed != "" && catalogSeed != ai18n.DefaultSeed)
	goOutputCfg := "none"
	if paths.GoOutput != "" {
		goOutputCfg = relToRoot(*c.root, paths.GoOutput)
	}
	locationsDBCfg := strings.TrimSpace(locationsDB)
	if locationsDBCfg == "" {
		locationsDBCfg = strings.TrimSpace(m.LocationsDB)
	}
	watchIntervalCfg := strings.TrimSpace(watchInterval)
	if watchIntervalCfg == "" && m.WatchInterval > 0 {
		watchIntervalCfg = m.WatchInterval.String()
	}
	cfgOut := ai18n.Config{
		SchemaVersion:         1,
		SourceLocale:          sourceLocale,
		Seed:                  catalogSeed,
		Manifest:              relToRoot(*c.root, paths.Manifest),
		Locales:               relToRoot(*c.root, paths.Locales),
		GoOutput:              goOutputCfg,
		GoOutputScope:         m.GoOutputScope,
		GoOutputNamespace:     m.GoOutputNamespace,
		MetadataComments:      m.MetadataComments,
		TableOutput:           m.TableOutput,
		LocationsDB:           locationsDBCfg,
		GoSourceDirs:          append([]string(nil), m.GoSourceDirs...),
		FrontendSourceDirs:    append([]string(nil), m.FrontendSourceDirs...),
		GoSkipDirs:            append([]string(nil), m.GoSkipDirs...),
		ScanDirs:              append([]string(nil), m.ScanDirs...),
		ScanIgnore:            append([]string(nil), m.ScanIgnore...),
		ScanAllowlist:         append([]string(nil), m.ScanAllowlist...),
		ScanIgnoreKinds:       append([]string(nil), m.ScanIgnoreKinds...),
		GeneratedFilePatterns: append([]string(nil), m.GeneratedFilePatterns...),
		GeneratedVersion:      preservedGeneratedVersion,
		Ignore:                append([]string(nil), m.Ignore...),
		PlaceholderOrder:      m.PlaceholderOrder,
		UnusedThreshold:       m.UnusedThreshold,
		LocaleFormat:          m.LocaleFormat,
		LocaleLayout:          m.LocaleLayout,
		LocaleOrder:           append([]string(nil), m.LocaleOrder...),
		WatchInterval:         watchIntervalCfg,
		Generate:              append([]ai18n.CodegenTarget(nil), m.CodegenTargets...),
	}
	if err := ai18n.SaveConfig(configPath, cfgOut); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	seedShown := ai18n.DisplaySeed(catalogSeed)
	seedHint := ""
	if seedShown != catalogSeed {
		seedHint = " (full seed stored in config and manifest)"
	}
	seedInfo := ai18n.InspectSeed(catalogSeed)
	profile := seedProfileLabel(seedInfo.Profile)
	goOutputValue := configGoOutputValue(paths)
	if jsonOut {
		report := initCLIReport{
			SourceLocale:      sourceLocale,
			Config:            configPath,
			Manifest:          paths.Manifest,
			Locales:           paths.Locales,
			GoOutput:          goOutputValue,
			Seed:              catalogSeed,
			SeedDisplay:       seedShown,
			SeedKind:          seedInfo.Kind,
			SeedProfile:       seedInfo.Profile,
			SeedMinLength:     seedInfo.MinLength,
			SeedMaxLength:     seedInfo.MaxLength,
			SeedChecksum:      seedInfo.Checksum,
			SeedReadability:   seedInfo.Readability,
			SeedCryptographic: seedInfo.Cryptographic,
			CustomSeed:        customSeed,
		}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: initialized %s source_locale=%s seed=%s profile=%s%s config=%s\n",
		path, sourceLocale, seedShown, profile, seedHint, configPath)
	if customSeed {
		_, _ = fmt.Fprintln(stderr, "warning: custom seed controls every generated tag; it is stored in the project config seed field and manifest.json; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)")
	}
	return 0
}

// initCLIReport is the machine-readable report emitted by `ain init --json`.
type initCLIReport struct {
	SourceLocale      string `json:"source_locale"`
	Config            string `json:"config"`
	Manifest          string `json:"manifest"`
	Locales           string `json:"locales"`
	GoOutput          string `json:"go_output"`
	Seed              string `json:"seed"`
	SeedDisplay       string `json:"seed_display"`
	SeedKind          string `json:"seed_kind"`
	SeedProfile       string `json:"seed_profile"`
	SeedMinLength     int    `json:"seed_min_length"`
	SeedMaxLength     int    `json:"seed_max_length"`
	SeedChecksum      bool   `json:"seed_checksum"`
	SeedReadability   bool   `json:"seed_readability"`
	SeedCryptographic bool   `json:"seed_cryptographic"`
	CustomSeed        bool   `json:"custom_seed"`
}

func configGoOutputValue(paths ai18n.Paths) string {
	if paths.GoOutput == "" {
		return "none"
	}
	return paths.GoOutput
}

// writeJSON writes one JSON document followed by a newline.
func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(value)
}

func seedProfileLabel(profile string) string {
	if strings.TrimSpace(profile) == "" {
		return "unknown"
	}
	return profile
}

func readManifestSeed(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var doc struct {
		Seed string `json:"seed"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ""
	}
	// Return the manifest seed verbatim so doctor and status diagnostics
	// decode the same value (including whitespace-only invalid seeds).
	return doc.Seed
}

func handleNewLocale(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("new-locale", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the created locale path as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("new-locale", "new-locale requires exactly one locale argument (for example ja-JP)", stderr)
	}
	locale := strings.TrimSpace(pos[0])
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if err := m.NewLocale(locale); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	report, human := newLocaleResult(m, locale)
	if jsonOut {
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintln(stdout, human)
	return 0
}

// newLocaleReport is the machine-readable report emitted by
// `ain new-locale --json`.
type newLocaleReport struct {
	Locale string `json:"locale"`
	Path   string `json:"path"`
	Format string `json:"format"`
	Layout string `json:"layout"`
}

func newLocaleResult(m *ai18n.Manager, locale string) (newLocaleReport, string) {
	dir := m.Paths().Locales
	if all := filepath.Join(dir, "all.i18n"); fileExistsPath(all) {
		return newLocaleReport{Locale: locale, Path: all, Format: "i18n", Layout: "bundle"},
			fmt.Sprintf("ai18n: created %s in all.i18n", locale)
	}
	if bundle := filepath.Join(dir, "bundle.i18n"); fileExistsPath(bundle) {
		return newLocaleReport{Locale: locale, Path: bundle, Format: "i18n", Layout: "bundle"},
			fmt.Sprintf("ai18n: created %s in bundle.i18n", locale)
	}
	if split := filepath.Join(dir, locale+".i18n"); fileExistsPath(split) {
		return newLocaleReport{Locale: locale, Path: split, Format: "i18n", Layout: "split"},
			fmt.Sprintf("ai18n: created %s.i18n", locale)
	}
	return newLocaleReport{Locale: locale, Path: filepath.Join(dir, locale+".json"), Format: "json", Layout: "single"},
		fmt.Sprintf("ai18n: created %s.json", locale)
}

func fileExistsPath(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// stripFinalLineEnding drops one trailing newline (LF or CRLF) that editors
// and echo add to file/stdin input. Other leading/trailing whitespace and all
// interior text are preserved; --exact disables this normalization.
func stripFinalLineEnding(value string) string {
	if strings.HasSuffix(value, "\r\n") {
		return strings.TrimSuffix(value, "\r\n")
	}
	return strings.TrimSuffix(value, "\n")
}

// addBatchItem is one object in an add --batch-file JSON array or NDJSON file.
type addBatchItem struct {
	Tag          string            `json:"tag,omitempty"`
	Unid         string            `json:"unid,omitempty"`
	Source       string            `json:"source"`
	Key          string            `json:"key,omitempty"`
	Context      string            `json:"context,omitempty"`
	Description  string            `json:"description,omitempty"`
	Namespace    string            `json:"namespace,omitempty"`
	Scope        string            `json:"scope,omitempty"`
	Translations map[string]string `json:"translations,omitempty"`
}

func decodeStrictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

func readAddBatchFile(path string) ([]ai18n.MessageInput, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("batch file is empty")
	}
	items := []addBatchItem{}
	if trimmed[0] == '[' {
		if err := decodeStrictJSON(trimmed, &items); err != nil {
			return nil, fmt.Errorf("parse JSON array: %w", err)
		}
	} else if trimmed[0] == '{' {
		// Accept a single object as a one-item batch for convenience, while
		// also supporting NDJSON with one object per line.
		if bytes.Contains(trimmed, []byte("\n")) {
			for lineNo, line := range strings.Split(string(trimmed), "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				var item addBatchItem
				if err := decodeStrictJSON([]byte(line), &item); err != nil {
					return nil, fmt.Errorf("line %d: %w", lineNo+1, err)
				}
				items = append(items, item)
			}
		} else {
			var item addBatchItem
			if err := decodeStrictJSON(trimmed, &item); err != nil {
				return nil, fmt.Errorf("parse JSON object: %w", err)
			}
			items = append(items, item)
		}
	} else {
		return nil, fmt.Errorf("batch file must contain a JSON array, JSON object, or NDJSON objects")
	}
	out := make([]ai18n.MessageInput, 0, len(items))
	for _, item := range items {
		tag := item.Tag
		if tag == "" {
			tag = item.Unid
		}
		out = append(out, ai18n.MessageInput{
			Tag: tag, Source: item.Source, Key: item.Key, Context: item.Context,
			Description: item.Description, Namespace: item.Namespace,
			Scope: item.Scope, Translations: item.Translations,
		})
	}
	return out, nil
}

func printAddMetadata(stdout io.Writer, info ai18n.MessageInfo) {
	if info.Key == "" && info.Context == "" && info.Description == "" && info.Namespace == "" && info.Scope == "" {
		return
	}
	_, _ = fmt.Fprintf(stdout, "  metadata:")
	if info.Key != "" {
		_, _ = fmt.Fprintf(stdout, " key=%q", info.Key)
	}
	if info.Context != "" {
		_, _ = fmt.Fprintf(stdout, " context=%q", info.Context)
	}
	if info.Namespace != "" {
		_, _ = fmt.Fprintf(stdout, " namespace=%q", info.Namespace)
	}
	if info.Scope != "" {
		_, _ = fmt.Fprintf(stdout, " scope=%q", info.Scope)
	}
	if info.Description != "" {
		_, _ = fmt.Fprintf(stdout, " description=%q", info.Description)
	}
	_, _ = fmt.Fprintln(stdout)
}

func handleAdd(g globals, args []string, stdinIsTerminal bool, stdin io.Reader, stdout, stderr io.Writer) int {
	var filePath, key, context, description, namespace, scope, batchFile string
	var stdinFlag, interactive, exact, dryRun, noGenerate, noPrompt, jsonOut bool
	var translations translationList
	c := newCommand("add", g, func(fs *flag.FlagSet) {
		fs.Var(&translations, "translation", "translation for a locale as locale=text (repeatable)")
		fs.StringVar(&filePath, "file", "", "read the source message from a UTF-8 file")
		fs.BoolVar(&stdinFlag, "stdin", false, "read the source message verbatim from standard input")
		fs.BoolVar(&interactive, "interactive", false, "prompt for the source message")
		fs.BoolVar(&exact, "exact", false, "keep trailing line ending from --file/--stdin/- input")
		fs.StringVar(&key, "key", "", "stable semantic key (unique)")
		fs.StringVar(&context, "context", "", "disambiguate identical source text")
		fs.StringVar(&description, "description", "", "reviewer/translator note")
		fs.StringVar(&namespace, "namespace", "", "message namespace grouping")
		fs.StringVar(&scope, "scope", "", "message scope: frontend, backend, or shared")
		fs.StringVar(&batchFile, "batch-file", "", "add many messages from a JSON array or NDJSON file")
		fs.BoolVar(&dryRun, "dry-run", false, "preview additions/reuse without writing files")
		fs.BoolVar(&noGenerate, "no-generate", false, "skip refreshing configured codegen targets")
		fs.BoolVar(&noPrompt, "no-prompt", false, "never prompt for missing translations after adding")
		fs.BoolVar(&jsonOut, "json", false, "print results as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if batchFile != "" {
		if len(pos) > 0 || filePath != "" || stdinFlag || interactive || len(translations.values) > 0 ||
			key != "" || context != "" || description != "" || namespace != "" || scope != "" {
			return usageError("add", "--batch-file cannot be combined with source inputs, metadata flags, or --translation", stderr)
		}
		inputs, err := readAddBatchFile(batchFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "ai18n: %s: %v\n", batchFile, err)
			return 1
		}
		report, err := m.AddBatch(inputs, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		if jsonOut {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(report)
			return 0
		}
		prefix := "ai18n: batch"
		if report.DryRun {
			prefix = "ai18n: dry-run batch"
		}
		_, _ = fmt.Fprintf(stdout, "%s total=%d added=%d existing=%d translations=%d\n",
			prefix, report.Total, report.Added, report.Existing, report.Translations)
		if report.DryRun {
			for i, info := range report.Items {
				action := "add"
				if info.Existed {
					action = "reuse"
				}
				_, _ = fmt.Fprintf(stdout, "  [%d] %s %s %q variable=%s", i+1, action, info.Tag, info.Source, info.VarName)
				if info.Key != "" {
					_, _ = fmt.Fprintf(stdout, " key=%q", info.Key)
				}
				if info.Context != "" {
					_, _ = fmt.Fprintf(stdout, " context=%q", info.Context)
				}
				_, _ = fmt.Fprintln(stdout)
			}
		}
		if !noGenerate && !dryRun {
			printGeneratedTargets(m, stdout)
		}
		return 0
	}

	if interactive && jsonOut {
		return usageError("add", "--interactive cannot be combined with --json (use source arguments or --stdin with --json)", stderr)
	}
	if len(pos) > 1 {
		return usageError("add", "add accepts at most one source message argument", stderr)
	}
	hasPositional := len(pos) == 1
	modes := 0
	if hasPositional {
		modes++
	}
	if filePath != "" {
		modes++
	}
	if stdinFlag {
		modes++
	}
	if interactive {
		modes++
	}
	if modes == 0 || modes > 1 {
		return usageError("add", "provide exactly one of: source argument, --file, --stdin, or --interactive", stderr)
	}
	var source string
	switch {
	case hasPositional && pos[0] == "-":
		raw, err := io.ReadAll(stdin)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		source = string(raw)
		if !exact {
			source = stripFinalLineEnding(source)
		}
	case hasPositional:
		source = pos[0]
	case filePath != "":
		raw, err := os.ReadFile(filePath)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		source = string(raw)
		if !exact {
			source = stripFinalLineEnding(source)
		}
	case stdinFlag:
		raw, err := io.ReadAll(stdin)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		source = string(raw)
		if !exact {
			source = stripFinalLineEnding(source)
		}
	case interactive:
		_, _ = fmt.Fprint(stdout, "Enter canonical source message: ")
		reader := bufio.NewReader(stdin)
		line, err := reader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			_, _ = fmt.Fprintln(stderr, "ai18n: no source message entered")
			return 1
		}
		source = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if strings.TrimSpace(source) == "" {
			_, _ = fmt.Fprintln(stderr, "ai18n: no source message entered")
			return 1
		}
	}
	info, err := m.AddMessageWithOptions(ai18n.MessageInput{
		Source: source, Key: key, Context: context, Description: description,
		Namespace: namespace, Scope: scope, Translations: translations.values,
	}, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(info)
		return 0
	}
	if dryRun {
		if info.Existed {
			_, _ = fmt.Fprintf(stdout, "ai18n: would reuse existing message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
		} else {
			_, _ = fmt.Fprintf(stdout, "ai18n: would add message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
			_, _ = fmt.Fprintf(stdout, "  Go usage: i18n.M(i18n.%s)\n", info.VarName)
		}
		printAddMetadata(stdout, info)
		for _, locale := range translations.sortedLocales() {
			_, _ = fmt.Fprintf(stdout, "ai18n: would set %s translation for %s\n", locale, info.Tag)
		}
		return 0
	}
	if info.Existed {
		_, _ = fmt.Fprintf(stdout, "ai18n: existing message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
	} else {
		_, _ = fmt.Fprintf(stdout, "ai18n: added message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
		_, _ = fmt.Fprintf(stdout, "  Go usage: i18n.M(i18n.%s)\n", info.VarName)
		if len(translations.values) == 0 {
			_, _ = fmt.Fprintf(stdout, "  translate: ain set %s --source %q --text \"translation\"\n", translationHintLocale(m), info.Source)
		}
	}
	printAddMetadata(stdout, info)
	for _, locale := range translations.sortedLocales() {
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for %s\n", locale, info.Tag)
	}
	if stdinIsTerminal && len(translations.values) == 0 && !interactive && !noPrompt {
		promptTranslations(m, info.Source, stdin, stdout, stderr)
	}
	if !noGenerate {
		printGeneratedTargets(m, stdout)
	}
	return 0
}

func handleSet(g globals, args []string, stdout, stderr io.Writer) int {
	var source, key, context, text, tag string
	var jsonOut bool
	c := newCommand("set", g, func(fs *flag.FlagSet) {
		fs.StringVar(&source, "source", "", "canonical source message")
		fs.StringVar(&key, "key", "", "semantic message key")
		fs.StringVar(&tag, "tag", "", "stable tag/UNID (3ehj or 3ehj)")
		fs.StringVar(&context, "context", "", "narrow --source by context")
		fs.StringVar(&text, "text", "", "translated text")
		fs.BoolVar(&jsonOut, "json", false, "print the result as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	hasKey := strings.TrimSpace(key) != ""
	hasTag := strings.TrimSpace(tag) != ""
	hasSource := strings.TrimSpace(source) != ""
	usage := "usage: ai18n set <locale> --source <text> --text <text>\n" +
		"       ai18n set <locale> --source <text> --context <context> --text <text>\n" +
		"       ai18n set <locale> --key <key> --text <text>\n" +
		"       ai18n set <locale> --tag <UNID> --text <text>"
	selectors := 0
	if hasTag {
		selectors++
	}
	if hasKey {
		selectors++
	}
	if hasSource {
		selectors++
	}
	valid := len(pos) == 1 && strings.TrimSpace(pos[0]) != "" && strings.TrimSpace(text) != "" && selectors == 1
	if hasTag {
		valid = valid && !hasKey && !hasSource && strings.TrimSpace(context) == ""
	}
	if hasKey {
		valid = valid && !hasTag && strings.TrimSpace(context) == ""
	}
	if !valid {
		return usageError("set", usage, stderr)
	}
	locale := strings.TrimSpace(pos[0])
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if err := m.SetTranslationFor(locale, ai18n.MessageSelector{Source: source, Key: key, Context: context, Tag: tag}, text); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		report := setCLIReport{Locale: locale, Tag: strings.TrimSpace(tag), Key: strings.TrimSpace(key), Source: source, Context: strings.TrimSpace(context), Text: text, Updated: true}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	switch {
	case hasTag:
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for tag %s\n", locale, strings.TrimSpace(tag))
	case hasKey:
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for key %q\n", locale, strings.TrimSpace(key))
	default:
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for %q\n", locale, source)
	}
	return 0
}

// setCLIReport is the machine-readable report emitted by `ain set --json`.
type setCLIReport struct {
	Locale  string `json:"locale"`
	Tag     string `json:"tag,omitempty"`
	Key     string `json:"key,omitempty"`
	Source  string `json:"source,omitempty"`
	Context string `json:"context,omitempty"`
	Text    string `json:"text"`
	Updated bool   `json:"updated"`
}

func handleSearch(g globals, args []string, stdout, stderr io.Writer) int {
	var locale string
	var jsonOut bool
	var limit int
	c := newCommand("search", g, func(fs *flag.FlagSet) {
		fs.StringVar(&locale, "locale", "", "restrict translation matching to this locale")
		fs.IntVar(&limit, "limit", 0, "maximum number of results (0 = unlimited)")
		fs.BoolVar(&jsonOut, "json", false, "print results as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("search", "usage: ai18n search <query> [--locale <locale>] [--limit <n>] [--json]", stderr)
	}
	if limit < 0 {
		return usageError("search", "--limit must be non-negative", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	results, err := m.Search(pos[0], locale)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	if jsonOut {
		if results == nil {
			results = []ai18n.SearchResult{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(results)
		return 0
	}
	if len(results) == 0 {
		_, _ = fmt.Fprintln(stdout, "ai18n: no matches")
		return 0
	}
	for _, r := range results {
		line := r.Tag + "\t" + r.Variable + "\t" + r.Source
		if r.Locale != "" {
			line += "\t" + r.Locale + ": " + r.Text
		}
		_, _ = fmt.Fprintln(stdout, line)
	}
	return 0
}

func handleUpdate(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut, quiet bool
	c := newCommand("update", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the update report and generated paths as JSON")
		fs.BoolVar(&quiet, "quiet", false, "print only the update summary line (with --json, emit compact JSON without generated paths)")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("update", "update does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.Update()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if quiet {
			if report.Added == nil {
				report.Added = map[string]int{}
			}
			if err := writeJSON(stdout, report); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		if err := writeJSON(stdout, makeUpdateCLIReport(m, report)); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintln(stdout, updateSummaryLine(report))
	if !quiet {
		printGeneratedTargets(m, stdout)
	}
	return 0
}

// updateSummaryLine formats the human update summary shared by update and
// watch, including the changed-file count and a provenance-only note when
// every changed file differs only in its generated provenance version token.
func updateSummaryLine(report ai18n.UpdateReport) string {
	line := fmt.Sprintf("ai18n: updated manifest messages=%d usages=%d vars=%d new_tags=%v changed=%d",
		report.Messages, report.Usages, report.Vars, report.Added, report.Changed)
	if report.ProvenanceOnly {
		line += " (provenance version header only)"
	}
	return line
}

// updateCLIReport is the machine-readable report emitted by `ain update --json`
// and by each `ain watch --json` event.
type updateCLIReport struct {
	ai18n.UpdateReport
	Generated []string `json:"generated"`
}

func makeUpdateCLIReport(m *ai18n.Manager, report ai18n.UpdateReport) updateCLIReport {
	generated := []string{}
	if p := m.Paths().GoOutput; p != "" {
		generated = append(generated, p)
	}
	for _, target := range m.CodegenTargets {
		generated = append(generated, resolveAgainstRoot(m.Root, target.Output))
	}
	if report.Added == nil {
		report.Added = map[string]int{}
	}
	return updateCLIReport{UpdateReport: report, Generated: generated}
}

func handleCheck(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut, verbose bool
	maxUnused := -1
	c := newCommand("check", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the CheckReport as JSON")
		fs.IntVar(&maxUnused, "max-unused", -1, "fail when unused messages exceed this count (0 fails on any unused)")
		fs.BoolVar(&verbose, "verbose", false, "show per-entry stale location details in human output")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("check", "check does not take positional arguments", stderr)
	}
	if maxUnused < -1 {
		return usageError("check", "--max-unused must be non-negative", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if maxUnused >= 0 {
		v := maxUnused
		m.UnusedThreshold = &v
	}
	report, err := m.Check()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if report.Violations == nil {
			report.Violations = []string{}
		}
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		if len(report.Violations) > 0 {
			return 1
		}
		return 0
	}
	if len(report.Violations) > 0 {
		display := report.Violations
		if !verbose && report.StaleLocations > 1 {
			// Collapse large stale-location lists into one actionable summary;
			// JSON output and --verbose retain the per-entry details.
			display = make([]string, 0, len(report.Violations)-report.StaleLocations+1)
			for _, violation := range report.Violations {
				if strings.HasPrefix(violation, "manifest locations stale for ") {
					continue
				}
				display = append(display, violation)
			}
			summary := fmt.Sprintf("manifest has %d stale location entries (run \"ain update\")", report.StaleLocations)
			display = append([]string{summary}, display...)
		}
		_, _ = fmt.Fprintf(stderr, "ai18n: FAIL (%d)\n", len(report.Violations))
		for i, line := range display {
			if i >= 80 {
				break
			}
			_, _ = fmt.Fprintln(stderr, "  - "+line)
		}
		if report.MissingHints {
			_, _ = fmt.Fprintln(stderr, `hint: run 'ain missing' to list untranslated sources, then 'ain set <locale> --source "<Source>" --text "<translation>"'`)
		}
		return 1
	}
	if len(m.FrontendSourceDirs) > 0 {
		_, _ = fmt.Fprintf(stdout, "ai18n: ok locales=%s messages=%d vars=%d usages=%d frontend_usages=%d frontend_dynamic_usages=%d frontend_used=%d used=%d unused_entries=%d\n",
			strings.Join(report.Locales, ","), report.Messages, report.Vars, report.Usages,
			report.FrontendUsages, report.FrontendDynamicUsages, report.FrontendUsed, report.Used, report.Unused)
	} else {
		_, _ = fmt.Fprintf(stdout, "ai18n: ok locales=%s messages=%d vars=%d usages=%d unused_entries=%d\n",
			strings.Join(report.Locales, ","), report.Messages, report.Vars, report.Usages, report.Unused)
	}
	return 0
}

func handleGenerate(g globals, args []string, stdout, stderr io.Writer) int {
	var language, output, pkg, namespace, class, locale, template, runtimeImport, messageNamespace, messageScope, messageKeys, messageKeysFile string
	var jsonOut bool
	c := newCommand("generate", g, func(fs *flag.FlagSet) {
		fs.StringVar(&language, "language", "", "target language")
		fs.StringVar(&output, "out", "", "output path relative to root")
		fs.StringVar(&output, "output", "", "alias for --out")
		fs.StringVar(&pkg, "package", "", "package name for go/java/kotlin")
		fs.StringVar(&namespace, "namespace", "", "namespace for php/csharp")
		fs.StringVar(&class, "class", "", "class name for php/java/csharp/kotlin")
		fs.StringVar(&locale, "locale", "", "target locale for language-specific targets (locale_json/locale_json_keyed/markdown)")
		fs.StringVar(&template, "template", "", "template path for markdown/template target")
		fs.StringVar(&runtimeImport, "runtime-import", "", "vue target: module specifier of shared generated vue_runtime to re-export")
		fs.StringVar(&messageNamespace, "message-namespace", "", "filter generated messages by namespace (comma-separated names/globs)")
		fs.StringVar(&messageScope, "message-scope", "", "filter generated messages by scope: frontend, backend, or shared (shared included, unset excluded)")
		fs.StringVar(&messageKeys, "message-keys", "", "filter generated messages by semantic key or tag (comma-separated names/globs)")
		fs.StringVar(&messageKeysFile, "message-keys-file", "", "read message_keys filter patterns from a file relative to project root (one per line or comma-separated)")
		fs.BoolVar(&jsonOut, "json", false, "print generated paths as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("generate", "generate does not take positional arguments", stderr)
	}
	if strings.TrimSpace(messageKeys) != "" && strings.TrimSpace(messageKeysFile) != "" {
		return usageError("generate", "--message-keys and --message-keys-file cannot be used together", stderr)
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if language != "" {
		if strings.TrimSpace(output) == "" {
			return usageError("generate", "--out is required with --language", stderr)
		}
		path, err := m.Generate(ai18n.CodegenOptions{
			Language: language, Output: output, Package: pkg, Namespace: namespace, Class: class, Locale: locale, Template: template,
			RuntimeImport: runtimeImport, MessageNamespace: messageNamespace, MessageScope: messageScope, MessageKeys: messageKeys, MessageKeysFile: messageKeysFile,
		})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		if jsonOut {
			report := generateCLIReport{Language: strings.ToLower(strings.TrimSpace(language)), Generated: []string{path}}
			if err := writeJSON(stdout, report); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n", strings.ToLower(language), path)
		return 0
	}
	if len(m.CodegenTargets) == 0 && m.Paths().GoOutput == "" {
		_, _ = fmt.Fprintf(stderr, "ai18n: no generate targets configured in %s\n", configPath)
		return 1
	}
	paths, err := m.GenerateAll()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if paths == nil {
			paths = []string{}
		}
		if err := writeJSON(stdout, generateCLIReport{Generated: paths}); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	printGeneratedAll(m, paths, stdout)
	return 0
}

// generateCLIReport is the machine-readable report emitted by
// `ain generate --json`.
type generateCLIReport struct {
	Language  string   `json:"language,omitempty"`
	Generated []string `json:"generated"`
}

func handleMissing(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("missing", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print missing translations as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("missing", "missing does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	items, err := m.Missing()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if items == nil {
			items = []ai18n.MissingTranslation{}
		}
		raw, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
	} else {
		for _, item := range items {
			_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", item.Locale, item.Tag, item.Source)
		}
	}
	_, _ = fmt.Fprintf(stderr, "ai18n: %d missing translation(s); set with: ain set <locale> --source \"<Source>\" --text \"<translation>\"\n", len(items))
	return 0
}

func handleDoctor(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("doctor", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the DoctorReport as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("doctor", "doctor does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report := m.Doctor()
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		if report.OK {
			return 0
		}
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "ai18n: doctor")
	_, _ = fmt.Fprintf(stdout, "  version: %s\n", report.Version)
	_, _ = fmt.Fprintf(stdout, "  manifest: %s\n", report.Manifest)
	if report.SchemaVersion != 0 || report.Seed != "" || report.SourceLocale != "" {
		_, _ = fmt.Fprintf(stdout, "  schema: %d seed=%s profile=%s primary=%s\n", report.SchemaVersion, ai18n.DisplaySeed(report.Seed), seedProfileLabel(report.SeedProfile), report.SourceLocale)
	}
	_, _ = fmt.Fprintf(stdout, "  catalog: messages=%d vars=%d usages=%d unused=%d\n", report.Messages, report.Vars, report.Usages, report.Unused)
	if len(report.Locales) > 0 {
		_, _ = fmt.Fprintf(stdout, "  locales: %s\n", strings.Join(report.Locales, ","))
	}
	if report.LocationsDB == "" {
		_, _ = fmt.Fprintln(stdout, "  locations: disabled")
	} else if report.LocationsDBExists {
		_, _ = fmt.Fprintf(stdout, "  locations: %s (present; optional local index)\n", report.LocationsDB)
	} else {
		_, _ = fmt.Fprintf(stdout, "  locations: %s (absent; optional local index)\n", report.LocationsDB)
	}
	if report.OK {
		_, _ = fmt.Fprintln(stdout, "  check: ok")
	} else {
		_, _ = fmt.Fprintf(stdout, "  check: %d violation(s)\n", len(report.Violations))
		for _, v := range report.Violations {
			_, _ = fmt.Fprintf(stdout, "    - %s\n", v)
		}
	}
	if len(report.Hints) > 0 {
		_, _ = fmt.Fprintln(stdout, "  hints:")
		for _, h := range report.Hints {
			_, _ = fmt.Fprintf(stdout, "    - %s\n", h)
		}
	}
	if report.OK {
		return 0
	}
	return 1
}

type migrateLeaf struct {
	Source       string            `json:"source"`
	Key          string            `json:"key,omitempty"`
	Context      string            `json:"context,omitempty"`
	Description  string            `json:"description,omitempty"`
	Namespace    string            `json:"namespace,omitempty"`
	Scope        string            `json:"scope,omitempty"`
	Translations map[string]string `json:"translations,omitempty"`
}

func decodeJSONRaw(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

func flattenLegacyCatalog(prefix string, raw []byte, defaultNamespace string, out *[]ai18n.MessageInput) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return fmt.Errorf("empty value")
	}
	if trimmed[0] == '"' {
		var source string
		if err := decodeJSONRaw(trimmed, &source); err != nil {
			return err
		}
		if strings.TrimSpace(prefix) == "" {
			return fmt.Errorf("root catalog must be a JSON object of key -> text")
		}
		*out = append(*out, ai18n.MessageInput{Source: source, Key: prefix, Namespace: defaultNamespace})
		return nil
	}
	if trimmed[0] != '{' {
		return fmt.Errorf("entry %q: expected a string or object, got %s", prefix, string(trimmed[:1]))
	}
	var obj map[string]json.RawMessage
	if err := decodeJSONRaw(trimmed, &obj); err != nil {
		return err
	}
	// A leaf metadata object has a string "source" and only allowed metadata fields.
	if rawSource, ok := obj["source"]; ok && bytes.TrimSpace(rawSource)[0] == '"' {
		allowed := map[string]bool{"source": true, "key": true, "context": true, "description": true, "namespace": true, "scope": true, "translations": true}
		leaf := true
		for k := range obj {
			if !allowed[k] {
				leaf = false
				break
			}
		}
		if leaf {
			var item migrateLeaf
			if err := decodeJSONRaw(trimmed, &item); err != nil {
				return fmt.Errorf("entry %q: %w", prefix, err)
			}
			key := item.Key
			if key == "" {
				key = prefix
			}
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("entry at root: missing key")
			}
			ns := item.Namespace
			if ns == "" {
				ns = defaultNamespace
			}
			*out = append(*out, ai18n.MessageInput{
				Source: item.Source, Key: key, Context: item.Context,
				Description: item.Description, Namespace: ns, Scope: item.Scope,
				Translations: item.Translations,
			})
			return nil
		}
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		child := k
		if prefix != "" {
			child = prefix + "." + k
		}
		if err := flattenLegacyCatalog(child, obj[k], defaultNamespace, out); err != nil {
			return err
		}
	}
	return nil
}

func loadNamespaceMapping(filePath string) (map[string]string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	mapping := map[string]string{}
	if err := json.Unmarshal(raw, &mapping); err != nil {
		return nil, fmt.Errorf("expected a JSON object mapping semantic keys/globs to namespaces: %w", err)
	}
	for key, namespace := range mapping {
		if strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("mapping key must not be empty")
		}
		if strings.TrimSpace(namespace) == "" {
			return nil, fmt.Errorf("mapping for %q has an empty namespace", key)
		}
		if _, err := path.Match(key, "key"); err != nil {
			return nil, fmt.Errorf("invalid mapping pattern %q: %w", key, err)
		}
	}
	return mapping, nil
}

func applyNamespaceMapping(inputs []ai18n.MessageInput, mapping map[string]string) {
	patterns := make([]string, 0, len(mapping))
	for pattern := range mapping {
		patterns = append(patterns, pattern)
	}
	sort.Slice(patterns, func(i, j int) bool {
		if len(patterns[i]) != len(patterns[j]) {
			return len(patterns[i]) > len(patterns[j])
		}
		return patterns[i] < patterns[j]
	})
	for i := range inputs {
		if strings.TrimSpace(inputs[i].Namespace) != "" {
			continue
		}
		key := strings.TrimSpace(inputs[i].Key)
		if key == "" {
			continue
		}
		if namespace, ok := mapping[key]; ok {
			inputs[i].Namespace = namespace
			continue
		}
		for _, pattern := range patterns {
			if matched, err := path.Match(pattern, key); err == nil && matched {
				inputs[i].Namespace = mapping[pattern]
				break
			}
		}
	}
}

func writeMigrationMappingFile(outPath string, report ai18n.AddBatchReport) error {
	keyToTag := map[string]string{}
	keyToVariable := map[string]string{}
	for _, mapping := range report.Mappings {
		keyToTag[mapping.Key] = mapping.Tag
		keyToVariable[mapping.Key] = mapping.Variable
	}
	payload := struct {
		SchemaVersion int                    `json:"schema_version"`
		KeyToTag      map[string]string      `json:"key_to_tag"`
		KeyToVariable map[string]string      `json:"key_to_variable"`
		Mappings      []ai18n.MessageMapping `json:"mappings"`
	}{
		SchemaVersion: 1,
		KeyToTag:      keyToTag,
		KeyToVariable: keyToVariable,
		Mappings:      report.Mappings,
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(outPath, raw, 0o644)
}

func handleMigrate(g globals, args []string, stdout, stderr io.Writer) int {
	var dryRun, noGenerate, jsonOut bool
	var namespace, scope, namespaceFrom, mappingOut string
	c := newCommand("migrate", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&dryRun, "dry-run", false, "preview mapping without writing files")
		fs.BoolVar(&noGenerate, "no-generate", false, "skip refreshing configured codegen targets")
		fs.BoolVar(&jsonOut, "json", false, "print the migration report as JSON")
		fs.StringVar(&namespace, "namespace", "", "default namespace for imported messages")
		fs.StringVar(&namespaceFrom, "namespace-from", "", "JSON map of key/glob -> namespace")
		fs.StringVar(&scope, "scope", "", "default scope for imported messages: frontend, backend, or shared")
		fs.StringVar(&mappingOut, "mapping-out", "", "write key -> tag/variable mapping JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("migrate", "usage: ai18n migrate <legacy.json> [--dry-run] [--no-generate] [--namespace <name>] [--namespace-from <map.json>] [--scope <scope>] [--mapping-out <path>] [--json]", stderr)
	}
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope != "" && scope != "frontend" && scope != "backend" && scope != "shared" {
		return usageError("migrate", "--scope must be frontend, backend, or shared", stderr)
	}
	legacyPath := pos[0]
	raw, err := os.ReadFile(legacyPath)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: legacy catalog must be a JSON object of key -> text\n", legacyPath)
		return 1
	}
	var inputs []ai18n.MessageInput
	if err := flattenLegacyCatalog("", raw, strings.TrimSpace(namespace), &inputs); err != nil {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: %v\n", legacyPath, err)
		return 1
	}
	if scope != "" {
		for i := range inputs {
			if strings.TrimSpace(inputs[i].Scope) == "" {
				inputs[i].Scope = scope
			}
		}
	}
	if strings.TrimSpace(namespaceFrom) != "" {
		mapping, err := loadNamespaceMapping(namespaceFrom)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "ai18n: --namespace-from %s: %v\n", namespaceFrom, err)
			return 1
		}
		applyNamespaceMapping(inputs, mapping)
	}
	if len(inputs) == 0 {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: no messages found\n", legacyPath)
		return 1
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.AddBatch(inputs, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if strings.TrimSpace(mappingOut) != "" {
		if err := writeMigrationMappingFile(mappingOut, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return 0
	}
	verb := "migrated"
	if dryRun {
		verb = "dry-run migrate"
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: %s %s total=%d added=%d existing=%d translations=%d\n",
		verb, legacyPath, report.Total, report.Added, report.Existing, report.Translations)
	if len(report.SourceCollisions) > 0 {
		conflictGroups := 0
		for _, group := range report.SourceCollisions {
			if len(group.Conflicts) > 0 {
				conflictGroups++
			}
		}
		_, _ = fmt.Fprintf(stdout, "  source_collisions=%d translation_conflict_groups=%d\n", len(report.SourceCollisions), conflictGroups)
	}
	if strings.TrimSpace(mappingOut) != "" {
		_, _ = fmt.Fprintf(stdout, "  mapping_out=%s\n", mappingOut)
	}
	for i, info := range report.Items {
		action := "added"
		if info.Existed {
			action = "reused"
		}
		_, _ = fmt.Fprintf(stdout, "  [%d] %s -> %s %s variable=%s (%s)\n",
			i+1, inputs[i].Key, info.Tag, strconv.Quote(info.Source), info.VarName, action)
	}
	if !noGenerate && !dryRun {
		printGeneratedTargets(m, stdout)
	}
	return 0
}

func handleConvert(g globals, args []string, stdout, stderr io.Writer) int {
	var to, layout, stripPrefix, seed, renameMap, scope string
	var replace, dryRun, jsonOut bool
	c := newCommand("convert", g, func(fs *flag.FlagSet) {
		fs.StringVar(&to, "to", "", "target locale format: i18n or json")
		fs.StringVar(&layout, "layout", "", ".i18n layout: bundle (default) or split")
		fs.StringVar(&stripPrefix, "strip-tag-prefix", "", "legacy tag prefix to strip (default manifest tag_prefix)")
		fs.StringVar(&seed, "seed", "", "adopt a legacy catalog seed when the manifest has no seed")
		fs.StringVar(&scope, "scope", "", "assign a default scope (frontend/backend/shared) to messages with unset scope")
		fs.StringVar(&renameMap, "rename-map", "", "write old_tag -> new_tag/new_variable mapping JSON (relative to root)")
		fs.BoolVar(&replace, "replace", false, "remove old locale source files after writing")
		fs.BoolVar(&dryRun, "dry-run", false, "preview without writing files")
		fs.BoolVar(&jsonOut, "json", false, "print conversion report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("convert", "convert does not take positional arguments", stderr)
	}
	if strings.TrimSpace(to) == "" {
		return usageError("convert", "usage: ai18n convert --to <i18n|json> [--layout bundle|split] [--replace] [--dry-run] [--json]", stderr)
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.ConvertWithOptions(ai18n.ConvertOptions{
		To: to, Layout: layout, StripTagPrefix: stripPrefix, Seed: seed, Scope: scope, RenameMap: renameMap, Replace: replace, DryRun: dryRun,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if !dryRun && configPath != "" {
		if _, statErr := os.Stat(configPath); statErr == nil {
			if cfg, loadErr := ai18n.LoadConfig(configPath); loadErr == nil {
				cfg.LocaleFormat = report.To
				if report.To == "i18n" {
					cfg.LocaleLayout = report.Layout
				} else {
					cfg.LocaleLayout = ""
				}
				if report.Seed != "" {
					cfg.Seed = report.Seed
				}
				if saveErr := ai18n.SaveConfig(configPath, cfg); saveErr != nil {
					_, _ = fmt.Fprintln(stderr, "ai18n:", saveErr)
					return 1
				}
			}
		}
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: convert to=%s", report.To)
	if report.Layout != "" {
		_, _ = fmt.Fprintf(stdout, " layout=%s", report.Layout)
	}
	_, _ = fmt.Fprintf(stdout, " messages=%d locales=%s dry_run=%v\n", report.Messages, strings.Join(report.Locales, ","), report.DryRun)
	if report.StrippedTagPrefix != "" {
		_, _ = fmt.Fprintf(stdout, "  stripped_tag_prefix=%q\n", report.StrippedTagPrefix)
	}
	if report.AdoptedSeed != "" {
		_, _ = fmt.Fprintf(stdout, "  adopted_seed=%q\n", report.AdoptedSeed)
	}
	if report.AssignedScope != "" {
		_, _ = fmt.Fprintf(stdout, "  assigned_scope=%q\n", report.AssignedScope)
	}
	if report.RenameMap != "" {
		_, _ = fmt.Fprintf(stdout, "  rename_map=%s\n", report.RenameMap)
	}
	for _, path := range report.Outputs {
		_, _ = fmt.Fprintf(stdout, "  output: %s\n", path)
	}
	for _, path := range report.Removed {
		_, _ = fmt.Fprintf(stdout, "  removed: %s\n", path)
	}
	return 0
}

func handleExport(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("export", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the export report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 1 {
		return usageError("export", "export accepts at most one output path", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	path := "translations.csv"
	if strings.TrimSpace(m.TableOutput) != "" {
		path = m.TableOutput
	}
	if len(pos) == 1 && pos[0] != "" {
		path = pos[0]
	}
	report, err := m.ExportTable(path)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if report.Locales == nil {
			report.Locales = []string{}
		}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: exported table %s rows=%d locales=%s\n",
		report.Path, report.Rows, strings.Join(report.Locales, ","))
	return 0
}

func handleImport(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("import", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the import report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("import", "import requires exactly one table path", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.ImportTable(pos[0])
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if report.Locales == nil {
			report.Locales = []string{}
		}
		if report.IgnoredColumns == nil {
			report.IgnoredColumns = []string{}
		}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: imported table %s rows=%d changed=%d locales=%s",
		report.Path, report.Rows, report.Changed, strings.Join(report.Locales, ","))
	if len(report.IgnoredColumns) > 0 {
		_, _ = fmt.Fprintf(stdout, " ignored_columns=%s", strings.Join(report.IgnoredColumns, ","))
	}
	_, _ = fmt.Fprintln(stdout)
	return 0
}

func handleScan(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut, strict bool
	c := newCommand("scan", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the ScanReport as JSON")
		fs.BoolVar(&strict, "strict", false, "treat warnings as failures")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("scan", "scan does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.Scan()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
	} else {
		_, _ = fmt.Fprintf(stdout, "ai18n: scan files=%d errors=%d warnings=%d ignored=%d\n",
			report.Files, len(report.Errors), len(report.Warnings), report.Ignored)
		for _, finding := range report.Errors {
			_, _ = fmt.Fprintln(stdout, "  "+ai18n.FormatScanFinding(finding))
		}
		for _, finding := range report.Warnings {
			_, _ = fmt.Fprintln(stdout, "  "+ai18n.FormatScanFinding(finding))
		}
	}
	if len(report.Errors) > 0 || (strict && len(report.Warnings) > 0) {
		return 1
	}
	return 0
}

func handleLocations(g globals, args []string, stdout, stderr io.Writer) int {
	var tag, variable, source, file string
	var jsonOut bool
	c := newCommand("locations", g, func(fs *flag.FlagSet) {
		fs.StringVar(&tag, "tag", "", "filter by exact tag")
		fs.StringVar(&variable, "variable", "", "filter by exact generated variable name or key:<semantic-key>")
		fs.StringVar(&source, "source", "", "filter by source text substring")
		fs.StringVar(&file, "file", "", "filter by file path substring")
		fs.BoolVar(&jsonOut, "json", false, "print rows as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("locations", "locations does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	rows, err := m.Locations(ai18n.LocationFilter{Tag: tag, Variable: variable, Source: source, File: file})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		raw, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		return 0
	}
	for _, row := range rows {
		_, _ = fmt.Fprintf(stdout, "%s:%d\t%d-%d\t%s\t%s\t%s\n",
			row.File, row.Line, row.StartByte, row.EndByte, row.Tag, row.Variable, row.Source)
	}
	_, _ = fmt.Fprintf(stderr, "ai18n: %d location(s)\n", len(rows))
	return 0
}

func handleWatch(g globals, args []string, stdout, stderr io.Writer) int {
	var intervalText string
	var once, jsonOut bool
	c := newCommand("watch", g, func(fs *flag.FlagSet) {
		fs.StringVar(&intervalText, "interval", "", "polling interval (for example 2s; allowed 100ms..24h)")
		fs.BoolVar(&once, "once", false, "run one update and exit")
		fs.BoolVar(&jsonOut, "json", false, "emit update reports as JSON objects (one per line when watching)")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("watch", "watch does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	interval := m.WatchInterval
	if strings.TrimSpace(intervalText) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(intervalText))
		if err != nil || ai18n.ValidateWatchInterval(d) != nil {
			return usageError("watch", "--interval must be a duration in 100ms..24h (for example 2s)", stderr)
		}
		interval = d
	}
	onChange := func(report ai18n.UpdateReport) {
		if jsonOut {
			if err := writeJSON(stdout, makeUpdateCLIReport(m, report)); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			}
			return
		}
		_, _ = fmt.Fprintln(stdout, updateSummaryLine(report))
	}
	if once {
		report, err := m.Update()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		onChange(report)
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := m.Watch(ctx, interval, onChange); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	return 0
}

func handleStatus(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("status", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the status as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("status", "status does not take positional arguments", stderr)
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	paths := m.Paths()
	locales, err := m.Locales()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	missing, err := m.Missing()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	report, err := m.Check()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	missingByLocale := map[string]int{}
	for _, item := range missing {
		missingByLocale[item.Locale]++
	}
	type statusReport struct {
		Root                   string         `json:"root"`
		Config                 string         `json:"config,omitempty"`
		Manifest               string         `json:"manifest"`
		Seed                   string         `json:"seed"`
		SeedDisplay            string         `json:"seed_display"`
		SeedKind               string         `json:"seed_kind"`
		SeedProfile            string         `json:"seed_profile"`
		SeedMinLength          int            `json:"seed_min_length"`
		SeedMaxLength          int            `json:"seed_max_length"`
		SeedChecksum           bool           `json:"seed_checksum"`
		SeedReadability        bool           `json:"seed_readability"`
		SeedCryptographic      bool           `json:"seed_cryptographic"`
		GeneratorVersion       string         `json:"generator_version"`
		GeneratorVersionSource string         `json:"generator_version_source"`
		CLIVersion             string         `json:"cli_version,omitempty"`
		GeneratedVersionPinned bool           `json:"generated_version_pinned"`
		PrimaryLocale          string         `json:"primary_locale"`
		Locales                []string       `json:"locales"`
		Messages               int            `json:"messages"`
		Missing                map[string]int `json:"missing"`
		MissingTotal           int            `json:"missing_total"`
		Violations             []string       `json:"violations"`
		OK                     bool           `json:"ok"`
	}
	configShown := ""
	if _, statErr := os.Stat(configPath); statErr == nil {
		configShown = configPath
	}
	statusSeed := readManifestSeed(paths.Manifest)
	statusSeedInfo := ai18n.InspectSeed(statusSeed)
	statusGeneratorVersion, statusVersionSource := m.GeneratorVersionInfo()
	status := statusReport{
		Root:                   *c.root,
		Config:                 configShown,
		Manifest:               paths.Manifest,
		Seed:                   statusSeed,
		SeedDisplay:            ai18n.DisplaySeed(statusSeed),
		SeedKind:               statusSeedInfo.Kind,
		SeedProfile:            statusSeedInfo.Profile,
		SeedMinLength:          statusSeedInfo.MinLength,
		SeedMaxLength:          statusSeedInfo.MaxLength,
		SeedChecksum:           statusSeedInfo.Checksum,
		SeedReadability:        statusSeedInfo.Readability,
		SeedCryptographic:      statusSeedInfo.Cryptographic,
		GeneratorVersion:       statusGeneratorVersion,
		GeneratorVersionSource: statusVersionSource,
		CLIVersion:             m.CLIVersion,
		GeneratedVersionPinned: m.GeneratedVersionPinned,
		PrimaryLocale:          m.ResolveSourceLocale(),
		Locales:                locales,
		Messages:               report.Messages,
		Missing:                missingByLocale,
		MissingTotal:           len(missing),
		Violations:             report.Violations,
		OK:                     len(report.Violations) == 0,
	}
	if status.Locales == nil {
		status.Locales = []string{}
	}
	if status.Violations == nil {
		status.Violations = []string{}
	}
	if jsonOut {
		raw, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: status messages=%d locales=%d missing=%d violations=%d\n",
		status.Messages, len(status.Locales), status.MissingTotal, len(status.Violations))
	_, _ = fmt.Fprintf(stdout, "  manifest=%s seed=%s profile=%s primary=%s\n", status.Manifest, ai18n.DisplaySeed(status.Seed), seedProfileLabel(status.SeedProfile), status.PrimaryLocale)
	_, _ = fmt.Fprintf(stdout, "  locales=%s\n", strings.Join(status.Locales, ","))
	if len(missingByLocale) == 0 {
		_, _ = fmt.Fprintln(stdout, "  missing: none")
	} else {
		parts := make([]string, 0, len(missingByLocale))
		for locale, count := range missingByLocale {
			parts = append(parts, fmt.Sprintf("%s=%d", locale, count))
		}
		sort.Strings(parts)
		_, _ = fmt.Fprintf(stdout, "  missing: %s\n", strings.Join(parts, " "))
	}
	if status.OK {
		_, _ = fmt.Fprintln(stdout, "  check: ok")
	} else {
		_, _ = fmt.Fprintf(stdout, "  check: %d violation(s); run 'ain check'\n", len(status.Violations))
	}
	return 0
}

const bashCompletionScript = `# bash completion for ain
_ain_completions() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  local commands="init new-locale add set search update check generate missing scan locations watch status doctor migrate convert export import completion version help"
  local global_flags="--root --config --help"
  if [[ ${COMP_CWORD} -eq 1 ]]; then
    COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
  elif [[ "${COMP_WORDS[1]}" == "completion" && ${COMP_CWORD} -eq 2 ]]; then
    COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "${cur}") )
  else
    COMPREPLY=( $(compgen -W "${global_flags}" -- "${cur}") )
  fi
}
complete -F _ain_completions ain
`

const zshCompletionScript = `#compdef ain
_ain() {
  local -a commands
  commands=(
    'init:Create config, manifest and primary locale'
    'new-locale:Create an empty locale file'
    'add:Add a canonical source message'
    'set:Set a translation by source, context, semantic key, or tag/UNID'
    'search:Search messages by tag/UNID, key, source, or translation'
    'update:Refresh locations, scaffolds and generated files'
    'check:Validate catalog, translations and generated files'
    'generate:Generate the Go MessageKey file and configured targets'
    'missing:List untranslated messages'
    'scan:Scan for hardcoded user-facing copy'
    'locations:Query the SQLite variable-location index'
    'watch:Watch sources and refresh incrementally'
    'status:Summarize catalog status'
    'doctor:Diagnose catalog health and workflow hints'
    'migrate:Import a legacy nested JSON catalog'
    'convert:Convert locale format/layout and migrate legacy tag prefixes'
    'export:Export a CSV/TSV translation table'
    'import:Import a CSV/TSV translation table'
    'completion:Print shell completion'
    'version:Print the version'
    'help:Show help'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
  else
    _arguments '--root[project root directory]:dir:_files -/' '--config[project config file]:file:_files' '--help[show help]'
  fi
}
_ain "$@"
`

const fishCompletionScript = `# fish completion for ain
complete -c ain -f -n '__fish_use_subcommand' -a 'init new-locale add set search update check generate missing scan locations watch status doctor migrate convert export import completion version help'
complete -c ain -l root -r -d 'Project root directory'
complete -c ain -l config -r -d 'Project config file'
complete -c ain -l help -s h -d 'Show help'
complete -c ain -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish powershell'
`

const powershellCompletionScript = `# PowerShell completion for ain
Register-ArgumentCompleter -Native -CommandName ain -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('init', 'new-locale', 'add', 'set', 'search', 'update', 'check', 'generate', 'missing', 'scan', 'locations', 'watch', 'status', 'doctor', 'migrate', 'convert', 'export', 'import', 'completion', 'version', 'help')
    $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`

func handleCompletion(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("completion", g, nil)
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("completion", "completion requires exactly one shell: bash, zsh, fish or powershell", stderr)
	}
	var script string
	switch strings.ToLower(strings.TrimSpace(pos[0])) {
	case "bash":
		script = bashCompletionScript
	case "zsh":
		script = zshCompletionScript
	case "fish":
		script = fishCompletionScript
	case "powershell", "pwsh":
		script = powershellCompletionScript
	default:
		return usageError("completion", fmt.Sprintf("unsupported shell %q (supported: bash, zsh, fish, powershell)", pos[0]), stderr)
	}
	_, _ = fmt.Fprint(stdout, script)
	return 0
}

func handleVersion(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("version", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print version metadata as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("version", "version does not take positional arguments", stderr)
	}
	if jsonOut {
		report := versionCLIReport{Name: "ai18n", Version: effectiveVersion(), OS: runtime.GOOS, Arch: runtime.GOARCH}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n %s\n", effectiveVersion())
	return 0
}

// versionCLIReport is the machine-readable report emitted by
// `ain version --json`.
type versionCLIReport struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
}

func handleHelp(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("help", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print command metadata or the selected command help as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) == 0 {
		if jsonOut {
			report := rootHelpCLIReport()
			if err := writeJSON(stdout, report); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprint(stdout, rootHelpText())
		return 0
	}
	if len(pos) > 1 {
		return usageError("help", "help accepts at most one command", stderr)
	}
	target := pos[0]
	h, ok := commandHelp(target)
	if !ok {
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", target)
		_, _ = fmt.Fprint(stderr, rootHelpText())
		return 2
	}
	if jsonOut {
		report := commandHelpCLIReport{Command: target, Help: h}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprint(stdout, h)
	return 0
}

// helpCLIReport is the machine-readable command catalog emitted by
// `ain help --json`.
type helpCLIReport struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Usage       string            `json:"usage"`
	Commands    []helpCommandInfo `json:"commands"`
	GlobalFlags []string          `json:"global_flags"`
	Examples    []string          `json:"examples"`
}

type helpCommandInfo struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

type commandHelpCLIReport struct {
	Command string `json:"command"`
	Help    string `json:"help"`
}

func rootHelpCLIReport() helpCLIReport {
	return helpCLIReport{
		Name:    "ai18n",
		Version: effectiveVersion(),
		Usage:   "ai18n <command> [flags] [args]",
		Commands: []helpCommandInfo{
			{Name: "init", Summary: "Create .ai18n.json, manifest and primary locale file"},
			{Name: "new-locale", Summary: "Create an empty locale file scaffolded with every manifest tag"},
			{Name: "add", Summary: "Add a canonical source message and print its generated variable"},
			{Name: "set", Summary: "Set a translation for a canonical source message"},
			{Name: "search", Summary: "Search messages by tag/UNID, key, source, or translation text"},
			{Name: "update", Summary: "Refresh usage locations, locale scaffolds and generated files"},
			{Name: "check", Summary: "Validate the catalog, generated files and translations"},
			{Name: "generate", Summary: "Generate the Go MessageKey file and configured codegen targets"},
			{Name: "missing", Summary: "List untranslated messages (locale<TAB>tag<TAB>source)"},
			{Name: "scan", Summary: "Scan sources for raw i18n calls and suspected hardcoded copy"},
			{Name: "locations", Summary: "Query the SQLite variable-location index maintained by update"},
			{Name: "watch", Summary: "Watch source files and incrementally refresh locations/generated files"},
			{Name: "status", Summary: "Summarize the catalog, locales, missing translations and check result"},
			{Name: "doctor", Summary: "Diagnose catalog health, seed/tag integrity, index and generated files"},
			{Name: "migrate", Summary: "Import a legacy nested JSON key -> text catalog with semantic keys"},
			{Name: "convert", Summary: "Convert locale source format/layout and/or migrate legacy tag prefixes"},
			{Name: "export", Summary: "Export a complete CSV/TSV translation table"},
			{Name: "import", Summary: "Import a CSV/TSV translation table"},
			{Name: "completion", Summary: "Print shell completion for bash, zsh, fish or powershell"},
			{Name: "version", Summary: "Print the version"},
			{Name: "help", Summary: "Show help (optionally for one command)"},
		},
		GlobalFlags: []string{
			"--root <dir>",
			"--config <path>",
			"-h, --help",
			"--version",
		},
		Examples: rootHelpExamples(),
	}
}

func rootHelpExamples() []string {
	return []string{
		"ain init --source-locale en-US --locale-format i18n --locale-layout bundle",
		"ain add \"Save changes\" --key save_changes --namespace common --json",
		"ain update --json",
		"ain check --json",
		"ain scan --strict --json",
		"ain help --json",
		"ain version --json",
	}
}

func run(args []string, stdinIsTerminal bool, stdin io.Reader, stdout, stderr io.Writer) int {
	g, helpFirst, versionFirst, rest, err := parseLeading(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ai18n: %v\n", err)
		printShortUsage(stderr)
		return 2
	}
	if versionFirst {
		_, _ = fmt.Fprintf(stdout, "ai18n %s\n", effectiveVersion())
		return 0
	}
	if len(rest) == 0 {
		if helpFirst {
			_, _ = fmt.Fprint(stdout, rootHelpText())
			return 0
		}
		printShortUsage(stderr)
		return 2
	}
	cmd := rest[0]
	cmdArgs := rest[1:]
	if helpFirst {
		if h, ok := commandHelp(cmd); ok {
			_, _ = fmt.Fprint(stdout, h)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", cmd)
		printShortUsage(stderr)
		return 2
	}
	switch cmd {
	case "init":
		return handleInit(g, cmdArgs, stdout, stderr)
	case "new-locale":
		return handleNewLocale(g, cmdArgs, stdout, stderr)
	case "add":
		return handleAdd(g, cmdArgs, stdinIsTerminal, stdin, stdout, stderr)
	case "set":
		return handleSet(g, cmdArgs, stdout, stderr)
	case "search":
		return handleSearch(g, cmdArgs, stdout, stderr)
	case "update":
		return handleUpdate(g, cmdArgs, stdout, stderr)
	case "check":
		return handleCheck(g, cmdArgs, stdout, stderr)
	case "generate":
		return handleGenerate(g, cmdArgs, stdout, stderr)
	case "missing":
		return handleMissing(g, cmdArgs, stdout, stderr)
	case "scan":
		return handleScan(g, cmdArgs, stdout, stderr)
	case "locations":
		return handleLocations(g, cmdArgs, stdout, stderr)
	case "watch":
		return handleWatch(g, cmdArgs, stdout, stderr)
	case "status":
		return handleStatus(g, cmdArgs, stdout, stderr)
	case "doctor":
		return handleDoctor(g, cmdArgs, stdout, stderr)
	case "migrate":
		return handleMigrate(g, cmdArgs, stdout, stderr)
	case "convert":
		return handleConvert(g, cmdArgs, stdout, stderr)
	case "export":
		return handleExport(g, cmdArgs, stdout, stderr)
	case "import":
		return handleImport(g, cmdArgs, stdout, stderr)
	case "completion":
		return handleCompletion(g, cmdArgs, stdout, stderr)
	case "version":
		return handleVersion(g, cmdArgs, stdout, stderr)
	case "help":
		return handleHelp(g, cmdArgs, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", cmd)
		printShortUsage(stderr)
		return 2
	}
}
