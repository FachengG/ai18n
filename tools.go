package ai18n

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Init creates a new catalog manifest and primary locale file using the
// built-in stable seed (DefaultSeed). sourceLocale is required and may be any
// BCP-47-style locale tag (for example en-US, zh-CN, ja-JP, fr-FR). Additional
// locale files are created with NewLocale or automatically when translations
// are added.
func (m *Manager) Init(sourceLocale string) (string, error) {
	return m.InitWithSeed(sourceLocale, DefaultSeed)
}

// InitWithSeed is Init with an explicit catalog seed. The seed is stored in
// the manifest; changing it later resets every generated tag, so customize it
// only when creating a new catalog (or plan a full migration).
func (m *Manager) InitWithSeed(sourceLocale, seed string) (string, error) {
	sourceLocale = strings.TrimSpace(sourceLocale)
	if sourceLocale == "" {
		return "", fmt.Errorf("primary locale is required (for example en-US, zh-CN, ja-JP)")
	}
	if !validLocaleTag(sourceLocale) {
		return "", fmt.Errorf("invalid locale tag %q", sourceLocale)
	}
	seed = strings.TrimSpace(seed)
	if _, err := NewTagCodec(seed); err != nil {
		return "", err
	}
	if _, err := os.Stat(m.manifestPath()); err == nil {
		return "", fmt.Errorf("manifest already exists: %s", m.manifestPath())
	}
	if err := os.MkdirAll(filepath.Dir(m.manifestPath()), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.localesDir(), 0o755); err != nil {
		return "", err
	}
	doc := Manifest{SchemaVersion: 1, Seed: seed, SourceLocale: sourceLocale, TagPrefix: tagPrefix, TagLength: tagLength, Messages: []ManifestMessage{}}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return "", err
	}
	path := filepath.Join(m.localesDir(), sourceLocale+".json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := writeLocale(m.localesDir(), sourceLocale, map[string]string{}); err != nil {
			return "", err
		}
	}
	return m.manifestPath(), nil
}

func validLocaleTag(locale string) bool {
	if locale == "" {
		return false
	}
	parts := strings.Split(locale, "-")
	for i, part := range parts {
		if part == "" || len(part) > 12 {
			return false
		}
		for _, r := range part {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
				return false
			}
		}
		if i == 0 && (len(part) < 2 || len(part) > 3) {
			return false
		}
	}
	return true
}

// ConfigFile is the conventional project configuration file name used when
// init does not specify --config.
const ConfigFile = ".ai18n.json"

// ConfigCandidates lists the project configuration file names auto-discovered
// in a project root, in priority order.
var ConfigCandidates = []string{
	".ai18n.yaml",
	".ai18n.yml",
	"ai18n.yaml",
	"ai18n.yml",
	".ai18n.json",
	"ai18n.json",
}

// FindConfig returns the first existing project configuration file under root
// in ConfigCandidates order, or ("", false) when none exists.
func FindConfig(root string) (string, bool) {
	for _, name := range ConfigCandidates {
		path := filepath.Join(root, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
	}
	return "", false
}

// isYAMLConfigPath reports whether path has a .yaml or .yml extension.
func isYAMLConfigPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		return true
	}
	return false
}

