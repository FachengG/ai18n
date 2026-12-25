// Command ai18n manages a tagged message catalog, locale files, translation
// tables and multi-language message interfaces.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/FachengG/ai18n"
)

// Version is the CLI version. Release builds override it with
//
//	-ldflags "-X main.Version=v1.0.0"
//
// When built by `go install module@version` without ldflags, effectiveVersion
// falls back to the module version embedded by the Go toolchain.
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

func main() {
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
	return `ai18n manages a tagged message catalog, locale files, translation tables
and generated multi-language interfaces.

Usage:
  ai18n <command> [flags] [args]

Commands:
  init         Create .ai18n.json, manifest and primary locale file
  new-locale   Create an empty locale file scaffolded with every manifest tag
  add          Add a canonical source message and print its generated variable
  set          Set a translation for a canonical source message
  update       Refresh usage locations, locale scaffolds and generated files
  check        Validate the catalog, generated files and translations
  generate     Generate the Go MessageKey file and configured codegen targets
  missing      List untranslated messages (locale<TAB>tag<TAB>source)
  scan         Scan sources for raw i18n calls and suspected hardcoded copy
  locations    Query the SQLite variable-location index maintained by update
  watch        Watch source files and incrementally refresh locations/generated files
  status       Summarize the catalog, locales, missing translations and check result
  export       Export a complete CSV/TSV translation table
  import       Import a CSV/TSV translation table
  completion   Print shell completion for bash, zsh, fish or powershell
  version      Print the version
  help         Show help (optionally for one command)
` + globalFlagsHelp + `
Run "ai18n help <command>" for command details.
`
}

func printShortUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "usage: ai18n <command> [flags] [args]")
	_, _ = fmt.Fprintln(w, "commands: init, new-locale, add, set, update, check, generate, missing, scan, locations, watch, status, export, import, completion, version, help")
}

