package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/FachengG/ai18n"
)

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
	StringsKey   string            `json:"strings_key,omitempty"`
	Usage        string            `json:"usage,omitempty"`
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

func addBatchInputIsInline(input string) bool {
	trimmed := strings.TrimSpace(input)
	if trimmed == "-" || (!strings.HasPrefix(trimmed, "[") && !strings.HasPrefix(trimmed, "{")) {
		return false
	}
	// Existing paths (for example "[batch].json") are read as files; only
	// arguments starting with [ or { with no existing path are inline JSON.
	if _, err := os.Stat(input); err == nil {
		return false
	}
	return true
}

func readAddBatchFile(input string, stdin io.Reader) ([]ai18n.MessageInput, error) {
	var raw []byte
	var err error
	trimmedInput := strings.TrimSpace(input)
	switch {
	case trimmedInput == "-":
		raw, err = io.ReadAll(stdin)
	case addBatchInputIsInline(input):
		raw = []byte(trimmedInput)
	default:
		raw, err = os.ReadFile(input)
	}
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
		// Accept a single object (including pretty-printed multi-line JSON) as
		// a one-item batch, while also supporting NDJSON with one object per
		// line. Try the whole-object decode first so multi-line JSON objects are
		// not mistaken for malformed NDJSON.
		var single addBatchItem
		if err := decodeStrictJSON(trimmed, &single); err == nil {
			items = append(items, single)
		} else if bytes.Contains(trimmed, []byte("\n")) {
			var ndItems []addBatchItem
			var ndErr error
			for lineNo, line := range strings.Split(string(trimmed), "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				var item addBatchItem
				if err := decodeStrictJSON([]byte(line), &item); err != nil {
					ndErr = fmt.Errorf("line %d: %w", lineNo+1, err)
					break
				}
				ndItems = append(ndItems, item)
			}
			if ndErr != nil {
				return nil, ndErr
			}
			if len(ndItems) == 0 {
				return nil, fmt.Errorf("parse JSON object: %w", err)
			}
			items = ndItems
		} else {
			return nil, fmt.Errorf("parse JSON object: %w", err)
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
			Tag: tag, Source: item.Source, Key: item.Key, StringsKey: item.StringsKey, Usage: item.Usage, Context: item.Context,
			Description: item.Description, Namespace: item.Namespace,
			Scope: item.Scope, Translations: item.Translations,
		})
	}
	return out, nil
}