// CodegenTarget configures one generated interface in a project config file.
type CodegenTarget struct {
	Language  string `json:"language" yaml:"language"`
	Output    string `json:"output" yaml:"output"`
	Package   string `json:"package,omitempty" yaml:"package,omitempty"`
	Namespace string `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	Class     string `json:"class,omitempty" yaml:"class,omitempty"`
}

// Config is the optional project configuration stored at <root>/.ai18n.json
// or any auto-discovered YAML/JSON file (see ConfigCandidates). Relative paths
// are resolved against the project root.
type Config struct {
	SchemaVersion int    `json:"schema_version" yaml:"schema_version"`
	SourceLocale  string `json:"source_locale,omitempty" yaml:"source_locale,omitempty"`
	Manifest      string `json:"manifest,omitempty" yaml:"manifest,omitempty"`
	Locales       string `json:"locales,omitempty" yaml:"locales,omitempty"`
	GoOutput      string `json:"go_output,omitempty" yaml:"go_output,omitempty"`
	// TableOutput optionally sets the default path used by "ai18n export"
	// when no path argument is given (default: translations.csv). Relative
	// paths resolve against the process working directory, matching export.
	TableOutput string `json:"table_output,omitempty" yaml:"table_output,omitempty"`
	// LocationsDB optionally overrides the SQLite variable-location index path
	// maintained by update (default: backend/i18n/locations.sqlite, relative
	// to the project root).
	LocationsDB string `json:"locations_db,omitempty" yaml:"locations_db,omitempty"`
	// GoSourceDirs optionally overrides the directories scanned for Go
	// i18n.M_* generated message variables (default: backend, cmd).
	GoSourceDirs []string `json:"go_source_dirs,omitempty" yaml:"go_source_dirs,omitempty"`
	// GoSkipDirs optionally adds directory base names skipped while scanning
	// Go sources, in addition to the built-in skip list.
	GoSkipDirs []string `json:"go_skip_dirs,omitempty" yaml:"go_skip_dirs,omitempty"`
	// ScanDirs optionally overrides the directories scanned by "ai18n scan"
	// for suspected hardcoded user-facing text (default: the project root).
	ScanDirs []string `json:"scan_dirs,omitempty" yaml:"scan_dirs,omitempty"`
	// ScanIgnore optionally lists relative paths, directory prefixes, or simple
	// glob patterns (path.Match; trailing /** for a directory tree) to ignore
	// during "ai18n scan".
	ScanIgnore []string `json:"scan_ignore,omitempty" yaml:"scan_ignore,omitempty"`
	// WatchInterval sets the polling interval for "ai18n watch" as a Go
	// duration string (default 30s; allowed 100ms..24h).
	WatchInterval string `json:"watch_interval,omitempty" yaml:"watch_interval,omitempty"`
	// Ignore lists project-relative paths, directory prefixes, or glob patterns
	// (gitignore-like: *, **, ?, [...], trailing /, ! negation) ignored by Go
	// source scanning, the SQLite location index, watch, and the
	// hardcoded-copy scanner. Nested .ai18nignore / ai18nIgnore files are also
	// honored.
	Ignore   []string        `json:"ignore,omitempty" yaml:"ignore,omitempty"`
	Generate []CodegenTarget `json:"generate,omitempty" yaml:"generate,omitempty"`
}

func validateConfig(cfg Config) error {
	if cfg.SchemaVersion != 1 {
		return fmt.Errorf("unsupported config schema_version %d (expected 1)", cfg.SchemaVersion)
	}
	if cfg.SourceLocale != "" && !validLocaleTag(cfg.SourceLocale) {
		return fmt.Errorf("invalid source_locale %q", cfg.SourceLocale)
	}
	for i, dir := range cfg.GoSourceDirs {
		if strings.TrimSpace(dir) == "" {
			return fmt.Errorf("go_source_dirs[%d]: directory must not be empty", i)
		}
	}
	for i, dir := range cfg.ScanDirs {
		if strings.TrimSpace(dir) == "" {
			return fmt.Errorf("scan_dirs[%d]: directory must not be empty", i)
		}
	}
	for i, pattern := range cfg.ScanIgnore {
		if strings.TrimSpace(pattern) == "" {
			return fmt.Errorf("scan_ignore[%d]: pattern must not be empty", i)
		}
	}
	for i, pattern := range cfg.Ignore {
		if strings.TrimSpace(pattern) == "" {
			return fmt.Errorf("ignore[%d]: pattern must not be empty", i)
		}
	}
	if strings.TrimSpace(cfg.WatchInterval) != "" {
		d, err := parseWatchInterval(cfg.WatchInterval)
		if err != nil {
			return fmt.Errorf("watch_interval: %w", err)
		}
		_ = d
	}
	for i, dir := range cfg.GoSkipDirs {
		if strings.TrimSpace(dir) == "" {
			return fmt.Errorf("go_skip_dirs[%d]: directory name must not be empty", i)
		}
		if strings.ContainsAny(dir, `/\`) {
			return fmt.Errorf("go_skip_dirs[%d]: expected a directory base name, got %q", i, dir)
		}
	}
	for i, target := range cfg.Generate {
		if strings.TrimSpace(target.Output) == "" {
			return fmt.Errorf("generate[%d]: output is required", i)
		}
		if strings.TrimSpace(target.Language) == "" {
			return fmt.Errorf("generate[%d]: language is required", i)
		}
	}
	return nil
}

// LoadConfig reads a project config file. Files ending in .yaml or .yml are
// parsed strictly as YAML (unknown fields rejected); all others as JSON.
func LoadConfig(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if isYAMLConfigPath(path) {
		dec := yaml.NewDecoder(bytes.NewReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&cfg); err != nil {
			return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
		}
		var extra any
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("invalid config %s: trailing YAML data", path)
		}
	} else {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cfg); err != nil {
			return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
		}
		if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("invalid config %s: trailing JSON data", path)
		}
	}
	if err := validateConfig(cfg); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

// SaveConfig writes a project config file. Paths ending in .yaml or .yml are
// written as YAML (2-space indent); all others as indented JSON.
func SaveConfig(path string, cfg Config) error {
	if cfg.SchemaVersion == 0 {
		cfg.SchemaVersion = 1
	}
	if err := validateConfig(cfg); err != nil {
		return err
	}
	var data []byte
	if isYAMLConfigPath(path) {
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(cfg); err != nil {
			return err
		}
		if err := enc.Close(); err != nil {
			return err
		}
		data = buf.Bytes()
	} else {
		raw, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return err
		}
		data = append(raw, '\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// ApplyConfig applies project configuration values to the manager. Relative
// paths in the config are resolved against the manager root by file operations.
func (m *Manager) ApplyConfig(cfg Config) error {
	if err := validateConfig(cfg); err != nil {
		return err
	}
	if cfg.SourceLocale != "" {
		m.SourceLocale = cfg.SourceLocale
	}
	if cfg.Manifest != "" {
		m.ManifestFile = cfg.Manifest
	}
	if cfg.Locales != "" {
		m.LocalesPath = cfg.Locales
	}
	if cfg.GoOutput != "" {
		m.GoOutput = cfg.GoOutput
	}
	if len(cfg.GoSourceDirs) > 0 {
		m.GoSourceDirs = append([]string(nil), cfg.GoSourceDirs...)
	}
	if len(cfg.GoSkipDirs) > 0 {
		m.GoSkipDirs = append([]string(nil), cfg.GoSkipDirs...)
	}
	if len(cfg.ScanDirs) > 0 {
		m.ScanDirs = append([]string(nil), cfg.ScanDirs...)
	}
	if len(cfg.ScanIgnore) > 0 {
		m.ScanIgnore = append([]string(nil), cfg.ScanIgnore...)
	}
	if len(cfg.Ignore) > 0 {
		m.Ignore = append([]string(nil), cfg.Ignore...)
	}
	if strings.TrimSpace(cfg.WatchInterval) != "" {
		if d, err := parseWatchInterval(cfg.WatchInterval); err == nil {
			m.WatchInterval = d
		}
	}
	if strings.TrimSpace(cfg.TableOutput) != "" {
		m.TableOutput = strings.TrimSpace(cfg.TableOutput)
	}
	if strings.TrimSpace(cfg.LocationsDB) != "" {
		m.LocationsDB = strings.TrimSpace(cfg.LocationsDB)
	}
	m.CodegenTargets = append([]CodegenTarget(nil), cfg.Generate...)
	return nil
}

func (m *Manager) generateTargets() ([]string, error) {
	out := make([]string, 0, len(m.CodegenTargets))
	for _, target := range m.CodegenTargets {
		path, err := m.Generate(CodegenOptions(target))
		if err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	return out, nil
}

// GenerateAll refreshes the Go MessageKey output (when enabled) and every
// configured generate target, returning their resolved output paths.
func (m *Manager) GenerateAll() ([]string, error) {
	out := []string{}
	if path := m.generatedGoPath(); path != "" {
		doc, err := loadManifest(m.manifestPath())
		if err != nil {
			return nil, err
		}
		if err := m.syncGeneratedGo(doc); err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	targets, err := m.generateTargets()
	if err != nil {
		return nil, err
	}
	out = append(out, targets...)
	return out, nil
}

// GenerateConfigured generates all configured codegen targets and returns their
// resolved output paths.
func (m *Manager) GenerateConfigured() ([]string, error) {
	if len(m.CodegenTargets) == 0 {
		return nil, fmt.Errorf("no generate targets configured (add a \"generate\" list to %s or run \"ai18n generate --language <lang> --out <path>\")", ConfigFile)
	}
	return m.generateTargets()
}

// TableReport summarizes ExportTable.
type TableReport struct {
	Path    string
	Rows    int
	Locales []string
}

// ImportTableReport summarizes ImportTable.
type ImportTableReport struct {
	Path           string
	Rows           int
	Changed        int
	Locales        []string
	IgnoredColumns []string
}

// ExportTable writes a complete translation table: tag, variable and one
// column per locale (in sorted locale order). Paths ending in .tsv are written
// tab-separated; all others are UTF-8 CSV. The file is suitable for
// spreadsheet editing or agent-assisted translation review.
func (m *Manager) ExportTable(path string) (TableReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return TableReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return TableReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return TableReport{}, err
	}
	names := make([]string, 0, len(locales))
	for name := range locales {
		names = append(names, name)
	}
	sort.Strings(names)
	file, err := os.Create(path)
	if err != nil {
		return TableReport{}, err
	}
	w := csv.NewWriter(file)
	if strings.HasSuffix(strings.ToLower(path), ".tsv") {
		w.Comma = '\t'
	}
	header := append([]string{"tag", "variable", "source"}, names...)
	if err := w.Write(header); err != nil {
		_ = file.Close()
		return TableReport{}, err
	}
	rows := 0
	for _, msg := range doc.Messages {
		row := []string{msg.Tag, messageVarNameWithCode(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag), msg.Source}
		for _, name := range names {
			value := locales[name][msg.Tag]
			if name == doc.SourceLocale && value == "" {
				value = msg.Source
			}
			row = append(row, value)
		}
		if err := w.Write(row); err != nil {
			_ = file.Close()
			return TableReport{}, err
		}
		rows++
	}
	w.Flush()
	if err := w.Error(); err != nil {
		_ = file.Close()
		return TableReport{}, err
	}
	if err := file.Close(); err != nil {
		return TableReport{}, err
	}
	return TableReport{Path: path, Rows: rows, Locales: names}, nil
}

// ImportTable reads a CSV/TSV translation table produced by ExportTable (after
// human or AI editing) and updates the matching locale files. Unknown locale
// columns are ignored and reported; tags must already exist in the manifest.
func (m *Manager) ImportTable(path string) (ImportTableReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return ImportTableReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return ImportTableReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	file, err := os.Open(path)
	if err != nil {
		return ImportTableReport{}, err
	}
	defer func() { _ = file.Close() }()
	r := csv.NewReader(file)
	r.FieldsPerRecord = -1
	if strings.HasSuffix(strings.ToLower(path), ".tsv") {
		r.Comma = '\t'
	}
	records, err := r.ReadAll()
	if err != nil {
		return ImportTableReport{}, fmt.Errorf("read table: %w", err)
	}
	if len(records) == 0 {
		return ImportTableReport{}, fmt.Errorf("table is empty")
	}
	header := records[0]
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return ImportTableReport{}, err
	}
	colIndex := map[string]int{}
	tagCol := -1
	sourceCol := -1
	seenCols := map[string]bool{}
	var ignored []string
	seenIgnored := map[string]bool{}
	for i, raw := range header {
		name := strings.TrimSpace(raw)
		lower := strings.ToLower(name)
		if name == "" {
			continue
		}
		if lower == "tag" {
			if tagCol >= 0 {
				return ImportTableReport{}, fmt.Errorf("duplicate tag column")
			}
			tagCol = i
			continue
		}
		if lower == "source" {
			if sourceCol >= 0 {
				return ImportTableReport{}, fmt.Errorf("duplicate source column")
			}
			sourceCol = i
			continue
		}
		if lower == "variable" || lower == "key" {
			continue
		}
		if _, ok := locales[name]; ok {
			if seenCols[name] {
				return ImportTableReport{}, fmt.Errorf("duplicate locale column %q", name)
			}
			seenCols[name] = true
			colIndex[name] = i
		} else if !seenIgnored[name] {
			seenIgnored[name] = true
			ignored = append(ignored, name)
		}
	}
	if tagCol < 0 {
		return ImportTableReport{}, fmt.Errorf("table header must contain a tag column")
	}
	byTag := make(map[string]ManifestMessage, len(doc.Messages))
	for _, msg := range doc.Messages {
		byTag[msg.Tag] = msg
	}
	var localeCols []string
	for key := range colIndex {
		localeCols = append(localeCols, key)
	}
	sort.Strings(localeCols)
	sort.Strings(ignored)
	if len(localeCols) == 0 {
		return ImportTableReport{}, fmt.Errorf("table has no matching locale columns")
	}
	changedByLocale := map[string]bool{}
	changed := 0
	rows := 0
	seenTags := map[string]bool{}
	for lineNo, record := range records[1:] {
		line := lineNo + 2
		if tagCol >= len(record) {
			continue
		}
		tag := strings.TrimSpace(record[tagCol])
		if tag == "" {
			continue
		}
		if seenTags[tag] {
			return ImportTableReport{}, fmt.Errorf("line %d: duplicate message tag %q", line, tag)
		}
		seenTags[tag] = true
		msg, ok := byTag[tag]
		if !ok {
			return ImportTableReport{}, fmt.Errorf("line %d: unknown message tag %q", line, tag)
		}
		if sourceCol >= 0 && sourceCol < len(record) {
			source := record[sourceCol]
			if source != "" && source != msg.Source {
				return ImportTableReport{}, fmt.Errorf("line %d: source column does not match canonical source for tag %s", line, tag)
			}
		}
		rows++
		for _, locale := range localeCols {
			idx := colIndex[locale]
			if idx >= len(record) {
				continue
			}
			value := record[idx]
			if strings.TrimSpace(value) == "" {
				continue
			}
			if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, value); reason != "" {
				return ImportTableReport{}, fmt.Errorf("line %d: %s tag %s: %s", line, locale, tag, reason)
			}
			if locales[locale][tag] != value {
				locales[locale][tag] = value
				changedByLocale[locale] = true
				changed++
			}
		}
	}
	for locale := range changedByLocale {
		if err := writeLocale(m.localesDir(), locale, locales[locale]); err != nil {
			return ImportTableReport{}, err
		}
	}
	return ImportTableReport{Path: path, Rows: rows, Changed: changed, Locales: localeCols, IgnoredColumns: ignored}, nil
}

// CodegenOptions configures Generate.
type CodegenOptions struct {
	Language  string // go, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin
	Output    string // absolute, or relative to the manager root
	Package   string // go/java/kotlin package
	Namespace string // php namespace / csharp namespace
	Class     string // php/java/csharp/kotlin class name
}

func quoteCodeString(s string, escapeDollar bool) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '$':
			if escapeDollar {
				b.WriteString(`\$`)
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func commentSource(source string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r", " "), "\n", " ")
}

// codeIdent returns the generated identifier for a target language:
// m_<PRIMARY>_<meaningful_words>__<tag suffix> (for example
// m_EN_a_good_day__eH3P or m_CN_美好的一天__eH3P). upperSlug produces uppercase
// constant names for languages whose conventions require them.
func codeIdent(localeCode, source, tag string, upperSlug bool, language string) (string, error) {
	slug := messageSlug(source, originalIdentifierLanguages[strings.ToLower(strings.TrimSpace(language))])
	code := localeCode
	suffix := strings.TrimPrefix(tag, tagPrefix)
	if upperSlug {
		return "M_" + code + "_" + strings.ToUpper(slug) + "__" + suffix, nil
	}
	return "m_" + code + "_" + slug + "__" + suffix, nil
}

const reactRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** Context value shared by I18nProvider and useI18n. */
interface I18nContextValue {
  locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale: string;
}

/** Default context value; I18nProvider overrides locale, catalogs and fallback. */
const I18nContext = createContext<I18nContextValue>({ locale: "en-US", catalogs: {}, fallbackLocale: "en-US" });

/** Provide the active locale and catalogs to descendant components. */
export function I18nProvider(props: {
  locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale?: string;
  children?: ReactNode;
}) {
  const value = useMemo(
    () => ({ locale: props.locale, catalogs: props.catalogs, fallbackLocale: props.fallbackLocale || "en-US" }),
    [props.locale, props.catalogs, props.fallbackLocale],
  );
  return createElement(I18nContext.Provider, { value }, props.children);
}

/** Return { locale, t }; t(tag, params) resolves active locale -> fallback locale -> tag and interpolates {name} params. */
export function useI18n() {
  const ctx = useContext(I18nContext);
  return {
    locale: ctx.locale,
    t(key: string, params?: Record<string, string | number>): string {
      const value =
        ctx.catalogs[ctx.locale]?.[key] ?? ctx.catalogs[ctx.fallbackLocale]?.[key] ?? key;
      if (!params) return value;
      return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
        params[name] === undefined ? "{" + name + "}" : String(params[name]),
      );
    },
  };
}
`

const vueRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** i18n context provided by provideI18n and consumed by useI18n. */
export interface I18nContext {
  locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale: string;
  t(key: string, params?: Record<string, string | number>): string;
}

/** Vue injection key for the i18n context. */
export const I18nInjectionKey: InjectionKey<I18nContext> = Symbol("ai18n");

/** Create an i18n context for locale/catalogs with fallback locale (default: primary locale). */
export function createI18n(
  locale: string,
  catalogs: LocaleCatalogs,
  fallbackLocale = "en-US",
): I18nContext {
  return {
    locale,
    catalogs,
    fallbackLocale,
    t(key: string, params?: Record<string, string | number>): string {
      const value = catalogs[locale]?.[key] ?? catalogs[fallbackLocale]?.[key] ?? key;
      if (!params) return value;
      return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
        params[name] === undefined ? "{" + name + "}" : String(params[name]),
      );
    },
  };
}