func commandHelp(name string) (string, bool) {
	switch name {
	case "init":
		return `Usage: ai18n init --source-locale <locale> [flags]

Create .ai18n.json, the manifest file and the primary locale file.
Relative paths are stored relative to the project root.

Flags:
  --source-locale <locale>  Primary locale (required, for example en-US, zh-CN, ja-JP, fr-FR)
  --seed <seed>             Custom catalog seed (default: the built-in stable seed "ai18n")
  --random-seed             Generate a cryptographically random custom seed instead of the default
  --manifest <path>         Manifest path (default backend/i18n/manifest.json)
  --locales <dir>           Locales directory (default backend/i18n/locales)
  --go-output <path>        Generated Go output (default backend/i18n/messages_gen.go; "none" or "-" disables)
  --locations-db <path>     SQLite variable-location index path (default backend/i18n/locations.sqlite)
  --watch-interval <dur>    Default watch polling interval (default 30s; allowed 100ms..24h)

The catalog seed is stored in manifest.json and controls every generated tag.
The built-in default seed "ai18n" is stable and is appropriate for most
projects. Customize it only at init when you intentionally need a separate tag
namespace (for example for multiple projects sharing catalogs or custom seed
conventions). WARNING: changing or losing the seed later resets all tags —
existing manifest entries, locale keys, generated constants and code
references stop matching. Only change it deliberately with a full migration.
` + globalFlagsHelp, true
	case "new-locale":
		return `Usage: ai18n new-locale <locale> [flags]

Create an empty locale file scaffolded with every manifest tag.
Any BCP-47-style locale tag is accepted (for example ja-JP, fr-FR, zh-CN).
` + globalFlagsHelp, true
	case "add":
		return `Usage: ai18n add [source] [flags]
       ai18n add --file <path> [flags]
       ai18n add --stdin [flags]
       ai18n add --interactive [flags]

Add a canonical source message and print its generated tag and variable.
Adding an existing source message is idempotent and prints the existing tag.
A source argument of "-" reads the source message from standard input.

Flags:
  --translation <locale>=<text>  Set a translation for any locale (repeatable, for example ja-JP=...)
  --file <path>                  Read the source message from a UTF-8 file
  --stdin                        Read the source message from standard input
  --interactive                  Prompt for the source message
` + globalFlagsHelp, true
	case "set":
		return `Usage: ai18n set <locale> --source <text> --text <text> [flags]

Set the translation for a canonical source message in one locale.
The locale file must exist; create it with "ai18n new-locale <locale>".

Flags:
  --source <text>  Canonical source message (exact match)
  --text <text>    Translated text
` + globalFlagsHelp, true
	case "update":
		return `Usage: ai18n update [flags]

Refresh manifest usage locations, scaffold missing locale tags and
regenerate the Go output and all configured codegen targets.
` + globalFlagsHelp, true
	case "check":
		return `Usage: ai18n check [flags]

Validate the catalog, locale files, usage locations, translations and
generated files. Exits 1 when any violation is found.

Flags:
  --json  Print the CheckReport as JSON
` + globalFlagsHelp, true
	case "generate":
		return `Usage: ai18n generate [flags]
       ai18n generate --language <lang> --out <path> [flags]

Without --language, regenerate the Go MessageKey file and all targets
configured in the project config. With --language, generate one interface.

Flags:
  --language <lang>   Target language: go, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin
                      Aliases: js, ts, cs, c#, rb, kt
  --out <path>        Output path relative to root (required with --language)
  --output <path>     Alias for --out
  --package <name>    Package name for go/java/kotlin
  --namespace <name>  Namespace for php/csharp
  --class <name>      Class name for php/java/csharp/kotlin
` + globalFlagsHelp, true
	case "missing":
		return `Usage: ai18n missing [flags]

List untranslated messages as locale<TAB>tag<TAB>source.

Flags:
  --json  Print the missing translations as a JSON array
` + globalFlagsHelp, true
	case "export":
		return `Usage: ai18n export [path] [flags]

Export a complete translation table (default path translations.csv, or the
configured "table_output" value when no path argument is given).
Paths ending in .tsv are written tab-separated; all others as CSV.
` + globalFlagsHelp, true
	case "import":
		return `Usage: ai18n import <path> [flags]

Import a CSV or TSV translation table produced by "ai18n export".
Files ending in .tsv are read as tab-separated; all others as CSV.
` + globalFlagsHelp, true
	case "scan":
		return `Usage: ai18n scan [flags]

Scan source files for definite raw i18n.M("literal") calls (errors) and
suspected hardcoded user-facing text such as JSX text, user-facing attributes,
dialog/toast messages, Go errors/http/gin messages, and Python error/response
strings (warnings). Lines containing "ai18n-ignore" (or immediately after such
a line) and files containing "ai18n-ignore-file" are skipped; configure
scan_dirs and scan_ignore in the project config.

Flags:
  --json    Print the ScanReport as JSON
  --strict  Exit 1 when warnings are present (errors always exit 1)
` + globalFlagsHelp, true
	case "locations":
		return `Usage: ai18n locations [flags]

Query the SQLite variable-location index (default
backend/i18n/locations.sqlite) refreshed by "ai18n update". Each row maps a
message tag/variable/source to a file, 1-based line number, and exact 0-based
[start_byte, end_byte) byte offsets of the i18n.VarName selector for direct edits.

Flags:
  --tag <tag>          Filter by exact tag (for example m_DrFj)
  --variable <name>    Filter by exact generated variable name
  --source <text>      Filter by substring of the source text
  --file <path>        Filter by substring of the file path
  --json               Print rows as a JSON array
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
` + globalFlagsHelp, true
	case "status":
		return `Usage: ai18n status [flags]

Summarize the catalog: paths, seed, primary locale, available locales,
message count, missing-translation counts per locale and the check result.
This command is informational and exits 0 even when check violations exist;
run "ai18n check" for a failing CI gate.

Flags:
  --json  Print the status as JSON
` + globalFlagsHelp, true
	case "completion":
		return `Usage: ai18n completion <bash|zsh|fish|powershell> [flags]

Print a shell completion script for ai18n to stdout. Example:
  source <(ai18n completion bash)
  ai18n completion zsh > "${fpath[1]}/_ai18n"
  ai18n completion fish | source
  ai18n completion powershell | Out-String | Invoke-Expression
` + globalFlagsHelp, true
	case "version":
		return `Usage: ai18n version [flags]

Print the version.
` + globalFlagsHelp, true
	case "help":
		return `Usage: ai18n help [command]

Show general help or help for one command.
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
// "ai18n --root dir check" and "ai18n check --root dir" work.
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
			_, _ = fmt.Fprintf(stdout, "ai18n: skipped %s translation; run 'ai18n missing' to list untranslated sources\n", locale)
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
	var sourceLocale, seed, manifest, locales, goOutput, locationsDB, watchInterval string
	var randomSeed bool
	c := newCommand("init", g, func(fs *flag.FlagSet) {
		fs.StringVar(&sourceLocale, "source-locale", "", "primary locale (required)")
		fs.StringVar(&seed, "seed", "", "custom catalog seed (default: stable built-in seed \"ai18n\")")
		fs.BoolVar(&randomSeed, "random-seed", false, "generate a cryptographically random custom seed")
		fs.StringVar(&manifest, "manifest", "", "manifest path relative to root")
		fs.StringVar(&locales, "locales", "", "locales directory relative to root")
		fs.StringVar(&goOutput, "go-output", "", "generated Go output path relative to root (\"none\" or \"-\" disables)")
		fs.StringVar(&locationsDB, "locations-db", "", "SQLite variable-location index path relative to root")
		fs.StringVar(&watchInterval, "watch-interval", "", "default watch polling interval (for example 30s; allowed 100ms..24h)")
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
	m.SourceLocale = sourceLocale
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
	customSeed := explicit["seed"] || randomSeed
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
		SchemaVersion: 1,
		SourceLocale:  sourceLocale,
		Manifest:      relToRoot(*c.root, paths.Manifest),
		Locales:       relToRoot(*c.root, paths.Locales),
		GoOutput:      goOutputCfg,
		LocationsDB:   locationsDBCfg,
		WatchInterval: watchIntervalCfg,
		GoSourceDirs:  append([]string(nil), m.GoSourceDirs...),
		Generate:      append([]ai18n.CodegenTarget(nil), m.CodegenTargets...),
	}
	if err := ai18n.SaveConfig(configPath, cfgOut); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: initialized %s source_locale=%s seed=%s config=%s\n",
		path, sourceLocale, catalogSeed, configPath)
	if customSeed {
		_, _ = fmt.Fprintf(stderr, "warning: custom seed %q controls every generated tag; changing or losing it later resets all tags (manifest entries, locale keys, generated constants and code references)\n", catalogSeed)
	}
	return 0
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
	return strings.TrimSpace(doc.Seed)
}

func handleNewLocale(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("new-locale", g, nil)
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
	_, _ = fmt.Fprintf(stdout, "ai18n: created %s.json\n", locale)
	return 0
}

func handleAdd(g globals, args []string, stdinIsTerminal bool, stdin io.Reader, stdout, stderr io.Writer) int {
	var filePath string
	var stdinFlag, interactive bool
	var translations translationList
	c := newCommand("add", g, func(fs *flag.FlagSet) {
		fs.Var(&translations, "translation", "translation for a locale as locale=text (repeatable)")
		fs.StringVar(&filePath, "file", "", "read the source message from a UTF-8 file")
		fs.BoolVar(&stdinFlag, "stdin", false, "read the source message from standard input")
		fs.BoolVar(&interactive, "interactive", false, "prompt for the source message")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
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
		source = strings.TrimSpace(string(raw))
	case hasPositional:
		source = strings.TrimSpace(pos[0])
	case filePath != "":
		raw, err := os.ReadFile(filePath)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		source = strings.TrimSpace(string(raw))
	case stdinFlag:
		raw, err := io.ReadAll(stdin)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		source = strings.TrimSpace(string(raw))
	case interactive:
		_, _ = fmt.Fprint(stdout, "Enter canonical source message: ")
		reader := bufio.NewReader(stdin)
		line, err := reader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			_, _ = fmt.Fprintln(stderr, "ai18n: no source message entered")
			return 1
		}
		source = strings.TrimSpace(line)
		if source == "" {
			_, _ = fmt.Fprintln(stderr, "ai18n: no source message entered")
			return 1
		}
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	info, err := m.Add(source, translations.values)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if info.Existed {
		_, _ = fmt.Fprintf(stdout, "ai18n: existing message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
	} else {
		_, _ = fmt.Fprintf(stdout, "ai18n: added message %s %q variable=%s\n", info.Tag, info.Source, info.VarName)
		_, _ = fmt.Fprintf(stdout, "  Go usage: i18n.M(i18n.%s)\n", info.VarName)
		if len(translations.values) == 0 {
			_, _ = fmt.Fprintf(stdout, "  translate: ai18n set %s --source %q --text \"translation\"\n", translationHintLocale(m), info.Source)
		}
	}
	for _, locale := range translations.sortedLocales() {
		_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for %s\n", locale, info.Tag)
	}
	if stdinIsTerminal && len(translations.values) == 0 && !interactive {
		promptTranslations(m, info.Source, stdin, stdout, stderr)
	}
	printGeneratedTargets(m, stdout)
	return 0
}

func handleSet(g globals, args []string, stdout, stderr io.Writer) int {
	var source, text string
	c := newCommand("set", g, func(fs *flag.FlagSet) {
		fs.StringVar(&source, "source", "", "canonical source message")
		fs.StringVar(&text, "text", "", "translated text")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" || strings.TrimSpace(source) == "" || strings.TrimSpace(text) == "" {
		return usageError("set", "usage: ai18n set <locale> --source <text> --text <text>", stderr)
	}
	locale := strings.TrimSpace(pos[0])
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if err := m.SetTranslation(locale, source, text); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: set %s translation for %q\n", locale, source)
	return 0
}

func handleUpdate(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("update", g, nil)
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
	_, _ = fmt.Fprintf(stdout, "ai18n: updated manifest messages=%d usages=%d vars=%d new_tags=%v\n",
		report.Messages, report.Usages, report.Vars, report.Added)
	printGeneratedTargets(m, stdout)
	return 0
}

func handleCheck(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("check", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the CheckReport as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("check", "check does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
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
		_, _ = fmt.Fprintf(stderr, "ai18n: FAIL (%d)\n", len(report.Violations))
		for i, line := range report.Violations {
			if i >= 80 {
				break
			}
			_, _ = fmt.Fprintln(stderr, "  - "+line)
		}
		if report.MissingHints {
			_, _ = fmt.Fprintln(stderr, `hint: run 'ai18n missing' to list untranslated sources, then 'ai18n set <locale> --source "<Source>" --text "<translation>"'`)
		}
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: ok locales=%s messages=%d vars=%d usages=%d unused_entries=%d\n",
		strings.Join(report.Locales, ","), report.Messages, report.Vars, report.Usages, report.Unused)
	return 0
}

func handleGenerate(g globals, args []string, stdout, stderr io.Writer) int {
	var language, output, pkg, namespace, class string
	c := newCommand("generate", g, func(fs *flag.FlagSet) {
		fs.StringVar(&language, "language", "", "target language")
		fs.StringVar(&output, "out", "", "output path relative to root")
		fs.StringVar(&output, "output", "", "alias for --out")
		fs.StringVar(&pkg, "package", "", "package name for go/java/kotlin")
		fs.StringVar(&namespace, "namespace", "", "namespace for php/csharp")
		fs.StringVar(&class, "class", "", "class name for php/java/csharp/kotlin")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("generate", "generate does not take positional arguments", stderr)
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
			Language: language, Output: output, Package: pkg, Namespace: namespace, Class: class,
		})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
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
	printGeneratedAll(m, paths, stdout)
	return 0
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
	_, _ = fmt.Fprintf(stderr, "ai18n: %d missing translation(s); set with: ai18n set <locale> --source \"<Source>\" --text \"<translation>\"\n", len(items))
	return 0
}

func handleExport(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("export", g, nil)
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
	_, _ = fmt.Fprintf(stdout, "ai18n: exported table %s rows=%d locales=%s\n",
		report.Path, report.Rows, strings.Join(report.Locales, ","))
	return 0
}

func handleImport(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("import", g, nil)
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
		fs.StringVar(&variable, "variable", "", "filter by exact generated variable")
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
	var once bool
	c := newCommand("watch", g, func(fs *flag.FlagSet) {
		fs.StringVar(&intervalText, "interval", "", "polling interval (for example 2s; allowed 100ms..24h)")
		fs.BoolVar(&once, "once", false, "run one update and exit")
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
		_, _ = fmt.Fprintf(stdout, "ai18n: updated manifest messages=%d usages=%d vars=%d new_tags=%v\n",
			report.Messages, report.Usages, report.Vars, report.Added)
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
		Root          string         `json:"root"`
		Config        string         `json:"config,omitempty"`
		Manifest      string         `json:"manifest"`
		Seed          string         `json:"seed"`
		PrimaryLocale string         `json:"primary_locale"`
		Locales       []string       `json:"locales"`
		Messages      int            `json:"messages"`
		Missing       map[string]int `json:"missing"`
		MissingTotal  int            `json:"missing_total"`
		Violations    []string       `json:"violations"`
		OK            bool           `json:"ok"`
	}
	configShown := ""
	if _, statErr := os.Stat(configPath); statErr == nil {
		configShown = configPath
	}
	status := statusReport{
		Root:          *c.root,
		Config:        configShown,
		Manifest:      paths.Manifest,
		Seed:          readManifestSeed(paths.Manifest),
		PrimaryLocale: m.ResolveSourceLocale(),
		Locales:       locales,
		Messages:      report.Messages,
		Missing:       missingByLocale,
		MissingTotal:  len(missing),
		Violations:    report.Violations,
		OK:            len(report.Violations) == 0,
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
	_, _ = fmt.Fprintf(stdout, "  manifest=%s seed=%s primary=%s\n", status.Manifest, status.Seed, status.PrimaryLocale)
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
		_, _ = fmt.Fprintf(stdout, "  check: %d violation(s); run 'ai18n check'\n", len(status.Violations))
	}
	return 0
}

const bashCompletionScript = `# bash completion for ai18n
_ai18n_completions() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  local commands="init new-locale add set update check generate missing scan locations watch status export import completion version help"
  local global_flags="--root --config --help"
  if [[ ${COMP_CWORD} -eq 1 ]]; then
    COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
  elif [[ "${COMP_WORDS[1]}" == "completion" && ${COMP_CWORD} -eq 2 ]]; then
    COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "${cur}") )
  else
    COMPREPLY=( $(compgen -W "${global_flags}" -- "${cur}") )
  fi
}
complete -F _ai18n_completions ai18n
`

const zshCompletionScript = `#compdef ai18n
_ai18n() {
  local -a commands
  commands=(
    'init:Create config, manifest and primary locale'
    'new-locale:Create an empty locale file'
    'add:Add a canonical source message'
    'set:Set a translation for a source message'
    'update:Refresh locations, scaffolds and generated files'
    'check:Validate catalog, translations and generated files'
    'generate:Generate the Go MessageKey file and configured targets'
    'missing:List untranslated messages'
    'scan:Scan for hardcoded user-facing copy'
    'locations:Query the SQLite variable-location index'
    'watch:Watch sources and refresh incrementally'
    'status:Summarize catalog status'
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
_ai18n "$@"
`

const fishCompletionScript = `# fish completion for ai18n
complete -c ai18n -f -n '__fish_use_subcommand' -a 'init new-locale add set update check generate missing scan locations watch status export import completion version help'
complete -c ai18n -l root -r -d 'Project root directory'
complete -c ai18n -l config -r -d 'Project config file'
complete -c ai18n -l help -s h -d 'Show help'
complete -c ai18n -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish powershell'
`

const powershellCompletionScript = `# PowerShell completion for ai18n
Register-ArgumentCompleter -Native -CommandName ai18n -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('init', 'new-locale', 'add', 'set', 'update', 'check', 'generate', 'missing', 'scan', 'locations', 'watch', 'status', 'export', 'import', 'completion', 'version', 'help')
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
	c := newCommand("version", g, nil)
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("version", "version does not take positional arguments", stderr)
	}
	_, _ = fmt.Fprintf(stdout, "ai18n %s\n", effectiveVersion())
	return 0
}

func handleHelp(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("help", g, nil)
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) == 0 {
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
	_, _ = fmt.Fprint(stdout, h)
	return 0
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