func printAddMetadata(stdout io.Writer, info ai18n.MessageInfo) {
	if info.Key == "" && info.StringsKey == "" && info.Usage == "" && info.Context == "" && info.Description == "" && info.Namespace == "" && info.Scope == "" {
		return
	}
	_, _ = fmt.Fprintf(stdout, "  metadata:")
	if info.Key != "" {
		_, _ = fmt.Fprintf(stdout, " key=%q", info.Key)
	}
	if info.StringsKey != "" {
		_, _ = fmt.Fprintf(stdout, " strings_key=%q", info.StringsKey)
	}
	if info.Usage != "" {
		_, _ = fmt.Fprintf(stdout, " usage=%q", info.Usage)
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
	var filePath, key, stringsKey, usage, context, description, namespace, scope, batchFile string
	var stdinFlag, interactive, exact, dryRun, noGenerate, noPrompt, jsonOut, allowLegacyKey bool
	var translations translationList
	c := newCommand("add", g, func(fs *flag.FlagSet) {
		fs.Var(&translations, "translation", "translation for a locale as locale=text (repeatable)")
		fs.StringVar(&filePath, "file", "", "read the source message from a UTF-8 file")
		fs.BoolVar(&stdinFlag, "stdin", false, "read the source message verbatim from standard input")
		fs.BoolVar(&interactive, "interactive", false, "prompt for the source message")
		fs.BoolVar(&exact, "exact", false, "keep trailing line ending from --file/--stdin/- input")
		fs.StringVar(&key, "key", "", "stable semantic key (unique)")
		fs.StringVar(&stringsKey, "strings-key", "", "explicit Apple .strings key override (for example CFBundleDisplayName)")
		fs.StringVar(&usage, "usage", "", "usage metadata: resource (kept without static references; excluded from unused/prune)")
		fs.StringVar(&context, "context", "", "disambiguate identical source text")
		fs.StringVar(&description, "description", "", "reviewer/translator note")
		fs.StringVar(&namespace, "namespace", "", "message namespace grouping")
		fs.StringVar(&scope, "scope", "", "message scope: frontend, backend, or shared")
		fs.StringVar(&batchFile, "batch-file", "", "add many messages from a JSON array/object/NDJSON file, inline JSON argument, or - for stdin (existing paths win over inline detection)")
		fs.BoolVar(&allowLegacyKey, "allow-legacy-key", false, "bypass strict semantic-key validation for legacy adds and batch renames")
		fs.BoolVar(&dryRun, "dry-run", false, "preview additions/reuse without writing files")
		fs.BoolVar(&noGenerate, "no-generate", false, "skip refreshing configured codegen targets")
		fs.BoolVar(&noPrompt, "no-prompt", false, "never prompt for missing translations after adding")
		fs.BoolVar(&jsonOut, "json", false, "print results as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	explicitStringsKey := false
	c.fs.Visit(func(f *flag.Flag) {
		if f.Name == "strings-key" {
			explicitStringsKey = true
		}
	})
	if explicitStringsKey && strings.TrimSpace(stringsKey) == "" {
		return usageError("add", "--strings-key must not be empty", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	if batchFile != "" {
		if len(pos) > 0 || filePath != "" || stdinFlag || interactive || len(translations.values) > 0 ||
			key != "" || stringsKey != "" || usage != "" || context != "" || description != "" || namespace != "" || scope != "" {
			return usageError("add", "--batch-file cannot be combined with source inputs, metadata flags, or --translation", stderr)
		}
		inputs, err := readAddBatchFile(batchFile, stdin)
		if err != nil {
			label := batchFile
			if strings.TrimSpace(batchFile) == "-" {
				label = "stdin"
			} else if addBatchInputIsInline(batchFile) {
				label = "inline --batch-file"
			}
			_, _ = fmt.Fprintf(stderr, "ai18n: %s: %v\n", label, err)
			return 1
		}
		report, err := m.AddBatch(inputs, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate, AllowLegacyKey: allowLegacyKey})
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
				if info.StringsKey != "" {
					_, _ = fmt.Fprintf(stdout, " strings_key=%q", info.StringsKey)
				}
				if info.Usage != "" {
					_, _ = fmt.Fprintf(stdout, " usage=%q", info.Usage)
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
		Source: source, Key: key, StringsKey: stringsKey, Usage: usage, Context: context, Description: description,
		Namespace: namespace, Scope: scope, Translations: translations.values,
	}, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate, AllowLegacyKey: allowLegacyKey})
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
		generated = append(generated, m.CodegenTargetOutputPaths(target)...)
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
	var jsonOut, excludeShared, allowEmpty bool
	c := newCommand("generate", g, func(fs *flag.FlagSet) {
		fs.StringVar(&language, "language", "", "target language")
		fs.StringVar(&output, "out", "", "output path relative to root")
		fs.StringVar(&output, "output", "", "alias for --out")
		fs.StringVar(&pkg, "package", "", "package name for go/java/kotlin")
		fs.StringVar(&namespace, "namespace", "", "namespace for php/csharp")
		fs.StringVar(&class, "class", "", "class name for php/java/csharp/kotlin/swift; strings table name for apple_strings (default Localizable)")
		fs.StringVar(&locale, "locale", "", "target locale for language-specific targets (locale_json/locale_json_keyed/markdown)")
		fs.StringVar(&template, "template", "", "template path for markdown/template target")
		fs.StringVar(&runtimeImport, "runtime-import", "", "vue target: module specifier of shared generated vue_runtime to re-export")
		fs.StringVar(&messageNamespace, "message-namespace", "", "filter generated messages by namespace (comma-separated names/globs)")
		fs.StringVar(&messageScope, "message-scope", "", "filter generated messages by scope: frontend, backend, or shared (shared included, unset excluded)")
		fs.StringVar(&messageKeys, "message-keys", "", "filter generated messages by semantic key or tag (comma-separated names/globs)")
		fs.StringVar(&messageKeysFile, "message-keys-file", "", "read message_keys filter patterns from a file relative to project root (one per line or comma-separated)")
		fs.BoolVar(&excludeShared, "exclude-shared", false, "exclude shared-scoped messages in addition to scope/namespace/key filters")
		fs.BoolVar(&allowEmpty, "allow-empty", false, "allow a filtered target that selects zero messages")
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
		paths, err := m.GenerateFiles(ai18n.CodegenOptions{
			Language: language, Output: output, Package: pkg, Namespace: namespace, Class: class, Locale: locale, Template: template,
			RuntimeImport: runtimeImport, MessageNamespace: messageNamespace, MessageScope: messageScope, MessageKeys: messageKeys, MessageKeysFile: messageKeysFile,
			ExcludeShared: excludeShared, AllowEmpty: allowEmpty,
		})
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		if jsonOut {
			report := generateCLIReport{Language: strings.ToLower(strings.TrimSpace(language)), Generated: paths}
			if err := writeJSON(stdout, report); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		for _, path := range paths {
			_, _ = fmt.Fprintf(stdout, "ai18n: generated %s interface -> %s\n", strings.ToLower(language), path)
		}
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
	if len(report.Warnings) > 0 {
		_, _ = fmt.Fprintln(stdout, "  warnings:")
		for _, w := range report.Warnings {
			_, _ = fmt.Fprintf(stdout, "    - %s\n", w)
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
	StringsKey   string            `json:"strings_key,omitempty"`
	Usage        string            `json:"usage,omitempty"`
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
		allowed := map[string]bool{"source": true, "key": true, "strings_key": true, "usage": true, "context": true, "description": true, "namespace": true, "scope": true, "translations": true}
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
				Source: item.Source, Key: key, StringsKey: item.StringsKey, Usage: item.Usage, Context: item.Context,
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