/** Provide the i18n context to descendant components (call in a parent setup). */
export function provideI18n(i18n: I18nContext): void {
  provide(I18nInjectionKey, i18n);
}

/** Inject the i18n context from the nearest ancestor provider. */
export function useI18n(): I18nContext {
  const i18n = inject(I18nInjectionKey);
  if (!i18n) throw new Error("ai18n: provideI18n() must be called in a parent component");
  return i18n;
}
`

const angularRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** Injectable Angular i18n service backed by generated message constants. */
@Injectable({ providedIn: "root" })
export class I18nService {
  private locale = "en-US";
  private catalogs: LocaleCatalogs = {};
  private fallbackLocale = "en-US";

  /** Configure the active locale, catalogs and optional fallback locale (defaults to the primary locale). */
  configure(locale: string, catalogs: LocaleCatalogs, fallbackLocale = "en-US"): void {
    this.locale = locale;
    this.catalogs = catalogs;
    this.fallbackLocale = fallbackLocale || "en-US";
  }

  /** Translate a generated tag or key: active locale -> fallback locale -> key; interpolates {name} params. */
  t(key: string, params?: Record<string, string | number>): string {
    const value =
      this.catalogs[this.locale]?.[key] ??
      this.catalogs[this.fallbackLocale]?.[key] ??
      key;
    if (!params) return value;
    return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
      params[name] === undefined ? "{" + name + "}" : String(params[name]),
    );
  }
}
`

// Generate writes a generated message interface for a target language and
// returns its resolved output path.
func (m *Manager) Generate(opts CodegenOptions) (string, error) {
	content, err := m.renderCodegen(opts)
	if err != nil {
		return "", err
	}
	output := m.resolve(opts.Output)
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(output, []byte(content), 0o644); err != nil {
		return "", err
	}
	return output, nil
}

func (m *Manager) renderCodegen(opts CodegenOptions) (string, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return "", err
	}
	if err := validateManifest(doc); err != nil {
		return "", fmt.Errorf("invalid manifest: %w", err)
	}
	if strings.TrimSpace(opts.Output) == "" {
		return "", fmt.Errorf("output path is required")
	}
	lang := strings.ToLower(strings.TrimSpace(opts.Language))
	messages := append([]ManifestMessage(nil), doc.Messages...)
	sort.SliceStable(messages, func(i, j int) bool {
		if messages[i].Source != messages[j].Source {
			return messages[i].Source < messages[j].Source
		}
		return messages[i].Tag < messages[j].Tag
	})
	var b strings.Builder
	switch lang {
	case "go":
		pkg := strings.TrimSpace(opts.Package)
		if pkg == "" {
			pkg = "i18n"
		}
		fmt.Fprintf(&b, "// Code generated by ai18n for go. DO NOT EDIT.\n\npackage %s\n\n", pkg)
		for _, msg := range messages {
			ident := messageVarNameWithCode(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag)
			fmt.Fprintf(&b, "// %s is %q (%s).\nconst %s = %q\n\n", ident, commentSource(msg.Source), msg.Tag, ident, msg.Tag)
		}
	case "python":
		b.WriteString("# Code generated by ai18n for python. DO NOT EDIT.\n\n")
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, false, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "# %s\n%s = %s\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
	case "javascript", "js", "typescript", "ts", "react", "vue", "angular":
		switch lang {
		case "react", "vue", "angular":
			b.WriteString("// Code generated by ai18n for ")
			b.WriteString(lang)
			b.WriteString(". DO NOT EDIT.\n\n")
		default:
			b.WriteString("// Code generated by ai18n. DO NOT EDIT.\n\n")
		}
		switch lang {
		case "react":
			b.WriteString("import { createContext, createElement, useContext, useMemo, type ReactNode } from \"react\";\n\n")
		case "vue":
			b.WriteString("import { inject, provide, type InjectionKey } from \"vue\";\n\n")
		case "angular":
			b.WriteString("import { Injectable } from \"@angular/core\";\n\n")
		}
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, false, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "/** %s */\nexport const %s = %s;\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
		switch lang {
		case "react":
			b.WriteString(strings.ReplaceAll(reactRuntimePreamble, `"en-US"`, quoteCodeString(doc.SourceLocale, false)))
		case "vue":
			b.WriteString(strings.ReplaceAll(vueRuntimePreamble, `"en-US"`, quoteCodeString(doc.SourceLocale, false)))
		case "angular":
			b.WriteString(strings.ReplaceAll(angularRuntimePreamble, `"en-US"`, quoteCodeString(doc.SourceLocale, false)))
		}
	case "rust":
		b.WriteString("// Code generated by ai18n for rust. DO NOT EDIT.\n\n")
		b.WriteString("#![allow(non_upper_case_globals)]\n\n")
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "/// %s\npub const %s: &str = %s;\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
	case "php":
		class := strings.TrimSpace(opts.Class)
		if class == "" {
			class = "Messages"
		}
		b.WriteString("<?php\n\ndeclare(strict_types=1);\n\n")
		if ns := strings.Trim(strings.TrimSpace(opts.Namespace), "\\"); ns != "" {
			fmt.Fprintf(&b, "namespace %s;\n\n", ns)
		}
		fmt.Fprintf(&b, "final class %s\n{\n", class)
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "    // %s\n    public const %s = %s;\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, true))
		}
		b.WriteString("}\n")
	case "java":
		class := strings.TrimSpace(opts.Class)
		if class == "" {
			class = "Messages"
		}
		if pkg := strings.TrimSpace(opts.Package); pkg != "" {
			fmt.Fprintf(&b, "package %s;\n\n", pkg)
		}
		b.WriteString("// Code generated by ai18n for java. DO NOT EDIT.\n\n")
		fmt.Fprintf(&b, "public final class %s {\n    private %s() {}\n\n", class, class)
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "    // %s\n    public static final String %s = %s;\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
		b.WriteString("}\n")
	case "csharp", "cs", "c#":
		class := strings.TrimSpace(opts.Class)
		if class == "" {
			class = "Messages"
		}
		b.WriteString("// <auto-generated>\n// Code generated by ai18n for csharp. DO NOT EDIT.\n// </auto-generated>\n\n")
		ns := strings.TrimSpace(opts.Namespace)
		if ns != "" {
			fmt.Fprintf(&b, "namespace %s\n{\n", ns)
		}
		fmt.Fprintf(&b, "    public static class %s\n    {\n", class)
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "        // %s\n        public const string %s = %s;\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
		b.WriteString("    }\n")
		if ns != "" {
			b.WriteString("}\n")
		}
	case "ruby", "rb":
		b.WriteString("# Code generated by ai18n for ruby. DO NOT EDIT.\n\n")
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "# %s\n%s = %s\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
	case "kotlin", "kt":
		if pkg := strings.TrimSpace(opts.Package); pkg != "" {
			fmt.Fprintf(&b, "package %s\n\n", pkg)
		}
		b.WriteString("// Code generated by ai18n for kotlin. DO NOT EDIT.\n\n")
		class := strings.TrimSpace(opts.Class)
		if class == "" {
			class = "Messages"
		}
		fmt.Fprintf(&b, "object %s {\n", class)
		for _, msg := range messages {
			ident, err := codeIdent(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag, true, lang)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "    // %s\n    const val %s = %s\n\n", commentSource(msg.Source), ident, quoteCodeString(msg.Tag, false))
		}
		b.WriteString("}\n")
	default:
		return "", fmt.Errorf("unsupported target language %q (supported: go, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin)", opts.Language)
	}
	return b.String(), nil
}

// MarshalManifestJSON is a small helper for tools/tests.
func MarshalManifestJSON(doc Manifest) ([]byte, error) {
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}
